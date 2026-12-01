package imapserver

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/dn2182/MailDatos/api/internal/domain/message"
	"github.com/emersion/go-imap/v2"

	"github.com/dn2182/MailDatos/api/internal/domain"
	goimap "github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-message/textproto"
)

// --- FETCH ---

func (s *session) Fetch(w *goimap.FetchWriter, numSet imap.NumSet, options *imap.FetchOptions) error {
	if s.selected == nil {
		return errNotSelected
	}
	ctx, cancel := opCtx()
	defer cancel()

	// A non-peek BODY[...] section implicitly sets \Seen.
	markSeen := false
	for _, bs := range options.BodySection {
		if !bs.Peek {
			markSeen = true
			break
		}
	}

	needRaw := options.Envelope || options.BodyStructure != nil ||
		len(options.BodySection) > 0 || len(options.BinarySection) > 0 ||
		len(options.BinarySectionSize) > 0

	for _, idx := range s.selected.targets(numSet) {
		msg := &s.selected.msgs[idx]

		if markSeen && !s.selected.readOnly && !msg.FlagSeen {
			seen := true
			if err := s.srv.mailbox.SetFlags(ctx, s.selected.id, msg.UID,
				&seen, nil, nil, nil, nil, nil); err != nil {
				return internalErr(err)
			}
			msg.FlagSeen = true
		}

		var raw []byte
		if needRaw {
			r, err := s.srv.mailbox.Raw(ctx, s.selected.id, msg.UID)
			if err != nil {
				if errors.Is(err, domain.ErrNotFound) {
					continue
				}
				return internalErr(err)
			}
			raw = r
		}

		rw := w.CreateMessage(uint32(idx + 1))
		rw.WriteUID(imap.UID(msg.UID))
		if options.Flags {
			rw.WriteFlags(rowFlags(*msg))
		}
		if options.InternalDate {
			rw.WriteInternalDate(msg.InternalDate)
		}
		if options.RFC822Size {
			rw.WriteRFC822Size(int64(msg.SizeBytes))
		}
		if options.Envelope {
			br := bufio.NewReader(bytes.NewReader(raw))
			if hdr, err := textproto.ReadHeader(br); err == nil {
				rw.WriteEnvelope(goimap.ExtractEnvelope(hdr))
			} else {
				rw.WriteEnvelope(&imap.Envelope{})
			}
		}
		if options.BodyStructure != nil {
			rw.WriteBodyStructure(goimap.ExtractBodyStructure(bytes.NewReader(raw)))
		}
		for _, bs := range options.BodySection {
			buf := goimap.ExtractBodySection(bytes.NewReader(raw), bs)
			wc := rw.WriteBodySection(bs, int64(len(buf)))
			_, writeErr := wc.Write(buf)
			closeErr := wc.Close()
			if writeErr != nil {
				return writeErr
			}
			if closeErr != nil {
				return closeErr
			}
		}
		for _, bs := range options.BinarySection {
			buf := goimap.ExtractBinarySection(bytes.NewReader(raw), bs)
			wc := rw.WriteBinarySection(bs, int64(len(buf)))
			_, writeErr := wc.Write(buf)
			closeErr := wc.Close()
			if writeErr != nil {
				return writeErr
			}
			if closeErr != nil {
				return closeErr
			}
		}
		for _, bss := range options.BinarySectionSize {
			n := goimap.ExtractBinarySectionSize(bytes.NewReader(raw), bss)
			rw.WriteBinarySectionSize(bss, n)
		}
		if err := rw.Close(); err != nil {
			return err
		}
	}
	return nil
}

// --- STORE ---

