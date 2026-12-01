package delivery

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dn2182/MailDatos/api/internal/testsupport/testdb"
	"github.com/dn2182/MailDatos/api/internal/usecase/transport"
)

type markerSender struct{ name string }

func (m *markerSender) Send(context.Context, string, []string, []byte) ([]transport.RcptResult, error) {
	return nil, fmt.Errorf("markerSender %s: Send should not be invoked by this test", m.name)
}

// TestSenderForFollowsDomainTransport is a live-DB check (white-box, same
// package as senderFor) checking domain-based transport selection end-to-end against the real
// sp_domain_lookup_by_name / sp_domain_get / sp_domain_set_transport chain:
// a resend-mode domain resolves to Senders.Resend, and — after DKIM key
// creation makes the switch legal — a direct-mode domain resolves to
// Senders.Direct.
func TestSenderForFollowsDomainTransport(t *testing.T) {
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

	domainName := fmt.Sprintf("phase8-senderfor-%d.example", time.Now().UnixNano())
	domainID, err := store.DomainCreate(ctx, domainName, nil)
	if err != nil {
		t.Fatalf("domain create: %v", err)
	}
	t.Cleanup(func() {
		_, _ = raw.Exec(ctx, "DELETE FROM domain_dkim_keys WHERE domain_id = $1", domainID)
		_, _ = raw.Exec(ctx, "DELETE FROM domains WHERE id = $1", domainID)
	})

	senders := transport.Senders{
		Resend: &markerSender{name: "resend"},
		Direct: &markerSender{name: "direct"},
	}
	deliveredTo := "user@" + domainName

	// New domains start in resend mode.
	sender, err := senderFor(ctx, store, senders, deliveredTo)
	if err != nil {
		t.Fatalf("senderFor (resend mode): %v", err)
	}
	if sender.(*markerSender).name != "resend" {
		t.Fatalf("senderFor (resend mode) = %v, want resend", sender.(*markerSender).name)
	}

	// Flipping to direct requires an active DKIM key.
	if _, err := store.DKIMKeyCreate(ctx, domainID, "md1", "rsa-2048", "test-private-key-not-a-real-pem", "v=DKIM1; k=rsa; p=test"); err != nil {
		t.Fatalf("dkim key create: %v", err)
	}
	if err := store.DomainSetTransport(ctx, domainID, "direct"); err != nil {
		t.Fatalf("domain set transport direct: %v", err)
	}

	sender, err = senderFor(ctx, store, senders, deliveredTo)
	if err != nil {
		t.Fatalf("senderFor (direct mode): %v", err)
	}
	if sender.(*markerSender).name != "direct" {
		t.Fatalf("senderFor (direct mode) = %v, want direct", sender.(*markerSender).name)
	}
}
