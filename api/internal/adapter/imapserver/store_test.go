package imapserver

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/emersion/go-imap/v2"
	"github.com/google/uuid"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/usecase"
	"github.com/dn2182/MailDatos/api/internal/usecase/mail"
)

type unavailableFlagStore struct{ usecase.MailboxRepository }

func (unavailableFlagStore) MessageSetFlags(context.Context, uuid.UUID, int64, *bool, *bool, *bool, *bool, *bool, []string) error {
	return errors.New("flag write unavailable")
}

func TestFailedStoreKeepsSessionFlags(t *testing.T) {
	s := &session{
		srv:      &Server{mailbox: mail.NewMailbox(unavailableFlagStore{})},
		selected: &selectedFolder{msgs: []domain.MessageRow{{UID: 1, FlagSeen: true, Keywords: []string{"first", "second"}}}},
	}
	err := s.Store(nil, imap.SeqSetNum(1), &imap.StoreFlags{Op: imap.StoreFlagsDel, Flags: []imap.Flag{imap.FlagSeen, "first"}, Silent: true}, nil)
	if err == nil {
		t.Fatal("STORE succeeded after a failed write")
	}
	row := s.selected.msgs[0]
	if !row.FlagSeen || !slices.Equal(row.Keywords, []string{"first", "second"}) {
		t.Fatalf("changed cached flags after failed STORE: %+v", row)
	}
}
