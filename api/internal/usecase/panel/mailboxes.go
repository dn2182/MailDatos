package panel

import (
	"context"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/domain/auth"
	"github.com/google/uuid"
)

func (h *MailboxesService) List(ctx context.Context, actor auth.Claims, domainID *uuid.UUID) ([]domain.AccountRow, error) {

	// A domain admin only ever sees their own domain's mailboxes, whatever
	// filter the client sent. (That filter also excludes dormant accounts —
	// they belong to no domain.)
	if scope := actor.AdminDomainID; scope != nil {
		domainID = scope
	}
	accounts, err := h.repo.AccountList(ctx, domainID, false)
	if err != nil {
		return nil, err
	}
	if actor.AdminDomainID != nil {
		visible := accounts[:0]
		for _, account := range accounts {
			if !account.IsAdmin {
				visible = append(visible, account)
			}
		}
		accounts = visible
	}
	return accounts, nil
}

func (h *MailboxesService) Create(ctx context.Context, actor auth.Claims, req domain.MailboxCreateRequest) (uuid.UUID, error) {

	if !inScope(actor, &req.DomainID) {
		return uuid.Nil, domain.ErrForbidden
	}
	for _, a := range req.Aliases {
		aliasDomain := a.DomainID
		if !inScope(actor, &aliasDomain) {
			return uuid.Nil, domain.ErrForbidden
		}
	}
	if req.DomainID == uuid.Nil || req.LocalPart == "" {
		return uuid.Nil, domain.InvalidInput("domain_id and local_part required")
	}
	if len(req.Password) < 10 {
		return uuid.Nil, domain.InvalidInput("password must be at least 10 characters")
	}
	quota := 1.0
	if req.QuotaGB != nil {
		quota = *req.QuotaGB
	}
	aliases := make([]domain.AccountAlias, len(req.Aliases))
	for i, a := range req.Aliases {
		if a.LocalPart == "" || a.DomainID == uuid.Nil {
			return uuid.Nil, domain.InvalidInput("each alias requires local_part and domain_id")
		}
		aliases[i] = domain.AccountAlias{LocalPart: a.LocalPart, DomainID: a.DomainID}
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return uuid.Nil, err
	}
	id, err := h.repo.AccountCreateWithAliases(ctx, req.DomainID, req.LocalPart, hash, req.DisplayName, quota, aliases)
	if err != nil {
		return uuid.Nil, err
	}
	h.audit(ctx, actor, "create", "mailbox", id.String(),
		map[string]string{"domain_id": req.DomainID.String(), "local_part": req.LocalPart})
	return id, nil
}

func (h *MailboxesService) Update(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.MailboxUpdateRequest) error {

	if err := h.mailboxInScope(ctx, actor, id); err != nil {
		return err
	}

	if err := h.repo.AccountUpdate(ctx, id, req.DisplayName); err != nil {
		return err
	}
	h.audit(ctx, actor, "update", "mailbox", id.String(), map[string]string{"display_name": req.DisplayName})
	return nil
}

func (h *MailboxesService) SetPassword(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.PasswordRequest) error {

	if err := h.mailboxInScope(ctx, actor, id); err != nil {
		return err
	}

	if len(req.Password) < 10 {
		return domain.InvalidInput("password must be at least 10 characters")
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return err
	}
	if err := h.repo.AccountSetPassword(ctx, id, hash); err != nil {
		return err
	}
	h.audit(ctx, actor, "set_password", "mailbox", id.String(), nil)
	return nil
}

func (h *MailboxesService) SetQuota(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.QuotaRequest) error {

	if err := h.mailboxInScope(ctx, actor, id); err != nil {
		return err
	}

	if err := h.repo.AccountSetQuota(ctx, id, req.QuotaGB); err != nil {
		return err
	}
	h.audit(ctx, actor, "set_quota", "mailbox", id.String(), map[string]float64{"quota_gb": req.QuotaGB})
	return nil
}

func (h *MailboxesService) SetLimits(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.LimitsRequest) error {

	if err := h.mailboxInScope(ctx, actor, id); err != nil {
		return err
	}

	if err := h.repo.AccountSetLimits(ctx, id, req.DailySendLimit, req.DailyReceiveLimit, req.MaxMessageMB); err != nil {
		return err
	}
	h.audit(ctx, actor, "set_limits", "mailbox", id.String(), map[string]any{"daily_send_limit": req.DailySendLimit, "daily_receive_limit": req.DailyReceiveLimit, "max_message_mb": req.MaxMessageMB})
	return nil
}

func (h *MailboxesService) SetForward(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.ForwardRequest) error {

	if err := h.mailboxInScope(ctx, actor, id); err != nil {
		return err
	}

	if err := h.repo.AccountSetForward(ctx, id, req.ForwardTo, req.KeepCopy); err != nil {
		return err
	}
	h.audit(ctx, actor, "set_forward", "mailbox", id.String(), map[string]any{"forward_to": req.ForwardTo, "keep_copy": req.KeepCopy})
	return nil
}

func (h *MailboxesService) SetActive(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.ActiveRequest) error {

	if err := h.mailboxInScope(ctx, actor, id); err != nil {
		return err
	}

	if err := h.repo.AccountSetActive(ctx, id, req.IsActive); err != nil {
		return err
	}
	h.audit(ctx, actor, "set_active", "mailbox", id.String(), map[string]bool{"is_active": req.IsActive})
	return nil
}

func (h *MailboxesService) Delete(ctx context.Context, actor auth.Claims, id uuid.UUID) error {

	if err := h.mailboxInScope(ctx, actor, id); err != nil {
		return err
	}
	if actor.AccountID == id {
		return domain.ErrSelfDelete
	}
	if err := h.repo.AccountDelete(ctx, id); err != nil {
		return err
	}
	h.audit(ctx, actor, "delete", "mailbox", id.String(), nil)
	return nil
}

func (h *MailboxesService) AutoreplyGet(ctx context.Context, actor auth.Claims, id uuid.UUID) (*domain.AutoreplyRow, error) {

	if err := h.mailboxInScope(ctx, actor, id); err != nil {
		return nil, err
	}
	ar, err := h.repo.AutoreplyGet(ctx, id)
	if err != nil {
		return nil, err
	}
	return ar, nil
}

func (h *MailboxesService) AutoreplyPut(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.AutoreplyBody) error {

	if err := h.mailboxInScope(ctx, actor, id); err != nil {
		return err
	}

	if err := h.repo.AutoreplyUpsert(ctx, id, req.Enabled, req.Subject, req.Body, req.StartsAt, req.EndsAt); err != nil {
		return err
	}
	h.audit(ctx, actor, "set_autoreply", "mailbox", id.String(), map[string]bool{"enabled": req.Enabled})
	return nil
}

func (h *MailboxesService) Stats(ctx context.Context, actor auth.Claims, id uuid.UUID, days int) ([]domain.AccountStatRow, error) {

	if err := h.mailboxInScope(ctx, actor, id); err != nil {
		return nil, err
	}
	stats, err := h.repo.AccountStats(ctx, id, days)
	if err != nil {
		return nil, err
	}
	return stats, nil
}

type MailboxesService struct {
	repo MailboxesRepository
	policy
}
