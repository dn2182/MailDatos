//go:build dbsmoke

// Live smoke test for internal (local) delivery: mail between mailboxes on
// locally hosted domains must never ride an external transport — the worker
// delivers it in-process through the inbound pipeline. Run with -tags dbsmoke
// against a disposable database (MD_DB_URL_TEST). No network involved: the
// worker is built with no Resend key, so any accidental external send would
// fail loudly instead of passing.
package queue

import (
	"context"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dn2182/MailDatos/api/internal/adapter/repository"
	"github.com/dn2182/MailDatos/api/internal/testsupport/testdb"
	"github.com/dn2182/MailDatos/api/internal/usecase/provider"
)

func countInbox(t *testing.T, pool *pgxpool.Pool, mailboxID uuid.UUID) int {
	t.Helper()
	var n int
	err := pool.QueryRow(context.Background(),
		`SELECT count(*) FROM messages m
		 JOIN folders f ON f.id = m.folder_id
		 WHERE f.mailbox_id = $1 AND f.name = 'INBOX'`, mailboxID).Scan(&n)
	if err != nil {
		t.Fatalf("countInbox: %v", err)
	}
	return n
}

func outboundState(t *testing.T, pool *pgxpool.Pool, id uuid.UUID) (status, transport string, toAddrs []string) {
	t.Helper()
	var tr *string
	err := pool.QueryRow(context.Background(),
		"SELECT status, transport, to_addrs FROM outbound_messages WHERE id = $1", id).
		Scan(&status, &tr, &toAddrs)
	if err != nil {
		t.Fatalf("outboundState: %v", err)
	}
	if tr != nil {
		transport = *tr
	}
	return status, transport, toAddrs
}

// processOwn runs the worker over the claimed batch but only for the message
// this test enqueued. Claiming is global (SKIP LOCKED across the table), so a
// sibling test — or a live worker on the same database — must never have its
// messages processed by this test's deliberately unconfigured worker.
func processOwn(ctx context.Context, t *testing.T, w *Worker, store *repository.Store, id uuid.UUID) {
	t.Helper()
	batch, err := store.OutboundClaimBatch(ctx, 25)
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	for _, m := range batch {
		if m.ID == id {
			w.process(ctx, m)
		}
	}
}

