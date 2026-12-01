package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/dto/request"
	"github.com/google/uuid"
)

// DomainDKIMGenerate godoc
// @Summary  Generate (or rotate) a domain's DKIM signing key; returns the DNS TXT record to publish
// @Tags     domains
// @Produce  json
// @Param    id path string true "domain id"
// @Success  200 {object} response.Record
// @Security Bearer
// @Router   /domains/{id}/dkim [post]
func (h *Handlers) DomainDKIMGenerate(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	result, err := h.Services.DKIM.Generate(r.Context(), actorFrom(r), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapRecord(result))
}

// DKIMKeyList godoc
// @Summary  List DKIM signing keys (all domains for a super admin; the caller's own domain for a domain admin). Pass domain_id to filter.
// @Tags     dkim
// @Produce  json
// @Param    domain_id query string false "restrict to one domain"
// @Success  200 {array} response.DKIMKeyListRow
// @Security Bearer
// @Router   /dkim-keys [get]
func (h *Handlers) DKIMKeyList(w http.ResponseWriter, r *http.Request) {
	domainID, ok := optionalQueryUUID(w, r, "domain_id")
	if !ok {
		return
	}
	result, err := h.Services.DKIM.List(r.Context(), actorFrom(r), domainID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapRows(result, mapDKIMKeyListRow))
}

// DKIMKeyPost godoc
// @Summary  Generate (or rotate) a domain's DKIM signing key — same behaviour as POST /domains/{id}/dkim
// @Tags     dkim
// @Accept   json
// @Produce  json
// @Param    body body request.DkimKeyCreateRequest true "domain to generate a key for"
// @Success  200 {object} response.Record
// @Security Bearer
// @Router   /dkim-keys [post]
func (h *Handlers) DKIMKeyPost(w http.ResponseWriter, r *http.Request) {
	var req request.DkimKeyCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.DomainID == uuid.Nil {
		badRequest(w, "domain_id is required")
		return
	}
	result, err := h.Services.DKIM.Generate(r.Context(), actorFrom(r), req.DomainID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapRecord(result))
}

// DKIMKeyGet godoc
// @Summary  Get a single DKIM key (no private material)
// @Tags     dkim
// @Produce  json
// @Param    id path string true "key id"
// @Success  200 {object} response.DKIMKeyListRow
// @Security Bearer
// @Router   /dkim-keys/{id} [get]
func (h *Handlers) DKIMKeyGet(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	result, err := h.Services.DKIM.Get(r.Context(), actorFrom(r), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapOptional(result, mapDKIMKeyListRow))
}

// DKIMKeyPut godoc
// @Summary  Change a DKIM key's status (active/inactive/revoked) — key material is immutable via the panel; use rotate to replace it
// @Tags     dkim
// @Accept   json
// @Param    id path string true "key id"
// @Param    body body request.DkimKeyUpdateRequest true "status to set"
// @Success  204
// @Security Bearer
// @Router   /dkim-keys/{id} [put]
func (h *Handlers) DKIMKeyPut(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	var req request.DkimKeyUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Status == "" {
		badRequest(w, "status is required")
		return
	}
	if err := h.Services.DKIM.Update(r.Context(), actorFrom(r), id, domain.DkimKeyUpdateRequest(req)); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DKIMKeyDelete godoc
// @Summary  Delete a DKIM key
// @Tags     dkim
// @Param    id path string true "key id"
// @Success  204
// @Security Bearer
// @Router   /dkim-keys/{id} [delete]
func (h *Handlers) DKIMKeyDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	if err := h.Services.DKIM.Delete(r.Context(), actorFrom(r), id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DKIMKeyRotatePost godoc
// @Summary  Rotate a DKIM key: generate a fresh key pair for the same domain+selector, deactivating this one
// @Tags     dkim
// @Produce  json
// @Param    id path string true "key id to rotate"
// @Success  200 {object} response.Record
// @Security Bearer
// @Router   /dkim-keys/{id}/rotate [post]
func (h *Handlers) DKIMKeyRotatePost(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	result, err := h.Services.DKIM.Rotate(r.Context(), actorFrom(r), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapRecord(result))
}
