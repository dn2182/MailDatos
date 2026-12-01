package response

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type DKIMKeyListRow struct {
	ID        uuid.UUID  `json:"id"`
	DomainID  uuid.UUID  `json:"domain_id"`
	Selector  string     `json:"selector"`
	Algorithm string     `json:"algorithm"`
	PublicTXT string     `json:"public_txt"`
	IsActive  bool       `json:"is_active"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	RotatedAt *time.Time `json:"rotated_at,omitempty"`
} // @name db.DKIMKeyListRow

type ResendAPIKeyRow struct {
	ID        uuid.UUID  `json:"id"`
	Label     string     `json:"label"`
	DomainID  *uuid.UUID `json:"domain_id,omitempty"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
} // @name db.ResendAPIKeyRow

type BanRow struct {
	ID          int64      `json:"id"`
	IP          string     `json:"ip"`
	Reason      string     `json:"reason"`
	Source      string     `json:"source"`
	FailCount   *int       `json:"fail_count"`
	BannedAt    time.Time  `json:"banned_at"`
	BannedUntil *time.Time `json:"banned_until"`
	LiftedAt    *time.Time `json:"lifted_at"`
} // @name db.BanRow

type DashboardStats struct {
	DomainsTotal         int64   `json:"domains_total"`
	DomainsVerified      int64   `json:"domains_verified"`
	MailboxesTotal       int64   `json:"mailboxes_total"`
	StorageUsedGB        float64 `json:"storage_used_gb"`
	SentToday            int64   `json:"sent_today"`
	ReceivedToday        int64   `json:"received_today"`
	OutboundQueued       int64   `json:"outbound_queued"`
	OutboundFailed       int64   `json:"outbound_failed"`
	InboundLast24h       int64   `json:"inbound_last_24h"`
	WebhookErrorsLast24h int64   `json:"webhook_errors_last_24h"`
} // @name db.DashboardStats

type AccountStatRow struct {
	Day           time.Time `json:"day"`
	SentCount     int       `json:"sent_count"`
	ReceivedCount int       `json:"received_count"`
} // @name db.AccountStatRow

type AutoreplyRow struct {
	Enabled  bool       `json:"enabled"`
	Subject  string     `json:"subject"`
	Body     string     `json:"body"`
	StartsAt *time.Time `json:"starts_at"`
	EndsAt   *time.Time `json:"ends_at"`
} // @name db.AutoreplyRow

type GroupRow struct {
	ID          uuid.UUID `json:"id"`
	DomainID    uuid.UUID `json:"domain_id"`
	DomainName  string    `json:"domain_name"`
	LocalPart   string    `json:"local_part"`
	DisplayName string    `json:"display_name"`
	IsActive    bool      `json:"is_active"`
	MemberCount int64     `json:"member_count"`
	CreatedAt   time.Time `json:"created_at"`
} // @name db.GroupRow

