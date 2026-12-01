package repository

import (
	"context"
	"encoding/json"
	"net/netip"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	model "github.com/dn2182/MailDatos/api/internal/domain"
)

// AuditAdd records an account mutation. accountID is uuid.Nil-safe (the
// column is nullable) but every call site has an authenticated account from
// the request context. details is marshaled to jsonb; nil becomes '{}'.
func (s *Store) AuditAdd(ctx context.Context, accountID uuid.UUID, action, entity, entityID string, details any) error {
	if details == nil {
		details = map[string]any{}
	}
	raw, err := json.Marshal(details)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx,
		"SELECT sp_audit_add($1, $2, $3, $4, $5)",
		accountID, action, entity, entityID, raw)
	return wrapErr(err)
}

// AuditList returns recent audit entries, optionally filtered by entity (nil
// = all entities).
func (s *Store) AuditList(ctx context.Context, entity *string, limit int) ([]model.AuditLogRow, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, account_id, account_email, action, entity, entity_id, details, created_at
		 FROM sp_audit_list($1, $2)`, entity, limit)
	if err != nil {
		return nil, wrapErr(err)
	}
	defer rows.Close()

	out := []model.AuditLogRow{}
	for rows.Next() {
		var a model.AuditLogRow
		if err := rows.Scan(&a.ID, &a.AccountID, &a.AccountEmail, &a.Action,
			&a.Entity, &a.EntityID, &a.Details, &a.CreatedAt); err != nil {
			return nil, wrapErr(err)
		}
		out = append(out, a)
	}
	return out, wrapErr(rows.Err())
}

func (s *Store) AuthAttemptsCleanup(ctx context.Context, keep time.Duration) (int64, error) {
	var n int64
	err := s.pool.QueryRow(ctx, "SELECT sp_auth_attempts_cleanup($1)", keep).Scan(&n)
	return n, wrapErr(err)
}

// AuthAttemptsRecent returns recent authentication attempts, optionally
// filtered by IP (nil = all IPs).
func (s *Store) AuthAttemptsRecent(ctx context.Context, ip *string, limit int) ([]model.AuthAttemptRow, error) {
	var addrArg any
	if ip != nil {
		addr, err := parseInet(*ip)
		if err != nil {
			return nil, err
		}
		addrArg = addr
	}

	rows, err := s.pool.Query(ctx,
		`SELECT id, ip, protocol, username, success, attempted_at
		 FROM sp_auth_attempts_recent($1, $2)`, addrArg, limit)
	if err != nil {
		return nil, wrapErr(err)
	}
	defer rows.Close()

	out := []model.AuthAttemptRow{}
	for rows.Next() {
		var a model.AuthAttemptRow
		var addr netip.Addr
		if err := rows.Scan(&a.ID, &addr, &a.Protocol, &a.Username,
			&a.Success, &a.AttemptedAt); err != nil {
			return nil, wrapErr(err)
		}
		a.IP = addr.String()
		out = append(out, a)
	}
	return out, wrapErr(rows.Err())
}

// AuthRecord records an authentication attempt for the given protocol
// ('smtp'/'imap'/'api'). On repeated failure past the threshold it auto-bans
// the IP with escalating duration and returns the banned_until moment; it
// returns a nil time when no ban was triggered.
func (s *Store) AuthRecord(ctx context.Context, ip, protocol, username string, success bool) (*time.Time, error) {
	addr, err := parseInet(ip)
	if err != nil {
		return nil, err
	}
	var until *time.Time
	err = s.pool.QueryRow(ctx,
		"SELECT sp_auth_record($1, $2, $3, $4)",
		addr, protocol, username, success).Scan(&until)
	if err != nil {
		return nil, wrapErr(err)
	}
	return until, nil
}

// permanentBanUntil is used for permanent bans (inet 'infinity') so the
// in-memory cache can hold a plain time.Time.
var permanentBanUntil = time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)

// IPBanActiveSet loads the currently-active bans for warming the ban cache at
// listener startup.
func (s *Store) IPBanActiveSet(ctx context.Context) ([]model.ActiveBan, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT ip, banned_until FROM sp_ip_ban_active_set()`)
	if err != nil {
		return nil, wrapErr(err)
	}
	defer rows.Close()

	out := []model.ActiveBan{}
	for rows.Next() {
		var ip netip.Addr
		var until pgtype.Timestamptz
		if err := rows.Scan(&ip, &until); err != nil {
			return nil, wrapErr(err)
		}
		b := model.ActiveBan{IP: ip.String(), BannedUntil: permanentBanUntil}
		if until.Valid && until.InfinityModifier == pgtype.Finite {
			b.BannedUntil = until.Time
		}
		out = append(out, b)
	}
	return out, wrapErr(rows.Err())
}

// IPBanAdd adds a manual ban for ip. A nil durationMinutes (or 0) makes the ban
// permanent. It returns the banned_until moment, or nil for a permanent ban.
func (s *Store) IPBanAdd(ctx context.Context, ip, reason string, durationMinutes *int) (*time.Time, error) {
	addr, err := parseInet(ip)
	if err != nil {
		return nil, err
	}

	var duration pgtype.Interval
	if durationMinutes != nil && *durationMinutes > 0 {
		duration = pgtype.Interval{Microseconds: int64(*durationMinutes) * 60 * 1_000_000, Valid: true}
	}

	var until pgtype.Timestamptz
	err = s.pool.QueryRow(ctx,
		"SELECT sp_ip_ban_add($1, $2, $3)", addr, reason, duration).Scan(&until)
	if err != nil {
		return nil, wrapErr(err)
	}
	if !until.Valid || until.InfinityModifier != pgtype.Finite {
		return nil, nil
	}
	t := until.Time
	return &t, nil
}

// IPBanLift lifts all active bans for ip and returns how many were lifted.
func (s *Store) IPBanLift(ctx context.Context, ip string) (int, error) {
	addr, err := parseInet(ip)
	if err != nil {
		return 0, err
	}
	var n int
	err = s.pool.QueryRow(ctx,
		"SELECT sp_ip_ban_lift($1)", addr).Scan(&n)
	return n, wrapErr(err)
}

// IPBanList returns bans, active-only by default.
func (s *Store) IPBanList(ctx context.Context, activeOnly bool) ([]model.BanRow, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, ip, reason, source, fail_count, banned_at, banned_until, lifted_at
		 FROM sp_ip_ban_list($1)`, activeOnly)
	if err != nil {
		return nil, wrapErr(err)
	}
	defer rows.Close()

	out := []model.BanRow{}
	for rows.Next() {
		var b model.BanRow
		var ip netip.Addr
		if err := rows.Scan(&b.ID, &ip, &b.Reason, &b.Source, &b.FailCount,
			&b.BannedAt, &b.BannedUntil, &b.LiftedAt); err != nil {
			return nil, wrapErr(err)
		}
		b.IP = ip.String()
		out = append(out, b)
	}
	return out, wrapErr(rows.Err())
}

// IPIsBanned returns the moment an active ban expires for ip (a far-future time
// for permanent bans), or nil when the IP is not currently banned.
func (s *Store) IPIsBanned(ctx context.Context, ip string) (*time.Time, error) {
	addr, err := parseInet(ip)
	if err != nil {
		return nil, err
	}
	var until *time.Time
	err = s.pool.QueryRow(ctx,
		"SELECT sp_ip_is_banned($1)", addr).Scan(&until)
	if err != nil {
		return nil, wrapErr(err)
	}
	return until, nil
}
