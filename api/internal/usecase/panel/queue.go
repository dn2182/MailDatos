package panel

import (
	"context"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/domain/auth"
	"github.com/google/uuid"
)

func (h *QueueService) List(ctx context.Context, actor auth.Claims, status *string, limit int) ([]domain.OutboundRow, error) {
	rows, err := h.repo.OutboundList(ctx, status, limit, actor.AdminDomainID)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (h *QueueService) Recipients(ctx context.Context, actor auth.Claims, id uuid.UUID) ([]domain.OutboundRcptRow, error) {

	rows, err := h.repo.OutboundRcptList(ctx, id, actor.AdminDomainID)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (h *QueueService) Retry(ctx context.Context, actor auth.Claims, id uuid.UUID) error {

	requeued, err := h.repo.OutboundRequeue(ctx, id, actor.AdminDomainID)
	if err != nil {
		return err
	}
	if !requeued {
		return domain.Conflict("message is not in a retryable state")
	}
	h.audit(ctx, actor, "retry", "outbound_message", id.String(), nil)
	return nil
}

type QueueService struct {
	repo QueueRepository
	policy
}
