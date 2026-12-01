package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/dto/request"
)

// SettingsResendGet godoc
// @Summary  Current Resend webhook secret state (secret never returned — source only). The API key is retired from settings; manage it per domain via the Keys tab (/resend-keys).
// @Tags     settings
// @Produce  json
// @Success  200 {object} response.ResendSettingsResponse
// @Security Bearer
// @Router   /settings/resend [get]
func (h *Handlers) SettingsResendGet(w http.ResponseWriter, r *http.Request) {
	result, err := h.Services.Settings.Get(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapResendSettingsResponse(result))
}

// SettingsResendPut godoc
// @Summary  Set or clear the Resend inbound webhook secret (panel value overrides .env; empty or null clears back to .env). The API key is retired from this endpoint — manage it per domain via the Keys tab (/resend-keys).
// @Tags     settings
// @Accept   json
// @Param    body body request.ResendSettingsRequest true "webhook_secret to set or clear"
// @Success  200 {object} response.ResendUpdateResponse
// @Security Bearer
// @Router   /settings/resend [put]
func (h *Handlers) SettingsResendPut(w http.ResponseWriter, r *http.Request) {
	var raw map[string]json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		badRequest(w, "invalid body")
		return
	}
	var req request.ResendSettingsRequest
	for k, v := range raw {
		if k != "webhook_secret" {
			continue
		}
		if err := json.Unmarshal(v, &req.WebhookSecret); err != nil {
			badRequest(w, "webhook_secret must be a string or null")
			return
		}
		if req.WebhookSecret == nil {
			req.WebhookSecret = new(string)
		}
	}
	result, err := h.Services.Settings.Update(r.Context(), actorFrom(r), domain.ResendSettingsRequest(req))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapResendUpdateResponse(result))
}
