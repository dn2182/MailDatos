package direct

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"strings"
	"testing"

	"github.com/emersion/go-msgauth/dkim"
)

func testRawMessage() []byte {
	return []byte(
		"From: sender@example.com\r\n" +
			"To: rcpt@example.net\r\n" +
			"Subject: hello\r\n" +
			"Date: Mon, 20 Jul 2026 00:00:00 +0000\r\n" +
			"Message-ID: <abc@example.com>\r\n" +
			"MIME-Version: 1.0\r\n" +
			"Content-Type: text/plain; charset=utf-8\r\n" +
			"\r\n" +
			"body\r\n")
}

func generateTestKeyPEM(t *testing.T) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("marshal pkcs8: %v", err)
	}
	block := &pem.Block{Type: "PRIVATE KEY", Bytes: der}
	return string(pem.EncodeToMemory(block))
}

func TestSignMessageVerifiesWithPublicKey(t *testing.T) {
	privPEM := generateTestKeyPEM(t)
	block, _ := pem.Decode([]byte(privPEM))
	if block == nil {
		t.Fatal("decode test key: no PEM block")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		t.Fatalf("parse test key: %v", err)
	}
	rsaKey, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		t.Fatalf("test key is %T, want *rsa.PrivateKey", parsed)
	}

	signed, err := signMessage("example.com", "md1", privPEM, testRawMessage())
	if err != nil {
		t.Fatalf("signMessage: %v", err)
	}
	if !bytes.Contains(signed, []byte("DKIM-Signature:")) {
		t.Fatalf("signed message missing DKIM-Signature header:\n%s", signed)
	}

	pubDER, err := x509.MarshalPKIXPublicKey(&rsaKey.PublicKey)
	if err != nil {
		t.Fatalf("marshal public key: %v", err)
	}

	verifications, err := dkim.VerifyWithOptions(bytes.NewReader(signed), &dkim.VerifyOptions{
		LookupTXT: func(domain string) ([]string, error) {
			if !strings.HasPrefix(domain, "md1._domainkey.example.com") {
				t.Fatalf("unexpected DKIM query domain %q", domain)
			}
			return []string{"v=DKIM1; k=rsa; p=" + base64.StdEncoding.EncodeToString(pubDER)}, nil
		},
	})
	if err != nil {
		t.Fatalf("dkim.VerifyWithOptions: %v", err)
	}
	if len(verifications) != 1 {
		t.Fatalf("got %d verifications, want 1", len(verifications))
	}
	v := verifications[0]
	if v.Err != nil {
		t.Fatalf("verification failed: %v", v.Err)
	}
	if v.Domain != "example.com" {
		t.Errorf("verified domain = %q, want %q", v.Domain, "example.com")
	}
}

func TestSignMessageRejectsInvalidKey(t *testing.T) {
	if _, err := signMessage("example.com", "md1", "not a pem key", testRawMessage()); err == nil {
		t.Fatal("signMessage with garbage key: want error, got nil")
	}
}
