package main

import (
	"context"
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dn2182/MailDatos/api/internal/adapter/direct"
	"github.com/dn2182/MailDatos/api/internal/adapter/dnscheck"
	"github.com/dn2182/MailDatos/api/internal/usecase/mail"

	api "github.com/dn2182/MailDatos/api/internal/adapter/http"
	"github.com/dn2182/MailDatos/api/internal/adapter/imapserver"
	"github.com/dn2182/MailDatos/api/internal/adapter/poller"
	"github.com/dn2182/MailDatos/api/internal/adapter/readiness"
	"github.com/dn2182/MailDatos/api/internal/adapter/repository"
	"github.com/dn2182/MailDatos/api/internal/adapter/resend"
	"github.com/dn2182/MailDatos/api/internal/adapter/resendsender"
	"github.com/dn2182/MailDatos/api/internal/adapter/smtpserver"
	"github.com/dn2182/MailDatos/api/internal/domain/auth"
	"github.com/dn2182/MailDatos/api/internal/infrastructure/config"
	"github.com/dn2182/MailDatos/api/internal/infrastructure/migrations"
	"github.com/dn2182/MailDatos/api/internal/infrastructure/postgres"
	"github.com/dn2182/MailDatos/api/internal/infrastructure/tlsx"
	"github.com/dn2182/MailDatos/api/internal/usecase/dns"
	"github.com/dn2182/MailDatos/api/internal/usecase/panel"
	"github.com/dn2182/MailDatos/api/internal/usecase/provider"
	"github.com/dn2182/MailDatos/api/internal/usecase/queue"
	"github.com/dn2182/MailDatos/api/internal/usecase/system"
	"github.com/dn2182/MailDatos/api/internal/usecase/transport"
)

var version = "dev"

// @title           MailDatos Admin API
// @version         1.0
// @description     Admin REST API for MailDatos.
// @license.name Apache License 2.0
// @license.url https://www.apache.org/licenses/LICENSE-2.0
// @BasePath        /api/v1
// @securityDefinitions.apikey Bearer
// @in              header
// @name            Authorization
// @description     Opaque session token: "Bearer <token>"
func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}
	cmd, args := os.Args[1], os.Args[2:]

	switch cmd {
	case "serve":
		run(serve)
	case "seed-admin":
		run(func(ctx context.Context, cfg *config.Config, store *repository.Store) error {
			return seedAdmin(ctx, store, args)
		})
	case "db-ping":
		run(func(ctx context.Context, cfg *config.Config, store *repository.Store) error {
			fmt.Println("database reachable")
			return nil
		})
	case "db-migrate":
		cfg, err := config.Load()
		if err != nil {
			slog.Error("config", "err", err)
			os.Exit(1)
		}
		migrationCtx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		migrationCtx, timeoutCancel := context.WithTimeout(migrationCtx, 15*time.Minute)
		if err := migrations.Run(migrationCtx, cfg.DBURL); err != nil {
			timeoutCancel()
			cancel()
			slog.Error("db-migrate", "err", err)
			os.Exit(1)
		}
		if err := migrations.ImportLegacyConfig(migrationCtx, cfg.DBURL, migrations.LegacyConfig{
			ResendAPIKey: cfg.ResendAPIKey, ResendWebhookSecret: cfg.ResendWebhookSecret,
			PublicIP: cfg.PublicIP, HELOName: cfg.HELOName, MXAddr: cfg.MXAddr, MXOverride: cfg.MXOverride,
		}); err != nil {
			timeoutCancel()
			cancel()
			slog.Error("db-migrate legacy config", "err", err)
			os.Exit(1)
		}
		timeoutCancel()
		cancel()
		fmt.Println("database schema is current")
	case "version":
		fmt.Println("maildatos", version)
	default:
		usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: maildatos <serve|seed-admin|db-ping|db-migrate|version>")
	fmt.Fprintln(os.Stderr, "  seed-admin --email x@y.z --password '...' [--name 'Display Name'] [--host-domain]")
}

