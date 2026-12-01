package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	model "github.com/dn2182/MailDatos/api/internal/domain"
)

func (s *Store) SessionCleanup(ctx context.Context) (int64, error) {
	var n int64
	err := s.pool.QueryRow(ctx, "SELECT sp_session_cleanup()").Scan(&n)
	return n, wrapErr(err)
}

func (s *Store) SessionCreate(ctx context.Context, accountID uuid.UUID, tokenHash string, ttl time.Duration) (uuid.UUID, error) {
	interval := pgtype.Interval{Microseconds: ttl.Microseconds(), Valid: true}
	var id uuid.UUID
	err := s.pool.QueryRow(ctx,
		"SELECT sp_session_create($1, $2, $3)",
		accountID, tokenHash, interval).Scan(&id)
	return id, wrapErr(err)
}

func (s *Store) SessionDelete(ctx context.Context, tokenHash string) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_session_delete($1)", tokenHash)
	return wrapErr(err)
}

func (s *Store) SessionDeleteAll(ctx context.Context, accountID uuid.UUID) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_session_delete_all($1)", accountID)
	return wrapErr(err)
}

func (s *Store) SessionValidate(ctx context.Context, tokenHash string) (*model.SessionRow, error) {
	var row model.SessionRow
	err := s.pool.QueryRow(ctx,
		"SELECT account_id, is_admin, admin_domain_id, display_name, is_active FROM sp_session_validate($1)",
		tokenHash).Scan(&row.AccountID, &row.IsAdmin, &row.AdminDomainID, &row.DisplayName, &row.IsActive)
	if err != nil {
		return nil, wrapErr(err)
	}
	return &row, nil
}
