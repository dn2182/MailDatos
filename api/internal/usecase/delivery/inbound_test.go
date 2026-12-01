package delivery_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/testsupport/testdb"
	"github.com/dn2182/MailDatos/api/internal/usecase/delivery"
	"github.com/dn2182/MailDatos/api/internal/usecase/transport"
)

// recordingSender lets a test assert a forward was never attempted, rather
// than only inferring it from a nil-sender error that would fire either way.
type recordingSender struct{ called bool }

func (r *recordingSender) Send(context.Context, string, []string, []byte) ([]transport.RcptResult, error) {
	r.called = true
	return nil, errors.New("recordingSender: Send should not have been called")
}

// TestInboundLive exercises the full inbound pipeline against the live DB
// WITHOUT a Resend key: a synthetic raw message is delivered to a mailbox
// (INBOX insert + receive count) and to an external alias (forward → retryable
// error because no sender is configured), and an autoreply is enqueued. Requires MD_DB_URL_TEST
// pointing to a disposable database; skipped otherwise. All test rows are cleaned up.
func TestInboundLive(t *testing.T) {
	dbURL := os.Getenv("MD_DB_URL_TEST")
	if dbURL == "" {
		t.Skip("MD_DB_URL_TEST not set; skipping live DB test")
	}

	ctx := context.Background()
	store, err := testdb.Connect(ctx, dbURL)
	if err != nil {
		t.Fatalf("db connect: %v", err)
	}
	// Registered before the row-cleanup below so (Cleanups run LIFO) the pools
	// close only after the teardown DELETEs have run.
	t.Cleanup(store.Close)

	// Separate pool for raw setup-assertions and teardown DELETEs.
	raw, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("raw pool: %v", err)
	}
	t.Cleanup(raw.Close)

	domainName := fmt.Sprintf("phase3-test-%d.example", time.Now().UnixNano())
	domainID, err := store.DomainCreate(ctx, domainName, nil)
	if err != nil {
		t.Fatalf("domain create: %v", err)
	}
	mailboxID, err := store.AccountCreate(ctx, "user@"+domainName, "x", "Test User", false, 1, nil)
	if err != nil {
		t.Fatalf("account create: %v", err)
	}
	// External alias fwd@domain → external address (forward target).
	external := "forward-dest@example.net"
	if _, err := store.AliasCreate(ctx, domainID, "fwd", nil, &external); err != nil {
		t.Fatalf("alias create: %v", err)
	}
	// Enable an autoreply so the pipeline enqueues a vacation reply.
	if err := store.AutoreplyUpsert(ctx, mailboxID, true, "Out of office", "Away until next week.", nil, nil); err != nil {
		t.Fatalf("autoreply upsert: %v", err)
	}

	t.Cleanup(func() {
		// mailboxes/domains/aliases/outbound are not ON DELETE CASCADE from
		// domain, so delete in dependency order. Deleting the mailbox cascades
		// its folders/messages/bodies/autoreplies/stats/log.
		_, _ = raw.Exec(ctx, "DELETE FROM outbound_messages WHERE mailbox_id = $1", mailboxID)
		_, _ = raw.Exec(ctx, "DELETE FROM aliases WHERE domain_id = $1", domainID)
		_, _ = raw.Exec(ctx, "DELETE FROM accounts WHERE id = $1", mailboxID)
		_, _ = raw.Exec(ctx, "DELETE FROM domains WHERE id = $1", domainID)
	})

	subject := "Hello Phase 3"
	sender := "alice@example.net"
	rawMIME := []byte(fmt.Sprintf(
		"From: Alice <%s>\r\n"+
			"To: user@%s\r\n"+
			"Subject: %s\r\n"+
			"Message-ID: <phase3-%d@example.net>\r\n"+
			"Date: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/plain; charset=utf-8\r\n"+
			"\r\n"+
			"This is an inbound Phase 3 test message.\r\n",
		sender, domainName, subject, time.Now().UnixNano(), time.Now().Format(time.RFC1123Z)))

	envelopeTo := []string{"user@" + domainName, "fwd@" + domainName}

	// No senders configured (zero value): mailbox insert must succeed; the
	// external forward must be reported so SMTP/the webhook can request a retry.
	// envelopeFrom is the message's own sender — a normal, non-null-sender
	// delivery, so the autoreply guard below must still fire.
	if err := delivery.Inbound(ctx, store, transport.Senders{}, sender, rawMIME, envelopeTo); err == nil {
		t.Fatal("Inbound: expected retryable external-forward error")
	}

	// Assert the message landed in the mailbox's INBOX.
	folders, err := store.FolderList(ctx, mailboxID)
	if err != nil {
		t.Fatalf("folder list: %v", err)
	}
	var inbox *domain.FolderRow
	for i := range folders {
		if folders[i].Name == "INBOX" {
			inbox = &folders[i]
		}
	}
	if inbox == nil {
		t.Fatal("no INBOX folder found")
	}
	if inbox.TotalCount != 1 {
		t.Fatalf("INBOX total_count = %d, want 1", inbox.TotalCount)
	}

	msgs, err := store.MessageList(ctx, inbox.ID, 1, nil, 100)
	if err != nil {
		t.Fatalf("message list: %v", err)
	}
	if len(msgs) != 1 {
		t.Fatalf("INBOX has %d messages, want 1", len(msgs))
	}
	if msgs[0].Subject == nil || *msgs[0].Subject != subject {
		t.Fatalf("message subject = %v, want %q", msgs[0].Subject, subject)
	}
	if msgs[0].FromAddr == nil || *msgs[0].FromAddr != sender {
		t.Fatalf("message from = %v, want %q", msgs[0].FromAddr, sender)
	}
	t.Logf("INBOX insert OK: uid=%d subject=%q from=%q size=%d",
		msgs[0].UID, *msgs[0].Subject, *msgs[0].FromAddr, msgs[0].SizeBytes)

	// Assert the received count was incremented.
	var recvCount int
	if err := raw.QueryRow(ctx,
		"SELECT COALESCE(received_count,0) FROM mailbox_stats WHERE mailbox_id=$1 AND day=current_date",
		mailboxID).Scan(&recvCount); err != nil {
		t.Fatalf("recv count query: %v", err)
	}
	if recvCount != 1 {
		t.Fatalf("received_count = %d, want 1", recvCount)
	}
	t.Logf("receive count OK: %d", recvCount)

	// Assert the autoreply was enqueued FROM the mailbox TO the original sender.
	rows, err := store.OutboundList(ctx, nil, 100, nil)
	if err != nil {
		t.Fatalf("outbound list: %v", err)
	}
	var found bool
	for _, m := range rows {
		if m.MailboxID == mailboxID {
			found = true
			if len(m.ToAddrs) != 1 || m.ToAddrs[0] != sender {
				t.Fatalf("autoreply to = %v, want [%s]", m.ToAddrs, sender)
			}
			if m.Subject == nil || *m.Subject != "Out of office" {
				t.Fatalf("autoreply subject = %v, want 'Out of office'", m.Subject)
			}
			t.Logf("autoreply enqueued OK: to=%v subject=%q status=%s",
				m.ToAddrs, *m.Subject, m.Status)
		}
	}
	if !found {
		t.Fatal("no autoreply enqueued for mailbox")
	}
}

