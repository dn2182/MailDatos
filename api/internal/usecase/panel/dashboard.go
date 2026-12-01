package panel

import (
	"context"

	"github.com/dn2182/MailDatos/api/internal/domain"
)

func (h *DashboardService) Stats(ctx context.Context) (*domain.DashboardStats, error) {
	stats, err := h.repo.DashboardStats(ctx)
	if err != nil {
		return nil, err
	}
	return stats, nil
}

type DashboardService struct {
	repo DashboardRepository
}
