package panel

import (
	"context"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/domain/auth"
	"github.com/dn2182/MailDatos/api/internal/usecase/provider"
	"github.com/google/uuid"
)

type Auth interface {
	Login(ctx context.Context, ip string, req domain.LoginRequest) (domain.LoginResponse, error)
	Logout(ctx context.Context, token string) error
	Validate(ctx context.Context, token string) (*auth.Claims, error)
}

type Queue interface {
	List(ctx context.Context, actor auth.Claims, status *string, limit int) ([]domain.OutboundRow, error)
	Recipients(ctx context.Context, actor auth.Claims, id uuid.UUID) ([]domain.OutboundRcptRow, error)
	Retry(ctx context.Context, actor auth.Claims, id uuid.UUID) error
}

type Groups interface {
	List(ctx context.Context, actor auth.Claims, domainID *uuid.UUID) ([]domain.GroupRow, error)
	Create(ctx context.Context, actor auth.Claims, req domain.GroupCreateRequest) (uuid.UUID, error)
	Get(ctx context.Context, actor auth.Claims, id uuid.UUID) (*domain.GroupDetailRow, error)
	Update(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.GroupUpdateRequest) error
	Delete(ctx context.Context, actor auth.Claims, id uuid.UUID) error
	MemberAdd(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.GroupMemberRequest) error
	MemberRemove(ctx context.Context, actor auth.Claims, id uuid.UUID, mailboxID uuid.UUID) error
}

type Mailboxes interface {
	List(ctx context.Context, actor auth.Claims, domainID *uuid.UUID) ([]domain.AccountRow, error)
	Create(ctx context.Context, actor auth.Claims, req domain.MailboxCreateRequest) (uuid.UUID, error)
	Update(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.MailboxUpdateRequest) error
	SetPassword(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.PasswordRequest) error
	SetQuota(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.QuotaRequest) error
	SetLimits(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.LimitsRequest) error
	SetForward(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.ForwardRequest) error
	SetActive(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.ActiveRequest) error
	Delete(ctx context.Context, actor auth.Claims, id uuid.UUID) error
	AutoreplyGet(ctx context.Context, actor auth.Claims, id uuid.UUID) (*domain.AutoreplyRow, error)
	AutoreplyPut(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.AutoreplyBody) error
	Stats(ctx context.Context, actor auth.Claims, id uuid.UUID, days int) ([]domain.AccountStatRow, error)
}

type Security interface {
	BanList(ctx context.Context, activeOnly bool) ([]domain.BanRow, error)
	BanCreate(ctx context.Context, actor auth.Claims, req domain.BanCreateRequest) (domain.BanCreateResponse, error)
	BanDelete(ctx context.Context, actor auth.Claims, ip string) error
	AuthLog(ctx context.Context, ip *string, limit int) ([]domain.AuthAttemptRow, error)
	AuditLog(ctx context.Context, entity *string, limit int) ([]domain.AuditLogRow, error)
}

type Domains interface {
	List(ctx context.Context, actor auth.Claims) ([]domain.DomainRow, error)
	Create(ctx context.Context, actor auth.Claims, req domain.DomainCreateRequest) (*domain.DomainDetail, error)
	Get(ctx context.Context, actor auth.Claims, id uuid.UUID) (*domain.DomainDetail, error)
	SetTransport(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.DomainTransportRequest) error
	DNSCheck(ctx context.Context, actor auth.Claims, id uuid.UUID) (*domain.DomainDetail, error)
	Records(ctx context.Context, actor auth.Claims, id uuid.UUID) ([]provider.Record, error)
	Delete(ctx context.Context, actor auth.Claims, id uuid.UUID) error
	Deactivate(ctx context.Context, actor auth.Claims, id uuid.UUID) error
	Update(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.DomainUpdateRequest, setAlias bool) error
}

type ResendKeys interface {
	List(ctx context.Context, actor auth.Claims, domainID *uuid.UUID) ([]domain.ResendAPIKeyRow, error)
	Create(ctx context.Context, actor auth.Claims, req domain.ResendKeyCreateRequest) (*domain.ResendAPIKeyRow, error)
	Update(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.ResendKeyUpdateRequest, domainIDSet bool) error
	Delete(ctx context.Context, actor auth.Claims, id uuid.UUID) error
	Rotate(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.ResendKeyRotateRequest) (*domain.ResendAPIKeyRow, error)
}

type Events interface {
	List(ctx context.Context, limit int) ([]domain.WebhookEventRow, error)
}

type Settings interface {
	Get(ctx context.Context) (domain.ResendSettingsResponse, error)
	Update(ctx context.Context, actor auth.Claims, req domain.ResendSettingsRequest) (domain.ResendUpdateResponse, error)
}

type Dashboard interface {
	Stats(ctx context.Context) (*domain.DashboardStats, error)
}

type Aliases interface {
	List(ctx context.Context, actor auth.Claims, domainID *uuid.UUID, mailboxID *uuid.UUID) ([]domain.AliasRow, error)
	Create(ctx context.Context, actor auth.Claims, req domain.AliasCreateRequest) (uuid.UUID, error)
	Delete(ctx context.Context, actor auth.Claims, id uuid.UUID) error
}

type Admins interface {
	List(ctx context.Context) ([]domain.AccountRow, error)
	Create(ctx context.Context, actor auth.Claims, req domain.AdminCreateRequest) (uuid.UUID, error)
	SetActive(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.ActiveRequest) error
	Update(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.AdminUpdateRequest) error
	SetPassword(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.PasswordRequest) error
	Delete(ctx context.Context, actor auth.Claims, id uuid.UUID) error
	SetRole(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.AdminRoleRequest) error
	SetScope(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.AdminScopeRequest) error
}

type DKIM interface {
	Generate(ctx context.Context, actor auth.Claims, id uuid.UUID) (provider.Record, error)
	List(ctx context.Context, actor auth.Claims, domainID *uuid.UUID) ([]domain.DKIMKeyListRow, error)
	Get(ctx context.Context, actor auth.Claims, id uuid.UUID) (*domain.DKIMKeyListRow, error)
	Update(ctx context.Context, actor auth.Claims, id uuid.UUID, req domain.DkimKeyUpdateRequest) error
	Delete(ctx context.Context, actor auth.Claims, id uuid.UUID) error
	Rotate(ctx context.Context, actor auth.Claims, id uuid.UUID) (provider.Record, error)
}

type Webhook interface {
	Receive(ctx context.Context, body []byte, svixID, svixTS, svixSig string) error
}
