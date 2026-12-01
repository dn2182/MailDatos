//go:build dbsmoke

package imapserver

import (
	"context"
	"net"
	"os"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	model "github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/domain/auth"
	"github.com/dn2182/MailDatos/api/internal/testsupport/testdb"
	"github.com/dn2182/MailDatos/api/internal/usecase/mail"
)

func TestIMAPAppendAndReadOnlyClose(t *testing.T) {
	url := os.Getenv("MD_DB_URL_TEST")
	if url == "" {
		t.Skip("MD_DB_URL_TEST not set")
	}
	ctx := context.Background()
	store, err := testdb.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	const domain = "readonly-smoke.test"
	const user = "user@" + domain
	const password = "imap-test-password"
	if _, err = store.DomainCreate(ctx, domain, nil); err != nil {
		t.Fatal(err)
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	accountID, err := store.AccountCreate(ctx, user, hash, "IMAP", false, 1, nil)
	if err != nil {
		t.Fatal(err)
	}

	mailbox := mail.NewMailbox(store)
	t.Run("failed append keeps inbox empty", func(t *testing.T) {
		folder, err := mailbox.FindFolder(ctx, accountID, "INBOX")
		if err != nil {
			t.Fatal(err)
		}
		message := model.MessageInsertParams{FolderID: folder.ID, Raw: []byte("Subject: test\r\n\r\nbody"), InternalDate: time.Now()}
		// PostgreSQL text rejects a NUL byte in a keyword.
		_, err = mailbox.Append(ctx, message, false, false, false, []string{"invalid\x00keyword"})
		if err == nil {
			t.Fatal("APPEND accepted invalid keyword")
		}
		rows, err := mailbox.Messages(ctx, folder.ID)
		if err != nil || len(rows) != 0 {
			t.Fatalf("inbox after failed APPEND: %d rows, %v", len(rows), err)
		}
	})
	bans := auth.NewBanCache()
	srv, err := New(mailbox, mail.NewIdentity(store, bans), bans, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go srv.imap.Serve(ln)
	defer srv.imap.Close()
	conn, err := net.DialTimeout("tcp", ln.Addr().String(), 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err = conn.SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
		t.Fatal(err)
	}
	client := imapclient.New(conn, nil)
	defer client.Close()
	if err := client.Login(user, password).Wait(); err != nil {
		t.Fatal(err)
	}
	raw := []byte("Subject: read-only\r\n\r\nbody\r\n")
	appendCmd := client.Append("INBOX", int64(len(raw)), &imap.AppendOptions{Flags: []imap.Flag{imap.FlagDeleted}})
	if _, err = appendCmd.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err = appendCmd.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err = appendCmd.Wait(); err != nil {
		t.Fatal(err)
	}
	data, err := client.Select("INBOX", &imap.SelectOptions{ReadOnly: true}).Wait()
	if err != nil || data.NumMessages != 1 || len(data.PermanentFlags) != 0 {
		t.Fatalf("EXAMINE: %+v, %v", data, err)
	}
	if err = client.UnselectAndExpunge().Wait(); err != nil {
		t.Fatalf("CLOSE: %v", err)
	}
	data, err = client.Select("INBOX", nil).Wait()
	if err != nil || data.NumMessages != 1 {
		t.Fatalf("SELECT after read-only CLOSE: %+v, %v", data, err)
	}
}
