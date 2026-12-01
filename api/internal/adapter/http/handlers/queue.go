package handlers

import (
	"net/http"
	"strconv"
)

// QueueList godoc
// @Summary  List outbound queue messages
// @Tags     queue
// @Produce  json
// @Param    status query string false "filter by status (queued/sending/sent/delivered/failed/bounced)"
// @Param    limit  query int    false "max rows (default 100)"
// @Success  200 {array} response.OutboundRow
// @Security Bearer
// @Router   /queue [get]
func (h *Handlers) QueueList(w http.ResponseWriter, r *http.Request) {
	var status *string
	if s := r.URL.Query().Get("status"); s != "" {
		status = &s
	}
	limit := parseLimit(r, 100)

	result, err := h.Services.Queue.List(r.Context(), actorFrom(r), status, limit)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapRows(result, mapOutboundRow))
}

// QueueRecipients godoc
// @Summary  Per-recipient delivery state for a direct-transport message
// @Tags     queue
// @Produce  json
// @Param    id path string true "message id"
// @Success  200 {array} response.OutboundRcptRow
// @Security Bearer
// @Router   /queue/{id}/recipients [get]
func (h *Handlers) QueueRecipients(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	result, err := h.Services.Queue.Recipients(r.Context(), actorFrom(r), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapRows(result, mapOutboundRcptRow))
}

// QueueRetry godoc
// @Summary  Re-queue a failed/bounced message
// @Tags     queue
// @Param    id path string true "message id"
// @Success  204
// @Failure  409 {object} map[string]string
// @Security Bearer
// @Router   /queue/{id}/retry [post]
func (h *Handlers) QueueRetry(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	if err := h.Services.Queue.Retry(r.Context(), actorFrom(r), id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseLimit(r *http.Request, def int) int {
	limit := def
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	if limit > 1000 {
		limit = 1000
	}
	return limit
}
