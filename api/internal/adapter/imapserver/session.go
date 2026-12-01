package imapserver

import (
	"context"
	"errors"
	"log/slog"
	"sort"
	"strings"

	"github.com/emersion/go-imap/v2"
	goimap "github.com/emersion/go-imap/v2/imapserver"
	"github.com/google/uuid"

	model "github.com/dn2182/MailDatos/api/internal/domain"
)

// mailboxDelim is the hierarchy separator advertised to clients. Folders are
// flat in the DB, so it is only cosmetic.
const mailboxDelim rune = '/'

// systemFlags are the flags this server can set permanently (mapped to the
// messages boolean columns). Additional keywords are stored in keywords[].
var systemFlags = []imap.Flag{
	imap.FlagSeen, imap.FlagAnswered, imap.FlagFlagged, imap.FlagDeleted, imap.FlagDraft,
}

// session implements goimap.SessionIMAP4rev2 for one IMAP connection. Auth
// state persists for the connection; the selected folder (with its UID-ordered
// message list) is replaced on each SELECT/EXAMINE.
type session struct {
	srv *Server
	ip  string

	authed    bool
	mailboxID uuid.UUID
	authUser  string

	selected *selectedFolder
}

// selectedFolder is the session's cached view of the currently selected folder.
// msgs is ordered by UID; the sequence number of a message is its index + 1.
type selectedFolder struct {
	id          uuid.UUID
	name        string
	uidValidity uint32
	uidNext     int64
	readOnly    bool
	msgs        []model.MessageRow
}

var _ goimap.SessionIMAP4rev2 = (*session)(nil)

// --- lifecycle ---

func (s *session) Close() error { return nil }

func (s *session) Login(username, password string) error {
	ctx, cancel := opCtx()
	defer cancel()

	mailboxID, err := s.srv.identityService.Authenticate(ctx, "imap", s.ip, username, password)
	if err != nil {
		return goimap.ErrAuthFailed
	}
	s.authed = true
	s.mailboxID = mailboxID
	s.authUser = username
	slog.Info("imap login", "user", username, "ip", s.ip)
	return nil
}

func (s *session) Unauthenticate() error {
	s.authed = false
	s.mailboxID = uuid.Nil
	s.authUser = ""
	s.selected = nil
	return nil
}

// --- folders ---

func (s *session) folders(ctx context.Context) ([]model.FolderRow, error) {
	return s.srv.mailbox.Folders(ctx, s.mailboxID)
}

// findFolder resolves an IMAP mailbox name to a folder row. "INBOX" is matched
// case-insensitively per RFC 3501; other names match exactly.
func (s *session) findFolder(ctx context.Context, name string) (*model.FolderRow, error) {
	name = strings.TrimRight(name, string(mailboxDelim))
	f, err := s.srv.mailbox.FindFolder(ctx, s.mailboxID, name)
	if errors.Is(err, model.ErrNotFound) {
		return nil, errNoSuchMailbox
	}
	return f, err
}

func (s *session) Select(name string, options *imap.SelectOptions) (*imap.SelectData, error) {
	ctx, cancel := opCtx()
	defer cancel()

	folder, err := s.findFolder(ctx, name)
	if err != nil {
		return nil, err
	}
	msgs, err := s.srv.mailbox.Messages(ctx, folder.ID)
	if err != nil {
		return nil, internalErr(err)
	}
	s.selected = &selectedFolder{
		id:          folder.ID,
		name:        folder.Name,
		uidValidity: uint32(folder.UIDValidity),
		uidNext:     folder.UIDNext,
		readOnly:    options != nil && options.ReadOnly,
		msgs:        msgs,
	}

	var permanent []imap.Flag
	if !s.selected.readOnly {
		permanent = append(append([]imap.Flag{}, systemFlags...), imap.FlagWildcard)
	}
	return &imap.SelectData{
		Flags:             systemFlags,
		PermanentFlags:    permanent,
		NumMessages:       uint32(len(msgs)),
		FirstUnseenSeqNum: firstUnseenSeq(msgs),
		UIDNext:           imap.UID(folder.UIDNext),
		UIDValidity:       uint32(folder.UIDValidity),
	}, nil
}

func (s *session) Unselect() error {
	s.selected = nil
	return nil
}

func (s *session) Status(name string, options *imap.StatusOptions) (*imap.StatusData, error) {
	ctx, cancel := opCtx()
	defer cancel()

	folder, err := s.findFolder(ctx, name)
	if err != nil {
		return nil, err
	}
	msgs, err := s.srv.mailbox.Messages(ctx, folder.ID)
	if err != nil {
		return nil, internalErr(err)
	}
	return statusData(name, folder, msgs, options), nil
}

func statusData(name string, folder *model.FolderRow, msgs []model.MessageRow, options *imap.StatusOptions) *imap.StatusData {
	data := &imap.StatusData{Mailbox: name}
	if options.NumMessages {
		n := uint32(len(msgs))
		data.NumMessages = &n
	}
	if options.UIDNext {
		data.UIDNext = imap.UID(folder.UIDNext)
	}
	if options.UIDValidity {
		data.UIDValidity = uint32(folder.UIDValidity)
	}
	if options.NumUnseen {
		var n uint32
		for _, m := range msgs {
			if !m.FlagSeen {
				n++
			}
		}
		data.NumUnseen = &n
	}
	if options.NumDeleted {
		var n uint32
		for _, m := range msgs {
			if m.FlagDeleted {
				n++
			}
		}
		data.NumDeleted = &n
	}
	if options.Size {
		var sz int64
		for _, m := range msgs {
			sz += int64(m.SizeBytes)
		}
		data.Size = &sz
	}
	return data
}

