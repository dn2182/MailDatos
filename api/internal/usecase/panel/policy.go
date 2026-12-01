package panel

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/domain/auth"
)

type policy struct{ repo PolicyRepository }

func (h policy) audit(ctx context.Context, actor auth.Claims, action, entity, id string, details any) {
	if err := h.repo.AuditAdd(ctx, actor.AccountID, action, entity, id, details); err != nil {
		slog.Error("audit log write failed", "action", action, "entity", entity, "err", err)
	}
}

func inScope(actor auth.Claims, id *uuid.UUID) bool {
	return actor.AdminDomainID == nil || (id != nil && *id == *actor.AdminDomainID)
}

func canManageAccount(scope *uuid.UUID, info *domain.AccountAccessInfoRow) bool {
	return scope == nil || (info != nil && !info.IsAdmin && info.DomainID != nil && *scope == *info.DomainID)
}

func (h policy) mailboxInScope(ctx context.Context, actor auth.Claims, id uuid.UUID) error {
	if actor.AdminDomainID == nil {
		return nil
	}
	info, err := h.repo.AccountAccessInfo(ctx, id)
	if err != nil {
		return err
	}
	if !canManageAccount(actor.AdminDomainID, info) {
		return domain.ErrForbidden
	}
	return nil
}
