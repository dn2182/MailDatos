package smtpserver

import (
	"context"
	"io"
	"log/slog"
	"net"
	"time"

	"github.com/emersion/go-smtp"

	"github.com/dn2182/MailDatos/api/internal/adapter/smtpserver/authverify"
	"github.com/dn2182/MailDatos/api/internal/domain"
)

// authVerifyTimeout bounds the SPF/DKIM/DMARC DNS lookups run at DATA time —
// generous enough for SPF's own up-to-10-lookup budget, but bounded so a
// stalled resolver can't hang a session; verification errors log and still
// deliver even if DNS times out.
const authVerifyTimeout = 15 * time.Second

// mxMail accepts any MAIL FROM without authentication or ownership checks —
// that is the entire point of an MX. The null sender (<>, RFC 3834 bounces)
// is accepted as-is; a non-empty address only needs to be syntactically
// valid, since SPF/DKIM/DMARC (not an allow-list) are what judge it.
func (s *session) mxMail(from string) error {
	if from != "" {
		if _, _, ok := domain.SplitAddress(from); !ok {
			return &smtp.SMTPError{Code: 501, EnhancedCode: smtp.EnhancedCode{5, 1, 7}, Message: "Bad sender address syntax"}
		}
	}
	s.from = from
	return nil
}

// mxRcpt validates a recipient with sp_resolve_recipient — the identical
// resolution the webhook path uses — accepting any active local domain
// regardless of its transport mode. A directory-harvest probe (too
// many unknown recipients from one IP) is throttled with 421 for the rest
// of the window; other senders are unaffected.
func (s *session) mxRcpt(to string) error {
	if s.srv.abuse.throttled(s.ip) {
		return &smtp.SMTPError{
			Code:         421,
			EnhancedCode: smtp.EnhancedCode{4, 7, 1},
			Message:      "Too many invalid recipients from your address; try again later",
		}
	}

	local, host, ok := domain.SplitAddress(to)
	if !ok {
		return &smtp.SMTPError{Code: 501, EnhancedCode: smtp.EnhancedCode{5, 1, 3}, Message: "Bad recipient address syntax"}
	}

	ctx, cancel := opCtx()
	defer cancel()
	known, err := s.srv.submission.RecipientExists(ctx, local, host)
	if err != nil {
		slog.Error("mx resolve_recipient failed", "err", err)
		return &smtp.SMTPError{Code: 451, EnhancedCode: smtp.EnhancedCode{4, 0, 0}, Message: "Temporary server error"}
	}
	if !known {
		s.srv.abuse.recordRcptFailure(s.ip)
		slog.Warn("mx abuse: unknown recipient probed", "ip", s.ip)
		return &smtp.SMTPError{Code: 550, EnhancedCode: smtp.EnhancedCode{5, 1, 1}, Message: "User unknown"}
	}

	s.rcpts = append(s.rcpts, to)
	return nil
}

// mxData reads the message (oversized DATA already yields go-smtp's own 552
// via the same io.ReadAll path the submission listener uses), stamps
// SPF/DKIM/DMARC as an Authentication-Results header, and hands off to the
// shared delivery.Inbound pipeline — the identical entry point the Resend
// webhook uses, so folders/aliases/groups/forwards/autoreply/counts behave
// the same regardless of which door the message came through.
func (s *session) mxData(r io.Reader) error {
	if s.msgCount >= mxMaxMessagesPerConn {
		return &smtp.SMTPError{
			Code:         421,
			EnhancedCode: smtp.EnhancedCode{4, 7, 0},
			Message:      "Too many messages on this connection; please reconnect",
		}
	}
	if len(s.rcpts) == 0 {
		return &smtp.SMTPError{Code: 503, EnhancedCode: smtp.EnhancedCode{5, 5, 1}, Message: "Bad sequence: need RCPT TO"}
	}

	raw, err := io.ReadAll(r)
	if err != nil {
		return err
	}

	vctx, vcancel := context.WithTimeout(context.Background(), authVerifyTimeout)
	authResults := authverify.Header(vctx, authverify.Params{
		Identity:     s.srv.identity(),
		RemoteIP:     net.ParseIP(s.ip),
		ClientHelo:   s.clientHelo,
		EnvelopeFrom: s.from,
		Raw:          raw,
	})
	vcancel()
	raw = prependHeader(raw, "Authentication-Results", authResults)

	ctx, cancel := opCtx()
	defer cancel()
	if err := s.srv.submission.Receive(ctx, s.from, raw, s.rcpts); err != nil {
		slog.Error("mx inbound delivery failed", "err", err)
		return &smtp.SMTPError{Code: 451, EnhancedCode: smtp.EnhancedCode{4, 0, 0}, Message: "Temporary server error"}
	}

	s.msgCount++
	slog.Info("mx message accepted", "ip", s.ip, "from", s.from, "rcpts", len(s.rcpts))
	return nil
}

// prependHeader adds one unfolded header line to the very front of raw —
// the standard place for an MX's own trust-boundary Authentication-Results
// stamp, ahead of anything the message already carried.
func prependHeader(raw []byte, name, value string) []byte {
	line := name + ": " + value + "\r\n"
	out := make([]byte, 0, len(line)+len(raw))
	out = append(out, line...)
	out = append(out, raw...)
	return out
}
