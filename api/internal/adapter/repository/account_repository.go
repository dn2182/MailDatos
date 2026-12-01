package repository

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	model "github.com/dn2182/MailDatos/api/internal/domain"
)

// AccountAccessInfo returns the mailbox domain and administrator flag used by
// domain-admin authorization checks.
func (s *Store) AccountAccessInfo(ctx context.Context, id uuid.UUID) (*model.AccountAccessInfoRow, error) {
	row := &model.AccountAccessInfoRow{}
	err := s.pool.QueryRow(ctx,
		"SELECT domain_id, is_admin FROM sp_account_access_info($1)", id).
		Scan(&row.DomainID, &row.IsAdmin)
	if err != nil {
		return nil, wrapErr(err)
	}
	return row, nil
}

// AccountCanSendAs reports whether the account may use local@domain as its
// From address (its own address, incl. via domain alias, or an exact alias
// pointing at it; catch-all grants nothing).
func (s *Store) AccountCanSendAs(ctx context.Context, accountID uuid.UUID, localPart, domain string) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx,
		"SELECT sp_account_can_send_as($1, $2, $3)",
		accountID, localPart, domain).Scan(&ok)
	return ok, wrapErr(err)
}

// AccountCreate creates a unified account: email-first, dormant (no mailbox
// presence) until its domain is hosted, unless it is an admin. Folders are
// created immediately when the domain is already hosted.
// adminDomainID scopes an admin to one domain (nil = super admin).
func (s *Store) AccountCreate(ctx context.Context, email, passwordHash, displayName string, isAdmin bool, quotaGB float64, adminDomainID *uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.pool.QueryRow(ctx,
		"SELECT sp_account_create($1, $2, $3, $4, $5, $6)",
		email, passwordHash, displayName, isAdmin, quotaGB, adminDomainID).Scan(&id)
	return id, wrapErr(err)
}

// AccountCreateWithAliases creates a mailbox-bound account and its initial
// aliases in one transaction; any address conflict (mailbox, alias, or
// group) rolls the whole create back with a typed error naming the
// offending address.
func (s *Store) AccountCreateWithAliases(ctx context.Context, domainID uuid.UUID, localPart, passwordHash, displayName string, quotaGB float64, aliases []model.AccountAlias) (uuid.UUID, error) {
	type aliasRecord struct {
		LocalPart string    `json:"local_part"`
		DomainID  uuid.UUID `json:"domain_id"`
	}
	records := make([]aliasRecord, len(aliases))
	for i, a := range aliases {
		records[i] = aliasRecord{a.LocalPart, a.DomainID}
	}
	raw, err := json.Marshal(records)
	if err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	err = s.pool.QueryRow(ctx,
		"SELECT sp_account_create_with_aliases($1, $2, $3, $4, $5, $6)",
		domainID, localPart, passwordHash, displayName, quotaGB, raw).Scan(&id)
	return id, wrapErr(err)
}

// AccountDelete permanently removes an account and its owned data. Refuses
// (MD_LAST_ACTIVE_ADMIN) when it would leave no active admin.
func (s *Store) AccountDelete(ctx context.Context, id uuid.UUID) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_account_delete($1)", id)
	return wrapErr(err)
}

// AccountDomain returns the domain an account's mailbox lives on (nil for a
// dormant panel-only account). Backs the domain-admin ownership checks on
// per-mailbox endpoints.
func (s *Store) AccountDomain(ctx context.Context, id uuid.UUID) (*uuid.UUID, error) {
	var domainID *uuid.UUID
	err := s.pool.QueryRow(ctx, "SELECT sp_account_domain($1)", id).Scan(&domainID)
	if err != nil {
		return nil, wrapErr(err)
	}
	return domainID, nil
}

// AccountGetAuth looks up a mailbox-bound account by local part + domain for
// SMTP/IMAP authentication. Returns model.ErrNotFound when no such account exists.
func (s *Store) AccountGetAuth(ctx context.Context, localPart, domain string) (*model.AccountAuth, error) {
	var m model.AccountAuth
	err := s.pool.QueryRow(ctx,
		`SELECT id, password_hash, is_active, domain_active
		 FROM sp_account_get_auth($1, $2)`, localPart, domain).Scan(
		&m.ID, &m.PasswordHash, &m.IsActive, &m.DomainActive)
	if err != nil {
		return nil, wrapErr(err)
	}
	return &m, nil
}

func (s *Store) AccountGetByEmail(ctx context.Context, email string) (*model.AccountAuthRow, error) {
	var a model.AccountAuthRow
	err := s.pool.QueryRow(ctx,
		"SELECT id, email, password_hash, display_name, is_admin, admin_domain_id, is_active FROM sp_account_get_by_email($1)",
		email).Scan(&a.ID, &a.Email, &a.PasswordHash, &a.DisplayName, &a.IsAdmin, &a.AdminDomainID, &a.IsActive)
	if err != nil {
		return nil, wrapErr(err)
	}
	return &a, nil
}