// TestInboundNullSenderNoAutoreplyNoForward exercises the null-sender
// null-sender guard: a MAIL FROM:<> delivery (envelopeFrom == "") must still
// land in INBOX, but must never trigger an autoreply or an external
// forward — RFC 3834, the standing defense against bounce loops.
func TestInboundNullSenderNoAutoreplyNoForward(t *testing.T) {
	dbURL := os.Getenv("MD_DB_URL_TEST")
	if dbURL == "" {
		t.Skip("MD_DB_URL_TEST not set; skipping live DB test")
	}

	ctx := context.Background()
	store, err := testdb.Connect(ctx, dbURL)
	if err != nil {
		t.Fatalf("db connect: %v", err)
	}
	t.Cleanup(store.Close)

	raw, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("raw pool: %v", err)
	}
	t.Cleanup(raw.Close)

	domainName := fmt.Sprintf("phase8-nullsender-%d.example", time.Now().UnixNano())
	domainID, err := store.DomainCreate(ctx, domainName, nil)
	if err != nil {
		t.Fatalf("domain create: %v", err)
	}
	mailboxID, err := store.AccountCreate(ctx, "user@"+domainName, "x", "Test User", false, 1, nil)
	if err != nil {
		t.Fatalf("account create: %v", err)
	}
	external := "forward-dest@example.net"
	if _, err := store.AliasCreate(ctx, domainID, "fwd", nil, &external); err != nil {
		t.Fatalf("alias create: %v", err)
	}
	if err := store.AutoreplyUpsert(ctx, mailboxID, true, "Out of office", "Away until next week.", nil, nil); err != nil {
		t.Fatalf("autoreply upsert: %v", err)
	}

	t.Cleanup(func() {
		_, _ = raw.Exec(ctx, "DELETE FROM outbound_messages WHERE mailbox_id = $1", mailboxID)
		_, _ = raw.Exec(ctx, "DELETE FROM aliases WHERE domain_id = $1", domainID)
		_, _ = raw.Exec(ctx, "DELETE FROM accounts WHERE id = $1", mailboxID)
		_, _ = raw.Exec(ctx, "DELETE FROM domains WHERE id = $1", domainID)
	})

	subject := "Undelivered Mail Returned to Sender"
	rawMIME := []byte(fmt.Sprintf(
		"From: MAILER-DAEMON@upstream.example\r\n"+
			"To: user@%s\r\n"+
			"Subject: %s\r\n"+
			"Message-ID: <phase8-nullsender-%d@upstream.example>\r\n"+
			"Date: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/plain; charset=utf-8\r\n"+
			"\r\n"+
			"This is a bounce.\r\n",
		domainName, subject, time.Now().UnixNano(), time.Now().Format(time.RFC1123Z)))

	envelopeTo := []string{"user@" + domainName, "fwd@" + domainName}
	rs := &recordingSender{}

	// envelopeFrom == "" is the null-sender case (MAIL FROM:<>).
	if err := delivery.Inbound(ctx, store, transport.Senders{Resend: rs}, "", rawMIME, envelopeTo); err != nil {
		t.Fatalf("Inbound: %v", err)
	}
	if rs.called {
		t.Fatal("forward attempted for a null-sender delivery (RFC 3834 guard should have skipped it)")
	}

	folders, err := store.FolderList(ctx, mailboxID)
	if err != nil {
		t.Fatalf("folder list: %v", err)
	}
	var inbox *domain.FolderRow
	for i := range folders {
		if folders[i].Name == "INBOX" {
			inbox = &folders[i]
		}
	}
	if inbox == nil {
		t.Fatal("no INBOX folder found")
	}
	if inbox.TotalCount != 1 {
		t.Fatalf("INBOX total_count = %d, want 1 (null-sender delivery must still land)", inbox.TotalCount)
	}

	rows, err := store.OutboundList(ctx, nil, 100, nil)
	if err != nil {
		t.Fatalf("outbound list: %v", err)
	}
	for _, m := range rows {
		if m.MailboxID == mailboxID {
			t.Fatalf("autoreply enqueued for a null-sender delivery: %+v", m)
		}
	}
}
