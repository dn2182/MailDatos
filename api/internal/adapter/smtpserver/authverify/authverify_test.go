package authverify

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"net"
	"strings"
	"testing"

	"github.com/emersion/go-msgauth/dkim"
	"github.com/emersion/go-msgauth/dmarc"
)

func testMessage(from string) []byte {
	return []byte(fmt.Sprintf(
		"From: %s\r\n"+
			"To: rcpt@example.net\r\n"+
			"Subject: hello\r\n"+
			"Date: Mon, 20 Jul 2026 00:00:00 +0000\r\n"+
			"Message-ID: <abc@example.com>\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/plain; charset=utf-8\r\n"+
			"\r\n"+
			"body\r\n", from))
}

// fixtureSPFResolver answers a single TXT query for domain with record and
// fails (as a fixture NXDOMAIN would) for anything else — enough to drive
// spf.CheckHostWithSender without touching real DNS.
type fixtureSPFResolver struct {
	domain string
	record string
}

func (f fixtureSPFResolver) LookupTXT(_ context.Context, name string) ([]string, error) {
	if strings.TrimSuffix(name, ".") == f.domain {
		return []string{f.record}, nil
	}
	return nil, &net.DNSError{Err: "no such host", Name: name, IsNotFound: true}
}

func (f fixtureSPFResolver) LookupMX(context.Context, string) ([]*net.MX, error) { return nil, nil }
func (f fixtureSPFResolver) LookupIPAddr(context.Context, string) ([]net.IPAddr, error) {
	return nil, nil
}

func (f fixtureSPFResolver) LookupAddr(context.Context, string) ([]string, error) { return nil, nil }

func TestHeaderSPFPass(t *testing.T) {
	ip := net.ParseIP("203.0.113.10")
	resolver := fixtureSPFResolver{domain: "example.com", record: "v=spf1 ip4:203.0.113.10 -all"}

	got := Header(context.Background(), Params{
		Identity:     "mx.example.net",
		RemoteIP:     ip,
		ClientHelo:   "sender.example.com",
		EnvelopeFrom: "alice@example.com",
		Raw:          testMessage("alice@example.com"),
		SPFResolver:  resolver,
		DKIMLookupTXT: func(string) ([]string, error) {
			return nil, &net.DNSError{IsNotFound: true}
		},
		DMARCLookupTXT: func(string) ([]string, error) {
			return nil, &net.DNSError{IsNotFound: true}
		},
	})

	if !strings.Contains(got, "spf=pass") {
		t.Fatalf("header = %q, want spf=pass", got)
	}
}

func TestHeaderSPFFailWrongIP(t *testing.T) {
	resolver := fixtureSPFResolver{domain: "example.com", record: "v=spf1 ip4:203.0.113.10 -all"}

	got := Header(context.Background(), Params{
		Identity:     "mx.example.net",
		RemoteIP:     net.ParseIP("198.51.100.9"),
		ClientHelo:   "sender.example.com",
		EnvelopeFrom: "alice@example.com",
		Raw:          testMessage("alice@example.com"),
		SPFResolver:  resolver,
		DKIMLookupTXT: func(string) ([]string, error) {
			return nil, &net.DNSError{IsNotFound: true}
		},
		DMARCLookupTXT: func(string) ([]string, error) {
			return nil, &net.DNSError{IsNotFound: true}
		},
	})

	if !strings.Contains(got, "spf=fail") {
		t.Fatalf("header = %q, want spf=fail", got)
	}
}

func TestHeaderNullSenderDegradesSPFToHelo(t *testing.T) {
	// MAIL FROM:<> has no domain; SPF falls back to evaluating the client's
	// HELO identity — this is what makes bounce delivery to our own MX
	// checkable at all.
	resolver := fixtureSPFResolver{domain: "sender.example.com", record: "v=spf1 ip4:203.0.113.10 -all"}

	got := Header(context.Background(), Params{
		Identity:     "mx.example.net",
		RemoteIP:     net.ParseIP("203.0.113.10"),
		ClientHelo:   "sender.example.com",
		EnvelopeFrom: "",
		Raw:          testMessage("alice@example.com"),
		SPFResolver:  resolver,
		DKIMLookupTXT: func(string) ([]string, error) {
			return nil, &net.DNSError{IsNotFound: true}
		},
		DMARCLookupTXT: func(string) ([]string, error) {
			return nil, &net.DNSError{IsNotFound: true}
		},
	})

	if !strings.Contains(got, "spf=pass") {
		t.Fatalf("header = %q, want spf=pass (via HELO fallback)", got)
	}
}

