package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	model "github.com/dn2182/MailDatos/api/internal/domain"
)

// OutboundClaimBatch atomically claims up to limit queued messages (FOR UPDATE
// SKIP LOCKED), flipping them to 'sending' so concurrent workers are safe.
func (s *Store) OutboundClaimBatch(ctx context.Context, limit int) ([]model.ClaimedMessage, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, mailbox_id, from_addr, to_addrs, subject, raw, attempts
		 FROM sp_outbound_claim_batch($1)`, limit)
	if err != nil {
		return nil, wrapErr(err)
	}
	defer rows.Close()

	out := []model.ClaimedMessage{}
	for rows.Next() {
		var m model.ClaimedMessage
		if err := rows.Scan(&m.ID, &m.MailboxID, &m.FromAddr, &m.ToAddrs,
			&m.Subject, &m.Raw, &m.Attempts); err != nil {
			return nil, wrapErr(err)
		}
		out = append(out, m)
	}
	return out, wrapErr(rows.Err())
}

// OutboundDefer sets a claimed direct-transport message back to 'queued' with
// a backoff timestamp — the direct-mode retry path (sp_outbound_mark_failed
// stays the resend-mode path).
func (s *Store) OutboundDefer(ctx context.Context, id uuid.UUID, errMsg string, nextAttemptAt time.Time) error {
	_, err := s.pool.Exec(ctx,
		"SELECT sp_outbound_defer($1, $2, $3)", id, errMsg, nextAttemptAt)
	return wrapErr(err)
}

// OutboundEnqueue queues a raw MIME message for delivery, enforcing the
// mailbox's daily send limit and max_message_mb (MD_SEND_LIMIT_EXCEEDED /
// MD_MESSAGE_TOO_LARGE → typed errors).
func (s *Store) OutboundEnqueue(ctx context.Context, mailboxID uuid.UUID, fromAddr string, toAddrs []string, subject string, raw []byte) (uuid.UUID, error) {
	var id uuid.UUID
	err := s.pool.QueryRow(ctx,
		"SELECT sp_outbound_enqueue($1, $2, $3, $4, $5)",
		mailboxID, fromAddr, toAddrs, subject, raw).Scan(&id)
	return id, wrapErr(err)
}

func (s *Store) OutboundSubmit(ctx context.Context, mailboxID uuid.UUID, fromAddr string, toAddrs []string, subject string, raw []byte, messageID string) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_outbound_submit($1, $2, $3, $4, $5, $6)",
		mailboxID, fromAddr, toAddrs, subject, raw, messageID)
	return wrapErr(err)
}

// OutboundList returns queued/sent/failed messages, optionally filtered by
// status. A nil status returns all statuses.
// domainID restricts to messages sent by mailboxes on that domain (nil = all).
func (s *Store) OutboundList(ctx context.Context, status *string, limit int, domainID *uuid.UUID) ([]model.OutboundRow, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, mailbox_id, from_addr, to_addrs, subject, status, transport,
		        resend_email_id, attempts, last_error, queued_at, sent_at
		 FROM sp_outbound_list($1, $2, $3)`, status, limit, domainID)
	if err != nil {
		return nil, wrapErr(err)
	}
	defer rows.Close()

	out := []model.OutboundRow{}
	for rows.Next() {
		var m model.OutboundRow
		if err := rows.Scan(&m.ID, &m.MailboxID, &m.FromAddr, &m.ToAddrs,
			&m.Subject, &m.Status, &m.Transport, &m.ResendEmailID, &m.Attempts,
			&m.LastError, &m.QueuedAt, &m.SentAt); err != nil {
			return nil, wrapErr(err)
		}
		out = append(out, m)
	}
	return out, wrapErr(rows.Err())
}

// OutboundMarkFailed records a delivery error; the message is requeued for
// retry until maxAttempts, then failed permanently.
func (s *Store) OutboundMarkFailed(ctx context.Context, id uuid.UUID, errMsg string, maxAttempts int) error {
	_, err := s.pool.Exec(ctx,
		"SELECT sp_outbound_mark_failed($1, $2, $3)", id, errMsg, maxAttempts)
	return wrapErr(err)
}

