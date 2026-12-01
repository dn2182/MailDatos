package resendsender

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/dn2182/MailDatos/api/internal/usecase/provider"
	"github.com/dn2182/MailDatos/api/internal/usecase/transport"
)

type captureClient struct{ messages []provider.Message }

func (c *captureClient) Validate(context.Context) error { return nil }
func (c *captureClient) CreateDomain(context.Context, string) (string, []provider.Record, error) {
	return "", nil, nil
}

func (c *captureClient) FindDomain(context.Context, string) (string, bool, error) {
	return "", false, nil
}

func (c *captureClient) EnsureDomainCapabilities(context.Context, string) error { return nil }
func (c *captureClient) GetDomain(context.Context, string) (string, []provider.Record, error) {
	return "", nil, nil
}

func (c *captureClient) VerifyDomain(context.Context, string) error { return nil }
func (c *captureClient) Send(_ context.Context, msg provider.Message) (string, error) {
	c.messages = append(c.messages, msg)
	return "email-id", nil
}

func (c *captureClient) GetReceivedEmail(context.Context, string) ([]byte, error) { return nil, nil }
func (c *captureClient) ListReceivedAttachments(context.Context, string) ([]provider.ReceivedAttachment, error) {
	return nil, nil
}

func (c *captureClient) DownloadAttachment(context.Context, string) ([]byte, error) { return nil, nil }

func TestSendUsesStableContentIdempotencyKey(t *testing.T) {
	c := &captureClient{}
	sender := New(provider.StaticProvider(c))
	raw := []byte("From: a@example.com\r\nTo: b@example.net\r\nSubject: test\r\n\r\nbody\r\n")

	for range 2 {
		if _, err := sender.Send(context.Background(), "a@example.com", []string{"b@example.net"}, raw); err != nil {
			t.Fatal(err)
		}
	}
	if len(c.messages) != 2 || c.messages[0].IdempotencyKey == "" {
		t.Fatalf("missing idempotency keys: %#v", c.messages)
	}
	if c.messages[0].IdempotencyKey != c.messages[1].IdempotencyKey {
		t.Fatalf("retry keys differ: %q != %q", c.messages[0].IdempotencyKey, c.messages[1].IdempotencyKey)
	}
}

// domainRoutedProvider hands back a distinct client per envelope-From domain,
// recording which domain each call resolved — the shape of the real
// store-backed provider main.go wires up.
func domainRoutedProvider(clients map[string]provider.Client) (provider.Provider, *[]string) {
	var seen []string
	return func(_ context.Context, domain string) provider.Client {
		seen = append(seen, domain)
		return clients[domain]
	}, &seen
}

func TestSendResolvesKeyFromEnvelopeFromDomain(t *testing.T) {
	dom1Client := &captureClient{}
	dom2Client := &captureClient{}
	provider, seen := domainRoutedProvider(map[string]provider.Client{
		"dom1.test": dom1Client,
		"dom2.test": dom2Client,
	})
	sender := New(provider)
	raw := []byte("To: rcpt@example.net\r\nSubject: test\r\n\r\nbody\r\n")

	if _, err := sender.Send(context.Background(), "a@dom1.test", []string{"rcpt@example.net"}, raw); err != nil {
		t.Fatal(err)
	}
	if _, err := sender.Send(context.Background(), "b@dom2.test", []string{"rcpt@example.net"}, raw); err != nil {
		t.Fatal(err)
	}

	if len(dom1Client.messages) != 1 || len(dom2Client.messages) != 1 {
		t.Fatalf("expected one send routed to each domain's client, got dom1=%d dom2=%d",
			len(dom1Client.messages), len(dom2Client.messages))
	}
	if got := *seen; len(got) != 2 || got[0] != "dom1.test" || got[1] != "dom2.test" {
		t.Fatalf("provider resolved unexpected domains: %v", got)
	}
}

