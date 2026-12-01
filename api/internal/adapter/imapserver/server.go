// Package imapserver serves IMAP mailboxes over the shared mail use cases.
package imapserver

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net"
	"time"

	"github.com/emersion/go-imap/v2"
	goimap "github.com/emersion/go-imap/v2/imapserver"

	"github.com/dn2182/MailDatos/api/internal/domain/auth"
	"github.com/dn2182/MailDatos/api/internal/usecase/mail"
)

// Server wraps a go-imap v2 server over the db + ban cache.
type Server struct {
	mailbox         *mail.MailboxService
	identityService *mail.IdentityService
	bans            *auth.BanCache
	imap            *goimap.Server
	addr            string
	tlsConf         *tls.Config
}

// New builds an IMAP server. When tlsMgr is non-nil the listener uses implicit
// TLS (the :993 convention) backed by the reloadable manager and STARTTLS is
// also advertised; otherwise it serves plaintext and permits LOGIN without TLS
// (dev / behind a terminator) — an insecure mode logged loudly at startup.
func New(mailbox *mail.MailboxService, identity *mail.IdentityService, bans *auth.BanCache, addr string, tlsConfig *tls.Config) (*Server, error) {
	s := &Server{mailbox: mailbox, identityService: identity, bans: bans, addr: addr, tlsConf: tlsConfig}

	if tlsConfig == nil {
		slog.Warn("imap: TLS not configured — InsecureAuth enabled, plaintext LOGIN permitted. " +
			"DEV ONLY: set MD_TLS_CERT/MD_TLS_KEY (or terminate TLS upstream) before production")
	}

	opts := &goimap.Options{
		NewSession: s.newSession,
		Caps: imap.CapSet{
			imap.CapIMAP4rev1: {},
			imap.CapMove:      {},
		},
		Logger:       slogLogger{},
		TLSConfig:    s.tlsConf,
		InsecureAuth: s.tlsConf == nil,
	}
	s.imap = goimap.New(opts)
	return s, nil
}

// newSession is the per-connection callback. Banned IPs are dropped before the
// greeting is written.
func (s *Server) newSession(c *goimap.Conn) (goimap.Session, *goimap.GreetingData, error) {
	ip := remoteIP(c)
	if s.bans.IsBanned(ip) {
		slog.Warn("imap connection from banned ip rejected", "ip", ip)
		return nil, nil, &imap.Error{
			Type: imap.StatusResponseTypeBye,
			Text: "Your address is banned",
		}
	}
	return &session{srv: s, ip: ip}, &goimap.GreetingData{}, nil
}

// ListenAndServe binds the listener and serves until ctx is cancelled.
// Intended to run in a goroutine from main.
func (s *Server) ListenAndServe(ctx context.Context) error {
	var ln net.Listener
	var err error
	if s.tlsConf != nil {
		ln, err = tls.Listen("tcp", s.addr, s.tlsConf)
	} else {
		ln, err = net.Listen("tcp", s.addr)
	}
	if err != nil {
		return fmt.Errorf("imap listen %s: %w", s.addr, err)
	}
	go func() {
		<-ctx.Done()
		_ = s.imap.Close()
	}()
	slog.Info("imap listening", "addr", s.addr, "tls", s.tlsConf != nil)
	if err := s.imap.Serve(ln); err != nil && !isClosedErr(err) {
		return err
	}
	return nil
}

func isClosedErr(err error) bool {
	return err != nil && err.Error() == "imapserver: server closed"
}

func remoteIP(c *goimap.Conn) string {
	addr := c.NetConn().RemoteAddr().String()
	if host, _, err := net.SplitHostPort(addr); err == nil {
		return host
	}
	return addr
}

// slogLogger adapts slog to the go-imap Logger interface.
type slogLogger struct{}

func (slogLogger) Printf(format string, args ...interface{}) {
	slog.Warn("imap: " + fmt.Sprintf(format, args...))
}

// opTimeout bounds each DB call made from a session (go-imap gives us no ctx).
const opTimeout = 30 * time.Second

func opCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), opTimeout)
}
