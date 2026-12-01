package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/dto/request"
)

// ResendKeyList godoc
// @Summary  List managed Resend API keys (all domains plus the default for a super admin; the caller's own domain for a domain admin — key material never returned). Pass domain_id to filter.
// @Tags     resend-keys
// @Produce  json
// @Param    domain_id query string false "restrict to one domain"
// @Success  200 {array} response.ResendAPIKeyRow
// @Security Bearer
// @Router   /resend-keys [get]
func (h *Handlers) ResendKeyList(w http.ResponseWriter, r *http.Request) {
	domainID, ok := optionalQueryUUID(w, r, "domain_id")
	if !ok {
		return
	}
	result, err := h.Services.ResendKeys.List(r.Context(), actorFrom(r), domainID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapRows(result, mapResendAPIKeyRow))
}

// ResendKeyPost godoc
// @Summary  Add a Resend API key
// @Tags     resend-keys
// @Accept   json
// @Produce  json
// @Param    body body request.ResendKeyCreateRequest true "label + key value; domain_id optional (null = account-wide)"
// @Success  201 {object} response.ResendAPIKeyRow
// @Security Bearer
// @Router   /resend-keys [post]
func (h *Handlers) ResendKeyPost(w http.ResponseWriter, r *http.Request) {
	var req request.ResendKeyCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid body")
		return
	}
	result, err := h.Services.ResendKeys.Create(r.Context(), actorFrom(r), domain.ResendKeyCreateRequest(req))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, mapOptional(result, mapResendAPIKeyRow))
}

// ResendKeyPut godoc
// @Summary  Update a Resend API key. Any field left out of the body keeps its current value; key_value additionally distinguishes "field absent" (unchanged) since it is never returned by GET/list.
// @Tags     resend-keys
// @Accept   json
// @Param    id path string true "key id"
// @Param    body body request.ResendKeyUpdateRequest true "fields to change"
// @Success  204
// @Security Bearer
// @Router   /resend-keys/{id} [put]
func (h *Handlers) ResendKeyPut(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	var raw map[string]json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		badRequest(w, "invalid body")
		return
	}
	var req request.ResendKeyUpdateRequest
	domainIDSet := false
	for k, v := range raw {
		switch k {
		case "label":
			if err := json.Unmarshal(v, &req.Label); err != nil {
				badRequest(w, "label must be a string")
				return
			}
		case "key_value":
			if err := json.Unmarshal(v, &req.KeyValue); err != nil {
				badRequest(w, "key_value must be a string or null")
				return
			}
		case "domain_id":
			domainIDSet = true
			if err := json.Unmarshal(v, &req.DomainID); err != nil {
				badRequest(w, "domain_id must be a string or null")
				return
			}
		case "status":
			if err := json.Unmarshal(v, &req.Status); err != nil {
				badRequest(w, "status must be a string")
				return
			}
		}
	}
	if err := h.Services.ResendKeys.Update(r.Context(), actorFrom(r), id, domain.ResendKeyUpdateRequest(req), domainIDSet); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ResendKeyDelete godoc
// @Summary  Delete a Resend API key
// @Tags     resend-keys
// @Param    id path string true "key id"
// @Success  204
// @Security Bearer
// @Router   /resend-keys/{id} [delete]
func (h *Handlers) ResendKeyDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	if err := h.Services.ResendKeys.Delete(r.Context(), actorFrom(r), id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ResendKeyRotatePost godoc
// @Summary  Rotate a Resend API key: demote this row to disabled and insert a fresh active row in the same slot with the new secret
// @Tags     resend-keys
// @Accept   json
// @Param    id path string true "key id to rotate"
// @Param    body body request.ResendKeyRotateRequest true "new key value"
// @Success  200 {object} response.ResendAPIKeyRow
// @Security Bearer
// @Router   /resend-keys/{id}/rotate [post]
func (h *Handlers) ResendKeyRotatePost(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	var req request.ResendKeyRotateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.KeyValue == "" {
		badRequest(w, "key_value is required")
		return
	}
	result, err := h.Services.ResendKeys.Rotate(r.Context(), actorFrom(r), id, domain.ResendKeyRotateRequest(req))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapOptional(result, mapResendAPIKeyRow))
}
