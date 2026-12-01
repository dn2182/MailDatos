// Package queue routes local mail and retries external delivery per transport.
package queue

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	model "github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/domain/dsn"
	"github.com/dn2182/MailDatos/api/internal/usecase"
	"github.com/dn2182/MailDatos/api/internal/usecase/delivery"
	"github.com/dn2182/MailDatos/api/internal/usecase/transport"
)

const (
	batchSize   = 10
	sendSpacing = 120 * time.Millisecond // ~8 req/s ceiling, under Resend's 10
)

// Worker drains the outbound queue, dispatching per message to the resend or
// direct transport backend.
type Worker struct {
	store  usecase.QueueRepository
	resend transport.Sender
	direct transport.Sender
	log    *slog.Logger
}

func NewWorker(store usecase.QueueRepository, senders transport.Senders) *Worker {
	return &Worker{store: store, resend: senders.Resend, direct: senders.Direct, log: slog.Default()}
}

// Drain claims and processes one batch.
func (w *Worker) Drain(ctx context.Context) {
	batch, err := w.store.OutboundClaimBatch(ctx, batchSize)
	if err != nil {
		w.log.Error("queue claim failed", "err", err)
		return
	}
	for _, msg := range batch {
		w.process(ctx, msg)
		time.Sleep(sendSpacing)
	}
}

// process dispatches a claimed message: recipients on locally hosted domains
// are delivered in-process first (internal mail never rides an external
// transport), and only what remains goes to the From-domain's transport.
func (w *Worker) process(ctx context.Context, m model.ClaimedMessage) {
	m, done := w.deliverLocal(ctx, m)
	if done {
		return
	}

	t, err := w.transportFor(ctx, m.FromAddr)
	if err != nil {
		w.log.Error("queue transport lookup failed", "id", m.ID, "err", err)
		if merr := w.store.OutboundMarkFailed(ctx, m.ID, "transport lookup: "+err.Error(), maxAttemptsResend); merr != nil {
			w.log.Error("queue mark_failed failed", "id", m.ID, "err", merr)
		}
		return
	}

	if t == "direct" {
		w.processDirect(ctx, m)
		return
	}
	w.processResend(ctx, m)
}

