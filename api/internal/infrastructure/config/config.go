package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	DBURL    string `env:"MD_DB_URL,required"`
	HTTPAddr string `env:"MD_HTTP_ADDR" envDefault:":8080"`
	SMTPAddr string `env:"MD_SMTP_ADDR" envDefault:":587"`
	IMAPAddr string `env:"MD_IMAP_ADDR" envDefault:":993"`
	PublicIP string `env:"MD_PUBLIC_IP"`
	TLSCert  string `env:"MD_TLS_CERT"`
	TLSKey   string `env:"MD_TLS_KEY"`
	LogLevel string `env:"MD_LOG_LEVEL" envDefault:"info"`

	ResendAPIKey          string `env:"RESEND_API_KEY"`
	ResendWebhookSecret   string `env:"RESEND_WEBHOOK_SECRET"`
	AllowUnsignedWebhooks bool   `env:"MD_ALLOW_UNSIGNED_WEBHOOKS" envDefault:"false"`

	// Direct-transport prerequisites. All default empty — a
	// resend-only install needs none of them; direct-mode readiness requires
	// HELOName and MXAddr set.
	HELOName string `env:"MD_HELO_NAME"`
	MXAddr   string `env:"MD_MX_ADDR"`
	// WebmailURL is where Roundcube is reachable (installer-written when
	// webmail is installed; empty = no webmail). Absolute URLs also power a
	// /webmail redirect for operators hitting the panel's own port directly.
	WebmailURL string `env:"MD_WEBMAIL_URL"`
	MXOverride string `env:"MD_MX_OVERRIDE"`
}

func Load() (*Config, error) {
	_ = godotenv.Load()
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("loading config: %w", err)
	}
	return cfg, nil
}
