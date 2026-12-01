package panel

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"strings"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/domain/auth"
	"github.com/dn2182/MailDatos/api/internal/domain/readiness"
	"github.com/dn2182/MailDatos/api/internal/usecase/provider"
	"github.com/google/uuid"
)

const publicIPPlaceholder = "<server public IP — set MD_PUBLIC_IP>"

func (h *DomainsService) buildDomainDetail(ctx context.Context, id uuid.UUID) (*domain.DomainDetail, error) {
	d, err := h.repo.DomainGet(ctx, id)
	if err != nil {
		return nil, err
	}
	// Filtered by domain_id, so this can never include a dormant account
	// (dormant accounts have no domain_id to match).
	mailboxes, err := h.repo.AccountList(ctx, &id, false)
	if err != nil {
		return nil, err
	}
	return &domain.DomainDetail{
		ID:               d.ID,
		Name:             d.Name,
		AliasOf:          d.AliasOf,
		AliasOfName:      d.AliasOfName,
		Transport:        d.Transport,
		ResendDomainID:   d.ResendDomainID,
		OutboundStatus:   d.OutboundStatus,
		InboundStatus:    d.InboundStatus,
		DNSOk:            d.DNSOk,
		DNSLastCheckedAt: d.DNSLastCheckedAt,
		IsActive:         d.IsActive,
		MailboxCount:     int64(len(mailboxes)),
		CreatedAt:        d.CreatedAt,
		DNSResults:       d.DNSResults,
	}, nil
}

func failingReadinessChecks(report readiness.Report) string {
	var missing []string
	for _, c := range report.Checks {
		if c.Name != readiness.CheckBlacklist && c.Status != readiness.StatusOK {
			missing = append(missing, c.Name+": "+c.Detail)
		}
	}
	return strings.Join(missing, "; ")
}

func endpointARecords(publicIP, domainName string) []provider.Record {
	aValue := publicIP
	aStatus := "unknown"
	if aValue == "" {
		aValue = publicIPPlaceholder
	}
	out := make([]provider.Record, 0, 2)
	for _, sub := range []string{"imap.", "smtp."} {
		out = append(out, provider.Record{
			Record: sub + "endpoint",
			Type:   "A",
			Name:   sub + domainName,
			Value:  aValue,
			Status: aStatus,
		})
	}
	return out
}

func (h *DomainsService) directDomainRecords(ctx context.Context, host *domain.DomainGetRow) ([]provider.Record, error) {
	records := []provider.Record{}

	helo := h.heloName
	if helo == "" {
		helo = publicIPPlaceholder
	}
	records = append(records, provider.Record{
		Record:   "mx",
		Type:     "MX",
		Name:     host.Name,
		Value:    helo,
		Priority: "10",
		Status:   "unknown",
	})

	spfIP := h.publicIP
	if spfIP == "" {
		spfIP = publicIPPlaceholder
	}
	records = append(records, provider.Record{
		Record: "spf",
		Type:   "TXT",
		Name:   host.Name,
		Value:  "v=spf1 ip4:" + spfIP + " ~all",
		Status: "unknown",
	})

	key, err := h.repo.DKIMKeyGetActive(ctx, host.ID)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}
	if key != nil {
		records = append(records, provider.Record{
			Record: "dkim",
			Type:   "TXT",
			Name:   key.Selector + "._domainkey." + host.Name,
			Value:  key.PublicTXT,
			Status: "unknown",
		})
	}

	// Advisory only — rua points at the domain's own postmaster
	// mailbox, the standard convention every domain is expected to have.
	records = append(records, provider.Record{
		Record: "dmarc",
		Type:   "TXT",
		Name:   "_dmarc." + host.Name,
		Value:  "v=DMARC1; p=none; rua=mailto:postmaster@" + host.Name,
		Status: "unknown",
	})

	return records, nil
}

func (h *DomainsService) List(ctx context.Context, actor auth.Claims) ([]domain.DomainRow, error) {
	domains, err := h.repo.DomainList(ctx)
	if err != nil {
		return nil, err
	}
	// A domain admin sees only their own domain.
	if scope := actor.AdminDomainID; scope != nil {
		scoped := domains[:0]
		for _, d := range domains {
			if d.ID == *scope {
				scoped = append(scoped, d)
			}
		}
		domains = scoped
	}
	return domains, nil
}

func (h *DomainsService) Create(ctx context.Context, actor auth.Claims, req domain.DomainCreateRequest) (*domain.DomainDetail, error) {

	if req.Name == "" {
		return nil, domain.InvalidInput("name required")
	}

	id, err := h.repo.DomainCreate(ctx, req.Name, req.AliasOfID)
	if err != nil {
		return nil, err
	}

	if rc := h.providerClient(ctx); rc != nil {
		resendID, _, rerr := rc.CreateDomain(ctx, req.Name)
		if rerr != nil {
			slog.Warn("resend CreateDomain failed; domain kept local", "domain", req.Name, "err", rerr)
		} else if err := h.repo.DomainSetResend(ctx, id, resendID); err != nil {
			return nil, err
		}
	}

	detail, err := h.buildDomainDetail(ctx, id)
	if err != nil {
		return nil, err
	}
	h.audit(ctx, actor, "create", "domain", id.String(), map[string]string{"name": req.Name})
	return detail, nil
}

