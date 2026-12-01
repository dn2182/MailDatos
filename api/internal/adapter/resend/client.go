// Package resend adapts the Resend SDK for domain management and mail delivery.
package resend

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"

	resendsdk "github.com/resend/resend-go/v2"

	"github.com/dn2182/MailDatos/api/internal/usecase/provider"
)

type client struct {
	sdk *resendsdk.Client
}

// New returns a Resend client, or nil when apiKey is empty so callers can
// detect the local-only mode with a plain nil check.
func New(apiKey string) provider.Client {
	if apiKey == "" {
		return nil
	}
	return &client{sdk: resendsdk.NewClient(apiKey)}
}

// NewProvider wraps a per-domain key lookup. Clients are cached by resolved
// key value rather than by domain: two domains sharing the same Resend
// secret share one SDK client, and a rotated value produces a fresh one. The
// lookup itself (backed by sp_resend_key_resolve, STABLE + indexed) runs on
// every call, so rotation is visible with no staleness beyond the in-flight
// send.
func NewProvider(lookup func(ctx context.Context, fromDomain string) string) provider.Provider {
	var mu sync.Mutex
	cache := map[string]provider.Client{}
	return func(ctx context.Context, fromDomain string) provider.Client {
		key := lookup(ctx, fromDomain)
		mu.Lock()
		defer mu.Unlock()
		c, ok := cache[key]
		if !ok {
			c = New(key)
			cache[key] = c
		}
		return c
	}
}

// StaticProvider always resolves to the given client (tests, fixed-key use).

func (c *client) Validate(ctx context.Context) error {
	_, err := c.sdk.Domains.ListWithContext(ctx)
	return err
}

func (c *client) CreateDomain(ctx context.Context, name string) (string, []provider.Record, error) {
	// Resend now treats sending and receiving as separate capabilities and
	// defaults receiving to disabled. MailDatos is a mailbox server, so every
	// provider-backed domain must explicitly enable both.
	params := struct {
		Name         string `json:"name"`
		Capabilities struct {
			Sending   string `json:"sending"`
			Receiving string `json:"receiving"`
		} `json:"capabilities"`
	}{Name: name}
	params.Capabilities.Sending = "enabled"
	params.Capabilities.Receiving = "enabled"
	req, err := c.sdk.NewRequest(ctx, http.MethodPost, "domains", &params)
	if err != nil {
		return "", nil, err
	}
	var resp resendsdk.CreateDomainResponse
	if _, err := c.sdk.Perform(req, &resp); err != nil {
		return "", nil, err
	}
	return resp.Id, convertRecords(resp.Records), nil
}

func (c *client) FindDomain(ctx context.Context, name string) (string, bool, error) {
	limit := 100
	var after *string
	for {
		resp, err := c.sdk.Domains.ListWithOptions(ctx, &resendsdk.ListOptions{Limit: &limit, After: after})
		if err != nil {
			return "", false, err
		}
		for _, domain := range resp.Data {
			if strings.EqualFold(domain.Name, name) {
				return domain.Id, true, nil
			}
		}
		if !resp.HasMore || len(resp.Data) == 0 {
			return "", false, nil
		}
		last := resp.Data[len(resp.Data)-1].Id
		after = &last
	}
}

func (c *client) EnsureDomainCapabilities(ctx context.Context, id string) error {
	params := struct {
		Capabilities struct {
			Sending   string `json:"sending"`
			Receiving string `json:"receiving"`
		} `json:"capabilities"`
	}{}
	params.Capabilities.Sending = "enabled"
	params.Capabilities.Receiving = "enabled"
	req, err := c.sdk.NewRequest(ctx, http.MethodPatch, "domains/"+id, &params)
	if err != nil {
		return err
	}
	_, err = c.sdk.Perform(req, nil)
	return err
}

func (c *client) GetDomain(ctx context.Context, id string) (string, []provider.Record, error) {
	d, err := c.sdk.Domains.GetWithContext(ctx, id)
	if err != nil {
		return "", nil, err
	}
	return d.Status, convertRecords(d.Records), nil
}

func (c *client) VerifyDomain(ctx context.Context, id string) error {
	_, err := c.sdk.Domains.VerifyWithContext(ctx, id)
	return err
}

func (c *client) Send(ctx context.Context, msg provider.Message) (string, error) {
	req := &resendsdk.SendEmailRequest{
		From:    msg.From,
		To:      msg.To,
		Cc:      msg.Cc,
		Bcc:     msg.Bcc,
		ReplyTo: msg.ReplyTo,
		Subject: msg.Subject,
		Html:    msg.Html,
		Text:    msg.Text,
	}
	for _, a := range msg.Attachments {
		req.Attachments = append(req.Attachments, &resendsdk.Attachment{
			Filename: a.Filename,
			Content:  a.Content,
		})
	}
	resp, err := c.sdk.Emails.SendWithOptions(ctx, req, &resendsdk.SendEmailOptions{IdempotencyKey: msg.IdempotencyKey})
	if err != nil {
		return "", err
	}
	return resp.Id, nil
}

// receivedEmailResponse is the subset of GET /emails/receiving/{id} we consume.
// The raw MIME is behind a signed CloudFront URL rather than returned inline.
type receivedEmailResponse struct {
	Raw struct {
		DownloadURL string `json:"download_url"`
		ExpiresAt   string `json:"expires_at"`
	} `json:"raw"`
}

func (c *client) GetReceivedEmail(ctx context.Context, emailID string) ([]byte, error) {
	req, err := c.sdk.NewRequest(ctx, http.MethodGet, "emails/receiving/"+emailID, nil)
	if err != nil {
		return nil, err
	}
	var resp receivedEmailResponse
	if _, err := c.sdk.Perform(req, &resp); err != nil {
		return nil, fmt.Errorf("resend: get received email %s: %w", emailID, err)
	}
	if resp.Raw.DownloadURL == "" {
		return nil, fmt.Errorf("resend: received email %s has no raw download url", emailID)
	}
	return c.DownloadAttachment(ctx, resp.Raw.DownloadURL)
}

func (c *client) ListReceivedAttachments(ctx context.Context, emailID string) ([]provider.ReceivedAttachment, error) {
	req, err := c.sdk.NewRequest(ctx, http.MethodGet, "emails/receiving/"+emailID+"/attachments", nil)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Data []struct {
			Filename    string `json:"filename"`
			ContentType string `json:"content_type"`
			DownloadURL string `json:"download_url"`
		} `json:"data"`
	}
	if _, err := c.sdk.Perform(req, &resp); err != nil {
		return nil, fmt.Errorf("resend: list received attachments %s: %w", emailID, err)
	}
	out := make([]provider.ReceivedAttachment, 0, len(resp.Data))
	for _, a := range resp.Data {
		out = append(out, provider.ReceivedAttachment{
			Filename:    a.Filename,
			ContentType: a.ContentType,
			DownloadURL: a.DownloadURL,
		})
	}
	return out, nil
}

func (c *client) DownloadAttachment(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("resend: download: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("resend: download failed: status %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func convertRecords(in []resendsdk.Record) []provider.Record {
	out := make([]provider.Record, 0, len(in))
	for _, r := range in {
		out = append(out, provider.Record{
			Record:   r.Record,
			Type:     r.Type,
			Name:     r.Name,
			Value:    r.Value,
			Priority: r.Priority.String(),
			Status:   r.Status,
		})
	}
	return out
}
