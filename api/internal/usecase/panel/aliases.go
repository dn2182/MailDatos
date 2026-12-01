package panel

import (
	"context"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/domain/auth"
	"github.com/google/uuid"
)

func (h *AliasesService) List(ctx context.Context, actor auth.Claims, domainID *uuid.UUID, mailboxID *uuid.UUID) ([]domain.AliasRow, error) {

	// A domain admin only ever sees their own domain's aliases.
	if scope := actor.AdminDomainID; scope != nil {
		domainID = scope
	}
	aliases, err := h.repo.AliasList(ctx, domainID, mailboxID)
	if err != nil {
		return nil, err
	}
	return aliases, nil
}

func (h *AliasesService) Create(ctx context.Context, actor auth.Claims, req domain.AliasCreateRequest) (uuid.UUID, error) {

	if req.DomainID == uuid.Nil || req.LocalPart == "" {
		return uuid.Nil, domain.InvalidInput("domain_id and local_part required")
	}
	hasMailbox := req.TargetMailboxID != nil && *req.TargetMailboxID != uuid.Nil
	hasExternal := req.TargetExternal != nil && *req.TargetExternal != ""
	if hasMailbox == hasExternal {
		return uuid.Nil, domain.InvalidInput("exactly one of target_mailbox_id or target_external required")
	}

	var mailboxID *uuid.UUID
	var external *string
	if hasMailbox {
		mailboxID = req.TargetMailboxID
	} else {
		external = req.TargetExternal
	}

	// Domain admins: both the alias's domain and (for a mailbox target) the
	// target mailbox must live inside their scope.
	if !inScope(actor, &req.DomainID) {
		return uuid.Nil, domain.ErrForbidden
	}
	if mailboxID != nil {
		if err := h.mailboxInScope(ctx, actor, *mailboxID); err != nil {
			return uuid.Nil, err
		}
	}

	id, err := h.repo.AliasCreate(ctx, req.DomainID, req.LocalPart, mailboxID, external)
	if err != nil {
		return uuid.Nil, err
	}
	h.audit(ctx, actor, "create", "alias", id.String(),
		map[string]string{"domain_id": req.DomainID.String(), "local_part": req.LocalPart})
	return id, nil
}

func (h *AliasesService) Delete(ctx context.Context, actor auth.Claims, id uuid.UUID) error {

	if err := h.repo.AliasDelete(ctx, id, actor.AdminDomainID); err != nil {
		return err
	}
	h.audit(ctx, actor, "delete", "alias", id.String(), nil)
	return nil
}

type AliasesService struct {
	repo AliasesRepository
	policy
}
