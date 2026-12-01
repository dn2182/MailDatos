package panel

import (
	"context"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/domain/auth"
	"github.com/google/uuid"
)

func (h *ResendKeysService) List(ctx context.Context, actor auth.Claims, domainID *uuid.UUID) ([]domain.ResendAPIKeyRow, error) {

	if domainID != nil && !inScope(actor, domainID) {
		return nil, domain.ErrForbidden
	}
	// A domain admin has no "all domains" (or default-row) view: absent an
	// explicit filter (already scope-checked above), pin the query to their
	// own domain.
	if scope := actor.AdminDomainID; scope != nil && domainID == nil {
		domainID = scope
	}
	keys, err := h.repo.ResendKeyList(ctx, domainID)
	if err != nil {
		return nil, err
	}
	return keys, nil
}

func (h *ResendKeysService) Create(ctx context.Context, actor auth.Claims, req domain.ResendKeyCreateRequest) (*domain.ResendAPIKeyRow, error) {

	if req.Label == "" || req.KeyValue == "" {
		return nil, domain.InvalidInput("label and key_value are required")
	}
	// A domain admin may only create a key for their own domain; a nil (the
	// default) or another domain's id is out of scope. Super admins may pass
	// any domain or nil.
	if !inScope(actor, req.DomainID) {
		return nil, domain.ErrForbidden
	}
	if req.Status == "" {
		req.Status = "active"
	}
	id, err := h.repo.ResendKeyCreate(ctx, req.Label, req.KeyValue, req.DomainID, req.Status)
	if err != nil {
		return nil, err
	}
	key, err := h.repo.ResendKeyGet(ctx, id)
	if err != nil {
		return nil, err
	}
	h.audit(ctx, actor, "create", "resend_key", id.String(), map[string]string{"label": req.Label})
	return key, nil
}

func (h *ResendKeysService) Update(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.ResendKeyUpdateRequest, domainIDSet bool) error {

	current, err := h.resendKeyInScope(ctx, actor, id)
	if err != nil {
		return err
	}

	// Raw-map decode distinguishes an absent field (keep current) from an
	// explicit null (e.g. domain_id: null clears domain scoping) — same
	// technique as SettingsResendPut.

	// sp_resend_key_update needs a concrete label/domain_id/status on every
	// call (only key_value is nullable-to-mean-unchanged) — fill in whatever
	// the request omitted from the current row.
	label := current.Label
	if req.Label != nil {
		label = *req.Label
	}
	domainID := current.DomainID
	if domainIDSet {
		domainID = req.DomainID
	}
	status := current.Status
	if req.Status != nil {
		status = *req.Status
	}
	// A domain admin may not move a key out of their own domain (to another
	// domain or to the default row).
	if !inScope(actor, domainID) {
		return domain.ErrForbidden
	}

	if err := h.repo.ResendKeyUpdate(ctx, id, label, req.KeyValue, domainID, status); err != nil {
		return err
	}
	h.audit(ctx, actor, "update", "resend_key", id.String(), map[string]string{"status": status})
	return nil
}

func (h *ResendKeysService) Delete(ctx context.Context, actor auth.Claims, id uuid.UUID) error {

	if _, err := h.resendKeyInScope(ctx, actor, id); err != nil {
		return err
	}
	if err := h.repo.ResendKeyDelete(ctx, id); err != nil {
		return err
	}
	h.audit(ctx, actor, "delete", "resend_key", id.String(), nil)
	return nil
}

func (h *ResendKeysService) Rotate(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.ResendKeyRotateRequest) (*domain.ResendAPIKeyRow, error) {

	if _, err := h.resendKeyInScope(ctx, actor, id); err != nil {
		return nil, err
	}

	newID, err := h.repo.ResendKeyRotate(ctx, id, req.KeyValue)
	if err != nil {
		return nil, err
	}
	newKey, err := h.repo.ResendKeyGet(ctx, newID)
	if err != nil {
		return nil, err
	}
	h.audit(ctx, actor, "rotate", "resend_key", id.String(), map[string]string{"new_id": newID.String()})
	return newKey, nil
}

func (h *ResendKeysService) resendKeyInScope(ctx context.Context, actor auth.Claims, id uuid.UUID) (*domain.ResendAPIKeyRow, error) {
	key, err := h.repo.ResendKeyGet(ctx, id)
	if err != nil {
		return nil, err
	}
	if !inScope(actor, key.DomainID) {
		return nil, domain.ErrForbidden
	}
	return key, nil
}

type ResendKeysService struct {
	repo ResendKeysRepository
	policy
}