type GroupDetailRow struct {
	ID          uuid.UUID       `json:"id"`
	DomainID    uuid.UUID       `json:"domain_id"`
	DomainName  string          `json:"domain_name"`
	LocalPart   string          `json:"local_part"`
	DisplayName string          `json:"display_name"`
	IsActive    bool            `json:"is_active"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	Members     json.RawMessage `json:"members" swaggertype:"array,object"`
} // @name db.GroupDetailRow

type AuthAttemptRow struct {
	ID          int64     `json:"id"`
	IP          string    `json:"ip"`
	Protocol    string    `json:"protocol"`
	Username    *string   `json:"username"`
	Success     bool      `json:"success"`
	AttemptedAt time.Time `json:"attempted_at"`
} // @name db.AuthAttemptRow

type AliasRow struct {
	ID              uuid.UUID  `json:"id"`
	DomainID        uuid.UUID  `json:"domain_id"`
	DomainName      string     `json:"domain_name"`
	LocalPart       string     `json:"local_part"`
	TargetMailboxID *uuid.UUID `json:"target_mailbox_id"`
	TargetMailbox   *string    `json:"target_mailbox"`
	TargetExternal  *string    `json:"target_external"`
	IsActive        bool       `json:"is_active"`
} // @name db.AliasRow

type WebhookEventRow struct {
	ID         uuid.UUID `json:"id"`
	EventID    string    `json:"event_id"`
	EventType  string    `json:"event_type"`
	Processed  bool      `json:"processed"`
	Error      *string   `json:"error"`
	ReceivedAt time.Time `json:"received_at"`
} // @name db.WebhookEventRow

type AccountRow struct {
	ID                uuid.UUID  `json:"id"`
	Email             string     `json:"email"`
	DomainID          *uuid.UUID `json:"domain_id"`
	DomainName        *string    `json:"domain_name"`
	LocalPart         *string    `json:"local_part"`
	DisplayName       string     `json:"display_name"`
	QuotaGB           float64    `json:"quota_gb"`
	UsedGB            float64    `json:"used_gb"`
	ForwardTo         *string    `json:"forward_to"`
	ForwardKeepCopy   bool       `json:"forward_keep_copy"`
	DailySendLimit    int        `json:"daily_send_limit"`
	DailyReceiveLimit int        `json:"daily_receive_limit"`
	MaxMessageMB      int        `json:"max_message_mb"`
	SentToday         int        `json:"sent_today"`
	ReceivedToday     int        `json:"received_today"`
	LastLoginAt       *time.Time `json:"last_login_at"`
	IsActive          bool       `json:"is_active"`
	IsAdmin           bool       `json:"is_admin"`
	AdminDomainID     *uuid.UUID `json:"admin_domain_id"`
	AdminDomainName   *string    `json:"admin_domain_name"`
	CreatedAt         time.Time  `json:"created_at"`
} // @name db.AccountRow

type OutboundRcptRow struct {
	Rcpt      string    `json:"rcpt"`
	Status    string    `json:"status"`
	Attempts  int       `json:"attempts"`
	LastCode  *int      `json:"last_code"`
	LastError *string   `json:"last_error"`
	UpdatedAt time.Time `json:"updated_at"`
} // @name db.OutboundRcptRow

type AuditLogRow struct {
	ID           int64           `json:"id"`
	AccountID    *uuid.UUID      `json:"account_id"`
	AccountEmail *string         `json:"account_email"`
	Action       string          `json:"action"`
	Entity       string          `json:"entity"`
	EntityID     *string         `json:"entity_id"`
	Details      json.RawMessage `json:"details" swaggertype:"object"`
	CreatedAt    time.Time       `json:"created_at"`
} // @name db.AuditLogRow

type DomainRow struct {
	ID               uuid.UUID  `json:"id"`
	Name             string     `json:"name"`
	AliasOf          *uuid.UUID `json:"alias_of"`
	AliasOfName      *string    `json:"alias_of_name"`
	Transport        string     `json:"transport"`
	ResendDomainID   *string    `json:"resend_domain_id"`
	OutboundStatus   string     `json:"outbound_status"`
	InboundStatus    string     `json:"inbound_status"`
	DNSOk            bool       `json:"dns_ok"`
	DNSLastCheckedAt *time.Time `json:"dns_last_checked_at"`
	IsActive         bool       `json:"is_active"`
	MailboxCount     int64      `json:"mailbox_count"`
	CreatedAt        time.Time  `json:"created_at"`
} // @name db.DomainRow

type OutboundRow struct {
	ID            uuid.UUID  `json:"id"`
	MailboxID     uuid.UUID  `json:"mailbox_id"`
	FromAddr      string     `json:"from_addr"`
	ToAddrs       []string   `json:"to_addrs"`
	Subject       *string    `json:"subject"`
	Status        string     `json:"status"`
	Transport     *string    `json:"transport"`
	ResendEmailID *string    `json:"resend_email_id"`
	Attempts      int        `json:"attempts"`
	LastError     *string    `json:"last_error"`
	QueuedAt      time.Time  `json:"queued_at"`
	SentAt        *time.Time `json:"sent_at"`
} // @name db.OutboundRow
