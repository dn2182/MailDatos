package domain

import (
	"time"

	"github.com/google/uuid"
)

type BanRow struct {
	ID          int64
	IP          string
	Reason      string
	Source      string
	FailCount   *int
	BannedAt    time.Time
	BannedUntil *time.Time
	LiftedAt    *time.Time
}

type AccountStatRow struct {
	Day           time.Time
	SentCount     int
	ReceivedCount int
}

// AdminDomainID: nil = super admin (all domains); set = domain admin
// restricted to that domain.
type SessionRow struct {
	AccountID     uuid.UUID
	IsAdmin       bool
	AdminDomainID *uuid.UUID
	DisplayName   string
	IsActive      bool
}

// AccountAuth is the authentication record for a full mailbox address. Hash
// verification (Argon2id) happens in the auth package, not in SQL. Dormant
// accounts never match (the proc joins through domains), so IMAP/SMTP
// behavior is unchanged for existing mailbox accounts.
type AccountAuth struct {
	ID           uuid.UUID
	PasswordHash string
	IsActive     bool
	DomainActive bool
}

// AccountAuthRow is the login lookup record for any account (admin or not,
// dormant or with a mailbox).
type AccountAuthRow struct {
	ID            uuid.UUID
	Email         string
	PasswordHash  string
	DisplayName   string
	IsAdmin       bool
	AdminDomainID *uuid.UUID
	IsActive      bool
}

type AccountAccessInfoRow struct {
	DomainID *uuid.UUID
	IsAdmin  bool
}

type AuthAttemptRow struct {
	ID          int64
	IP          string
	Protocol    string
	Username    *string
	Success     bool
	AttemptedAt time.Time
}

// AccountRow is a unified account: DomainID/DomainName/LocalPart are nil for
// a dormant account (panel-only, no mailbox presence yet).
type AccountRow struct {
	ID                uuid.UUID
	Email             string
	DomainID          *uuid.UUID
	DomainName        *string
	LocalPart         *string
	DisplayName       string
	QuotaGB           float64
	UsedGB            float64
	ForwardTo         *string
	ForwardKeepCopy   bool
	DailySendLimit    int
	DailyReceiveLimit int
	MaxMessageMB      int
	SentToday         int
	ReceivedToday     int
	LastLoginAt       *time.Time
	IsActive          bool
	IsAdmin           bool
	AdminDomainID     *uuid.UUID
	AdminDomainName   *string
	CreatedAt         time.Time
}

// AccountAlias is one entry of the aliases array taken by
// sp_account_create_with_aliases: an address on DomainID that resolves to
// the new account.
type AccountAlias struct {
	LocalPart string
	DomainID  uuid.UUID
}

// ActiveBan is one entry of the ban set warmed into the in-memory cache.
type ActiveBan struct {
	IP          string
	BannedUntil time.Time // permanent bans map to a far-future time
}
