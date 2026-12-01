package response

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type DomainDetail struct {
	ID               uuid.UUID       `json:"id"`
	Name             string          `json:"name"`
	AliasOf          *uuid.UUID      `json:"alias_of"`
	AliasOfName      *string         `json:"alias_of_name"`
	Transport        string          `json:"transport"`
	ResendDomainID   *string         `json:"resend_domain_id"`
	OutboundStatus   string          `json:"outbound_status"`
	InboundStatus    string          `json:"inbound_status"`
	DNSOk            bool            `json:"dns_ok"`
	DNSLastCheckedAt *time.Time      `json:"dns_last_checked_at"`
	IsActive         bool            `json:"is_active"`
	MailboxCount     int64           `json:"mailbox_count"`
	CreatedAt        time.Time       `json:"created_at"`
	DNSResults       json.RawMessage `json:"dns_results" swaggertype:"object"`
} // @name handlers.domainDetail

type BanCreateResponse struct {
	BannedUntil *time.Time `json:"banned_until"`
} // @name handlers.banCreateResponse

type ResendSettingsResponse struct {
	WebhookSecretConfigured bool   `json:"webhook_secret_configured"`
	WebhookSecretSource     string `json:"webhook_secret_source"`
} // @name handlers.resendSettingsResponse

type ResendUpdateResponse struct {
	Saved bool `json:"saved"`
} // @name handlers.resendUpdateResponse

type LoginResponse struct {
	Token           string  `json:"token"` // API clients; the browser UI deliberately does not persist it.
	DisplayName     string  `json:"display_name"`
	IsAdmin         bool    `json:"is_admin"`
	AdminDomainID   *string `json:"admin_domain_id"`   // nil = super admin
	AdminDomainName *string `json:"admin_domain_name"` // for display ("acme.com admin")
	WebmailURL      string  `json:"webmail_url"`       // "" = webmail not installed
} // @name handlers.loginResponse

type Record struct {
	Record   string `json:"record"`
	Type     string `json:"type"`
	Name     string `json:"name"`
	Value    string `json:"value"`
	Priority string `json:"priority"`
	Status   string `json:"status"`
} // @name resend.Record
