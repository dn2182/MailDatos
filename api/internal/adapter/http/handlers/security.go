package handlers

import (
	"encoding/json"
	"net/http"
	"net/netip"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/dto/request"
	"github.com/go-chi/chi/v5"
)

// BanList godoc
// @Summary  List IP bans
// @Tags     security
// @Produce  json
// @Param    active_only query bool false "only currently-active bans (default true)"
// @Success  200 {array} response.BanRow
// @Security Bearer
// @Router   /security/bans [get]
func (h *Handlers) BanList(w http.ResponseWriter, r *http.Request) {
	activeOnly := true
	if v := r.URL.Query().Get("active_only"); v == "false" {
		activeOnly = false
	}
	result, err := h.Services.Security.BanList(r.Context(), activeOnly)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapRows(result, mapBanRow))
}

// BanCreate godoc
// @Summary  Manually ban an IP (absent/0 duration = permanent)
// @Tags     security
// @Accept   json
// @Produce  json
// @Param    body body request.BanCreateRequest true "ban"
// @Success  201 {object} response.BanCreateResponse
// @Security Bearer
// @Router   /security/bans [post]
func (h *Handlers) BanCreate(w http.ResponseWriter, r *http.Request) {
	var req request.BanCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid body")
		return
	}
	result, err := h.Services.Security.BanCreate(r.Context(), actorFrom(r), domain.BanCreateRequest(req))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, mapBanCreateResponse(result))
}

// BanDelete godoc
// @Summary  Lift all active bans for an IP
// @Tags     security
// @Param    ip path string true "ip address"
// @Success  204
// @Security Bearer
// @Router   /security/bans/{ip} [delete]
func (h *Handlers) BanDelete(w http.ResponseWriter, r *http.Request) {
	ip := chi.URLParam(r, "ip")
	if _, err := netip.ParseAddr(ip); err != nil {
		badRequest(w, "invalid ip")
		return
	}
	if err := h.Services.Security.BanDelete(r.Context(), actorFrom(r), ip); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// AuthLog godoc
// @Summary  Recent authentication attempts
// @Tags     security
// @Produce  json
// @Param    ip    query string false "filter by IP"
// @Param    limit query int    false "max rows (default 100)"
// @Success  200 {array} response.AuthAttemptRow
// @Security Bearer
// @Router   /security/auth-log [get]
func (h *Handlers) AuthLog(w http.ResponseWriter, r *http.Request) {
	var ip *string
	if v := r.URL.Query().Get("ip"); v != "" {
		if _, err := netip.ParseAddr(v); err != nil {
			badRequest(w, "invalid ip")
			return
		}
		ip = &v
	}
	limit := parseLimit(r, 100)

	result, err := h.Services.Security.AuthLog(r.Context(), ip, limit)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapRows(result, mapAuthAttemptRow))
}

// AuditLog godoc
// @Summary  Recent admin mutations (audit trail)
// @Tags     security
// @Produce  json
// @Param    entity query string false "filter by entity (e.g. mailbox, domain, ip_ban)"
// @Param    limit  query int    false "max rows (default 100)"
// @Success  200 {array} response.AuditLogRow
// @Security Bearer
// @Router   /security/audit-log [get]
func (h *Handlers) AuditLog(w http.ResponseWriter, r *http.Request) {
	var entity *string
	if v := r.URL.Query().Get("entity"); v != "" {
		entity = &v
	}
	limit := parseLimit(r, 100)

	result, err := h.Services.Security.AuditLog(r.Context(), entity, limit)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapRows(result, mapAuditLogRow))
}