func (s *session) Store(w *goimap.FetchWriter, numSet imap.NumSet, flags *imap.StoreFlags, options *imap.StoreOptions) error {
	if s.selected == nil {
		return errNotSelected
	}
	if s.selected.readOnly {
		return errReadOnly
	}
	ctx, cancel := opCtx()
	defer cancel()

	targets := s.selected.targets(numSet)
	for _, idx := range targets {
		msg := s.selected.msgs[idx]
		msg.Keywords = slices.Clone(msg.Keywords)
		applyStoreFlags(&msg, flags)

		seen, answered, flagged, deleted, draft := msg.FlagSeen, msg.FlagAnswered, msg.FlagFlagged, msg.FlagDeleted, msg.FlagDraft
		kw := msg.Keywords
		if kw == nil {
			kw = []string{}
		}
		if err := s.srv.mailbox.SetFlags(ctx, s.selected.id, msg.UID,
			&seen, &answered, &flagged, &deleted, &draft, kw); err != nil {
			return internalErr(err)
		}
		s.selected.msgs[idx] = msg
	}

	if flags.Silent {
		return nil
	}
	// Report the resulting flags with an untagged FETCH.
	for _, idx := range targets {
		msg := s.selected.msgs[idx]
		rw := w.CreateMessage(uint32(idx + 1))
		rw.WriteUID(imap.UID(msg.UID))
		rw.WriteFlags(rowFlags(msg))
		if err := rw.Close(); err != nil {
			return err
		}
	}
	return nil
}

// --- EXPUNGE ---

// Expunge permanently removes all \Deleted messages in the selected folder via
// sp_folder_expunge. This server advertises only IMAP4rev1 (no UIDPLUS), so the
// uids argument is not used: a plain EXPUNGE removes every \Deleted message.
func (s *session) Expunge(w *goimap.ExpungeWriter, uids *imap.UIDSet) error {
	if s.selected == nil {
		return errNotSelected
	}
	if s.selected.readOnly {
		return nil
	}
	ctx, cancel := opCtx()
	defer cancel()

	before := s.selected.msgs
	deleted, err := s.srv.mailbox.Expunge(ctx, s.selected.id)
	if err != nil {
		return internalErr(err)
	}
	if len(deleted) == 0 {
		return nil
	}

	delSet := make(map[int64]struct{}, len(deleted))
	for _, u := range deleted {
		delSet[u] = struct{}{}
	}
	var seqs []uint32
	for i, m := range before {
		if _, ok := delSet[m.UID]; ok {
			seqs = append(seqs, uint32(i+1))
		}
	}
	// Report in descending order so each sequence number stays valid as the
	// mailbox shrinks.
	sort.Slice(seqs, func(i, j int) bool { return seqs[i] > seqs[j] })
	for _, sq := range seqs {
		if err := w.WriteExpunge(sq); err != nil {
			return err
		}
	}

	s.refreshSelected(ctx)
	return nil
}

// --- MOVE / COPY ---

func (s *session) Move(w *goimap.MoveWriter, numSet imap.NumSet, dest string) error {
	if s.selected == nil {
		return errNotSelected
	}
	if s.selected.readOnly {
		return errReadOnly
	}
	ctx, cancel := opCtx()
	defer cancel()

	destFolder, err := s.findFolder(ctx, dest)
	if err != nil {
		return &imap.Error{
			Type: imap.StatusResponseTypeNo,
			Code: imap.ResponseCodeTryCreate,
			Text: "No such mailbox",
		}
	}
	if destFolder.ID == s.selected.id {
		return &imap.Error{Type: imap.StatusResponseTypeNo, Text: "Source and destination are identical"}
	}

	targets := s.selected.targets(numSet)
	var srcUIDs, destUIDs imap.UIDSet
	var seqs []uint32
	for _, idx := range targets {
		msg := s.selected.msgs[idx]
		newUID, err := s.srv.mailbox.Move(ctx, s.selected.id, msg.UID, destFolder.ID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				continue
			}
			return internalErr(err)
		}
		srcUIDs.AddNum(imap.UID(msg.UID))
		destUIDs.AddNum(imap.UID(newUID))
		seqs = append(seqs, uint32(idx+1))
	}

	if err := w.WriteCopyData(&imap.CopyData{
		UIDValidity: uint32(destFolder.UIDValidity),
		SourceUIDs:  srcUIDs,
		DestUIDs:    destUIDs,
	}); err != nil {
		return err
	}

	sort.Slice(seqs, func(i, j int) bool { return seqs[i] > seqs[j] })
	for _, sq := range seqs {
		if err := w.WriteExpunge(sq); err != nil {
			return err
		}
	}

	s.refreshSelected(ctx)
	return nil
}

