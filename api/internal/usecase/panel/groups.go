package panel

import (
	"context"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/domain/auth"
	"github.com/google/uuid"
)

func (h *GroupsService) List(ctx context.Context, actor auth.Claims, domainID *uuid.UUID) ([]domain.GroupRow, error) {

	if scope := actor.AdminDomainID; scope != nil {
		domainID = scope
	}
	groups, err := h.repo.GroupList(ctx, domainID)
	if err != nil {
		return nil, err
	}
	return groups, nil
}

func (h *GroupsService) Create(ctx context.Context, actor auth.Claims, req domain.GroupCreateRequest) (uuid.UUID, error) {

	if req.DomainID == uuid.Nil || req.LocalPart == "" {
		return uuid.Nil, domain.InvalidInput("domain_id and local_part required")
	}
	if !inScope(actor, &req.DomainID) {
		return uuid.Nil, domain.ErrForbidden
	}
	id, err := h.repo.GroupCreate(ctx, req.DomainID, req.LocalPart, req.DisplayName)
	if err != nil {
		return uuid.Nil, err
	}
	h.audit(ctx, actor, "create", "group", id.String(),
		map[string]string{"domain_id": req.DomainID.String(), "local_part": req.LocalPart})
	return id, nil
}

func (h *GroupsService) Get(ctx context.Context, actor auth.Claims, id uuid.UUID) (*domain.GroupDetailRow, error) {

	if err := h.groupInScope(ctx, actor, id); err != nil {
		return nil, err
	}
	group, err := h.repo.GroupGet(ctx, id)
	if err != nil {
		return nil, err
	}
	return group, nil
}

func (h *GroupsService) Update(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.GroupUpdateRequest) error {

	if err := h.groupInScope(ctx, actor, id); err != nil {
		return err
	}

	if err := h.repo.GroupUpdate(ctx, id, req.DisplayName, req.IsActive); err != nil {
		return err
	}
	h.audit(ctx, actor, "update", "group", id.String(), map[string]any{"display_name": req.DisplayName, "is_active": req.IsActive})
	return nil
}

func (h *GroupsService) Delete(ctx context.Context, actor auth.Claims, id uuid.UUID) error {

	if err := h.groupInScope(ctx, actor, id); err != nil {
		return err
	}
	if err := h.repo.GroupDelete(ctx, id); err != nil {
		return err
	}
	h.audit(ctx, actor, "delete", "group", id.String(), nil)
	return nil
}

func (h *GroupsService) MemberAdd(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.GroupMemberRequest) error {

	if err := h.groupInScope(ctx, actor, id); err != nil {
		return err
	}

	if req.MailboxID == uuid.Nil {
		return domain.InvalidInput("mailbox_id required")
	}
	if err := h.mailboxInScope(ctx, actor, req.MailboxID); err != nil {
		return err
	}
	if err := h.repo.GroupMemberAdd(ctx, id, req.MailboxID); err != nil {
		return err
	}
	h.audit(ctx, actor, "add_member", "group", id.String(), map[string]string{"mailbox_id": req.MailboxID.String()})
	return nil
}

func (h *GroupsService) MemberRemove(ctx context.Context, actor auth.Claims, id uuid.UUID, mailboxID uuid.UUID) error {

	if err := h.groupInScope(ctx, actor, id); err != nil {
		return err
	}

	if err := h.repo.GroupMemberRemove(ctx, id, mailboxID); err != nil {
		return err
	}
	h.audit(ctx, actor, "remove_member", "group", id.String(), map[string]string{"mailbox_id": mailboxID.String()})
	return nil
}

func (h *GroupsService) groupInScope(ctx context.Context, actor auth.Claims, id uuid.UUID) error {
	if actor.AdminDomainID == nil {
		return nil
	}
	g, err := h.repo.GroupGet(ctx, id)
	if err != nil {
		return err
	}
	if !inScope(actor, &g.DomainID) {
		return domain.ErrForbidden
	}
	return nil
}

type GroupsService struct {
	repo GroupsRepository
	policy
}
