package delivery

import (
	"context"
	"fmt"

	"github.com/dn2182/MailDatos/api/internal/domain/message"
	"github.com/dn2182/MailDatos/api/internal/usecase"
	"github.com/google/uuid"
)

// autoreply checks whether a vacation reply is due for this mailbox+sender and,
// if so, enqueues a plain-text reply FROM the delivered-to address TO the
// original sender. sp_autoreply_check_and_mark enforces the date window and the
// per-sender cooldown, so a no-reply-due result is not an error.
func autoreply(ctx context.Context, store usecase.DeliveryRepository, mailboxID uuid.UUID, mailboxAddr, sender string) error {
	subject, body, due, err := store.AutoreplyCheckAndMark(ctx, mailboxID, sender)
	if err != nil {
		return fmt.Errorf("autoreply check: %w", err)
	}
	if !due {
		return nil
	}

	raw := message.BuildText(mailboxAddr, sender, subject, body)
	if _, err := store.OutboundEnqueue(ctx, mailboxID, mailboxAddr, []string{sender}, subject, raw); err != nil {
		return fmt.Errorf("autoreply enqueue: %w", err)
	}
	return nil
}
