//go:build dbsmoke

// Live end-to-end smoke test for the direct-transport worker path, run only
// with -tags dbsmoke against a disposable database (MD_DB_URL_TEST). Drives
// the real claim -> direct SMTP send -> per-recipient bookkeeping -> defer
// or bounce-DSN flow against a local SMTP test listener (loopback only) —
// no internet egress and no real MX involved.
package queue

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	smtpserver "github.com/emersion/go-smtp"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dn2182/MailDatos/api/internal/adapter/repository"
	model "github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/testsupport/testdb"
)

// captureBackend is a minimal SMTP backend: it accepts "ok@..." recipients,
// soft-defers "soft@..." (421), and hard-bounces "hard@..." (550), so one
// send exercises all three per-recipient outcomes in a single DATA.
type captureBackend struct {
	mu       sync.Mutex
	received [][]byte
}

func (b *captureBackend) NewSession(c *smtpserver.Conn) (smtpserver.Session, error) {
	return &captureSession{backend: b}, nil
}

type captureSession struct {
	backend *captureBackend
}

func (s *captureSession) Mail(from string, opts *smtpserver.MailOptions) error { return nil }

func (s *captureSession) Rcpt(to string, opts *smtpserver.RcptOptions) error {
	switch {
	case strings.HasPrefix(to, "soft@"):
		return &smtpserver.SMTPError{Code: 421, Message: "greylisted, try later"}
	case strings.HasPrefix(to, "hard@"):
		return &smtpserver.SMTPError{Code: 550, Message: "no such user"}
	default:
		return nil
	}
}

func (s *captureSession) Data(r io.Reader) error {
	raw, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	s.backend.mu.Lock()
	s.backend.received = append(s.backend.received, raw)
	s.backend.mu.Unlock()
	return nil
}

func (s *captureSession) Reset()        {}
func (s *captureSession) Logout() error { return nil }