func run(fn func(context.Context, *config.Config, *repository.Store) error) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", "err", err)
		os.Exit(1)
	}
	setupLogger(cfg.LogLevel)

	pool, err := postgres.Connect(ctx, cfg.DBURL)
	if err != nil {
		slog.Error("database", "err", err)
		os.Exit(1)
	}
	store := repository.New(pool)
	defer store.Close()

	if err := fn(ctx, cfg, store); err != nil {
		slog.Error(os.Args[1], "err", err)
		os.Exit(1)
	}
}

func serve(ctx context.Context, cfg *config.Config, store *repository.Store) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	errCh := make(chan error, 4)
	reportListener := func(name string, fn func(context.Context) error) {
		go func() {
			if err := fn(ctx); err != nil && ctx.Err() == nil {
				select {
				case errCh <- fmt.Errorf("%s listener: %w", name, err):
				default:
				}
			}
		}()
	}
	bans := auth.NewBanCache()
	// Resend key resolves per sending domain at use time (sp_resend_key_resolve):
	// the domain's own active key, falling back to the active instance-wide
	// default row. No live settings/env fallback here — the legacy env key is
	// imported into the default row at deploy time (db-migrate), not read live.
	resendProvider := resend.NewProvider(func(ctx context.Context, fromDomain string) string {
		row, err := store.ResendKeyResolve(ctx, fromDomain)
		if err != nil || row == nil {
			return ""
		}
		return row.KeyValue
	})

	// Warm the in-memory ban cache from the active bans in the database.
	maintenance := system.New(store)
	if err := maintenance.WarmBans(ctx, bans); err != nil {
		slog.Error("warming ban cache", "err", err)
	}
	go func() { maintenance.Cleanup(ctx); poller.Every(ctx, time.Hour, maintenance.Cleanup) }()

	// TLS: one reloadable keypair shared by both mail listeners. Absent certs
	// mean dev/plaintext (the servers log the insecure mode loudly themselves).
	var tlsMgr *tlsx.Manager
	if cfg.TLSCert != "" && cfg.TLSKey != "" {
		var err error
		tlsMgr, err = tlsx.NewManager(cfg.TLSCert, cfg.TLSKey)
		if err != nil {
			return fmt.Errorf("tls: %w", err)
		}
		startCertReloader(tlsMgr, cfg.TLSCert)
	}

	dnsService := dns.New(store, resendProvider, cfg.PublicIP, cfg.HELOName, dnscheck.ResolveRecord)
	go poller.Every(ctx, time.Hour, dnsService.Sweep)

	// Both delivery backends, shared by the outbound queue worker, the
	// inbound webhook's forward/autoreply crossing, and the :25 MX listener.
	senders := transport.Senders{
		Resend: resendsender.New(resendProvider),
		Direct: direct.New(mail.NewSigning(store), cfg.HELOName, cfg.MXOverride),
	}

	// Outbound queue worker — resend transport and, per domain, direct SMTP.
	outbound := queue.NewWorker(store, senders)
	go poller.Every(ctx, 2*time.Second, outbound.Drain)

	// SMTP submission listener.
	var tlsConfig *tls.Config
	if tlsMgr != nil {
		tlsConfig = tlsMgr.ServerConfig()
	}
	identity := mail.NewIdentity(store, bans)
	submission := mail.NewSubmission(store, senders)
	smtpSrv, err := smtpserver.New(submission, identity, bans, cfg.SMTPAddr, cfg.HELOName, tlsConfig)
	if err != nil {
		return fmt.Errorf("smtp server: %w", err)
	}
	reportListener("smtp", smtpSrv.ListenAndServe)

	// IMAP access listener.
	imapSrv, err := imapserver.New(mail.NewMailbox(store), identity, bans, cfg.IMAPAddr, tlsConfig)
	if err != nil {
		return fmt.Errorf("imap server: %w", err)
	}
	reportListener("imap", imapSrv.ListenAndServe)

	// Inbound MX is opt-in because it accepts unauthenticated mail on port 25.
	if cfg.MXAddr != "" {
		mxSrv, err := smtpserver.NewMX(submission, cfg.MXAddr, cfg.HELOName, tlsConfig)
		if err != nil {
			return fmt.Errorf("mx server: %w", err)
		}
		reportListener("mx", mxSrv.ListenAndServe)
	}

	services := panel.New(store, panel.Options{
		Senders:        senders,
		VerifyWebhook:  resend.VerifyWebhook,
		ParseEvent:     resend.ParseEvent,
		AllowUnsigned:  cfg.AllowUnsignedWebhooks,
		WebmailURL:     cfg.WebmailURL,
		Bans:           bans,
		PublicIP:       cfg.PublicIP,
		HELOName:       cfg.HELOName,
		WebhookSecret:  cfg.ResendWebhookSecret,
		ProviderClient: func(ctx context.Context) provider.Client { return resendProvider(ctx, "") },
		CheckDNS:       dnsService.Check,
		Readiness: func(ctx context.Context) readiness.Report {
			return readiness.Run(ctx, cfg.PublicIP, cfg.HELOName, cfg.MXAddr)
		},
	})
	router := api.NewRouter(services, bans, cfg.WebmailURL)
	slog.Info("maildatos serving", "http", cfg.HTTPAddr, "smtp", cfg.SMTPAddr, "imap", cfg.IMAPAddr, "mx", cfg.MXAddr, "version", version)
	httpServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    1 << 20,
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			slog.Error("http shutdown", "err", err)
		}
	}()
	go func() {
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			select {
			case errCh <- fmt.Errorf("http listener: %w", err):
			default:
			}
		}
	}()
	select {
	case err := <-errCh:
		cancel()
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer shutdownCancel()
		_ = httpServer.Shutdown(shutdownCtx)
		return err
	case <-ctx.Done():
		return nil
	}
}

