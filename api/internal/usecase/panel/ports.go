package panel

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/usecase"
)

type PolicyRepository interface {
	AccountAccessInfo(ctx context.Context, id uuid.UUID) (*domain.AccountAccessInfoRow, error)
	AuditAdd(ctx context.Context, accountID uuid.UUID, action, entity, entityID string, details any) error
}
type AdminsRepository interface {
	AccountCreate(ctx context.Context, email, passwordHash, displayName string, isAdmin bool, quotaGB float64, adminDomainID *uuid.UUID) (uuid.UUID, error)
	AccountDelete(ctx context.Context, id uuid.UUID) error
	AccountList(ctx context.Context, domainID *uuid.UUID, adminsOnly bool) ([]domain.AccountRow, error)
	AccountSetActive(ctx context.Context, id uuid.UUID, active bool) error
	AccountSetAdmin(ctx context.Context, id uuid.UUID, isAdmin bool, adminDomainID *uuid.UUID) error
	AccountSetAdminScope(ctx context.Context, id uuid.UUID, domainID *uuid.UUID) error
	AccountSetPassword(ctx context.Context, id uuid.UUID, passwordHash string) error
	AccountUpdate(ctx context.Context, id uuid.UUID, displayName string) error
}
type AliasesRepository interface {
	AliasCreate(ctx context.Context, domainID uuid.UUID, localPart string, targetMailboxID *uuid.UUID, targetExternal *string) (uuid.UUID, error)
	AliasDelete(ctx context.Context, id uuid.UUID, domainID *uuid.UUID) error
	AliasList(ctx context.Context, domainID, mailboxID *uuid.UUID) ([]domain.AliasRow, error)
}
type DashboardRepository interface {
	DashboardStats(ctx context.Context) (*domain.DashboardStats, error)
}
type DKIMRepository interface {
	DKIMKeyCreate(ctx context.Context, domainID uuid.UUID, selector, algorithm, privateKey, publicTXT string) (uuid.UUID, error)
	DKIMKeyDelete(ctx context.Context, id uuid.UUID) error
	DKIMKeyGet(ctx context.Context, id uuid.UUID) (*domain.DKIMKeyListRow, error)
	DKIMKeyList(ctx context.Context, domainID *uuid.UUID) ([]domain.DKIMKeyListRow, error)
	DKIMKeyRotate(ctx context.Context, domainID uuid.UUID, selector, algorithm, privateKey, publicTXT string) (uuid.UUID, error)
	DKIMKeySetStatus(ctx context.Context, id uuid.UUID, status string) error
	DomainGet(ctx context.Context, id uuid.UUID) (*domain.DomainGetRow, error)
}
type DomainsRepository interface {
	AccountList(ctx context.Context, domainID *uuid.UUID, adminsOnly bool) ([]domain.AccountRow, error)
	DKIMKeyGetActive(ctx context.Context, domainID uuid.UUID) (*domain.DKIMKey, error)
	DomainCreate(ctx context.Context, name string, aliasOf *uuid.UUID) (uuid.UUID, error)
	DomainDeactivate(ctx context.Context, id uuid.UUID) error
	DomainDelete(ctx context.Context, id uuid.UUID) error
	DomainGet(ctx context.Context, id uuid.UUID) (*domain.DomainGetRow, error)
	DomainList(ctx context.Context) ([]domain.DomainRow, error)
	DomainSetResend(ctx context.Context, id uuid.UUID, resendDomainID string) error
	DomainSetTransport(ctx context.Context, id uuid.UUID, transport string) error
	DomainUpdateSettings(ctx context.Context, id uuid.UUID, setAlias bool, aliasOf *uuid.UUID, isActive *bool) error
}
type EventsRepository interface {
	WebhookListRecent(ctx context.Context, limit int) ([]domain.WebhookEventRow, error)
}
type GroupsRepository interface {
	GroupCreate(ctx context.Context, domainID uuid.UUID, localPart, displayName string) (uuid.UUID, error)
	GroupDelete(ctx context.Context, id uuid.UUID) error
	GroupGet(ctx context.Context, id uuid.UUID) (*domain.GroupDetailRow, error)
	GroupList(ctx context.Context, domainID *uuid.UUID) ([]domain.GroupRow, error)
	GroupMemberAdd(ctx context.Context, groupID, mailboxID uuid.UUID) error
	GroupMemberRemove(ctx context.Context, groupID, mailboxID uuid.UUID) error
	GroupUpdate(ctx context.Context, id uuid.UUID, displayName *string, isActive *bool) error
}
type MailboxesRepository interface {
	AccountCreateWithAliases(ctx context.Context, domainID uuid.UUID, localPart, passwordHash, displayName string, quotaGB float64, aliases []domain.AccountAlias) (uuid.UUID, error)
	AccountDelete(ctx context.Context, id uuid.UUID) error
	AccountList(ctx context.Context, domainID *uuid.UUID, adminsOnly bool) ([]domain.AccountRow, error)
	AccountSetActive(ctx context.Context, id uuid.UUID, active bool) error
	AccountSetForward(ctx context.Context, id uuid.UUID, forwardTo string, keepCopy bool) error
	AccountSetLimits(ctx context.Context, id uuid.UUID, dailySend, dailyReceive, maxMessageMB *int) error
	AccountSetPassword(ctx context.Context, id uuid.UUID, passwordHash string) error
	AccountSetQuota(ctx context.Context, id uuid.UUID, quotaGB float64) error
	AccountStats(ctx context.Context, accountID uuid.UUID, days int) ([]domain.AccountStatRow, error)
	AccountUpdate(ctx context.Context, id uuid.UUID, displayName string) error
	AutoreplyGet(ctx context.Context, mailboxID uuid.UUID) (*domain.AutoreplyRow, error)
	AutoreplyUpsert(ctx context.Context, mailboxID uuid.UUID, enabled bool, subject, body string, startsAt, endsAt *time.Time) error
}
type QueueRepository interface {
	OutboundList(ctx context.Context, status *string, limit int, domainID *uuid.UUID) ([]domain.OutboundRow, error)
	OutboundRcptList(ctx context.Context, outboundID uuid.UUID, domainID *uuid.UUID) ([]domain.OutboundRcptRow, error)
	OutboundRequeue(ctx context.Context, id uuid.UUID, domainID *uuid.UUID) (bool, error)
}
type ResendKeysRepository interface {
	ResendKeyCreate(ctx context.Context, label, keyValue string, domainID *uuid.UUID, status string) (uuid.UUID, error)
	ResendKeyDelete(ctx context.Context, id uuid.UUID) error
	ResendKeyGet(ctx context.Context, id uuid.UUID) (*domain.ResendAPIKeyRow, error)
	ResendKeyList(ctx context.Context, domainID *uuid.UUID) ([]domain.ResendAPIKeyRow, error)
	ResendKeyRotate(ctx context.Context, id uuid.UUID, newKeyValue string) (uuid.UUID, error)
	ResendKeyUpdate(ctx context.Context, id uuid.UUID, label string, keyValue *string, domainID *uuid.UUID, status string) error
}
type SecurityRepository interface {
	AuditList(ctx context.Context, entity *string, limit int) ([]domain.AuditLogRow, error)
	AuthAttemptsRecent(ctx context.Context, ip *string, limit int) ([]domain.AuthAttemptRow, error)
	IPBanAdd(ctx context.Context, ip, reason string, durationMinutes *int) (*time.Time, error)
	IPBanLift(ctx context.Context, ip string) (int, error)
	IPBanList(ctx context.Context, activeOnly bool) ([]domain.BanRow, error)
}
type SettingsRepository interface {
	SettingGet(ctx context.Context, key string) (*string, error)
	SettingsResendUpdate(ctx context.Context, webhookSecret *string) error
}

