// Package resendsender converts queued MIME messages into Resend API requests.
// Each request gets a provider ID shared by its envelope recipients. Blind-only
// batches are split by the queue so recipients cannot see each other's addresses.
package resendsender

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/emersion/go-message"
	"github.com/emersion/go-message/mail"

	"github.com/dn2182/MailDatos/api/internal/usecase/provider"
	"github.com/dn2182/MailDatos/api/internal/usecase/transport"
)

type Sender struct {
	provider provider.Provider
}

// New accepts a Provider so the API key stays runtime-editable; a nil
// provider behaves as "never configured" (local-only mode).
func New(resolve provider.Provider) *Sender {
	if resolve == nil {
		resolve = provider.StaticProvider(nil)
	}
	return &Sender{provider: resolve}
}

func (s *Sender) Send(ctx context.Context, envelopeFrom string, rcpts []string, raw []byte) ([]transport.RcptResult, error) {
	// The key is resolved from the envelope From (RFC5321 MAIL FROM), not the
	// message's header From used below in parseMIME. The envelope address is
	// the one SMTP AUTH/relay policy actually authenticated for this send; the
	// header From is attacker-controlled MIME content and resolving off it
	// would let any sender pick which domain's key pays for their mail.
	fromDomain, err := domainOf(envelopeFrom)
	if err != nil {
		return nil, fmt.Errorf("resendsender: %w", err)
	}
	client := s.provider(ctx, fromDomain)
	if client == nil {
		return nil, fmt.Errorf("%w (sending domain %s)", provider.ErrNotConfigured, fromDomain)
	}

	msg, err := parseMIME(envelopeFrom, rcpts, raw)
	if err != nil {
		return nil, err
	}
	hash := sha256.New()
	_, _ = hash.Write([]byte(envelopeFrom))
	for _, rcpt := range rcpts {
		_, _ = hash.Write([]byte{0})
		_, _ = hash.Write([]byte(rcpt))
	}
	_, _ = hash.Write([]byte{0})
	_, _ = hash.Write(raw)
	msg.IdempotencyKey = "maildatos-" + hex.EncodeToString(hash.Sum(nil))

	emailID, err := client.Send(ctx, msg)
	if err != nil {
		return nil, err
	}

	results := make([]transport.RcptResult, len(rcpts))
	for i, r := range rcpts {
		results[i] = transport.RcptResult{Rcpt: r, Status: transport.StatusSent, ProviderID: emailID}
	}
	return results, nil
}

// parseMIME decomposes a stored raw message into the Resend send shape.
// Envelope recipients (from RCPT TO) that don't appear in the To/Cc headers
// are added as Bcc so no intended recipient is dropped.
func parseMIME(envelopeFrom string, envelopeTo []string, raw []byte) (provider.Message, error) {
	mr, err := mail.CreateReader(bytes.NewReader(raw))
	if err != nil && !message.IsUnknownCharset(err) {
		return provider.Message{}, err
	}

	h := mr.Header
	out := provider.Message{
		From: envelopeFrom,

		ReplyTo: firstAddr(h, "Reply-To"),
	}
	if err := setRecipients(&out, h, envelopeTo); err != nil {
		return provider.Message{}, err
	}
	if subj, err := h.Subject(); err == nil {
		out.Subject = subj
	}
	if from := firstAddr(h, "From"); from != "" {
		out.From = from
	}

	for {
		p, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil && !message.IsUnknownCharset(err) {
			return provider.Message{}, err
		}
		switch head := p.Header.(type) {
		case *mail.InlineHeader:
			body, _ := io.ReadAll(p.Body)
			contentType, _, _ := head.ContentType()
			if contentType == "text/html" {
				out.Html += string(body)
			} else {
				out.Text += string(body)
			}
		case *mail.AttachmentHeader:
			body, _ := io.ReadAll(p.Body)
			filename, _ := head.Filename()
			out.Attachments = append(out.Attachments, provider.Attachment{
				Filename: filename,
				Content:  body,
			})
		}
	}

	return out, nil
}

func recipientKey(addr string) string {
	at := strings.LastIndexByte(addr, '@')
	if at < 0 {
		return addr
	}
	return addr[:at+1] + strings.ToLower(addr[at+1:])
}

func setRecipients(out *provider.Message, h mail.Header, envelope []string) error {
	if len(envelope) == 0 {
		return errors.New("empty recipient envelope")
	}
	remaining := make(map[string]bool, len(envelope))
	for _, addr := range envelope {
		remaining[recipientKey(addr)] = true
	}
	collect := func(field string) []string {
		var matches []string
		addresses, _ := h.AddressList(field)
		for _, addr := range addresses {
			key := recipientKey(addr.Address)
			if remaining[key] {
				matches = append(matches, formatAddr(addr))
				delete(remaining, key)
			}
		}
		return matches
	}
	out.To = collect("To")
	out.Cc = collect("Cc")
	out.Bcc = collect("Bcc")
	for _, addr := range envelope {
		key := recipientKey(addr)
		if remaining[key] {
			out.Bcc = append(out.Bcc, addr)
			delete(remaining, key)
		}
	}
	if len(out.To) == 0 {
		switch {
		case len(out.Cc) > 0:
			out.To, out.Cc = out.Cc[:1], out.Cc[1:]
		case len(out.Bcc) == 1:
			out.To, out.Bcc = out.Bcc, nil
		default:
			return transport.ErrSeparateRecipients
		}
	}
	return nil
}

func firstAddr(h mail.Header, key string) string {
	list, err := h.AddressList(key)
	if err != nil || len(list) == 0 {
		return ""
	}
	return formatAddr(list[0])
}

// formatAddr renders an address the way Resend's API accepts: a display name
// yields "Name <a@b>", but a bare address must stay "a@b" — Address.String()
// would produce "<a@b>", which Resend rejects as an invalid `from` field.
func formatAddr(a *mail.Address) string {
	if a.Name == "" {
		return a.Address
	}
	return a.String()
}

func domainOf(addr string) (string, error) {
	i := strings.LastIndexByte(addr, '@')
	if i < 0 || i == len(addr)-1 {
		return "", fmt.Errorf("unparseable address %q", addr)
	}
	return addr[i+1:], nil
}