// Copy is unsupported: there is no copy stored procedure. Clients should use
// MOVE. COPY/UIDPLUS is not advertised, so compliant clients will not send it.
func (s *session) Copy(numSet imap.NumSet, dest string) (*imap.CopyData, error) {
	return nil, unsupported("COPY not supported; use MOVE")
}

// --- APPEND ---

func (s *session) Append(mailbox string, r imap.LiteralReader, options *imap.AppendOptions) (*imap.AppendData, error) {
	ctx, cancel := opCtx()
	defer cancel()

	folder, err := s.findFolder(ctx, mailbox)
	if err != nil {
		return nil, &imap.Error{
			Type: imap.StatusResponseTypeNo,
			Code: imap.ResponseCodeTryCreate,
			Text: "No such mailbox",
		}
	}

	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	meta := message.ParseHeaders(raw)
	when := options.Time
	if when.IsZero() {
		when = time.Now()
	}

	var seen, answered, flagged, deleted, draft bool
	var keywords []string
	for _, fl := range options.Flags {
		switch imap.Flag(strings.ToLower(string(fl))) {
		case lower(imap.FlagSeen):
			seen = true
		case lower(imap.FlagAnswered):
			answered = true
		case lower(imap.FlagFlagged):
			flagged = true
		case lower(imap.FlagDeleted):
			deleted = true
		case lower(imap.FlagDraft):
			draft = true
		default:
			keywords = append(keywords, string(fl))
		}
	}

	uid, err := s.srv.mailbox.Append(ctx, domain.MessageInsertParams{
		FolderID:      folder.ID,
		Raw:           raw,
		MessageID:     meta.MessageID,
		Subject:       meta.Subject,
		FromAddr:      meta.From,
		ToAddrs:       meta.To,
		InternalDate:  when,
		FlagSeen:      seen,
		FlagDraft:     draft,
		CountReceived: false,
	}, answered, flagged, deleted, keywords)
	if err != nil {
		return nil, mapAppendErr(err)
	}
	return &imap.AppendData{
		UID:         imap.UID(uid),
		UIDValidity: uint32(folder.UIDValidity),
	}, nil
}

func mapAppendErr(err error) error {
	switch {
	case errors.Is(err, domain.ErrQuotaExceeded):
		return &imap.Error{
			Type: imap.StatusResponseTypeNo,
			Code: imap.ResponseCodeOverQuota,
			Text: "Mailbox storage quota exceeded",
		}
	case errors.Is(err, domain.ErrMessageTooLarge):
		return &imap.Error{
			Type: imap.StatusResponseTypeNo,
			Code: imap.ResponseCodeLimit,
			Text: "Message exceeds size limit",
		}
	case errors.Is(err, domain.ErrNotFound):
		return errNoSuchMailbox
	default:
		return internalErr(err)
	}
}

// --- SEARCH ---

