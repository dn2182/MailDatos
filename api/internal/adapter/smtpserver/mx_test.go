package smtpserver

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"testing"
	"time"

	"github.com/emersion/go-sasl"
	smtpclient "github.com/emersion/go-smtp"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dn2182/MailDatos/api/internal/adapter/repository"
	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/testsupport/testdb"
	"github.com/dn2182/MailDatos/api/internal/usecase/mail"
	"github.com/dn2182/MailDatos/api/internal/usecase/transport"
)

// startLoopbackMX builds an MX server and serves it on an OS-assigned
// loopback port — a same-package test can reach the unexported *smtp.Server
// directly, so no production code needs a test-only accessor.
func startLoopbackMX(t *testing.T, store *repository.Store) string {
	t.Helper()

	srv, err := NewMX(mail.NewSubmission(store, transport.Senders{}), "", "mx.test.invalid", nil)
	if err != nil {
		t.Fatalf("NewMX: %v", err)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = srv.smtp.Close() })
	go func() { _ = srv.smtp.Serve(ln) }()

	return ln.Addr().String()
}

func dialMX(t *testing.T, addr string) *smtpclient.Client {
	t.Helper()
	c, err := smtpclient.Dial(addr)
	if err != nil {
		t.Fatalf("dial %s: %v", addr, err)
	}
	if err := c.Hello("sender.test.invalid"); err != nil {
		t.Fatalf("hello: %v", err)
	}
	return c
}

func smtpCode(err error) int {
	var serr *smtpclient.SMTPError
	if errors.As(err, &serr) {
		return serr.Code
	}
	return 0
}

// The MX listener accepts inbound mail over loopback using a disposable database.
func TestMXServerLiveLoopback(t *testing.T) {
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

	domainName := fmt.Sprintf("phase8-mx-%d.example", time.Now().UnixNano())
	domainID, err := store.DomainCreate(ctx, domainName, nil)
	if err != nil {
		t.Fatalf("domain create: %v", err)
	}
	mailboxID, err := store.AccountCreate(ctx, "user@"+domainName, "x", "Test User", false, 1, nil)
	if err != nil {
		t.Fatalf("account create: %v", err)
	}
	t.Cleanup(func() {
		_, _ = raw.Exec(ctx, "DELETE FROM outbound_messages WHERE mailbox_id = $1", mailboxID)
		_, _ = raw.Exec(ctx, "DELETE FROM accounts WHERE id = $1", mailboxID)
		_, _ = raw.Exec(ctx, "DELETE FROM domains WHERE id = $1", domainID)
	})

	addr := startLoopbackMX(t, store)
	goodRcpt := "user@" + domainName

	t.Run("UnknownRecipient550", func(t *testing.T) {
		c := dialMX(t, addr)
		defer c.Close()
		if err := c.Mail("sender@upstream.example", nil); err != nil {
			t.Fatalf("mail: %v", err)
		}
		err := c.Rcpt("nobody@"+domainName, nil)
		if smtpCode(err) != 550 {
			t.Fatalf("rcpt for unknown user: err = %v, want 550", err)
		}
	})

	t.Run("AuthRejected", func(t *testing.T) {
		c := dialMX(t, addr)
		defer c.Close()
		if ok, _ := c.Extension("AUTH"); ok {
			t.Fatal("MX listener must not advertise AUTH")
		}
		// Plaintext and TLS sessions must both reject AUTH on the MX port.
		err := c.Auth(sasl.NewPlainClient("", "test@test.invalid", "whatever"))
		if err == nil {
			t.Fatal("AUTH on the MX listener succeeded, want a rejection")
		}
	})

	t.Run("KnownRecipientDelivers", func(t *testing.T) {
		c := dialMX(t, addr)
		defer c.Close()
		sender := "alice@upstream.example"
		if err := c.Mail(sender, nil); err != nil {
			t.Fatalf("mail: %v", err)
		}
		if err := c.Rcpt(goodRcpt, nil); err != nil {
			t.Fatalf("rcpt: %v", err)
		}
		wc, err := c.Data()
		if err != nil {
			t.Fatalf("data: %v", err)
		}
		msg := fmt.Sprintf(
			"From: %s\r\nTo: %s\r\nSubject: mx loopback\r\n"+
				"Message-ID: <mx-loopback-%d@upstream.example>\r\n"+
				"Date: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n"+
				"hello via :25\r\n",
			sender, goodRcpt, time.Now().UnixNano(), time.Now().Format(time.RFC1123Z))
		if _, err := wc.Write([]byte(msg)); err != nil {
			t.Fatalf("write data: %v", err)
		}
		if err := wc.Close(); err != nil {
			t.Fatalf("close data: %v", err)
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
		if inbox == nil || inbox.TotalCount < 1 {
			t.Fatalf("expected at least one INBOX message after :25 delivery, folder = %+v", inbox)
		}

		msgs, err := store.MessageList(ctx, inbox.ID, 1, nil, 100)
		if err != nil {
			t.Fatalf("message list: %v", err)
		}
		found := false
		for _, m := range msgs {
			if m.Subject != nil && *m.Subject == "mx loopback" {
				found = true
			}
		}
		if !found {
			t.Fatal("delivered message not found in INBOX")
		}
	})

	t.Run("NullSenderAccepted", func(t *testing.T) {
		c := dialMX(t, addr)
		defer c.Close()
		if err := c.Mail("", nil); err != nil {
			t.Fatalf("null-sender mail: %v", err)
		}
		if err := c.Rcpt(goodRcpt, nil); err != nil {
			t.Fatalf("rcpt: %v", err)
		}
		wc, err := c.Data()
		if err != nil {
			t.Fatalf("data: %v", err)
		}
		msg := fmt.Sprintf(
			"From: MAILER-DAEMON@upstream.example\r\nTo: %s\r\nSubject: bounce\r\n"+
				"Message-ID: <mx-bounce-%d@upstream.example>\r\n"+
				"Date: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n"+
				"bounced\r\n",
			goodRcpt, time.Now().UnixNano(), time.Now().Format(time.RFC1123Z))
		if _, err := wc.Write([]byte(msg)); err != nil {
			t.Fatalf("write data: %v", err)
		}
		if err := wc.Close(); err != nil {
			t.Fatalf("close data (null sender): %v", err)
		}
	})

	t.Run("RcptThrottleAfterHarvestProbe", func(t *testing.T) {
		// Its own server/abuse-guard instance — the earlier subtests already
		// recorded an rcpt failure or two against the shared one, and this
		// test's threshold-crossing math needs to start from zero.
		throttleAddr := startLoopbackMX(t, store)

		// mxMaxRcptFailures+1 unknown-recipient probes cross the threshold
		// (the one that crosses it still gets its own honest 550); the
		// throttle only applies starting with the next attempt.
		for i := 0; i < mxMaxRcptFailures+1; i++ {
			c := dialMX(t, throttleAddr)
			_ = c.Mail("prober@upstream.example", nil)
			if err := c.Rcpt(fmt.Sprintf("nobody-%d@%s", i, domainName), nil); smtpCode(err) != 550 {
				t.Fatalf("probe %d: err = %v, want 550", i, err)
			}
			c.Close()
		}

		// The throttle applies for the rest of the window regardless of
		// whether the next RCPT would otherwise have resolved.
		c := dialMX(t, throttleAddr)
		defer c.Close()
		_ = c.Mail("prober@upstream.example", nil)
		err := c.Rcpt(goodRcpt, nil)
		if smtpCode(err) != 421 {
			t.Fatalf("after exceeding mxMaxRcptFailures, even a valid recipient: err = %v, want 421", err)
		}
	})
}
