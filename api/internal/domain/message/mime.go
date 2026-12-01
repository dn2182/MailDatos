package message

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/emersion/go-message"
	"github.com/emersion/go-message/mail"
	"github.com/google/uuid"
)

// Headers is the header metadata extracted from an inbound raw message, used
// for the mailbox insert and autoreply.
type Headers struct {
	MessageID string
	Subject   string
	From      string   // bare address of the first From
	To        []string // bare addresses of the To header
}

// ParseHeaders extracts message metadata from raw MIME. Parse failures degrade to
// empty fields rather than dropping the message — the raw body is stored as-is.
func ParseHeaders(raw []byte) Headers {
	var m Headers
	mr, err := mail.CreateReader(bytes.NewReader(raw))
	if mr == nil || (err != nil && !message.IsUnknownCharset(err)) {
		return m
	}
	h := mr.Header
	if id, err := h.MessageID(); err == nil {
		m.MessageID = id
	}
	if subj, err := h.Subject(); err == nil {
		m.Subject = subj
	}
	if list, err := h.AddressList("From"); err == nil && len(list) > 0 {
		m.From = list[0].Address
	}
	if list, err := h.AddressList("To"); err == nil {
		for _, a := range list {
			m.To = append(m.To, a.Address)
		}
	}
	return m
}

// RewriteForwardHeaders rewrites an inbound message's addressing headers for
// forwarding to an external address, applied uniformly ahead of either
// transport.Sender: From/To/Cc/Bcc/Reply-To are replaced, everything
// else (Subject, Date, Message-ID, Content-Type, body, attachments) passes
// through byte-exact. Rewriting From is what makes this correct for direct
// transport — DKIM signs whatever the header literally says, so the visible
// From must already be the domain being signed for, not the original
// external sender's.
func RewriteForwardHeaders(raw []byte, from, to, replyTo string) []byte {
	headerEnd := findHeaderEnd(raw)
	header, rest := raw[:headerEnd], raw[headerEnd:]

	drop := map[string]bool{"from": true, "to": true, "cc": true, "bcc": true, "reply-to": true}
	var kept strings.Builder
	for _, line := range splitHeaderLines(header) {
		if !drop[headerFieldName(line)] {
			kept.WriteString(line)
		}
	}

	var b bytes.Buffer
	fmt.Fprintf(&b, "From: %s\r\n", sanitizeHeader(from))
	fmt.Fprintf(&b, "To: %s\r\n", sanitizeHeader(to))
	if replyTo != "" {
		fmt.Fprintf(&b, "Reply-To: %s\r\n", sanitizeHeader(replyTo))
	}
	b.WriteString(kept.String())
	b.Write(rest)
	return b.Bytes()
}

// findHeaderEnd returns the index in raw just past the header/body blank
// line, so the body (everything from that index on) can be reattached
// verbatim.
func findHeaderEnd(raw []byte) int {
	if i := bytes.Index(raw, []byte("\r\n\r\n")); i >= 0 {
		return i + 4
	}
	if i := bytes.Index(raw, []byte("\n\n")); i >= 0 {
		return i + 2
	}
	return len(raw)
}

// splitHeaderLines groups a raw header block's physical lines into logical
// header fields, folding RFC 5322 continuation lines (those starting with
// whitespace) into the field they continue. Each returned string retains its
// original line terminator(s) so unmodified fields reattach byte-exact.
func splitHeaderLines(header []byte) []string {
	nl := "\n"
	if bytes.Contains(header, []byte("\r\n")) {
		nl = "\r\n"
	}

	var physical []string
	rest := header
	for len(rest) > 0 {
		i := bytes.Index(rest, []byte(nl))
		if i < 0 {
			physical = append(physical, string(rest))
			break
		}
		physical = append(physical, string(rest[:i+len(nl)]))
		rest = rest[i+len(nl):]
	}

	var logical []string
	for _, p := range physical {
		if len(p) > 0 && (p[0] == ' ' || p[0] == '\t') && len(logical) > 0 {
			logical[len(logical)-1] += p
		} else {
			logical = append(logical, p)
		}
	}
	return logical
}

// headerFieldName returns the lowercased field name of one logical header
// line ("From" in "From: a@b\r\n"), or "" if it doesn't look like one.
func headerFieldName(line string) string {
	i := strings.IndexByte(line, ':')
	if i < 0 {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(line[:i]))
}

// BuildText assembles a minimal RFC 5322 text/plain message. Header
// values are stripped of CR/LF to prevent header injection.
func BuildText(from, to, subject, body string) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "From: %s\r\n", sanitizeHeader(from))
	fmt.Fprintf(&b, "To: %s\r\n", sanitizeHeader(to))
	fmt.Fprintf(&b, "Subject: %s\r\n", sanitizeHeader(subject))
	fmt.Fprintf(&b, "Date: %s\r\n", time.Now().Format(time.RFC1123Z))
	fmt.Fprintf(&b, "Message-ID: <%s@maildatos>\r\n", uuid.NewString())
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
	b.WriteString("\r\n")
	b.WriteString(body)
	return b.Bytes()
}

func sanitizeHeader(v string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(v)
}

// SplitAddress splits an email address into local part and domain. ok is false
// when the address has no single '@'.
func SplitAddress(addr string) (local, domain string, ok bool) {
	// Tolerate a display-name form ("Name <a@b>") by parsing first.
	if parsed, err := mail.ParseAddress(addr); err == nil {
		addr = parsed.Address
	}
	at := strings.LastIndex(addr, "@")
	if at <= 0 || at == len(addr)-1 {
		return "", "", false
	}
	return addr[:at], addr[at+1:], true
}
