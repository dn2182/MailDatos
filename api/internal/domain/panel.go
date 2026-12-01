package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type DomainDetail struct {
	ID               uuid.UUID
	Name             string
	AliasOf          *uuid.UUID
	AliasOfName      *string
	Transport        string
	ResendDomainID   *string
	OutboundStatus   string
	InboundStatus    string
	DNSOk            bool
	DNSLastCheckedAt *time.Time
	IsActive         bool
	MailboxCount     int64
	CreatedAt        time.Time
	DNSResults       json.RawMessage
}

type BanCreateResponse struct {
	BannedUntil *time.Time
}

type ResendSettingsResponse struct {
	WebhookSecretConfigured bool
	WebhookSecretSource     string
}

type ResendUpdateResponse struct {
	Saved bool
}

type LoginResponse struct {
	Token           string // API clients; the browser UI deliberately does not persist it.
	DisplayName     string
	IsAdmin         bool
	AdminDomainID   *string // nil = super admin
	AdminDomainName *string // for display ("acme.com admin")
	WebmailURL      string  // "" = webmail not installed
}
