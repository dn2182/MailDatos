package panel

import (
	"context"
	"net/netip"
	"time"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/domain/auth"
)

var permanentBanCacheUntil = time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)

func (h *SecurityService) BanList(ctx context.Context, activeOnly bool) ([]domain.BanRow, error) {
	bans, err := h.repo.IPBanList(ctx, activeOnly)
	if err != nil {
		return nil, err
	}
	return bans, nil
}

func (h *SecurityService) BanCreate(ctx context.Context, actor auth.Claims, req domain.BanCreateRequest) (domain.BanCreateResponse, error) {

	if _, err := netip.ParseAddr(req.IP); err != nil {
		return domain.BanCreateResponse{}, domain.InvalidInput("valid ip required")
	}
	if req.Reason == "" {
		return domain.BanCreateResponse{}, domain.InvalidInput("reason required")
	}

	until, err := h.repo.IPBanAdd(ctx, req.IP, req.Reason, req.DurationMinutes)
	if err != nil {
		return domain.BanCreateResponse{}, err
	}

	// Reflect the ban in the in-memory cache so listeners drop it immediately.
	cacheUntil := permanentBanCacheUntil
	if until != nil {
		cacheUntil = *until
	}
	h.bans.Ban(req.IP, cacheUntil)

	h.audit(ctx, actor, "create", "ip_ban", req.IP,
		map[string]any{"reason": req.Reason, "duration_minutes": req.DurationMinutes})
	return domain.BanCreateResponse{BannedUntil: until}, nil
}

func (h *SecurityService) BanDelete(ctx context.Context, actor auth.Claims, ip string) error {
	if _, err := h.repo.IPBanLift(ctx, ip); err != nil {
		return err
	}
	h.bans.Lift(ip)
	h.audit(ctx, actor, "lift", "ip_ban", ip, nil)
	return nil
}

func (h *SecurityService) AuthLog(ctx context.Context, ip *string, limit int) ([]domain.AuthAttemptRow, error) {
	rows, err := h.repo.AuthAttemptsRecent(ctx, ip, limit)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (h *SecurityService) AuditLog(ctx context.Context, entity *string, limit int) ([]domain.AuditLogRow, error) {
	rows, err := h.repo.AuditList(ctx, entity, limit)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

type SecurityService struct {
	repo SecurityRepository
	policy
	bans *auth.BanCache
}