type Repository interface {
	AuthRepository
	WebhookRepository
	Ping(context.Context) error
	PolicyRepository
	AdminsRepository
	AliasesRepository
	DashboardRepository
	DKIMRepository
	DomainsRepository
	EventsRepository
	GroupsRepository
	MailboxesRepository
	QueueRepository
	ResendKeysRepository
	SecurityRepository
	SettingsRepository
}
type AuthRepository interface {
	AccountGetByEmail(ctx context.Context, email string) (*domain.AccountAuthRow, error)
	AccountTouchLogin(ctx context.Context, id uuid.UUID) error
	AuthRecord(ctx context.Context, ip, protocol, username string, success bool) (*time.Time, error)
	DomainGet(ctx context.Context, id uuid.UUID) (*domain.DomainGetRow, error)
	SessionCreate(ctx context.Context, accountID uuid.UUID, tokenHash string, ttl time.Duration) (uuid.UUID, error)
	SessionDelete(ctx context.Context, tokenHash string) error
	SessionValidate(ctx context.Context, tokenHash string) (*domain.SessionRow, error)
}
type WebhookRepository interface {
	usecase.DeliveryRepository
	OutboundSetDeliveryStatus(ctx context.Context, resendEmailID, status string) error
	SettingGet(ctx context.Context, key string) (*string, error)
	WebhookMarkProcessed(ctx context.Context, id uuid.UUID, errMsg string) error
	WebhookRecord(ctx context.Context, eventID, eventType string, payload json.RawMessage, provider string) (*uuid.UUID, error)
}
