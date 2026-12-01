// Package direct is the native-SMTP outbound backend: per
// recipient-domain MX resolution, a port-25 SMTP client with opportunistic
// STARTTLS, and DKIM signing with the From-domain's active key. It never
// sends an unsigned message — a missing key is a hard failure of the whole
// send, not a plaintext fallback.
package direct

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"time"

	smtpclient "github.com/emersion/go-smtp"

	model "github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/usecase/transport"
)

// Sender delivers outbound mail directly over SMTP. store resolves the
// From-domain's active DKIM key at send time; heloName is the box's single
// mail FQDN used for every direct domain (MD_HELO_NAME); mxOverride,
// when set, routes every delivery to a fixed dev/test address instead of
// resolving MX.
type Sender struct {
	keys       SigningKeys
	heloName   string
	mxOverride string
	dialer     net.Dialer
}

func New(keys SigningKeys, heloName, mxOverride string) *Sender {
	if mxOverride != "" {
		slog.Warn("DIRECT TRANSPORT OVERRIDE: direct-mode outbound is being routed to a fixed test address instead of MX-resolved recipients",
			"override", mxOverride)
	}
	return &Sender{
		keys:       keys,
		heloName:   heloName,
		mxOverride: mxOverride,
		dialer:     net.Dialer{Timeout: 30 * time.Second},
	}
}

func (s *Sender) Send(ctx context.Context, envelopeFrom string, rcpts []string, raw []byte) ([]transport.RcptResult, error) {
	fromDomain, err := domainOf(envelopeFrom)
	if err != nil {
		return nil, fmt.Errorf("envelope from: %w", err)
	}

	key, err := s.keys.ActiveKey(ctx, fromDomain)
	if err != nil {
		return nil, fmt.Errorf("dkim key for %s: %w", fromDomain, err)
	}

	signed, err := signMessage(fromDomain, key.Selector, key.PrivateKey, raw)
	if err != nil {
		return nil, err
	}

	var results []transport.RcptResult
	groups, invalid := groupByDomain(rcpts)
	for _, r := range invalid {
		results = append(results, transport.RcptResult{
			Rcpt:   r,
			Status: transport.StatusBounced,
			Error:  "unparseable recipient address",
		})
	}
	for domain, group := range groups {
		results = append(results, s.deliverGroup(ctx, envelopeFrom, domain, group, signed)...)
	}
	return results, nil
}

func (s *Sender) deliverGroup(ctx context.Context, envelopeFrom, domain string, rcpts []string, signed []byte) []transport.RcptResult {
	targets, err := resolveTargets(ctx, domain, s.mxOverride)
	if err != nil || len(targets) == 0 {
		return deferAll(rcpts, fmt.Sprintf("resolve %s: %v", domain, err))
	}

	var lastErr error
	for _, addr := range targets {
		client, err := s.connect(ctx, addr)
		if err != nil {
			lastErr = err
			continue
		}
		results := transact(client, envelopeFrom, rcpts, signed)
		client.Quit()
		client.Close()
		return results
	}
	return deferAll(rcpts, fmt.Sprintf("%s unreachable: %v", domain, lastErr))
}

// transact runs one MAIL/RCPT.../DATA transaction against an already
// EHLO'd client and maps the server's replies to per-recipient results.
func transact(client *smtpclient.Client, envelopeFrom string, rcpts []string, raw []byte) []transport.RcptResult {
	if err := client.Mail(envelopeFrom, nil); err != nil {
		return deferOrBounceAll(rcpts, err)
	}

	var results []transport.RcptResult
	var accepted []string
	for _, r := range rcpts {
		if err := client.Rcpt(r, nil); err != nil {
			status, code := classify(err)
			results = append(results, transport.RcptResult{Rcpt: r, Status: status, Code: code, Error: err.Error()})
			continue
		}
		accepted = append(accepted, r)
	}
	if len(accepted) == 0 {
		client.Reset()
		return results
	}

	wc, err := client.Data()
	if err != nil {
		return append(results, deferOrBounceAll(accepted, err)...)
	}
	if _, err := wc.Write(raw); err != nil {
		wc.Close()
		return append(results, deferAll(accepted, err.Error())...)
	}
	if _, err := wc.CloseWithResponse(); err != nil {
		return append(results, deferOrBounceAll(accepted, err)...)
	}

	for _, r := range accepted {
		results = append(results, transport.RcptResult{Rcpt: r, Status: transport.StatusSent, Code: 250})
	}
	return results
}