func generateTestPEM(t *testing.T) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("marshal pkcs8: %v", err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

func TestDirectTransportEndToEnd(t *testing.T) {
	url := os.Getenv("MD_DB_URL_TEST")
	if url == "" {
		t.Skip("MD_DB_URL_TEST not set")
	}
	ctx := context.Background()
	store, err := testdb.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer store.Close()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	backend := &captureBackend{}
	srv := smtpserver.NewServer(backend)
	srv.Domain = "mx.direct-smoke.test"
	srv.AllowInsecureAuth = true
	srv.ReadTimeout = 5 * time.Second
	srv.WriteTimeout = 5 * time.Second
	go srv.Serve(ln)
	defer srv.Close()

	domainName := fmt.Sprintf("direct-smoke-%d.test", time.Now().UnixNano())
	domainID, err := store.DomainCreate(ctx, domainName, nil)
	if err != nil {
		t.Fatalf("DomainCreate: %v", err)
	}
	mailboxID, err := store.AccountCreate(ctx, "sender@"+domainName, "hash", "Sender", false, 1, nil)
	if err != nil {
		t.Fatalf("AccountCreate: %v", err)
	}

	testPEM := generateTestPEM(t)
	if _, err := store.DKIMKeyCreate(ctx, domainID, "md1", "rsa-2048", testPEM, "v=DKIM1; k=rsa; p=AAAA"); err != nil {
		t.Fatalf("DKIMKeyCreate: %v", err)
	}
	if err := store.DomainSetTransport(ctx, domainID, "direct"); err != nil {
		t.Fatalf("DomainSetTransport: %v", err)
	}

	fromAddr := "sender@" + domainName
	rcpts := []string{"ok@remote.test", "soft@remote.test", "hard@remote.test"}
	raw := []byte("From: " + fromAddr + "\r\nTo: ok@remote.test\r\nSubject: smoke\r\n" +
		"Date: Mon, 20 Jul 2026 00:00:00 +0000\r\nMessage-ID: <smoke@" + domainName + ">\r\n" +
		"MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nbody\r\n")

	outboundID, err := store.OutboundEnqueue(ctx, mailboxID, fromAddr, rcpts, "smoke", raw)
	if err != nil {
		t.Fatalf("OutboundEnqueue: %v", err)
	}

	w := newTestWorker(store, nil, "mx.direct-smoke.test", ln.Addr().String())

	// First pass: ok sends, soft defers, hard bounces (+ DSN).
	w.Drain(ctx)

	rows, err := store.OutboundRcptList(ctx, outboundID, nil)
	if err != nil {
		t.Fatalf("OutboundRcptList: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("got %d recipient rows, want 3: %+v", len(rows), rows)
	}
	for _, r := range rows {
		switch {
		case strings.HasPrefix(r.Rcpt, "ok@"):
			if r.Status != "sent" {
				t.Errorf("ok@ status = %q, want sent (%+v)", r.Status, r)
			}
		case strings.HasPrefix(r.Rcpt, "soft@"):
			if r.Status != "deferred" || r.LastCode == nil || *r.LastCode != 421 {
				t.Errorf("soft@ row = %+v, want deferred/421", r)
			}
		case strings.HasPrefix(r.Rcpt, "hard@"):
			if r.Status != "bounced" || r.LastCode == nil || *r.LastCode != 550 {
				t.Errorf("hard@ row = %+v, want bounced/550", r)
			}
		}
	}

	outboundRows, err := store.OutboundList(ctx, nil, 50, nil)
	if err != nil {
		t.Fatalf("OutboundList: %v", err)
	}
	var msg *model.OutboundRow
	for i := range outboundRows {
		if outboundRows[i].ID == outboundID {
			msg = &outboundRows[i]
		}
	}
	if msg == nil {
		t.Fatalf("OutboundList did not return the enqueued message")
	}
	if msg.Status != "queued" {
		t.Errorf("message status = %q, want queued (one recipient still deferred, awaiting the retry ladder)", msg.Status)
	}

	backend.mu.Lock()
	gotDeliveries := len(backend.received)
	var sawSignature bool
	for _, m := range backend.received {
		if bytes.Contains(m, []byte("DKIM-Signature:")) {
			sawSignature = true
		}
	}
	backend.mu.Unlock()
	if gotDeliveries != 1 {
		t.Errorf("test listener received %d DATA transactions, want 1 (one accepted-recipient group)", gotDeliveries)
	}
	if !sawSignature {
		t.Error("delivered message has no DKIM-Signature header")
	}

	// The bounced recipient must have produced a local DSN in the sender's INBOX.
	inbox, err := firstInboxFolder(ctx, store, mailboxID)
	if err != nil {
		t.Fatalf("resolve inbox: %v", err)
	}
	dsns, err := store.MessageList(ctx, inbox, 1, nil, 50)
	if err != nil {
		t.Fatalf("MessageList: %v", err)
	}
	foundDSN := false
	for _, m := range dsns {
		if m.Subject != nil && strings.Contains(*m.Subject, "Undelivered Mail") {
			foundDSN = true
		}
	}
	if !foundDSN {
		t.Error("no bounce DSN found in sender's INBOX")
	}
}

func firstInboxFolder(ctx context.Context, s *repository.Store, mailboxID uuid.UUID) (uuid.UUID, error) {
	folders, err := s.FolderList(ctx, mailboxID)
	if err != nil {
		return uuid.Nil, err
	}
	for _, f := range folders {
		if f.Name == "INBOX" {
			return f.ID, nil
		}
	}
	return uuid.Nil, fmt.Errorf("mailbox %s has no INBOX folder", mailboxID)
}

// TestDirectTransportNoUnsignedSend covers the contract's "kill the key row
// in a test -> hard fail, not plaintext send" acceptance case: a direct-mode
// domain with no active DKIM key must never reach the wire unsigned. The
// keyless state is unreachable through the SP layer (sp_domain_set_transport
// refuses keyless domains, and sp_dkim_key_create rotation always leaves an
// active key), so after asserting that guard the key row is deactivated with
// raw fixture SQL — the literal "kill the key row" the contract describes.
func TestDirectTransportNoUnsignedSend(t *testing.T) {
	url := os.Getenv("MD_DB_URL_TEST")
	if url == "" {
		t.Skip("MD_DB_URL_TEST not set")
	}
	ctx := context.Background()
	store, err := testdb.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer store.Close()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	backend := &captureBackend{}
	srv := smtpserver.NewServer(backend)
	srv.Domain = "mx.direct-smoke.test"
	srv.AllowInsecureAuth = true
	srv.ReadTimeout = 5 * time.Second
	srv.WriteTimeout = 5 * time.Second
	go srv.Serve(ln)
	defer srv.Close()

	domainName := fmt.Sprintf("direct-smoke-nokey-%d.test", time.Now().UnixNano())
	domainID, err := store.DomainCreate(ctx, domainName, nil)
	if err != nil {
		t.Fatalf("DomainCreate: %v", err)
	}
	mailboxID, err := store.AccountCreate(ctx, "sender@"+domainName, "hash", "Sender", false, 1, nil)
	if err != nil {
		t.Fatalf("AccountCreate: %v", err)
	}
	// Keyless switch must be refused at the SP layer.
	if err := store.DomainSetTransport(ctx, domainID, "direct"); err == nil {
		t.Fatalf("DomainSetTransport succeeded with no active DKIM key, want MD_NO_DKIM_KEY")
	} else if !strings.Contains(err.Error(), "MD_NO_DKIM_KEY") {
		t.Fatalf("DomainSetTransport error = %v, want MD_NO_DKIM_KEY", err)
	}

	testPEM := generateTestPEM(t)
	if _, err := store.DKIMKeyCreate(ctx, domainID, "md1", "rsa-2048", testPEM, "v=DKIM1; k=rsa; p=AAAA"); err != nil {
		t.Fatalf("DKIMKeyCreate: %v", err)
	}
	if err := store.DomainSetTransport(ctx, domainID, "direct"); err != nil {
		t.Fatalf("DomainSetTransport: %v", err)
	}

	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("pgxpool: %v", err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, "UPDATE domain_dkim_keys SET is_active = false WHERE domain_id = $1", domainID); err != nil {
		t.Fatalf("kill key row: %v", err)
	}

	fromAddr := "sender@" + domainName
	rcpts := []string{"ok@remote.test"}
	raw := []byte("From: " + fromAddr + "\r\nTo: ok@remote.test\r\nSubject: nokey\r\n" +
		"Date: Mon, 20 Jul 2026 00:00:00 +0000\r\nMessage-ID: <nokey@" + domainName + ">\r\n" +
		"MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nbody\r\n")

	outboundID, err := store.OutboundEnqueue(ctx, mailboxID, fromAddr, rcpts, "nokey", raw)
	if err != nil {
		t.Fatalf("OutboundEnqueue: %v", err)
	}

	w := newTestWorker(store, nil, "mx.direct-smoke.test", ln.Addr().String())
	w.Drain(ctx)

	outboundRows, err := store.OutboundList(ctx, nil, 50, nil)
	if err != nil {
		t.Fatalf("OutboundList: %v", err)
	}
	var msg *model.OutboundRow
	for i := range outboundRows {
		if outboundRows[i].ID == outboundID {
			msg = &outboundRows[i]
		}
	}
	if msg == nil {
		t.Fatalf("OutboundList did not return the enqueued message")
	}
	if msg.Status != "failed" {
		t.Errorf("message status = %q, want failed (no active DKIM key is a hard failure)", msg.Status)
	}
	if msg.LastError == nil || !strings.Contains(*msg.LastError, "dkim") {
		t.Errorf("last_error = %v, want it to mention the missing dkim key", msg.LastError)
	}

	backend.mu.Lock()
	gotDeliveries := len(backend.received)
	backend.mu.Unlock()
	if gotDeliveries != 0 {
		t.Errorf("test listener received %d DATA transactions, want 0 (no unsigned message may ever leave the box)", gotDeliveries)
	}
}

// groupCaptureBackend is a minimal SMTP backend that records, per DATA
// transaction, exactly which RCPT TO addresses were accumulated into it —
// used to verify that a mixed-domain send produces one transaction per
// recipient domain rather than merging or splitting them incorrectly.
type groupCaptureBackend struct {
	mu   sync.Mutex
	txns []capturedTxn
}

type capturedTxn struct {
	rcpts []string
	raw   []byte
}

func (b *groupCaptureBackend) NewSession(c *smtpserver.Conn) (smtpserver.Session, error) {
	return &groupCaptureSession{backend: b}, nil
}

type groupCaptureSession struct {
	backend *groupCaptureBackend
	rcpts   []string
}

func (s *groupCaptureSession) Mail(from string, opts *smtpserver.MailOptions) error { return nil }

func (s *groupCaptureSession) Rcpt(to string, opts *smtpserver.RcptOptions) error {
	s.rcpts = append(s.rcpts, to)
	return nil
}

func (s *groupCaptureSession) Data(r io.Reader) error {
	raw, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	s.backend.mu.Lock()
	s.backend.txns = append(s.backend.txns, capturedTxn{rcpts: append([]string(nil), s.rcpts...), raw: raw})
	s.backend.mu.Unlock()
	return nil
}

func (s *groupCaptureSession) Reset()        { s.rcpts = nil }
func (s *groupCaptureSession) Logout() error { return nil }

// TestDirectTransportMixedDomainGrouping covers the contract's "mixed To
// across a direct-mode send groups by recipient domain correctly"
// acceptance case: a single message to recipients on two different domains
// must produce one DATA transaction per domain, each carrying only that
// domain's recipients.
func TestDirectTransportMixedDomainGrouping(t *testing.T) {
	url := os.Getenv("MD_DB_URL_TEST")
	if url == "" {
		t.Skip("MD_DB_URL_TEST not set")
	}
	ctx := context.Background()
	store, err := testdb.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer store.Close()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	backend := &groupCaptureBackend{}
	srv := smtpserver.NewServer(backend)
	srv.Domain = "mx.direct-smoke.test"
	srv.AllowInsecureAuth = true
	srv.ReadTimeout = 5 * time.Second
	srv.WriteTimeout = 5 * time.Second
	go srv.Serve(ln)
	defer srv.Close()

	domainName := fmt.Sprintf("direct-smoke-mixed-%d.test", time.Now().UnixNano())
	domainID, err := store.DomainCreate(ctx, domainName, nil)
	if err != nil {
		t.Fatalf("DomainCreate: %v", err)
	}
	mailboxID, err := store.AccountCreate(ctx, "sender@"+domainName, "hash", "Sender", false, 1, nil)
	if err != nil {
		t.Fatalf("AccountCreate: %v", err)
	}

	testPEM := generateTestPEM(t)
	if _, err := store.DKIMKeyCreate(ctx, domainID, "md1", "rsa-2048", testPEM, "v=DKIM1; k=rsa; p=AAAA"); err != nil {
		t.Fatalf("DKIMKeyCreate: %v", err)
	}
	if err := store.DomainSetTransport(ctx, domainID, "direct"); err != nil {
		t.Fatalf("DomainSetTransport: %v", err)
	}

	fromAddr := "sender@" + domainName
	// Interleaved so grouping can't accidentally pass by preserving input order.
	rcpts := []string{"user1@domain-a.test", "user2@domain-b.test", "user3@domain-a.test"}
	raw := []byte("From: " + fromAddr + "\r\nTo: user1@domain-a.test\r\nSubject: mixed\r\n" +
		"Date: Mon, 20 Jul 2026 00:00:00 +0000\r\nMessage-ID: <mixed@" + domainName + ">\r\n" +
		"MIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nbody\r\n")

	outboundID, err := store.OutboundEnqueue(ctx, mailboxID, fromAddr, rcpts, "mixed", raw)
	if err != nil {
		t.Fatalf("OutboundEnqueue: %v", err)
	}

	w := newTestWorker(store, nil, "mx.direct-smoke.test", ln.Addr().String())
	w.Drain(ctx)

	rows, err := store.OutboundRcptList(ctx, outboundID, nil)
	if err != nil {
		t.Fatalf("OutboundRcptList: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("got %d recipient rows, want 3: %+v", len(rows), rows)
	}
	for _, r := range rows {
		if r.Status != "sent" {
			t.Errorf("recipient %s status = %q, want sent (%+v)", r.Rcpt, r.Status, r)
		}
	}

	backend.mu.Lock()
	txns := backend.txns
	backend.mu.Unlock()
	if len(txns) != 2 {
		t.Fatalf("got %d DATA transactions, want 2 (one per recipient domain): %+v", len(txns), txns)
	}

	byDomain := map[string][]string{}
	for i, txn := range txns {
		if len(txn.rcpts) == 0 {
			t.Fatalf("txn %d has no recipients", i)
		}
		domain := rcptDomain(txn.rcpts[0])
		for _, r := range txn.rcpts {
			if rcptDomain(r) != domain {
				t.Errorf("txn %d mixes recipient domains: %v", i, txn.rcpts)
			}
		}
		got := append([]string(nil), txn.rcpts...)
		sort.Strings(got)
		byDomain[domain] = got
	}

	wantA := []string{"user1@domain-a.test", "user3@domain-a.test"}
	wantB := []string{"user2@domain-b.test"}
	if got := byDomain["domain-a.test"]; !equalStrings(got, wantA) {
		t.Errorf("domain-a.test group = %v, want %v", got, wantA)
	}
	if got := byDomain["domain-b.test"]; !equalStrings(got, wantB) {
		t.Errorf("domain-b.test group = %v, want %v", got, wantB)
	}
}

func rcptDomain(addr string) string {
	i := strings.LastIndexByte(addr, '@')
	if i < 0 {
		return ""
	}
	return addr[i+1:]
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