// setupLogger installs slog's TextHandler explicitly: the fail2ban filter
// shipped by scripts/install.sh matches the key=value form (msg="auth failure"
// proto=... ip=...), which the default log-package handler does not emit. This
// is also what makes MD_LOG_LEVEL effective.
func setupLogger(level string) {
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(level)); err != nil {
		lvl = slog.LevelInfo
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: lvl})))
}

// startCertReloader reloads the TLS keypair on SIGHUP. certbot's deploy hook
// (see docs/TLS.md) sends the signal after a renewal; both mail listeners then
// serve the new certificate on the next handshake. A failed reload keeps the
// previous certificate so a bad renewal never drops TLS.
func startCertReloader(tlsMgr *tlsx.Manager, certPath string) {
	hup := make(chan os.Signal, 1)
	signal.Notify(hup, syscall.SIGHUP)
	go func() {
		for range hup {
			if err := tlsMgr.Reload(); err != nil {
				slog.Error("tls reload failed; keeping previous certificate", "err", err)
				continue
			}
			slog.Info("tls certificate reloaded on SIGHUP", "cert", certPath)
		}
	}()
}

func seedAdmin(ctx context.Context, store *repository.Store, args []string) error {
	fs := flag.NewFlagSet("seed-admin", flag.ExitOnError)
	email := fs.String("email", "", "admin email")
	password := fs.String("password", "", "admin password (min 10 chars)")
	name := fs.String("name", "Owner", "display name")
	hostDomain := fs.Bool("host-domain", false,
		"also host the email's domain here so the admin gets a real mailbox (leave off for a foreign address, e.g. gmail)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	result, err := system.New(store).SeedAdmin(ctx, *email, *password, *name, *hostDomain)
	if result.Domain != "" {
		if result.AlreadyHosted {
			fmt.Printf("domain %s already hosted\n", result.Domain)
		} else {
			fmt.Printf("domain %s hosted\n", result.Domain)
		}
	}
	if err != nil {
		return err
	}
	fmt.Printf("admin %s created (%s)\n", *email, result.ID)
	return nil
}