// deliverLocal splits the recipient list into local (their domain — real or
// alias — is hosted and active here) and external. Local recipients are
// delivered through the same pipeline inbound mail uses (aliases, groups,
// catch-all, forwards, autoreply, quota accounting); an address on a hosted
// domain that resolves to nothing gets a bounce DSN instead of leaking out
// through an external transport that would only loop or blackhole. Returns
// the message narrowed to its external recipients, and done=true when
// nothing external remains.
func (w *Worker) deliverLocal(ctx context.Context, m model.ClaimedMessage) (model.ClaimedMessage, bool) {
	var local, remote, unknown []string
	for _, rcpt := range m.ToAddrs {
		domain, err := domainOf(rcpt)
		if err != nil {
			remote = append(remote, rcpt)
			continue
		}
		lookup, err := w.store.DomainLookupByName(ctx, domain)
		if err != nil {
			// A definitive miss is external. A database failure is not: sending
			// externally during an outage could leak mail intended for a local
			// domain, so release the message back to the retry queue instead.
			if !errors.Is(err, model.ErrNotFound) {
				w.log.Error("queue local lookup failed; deferring message", "rcpt", rcpt, "err", err)
				if merr := w.store.OutboundMarkFailed(ctx, m.ID, "local domain lookup: "+err.Error(), maxAttemptsResend); merr != nil {
					w.log.Error("queue mark_failed failed", "id", m.ID, "err", merr)
				}
				return m, true
			}
			remote = append(remote, rcpt)
			continue
		}
		if !lookup.IsActive {
			unknown = append(unknown, rcpt)
			continue
		}
		targets, err := w.store.ResolveRecipient(ctx, rcpt[:strings.LastIndex(rcpt, "@")], domain)
		if err != nil {
			w.log.Error("queue local resolve failed; deferring message", "rcpt", rcpt, "err", err)
			if merr := w.store.OutboundMarkFailed(ctx, m.ID, "local recipient resolve: "+err.Error(), maxAttemptsResend); merr != nil {
				w.log.Error("queue mark_failed failed", "id", m.ID, "err", merr)
			}
			return m, true
		}
		if len(targets) == 0 {
			unknown = append(unknown, rcpt)
			continue
		}
		local = append(local, rcpt)
	}

	if len(local) == 0 && len(unknown) == 0 {
		return m, false
	}

	if len(local) > 0 {
		senders := transport.Senders{Resend: w.resend, Direct: w.direct}
		if err := delivery.Inbound(ctx, w.store, senders, m.FromAddr, m.Raw, local); err != nil {
			// Transient (DB) failure — retry the whole message; a prompt
			// retry re-delivering locally is absorbed by sp_message_insert's
			// recent-window dedup.
			w.log.Error("queue local delivery failed; will retry", "id", m.ID, "err", err)
			if merr := w.store.OutboundMarkFailed(ctx, m.ID, "local delivery: "+err.Error(), maxAttemptsResend); merr != nil {
				w.log.Error("queue mark_failed failed", "id", m.ID, "err", merr)
			}
			return m, true
		}
		w.log.Info("queue local delivery", "id", m.ID, "recipients", len(local))
	}

	for _, rcpt := range unknown {
		w.deliverBounceDSN(ctx, m, rcpt, 550, "no such user on a domain hosted by this server")
	}

	if len(remote) == 0 {
		if len(local) > 0 {
			if err := w.store.OutboundMarkSent(ctx, m.ID, nil, "local"); err != nil {
				w.log.Error("queue mark_sent failed", "id", m.ID, "err", err)
			} else {
				w.log.Info("queue message delivered locally", "id", m.ID)
			}
		} else if err := w.store.OutboundMarkFailed(ctx, m.ID, "all recipients are unknown addresses on locally hosted domains", m.Attempts); err != nil {
			w.log.Error("queue mark_failed failed", "id", m.ID, "err", err)
		}
		return m, true
	}

	// Persist the narrowed list so retries only ever touch the external part.
	if err := w.store.OutboundSetRecipients(ctx, m.ID, remote); err != nil {
		w.log.Error("queue recipient narrow failed", "id", m.ID, "err", err)
		if merr := w.store.OutboundMarkFailed(ctx, m.ID, "persist external recipients: "+err.Error(), maxAttemptsResend); merr != nil {
			w.log.Error("queue mark_failed failed", "id", m.ID, "err", merr)
		}
		return m, true
	}
	m.ToAddrs = remote
	return m, false
}

// transportFor resolves the From-domain's transport. Anything that isn't a
// clean domain lookup — an unparseable From, or a domain that's vanished
// since enqueue — degrades to "resend" (today's only path) rather than
// blocking the send outright.
func (w *Worker) transportFor(ctx context.Context, fromAddr string) (string, error) {
	domain, err := domainOf(fromAddr)
	if err != nil {
		return "resend", nil
	}

	lookup, err := w.store.DomainLookupByName(ctx, domain)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return "resend", nil
		}
		return "", err
	}

	targetID := lookup.ID
	if lookup.AliasOf != nil {
		targetID = *lookup.AliasOf
	}
	full, err := w.store.DomainGet(ctx, targetID)
	if err != nil {
		return "", err
	}
	return full.Transport, nil
}