func TestLocalDeliveryEndToEnd(t *testing.T) {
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
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("pgxpool: %v", err)
	}
	defer pool.Close()

	domainName := fmt.Sprintf("local-smoke-%d.test", time.Now().UnixNano())
	if _, err := store.DomainCreate(ctx, domainName, nil); err != nil {
		t.Fatalf("DomainCreate: %v", err)
	}
	sender, err := store.AccountCreate(ctx, "sender@"+domainName, "hash", "Sender", false, 1, nil)
	if err != nil {
		t.Fatalf("AccountCreate sender: %v", err)
	}
	rcptID, err := store.AccountCreate(ctx, "friend@"+domainName, "hash", "Friend", false, 1, nil)
	if err != nil {
		t.Fatalf("AccountCreate friend: %v", err)
	}

	// No Resend key: any accidental external send fails instead of passing.
	w := newTestWorker(store, nil, "", "")
	raw := []byte("From: sender@" + domainName + "\r\nTo: friend@" + domainName + "\r\nSubject: local\r\nMessage-ID: <local-1@" + domainName + ">\r\n\r\nhello neighbor\r\n")

	t.Run("all-local message is delivered in-process and marked local", func(t *testing.T) {
		id, err := store.OutboundEnqueue(ctx, sender, "sender@"+domainName, []string{"friend@" + domainName}, "local", raw)
		if err != nil {
			t.Fatalf("OutboundEnqueue: %v", err)
		}
		processOwn(ctx, t, w, store, id)
		status, tr, _ := outboundState(t, pool, id)
		if status != "sent" || tr != "local" {
			t.Fatalf("want sent/local, got %s/%s", status, tr)
		}
		if n := countInbox(t, pool, rcptID); n != 1 {
			t.Fatalf("friend INBOX has %d messages, want 1", n)
		}
	})

	t.Run("mixed local+external narrows to the external recipient", func(t *testing.T) {
		id, err := store.OutboundEnqueue(ctx, sender, "sender@"+domainName,
			[]string{"friend@" + domainName, "someone@remote-example.invalid"}, "mixed",
			[]byte("From: sender@"+domainName+"\r\nTo: friend@"+domainName+", someone@remote-example.invalid\r\nSubject: mixed\r\nMessage-ID: <local-2@"+domainName+">\r\n\r\nsplit me\r\n"))
		if err != nil {
			t.Fatalf("OutboundEnqueue: %v", err)
		}
		processOwn(ctx, t, w, store, id)
		// The local half landed; the external half went to resend (no key) and
		// is queued for retry — with to_addrs narrowed so a retry can never
		// re-deliver the local recipient.
		if n := countInbox(t, pool, rcptID); n != 2 {
			t.Fatalf("friend INBOX has %d messages, want 2", n)
		}
		status, _, toAddrs := outboundState(t, pool, id)
		if status == "sent" {
			t.Fatalf("mixed message must not be sent (external half has no transport), got %s", status)
		}
		if len(toAddrs) != 1 || toAddrs[0] != "someone@remote-example.invalid" {
			t.Fatalf("to_addrs not narrowed to the external recipient: %v", toAddrs)
		}
	})

	t.Run("unknown local address bounces instead of leaking out", func(t *testing.T) {
		id, err := store.OutboundEnqueue(ctx, sender, "sender@"+domainName,
			[]string{"nobody@" + domainName}, "unknown",
			[]byte("From: sender@"+domainName+"\r\nTo: nobody@"+domainName+"\r\nSubject: unknown\r\nMessage-ID: <local-3@"+domainName+">\r\n\r\nwho\r\n"))
		if err != nil {
			t.Fatalf("OutboundEnqueue: %v", err)
		}
		before := countInbox(t, pool, sender)
		processOwn(ctx, t, w, store, id)
		status, _, _ := outboundState(t, pool, id)
		if status != "failed" {
			t.Fatalf("want failed, got %s", status)
		}
		if after := countInbox(t, pool, sender); after != before+1 {
			t.Fatalf("sender INBOX %d -> %d, want a bounce DSN (+1)", before, after)
		}
	})
	t.Run("blind external recipients get independent private deliveries", func(t *testing.T) {
		client := &privateDeliveryClient{}
		worker := newTestWorker(store, provider.StaticProvider(client), "", "")
		blind := []string{"one@external.invalid", "two@external.invalid"}
		id, err := store.OutboundEnqueue(ctx, sender, "sender@"+domainName,
			[]string{"friend@" + domainName, blind[0], blind[1], blind[0]}, "private", raw)
		if err != nil {
			t.Fatal(err)
		}
		processOwn(ctx, t, worker, store, id)
		batch, err := store.OutboundClaimBatch(ctx, 25)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range batch {
			if m.MailboxID == sender && m.Subject != nil && *m.Subject == "private" {
				worker.process(ctx, m)
			}
		}
		var got []string
		for _, msg := range client.messages {
			if len(msg.To) != 1 || len(msg.Cc)+len(msg.Bcc) != 0 {
				t.Fatalf("private delivery: %+v", msg)
			}
			got = append(got, msg.To[0])
		}
		slices.Sort(got)
		if !slices.Equal(got, blind) {
			t.Fatalf("recipients %v, want %v", got, blind)
		}
	})
}

type privateDeliveryClient struct {
	provider.Client
	messages []provider.Message
}

func (c *privateDeliveryClient) Send(_ context.Context, msg provider.Message) (string, error) {
	c.messages = append(c.messages, msg)
	return fmt.Sprintf("blind-%d", len(c.messages)), nil
}