func (s *session) Search(kind goimap.NumKind, criteria *imap.SearchCriteria, options *imap.SearchOptions) (*imap.SearchData, error) {
	if s.selected == nil {
		return nil, errNotSelected
	}
	ctx, cancel := opCtx()
	defer cancel()

	// Full-text body search (BODY/TEXT) is out of scope; complex
	// boolean nesting is not supported either. Reject cleanly rather than
	// returning wrong results.
	if len(criteria.Body) > 0 || len(criteria.Text) > 0 {
		return nil, unsupported("full-text body search not supported")
	}
	if len(criteria.Not) > 0 || len(criteria.Or) > 0 {
		return nil, unsupported("NOT/OR search criteria not supported")
	}

	// Start with every message, then intersect with each constraint.
	candidates := make(map[int64]struct{}, len(s.selected.msgs))
	for _, m := range s.selected.msgs {
		candidates[m.UID] = struct{}{}
	}

	// Header/subject/from/to matches go through sp_message_search.
	for _, hf := range criteria.Header {
		key := strings.ToLower(hf.Key)
		if key != "subject" && key != "from" && key != "to" {
			return nil, unsupported("unsupported search header: " + hf.Key)
		}
		uids, err := s.srv.mailbox.Search(ctx, s.selected.id, hf.Value)
		if err != nil {
			return nil, internalErr(err)
		}
		match := make(map[int64]struct{}, len(uids))
		for _, u := range uids {
			match[u] = struct{}{}
		}
		intersect(candidates, match)
	}

	maxSeq := uint32(len(s.selected.msgs))
	var maxUID imap.UID
	if n := len(s.selected.msgs); n > 0 {
		maxUID = imap.UID(s.selected.msgs[n-1].UID)
	}

	var data imap.SearchData
	var seqSet imap.SeqSet
	var uidSet imap.UIDSet
	for i, m := range s.selected.msgs {
		if _, ok := candidates[m.UID]; !ok {
			continue
		}
		seq := uint32(i + 1)
		uid := imap.UID(m.UID)

		if !matchSeqNumCriteria(criteria.SeqNum, seq, maxSeq) {
			continue
		}
		if !matchUIDCriteria(criteria.UID, uid, maxUID) {
			continue
		}
		if !matchFlagCriteria(m, criteria) {
			continue
		}
		if !matchDateCriteria(m.InternalDate, criteria) {
			continue
		}
		if criteria.Larger != 0 && int64(m.SizeBytes) <= criteria.Larger {
			continue
		}
		if criteria.Smaller != 0 && int64(m.SizeBytes) >= criteria.Smaller {
			continue
		}

		uidSet.AddNum(uid)
		var num uint32
		switch kind {
		case goimap.NumKindSeq:
			seqSet.AddNum(seq)
			num = seq
		case goimap.NumKindUID:
			num = uint32(uid)
		}
		if data.Min == 0 || num < data.Min {
			data.Min = num
		}
		if num > data.Max {
			data.Max = num
		}
		data.Count++
	}

	switch kind {
	case goimap.NumKindSeq:
		data.All = seqSet
	case goimap.NumKindUID:
		data.All = uidSet
	}
	return &data, nil
}

// --- shared helpers ---

// refreshSelected reloads the selected folder's message list (and UIDNEXT)
// after a mutation such as EXPUNGE or MOVE.
func (s *session) refreshSelected(ctx context.Context) {
	if s.selected == nil {
		return
	}
	msgs, err := s.srv.mailbox.Messages(ctx, s.selected.id)
	if err != nil {
		return
	}
	s.selected.msgs = msgs
}

// targets resolves an IMAP sequence-set or UID-set against the folder's
// UID-ordered message list, returning the matching indices.
func (sel *selectedFolder) targets(numSet imap.NumSet) []int {
	n := len(sel.msgs)
	maxSeq := uint32(n)
	var maxUID imap.UID
	if n > 0 {
		maxUID = imap.UID(sel.msgs[n-1].UID)
	}

	var out []int
	switch ns := numSet.(type) {
	case imap.SeqSet:
		for i := 0; i < n; i++ {
			if seqSetContains(ns, uint32(i+1), maxSeq) {
				out = append(out, i)
			}
		}
	case imap.UIDSet:
		for i := 0; i < n; i++ {
			if uidSetContains(ns, imap.UID(sel.msgs[i].UID), maxUID) {
				out = append(out, i)
			}
		}
	}
	return out
}

func seqSetContains(s imap.SeqSet, n, max uint32) bool {
	for _, r := range s {
		if rangeContains(r.Start, r.Stop, n, max) {
			return true
		}
	}
	return false
}

func uidSetContains(s imap.UIDSet, uid, max imap.UID) bool {
	for _, r := range s {
		if rangeContains(uint32(r.Start), uint32(r.Stop), uint32(uid), uint32(max)) {
			return true
		}
	}
	return false
}

// rangeContains reports whether n falls in [start, stop], resolving the IMAP
// wildcard "*" (encoded as 0) to max.
func rangeContains(start, stop, n, max uint32) bool {
	if start == 0 {
		start = max
	}
	if stop == 0 {
		stop = max
	}
	if start > stop {
		start, stop = stop, start
	}
	return n >= start && n <= stop
}

func matchSeqNumCriteria(sets []imap.SeqSet, seq, max uint32) bool {
	for _, s := range sets {
		if !seqSetContains(s, seq, max) {
			return false
		}
	}
	return true
}

func matchUIDCriteria(sets []imap.UIDSet, uid, max imap.UID) bool {
	for _, s := range sets {
		if !uidSetContains(s, uid, max) {
			return false
		}
	}
	return true
}

