// Package smtpserver runs authenticated submission and inbound MX listeners.
// Submission enforces sender ownership. MX accepts mail for hosted domains and
// applies separate connection and recipient limits to unauthenticated clients.
package smtpserver

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net"
	"os"
	"time"

	"github.com/emersion/go-smtp"

	"github.com/dn2182/MailDatos/api/internal/domain/auth"
	"github.com/dn2182/MailDatos/api/internal/usecase/mail"
)

// maxMessageBytes is the advertised SIZE — 40 MB, Resend's per-email cap. The
// tighter per-mailbox max_message_mb is enforced at enqueue.
const maxMessageBytes = 40 * 1024 * 1024 // 41943040

// sessionMode distinguishes the submission listener's rules from the MX
// listener's — see the package doc.
type sessionMode int

const (
	modeSubmission sessionMode = iota
	modeMX
)

// Server wraps a go-smtp server over the db + ban cache. One Server backs
// the :587 submission listener (mode == modeSubmission); a second, built by
// NewMX, backs the :25 MX listener (mode == modeMX).
type Server struct {
	submission      *mail.SubmissionService
	identityService *mail.IdentityService
	bans            *auth.BanCache
	heloName        string
	smtp            *smtp.Server
	mode            sessionMode
	abuse           *mxAbuseGuard
}

// identity is this server's own mail-system identity: MD_HELO_NAME when
// direct mode is configured (the MX listener's very reason for existing),
// else the OS hostname. Used for the EHLO greeting and as the
// Authentication-Results authserv-id.
func (s *Server) identity() string {
	if s.heloName != "" {
		return s.heloName
	}
	return greetHostname()
}

// New builds the SMTP submission server. When tlsMgr is non-nil the server
// advertises STARTTLS backed by the reloadable manager and refuses AUTH before
// the connection is upgraded. When it is nil (no certs configured) the server
// permits AUTH in the clear for dev or a deployment behind a TLS terminator —
// an insecure mode that is logged loudly at startup.
func New(submission *mail.SubmissionService, identity *mail.IdentityService, bans *auth.BanCache, addr, heloName string, tlsConfig *tls.Config) (*Server, error) {
	s := &Server{submission: submission, identityService: identity, bans: bans, heloName: heloName}

	sm := smtp.NewServer(&backend{srv: s})
	sm.Addr = addr
	sm.Domain = greetHostname()
	sm.MaxMessageBytes = maxMessageBytes
	sm.MaxRecipients = 100
	sm.ReadTimeout = 5 * time.Minute
	sm.WriteTimeout = 5 * time.Minute

	if tlsConfig != nil {
		sm.TLSConfig = tlsConfig
		sm.AllowInsecureAuth = false
	} else {
		// Dev, or deployed behind a TLS terminator: permit AUTH without STARTTLS.
		sm.AllowInsecureAuth = true
		slog.Warn("smtp: TLS not configured — AllowInsecureAuth enabled, plaintext AUTH permitted. " +
			"DEV ONLY: set MD_TLS_CERT/MD_TLS_KEY (or terminate TLS upstream) before production")
	}

	s.smtp = sm
	return s, nil
}

// NewMX builds the inbound MX listener: no AUTH advertised or
// accepted, recipient validation via sp_resolve_recipient instead of
// mailbox ownership, and its own per-IP abuse guard instead of the
// auth-failure-driven ban cache — that system is auth-failure-driven and
// must never gate an MX, or a stranger's typo bans a legitimate sender.
// senders lets the shared delivery pipeline pick a transport by the
// delivering address's domain for forwards/autoreplies.
func NewMX(submission *mail.SubmissionService, addr, heloName string, tlsConfig *tls.Config) (*Server, error) {
	s := &Server{submission: submission, heloName: heloName, mode: modeMX, abuse: newMXAbuseGuard()}

	sm := smtp.NewServer(&backend{srv: s})
	sm.Addr = addr
	sm.Domain = s.identity()
	sm.MaxMessageBytes = maxMessageBytes
	sm.MaxRecipients = 100
	sm.ReadTimeout = 5 * time.Minute
	sm.WriteTimeout = 5 * time.Minute

	if tlsConfig != nil {
		sm.TLSConfig = tlsConfig
	}
	// AUTH is never accepted on this listener (session.Auth refuses it
	// unconditionally) regardless of AllowInsecureAuth, so its value here is
	// immaterial; STARTTLS is still offered opportunistically when tlsMgr is set.

	s.smtp = sm
	return s, nil
}

// ListenAndServe binds the listener and serves until ctx is cancelled. Intended
// to run in a goroutine from main.
func (s *Server) ListenAndServe(ctx context.Context) error {
	ln, err := net.Listen("tcp", s.smtp.Addr)
	if err != nil {
		return fmt.Errorf("smtp listen %s: %w", s.smtp.Addr, err)
	}
	go func() {
		<-ctx.Done()
		_ = s.smtp.Close()
	}()
	slog.Info("smtp listening", "addr", s.smtp.Addr, "mode", s.modeLabel(), "starttls", s.smtp.TLSConfig != nil)
	if err := s.smtp.Serve(ln); err != nil && err != smtp.ErrServerClosed {
		return err
	}
	return nil
}

func (s *Server) modeLabel() string {
	if s.mode == modeMX {
		return "mx"
	}
	return "submission"
}

// backend creates a session per connection. Submission connections from a
// banned IP are dropped at accept; MX connections are instead gated by the
// concurrent-connection cap in mxAbuseGuard — the ban cache never
// applies to the MX listener.
type backend struct {
	srv *Server
}

func (b *backend) NewSession(c *smtp.Conn) (smtp.Session, error) {
	ip := remoteIP(c)

	if b.srv.mode == modeMX {
		if !b.srv.abuse.tryConnect(ip) {
			slog.Warn("mx abuse: too many concurrent connections", "ip", ip)
			return nil, &smtp.SMTPError{
				Code:         421,
				EnhancedCode: smtp.EnhancedCode{4, 7, 0},
				Message:      "Too many concurrent connections from your address",
			}
		}
	} else if b.srv.bans.IsBanned(ip) {
		slog.Warn("smtp connection from banned ip rejected", "ip", ip)
		return nil, &smtp.SMTPError{
			Code:         554,
			EnhancedCode: smtp.EnhancedCode{5, 7, 1},
			Message:      "Your address is banned",
		}
	}

	return &session{srv: b.srv, ip: ip, clientHelo: c.Hostname()}, nil
}

func remoteIP(c *smtp.Conn) string {
	addr := c.Conn().RemoteAddr().String()
	if host, _, err := net.SplitHostPort(addr); err == nil {
		return host
	}
	return addr
}

func greetHostname() string {
	if h, err := os.Hostname(); err == nil && h != "" {
		return h
	}
	return "localhost"
}
