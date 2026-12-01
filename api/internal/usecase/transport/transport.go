// Package transport defines the outbound delivery seam the queue worker
// sends through — one interface, two backends (resendsender, direct)
// selected per message by the From-domain's transport.
package transport

import (
	"context"
	"errors"
)

// RcptResult is one envelope recipient's outcome for a send attempt.
type RcptResult struct {
	Rcpt string
	// Status is one of "sent", "deferred", "bounced".
	Status string
	// Code is the remote SMTP reply code, 0 when not available (e.g. a
	// connection-level failure that never reached a reply).
	Code int
	// Error is a human-readable reason, empty on Status == "sent".
	Error string
	// ProviderID is a backend-specific delivery id (the Resend email id, for
	// example) echoed on every result of a batch that shares one; empty when
	// the backend has none (direct transport).
	ProviderID string
}

const (
	StatusSent     = "sent"
	StatusDeferred = "deferred"
	StatusBounced  = "bounced"
)

// Sender delivers one already-composed message to its envelope recipients.
// raw is the full, unsigned MIME message as stored on the outbound queue row;
// implementations that sign (direct) do so internally. A non-nil error means
// the whole send failed before any per-recipient outcome could be determined
// (e.g. no DKIM key configured) — callers must not synthesize per-recipient
// results in that case. Otherwise every entry in rcpts has exactly one
// corresponding RcptResult.
type Sender interface {
	Send(ctx context.Context, envelopeFrom string, rcpts []string, raw []byte) ([]RcptResult, error)
}

// Senders bundles both delivery backends for callers outside the queue
// worker that still need to pick one by domain — the inbound pipeline's
// forward/autoreply transport crossing.
type Senders struct {
	Resend Sender
	Direct Sender
}

// ErrSeparateRecipients asks the queue to give each blind recipient a private
// delivery when there is no visible envelope recipient for Resend's required To.
var ErrSeparateRecipients = errors.New("separate deliveries required for blind recipients")
