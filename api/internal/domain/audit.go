package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type DashboardStats struct {
	DomainsTotal         int64
	DomainsVerified      int64
	MailboxesTotal       int64
	StorageUsedGB        float64
	SentToday            int64
	ReceivedToday        int64
	OutboundQueued       int64
	OutboundFailed       int64
	InboundLast24h       int64
	WebhookErrorsLast24h int64
}

// WebhookEventRow is a row of the webhook-event ledger.
type WebhookEventRow struct {
	ID         uuid.UUID
	EventID    string
	EventType  string
	Processed  bool
	Error      *string
	ReceivedAt time.Time
}

type AuditLogRow struct {
	ID           int64
	AccountID    *uuid.UUID
	AccountEmail *string
	Action       string
	Entity       string
	EntityID     *string
	Details      json.RawMessage
	CreatedAt    time.Time
}
