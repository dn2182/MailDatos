package dns

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"time"

	"github.com/google/uuid"

	model "github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/usecase"
	"github.com/dn2182/MailDatos/api/internal/usecase/provider"
)

type results struct {
	CheckedAt time.Time        `json:"checked_at"`
	Checks    []model.DNSCheck `json:"checks"`
}

// Check runs a DNS sweep for one domain: it compares the Resend-required
// records (when a key is configured) and our imap./smtp. A records against
// live DNS, stores the outcome via sp_domain_set_dns_result, and returns the
// refreshed domain detail.
func (s *Service) Check(ctx context.Context, domainID uuid.UUID) (*model.DomainGetRow, error) {
	store := s.store
	resendClient := s.provider(ctx, "")
	publicIP, heloName := s.publicIP, s.heloName
	domain, err := store.DomainGet(ctx, domainID)
	if err != nil {
		return nil, err
	}

	// Non-nil so an empty run serializes as "checks": [] — the UI indexes it.
	checks := []model.DNSCheck{}

	transportVerified := false
	providerStatus := "pending"
	if domain.Transport == "direct" {
		directChecks, ready := s.directRecordChecks(ctx, domain, publicIP, heloName)
		checks = append(checks, directChecks...)
		transportVerified = ready
	} else if resendClient != nil {
		resendID, err := ensureResendDomain(ctx, store, resendClient, domain)
		if err != nil {
			return nil, err
		}
		if err := resendClient.EnsureDomainCapabilities(ctx, resendID); err != nil {
			return nil, fmt.Errorf("enable resend sending/receiving for %s: %w", domain.Name, err)
		}
		status, records, err := resendClient.GetDomain(ctx, resendID)
		if err != nil {
			return nil, err
		}
		providerStatus = normalizeProviderStatus(status)
		if providerStatus != "verified" {
			if err := resendClient.VerifyDomain(ctx, resendID); err != nil {
				slog.Warn("dnscheck: resend verify failed", "domain", domain.Name, "err", err)
			}
		}
		transportVerified = providerStatus == "verified"
		for _, r := range records {
			checks = append(checks, s.resolve(ctx, r.Record, r.Type, r.Name, r.Value))
		}
	}

	// Our own imap./smtp. A records, compared against the configured public IP.
	if publicIP != "" {
		recordType := "A"
		if ip := net.ParseIP(publicIP); ip != nil && ip.To4() == nil {
			recordType = "AAAA"
		}
		for _, host := range []string{"imap." + domain.Name, "smtp." + domain.Name} {
			checks = append(checks, s.resolve(ctx, host+" endpoint", recordType, host, publicIP))
		}
	}

	allOk := true
	for _, c := range checks {
		if !c.Ok {
			allOk = false
			break
		}
	}
	dnsOk := allOk && transportVerified && len(checks) > 0

	payload, err := json.Marshal(results{CheckedAt: time.Now().UTC(), Checks: checks})
	if err != nil {
		return nil, err
	}
	if err := store.DomainSetDNSResult(ctx, domainID, dnsOk, payload); err != nil {
		return nil, err
	}
	status := providerStatus
	if domain.Transport == "direct" {
		status = "pending"
		if dnsOk {
			status = "verified"
		}
	}
	if err := store.DomainSetStatus(ctx, domainID, &status, &status); err != nil {
		return nil, err
	}
	return store.DomainGet(ctx, domainID)
}

func ensureResendDomain(ctx context.Context, store usecase.DNSRepository, client provider.Client, domain *model.DomainGetRow) (string, error) {
	if domain.ResendDomainID != nil && *domain.ResendDomainID != "" {
		return *domain.ResendDomainID, nil
	}
	id, _, err := client.CreateDomain(ctx, domain.Name)
	if err != nil {
		createErr := err
		var found bool
		id, found, err = client.FindDomain(ctx, domain.Name)
		if err != nil {
			return "", err
		}
		if !found {
			return "", fmt.Errorf("register %s with resend: %w", domain.Name, createErr)
		}
	}
	if err := store.DomainSetResend(ctx, domain.ID, id); err != nil {
		return "", err
	}
	return id, nil
}

func normalizeProviderStatus(status string) string {
	switch strings.ToLower(status) {
	case "verified":
		return "verified"
	case "failed", "failure", "temporary_failure":
		return "failed"
	default:
		return "pending"
	}
}

func (s *Service) directRecordChecks(ctx context.Context, domain *model.DomainGetRow, publicIP, heloName string) ([]model.DNSCheck, bool) {
	if publicIP == "" || heloName == "" {
		return nil, false
	}
	checks := []model.DNSCheck{
		s.resolve(ctx, "mx", "MX", domain.Name, heloName),
	}
	spfKind := "ip4:"
	if ip := net.ParseIP(publicIP); ip != nil && ip.To4() == nil {
		spfKind = "ip6:"
	}
	checks = append(checks, s.resolve(ctx, "spf", "TXT", domain.Name, "v=spf1 "+spfKind+publicIP+" ~all"))
	key, err := s.store.DKIMKeyGetActive(ctx, domain.ID)
	if err != nil || key == nil {
		return checks, false
	}
	checks = append(checks,
		s.resolve(ctx, "dkim", "TXT", key.Selector+"._domainkey."+domain.Name, key.PublicTXT),
		s.resolve(ctx, "dmarc", "TXT", "_dmarc."+domain.Name, "v=DMARC1;"),
	)
	return checks, true
}

func (s *Service) Sweep(ctx context.Context) {
	domains, err := s.store.DomainList(ctx)
	if err != nil {
		slog.Error("dnscheck sweep: listing domains", "err", err)
		return
	}
	for _, d := range domains {
		if !d.IsActive {
			continue
		}
		// Domain registration/verification are Resend account-API calls, not
		// per-sending-domain sends, so they always resolve the default key.
		if _, err := s.Check(ctx, d.ID); err != nil {
			slog.Error("dnscheck sweep: check failed", "domain", d.Name, "err", err)
		}
	}
}

type Resolver func(context.Context, string, string, string, string) model.DNSCheck
type Service struct {
	store              usecase.DNSRepository
	provider           provider.Provider
	publicIP, heloName string
	resolve            Resolver
}

func New(store usecase.DNSRepository, keys provider.Provider, publicIP, heloName string, resolve Resolver) *Service {
	if keys == nil {
		keys = provider.StaticProvider(nil)
	}
	return &Service{store: store, provider: keys, publicIP: publicIP, heloName: heloName, resolve: resolve}
}
