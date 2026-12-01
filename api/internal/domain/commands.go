package domain

import (
	"time"

	"github.com/google/uuid"
)

type AdminCreateRequest struct {
	Email       string
	Password    string
	DisplayName string
	DomainID    *uuid.UUID // nil = super admin; set = domain admin for that domain
}

type AdminUpdateRequest struct {
	DisplayName string
}

type AdminRoleRequest struct {
	IsAdmin  bool
	DomainID *uuid.UUID // admin only: nil = super, set = domain admin
}

type AdminScopeRequest struct {
	DomainID *uuid.UUID // null = promote to super admin
}

type AliasCreateRequest struct {
	DomainID        uuid.UUID
	LocalPart       string
	TargetMailboxID *uuid.UUID
	TargetExternal  *string
}

type DkimKeyUpdateRequest struct {
	Status string
}

type DomainCreateRequest struct {
	Name      string
	AliasOfID *uuid.UUID
}

type DomainTransportRequest struct {
	Transport string
	// Force skips the server-readiness gate when switching to direct — the
	// operator accepts the deliverability risk. The DKIM-key requirement is
	// never skipped (unsigned direct mail must not leave the box).
	Force bool
}

type DomainUpdateRequest struct {
	// AliasOf: key absent = leave alias unchanged; present with null =
	// un-alias (become a real domain); present with a uuid = (re)target.
	AliasOf  *uuid.UUID
	IsActive *bool
}

type GroupCreateRequest struct {
	DomainID    uuid.UUID
	LocalPart   string
	DisplayName string
}

type GroupUpdateRequest struct {
	DisplayName *string
	IsActive    *bool
}

type GroupMemberRequest struct {
	MailboxID uuid.UUID
}

type MailboxAliasRequest struct {
	LocalPart string
	DomainID  uuid.UUID
}

type MailboxCreateRequest struct {
	DomainID    uuid.UUID
	LocalPart   string
	Password    string
	DisplayName string
	QuotaGB     *float64
	Aliases     []MailboxAliasRequest
}

type MailboxUpdateRequest struct {
	DisplayName string
}

type PasswordRequest struct {
	Password string
}

type QuotaRequest struct {
	QuotaGB float64
}

type LimitsRequest struct {
	DailySendLimit    *int
	DailyReceiveLimit *int
	MaxMessageMB      *int
}

type ForwardRequest struct {
	ForwardTo string
	KeepCopy  bool
}

type ActiveRequest struct {
	IsActive bool
}

type AutoreplyBody struct {
	Enabled  bool
	Subject  string
	Body     string
	StartsAt *time.Time
	EndsAt   *time.Time
}

type ResendKeyCreateRequest struct {
	Label    string
	KeyValue string
	DomainID *uuid.UUID
	Status   string // active|disabled|revoked; blank defaults to active
}

type ResendKeyUpdateRequest struct {
	Label    *string
	KeyValue *string // nil = leave the stored key unchanged
	DomainID *uuid.UUID
	Status   *string // active|disabled|revoked
}

type ResendKeyRotateRequest struct {
	KeyValue string
}

type BanCreateRequest struct {
	IP              string
	Reason          string
	DurationMinutes *int
}

type ResendSettingsRequest struct {
	WebhookSecret *string
}

type LoginRequest struct {
	Email    string
	Password string
}