// signWithFreshKey signs raw for domain/selector with a freshly generated
// RSA key and returns the signed message plus a LookupTXT fixture that
// answers the corresponding DKIM public-key query.
func signWithFreshKey(t *testing.T, domain, selector string, raw []byte) ([]byte, func(string) ([]string, error)) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}

	var out bytes.Buffer
	if err := dkim.Sign(&out, bytes.NewReader(raw), &dkim.SignOptions{
		Domain:                 domain,
		Selector:               selector,
		Signer:                 key,
		HeaderCanonicalization: dkim.CanonicalizationRelaxed,
		BodyCanonicalization:   dkim.CanonicalizationRelaxed,
		HeaderKeys:             []string{"From", "To", "Subject", "Date", "Message-ID", "MIME-Version", "Content-Type"},
	}); err != nil {
		t.Fatalf("dkim.Sign: %v", err)
	}

	pubDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatalf("marshal public key: %v", err)
	}
	record := "v=DKIM1; k=rsa; p=" + base64.StdEncoding.EncodeToString(pubDER)
	queryName := selector + "._domainkey." + domain

	return out.Bytes(), func(name string) ([]string, error) {
		if strings.TrimSuffix(name, ".") == queryName {
			return []string{record}, nil
		}
		return nil, &net.DNSError{IsNotFound: true}
	}
}

func TestHeaderDKIMPassAndDMARCAlignedByDKIM(t *testing.T) {
	raw := testMessage("alice@example.com")
	signed, dkimLookup := signWithFreshKey(t, "example.com", "md1", raw)

	got := Header(context.Background(), Params{
		Identity:      "mx.example.net",
		RemoteIP:      net.ParseIP("203.0.113.10"),
		ClientHelo:    "sender.example.com",
		EnvelopeFrom:  "bounce@other.example",
		Raw:           signed,
		SPFResolver:   fixtureSPFResolver{domain: "other.example", record: "v=spf1 -all"},
		DKIMLookupTXT: dkimLookup,
		DMARCLookupTXT: func(name string) ([]string, error) {
			if strings.TrimSuffix(name, ".") == "_dmarc.example.com" {
				return []string{"v=DMARC1; p=none; adkim=r"}, nil
			}
			return nil, &net.DNSError{IsNotFound: true}
		},
	})

	if !strings.Contains(got, "dkim=pass") {
		t.Fatalf("header = %q, want dkim=pass", got)
	}
	if !strings.Contains(got, "dmarc=pass") {
		t.Fatalf("header = %q, want dmarc=pass (SPF fails but DKIM aligns)", got)
	}
}

func TestHeaderDMARCFailWhenMisaligned(t *testing.T) {
	raw := testMessage("alice@example.com")
	// Signed for an unrelated domain — no alignment with the header From.
	signed, dkimLookup := signWithFreshKey(t, "unrelated.example", "md1", raw)

	got := Header(context.Background(), Params{
		Identity:      "mx.example.net",
		RemoteIP:      net.ParseIP("203.0.113.10"),
		ClientHelo:    "sender.example.com",
		EnvelopeFrom:  "bounce@other.example",
		Raw:           signed,
		SPFResolver:   fixtureSPFResolver{domain: "other.example", record: "v=spf1 -all"},
		DKIMLookupTXT: dkimLookup,
		DMARCLookupTXT: func(name string) ([]string, error) {
			if strings.TrimSuffix(name, ".") == "_dmarc.example.com" {
				return []string{"v=DMARC1; p=quarantine; adkim=s; aspf=s"}, nil
			}
			return nil, &net.DNSError{IsNotFound: true}
		},
	})

	if !strings.Contains(got, "dmarc=fail") {
		t.Fatalf("header = %q, want dmarc=fail", got)
	}
}

func TestHeaderDMARCNoneWhenNoPolicy(t *testing.T) {
	got := Header(context.Background(), Params{
		Identity:     "mx.example.net",
		RemoteIP:     net.ParseIP("203.0.113.10"),
		ClientHelo:   "sender.example.com",
		EnvelopeFrom: "alice@example.com",
		Raw:          testMessage("alice@example.com"),
		SPFResolver:  fixtureSPFResolver{domain: "example.com", record: "v=spf1 -all"},
		DKIMLookupTXT: func(string) ([]string, error) {
			return nil, &net.DNSError{IsNotFound: true}
		},
		DMARCLookupTXT: func(string) ([]string, error) {
			return nil, &net.DNSError{IsNotFound: true}
		},
	})

	if !strings.Contains(got, "dmarc=none") {
		t.Fatalf("header = %q, want dmarc=none (no policy published)", got)
	}
}

func TestAlignedRelaxedVsStrict(t *testing.T) {
	cases := []struct {
		mode dmarc.AlignmentMode
		a, b string
		want bool
	}{
		{dmarc.AlignmentStrict, "example.com", "example.com", true},
		{dmarc.AlignmentStrict, "example.com", "mail.example.com", false},
		{dmarc.AlignmentRelaxed, "example.com", "mail.example.com", true},
		{dmarc.AlignmentRelaxed, "example.com", "other.com", false},
	}
	for _, c := range cases {
		if got := aligned(c.mode, c.a, c.b); got != c.want {
			t.Errorf("aligned(%v, %q, %q) = %v, want %v", c.mode, c.a, c.b, got, c.want)
		}
	}
}