// processResend records each provider send. Blind-only batches re-enter the
// queue as separate private deliveries before any send is attempted.
func (w *Worker) processResend(ctx context.Context, m model.ClaimedMessage) {
	results, err := w.resend.Send(ctx, m.FromAddr, m.ToAddrs, m.Raw)
	if errors.Is(err, transport.ErrSeparateRecipients) {
		err = w.store.OutboundSplitBlind(ctx, m.ID)
		if err == nil {
			return
		}
	}
	if err != nil {
		w.log.Warn("queue send failed; will retry", "id", m.ID, "attempts", m.Attempts, "err", err)
		if merr := w.store.OutboundMarkFailed(ctx, m.ID, err.Error(), maxAttemptsResend); merr != nil {
			w.log.Error("queue mark_failed failed", "id", m.ID, "err", merr)
		}
		return
	}

	var providerID *string
	if len(results) > 0 && results[0].ProviderID != "" {
		id := results[0].ProviderID
		providerID = &id
	}
	if err := w.store.OutboundMarkSent(ctx, m.ID, providerID, "resend"); err != nil {
		w.log.Error("queue mark_sent failed", "id", m.ID, "err", err)
		return
	}
	w.log.Info("queue message sent", "id", m.ID, "transport", "resend")
}

// processDirect is the per-recipient path: seed recipient rows, attempt
// every pending/deferred one, record outcomes, then finalize the message.
func (w *Worker) processDirect(ctx context.Context, m model.ClaimedMessage) {
	if err := w.store.OutboundRcptSeed(ctx, m.ID, m.ToAddrs); err != nil {
		w.log.Error("queue rcpt seed failed", "id", m.ID, "err", err)
		if merr := w.store.OutboundMarkFailed(ctx, m.ID, "rcpt seed: "+err.Error(), maxAttemptsDirect); merr != nil {
			w.log.Error("queue mark_failed failed", "id", m.ID, "err", merr)
		}
		return
	}

	rows, err := w.store.OutboundRcptList(ctx, m.ID, nil)
	if err != nil {
		w.log.Error("queue rcpt list failed", "id", m.ID, "err", err)
		if merr := w.store.OutboundMarkFailed(ctx, m.ID, "rcpt list: "+err.Error(), maxAttemptsDirect); merr != nil {
			w.log.Error("queue mark_failed failed", "id", m.ID, "err", merr)
		}
		return
	}

	var pending []string
	for _, r := range rows {
		if r.Status == "pending" || r.Status == "deferred" {
			pending = append(pending, r.Rcpt)
		}
	}

	if len(pending) > 0 {
		results, err := w.direct.Send(ctx, m.FromAddr, pending, m.Raw)
		if err != nil {
			// A hard failure (e.g. no active DKIM key) — no unsigned direct
			// mail ever leaves the box, so the whole message fails now
			// rather than retrying toward the same dead end.
			w.log.Error("queue direct send failed", "id", m.ID, "err", err)
			if merr := w.store.OutboundMarkFailed(ctx, m.ID, err.Error(), m.Attempts); merr != nil {
				w.log.Error("queue mark_failed failed", "id", m.ID, "err", merr)
			}
			return
		}
		for _, r := range results {
			var code *int
			if r.Code != 0 {
				c := r.Code
				code = &c
			}
			if err := w.store.OutboundRcptUpdate(ctx, m.ID, r.Rcpt, r.Status, code, r.Error); err != nil {
				w.log.Error("queue rcpt update failed", "id", m.ID, "rcpt", r.Rcpt, "err", err)
			}
			if r.Status == transport.StatusBounced {
				w.deliverBounceDSN(ctx, m, r.Rcpt, r.Code, r.Error)
			}
		}
	}

	w.finalizeDirect(ctx, m)
}

