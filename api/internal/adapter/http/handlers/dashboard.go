package handlers

import "net/http"

// Dashboard godoc
// @Summary  Aggregate counters for the admin dashboard
// @Tags     dashboard
// @Produce  json
// @Success  200 {object} response.DashboardStats
// @Security Bearer
// @Router   /dashboard [get]
func (h *Handlers) Dashboard(w http.ResponseWriter, r *http.Request) {
	result, err := h.Services.Dashboard.Stats(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapOptional(result, mapDashboardStats))
}