// connect dials addr and negotiates opportunistic STARTTLS: offered →
// upgrade with normal certificate verification; verification failure →
// close and retry once in plaintext, logged loudly; not offered → plaintext.
// The connection is always EHLO'd as s.heloName before it's handed back.
func (s *Sender) connect(ctx context.Context, addr string) (*smtpclient.Client, error) {
	conn, err := s.dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, err
	}

	host, _, splitErr := net.SplitHostPort(addr)
	if splitErr != nil {
		host = addr
	}

	tlsClient, err := smtpclient.NewClientStartTLS(conn, &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
	switch {
	case err == nil:
		if helloErr := tlsClient.Hello(s.heloName); helloErr != nil {
			slog.Warn("direct transport: starttls verification failed, retrying plaintext", "host", host, "err", helloErr)
			tlsClient.Close()
			return s.connectPlain(ctx, addr)
		}
		return tlsClient, nil
	case strings.Contains(err.Error(), "doesn't support STARTTLS"):
		return s.connectPlain(ctx, addr)
	default:
		return nil, err
	}
}

func (s *Sender) connectPlain(ctx context.Context, addr string) (*smtpclient.Client, error) {
	conn, err := s.dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, err
	}
	c := smtpclient.NewClient(conn)
	if err := c.Hello(s.heloName); err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

// classify maps an SMTP client error to a recipient outcome: 5xx is
// permanent (bounced), everything else (4xx, or a network error that never
// reached a reply) is treated as transient (deferred).
func classify(err error) (status string, code int) {
	var smtpErr *smtpclient.SMTPError
	if errors.As(err, &smtpErr) {
		if smtpErr.Code >= 500 {
			return transport.StatusBounced, smtpErr.Code
		}
		return transport.StatusDeferred, smtpErr.Code
	}
	return transport.StatusDeferred, 0
}

func deferAll(rcpts []string, reason string) []transport.RcptResult {
	out := make([]transport.RcptResult, len(rcpts))
	for i, r := range rcpts {
		out[i] = transport.RcptResult{Rcpt: r, Status: transport.StatusDeferred, Error: reason}
	}
	return out
}

func deferOrBounceAll(rcpts []string, err error) []transport.RcptResult {
	status, code := classify(err)
	out := make([]transport.RcptResult, len(rcpts))
	for i, r := range rcpts {
		out[i] = transport.RcptResult{Rcpt: r, Status: status, Code: code, Error: err.Error()}
	}
	return out
}

// groupByDomain partitions envelope recipients by recipient domain
// (case-insensitive), preserving each address's original form for RCPT TO.
// Addresses with no parseable domain are returned separately in invalid —
// there's no domain to MX-resolve, so the caller must bounce them
// immediately rather than deferring them onto a retry ladder that can never
// make an unparseable address deliverable.
func groupByDomain(rcpts []string) (groups map[string][]string, invalid []string) {
	groups = map[string][]string{}
	for _, r := range rcpts {
		d, err := domainOf(r)
		if err != nil {
			invalid = append(invalid, r)
			continue
		}
		key := strings.ToLower(d)
		groups[key] = append(groups[key], r)
	}
	return groups, invalid
}

func domainOf(addr string) (string, error) {
	i := strings.LastIndexByte(addr, '@')
	if i < 0 || i == len(addr)-1 {
		return "", fmt.Errorf("unparseable address %q", addr)
	}
	return addr[i+1:], nil
}

type SigningKeys interface {
	ActiveKey(context.Context, string) (*model.DKIMKey, error)
}
