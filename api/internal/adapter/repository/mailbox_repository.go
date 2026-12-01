package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	model "github.com/dn2182/MailDatos/api/internal/domain"
)

// AutoreplyCheckAndMark returns the autoreply due for this sender (subject +
// body) and marks the sender as replied-to, or ok=false when none is due
// (disabled, outside the date window, or still within the per-sender cooldown).
func (s *Store) AutoreplyCheckAndMark(ctx context.Context, mailboxID uuid.UUID, sender string) (subject, body string, ok bool, err error) {
	err = s.pool.QueryRow(ctx,
		"SELECT subject, body FROM sp_autoreply_check_and_mark($1, $2)",
		mailboxID, sender).Scan(&subject, &body)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", false, nil
	}
	if err != nil {
		return "", "", false, wrapErr(err)
	}
	return subject, body, true, nil
}

// AutoreplyGet returns the mailbox autoreply, or a zero-valued (disabled) row
// when none has ever been set.
func (s *Store) AutoreplyGet(ctx context.Context, mailboxID uuid.UUID) (*model.AutoreplyRow, error) {
	var a model.AutoreplyRow
	err := s.pool.QueryRow(ctx,
		"SELECT enabled, subject, body, starts_at, ends_at FROM sp_autoreply_get($1)",
		mailboxID).Scan(&a.Enabled, &a.Subject, &a.Body, &a.StartsAt, &a.EndsAt)
	if err != nil {
		if errors.Is(wrapErr(err), model.ErrNotFound) {
			return &model.AutoreplyRow{}, nil
		}
		return nil, wrapErr(err)
	}
	return &a, nil
}

func (s *Store) AutoreplyUpsert(ctx context.Context, mailboxID uuid.UUID, enabled bool, subject, body string, startsAt, endsAt *time.Time) error {
	_, err := s.pool.Exec(ctx,
		"SELECT sp_autoreply_upsert($1, $2, $3, $4, $5, $6)",
		mailboxID, enabled, subject, body, startsAt, endsAt)
	return wrapErr(err)
}

// FolderCreate creates a user folder in a mailbox and returns its id.
func (s *Store) FolderCreate(ctx context.Context, mailboxID uuid.UUID, name string) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.pool.QueryRow(ctx,
		`SELECT sp_folder_create($1, $2)`, mailboxID, name).Scan(&id)
	return id, wrapErr(err)
}

// FolderExpunge permanently removes \Deleted messages from a folder, reclaims
// their storage, and returns the expunged UIDs in ascending order.
func (s *Store) FolderExpunge(ctx context.Context, folderID uuid.UUID) ([]int64, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT * FROM sp_folder_expunge($1)`, folderID)
	if err != nil {
		return nil, wrapErr(err)
	}
	defer rows.Close()

	out := []int64{}
	for rows.Next() {
		var uid int64
		if err := rows.Scan(&uid); err != nil {
			return nil, wrapErr(err)
		}
		out = append(out, uid)
	}
	return out, wrapErr(rows.Err())
}

// FolderList returns the folders of a mailbox with message counts.
func (s *Store) FolderList(ctx context.Context, mailboxID uuid.UUID) ([]model.FolderRow, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, name, special_use, uidvalidity, uidnext, total_count, unseen_count
		 FROM sp_folder_list($1)`, mailboxID)
	if err != nil {
		return nil, wrapErr(err)
	}
	defer rows.Close()

	out := []model.FolderRow{}
	for rows.Next() {
		var f model.FolderRow
		if err := rows.Scan(&f.ID, &f.Name, &f.SpecialUse, &f.UIDValidity,
			&f.UIDNext, &f.TotalCount, &f.UnseenCount); err != nil {
			return nil, wrapErr(err)
		}
		out = append(out, f)
	}
	return out, wrapErr(rows.Err())
}

// MessageGetRaw returns the raw RFC822 bytes of a message identified by its
// folder + UID. Returns model.ErrNotFound when no such message exists.
func (s *Store) MessageGetRaw(ctx context.Context, folderID uuid.UUID, uid int64) ([]byte, error) {
	var raw []byte
	err := s.pool.QueryRow(ctx,
		`SELECT sp_message_get_raw($1, $2)`, folderID, uid).Scan(&raw)
	if err != nil {
		return nil, wrapErr(err)
	}
	if raw == nil {
		return nil, model.ErrNotFound
	}
	return raw, nil
}

