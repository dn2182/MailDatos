package mail

import (
	"context"
	"errors"
	"log/slog"

	"github.com/google/uuid"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/domain/auth"
	"github.com/dn2182/MailDatos/api/internal/usecase"
)

type IdentityService struct {
	repo usecase.MailboxLoginRepository
	bans *auth.BanCache
}

func NewIdentity(repo usecase.MailboxLoginRepository, bans *auth.BanCache) *IdentityService {
	return &IdentityService{repo: repo, bans: bans}
}

func (s *IdentityService) Authenticate(ctx context.Context, protocol, ip, username, password string) (uuid.UUID, error) {
	local, host, ok := domain.SplitAddress(username)
	var id uuid.UUID
	if ok {
		account, err := s.repo.AccountGetAuth(ctx, local, host)
		if err == nil {
			match, err := auth.VerifyPassword(password, account.PasswordHash)
			if err == nil && match && account.IsActive && account.DomainActive {
				id = account.ID
			}
		} else if !errors.Is(err, domain.ErrNotFound) {
			slog.Error("mailbox auth lookup failed", "proto", protocol, "err", err)
		}
	}
	success := id != uuid.Nil
	if until, err := s.repo.AuthRecord(ctx, ip, protocol, username, success); err != nil {
		slog.Error("auth_record failed", "proto", protocol, "ip", ip, "err", err)
	} else if until != nil {
		s.bans.Ban(ip, *until)
		slog.Warn("auto-banned ip", "proto", protocol, "ip", ip, "until", until)
	}
	if !success {
		// The installer ships a fail2ban filter for this key order.
		slog.Warn("auth failure", "proto", protocol, "ip", ip, "user", username)
		return uuid.Nil, domain.ErrCredentials
	}
	if protocol == "imap" {
		if err := s.repo.AccountTouchLogin(ctx, id); err != nil {
			slog.Error("imap touch_login failed", "err", err)
		}
	}
	return id, nil
}
