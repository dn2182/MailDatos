package system

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	model "github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/domain/auth"
)

type Repository interface {
	AccountCreate(ctx context.Context, email, passwordHash, displayName string, isAdmin bool, quotaGB float64, adminDomainID *uuid.UUID) (uuid.UUID, error)
	AuthAttemptsCleanup(ctx context.Context, keep time.Duration) (int64, error)
	DomainCreate(ctx context.Context, name string, aliasOf *uuid.UUID) (uuid.UUID, error)
	IPBanActiveSet(ctx context.Context) ([]model.ActiveBan, error)
	SessionCleanup(ctx context.Context) (int64, error)
}

type Service struct{ repo Repository }

func New(repo Repository) *Service { return &Service{repo: repo} }
func (s *Service) Cleanup(ctx context.Context) {
	cleanupCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	sessions, err := s.repo.SessionCleanup(cleanupCtx)
	if err != nil {
		slog.Error("session cleanup", "err", err)
		return
	}
	authAttempts, err := s.repo.AuthAttemptsCleanup(cleanupCtx, 7*24*time.Hour)
	if err != nil {
		slog.Error("auth-attempt cleanup", "err", err)
		return
	}
	if sessions+authAttempts > 0 {
		slog.Info("expired security records cleaned", "sessions", sessions, "auth_attempts", authAttempts)
	}
}

// warmBanCache loads active bans into the in-memory cache at startup.
func (s *Service) WarmBans(ctx context.Context, bans *auth.BanCache) error {
	active, err := s.repo.IPBanActiveSet(ctx)
	if err != nil {
		return err
	}
	entries := make(map[string]time.Time, len(active))
	for _, b := range active {
		entries[b.IP] = b.BannedUntil
	}
	bans.Replace(entries)
	slog.Info("ban cache warmed", "count", len(entries))
	return nil
}

type SeedResult struct {
	ID            uuid.UUID
	Domain        string
	AlreadyHosted bool
}

func (s *Service) SeedAdmin(ctx context.Context, email, password, name string, hostDomain bool) (SeedResult, error) {
	var result SeedResult
	if email == "" || len(password) < 10 {
		return result, fmt.Errorf("--email required and --password must be at least 10 characters")
	}

	// Hosting the domain first means sp_account_create binds the admin to it
	// immediately (mailbox + folders) instead of leaving a dormant panel-only
	// account that only wakes when the domain is hosted later.
	if hostDomain {
		at := strings.LastIndex(email, "@")
		if at < 0 || at == len(email)-1 {
			return result, fmt.Errorf("--host-domain: cannot parse a domain from %q", email)
		}
		domain := email[at+1:]
		if _, err := s.repo.DomainCreate(ctx, domain, nil); err != nil {
			if !errors.Is(err, model.ErrDuplicate) {
				return result, fmt.Errorf("hosting domain %s: %w", domain, err)
			}
			result.AlreadyHosted = true
		}
		result.Domain = domain
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return result, err
	}
	id, err := s.repo.AccountCreate(ctx, email, hash, name, true, 1, nil)
	if err != nil {
		return result, err
	}
	result.ID = id
	return result, nil
}
