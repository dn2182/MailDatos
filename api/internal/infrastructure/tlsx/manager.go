// Package tlsx provides a hot-reloadable TLS certificate manager shared by the
// SMTP and IMAP listeners. A single Manager reads one keypair (MD_TLS_CERT/KEY)
// and hands both servers a *tls.Config whose GetCertificate reads the live cert
// atomically, so a certbot renewal is picked up on the next handshake after a
// SIGHUP-triggered Reload — no restart, no dropped connections.
package tlsx

import (
	"crypto/tls"
	"fmt"
	"sync/atomic"
)

// Manager holds a certificate keypair that can be reloaded from disk without
// restarting the process. The current certificate is swapped atomically, so
// GetCertificate is safe to call concurrently from live TLS handshakes.
type Manager struct {
	certFile string
	keyFile  string
	cert     atomic.Pointer[tls.Certificate]
}

// NewManager loads the initial keypair and returns a Manager. It fails fast if
// the files are missing or unparseable, so a misconfigured cert is caught at
// boot rather than on the first client handshake.
func NewManager(certFile, keyFile string) (*Manager, error) {
	m := &Manager{certFile: certFile, keyFile: keyFile}
	if err := m.Reload(); err != nil {
		return nil, err
	}
	return m, nil
}

// Reload re-reads the keypair from disk and swaps it in atomically. On error the
// previously loaded certificate is kept, so a bad renewal never takes the
// listeners offline.
func (m *Manager) Reload() error {
	cert, err := tls.LoadX509KeyPair(m.certFile, m.keyFile)
	if err != nil {
		return fmt.Errorf("load tls keypair (%s / %s): %w", m.certFile, m.keyFile, err)
	}
	m.cert.Store(&cert)
	return nil
}

// getCertificate satisfies tls.Config.GetCertificate: it returns the live
// certificate for every handshake, so a post-Reload connection uses the new one.
func (m *Manager) getCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	return m.cert.Load(), nil
}

// ServerConfig returns a hardened *tls.Config backed by this manager's live
// certificate. TLS 1.2 is the enforced floor; the explicit CipherSuites list
// applies only to 1.2 handshakes (Go picks 1.3 suites itself and ignores this
// field for 1.3). Every suite here is ECDHE (forward secrecy) + AEAD.
func (m *Manager) ServerConfig() *tls.Config {
	return &tls.Config{
		GetCertificate: m.getCertificate,
		MinVersion:     tls.VersionTLS12,
		CipherSuites:   secureCipherSuites(),
	}
}

// secureCipherSuites is the TLS 1.2 allow-list: forward-secret ECDHE key
// exchange with AEAD ciphers only. RSA-kex, CBC, and RC4 suites are omitted.
func secureCipherSuites() []uint16 {
	return []uint16{
		tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
		tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
		tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
		tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
		tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305,
		tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305,
	}
}
