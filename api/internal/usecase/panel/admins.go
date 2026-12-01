package panel

import (
	"context"
	"strconv"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/domain/auth"
	"github.com/google/uuid"
)

func (h *AdminsService) List(ctx context.Context) ([]domain.AccountRow, error) {
	admins, err := h.repo.AccountList(ctx, nil, true)
	if err != nil {
		return nil, err
	}
	return admins, nil
}

func (h *AdminsService) Create(ctx context.Context, actor auth.Claims, req domain.AdminCreateRequest) (uuid.UUID, error) {

	if req.Email == "" || len(req.Password) < 10 {
		return uuid.Nil, domain.InvalidInput("email required; password must be at least 10 characters")
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return uuid.Nil, err
	}
	id, err := h.repo.AccountCreate(ctx, req.Email, hash, req.DisplayName, true, 1, req.DomainID)
	if err != nil {
		return uuid.Nil, err
	}
	details := map[string]string{"email": req.Email}
	if req.DomainID != nil {
		details["admin_domain_id"] = req.DomainID.String()
	}
	h.audit(ctx, actor, "create", "admin", id.String(), details)
	return id, nil
}

func (h *AdminsService) SetActive(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.ActiveRequest) error {

	if err := h.repo.AccountSetActive(ctx, id, req.IsActive); err != nil {
		return err
	}
	h.audit(ctx, actor, "set_active", "admin", id.String(), map[string]bool{"is_active": req.IsActive})
	return nil
}

func (h *AdminsService) Update(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.AdminUpdateRequest) error {

	if err := h.repo.AccountUpdate(ctx, id, req.DisplayName); err != nil {
		return err
	}
	h.audit(ctx, actor, "update", "admin", id.String(), map[string]string{"display_name": req.DisplayName})
	return nil
}

func (h *AdminsService) SetPassword(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.PasswordRequest) error {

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
	h.audit(ctx, actor, "set_password", "admin", id.String(), nil)
	return nil
}

func (h *AdminsService) Delete(ctx context.Context, actor auth.Claims, id uuid.UUID) error {

	if actor.AccountID == id {
		return domain.ErrSelfDelete
	}
	if err := h.repo.AccountDelete(ctx, id); err != nil {
		return err
	}
	h.audit(ctx, actor, "delete", "admin", id.String(), nil)
	return nil
}

func (h *AdminsService) SetRole(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.AdminRoleRequest) error {

	// Demoting yourself would revoke the very session making this request.
	if !req.IsAdmin {
		if actor.AccountID == id {
			return domain.Conflict("you cannot demote your own account")
		}
	}
	if err := h.repo.AccountSetAdmin(ctx, id, req.IsAdmin, req.DomainID); err != nil {
		return err
	}
	details := map[string]string{"is_admin": strconv.FormatBool(req.IsAdmin)}
	if req.DomainID != nil {
		details["admin_domain_id"] = req.DomainID.String()
	}
	h.audit(ctx, actor, "set_role", "admin", id.String(), details)
	return nil
}

func (h *AdminsService) SetScope(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.AdminScopeRequest) error {

	if err := h.repo.AccountSetAdminScope(ctx, id, req.DomainID); err != nil {
		return err
	}
	details := map[string]string{"scope": "super"}
	if req.DomainID != nil {
		details["scope"] = req.DomainID.String()
	}
	h.audit(ctx, actor, "set_scope", "admin", id.String(), details)
	return nil
}

type AdminsService struct {
	repo AdminsRepository
	policy
}
