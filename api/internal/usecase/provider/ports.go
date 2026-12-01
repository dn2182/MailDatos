package provider

import (
	"context"
	"errors"
)

// Record is a required DNS record for a domain, sourced from Resend.
type Record struct {
	Record   string `json:"record"`
	Type     string `json:"type"`
	Name     string `json:"name"`
	Value    string `json:"value"`
	Priority string `json:"priority"`
	Status   string `json:"status"`
}

// Attachment is a decoded MIME attachment for a Resend send.
type Attachment struct {
	Filename string
	Content  []byte
}

// ReceivedAttachment is an inbound attachment's metadata from Resend's
// received-email attachments API. The bytes are fetched separately via
// DownloadAttachment(DownloadURL).
type ReceivedAttachment struct {
	Filename    string
	ContentType string
	DownloadURL string
}

// Message is a parsed outbound email mapped into Resend's send fields. Resend
// has no raw-MIME endpoint, so the queue worker decomposes stored MIME into
// this shape before sending.
type Message struct {
	IdempotencyKey string
	From           string
	To             []string
	Cc             []string
	Bcc            []string
	ReplyTo        string
	Subject        string
	Html           string
	Text           string
	Attachments    []Attachment
}

type Client interface {
	Validate(ctx context.Context) error
	CreateDomain(ctx context.Context, name string) (id string, records []Record, err error)
	FindDomain(ctx context.Context, name string) (id string, found bool, err error)
	EnsureDomainCapabilities(ctx context.Context, id string) error
	GetDomain(ctx context.Context, id string) (status string, records []Record, err error)
	VerifyDomain(ctx context.Context, id string) error
	// Send delivers a parsed message via the Resend API, returning the Resend
	// email id used to correlate later delivery-status webhooks.
	Send(ctx context.Context, msg Message) (emailID string, err error)
	// GetReceivedEmail fetches the full raw MIME of an inbound message. Resend's
	// email.received webhook is metadata-only; the body is retrieved here via
	// GET /emails/receiving/{id}, whose response carries a signed CloudFront URL
	// to the raw MIME which this method then downloads.
	GetReceivedEmail(ctx context.Context, emailID string) (rawMIME []byte, err error)
	// ListReceivedAttachments returns inbound attachment metadata (each with a
	// signed download URL) via GET /emails/receiving/{id}/attachments.
	ListReceivedAttachments(ctx context.Context, emailID string) ([]ReceivedAttachment, error)
	// DownloadAttachment fetches bytes from a signed attachment or raw-email
	// download URL (no Resend auth — the URL is pre-signed).
	DownloadAttachment(ctx context.Context, url string) ([]byte, error)
}

// Provider resolves the Client for a given sending domain at use time, so the
// per-domain API key can change at runtime (rotation, a newly-added domain
// key) without a restart. fromDomain "" resolves the instance-wide default
// key (account-level calls: domain registration, DNS verification). It
// returns nil when no key is configured for that domain — callers keep their
// plain nil checks for local-only mode.
type Provider func(ctx context.Context, fromDomain string) Client

// Event is the subset of a Resend webhook payload we act on. Resend delivers
// events via svix, so the signature headers are verified separately. For
// email.received the payload is metadata only (from/to/subject/email_id) — the
// body is fetched separately via GetReceivedEmail.
type Event struct {
	Type      string `json:"type"`
	CreatedAt string `json:"created_at"`
	Data      struct {
		EmailID string   `json:"email_id"`
		From    string   `json:"from"`
		To      []string `json:"to"`
		Subject string   `json:"subject"`
	} `json:"data"`
}

var ErrNotConfigured = errors.New("resend: no API key configured")

func StaticProvider(c Client) Provider {
	return func(context.Context, string) Client { return c }
}