// AccountList returns accounts, optionally filtered by domain (nil = all) and
// to admins only. Dormant accounts (no domain_id) are included unless
// domainID is set, since a dormant account matches no domain filter.
func (s *Store) AccountList(ctx context.Context, domainID *uuid.UUID, adminsOnly bool) ([]model.AccountRow, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, email, domain_id, domain_name, local_part, display_name, quota_gb, used_gb,
		        forward_to, forward_keep_copy, daily_send_limit, daily_receive_limit,
		        max_message_mb, sent_today, received_today, last_login_at, is_active, is_admin,
		        admin_domain_id, admin_domain_name, created_at
		 FROM sp_account_list($1, $2)`, domainID, adminsOnly)
	if err != nil {
		return nil, wrapErr(err)
	}
	defer rows.Close()

	out := []model.AccountRow{}
	for rows.Next() {
		var a model.AccountRow
		if err := rows.Scan(&a.ID, &a.Email, &a.DomainID, &a.DomainName, &a.LocalPart, &a.DisplayName,
			&a.QuotaGB, &a.UsedGB, &a.ForwardTo, &a.ForwardKeepCopy, &a.DailySendLimit,
			&a.DailyReceiveLimit, &a.MaxMessageMB, &a.SentToday, &a.ReceivedToday,
			&a.LastLoginAt, &a.IsActive, &a.IsAdmin, &a.AdminDomainID, &a.AdminDomainName, &a.CreatedAt); err != nil {
			return nil, wrapErr(err)
		}
		out = append(out, a)
	}
	return out, wrapErr(rows.Err())
}

// AccountSetActive activates or deactivates an account. The proc refuses to
// deactivate the last active admin.
func (s *Store) AccountSetActive(ctx context.Context, id uuid.UUID, active bool) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_account_set_active($1, $2)", id, active)
	return wrapErr(err)
}

// AccountSetAdmin promotes a mailbox user to admin (adminDomainID nil = super,
// set = domain admin) or demotes an admin to a regular user — the mailbox is
// preserved either way. Demotion refuses (MD_LAST_ACTIVE_ADMIN) to remove the
// last active super admin and revokes the account's panel sessions.
func (s *Store) AccountSetAdmin(ctx context.Context, id uuid.UUID, isAdmin bool, adminDomainID *uuid.UUID) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_account_set_admin($1, $2, $3)", id, isAdmin, adminDomainID)
	return wrapErr(err)
}

// AccountSetAdminScope changes an admin's scope: nil = super admin (all
// domains); set = domain admin restricted to that one domain. Refuses
// (MD_LAST_ACTIVE_ADMIN) to scope down the last active super admin.
func (s *Store) AccountSetAdminScope(ctx context.Context, id uuid.UUID, domainID *uuid.UUID) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_account_set_admin_scope($1, $2)", id, domainID)
	return wrapErr(err)
}

// AccountSetForward sets the forwarding address (empty clears it) and the
// keep-copy flag.
func (s *Store) AccountSetForward(ctx context.Context, id uuid.UUID, forwardTo string, keepCopy bool) error {
	_, err := s.pool.Exec(ctx,
		"SELECT sp_account_set_forward($1, $2, $3)", id, forwardTo, keepCopy)
	return wrapErr(err)
}

// AccountSetLimits updates daily send/receive limits and max message size.
// A nil pointer leaves that limit unchanged; a value of 0 means unlimited.
func (s *Store) AccountSetLimits(ctx context.Context, id uuid.UUID, dailySend, dailyReceive, maxMessageMB *int) error {
	_, err := s.pool.Exec(ctx,
		"SELECT sp_account_set_limits($1, $2, $3, $4)",
		id, dailySend, dailyReceive, maxMessageMB)
	return wrapErr(err)
}

func (s *Store) AccountSetPassword(ctx context.Context, id uuid.UUID, passwordHash string) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_account_set_password($1, $2)", id, passwordHash)
	return wrapErr(err)
}

func (s *Store) AccountSetQuota(ctx context.Context, id uuid.UUID, quotaGB float64) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_account_set_quota($1, $2)", id, quotaGB)
	return wrapErr(err)
}

func (s *Store) AccountStats(ctx context.Context, accountID uuid.UUID, days int) ([]model.AccountStatRow, error) {
	rows, err := s.pool.Query(ctx,
		"SELECT day, sent_count, received_count FROM sp_account_stats($1, $2)",
		accountID, days)
	if err != nil {
		return nil, wrapErr(err)
	}
	defer rows.Close()

	out := []model.AccountStatRow{}
	for rows.Next() {
		var st model.AccountStatRow
		if err := rows.Scan(&st.Day, &st.SentCount, &st.ReceivedCount); err != nil {
			return nil, wrapErr(err)
		}
		out = append(out, st)
	}
	return out, wrapErr(rows.Err())
}

func (s *Store) AccountTouchLogin(ctx context.Context, id uuid.UUID) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_account_touch_login($1)", id)
	return wrapErr(err)
}

// AccountUpdate sets an account's display name.
func (s *Store) AccountUpdate(ctx context.Context, id uuid.UUID, displayName string) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_account_update($1, $2)", id, displayName)
	return wrapErr(err)
}