// finalizeDirect re-reads recipient state and decides the message's fate:
// sent (>=1 recipient sent), deferred (recipients remain and the retry
// ladder isn't exhausted), or failed (every recipient bounced, or the
// ladder gave up — which first converts the remaining deferred recipients
// to bounced and sends each a DSN).
func (w *Worker) finalizeDirect(ctx context.Context, m model.ClaimedMessage) {
	rows, err := w.store.OutboundRcptList(ctx, m.ID, nil)
	if err != nil {
		w.log.Error("queue rcpt list (finalize) failed", "id", m.ID, "err", err)
		return
	}

	var sentCount int
	var deferred []model.OutboundRcptRow
	for _, r := range rows {
		switch r.Status {
		case transport.StatusSent:
			sentCount++
		case transport.StatusDeferred:
			deferred = append(deferred, r)
		}
	}

	if len(deferred) > 0 {
		nextAt, giveUp := nextDirectAttempt(m.Attempts, time.Now())
		if !giveUp {
			lastErr := deferred[len(deferred)-1].LastError
			reason := "deferred"
			if lastErr != nil {
				reason = *lastErr
			}
			if err := w.store.OutboundDefer(ctx, m.ID, reason, nextAt); err != nil {
				w.log.Error("queue defer failed", "id", m.ID, "err", err)
			}
			return
		}

		for _, r := range deferred {
			reason := "retry schedule exhausted"
			if r.LastError != nil {
				reason = *r.LastError
			}
			if err := w.store.OutboundRcptUpdate(ctx, m.ID, r.Rcpt, transport.StatusBounced, r.LastCode, reason); err != nil {
				w.log.Error("queue rcpt update (give up) failed", "id", m.ID, "rcpt", r.Rcpt, "err", err)
				continue
			}
			code := 0
			if r.LastCode != nil {
				code = *r.LastCode
			}
			w.deliverBounceDSN(ctx, m, r.Rcpt, code, reason)
		}
	}

	if sentCount > 0 {
		if err := w.store.OutboundMarkSent(ctx, m.ID, nil, "direct"); err != nil {
			w.log.Error("queue mark_sent failed", "id", m.ID, "err", err)
			return
		}
		w.log.Info("queue message sent", "id", m.ID, "transport", "direct", "recipients", sentCount)
		return
	}

	if err := w.store.OutboundMarkFailed(ctx, m.ID, "all recipients bounced", m.Attempts); err != nil {
		w.log.Error("queue mark_failed failed", "id", m.ID, "err", err)
	}
}

// deliverBounceDSN builds and locally delivers a bounce DSN for one
// permanently failed recipient into the sender's own INBOX. CountReceived is
// false — a bounce must never eat the sender's daily receive limit.
func (w *Worker) deliverBounceDSN(ctx context.Context, m model.ClaimedMessage, rcpt string, code int, reason string) {
	msg := dsn.Build(dsn.Params{
		SenderAddr:  m.FromAddr,
		OriginalRaw: m.Raw,
		Rcpt:        rcpt,
		Code:        code,
		Reason:      reason,
	})

	inbox, err := w.inboxFolder(ctx, m.MailboxID)
	if err != nil {
		w.log.Error("queue dsn: inbox lookup failed", "id", m.ID, "mailbox", m.MailboxID, "err", err)
		return
	}

	fromDomain, _ := domainOf(m.FromAddr)
	if _, _, err := w.store.MessageInsert(ctx, model.MessageInsertParams{
		FolderID:      inbox,
		Raw:           msg.Raw,
		MessageID:     msg.MessageID,
		Subject:       msg.Subject,
		FromAddr:      "MAILER-DAEMON@" + fromDomain,
		ToAddrs:       []string{m.FromAddr},
		InternalDate:  time.Now(),
		CountReceived: false,
	}); err != nil {
		w.log.Error("queue dsn: insert failed", "id", m.ID, "mailbox", m.MailboxID, "err", err)
		return
	}
	w.log.Info("queue bounce dsn delivered", "id", m.ID, "rcpt", rcpt, "mailbox", m.MailboxID)
}

// inboxFolder returns the id of a mailbox's INBOX folder.
func (w *Worker) inboxFolder(ctx context.Context, mailboxID uuid.UUID) (uuid.UUID, error) {
	folders, err := w.store.FolderList(ctx, mailboxID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("list folders: %w", err)
	}
	for _, f := range folders {
		if strings.EqualFold(f.Name, "INBOX") {
			return f.ID, nil
		}
	}
	return uuid.Nil, fmt.Errorf("mailbox %s has no INBOX folder", mailboxID)
}

func domainOf(addr string) (string, error) {
	i := strings.LastIndexByte(addr, '@')
	if i < 0 || i == len(addr)-1 {
		return "", fmt.Errorf("unparseable address %q", addr)
	}
	return addr[i+1:], nil
}