// TestSendResolvesEnvelopeFromNotHeaderFrom is the anti-spoof guarantee: the
// key must come from the authenticated envelope From, not the
// attacker-controlled MIME header From that parseMIME later substitutes into
// the outgoing message.
func TestSendResolvesEnvelopeFromNotHeaderFrom(t *testing.T) {
	envelopeDomainClient := &captureClient{}
	headerDomainClient := &captureClient{}
	provider, seen := domainRoutedProvider(map[string]provider.Client{
		"envelope.test": envelopeDomainClient,
		"header.test":   headerDomainClient,
	})
	sender := New(provider)
	raw := []byte("From: spoofed@header.test\r\nTo: rcpt@example.net\r\nSubject: test\r\n\r\nbody\r\n")

	if _, err := sender.Send(context.Background(), "authenticated@envelope.test", []string{"rcpt@example.net"}, raw); err != nil {
		t.Fatal(err)
	}

	if len(envelopeDomainClient.messages) != 1 {
		t.Fatalf("expected the send routed to the envelope domain's client, got %d", len(envelopeDomainClient.messages))
	}
	if len(headerDomainClient.messages) != 0 {
		t.Fatalf("send must not resolve off the header From domain")
	}
	if got := *seen; len(got) != 1 || got[0] != "envelope.test" {
		t.Fatalf("provider resolved unexpected domain: %v", got)
	}
}

func TestSendNilClientReturnsErrNotConfigured(t *testing.T) {
	sender := New(provider.StaticProvider(nil))
	raw := []byte("To: rcpt@example.net\r\nSubject: test\r\n\r\nbody\r\n")

	_, err := sender.Send(context.Background(), "a@unconfigured.test", []string{"rcpt@example.net"}, raw)
	if !errors.Is(err, provider.ErrNotConfigured) {
		t.Fatalf("expected ErrNotConfigured, got %v", err)
	}
}

func TestSendUnparseableEnvelopeFromErrors(t *testing.T) {
	sender := New(provider.StaticProvider(&captureClient{}))
	raw := []byte("To: rcpt@example.net\r\nSubject: test\r\n\r\nbody\r\n")

	if _, err := sender.Send(context.Background(), "not-an-address", []string{"rcpt@example.net"}, raw); err == nil {
		t.Fatal("expected an error for an unparseable envelope From")
	}
}

// TestSendFormatsBareAddressesWithoutAngleBrackets: Resend accepts "a@b" or
// "Name <a@b>" but rejects the bare-angle "<a@b>" that net/mail's
// Address.String() produces for a nameless address.
func TestSendFormatsBareAddressesWithoutAngleBrackets(t *testing.T) {
	c := &captureClient{}
	sender := New(provider.StaticProvider(c))
	raw := []byte("From: a@example.com\r\nTo: Bob <b@example.net>, c@example.org\r\nSubject: test\r\n\r\nbody\r\n")

	if _, err := sender.Send(context.Background(), "a@example.com", []string{"b@example.net", "c@example.org"}, raw); err != nil {
		t.Fatal(err)
	}
	if len(c.messages) != 1 {
		t.Fatalf("want 1 message, got %d", len(c.messages))
	}
	m := c.messages[0]
	if m.From != "a@example.com" {
		t.Fatalf("bare From must stay bare, got %q", m.From)
	}
	if len(m.To) != 2 || m.To[0] != `"Bob" <b@example.net>` || m.To[1] != "c@example.org" {
		t.Fatalf("unexpected To formatting: %#v", m.To)
	}
}

func TestResendUsesOnlyRemainingEnvelopeRecipients(t *testing.T) {
	raw := []byte("To: local@host.test, User@REMOTE.test\r\nCc: other@remote.test, stale@host.test\r\nBcc: stale-blind@host.test\r\n\r\nbody")
	m, err := parseMIME("from@host.test", []string{"User@remote.test", "other@remote.test", "hidden@remote.test"}, raw)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(m.To, []string{"User@REMOTE.test"}) || !slices.Equal(m.Cc, []string{"other@remote.test"}) || !slices.Equal(m.Bcc, []string{"hidden@remote.test"}) {
		t.Fatalf("unexpected recipients: %+v", m)
	}

	if _, err := parseMIME("from@host.test", []string{"blind@remote.test", "hidden@remote.test"}, raw); !errors.Is(err, transport.ErrSeparateRecipients) {
		t.Fatalf("blind recipients: %v", err)
	}
	m, err = parseMIME("from@host.test", []string{"blind@remote.test"}, raw)
	if err != nil || !slices.Equal(m.To, []string{"blind@remote.test"}) || len(m.Cc)+len(m.Bcc) != 0 {
		t.Fatalf("single blind recipient: %+v, %v", m, err)
	}
}
