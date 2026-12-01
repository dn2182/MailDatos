//go:build dbsmoke

// Live-DB smoke test for the direct-delivery repository methods, run only with
// -tags dbsmoke against a disposable database (MD_DB_URL_TEST). Excluded
// from the default `go test ./...` — CI and normal runs need no live
// Postgres for this package.
package repository

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/dn2182/MailDatos/api/internal/domain"
)

// generateTestPEM returns a real (test-only) RSA-2048 PKCS#8 PEM key, so the
// smoke test round-trips exactly what sp_dkim_key_create/get_active store —
// opaque text, unvalidated by SQL — through Go's own PEM decode path.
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

func TestPhase8ClaimDeferRcptFlow(t *testing.T) {
	url := os.Getenv("MD_DB_URL_TEST")
	if url == "" {
		t.Skip("MD_DB_URL_TEST not set")
	}
	ctx := context.Background()
	store, err := connectTestStore(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer store.Close()

	domainID, err := store.DomainCreate(ctx, "phase8-smoke.test", nil)
	if err != nil {
		t.Fatalf("DomainCreate: %v", err)
	}
	mailboxID, err := store.AccountCreate(ctx, "sender@phase8-smoke.test", "hash", "Sender", false, 1, nil)
	if err != nil {
		t.Fatalf("AccountCreate: %v", err)
	}

	// Direct mode rejects flipping without an active DKIM key.
	if err := store.DomainSetTransport(ctx, domainID, "direct"); err == nil {
		t.Fatal("DomainSetTransport(direct) with no DKIM key: want error, got nil")
	}

	testPEM := generateTestPEM(t)
	if _, err := store.DKIMKeyCreate(ctx, domainID, "md1", "rsa-2048", testPEM, "v=DKIM1; k=rsa; p=AAAA"); err != nil {
		t.Fatalf("DKIMKeyCreate: %v", err)
	}

	active, err := store.DKIMKeyGetActive(ctx, domainID)
	if err != nil {
		t.Fatalf("DKIMKeyGetActive: %v", err)
	}
	if active.PrivateKey != testPEM {
		t.Fatalf("DKIMKeyGetActive returned unexpected private key")
	}

	keys, err := store.DKIMKeyList(ctx, &domainID)
	if err != nil {
		t.Fatalf("DKIMKeyList: %v", err)
	}
	if len(keys) != 1 || keys[0].IsActive != true {
		t.Fatalf("DKIMKeyList = %+v, want one active key", keys)
	}

	if err := store.DomainSetTransport(ctx, domainID, "direct"); err != nil {
		t.Fatalf("DomainSetTransport(direct) with active key: %v", err)
	}

	got, err := store.DomainGet(ctx, domainID)
	if err != nil {
		t.Fatalf("DomainGet: %v", err)
	}
	if got.Transport != "direct" {
		t.Fatalf("DomainGet.Transport = %q, want %q", got.Transport, "direct")
	}

	lookup, err := store.DomainLookupByName(ctx, "phase8-smoke.test")
	if err != nil {
		t.Fatalf("DomainLookupByName: %v", err)
	}
	if lookup.ID != domainID {
		t.Fatalf("DomainLookupByName.ID = %v, want %v", lookup.ID, domainID)
	}

	outboundID, err := store.OutboundEnqueue(ctx, mailboxID, "sender@phase8-smoke.test",
		[]string{"a@remote.test", "b@remote.test"}, "hello", []byte("From: sender@phase8-smoke.test\r\n\r\nbody\r\n"))
	if err != nil {
		t.Fatalf("OutboundEnqueue: %v", err)
	}

	batch, err := store.OutboundClaimBatch(ctx, 10)
	if err != nil {
		t.Fatalf("OutboundClaimBatch: %v", err)
	}
	found := false
	for _, m := range batch {
		if m.ID == outboundID {
			found = true
			if m.Attempts != 1 {
				t.Errorf("claimed attempts = %d, want 1", m.Attempts)
			}
		}
	}
	if !found {
		t.Fatalf("OutboundClaimBatch did not return the enqueued message")
	}

	if err := store.OutboundRcptSeed(ctx, outboundID, []string{"a@remote.test", "b@remote.test"}); err != nil {
		t.Fatalf("OutboundRcptSeed: %v", err)
	}
	// Idempotent re-seed must not duplicate or error.
	if err := store.OutboundRcptSeed(ctx, outboundID, []string{"a@remote.test", "b@remote.test"}); err != nil {
		t.Fatalf("OutboundRcptSeed (idempotent replay): %v", err)
	}

	code := 421
	if err := store.OutboundRcptUpdate(ctx, outboundID, "a@remote.test", "deferred", &code, "greylisted"); err != nil {
		t.Fatalf("OutboundRcptUpdate (deferred): %v", err)
	}
	sentCode := 250
	if err := store.OutboundRcptUpdate(ctx, outboundID, "b@remote.test", "sent", &sentCode, ""); err != nil {
		t.Fatalf("OutboundRcptUpdate (sent): %v", err)
	}

	rows, err := store.OutboundRcptList(ctx, outboundID, nil)
	if err != nil {
		t.Fatalf("OutboundRcptList: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("OutboundRcptList returned %d rows, want 2", len(rows))
	}
	for _, r := range rows {
		switch r.Rcpt {
		case "a@remote.test":
			if r.Status != "deferred" || r.LastCode == nil || *r.LastCode != 421 {
				t.Errorf("a@remote.test row = %+v, want deferred/421", r)
			}
		case "b@remote.test":
			if r.Status != "sent" {
				t.Errorf("b@remote.test row = %+v, want sent", r)
			}
		default:
			t.Errorf("unexpected recipient row %+v", r)
		}
	}

	if err := store.OutboundDefer(ctx, outboundID, "greylisted", time.Now().Add(time.Minute)); err != nil {
		t.Fatalf("OutboundDefer: %v", err)
	}

	if err := store.OutboundRcptUpdate(ctx, outboundID, "a@remote.test", "bounced", nil, "expired"); err != nil {
		t.Fatal(err)
	}
	if err := store.OutboundMarkFailed(ctx, outboundID, "expired", 1); err != nil {
		t.Fatal(err)
	}
	if ok, err := store.OutboundRequeue(ctx, outboundID, &domainID); err != nil || !ok {
		t.Fatalf("requeue: %v %v", ok, err)
	}
	rows, err = store.OutboundRcptList(ctx, outboundID, nil)
	if err != nil || len(rows) != 2 {
		t.Fatalf("retry rows: %+v, %v", rows, err)
	}
	for _, row := range rows {
		if row.Rcpt == "a@remote.test" && (row.Status != "pending" || row.Attempts != 0 || row.LastError != nil) {
			t.Fatalf("retry state: %+v", row)
		}
		if row.Rcpt == "b@remote.test" && row.Status != "sent" {
			t.Fatalf("successful recipient reset: %+v", row)
		}
	}

	sid := "resend-id-123"
	if err := store.OutboundMarkSent(ctx, outboundID, &sid, "resend"); err != nil {
		t.Fatalf("OutboundMarkSent: %v", err)
	}
	if err := store.OutboundMarkSent(ctx, outboundID, nil, "direct"); err != nil {
		t.Fatalf("OutboundMarkSent (nil resend id, direct): %v", err)
	}

	inbox, err := firstInboxFolder(ctx, store, mailboxID)
	if err != nil {
		t.Fatalf("resolve inbox: %v", err)
	}
	uid, _, err := store.MessageInsert(ctx, domain.MessageInsertParams{
		FolderID:      inbox,
		Raw:           []byte("From: MAILER-DAEMON@phase8-smoke.test\r\nTo: sender@phase8-smoke.test\r\n\r\nbounced\r\n"),
		MessageID:     "dsn-1@phase8-smoke.test",
		Subject:       "Undelivered Mail Returned to Sender",
		FromAddr:      "MAILER-DAEMON@phase8-smoke.test",
		ToAddrs:       []string{"sender@phase8-smoke.test"},
		InternalDate:  time.Now(),
		CountReceived: false,
	})
	if err != nil {
		t.Fatalf("MessageInsert (dsn): %v", err)
	}
	if uid == 0 {
		t.Fatal("MessageInsert (dsn) returned uid 0")
	}

	// Dedup path: same MessageID within 24h returns the same uid instead of
	// inserting a second row (cutover insurance), and reports was_dedup=true.
	dupUID, wasDedup, err := store.MessageInsert(ctx, domain.MessageInsertParams{
		FolderID:      inbox,
		Raw:           []byte("From: a@b\r\n\r\nx\r\n"),
		MessageID:     "dsn-1@phase8-smoke.test",
		FromAddr:      "a@b",
		ToAddrs:       []string{"sender@phase8-smoke.test"},
		InternalDate:  time.Now(),
		CountReceived: false,
		Deduplicate:   true,
	})
	if err != nil {
		t.Fatalf("MessageInsert (dedup replay): %v", err)
	}
	if dupUID != uid {
		t.Errorf("dedup MessageInsert returned uid %d, want %d (the original)", dupUID, uid)
	}
	if !wasDedup {
		t.Error("dedup MessageInsert returned was_dedup=false, want true")
	}
}

var errNoInbox = errors.New("mailbox has no INBOX folder")

func firstInboxFolder(ctx context.Context, s *Store, mailboxID uuid.UUID) (uuid.UUID, error) {
	folders, err := s.FolderList(ctx, mailboxID)
	if err != nil {
		return uuid.Nil, err
	}
	for _, f := range folders {
		if f.Name == "INBOX" {
			return f.ID, nil
		}
	}
	return uuid.Nil, errNoInbox
}

func TestOutboundSubmitAtomic(t *testing.T) {
	url := os.Getenv("MD_DB_URL_TEST")
	if url == "" {
		t.Skip("MD_DB_URL_TEST not set")
	}
	ctx := context.Background()
	store, err := connectTestStore(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	const domainName = "submit-atomic.test"
	const sender = "sender@" + domainName
	if _, err := store.DomainCreate(ctx, domainName, nil); err != nil {
		t.Fatal(err)
	}
	id, err := store.AccountCreate(ctx, sender, "hash", "Sender", false, 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	raw := []byte("Subject: Test\r\n\r\nbody")
	submit := func() error {
		return store.OutboundSubmit(ctx, id, sender, []string{"remote@example.net"}, "Test", raw, "id@test")
	}
	check := func(want int) {
		t.Helper()
		var queued, copies, sent int
		err := store.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM outbound_messages WHERE mailbox_id=$1),
			(SELECT count(*) FROM messages m JOIN folders f ON m.folder_id=f.id WHERE f.mailbox_id=$1 AND f.name='Sent' AND m.flag_seen),
			(SELECT coalesce(sum(sent_count),0) FROM mailbox_stats WHERE mailbox_id=$1)`, id).Scan(&queued, &copies, &sent)
		if err != nil || queued != want || copies != want || sent != want {
			t.Fatalf("queue=%d copies=%d count=%d want %d: %v", queued, copies, sent, want, err)
		}
	}
	if err := store.AccountSetQuota(ctx, id, 1.0/1073741824); err != nil {
		t.Fatal(err)
	}
	if err := submit(); !errors.Is(err, domain.ErrQuotaExceeded) {
		t.Fatalf("quota: %v", err)
	}
	check(0)
	if err := store.AccountSetQuota(ctx, id, 1); err != nil {
		t.Fatal(err)
	}
	limit := 1
	if err := store.AccountSetLimits(ctx, id, &limit, nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := submit(); err != nil {
		t.Fatal(err)
	}
	check(1)
	if err := submit(); !errors.Is(err, domain.ErrSendLimitExceeded) {
		t.Fatalf("send limit: %v", err)
	}
	check(1)
}
