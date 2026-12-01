// Package delivery resolves incoming envelope recipients, forwards, and autoreplies.
package delivery

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/dn2182/MailDatos/api/internal/domain/message"
	"github.com/google/uuid"

	model "github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/usecase"
	"github.com/dn2182/MailDatos/api/internal/usecase/transport"
)

// Inbound delivers one received message to every resolved target of each
// envelope recipient: local mailboxes get an INBOX insert (with receive-count
// accounting) and an autoreply check; external targets are forwarded through
// the transport.Sender matching the delivering address's domain — a direct-mode domain's forwards go out DKIM-signed over our own
// MTA, not through Resend.
//
// envelopeFrom is the MAIL FROM address (empty for a null-sender bounce);
// per RFC 3834 a null sender never triggers an autoreply or an external
// forward, which is what keeps a bounce from looping.
//
// Every target is attempted, then any failures are returned together. This
// lets SMTP reject/defer the transaction and lets webhook providers retry;
// successful mailbox inserts are idempotent, so a retry does not duplicate
// already-delivered mail.
func Inbound(ctx context.Context, store usecase.DeliveryRepository, senders transport.Senders, envelopeFrom string, rawMIME []byte, envelopeTo []string) error {
	meta := message.ParseHeaders(rawMIME)
	nullSender := envelopeFrom == ""
	var deliveryErrs []error

	for _, rcpt := range envelopeTo {
		local, domain, ok := message.SplitAddress(rcpt)
		if !ok {
			slog.Warn("inbound: unparseable recipient", "rcpt", rcpt)
			deliveryErrs = append(deliveryErrs, fmt.Errorf("unparseable recipient %q", rcpt))
			continue
		}

		targets, err := store.ResolveRecipient(ctx, local, domain)
		if err != nil {
			deliveryErrs = append(deliveryErrs, fmt.Errorf("resolve %s: %w", rcpt, err))
			continue
		}
		if len(targets) == 0 {
			slog.Info("inbound: no delivery target", "rcpt", rcpt)
			continue
		}

		for _, t := range targets {
			switch t.Kind {
			case "mailbox":
				if t.MailboxID == nil {
					slog.Warn("inbound: mailbox target without id", "rcpt", rcpt)
					deliveryErrs = append(deliveryErrs, fmt.Errorf("mailbox target for %s has no id", rcpt))
					continue
				}
				if err := deliverMailbox(ctx, store, *t.MailboxID, rcpt, rawMIME, meta, nullSender); err != nil {
					slog.Warn("inbound: target failed", "mailbox", *t.MailboxID, "err", err)
					deliveryErrs = append(deliveryErrs, fmt.Errorf("deliver to mailbox %s: %w", *t.MailboxID, err))
				}
			case "external":
				if t.ExternalAddr == nil {
					slog.Warn("inbound: external target without address", "rcpt", rcpt)
					deliveryErrs = append(deliveryErrs, fmt.Errorf("external target for %s has no address", rcpt))
					continue
				}
				if nullSender {
					slog.Info("inbound: forward skipped (null sender, RFC 3834)", "to", *t.ExternalAddr)
					continue
				}
				if err := forwardExternal(ctx, store, senders, rcpt, *t.ExternalAddr, rawMIME, meta); err != nil {
					slog.Warn("inbound: forward failed", "to", *t.ExternalAddr, "err", err)
					deliveryErrs = append(deliveryErrs, err)
				}
			default:
				slog.Warn("inbound: unknown target kind", "kind", t.Kind)
				deliveryErrs = append(deliveryErrs, fmt.Errorf("unknown delivery target kind %q", t.Kind))
			}
		}
	}
	return errors.Join(deliveryErrs...)
}

