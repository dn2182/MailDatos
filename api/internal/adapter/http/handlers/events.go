package handlers

import (
	"net/http"
)

// EventList godoc
// @Summary  List recent webhook events (the inbound/delivery ledger)
// @Tags     events
// @Produce  json
// @Param    limit query int false "max rows (default 100)"
// @Success  200 {array} response.WebhookEventRow
// @Security Bearer
// @Router   /events [get]
func (h *Handlers) EventList(w http.ResponseWriter, r *http.Request) {
	limit := parseLimit(r, 100)

	result, err := h.Services.Events.List(r.Context(), limit)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapRows(result, mapWebhookEventRow))
}
