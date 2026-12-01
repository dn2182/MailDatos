package smtpserver

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"time"

	"github.com/dn2182/MailDatos/api/internal/domain/message"
	"github.com/emersion/go-sasl"
	"github.com/emersion/go-smtp"
	"github.com/google/uuid"

	model "github.com/dn2182/MailDatos/api/internal/domain"
)

// opTimeout bounds each DB call made from a session (go-smtp gives us no ctx).
const opTimeout = 30 * time.Second

// session handles one SMTP connection — either submission (:587) or MX
// (:25), per srv.mode. Auth state persists across transactions; from/rcpts
// are per-transaction and cleared by Reset. clientHelo and msgCount are
// MX-mode only: the connecting client's announced EHLO identity (captured
// once at NewSession, per go-smtp's guarantee that helo is populated before
// then) and a per-connection message counter.
type session struct {
	srv *Server
	ip  string

	authed    bool
	mailboxID uuid.UUID
	authUser  string

	from  string
	rcpts []string

	clientHelo string
	msgCount   int
}

func opCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), opTimeout)
}

// --- AUTH (AuthSession) ---

func (s *session) AuthMechanisms() []string {
	if s.srv.mode == modeMX {
		// Not advertised — an MX has no accounts to authenticate.
		return nil
	}
	return []string{sasl.Plain, sasl.Login}
}

func (s *session) Auth(mech string) (sasl.Server, error) {
	if s.srv.mode == modeMX {
		// Defense in depth: reject even if a client sends AUTH unprompted.
		return nil, smtp.ErrAuthUnsupported
	}
	switch mech {
	case sasl.Plain:
		return sasl.NewPlainServer(func(_, username, password string) error {
			return s.authenticate(username, password)
		}), nil
	case sasl.Login:
		return newLoginServer(s.authenticate), nil
	default:
		return nil, smtp.ErrAuthUnsupported
	}
}

// authenticate validates full-address credentials, records every attempt via
// sp_auth_record, and updates the ban cache when the attempt triggers an
// auto-ban.
func (s *session) authenticate(username, password string) error {
	ctx, cancel := opCtx()
	defer cancel()

	mailboxID, err := s.srv.identityService.Authenticate(ctx, "smtp", s.ip, username, password)
	if err != nil {
		return smtp.ErrAuthFailed
	}
	s.authed = true
	s.mailboxID = mailboxID
	s.authUser = username
	return nil
}

// --- Envelope ---

func (s *session) Mail(from string, _ *smtp.MailOptions) error {
	if s.srv.mode == modeMX {
		return s.mxMail(from)
	}
	if !s.authed {
		return errAuthRequired
	}
	local, domain, ok := model.SplitAddress(from)
	if !ok {
		return &smtp.SMTPError{Code: 501, EnhancedCode: smtp.EnhancedCode{5, 1, 7}, Message: "Bad sender address syntax"}
	}
	ctx, cancel := opCtx()
	defer cancel()
	canSend, err := s.srv.submission.CanSendAs(ctx, s.mailboxID, local, domain)
	if err != nil {
		slog.Error("smtp can_send_as failed", "err", err)
		return &smtp.SMTPError{Code: 451, EnhancedCode: smtp.EnhancedCode{4, 0, 0}, Message: "Temporary server error"}
	}
	if !canSend {
		return &smtp.SMTPError{
			Code:         551,
			EnhancedCode: smtp.EnhancedCode{5, 7, 1},
			Message:      "Sender address not owned by authenticated user",
		}
	}
	s.from = from
	return nil
}

func (s *session) Rcpt(to string, _ *smtp.RcptOptions) error {
	if s.srv.mode == modeMX {
		return s.mxRcpt(to)
	}
	if !s.authed {
		return errAuthRequired
	}
	if _, _, ok := model.SplitAddress(to); !ok {
		return &smtp.SMTPError{Code: 501, EnhancedCode: smtp.EnhancedCode{5, 1, 3}, Message: "Bad recipient address syntax"}
	}
	s.rcpts = append(s.rcpts, to)
	return nil
}

func (s *session) Data(r io.Reader) error {
	if s.srv.mode == modeMX {
		return s.mxData(r)
	}
	if !s.authed {
		return errAuthRequired
	}
	if s.from == "" || len(s.rcpts) == 0 {
		return &smtp.SMTPError{Code: 503, EnhancedCode: smtp.EnhancedCode{5, 5, 1}, Message: "Bad sequence: need MAIL FROM and RCPT TO"}
	}

	raw, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	meta := message.ParseHeaders(raw)

	ctx, cancel := opCtx()
	defer cancel()

	if err := s.srv.submission.Submit(ctx, s.mailboxID, s.from, s.rcpts, meta.Subject, raw, meta.MessageID); err != nil {
		return mapDataErr(err)
	}
	slog.Info("smtp message accepted", "mailbox", s.mailboxID, "from", s.from, "rcpts", len(s.rcpts))
	return nil
}

func (s *session) Reset() {
	s.from = ""
	s.rcpts = nil
}

func (s *session) Logout() error {
	if s.srv.mode == modeMX {
		s.srv.abuse.disconnect(s.ip)
	}
	return nil
}

// --- helpers ---

var errAuthRequired = &smtp.SMTPError{
	Code:         530,
	EnhancedCode: smtp.EnhancedCode{5, 7, 0},
	Message:      "Authentication required",
}

// mapDataErr maps enqueue / Sent-copy errors to SMTP replies:
// message too large or over storage quota → 552, daily send-count limit → 452.
func mapDataErr(err error) *smtp.SMTPError {
	switch {
	case errors.Is(err, model.ErrMessageTooLarge):
		return &smtp.SMTPError{Code: 552, EnhancedCode: smtp.EnhancedCode{5, 3, 4}, Message: "Message exceeds size limit"}
	case errors.Is(err, model.ErrQuotaExceeded):
		return &smtp.SMTPError{Code: 552, EnhancedCode: smtp.EnhancedCode{5, 2, 2}, Message: "Mailbox storage quota exceeded"}
	case errors.Is(err, model.ErrSendLimitExceeded):
		return &smtp.SMTPError{Code: 452, EnhancedCode: smtp.EnhancedCode{4, 2, 1}, Message: "Daily send limit reached; try again later"}
	case errors.Is(err, model.ErrNotFound):
		return &smtp.SMTPError{Code: 550, EnhancedCode: smtp.EnhancedCode{5, 1, 1}, Message: "Mailbox not found"}
	default:
		slog.Error("smtp data processing failed", "err", err)
		return &smtp.SMTPError{Code: 451, EnhancedCode: smtp.EnhancedCode{4, 0, 0}, Message: "Temporary server error"}
	}
}
