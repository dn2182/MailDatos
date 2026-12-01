package request

import (
	"time"

	"github.com/google/uuid"
)

type AdminCreateRequest struct {
	Email       string     `json:"email"`
	Password    string     `json:"password"`
	DisplayName string     `json:"display_name"`
	DomainID    *uuid.UUID `json:"domain_id"` // nil = super admin; set = domain admin for that domain
} // @name handlers.adminCreateRequest

type AdminUpdateRequest struct {
	DisplayName string `json:"display_name"`
} // @name handlers.adminUpdateRequest

type AdminRoleRequest struct {
	IsAdmin  bool       `json:"is_admin"`
	DomainID *uuid.UUID `json:"domain_id"` // admin only: nil = super, set = domain admin
} // @name handlers.adminRoleRequest

type AdminScopeRequest struct {
	DomainID *uuid.UUID `json:"domain_id"` // null = promote to super admin
} // @name handlers.adminScopeRequest

type AliasCreateRequest struct {
	DomainID        uuid.UUID  `json:"domain_id"`
	LocalPart       string     `json:"local_part"`
	TargetMailboxID *uuid.UUID `json:"target_mailbox_id"`
	TargetExternal  *string    `json:"target_external"`
} // @name handlers.aliasCreateRequest

type DkimKeyCreateRequest struct {
	DomainID uuid.UUID `json:"domain_id"`
} // @name handlers.dkimKeyCreateRequest

type DkimKeyUpdateRequest struct {
	Status string `json:"status"`
} // @name handlers.dkimKeyUpdateRequest

type DomainCreateRequest struct {
	Name      string     `json:"name"`
	AliasOfID *uuid.UUID `json:"alias_of_domain_id"`
} // @name handlers.domainCreateRequest

type DomainTransportRequest struct {
	Transport string `json:"transport"`
	// Force skips the server-readiness gate when switching to direct — the
	// operator accepts the deliverability risk. The DKIM-key requirement is
	// never skipped (unsigned direct mail must not leave the box).
	Force bool `json:"force"`
} // @name handlers.domainTransportRequest

type DomainUpdateRequest struct {
	// AliasOf: key absent = leave alias unchanged; present with null =
	// un-alias (become a real domain); present with a uuid = (re)target.
	AliasOf  *uuid.UUID `json:"alias_of"`
	IsActive *bool      `json:"is_active"`
} // @name handlers.domainUpdateRequest

type GroupCreateRequest struct {
	DomainID    uuid.UUID `json:"domain_id"`
	LocalPart   string    `json:"local_part"`
	DisplayName string    `json:"display_name"`
} // @name handlers.groupCreateRequest

type GroupUpdateRequest struct {
	DisplayName *string `json:"display_name"`
	IsActive    *bool   `json:"is_active"`
} // @name handlers.groupUpdateRequest

type GroupMemberRequest struct {
	MailboxID uuid.UUID `json:"mailbox_id"`
} // @name handlers.groupMemberRequest

type MailboxAliasRequest struct {
	LocalPart string    `json:"local_part"`
	DomainID  uuid.UUID `json:"domain_id"`
} // @name handlers.mailboxAliasRequest

type MailboxCreateRequest struct {
	DomainID    uuid.UUID             `json:"domain_id"`
	LocalPart   string                `json:"local_part"`
	Password    string                `json:"password"`
	DisplayName string                `json:"display_name"`
	QuotaGB     *float64              `json:"quota_gb"`
	Aliases     []MailboxAliasRequest `json:"aliases"`
} // @name handlers.mailboxCreateRequest

type MailboxUpdateRequest struct {
	DisplayName string `json:"display_name"`
} // @name handlers.mailboxUpdateRequest

type PasswordRequest struct {
	Password string `json:"password"`
} // @name handlers.passwordRequest

type QuotaRequest struct {
	QuotaGB float64 `json:"quota_gb"`
} // @name handlers.quotaRequest

type LimitsRequest struct {
	DailySendLimit    *int `json:"daily_send_limit"`
	DailyReceiveLimit *int `json:"daily_receive_limit"`
	MaxMessageMB      *int `json:"max_message_mb"`
} // @name handlers.limitsRequest

type ForwardRequest struct {
	ForwardTo string `json:"forward_to"`
	KeepCopy  bool   `json:"keep_copy"`
} // @name handlers.forwardRequest

type ActiveRequest struct {
	IsActive bool `json:"is_active"`
} // @name handlers.activeRequest

type AutoreplyBody struct {
	Enabled  bool       `json:"enabled"`
	Subject  string     `json:"subject"`
	Body     string     `json:"body"`
	StartsAt *time.Time `json:"starts_at"`
	EndsAt   *time.Time `json:"ends_at"`
} // @name handlers.autoreplyBody

type ResendKeyCreateRequest struct {
	Label    string     `json:"label"`
	KeyValue string     `json:"key_value"`
	DomainID *uuid.UUID `json:"domain_id"`
	Status   string     `json:"status"` // active|disabled|revoked; blank defaults to active
} // @name handlers.resendKeyCreateRequest

type ResendKeyUpdateRequest struct {
	Label    *string    `json:"label"`
	KeyValue *string    `json:"key_value"` // nil = leave the stored key unchanged
	DomainID *uuid.UUID `json:"domain_id"`
	Status   *string    `json:"status"` // active|disabled|revoked
} // @name handlers.resendKeyUpdateRequest

type ResendKeyRotateRequest struct {
	KeyValue string `json:"key_value"`
} // @name handlers.resendKeyRotateRequest

type BanCreateRequest struct {
	IP              string `json:"ip"`
	Reason          string `json:"reason"`
	DurationMinutes *int   `json:"duration_minutes"`
} // @name handlers.banCreateRequest

type ResendSettingsRequest struct {
	WebhookSecret *string `json:"webhook_secret"`
} // @name handlers.resendSettingsRequest

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
} // @name handlers.loginRequest
