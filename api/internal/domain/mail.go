package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type FolderRow struct {
	ID          uuid.UUID
	Name        string
	SpecialUse  *string
	UIDValidity int64
	UIDNext     int64
	TotalCount  int64
	UnseenCount int64
}

// MessageRow is a message's metadata (no body) within a folder.
type MessageRow struct {
	ID           uuid.UUID
	UID          int64
	MessageID    *string
	Subject      *string
	FromAddr     *string
	ToAddrs      []string
	InternalDate time.Time
	SizeBytes    int
	FlagSeen     bool
	FlagAnswered bool
	FlagFlagged  bool
	FlagDeleted  bool
	FlagDraft    bool
	Keywords     []string
}

type AutoreplyRow struct {
	Enabled  bool
	Subject  string
	Body     string
	StartsAt *time.Time
	EndsAt   *time.Time
}

type GroupRow struct {
	ID          uuid.UUID
	DomainID    uuid.UUID
	DomainName  string
	LocalPart   string
	DisplayName string
	IsActive    bool
	MemberCount int64
	CreatedAt   time.Time
}

// GroupDetailRow mirrors sp_group_get; Members is the jsonb array of
// {mailbox_id, local_part, display_name, is_active, forward_to,
// forward_keep_copy, added_at} built by the proc.
type GroupDetailRow struct {
	ID          uuid.UUID
	DomainID    uuid.UUID
	DomainName  string
	LocalPart   string
	DisplayName string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Members     json.RawMessage
}

type AliasRow struct {
	ID              uuid.UUID
	DomainID        uuid.UUID
	DomainName      string
	LocalPart       string
	TargetMailboxID *uuid.UUID
	TargetMailbox   *string
	TargetExternal  *string
	IsActive        bool
}

// ResolveTarget is one delivery destination for an inbound recipient. Kind is
// "mailbox" (store locally in MailboxID's INBOX) or "external" (forward to
// ExternalAddr via Resend). Exactly one of MailboxID / ExternalAddr is set.
type ResolveTarget struct {
	Kind         string
	MailboxID    *uuid.UUID
	ExternalAddr *string
}

// MessageInsertParams carries the arguments for sp_message_insert.
type MessageInsertParams struct {
	FolderID      uuid.UUID
	Raw           []byte
	MessageID     string
	Subject       string
	FromAddr      string
	ToAddrs       []string
	InternalDate  time.Time
	FlagSeen      bool
	FlagDraft     bool
	CountReceived bool
	// Deduplicate skips the insert (returning the existing UID) when a message
	// with the same MessageID landed in this folder within the last 24h —
	// cutover insurance for a sender retry arriving via two doors at once.
	Deduplicate bool
}
