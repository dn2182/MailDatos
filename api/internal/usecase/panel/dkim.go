package panel

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/domain/auth"
	"github.com/dn2182/MailDatos/api/internal/usecase/provider"
	"github.com/google/uuid"
)

const dkimAlgorithm = "rsa-2048"
const maxSelectorAttempts = 5

func (h *DKIMService) createDKIMKeyWithSelector(ctx context.Context, domainID uuid.UUID, privatePEM, publicTXT string) (string, error) {
	var lastErr error
	for attempt := 0; attempt < maxSelectorAttempts; attempt++ {
		existing, err := h.repo.DKIMKeyList(ctx, &domainID)
		if err != nil {
			return "", err
		}
		selector := fmt.Sprintf("md%d", len(existing)+1)

		if _, err := h.repo.DKIMKeyCreate(ctx, domainID, selector, dkimAlgorithm, privatePEM, publicTXT); err != nil {
			if errors.Is(err, domain.ErrDuplicate) {
				lastErr = err
				continue
			}
			return "", err
		}
		return selector, nil
	}
	return "", fmt.Errorf("dkim selector: exhausted %d attempts: %w", maxSelectorAttempts, lastErr)
}

func generateDKIMKeyPair() (privatePEM, publicTXT string, err error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return "", "", fmt.Errorf("generate dkim key: %w", err)
	}

	privDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return "", "", fmt.Errorf("marshal dkim private key: %w", err)
	}
	privatePEM = string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privDER}))

	pubDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return "", "", fmt.Errorf("marshal dkim public key: %w", err)
	}
	publicTXT = "v=DKIM1; k=rsa; p=" + base64.StdEncoding.EncodeToString(pubDER)

	return privatePEM, publicTXT, nil
}

func (h *DKIMService) Generate(ctx context.Context, actor auth.Claims, id uuid.UUID) (provider.Record, error) {

	if !inScope(actor, &id) {
		return provider.Record{}, domain.ErrForbidden
	}
	privatePEM, publicTXT, err := generateDKIMKeyPair()
	if err != nil {
		return provider.Record{}, err
	}

	selector, err := h.createDKIMKeyWithSelector(ctx, id, privatePEM, publicTXT)
	if err != nil {
		return provider.Record{}, err
	}

	domain, err := h.repo.DomainGet(ctx, id)
	if err != nil {
		return provider.Record{}, err
	}

	h.audit(ctx, actor, "generate_dkim_key", "domain", id.String(), map[string]string{"selector": selector})
	return provider.Record{
		Record: "dkim",
		Type:   "TXT",
		Name:   selector + "._domainkey." + domain.Name,
		Value:  publicTXT,
		Status: "unknown",
	}, nil
}

func (h *DKIMService) List(ctx context.Context, actor auth.Claims, domainID *uuid.UUID) ([]domain.DKIMKeyListRow, error) {

	if domainID != nil && !inScope(actor, domainID) {
		return nil, domain.ErrForbidden
	}
	// A domain admin has no "all domains" view: absent an explicit filter
	// (already scope-checked above), pin the query to their own domain.
	if scope := actor.AdminDomainID; scope != nil && domainID == nil {
		domainID = scope
	}
	keys, err := h.repo.DKIMKeyList(ctx, domainID)
	if err != nil {
		return nil, err
	}
	return keys, nil
}

func (h *DKIMService) Get(ctx context.Context, actor auth.Claims, id uuid.UUID) (*domain.DKIMKeyListRow, error) {

	key, err := h.dkimKeyInScope(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	return key, nil
}

func (h *DKIMService) Update(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.DkimKeyUpdateRequest) error {

	if _, err := h.dkimKeyInScope(ctx, actor, id); err != nil {
		return err
	}

	if err := h.repo.DKIMKeySetStatus(ctx, id, req.Status); err != nil {
		return err
	}
	h.audit(ctx, actor, "update", "dkim_key", id.String(), map[string]string{"status": req.Status})
	return nil
}

func (h *DKIMService) Delete(ctx context.Context, actor auth.Claims, id uuid.UUID) error {

	if _, err := h.dkimKeyInScope(ctx, actor, id); err != nil {
		return err
	}
	if err := h.repo.DKIMKeyDelete(ctx, id); err != nil {
		return err
	}
	h.audit(ctx, actor, "delete", "dkim_key", id.String(), nil)
	return nil
}

func (h *DKIMService) Rotate(ctx context.Context, actor auth.Claims, id uuid.UUID) (provider.Record, error) {

	key, err := h.dkimKeyInScope(ctx, actor, id)
	if err != nil {
		return provider.Record{}, err
	}

	privatePEM, publicTXT, err := generateDKIMKeyPair()
	if err != nil {
		return provider.Record{}, err
	}
	newID, err := h.repo.DKIMKeyRotate(ctx, key.DomainID, key.Selector, dkimAlgorithm, privatePEM, publicTXT)
	if err != nil {
		return provider.Record{}, err
	}

	domain, err := h.repo.DomainGet(ctx, key.DomainID)
	if err != nil {
		return provider.Record{}, err
	}

	h.audit(ctx, actor, "rotate_dkim_key", "dkim_key", id.String(), map[string]string{"new_id": newID.String(), "selector": key.Selector})
	return provider.Record{
		Record: "dkim",
		Type:   "TXT",
		Name:   key.Selector + "._domainkey." + domain.Name,
		Value:  publicTXT,
		Status: "unknown",
	}, nil
}

func (h *DKIMService) dkimKeyInScope(ctx context.Context, actor auth.Claims, id uuid.UUID) (*domain.DKIMKeyListRow, error) {
	key, err := h.repo.DKIMKeyGet(ctx, id)
	if err != nil {
		return nil, err
	}
	if !inScope(actor, &key.DomainID) {
		return nil, domain.ErrForbidden
	}
	return key, nil
}

type DKIMService struct {
	repo DKIMRepository
	policy
}
