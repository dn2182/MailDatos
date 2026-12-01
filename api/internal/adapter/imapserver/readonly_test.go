package imapserver

import (
	"testing"

	"github.com/emersion/go-imap/v2"

	"github.com/dn2182/MailDatos/api/internal/domain"
)

func TestReadOnlyMailboxMutations(t *testing.T) {
	s := &session{selected: &selectedFolder{readOnly: true, msgs: []domain.MessageRow{{UID: 1, FlagDeleted: true}}}}
	set := imap.SeqSetNum(1)
	if err := s.Store(nil, set, &imap.StoreFlags{}, nil); err != errReadOnly {
		t.Fatalf("STORE: %v", err)
	}
	if err := s.Move(nil, set, "Archive"); err != errReadOnly {
		t.Fatalf("MOVE: %v", err)
	}
	// go-imap implements CLOSE by calling Expunge followed by Unselect.
	if err := s.Expunge(nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.Unselect(); err != nil || s.selected != nil {
		t.Fatalf("CLOSE: %v", err)
	}
}