func (s *session) List(w *goimap.ListWriter, ref string, patterns []string, options *imap.ListOptions) error {
	// A LIST with an empty pattern is a request for the hierarchy delimiter.
	if len(patterns) == 0 {
		return w.WriteList(&imap.ListData{
			Attrs: []imap.MailboxAttr{imap.MailboxAttrNoSelect},
			Delim: mailboxDelim,
		})
	}

	ctx, cancel := opCtx()
	defer cancel()

	folders, err := s.folders(ctx)
	if err != nil {
		return internalErr(err)
	}

	var out []imap.ListData
	for i := range folders {
		f := folders[i]
		matched := false
		for _, p := range patterns {
			if goimap.MatchList(f.Name, mailboxDelim, ref, p) {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}

		data := imap.ListData{Mailbox: f.Name, Delim: mailboxDelim}
		if attr := specialUseAttr(f.SpecialUse); attr != "" {
			data.Attrs = append(data.Attrs, attr)
		}
		// All folders are considered subscribed in this server.
		if options.SelectSubscribed || options.ReturnSubscribed {
			data.Attrs = append(data.Attrs, imap.MailboxAttrSubscribed)
		}
		if options.ReturnStatus != nil {
			data.Status = statusData(f.Name, &folders[i], nil, options.ReturnStatus)
		}
		out = append(out, data)
	}

	sort.Slice(out, func(i, j int) bool { return out[i].Mailbox < out[j].Mailbox })
	for i := range out {
		if err := w.WriteList(&out[i]); err != nil {
			return err
		}
	}
	return nil
}

func (s *session) Create(name string, options *imap.CreateOptions) error {
	ctx, cancel := opCtx()
	defer cancel()

	name = strings.TrimRight(name, string(mailboxDelim))
	if err := s.srv.mailbox.CreateFolder(ctx, s.mailboxID, name); err != nil {
		if errors.Is(err, model.ErrDuplicate) {
			return &imap.Error{
				Type: imap.StatusResponseTypeNo,
				Code: imap.ResponseCodeAlreadyExists,
				Text: "Mailbox already exists",
			}
		}
		return internalErr(err)
	}
	return nil
}

// Delete/Rename are not supported by the stored-procedure surface.
func (s *session) Delete(name string) error {
	return unsupported("DELETE not supported")
}

func (s *session) Rename(name, newName string, options *imap.RenameOptions) error {
	return unsupported("RENAME not supported")
}

// Subscribe/Unsubscribe are accepted as no-ops: every folder is treated as
// subscribed (LSUB returns all folders).
func (s *session) Subscribe(name string) error   { return nil }
func (s *session) Unsubscribe(name string) error { return nil }

func (s *session) Namespace() (*imap.NamespaceData, error) {
	return &imap.NamespaceData{
		Personal: []imap.NamespaceDescriptor{{Delim: mailboxDelim}},
	}, nil
}

// Poll/Idle: this server does not push unilateral updates. Idle simply blocks
// until the client ends it.
func (s *session) Poll(w *goimap.UpdateWriter, allowExpunge bool) error { return nil }

func (s *session) Idle(w *goimap.UpdateWriter, stop <-chan struct{}) error {
	<-stop
	return nil
}

// --- helpers ---

var (
	errNoSuchMailbox = &imap.Error{
		Type: imap.StatusResponseTypeNo,
		Code: imap.ResponseCodeNonExistent,
		Text: "No such mailbox",
	}
	errReadOnly    = &imap.Error{Type: imap.StatusResponseTypeNo, Text: "Mailbox is read-only"}
	errNotSelected = &imap.Error{
		Type: imap.StatusResponseTypeBad,
		Text: "No mailbox selected",
	}
)

func unsupported(text string) error {
	return &imap.Error{Type: imap.StatusResponseTypeNo, Text: text}
}

func internalErr(err error) error {
	slog.Error("imap internal error", "err", err)
	return &imap.Error{
		Type: imap.StatusResponseTypeNo,
		Code: imap.ResponseCodeServerBug,
		Text: "Internal server error",
	}
}

// specialUseAttr maps a folder's special_use column (e.g. "\Sent") to the
// corresponding IMAP mailbox attribute.
func specialUseAttr(su *string) imap.MailboxAttr {
	if su == nil {
		return ""
	}
	switch *su {
	case `\Sent`:
		return imap.MailboxAttrSent
	case `\Drafts`:
		return imap.MailboxAttrDrafts
	case `\Trash`:
		return imap.MailboxAttrTrash
	case `\Junk`:
		return imap.MailboxAttrJunk
	case `\Archive`:
		return imap.MailboxAttrArchive
	default:
		return imap.MailboxAttr(*su)
	}
}

func firstUnseenSeq(msgs []model.MessageRow) uint32 {
	for i, m := range msgs {
		if !m.FlagSeen {
			return uint32(i + 1)
		}
	}
	return 0
}