// OutboundMarkSent records a successful send and stamps the transport used.
// resendEmailID is the Resend send id for later delivery-status webhook
// correlation (nil for direct/local transport, which have none).
func (s *Store) OutboundMarkSent(ctx context.Context, id uuid.UUID, resendEmailID *string, transport string) error {
	_, err := s.pool.Exec(ctx,
		"SELECT sp_outbound_mark_sent($1, $2, $3)", id, resendEmailID, transport)
	return wrapErr(err)
}

// domainID guards domain-admin calls: rows only come back when the message
// was sent by a mailbox on that domain (nil = no restriction).
func (s *Store) OutboundRcptList(ctx context.Context, outboundID uuid.UUID, domainID *uuid.UUID) ([]model.OutboundRcptRow, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT rcpt, status, attempts, last_code, last_error, updated_at
		 FROM sp_outbound_rcpt_list($1, $2)`, outboundID, domainID)
	if err != nil {
		return nil, wrapErr(err)
	}
	defer rows.Close()

	out := []model.OutboundRcptRow{}
	for rows.Next() {
		var r model.OutboundRcptRow
		if err := rows.Scan(&r.Rcpt, &r.Status, &r.Attempts, &r.LastCode, &r.LastError, &r.UpdatedAt); err != nil {
			return nil, wrapErr(err)
		}
		out = append(out, r)
	}
	return out, wrapErr(rows.Err())
}

// OutboundRcptSeed creates the per-recipient rows for a direct-transport
// send. Idempotent (ON CONFLICT DO NOTHING) so a retried claim never
// duplicates rows.
func (s *Store) OutboundRcptSeed(ctx context.Context, outboundID uuid.UUID, rcpts []string) error {
	_, err := s.pool.Exec(ctx,
		"SELECT sp_outbound_rcpt_seed($1, $2)", outboundID, rcpts)
	return wrapErr(err)
}

// OutboundRcptUpdate records one recipient's outcome for a direct-transport
// attempt: status is one of pending/sent/deferred/bounced, code is the
// remote SMTP reply code (nil when not available, e.g. a connection failure).
func (s *Store) OutboundRcptUpdate(ctx context.Context, outboundID uuid.UUID, rcpt, status string, code *int, errMsg string) error {
	_, err := s.pool.Exec(ctx,
		"SELECT sp_outbound_rcpt_update($1, $2, $3, $4, $5)",
		outboundID, rcpt, status, code, errMsg)
	return wrapErr(err)
}

// OutboundRequeue re-queues a failed/bounced message for an admin retry. It
// returns false when the message is not in a retryable state.
// domainID guards domain-admin calls: when set, only a message sent by a
// mailbox on that domain is retried.
func (s *Store) OutboundRequeue(ctx context.Context, id uuid.UUID, domainID *uuid.UUID) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx,
		"SELECT sp_outbound_requeue($1, $2)", id, domainID).Scan(&ok)
	return ok, wrapErr(err)
}

// OutboundSetDeliveryStatus applies a Resend delivery webhook (email.delivered
// / email.bounced) to the matching outbound message by its resend_email_id.
func (s *Store) OutboundSetDeliveryStatus(ctx context.Context, resendEmailID, status string) error {
	_, err := s.pool.Exec(ctx,
		"SELECT sp_outbound_set_delivery_status($1, $2)", resendEmailID, status)
	return wrapErr(err)
}

// OutboundSetRecipients narrows a message's recipient list to the ones still
// awaiting external transport, after its locally-hosted recipients were
// delivered in-process — so a retry can never re-deliver the local ones.
func (s *Store) OutboundSetRecipients(ctx context.Context, id uuid.UUID, toAddrs []string) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_outbound_set_recipients($1, $2)", id, toAddrs)
	return wrapErr(err)
}

func (s *Store) OutboundSplitBlind(ctx context.Context, id uuid.UUID) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_outbound_split_blind($1)", id)
	return wrapErr(err)
}
