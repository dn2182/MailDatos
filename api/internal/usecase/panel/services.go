package panel

import (
	"context"

	"github.com/google/uuid"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/domain/auth"
	"github.com/dn2182/MailDatos/api/internal/domain/readiness"
	"github.com/dn2182/MailDatos/api/internal/usecase/provider"
	"github.com/dn2182/MailDatos/api/internal/usecase/transport"
)

type Options struct {
	WebmailURL    string
	AllowUnsigned bool
	Senders       transport.Senders
	VerifyWebhook func(string, string, string, string, []byte) error
	ParseEvent    func([]byte) (provider.Event, error)

	PublicIP, HELOName, WebhookSecret string
	Bans                              *auth.BanCache
	ProviderClient                    func(context.Context) provider.Client
	CheckDNS                          func(context.Context, uuid.UUID) (*domain.DomainGetRow, error)
	Readiness                         func(context.Context) readiness.Report
}
type Services struct {
	Auth      Auth
	Webhook   Webhook
	Readiness func(context.Context) readiness.Report
	Health    func(context.Context) error

	Admins     Admins
	Aliases    Aliases
	Dashboard  Dashboard
	DKIM       DKIM
	Domains    Domains
	Events     Events
	Groups     Groups
	Mailboxes  Mailboxes
	Queue      Queue
	ResendKeys ResendKeys
	Security   Security
	Settings   Settings
}

func New(repo Repository, options Options) *Services {
	return &Services{
		Auth:      &AuthService{repo: repo, bans: options.Bans, webmailURL: options.WebmailURL},
		Webhook:   &WebhookService{repo: repo, providerClient: options.ProviderClient, senders: options.Senders, fallbackSecret: options.WebhookSecret, allowUnsigned: options.AllowUnsigned, verify: options.VerifyWebhook, parse: options.ParseEvent},
		Readiness: options.Readiness, Health: repo.Ping,

		Admins:     &AdminsService{repo: repo, policy: policy{repo}},
		Aliases:    &AliasesService{repo: repo, policy: policy{repo}},
		Dashboard:  &DashboardService{repo: repo},
		DKIM:       &DKIMService{repo: repo, policy: policy{repo}},
		Domains:    &DomainsService{repo: repo, policy: policy{repo}, publicIP: options.PublicIP, heloName: options.HELOName, providerClient: options.ProviderClient, checkDNS: options.CheckDNS, readiness: options.Readiness},
		Events:     &EventsService{repo: repo},
		Groups:     &GroupsService{repo: repo, policy: policy{repo}},
		Mailboxes:  &MailboxesService{repo: repo, policy: policy{repo}},
		Queue:      &QueueService{repo: repo, policy: policy{repo}},
		ResendKeys: &ResendKeysService{repo: repo, policy: policy{repo}},
		Security:   &SecurityService{repo: repo, policy: policy{repo}, bans: options.Bans},
		Settings:   &SettingsService{repo: repo, policy: policy{repo}, fallbackSecret: options.WebhookSecret},
	}
}
