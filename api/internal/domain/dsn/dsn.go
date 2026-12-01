// Package dsn builds minimal RFC 3464 delivery-status-notification messages
// for a permanently bounced direct-transport recipient. The result is meant
// to be delivered locally into the sender's own INBOX (never sent back out
// over SMTP) — there is no schema and no outbound send here.
package dsn

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Params describes one bounced recipient of one sent message.
type Params struct {
	// SenderAddr is the mailbox owner who sent the bounced message — the
	// DSN's own recipient.
	SenderAddr string
	// OriginalRaw is the message that bounced; only its headers are quoted.
	OriginalRaw []byte
	// Rcpt is the recipient address that could not be delivered.
	Rcpt string
	// Code is the remote SMTP reply code (0 if the failure never reached one).
	Code int
	// Reason is the remote server's error text.
	Reason string
}

// Message is a built DSN plus the header values a caller needs to store it
// via sp_message_insert without re-parsing what was just generated.
type Message struct {
	Raw       []byte
	Subject   string
	MessageID string
}

// Build assembles the DSN: a human-readable part, a message/delivery-status
// part carrying the remote code/reason, and the original message's headers.
func Build(p Params) Message {
	boundary := "dsn-" + uuid.NewString()
	senderDomain := domainOf(p.SenderAddr)
	const subject = "Undelivered Mail Returned to Sender"
	messageID := fmt.Sprintf("%s@%s", uuid.NewString(), sanitize(senderDomain))

	var b bytes.Buffer
	fmt.Fprintf(&b, "From: MAILER-DAEMON@%s\r\n", sanitize(senderDomain))
	fmt.Fprintf(&b, "To: %s\r\n", sanitize(p.SenderAddr))
	fmt.Fprintf(&b, "Subject: %s\r\n", subject)
	fmt.Fprintf(&b, "Date: %s\r\n", time.Now().Format(time.RFC1123Z))
	fmt.Fprintf(&b, "Message-ID: <%s>\r\n", messageID)
	b.WriteString("Auto-Submitted: auto-replied\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	fmt.Fprintf(&b, "Content-Type: multipart/report; report-type=delivery-status;\r\n boundary=\"%s\"\r\n", boundary)
	b.WriteString("\r\n")
	b.WriteString("This is a multi-part message in MIME format.\r\n\r\n")

	fmt.Fprintf(&b, "--%s\r\n", boundary)
	b.WriteString("Content-Type: text/plain; charset=utf-8\r\n\r\n")
	fmt.Fprintf(&b, "This is an automatically generated delivery status notification.\r\n\r\n"+
		"Delivery to the following recipient failed permanently:\r\n\r\n"+
		"    %s\r\n\r\n"+
		"The remote server said:\r\n\r\n"+
		"    %d %s\r\n", p.Rcpt, p.Code, p.Reason)

	fmt.Fprintf(&b, "--%s\r\n", boundary)
	b.WriteString("Content-Type: message/delivery-status\r\n\r\n")
	fmt.Fprintf(&b, "Reporting-MTA: dns; %s\r\n\r\n", sanitize(senderDomain))
	fmt.Fprintf(&b, "Final-Recipient: rfc822; %s\r\n", sanitize(p.Rcpt))
	b.WriteString("Action: failed\r\n")
	fmt.Fprintf(&b, "Status: %s\r\n", statusCode(p.Code))
	fmt.Fprintf(&b, "Diagnostic-Code: smtp; %d %s\r\n\r\n", p.Code, sanitize(p.Reason))

	fmt.Fprintf(&b, "--%s\r\n", boundary)
	b.WriteString("Content-Type: message/rfc822-headers\r\n\r\n")
	b.Write(originalHeaders(p.OriginalRaw))
	b.WriteString("\r\n")

	fmt.Fprintf(&b, "--%s--\r\n", boundary)
	return Message{Raw: b.Bytes(), Subject: subject, MessageID: messageID}
}

// statusCode maps an SMTP reply code to an RFC 3463 enhanced status code. It
// is a best-effort class mapping (no real enhanced code is available from a
// plain reply), which is enough for a human/MUA reading the DSN.
func statusCode(code int) string {
	if code < 100 {
		return "5.0.0"
	}
	return fmt.Sprintf("%d.0.0", code/100)
}

// originalHeaders returns the header block of raw (everything before the
// first blank line), verbatim, as required by message/rfc822-headers.
func originalHeaders(raw []byte) []byte {
	if i := bytes.Index(raw, []byte("\r\n\r\n")); i >= 0 {
		return raw[:i+2]
	}
	if i := bytes.Index(raw, []byte("\n\n")); i >= 0 {
		return raw[:i+1]
	}
	return raw
}

func domainOf(addr string) string {
	i := strings.LastIndexByte(addr, '@')
	if i < 0 || i == len(addr)-1 {
		return "localhost"
	}
	return addr[i+1:]
}

func sanitize(v string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(v)
}
