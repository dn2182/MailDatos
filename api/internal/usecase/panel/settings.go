package panel

import (
	"context"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/domain/auth"
)

func credentialSource(panelValue *string, envValue string) string {
	switch {
	case panelValue != nil && *panelValue != "":
		return "panel"
	case envValue != "":
		return "env"
	default:
		return ""
	}
}

func (h *SettingsService) Get(ctx context.Context) (domain.ResendSettingsResponse, error) {
	secret, err := h.repo.SettingGet(ctx, domain.SettingResendWebhookSecret)
	if err != nil {
		return domain.ResendSettingsResponse{}, err
	}

	resp := domain.ResendSettingsResponse{
		WebhookSecretSource: credentialSource(secret, h.fallbackSecret),
	}
	resp.WebhookSecretConfigured = resp.WebhookSecretSource != ""
	return resp, nil
}

func (h *SettingsService) Update(ctx context.Context, actor auth.Claims, req domain.ResendSettingsRequest) (domain.ResendUpdateResponse, error) {
	// Raw-map decode distinguishes an absent field (leave alone) from an
	// explicit null/empty (clear back to the .env fallback).

	if req.WebhookSecret == nil {
		return domain.ResendUpdateResponse{}, domain.InvalidInput("nothing to change: provide webhook_secret")
	}

	if err := h.repo.SettingsResendUpdate(ctx, req.WebhookSecret); err != nil {
		return domain.ResendUpdateResponse{}, err
	}

	// Audit which fields changed — never the values.
	details := map[string]string{}
	if *req.WebhookSecret == "" {
		details["webhook_secret"] = "cleared"
	} else {
		details["webhook_secret"] = "set"
	}
	h.audit(ctx, actor, "update", "settings", "resend", details)
	return domain.ResendUpdateResponse{Saved: true}, nil
}

type SettingsService struct {
	repo SettingsRepository
	policy
	fallbackSecret string
}
