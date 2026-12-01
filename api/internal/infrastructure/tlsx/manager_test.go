package tlsx

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// writeKeypair writes a fresh self-signed cert/key to certPath/keyPath and
// returns the certificate serial so a test can tell two generations apart.
func writeKeypair(t *testing.T, certPath, keyPath string, serial int64) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("gen key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(serial),
		Subject:      pkix.Name{CommonName: "localhost"},
		NotBefore:    time.Unix(0, 0),
		NotAfter:     time.Unix(1<<31-1, 0),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create cert: %v", err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatalf("marshal key: %v", err)
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	if err := os.WriteFile(certPath, certPEM, 0o600); err != nil {
		t.Fatalf("write cert: %v", err)
	}
	if err := os.WriteFile(keyPath, keyPEM, 0o600); err != nil {
		t.Fatalf("write key: %v", err)
	}
}

func serialOf(t *testing.T, cert *tls.Certificate) *big.Int {
	t.Helper()
	leaf, err := x509.ParseCertificate(cert.Certificate[0])
	if err != nil {
		t.Fatalf("parse leaf: %v", err)
	}
	return leaf.SerialNumber
}

func TestReloadSwapsCertificate(t *testing.T) {
	dir := t.TempDir()
	certPath := filepath.Join(dir, "cert.pem")
	keyPath := filepath.Join(dir, "key.pem")
	writeKeypair(t, certPath, keyPath, 1001)

	m, err := NewManager(certPath, keyPath)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	got, err := m.getCertificate(nil)
	if err != nil {
		t.Fatalf("getCertificate: %v", err)
	}
	if serialOf(t, got).Int64() != 1001 {
		t.Fatalf("initial serial = %s, want 1001", serialOf(t, got))
	}

	// Overwrite the files (a certbot renewal) and reload.
	writeKeypair(t, certPath, keyPath, 2002)
	if err := m.Reload(); err != nil {
		t.Fatalf("Reload: %v", err)
	}
	got, err = m.getCertificate(nil)
	if err != nil {
		t.Fatalf("getCertificate after reload: %v", err)
	}
	if serialOf(t, got).Int64() != 2002 {
		t.Fatalf("post-reload serial = %s, want 2002", serialOf(t, got))
	}
}

func TestReloadKeepsPreviousOnError(t *testing.T) {
	dir := t.TempDir()
	certPath := filepath.Join(dir, "cert.pem")
	keyPath := filepath.Join(dir, "key.pem")
	writeKeypair(t, certPath, keyPath, 3003)

	m, err := NewManager(certPath, keyPath)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	// A truncated/garbage cert file (mid-renewal) must not blank the live cert.
	if err := os.WriteFile(certPath, []byte("not a cert"), 0o600); err != nil {
		t.Fatalf("corrupt cert: %v", err)
	}
	if err := m.Reload(); err == nil {
		t.Fatal("Reload of a bad keypair should error")
	}
	got, err := m.getCertificate(nil)
	if err != nil {
		t.Fatalf("getCertificate: %v", err)
	}
	if got == nil || serialOf(t, got).Int64() != 3003 {
		t.Fatalf("live cert changed after a failed reload; want serial 3003")
	}
}

func TestNewManagerFailsFastOnMissingFiles(t *testing.T) {
	if _, err := NewManager("/nonexistent/cert.pem", "/nonexistent/key.pem"); err == nil {
		t.Fatal("NewManager should fail when files are missing")
	}
}

func TestServerConfigHardening(t *testing.T) {
	dir := t.TempDir()
	certPath := filepath.Join(dir, "cert.pem")
	keyPath := filepath.Join(dir, "key.pem")
	writeKeypair(t, certPath, keyPath, 4004)

	m, err := NewManager(certPath, keyPath)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	c := m.ServerConfig()
	if c.MinVersion != tls.VersionTLS12 {
		t.Fatalf("MinVersion = %d, want TLS 1.2 (%d)", c.MinVersion, tls.VersionTLS12)
	}
	if c.GetCertificate == nil {
		t.Fatal("GetCertificate must be set so reloads are picked up per handshake")
	}
	if len(c.CipherSuites) == 0 {
		t.Fatal("CipherSuites must pin the TLS 1.2 allow-list")
	}
	// No insecure suite may appear in the list.
	insecure := map[uint16]bool{
		tls.TLS_RSA_WITH_AES_128_CBC_SHA:       true,
		tls.TLS_RSA_WITH_AES_128_GCM_SHA256:    true,
		tls.TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA: true,
	}
	for _, s := range c.CipherSuites {
		if insecure[s] {
			t.Fatalf("cipher suite %#x is not forward-secret AEAD", s)
		}
	}
}
