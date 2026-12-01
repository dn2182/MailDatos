package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	model "github.com/dn2182/MailDatos/api/internal/domain"
)

// WebhookListRecent returns the most recent webhook events, newest first.
func (s *Store) WebhookListRecent(ctx context.Context, limit int) ([]model.WebhookEventRow, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, event_id, event_type, processed, error, received_at
		 FROM sp_webhook_list_recent($1)`, limit)
	if err != nil {
		return nil, wrapErr(err)
	}
	defer rows.Close()

	out := []model.WebhookEventRow{}
	for rows.Next() {
		var e model.WebhookEventRow
		if err := rows.Scan(&e.ID, &e.EventID, &e.EventType, &e.Processed,
			&e.Error, &e.ReceivedAt); err != nil {
			return nil, wrapErr(err)
		}
		out = append(out, e)
	}
	return out, wrapErr(rows.Err())
}

// WebhookMarkProcessed marks a recorded webhook event processed; a non-empty
// errMsg records a processing failure instead.
func (s *Store) WebhookMarkProcessed(ctx context.Context, id uuid.UUID, errMsg string) error {
	var errArg *string
	if errMsg != "" {
		errArg = &errMsg
	}
	_, err := s.pool.Exec(ctx,
		"SELECT sp_webhook_mark_processed($1, $2)", id, errArg)
	return wrapErr(err)
}

// WebhookRecord idempotently records an incoming webhook event. It returns the
// new event's id, or an existing unprocessed event's id so a provider retry can
// attempt processing again. It returns nil only for an already-completed event.
func (s *Store) WebhookRecord(ctx context.Context, eventID, eventType string, payload json.RawMessage, provider string) (*uuid.UUID, error) {
	var id uuid.UUID
	err := s.pool.QueryRow(ctx,
		"SELECT sp_webhook_record($1, $2, $3, $4)",
		eventID, eventType, payload, provider).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, wrapErr(err)
	}
	return &id, nil
}
