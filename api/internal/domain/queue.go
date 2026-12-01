package domain

import (
	"time"

	"github.com/google/uuid"
)

// OutboundRcptRow is one recipient's per-recipient delivery state for a
// direct-transport send (the Queue UI drawer).
type OutboundRcptRow struct {
	Rcpt      string
	Status    string
	Attempts  int
	LastCode  *int
	LastError *string
	UpdatedAt time.Time
}

type OutboundRow struct {
	ID            uuid.UUID
	MailboxID     uuid.UUID
	FromAddr      string
	ToAddrs       []string
	Subject       *string
	Status        string
	Transport     *string
	ResendEmailID *string
	Attempts      int
	LastError     *string
	QueuedAt      time.Time
	SentAt        *time.Time
}

// ClaimedMessage is a message claimed by the worker for delivery.
type ClaimedMessage struct {
	ID        uuid.UUID
	MailboxID uuid.UUID
	FromAddr  string
	ToAddrs   []string
	Subject   *string
	Raw       []byte
	Attempts  int
}
