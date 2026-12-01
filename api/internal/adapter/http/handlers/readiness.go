package handlers

import (
	"net/http"
)

// ServerReadiness godoc
// @Summary  Direct-transport operational prerequisites (port-25 egress, PTR, HELO identity, MX listener, DNSBL courtesy check)
// @Tags     server
// @Produce  json
// @Success  200 {object} response.ReadinessReport
// @Security Bearer
// @Router   /server/readiness [get]
func (h *Handlers) ServerReadiness(w http.ResponseWriter, r *http.Request) {
	report := h.Services.Readiness(r.Context())
	writeJSON(w, http.StatusOK, mapReadiness(report))
}
