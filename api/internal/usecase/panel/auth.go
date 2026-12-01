package panel

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/domain/auth"
)

const SessionTTL = 12 * time.Hour

type AuthService struct {
	repo       AuthRepository
	bans       *auth.BanCache
	webmailURL string
}

func (h *AuthService) Login(ctx context.Context, ip string, req domain.LoginRequest) (domain.LoginResponse, error) {
	unauthorized := func() error {
		// Parseable by the OS fail2ban filter (scripts/install.sh); keep the
		// key order stable to match the smtp/imap auth-failure lines.
		slog.Warn("auth failure", "proto", "api", "ip", ip, "user", req.Email)
		return domain.ErrCredentials
	}
	recordAttempt := func(success bool) {
		until, err := h.repo.AuthRecord(ctx, ip, "api", req.Email, success)
		if err != nil {
			slog.Error("api auth_record failed", "ip", ip, "err", err)
			return
		}
		if until != nil {
			h.bans.Ban(ip, *until)
			slog.Warn("api auto-banned ip", "ip", ip, "until", until)
		}
	}

	account, err := h.repo.AccountGetByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			_, _ = auth.VerifyPassword(req.Password, auth.DummyPasswordHash)
			recordAttempt(false)
			return domain.LoginResponse{}, unauthorized()
		}
		return domain.LoginResponse{}, err
	}
	ok, err := auth.VerifyPassword(req.Password, account.PasswordHash)
	if err != nil || !ok || !account.IsActive {
		recordAttempt(false)
		return domain.LoginResponse{}, unauthorized()
	}
	recordAttempt(true)

	token, err := auth.GenerateToken()
	if err != nil {
		return domain.LoginResponse{}, err
	}
	if _, err := h.repo.SessionCreate(ctx, account.ID, auth.HashToken(token), SessionTTL); err != nil {
		return domain.LoginResponse{}, err
	}
	if err := h.repo.AccountTouchLogin(ctx, account.ID); err != nil {
		return domain.LoginResponse{}, err
	}
	resp := domain.LoginResponse{
		Token: token, DisplayName: account.DisplayName, IsAdmin: account.IsAdmin,
		WebmailURL: h.webmailURL,
	}
	if account.AdminDomainID != nil {
		idStr := account.AdminDomainID.String()
		resp.AdminDomainID = &idStr
		if d, derr := h.repo.DomainGet(ctx, *account.AdminDomainID); derr == nil {
			resp.AdminDomainName = &d.Name
		}
	}
	return resp, nil
}

func (h *AuthService) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return h.repo.SessionDelete(ctx, auth.HashToken(token))
}

func (h *AuthService) Validate(ctx context.Context, token string) (*auth.Claims, error) {
	row, err := h.repo.SessionValidate(ctx, auth.HashToken(token))
	if err != nil {
		return nil, err
	}
	if !row.IsActive {
		return nil, domain.ErrCredentials
	}
	return &auth.Claims{AccountID: row.AccountID, IsAdmin: row.IsAdmin, AdminDomainID: row.AdminDomainID, DisplayName: row.DisplayName}, nil
}
