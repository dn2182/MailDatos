package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/dto/request"
	"github.com/google/uuid"
)

// DomainList godoc
// @Summary  List domains
// @Tags     domains
// @Produce  json
// @Success  200 {array} response.DomainRow
// @Security Bearer
// @Router   /domains [get]
func (h *Handlers) DomainList(w http.ResponseWriter, r *http.Request) {
	result, err := h.Services.Domains.List(r.Context(), actorFrom(r))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapRows(result, mapDomainRow))
}

// DomainCreate godoc
// @Summary  Create a domain (registers with Resend when a key is configured); optionally an alias of a real domain
// @Tags     domains
// @Accept   json
// @Produce  json
// @Param    body body request.DomainCreateRequest true "domain"
// @Success  201 {object} response.DomainDetail
// @Security Bearer
// @Router   /domains [post]
func (h *Handlers) DomainCreate(w http.ResponseWriter, r *http.Request) {
	var req request.DomainCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid body")
		return
	}
	result, err := h.Services.Domains.Create(r.Context(), actorFrom(r), domain.DomainCreateRequest(req))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, mapOptional(result, mapDomainDetail))
}

// DomainGet godoc
// @Summary  Get a domain with its DNS results
// @Tags     domains
// @Produce  json
// @Param    id path string true "domain id"
// @Success  200 {object} response.DomainDetail
// @Security Bearer
// @Router   /domains/{id} [get]
func (h *Handlers) DomainGet(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	result, err := h.Services.Domains.Get(r.Context(), actorFrom(r), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapOptional(result, mapDomainDetail))
}

// DomainSetTransport godoc
// @Summary  Switch a domain's outbound/inbound transport between resend and direct
// @Tags     domains
// @Accept   json
// @Param    id path string true "domain id"
// @Param    body body request.DomainTransportRequest true "transport"
// @Success  204
// @Security Bearer
// @Router   /domains/{id}/transport [patch]
func (h *Handlers) DomainSetTransport(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	var req request.DomainTransportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid body")
		return
	}
	if err := h.Services.Domains.SetTransport(r.Context(), actorFrom(r), id, domain.DomainTransportRequest(req)); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DomainDNSCheck godoc
// @Summary  Run a DNS sweep now and return the updated domain
// @Tags     domains
// @Produce  json
// @Param    id path string true "domain id"
// @Success  200 {object} response.DomainDetail
// @Security Bearer
// @Router   /domains/{id}/dns-check [post]
func (h *Handlers) DomainDNSCheck(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	result, err := h.Services.Domains.DNSCheck(r.Context(), actorFrom(r), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapOptional(result, mapDomainDetail))
}

// DomainRecords godoc
// @Summary  Required DNS records for the domain's transport mode (resend: Resend's records + our imap./smtp. A records; direct: MX/SPF/DKIM/DMARC + the same A records)
// @Tags     domains
// @Produce  json
// @Param    id path string true "domain id"
// @Success  200 {array} response.Record
// @Security Bearer
// @Router   /domains/{id}/records [get]
func (h *Handlers) DomainRecords(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	result, err := h.Services.Domains.Records(r.Context(), actorFrom(r), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapRows(result, mapRecord))
}

// DomainDelete godoc
// @Summary  Permanently delete a domain (refuses while it still has mailboxes, aliases, groups, or alias-domain children)
// @Tags     domains
// @Param    id path string true "domain id"
// @Success  204
// @Security Bearer
// @Router   /domains/{id} [delete]
func (h *Handlers) DomainDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	if err := h.Services.Domains.Delete(r.Context(), actorFrom(r), id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DomainDeactivate godoc
// @Summary  Deactivate a domain (soft off — mailboxes/aliases on it stop routing; use DELETE for permanent removal)
// @Tags     domains
// @Param    id path string true "domain id"
// @Success  204
// @Security Bearer
// @Router   /domains/{id}/deactivate [post]
func (h *Handlers) DomainDeactivate(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	if err := h.Services.Domains.Deactivate(r.Context(), actorFrom(r), id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DomainUpdate godoc
// @Summary  Edit domain settings (alias target, active flag). The name is immutable.
// @Tags     domains
// @Accept   json
// @Param    id path string true "domain id"
// @Param    body body request.DomainUpdateRequest true "settings (omit a field to leave it unchanged)"
// @Success  204
// @Security Bearer
// @Router   /domains/{id} [patch]
func (h *Handlers) DomainUpdate(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	var raw map[string]json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		badRequest(w, "invalid body")
		return
	}
	var req request.DomainUpdateRequest
	for k, v := range raw {
		switch k {
		case "alias_of":
			if string(v) != "null" {
				var u uuid.UUID
				if err := json.Unmarshal(v, &u); err != nil {
					badRequest(w, "alias_of must be a domain id or null")
					return
				}
				req.AliasOf = &u
			}
		case "is_active":
			var b bool
			if err := json.Unmarshal(v, &b); err != nil {
				badRequest(w, "is_active must be a boolean")
				return
			}
			req.IsActive = &b
		}
	}
	_, setAlias := raw["alias_of"]
	if err := h.Services.Domains.Update(r.Context(), actorFrom(r), id, domain.DomainUpdateRequest(req), setAlias); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