func matchFlagCriteria(m domain.MessageRow, c *imap.SearchCriteria) bool {
	for _, fl := range c.Flag {
		if !hasSystemFlag(m, fl) {
			return false
		}
	}
	for _, fl := range c.NotFlag {
		if hasSystemFlag(m, fl) {
			return false
		}
	}
	return true
}

func matchDateCriteria(t time.Time, c *imap.SearchCriteria) bool {
	day := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	if !c.Since.IsZero() && day.Before(c.Since) {
		return false
	}
	if !c.Before.IsZero() && !day.Before(c.Before) {
		return false
	}
	return true
}

// hasSystemFlag reports whether a message carries the given flag (system flag
// or keyword).
func hasSystemFlag(m domain.MessageRow, fl imap.Flag) bool {
	switch imap.Flag(strings.ToLower(string(fl))) {
	case lower(imap.FlagSeen):
		return m.FlagSeen
	case lower(imap.FlagAnswered):
		return m.FlagAnswered
	case lower(imap.FlagFlagged):
		return m.FlagFlagged
	case lower(imap.FlagDeleted):
		return m.FlagDeleted
	case lower(imap.FlagDraft):
		return m.FlagDraft
	default:
		for _, k := range m.Keywords {
			if strings.EqualFold(k, string(fl)) {
				return true
			}
		}
		return false
	}
}

// rowFlags builds the IMAP flag list for a message from its boolean columns
// and keywords.
func rowFlags(m domain.MessageRow) []imap.Flag {
	var f []imap.Flag
	if m.FlagSeen {
		f = append(f, imap.FlagSeen)
	}
	if m.FlagAnswered {
		f = append(f, imap.FlagAnswered)
	}
	if m.FlagFlagged {
		f = append(f, imap.FlagFlagged)
	}
	if m.FlagDeleted {
		f = append(f, imap.FlagDeleted)
	}
	if m.FlagDraft {
		f = append(f, imap.FlagDraft)
	}
	for _, k := range m.Keywords {
		f = append(f, imap.Flag(k))
	}
	return f
}

// applyStoreFlags mutates a message row's flag state per a STORE operation
// (set/add/remove). System flags map to booleans; others to keywords.
func applyStoreFlags(m *domain.MessageRow, sf *imap.StoreFlags) {
	set := func(fl imap.Flag, on bool) {
		switch imap.Flag(strings.ToLower(string(fl))) {
		case lower(imap.FlagSeen):
			m.FlagSeen = on
		case lower(imap.FlagAnswered):
			m.FlagAnswered = on
		case lower(imap.FlagFlagged):
			m.FlagFlagged = on
		case lower(imap.FlagDeleted):
			m.FlagDeleted = on
		case lower(imap.FlagDraft):
			m.FlagDraft = on
		default:
			if on {
				m.Keywords = addKeyword(m.Keywords, string(fl))
			} else {
				m.Keywords = removeKeyword(m.Keywords, string(fl))
			}
		}
	}

	switch sf.Op {
	case imap.StoreFlagsSet:
		m.FlagSeen, m.FlagAnswered, m.FlagFlagged, m.FlagDeleted, m.FlagDraft = false, false, false, false, false
		m.Keywords = nil
		for _, fl := range sf.Flags {
			set(fl, true)
		}
	case imap.StoreFlagsAdd:
		for _, fl := range sf.Flags {
			set(fl, true)
		}
	case imap.StoreFlagsDel:
		for _, fl := range sf.Flags {
			set(fl, false)
		}
	}
}

func addKeyword(kws []string, k string) []string {
	for _, existing := range kws {
		if strings.EqualFold(existing, k) {
			return kws
		}
	}
	return append(kws, k)
}

func removeKeyword(kws []string, k string) []string {
	out := kws[:0]
	for _, existing := range kws {
		if !strings.EqualFold(existing, k) {
			out = append(out, existing)
		}
	}
	return out
}

func lower(fl imap.Flag) imap.Flag {
	return imap.Flag(strings.ToLower(string(fl)))
}

func intersect(dst, keep map[int64]struct{}) {
	for u := range dst {
		if _, ok := keep[u]; !ok {
			delete(dst, u)
		}
	}
}