func (h *DomainsService) Get(ctx context.Context, actor auth.Claims, id uuid.UUID) (*domain.DomainDetail, error) {

	if !inScope(actor, &id) {
		return nil, domain.ErrForbidden
	}
	detail, err := h.buildDomainDetail(ctx, id)
	if err != nil {
		return nil, err
	}
	return detail, nil
}

func (h *DomainsService) SetTransport(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.DomainTransportRequest) error {

	if !inScope(actor, &id) {
		return domain.ErrForbidden
	}

	// Switching to direct additionally requires the box's own network
	// posture to be ready — the DKIM-key prerequisite is enforced by
	// sp_domain_set_transport itself (MD_NO_DKIM_KEY). Switching back to
	// resend is always allowed, so readiness is only checked here.
	if req.Transport == "direct" && !req.Force {
		report := h.readiness(ctx)
		if !report.Ready {
			return domain.Conflict("server readiness not green: " + failingReadinessChecks(report))
		}
	}

	if err := h.repo.DomainSetTransport(ctx, id, req.Transport); err != nil {
		return err
	}
	details := map[string]string{"transport": req.Transport}
	if req.Force {
		details["force"] = "true"
	}
	h.audit(ctx, actor, "set_transport", "domain", id.String(), details)
	return nil
}

func (h *DomainsService) DNSCheck(ctx context.Context, actor auth.Claims, id uuid.UUID) (*domain.DomainDetail, error) {

	if !inScope(actor, &id) {
		return nil, domain.ErrForbidden
	}
	if _, err := h.checkDNS(ctx, id); err != nil {
		return nil, err
	}
	detail, err := h.buildDomainDetail(ctx, id)
	if err != nil {
		return nil, err
	}
	return detail, nil
}

func (h *DomainsService) Records(ctx context.Context, actor auth.Claims, id uuid.UUID) ([]provider.Record, error) {

	if !inScope(actor, &id) {
		return nil, domain.ErrForbidden
	}
	host, err := h.repo.DomainGet(ctx, id)
	if err != nil {
		return nil, err
	}

	var records []provider.Record
	if host.Transport == "direct" {
		records, err = h.directDomainRecords(ctx, host)
		if err != nil {
			return nil, err
		}
	} else {
		records = []provider.Record{}
		if rc := h.providerClient(ctx); rc != nil && host.ResendDomainID != nil && *host.ResendDomainID != "" {
			_, resendRecords, rerr := rc.GetDomain(ctx, *host.ResendDomainID)
			if rerr != nil {
				slog.Warn("resend GetDomain failed", "domain", host.Name, "err", rerr)
			} else {
				records = append(records, resendRecords...)
			}
		}
		// Surface our own DKIM key here too once it exists. Resend signs with
		// its own key in this mode, so ours is only used after a switch to
		// direct — but the operator needs to see and publish the record, and
		// a generated key that vanishes from this list looks like a failure.
		key, kerr := h.repo.DKIMKeyGetActive(ctx, host.ID)
		if kerr != nil && !errors.Is(kerr, domain.ErrNotFound) {
			return nil, kerr
		}
		if key != nil {
			records = append(records, provider.Record{
				Record: "dkim",
				Type:   "TXT",
				Name:   key.Selector + "._domainkey." + host.Name,
				Value:  key.PublicTXT,
				Status: "unknown",
			})
		}
	}

	records = append(records, endpointARecords(h.publicIP, host.Name)...)
	return records, nil
}

func (h *DomainsService) Delete(ctx context.Context, actor auth.Claims, id uuid.UUID) error {

	if err := h.repo.DomainDelete(ctx, id); err != nil {
		return err
	}
	h.audit(ctx, actor, "delete", "domain", id.String(), nil)
	return nil
}

func (h *DomainsService) Deactivate(ctx context.Context, actor auth.Claims, id uuid.UUID) error {

	if !inScope(actor, &id) {
		return domain.ErrForbidden
	}
	if err := h.repo.DomainDeactivate(ctx, id); err != nil {
		return err
	}
	h.audit(ctx, actor, "deactivate", "domain", id.String(), nil)
	return nil
}

func (h *DomainsService) Update(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.DomainUpdateRequest, setAlias bool) error {

	// An explicit null removes the alias. An omitted field preserves it.

	if !setAlias && req.IsActive == nil {
		return domain.InvalidInput("nothing to update: provide alias_of and/or is_active")
	}

	if err := h.repo.DomainUpdateSettings(ctx, id, setAlias, req.AliasOf, req.IsActive); err != nil {
		return err
	}
	details := map[string]string{}
	if setAlias {
		if req.AliasOf != nil {
			details["alias_of"] = req.AliasOf.String()
		} else {
			details["alias_of"] = "cleared"
		}
	}
	if req.IsActive != nil {
		details["is_active"] = strconv.FormatBool(*req.IsActive)
	}
	h.audit(ctx, actor, "update", "domain", id.String(), details)
	return nil
}

type DomainsService struct {
	repo DomainsRepository
	policy
	publicIP, heloName string
	readiness          func(context.Context) readiness.Report
	checkDNS           func(context.Context, uuid.UUID) (*domain.DomainGetRow, error)
	providerClient     func(context.Context) provider.Client
}