// MessageInsert stores a message into a folder, claiming the next UID and
// enforcing storage quota (and, when CountReceived, the daily receive limit).
// Returns the assigned UID and whether the same-folder Message-ID dedup guard
// short-circuited the insert (wasDedup — only possible when Deduplicate is set).
func (s *Store) MessageInsert(ctx context.Context, p model.MessageInsertParams) (uid int64, wasDedup bool, err error) {
	err = s.pool.QueryRow(ctx,
		`SELECT uid, was_dedup FROM sp_message_insert($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		p.FolderID, p.Raw, p.MessageID, p.Subject, p.FromAddr, p.ToAddrs,
		p.InternalDate, p.FlagSeen, p.FlagDraft, p.CountReceived, p.Deduplicate, true).Scan(&uid, &wasDedup)
	return uid, wasDedup, wrapErr(err)
}

func (s *Store) MessageAppend(ctx context.Context, p model.MessageInsertParams, answered, flagged, deleted bool, keywords []string) (int64, error) {
	var uid int64
	err := s.pool.QueryRow(ctx, `SELECT sp_message_append($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,
		p.FolderID, p.Raw, p.MessageID, p.Subject, p.FromAddr, p.ToAddrs, p.InternalDate,
		p.FlagSeen, p.FlagDraft, answered, flagged, deleted, keywords).Scan(&uid)
	return uid, wrapErr(err)
}

// MessageList returns messages in a folder within the UID range [uidFrom, uidTo]
// (uidTo nil = open-ended), ordered by UID.
func (s *Store) MessageList(ctx context.Context, folderID uuid.UUID, uidFrom int64, uidTo *int64, limit int) ([]model.MessageRow, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, uid, message_id, subject, from_addr, to_addrs, internal_date,
		        size_bytes, flag_seen, flag_answered, flag_flagged, flag_deleted,
		        flag_draft, keywords
		 FROM sp_message_list($1, $2, $3, $4)`, folderID, uidFrom, uidTo, limit)
	if err != nil {
		return nil, wrapErr(err)
	}
	defer rows.Close()

	out := []model.MessageRow{}
	for rows.Next() {
		var m model.MessageRow
		if err := rows.Scan(&m.ID, &m.UID, &m.MessageID, &m.Subject, &m.FromAddr,
			&m.ToAddrs, &m.InternalDate, &m.SizeBytes, &m.FlagSeen, &m.FlagAnswered,
			&m.FlagFlagged, &m.FlagDeleted, &m.FlagDraft, &m.Keywords); err != nil {
			return nil, wrapErr(err)
		}
		out = append(out, m)
	}
	return out, wrapErr(rows.Err())
}

// MessageMove moves a message to another folder, assigning it a fresh UID
// there, and returns the new UID. Returns model.ErrNotFound when the source message
// or the destination folder does not exist.
func (s *Store) MessageMove(ctx context.Context, srcFolderID uuid.UUID, uid int64, dstFolderID uuid.UUID) (int64, error) {
	var newUID int64
	err := s.pool.QueryRow(ctx,
		`SELECT sp_message_move($1, $2, $3)`, srcFolderID, uid, dstFolderID).Scan(&newUID)
	return newUID, wrapErr(err)
}

// MessageSearch returns the UIDs of messages in a folder whose subject, from
// address, or any to address matches the query (substring, case-insensitive),
// ordered by UID and capped at limit.
func (s *Store) MessageSearch(ctx context.Context, folderID uuid.UUID, query string, limit int) ([]int64, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT uid FROM sp_message_search($1, $2, $3)`, folderID, query, limit)
	if err != nil {
		return nil, wrapErr(err)
	}
	defer rows.Close()

	out := []int64{}
	for rows.Next() {
		var uid int64
		if err := rows.Scan(&uid); err != nil {
			return nil, wrapErr(err)
		}
		out = append(out, uid)
	}
	return out, wrapErr(rows.Err())
}

// MessageSetFlags updates the system-flag booleans and keyword array of a
// message. Nil boolean pointers leave that flag unchanged; a nil keywords
// slice leaves the keywords unchanged.
func (s *Store) MessageSetFlags(ctx context.Context, folderID uuid.UUID, uid int64,
	seen, answered, flagged, deleted, draft *bool, keywords []string) error {
	_, err := s.pool.Exec(ctx,
		`SELECT sp_message_set_flags($1, $2, $3, $4, $5, $6, $7, $8)`,
		folderID, uid, seen, answered, flagged, deleted, draft, keywords)
	return wrapErr(err)
}
