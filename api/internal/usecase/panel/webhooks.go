package panel

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/usecase/delivery"
	"github.com/dn2182/MailDatos/api/internal/usecase/provider"
	"github.com/dn2182/MailDatos/api/internal/usecase/transport"
)

type WebhookService struct {
	repo           WebhookRepository
	providerClient func(context.Context) provider.Client
	senders        transport.Senders
	fallbackSecret string
	allowUnsigned  bool
	verify         func(string, string, string, string, []byte) error
	parse          func([]byte) (provider.Event, error)
}

func (h *WebhookService) Receive(ctx context.Context, body []byte, svixID, svixTS, svixSig string) error {
	// Panel-stored secret wins over the .env one, same as the API key.
	secret := h.fallbackSecret
	if v, err := h.repo.SettingGet(ctx, domain.SettingResendWebhookSecret); err == nil && v != nil && *v != "" {
		secret = *v
	}
	if secret == "" {
		if !h.allowUnsigned {
			slog.Error("resend webhook rejected: signing secret is not configured")
			return domain.Unavailable("webhook signing secret is not configured")
		}
		slog.Warn("resend webhook: accepting unsigned payload because MD_ALLOW_UNSIGNED_WEBHOOKS=true")
	} else if err := h.verify(secret, svixID, svixTS, svixSig, body); err != nil {
		slog.Warn("resend webhook signature rejected", "err", err)
		return domain.InvalidInput("invalid signature")
	}

	evt, err := h.parse(body)
	if err != nil {
		return domain.InvalidInput(err.Error())
	}

	// Idempotency key: prefer the svix message id, else a stable hash of the body.
	eventID := svixID
	if eventID == "" {
		sum := sha256.Sum256(body)
		eventID = "sha256:" + hex.EncodeToString(sum[:])
	}

	id, err := h.repo.WebhookRecord(ctx, eventID, evt.Type, json.RawMessage(body), "resend")
	if err != nil {
		return err
	}
	if id == nil {
		// Duplicate event already completed; no-op.
		return nil
	}

	procErr := h.applyEvent(ctx, evt)
	errMsg := ""
	if procErr != nil {
		errMsg = procErr.Error()
		slog.Error("resend webhook processing failed", "type", evt.Type, "err", procErr)
	}
	if err := h.repo.WebhookMarkProcessed(ctx, *id, errMsg); err != nil {
		slog.Error("resend webhook mark_processed failed", "id", id, "err", err)
		return domain.Unavailable("webhook processing state could not be saved")
	}
	if procErr != nil {
		return domain.Unavailable("webhook processing failed; retry requested")
	}

	return nil
}

// applyEvent dispatches a recorded webhook event: delivered/bounced update
// outbound delivery state; email.received runs the inbound pipeline.
func (h *WebhookService) applyEvent(ctx context.Context, evt provider.Event) error {
	switch evt.Type {
	case "email.delivered":
		if evt.Data.EmailID == "" {
			return nil
		}
		return h.repo.OutboundSetDeliveryStatus(ctx, evt.Data.EmailID, "delivered")
	case "email.bounced", "email.failed":
		if evt.Data.EmailID == "" {
			return nil
		}
		return h.repo.OutboundSetDeliveryStatus(ctx, evt.Data.EmailID, "bounced")
	case "email.received":
		return h.handleReceived(ctx, evt)
	default:
		return nil
	}
}

// The provider retries when fetching or delivering the full inbound message fails.
func (h *WebhookService) handleReceived(ctx context.Context, evt provider.Event) error {
	rc := h.providerClient(ctx)
	if rc == nil {
		slog.Warn("inbound body unavailable (no key)", "email_id", evt.Data.EmailID)
		return errors.New("inbound body unavailable (no RESEND_API_KEY)")
	}
	if evt.Data.EmailID == "" {
		return errors.New("email.received missing email_id")
	}

	raw, err := rc.GetReceivedEmail(ctx, evt.Data.EmailID)
	if err != nil {
		slog.Error("inbound body unavailable", "email_id", evt.Data.EmailID, "err", err)
		return fmt.Errorf("fetch received email: %w", err)
	}

	return delivery.Inbound(ctx, h.repo, h.senders, evt.Data.From, raw, evt.Data.To)
}
