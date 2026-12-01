package handlers

import (
	"errors"
	"io"
	"net/http"
)

// maxWebhookBody caps the accepted webhook payload size.
const maxWebhookBody = 5 << 20 // 5 MB

// ResendWebhook godoc
// @Summary  Resend event webhook (svix-signed; no bearer auth)
// @Description Returns 204 after successful idempotent processing. Temporary
// @Description processing failures return 503 so Resend retries the event.
// @Tags     webhooks
// @Accept   json
// @Param    svix-id header string false "svix message id"
// @Param    svix-timestamp header string false "svix timestamp"
// @Param    svix-signature header string false "svix signature"
// @Success  204
// @Failure  400 {object} map[string]string "unreadable body, unparseable event, or bad signature"
// @Failure  413 {object} map[string]string "payload exceeds 5 MiB"
// @Failure  503 {object} map[string]string "webhook secret missing or processing failed"
// @Router   /webhooks/resend [post]
func (h *Handlers) ResendWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxWebhookBody))
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "webhook body too large"})
			return
		}
		badRequest(w, "cannot read body")
		return
	}

	svixID := r.Header.Get("svix-id")
	svixTS := r.Header.Get("svix-timestamp")
	svixSig := r.Header.Get("svix-signature")

	if err := h.Services.Webhook.Receive(r.Context(), body, svixID, svixTS, svixSig); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
