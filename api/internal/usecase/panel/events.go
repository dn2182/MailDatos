package panel

import (
	"context"

	"github.com/dn2182/MailDatos/api/internal/domain"
)

func (h *EventsService) List(ctx context.Context, limit int) ([]domain.WebhookEventRow, error) {
	rows, err := h.repo.WebhookListRecent(ctx, limit)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

type EventsService struct {
	repo EventsRepository
}