// deliverMailbox stores the raw message into the mailbox's INBOX and fires the
// autoreply check. deliveredTo is the address that resolved here — used as the
// autoreply From so replies come from the address the sender wrote to.
// Deduplicate is always set: a sender's retry can land once via the webhook
// and once via :25 during MX cutover propagation, and sp_message_insert's
// same-folder recent-window check collapses that to one message.
func deliverMailbox(ctx context.Context, store usecase.DeliveryRepository, mailboxID uuid.UUID, deliveredTo string, raw []byte, meta message.Headers, nullSender bool) error {
	inbox, err := inboxFolder(ctx, store, mailboxID)
	if err != nil {
		return err
	}

	_, wasDedup, err := store.MessageInsert(ctx, model.MessageInsertParams{
		FolderID:      inbox,
		Raw:           raw,
		MessageID:     meta.MessageID,
		Subject:       meta.Subject,
		FromAddr:      meta.From,
		ToAddrs:       meta.To,
		InternalDate:  time.Now(),
		FlagSeen:      false,
		FlagDraft:     false,
		CountReceived: true,
		Deduplicate:   true,
	})
	if err != nil {
		return err
	}
	if wasDedup {
		slog.Info("inbound: duplicate message-id collapsed by dedup guard", "mailbox", mailboxID, "message_id", meta.MessageID)
	}
	slog.Info("inbound: delivered to mailbox", "mailbox", mailboxID, "subject", meta.Subject)

	if !nullSender && meta.From != "" {
		if err := autoreply(ctx, store, mailboxID, deliveredTo, meta.From); err != nil {
			// Autoreply failure must not fail the (successful) delivery.
			slog.Warn("inbound: autoreply failed", "mailbox", mailboxID, "err", err)
		}
	}
	return nil
}

// forwardExternal forwards the inbound message to an external address
// through the transport.Sender matching deliveredTo's own domain —
// the same rule the outbound queue applies at claim time, applied here at
// the transport.Sender seam instead. From is rewritten to the receiving
// address (on a verified domain) and Reply-To to the original sender.
func forwardExternal(ctx context.Context, store usecase.DeliveryRepository, senders transport.Senders, deliveredTo, external string, raw []byte, meta message.Headers) error {
	sender, err := senderFor(ctx, store, senders, deliveredTo)
	if err != nil {
		return fmt.Errorf("transport lookup for %s: %w", deliveredTo, err)
	}
	if sender == nil {
		return errors.New("no sender configured for this domain's transport")
	}

	fwdRaw := message.RewriteForwardHeaders(raw, deliveredTo, external, meta.From)
	results, err := sender.Send(ctx, deliveredTo, []string{external}, fwdRaw)
	if err != nil {
		return err
	}
	for _, r := range results {
		if r.Status != transport.StatusSent {
			return fmt.Errorf("forward to %s: %s (code %d): %s", external, r.Status, r.Code, r.Error)
		}
	}
	slog.Info("inbound: forwarded", "to", external)
	return nil
}

// senderFor resolves deliveredTo's domain transport and returns the matching
// backend — the same degrade-to-resend-on-lookup-error rule the outbound
// queue worker applies (an unparseable address or a domain that vanished
// since the alias/forward was configured should not block delivery), and the
// same alias-domain rule: an alias domain has no transport of its
// own, so resolution follows alias_of to the domain that actually governs it.
func senderFor(ctx context.Context, store usecase.DeliveryRepository, senders transport.Senders, deliveredTo string) (transport.Sender, error) {
	_, domain, ok := message.SplitAddress(deliveredTo)
	if !ok {
		return senders.Resend, nil
	}

	lookup, err := store.DomainLookupByName(ctx, domain)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return senders.Resend, nil
		}
		return nil, err
	}

	targetID := lookup.ID
	if lookup.AliasOf != nil {
		targetID = *lookup.AliasOf
	}
	full, err := store.DomainGet(ctx, targetID)
	if err != nil {
		return nil, err
	}
	if full.Transport == "direct" {
		return senders.Direct, nil
	}
	return senders.Resend, nil
}

// inboxFolder returns the id of a mailbox's INBOX folder.
func inboxFolder(ctx context.Context, store usecase.DeliveryRepository, mailboxID uuid.UUID) (uuid.UUID, error) {
	folders, err := store.FolderList(ctx, mailboxID)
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
