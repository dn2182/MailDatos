package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/dto/request"
)

// AliasList godoc
// @Summary  List aliases (optionally filtered by domain and/or owning mailbox)
// @Tags     aliases
// @Produce  json
// @Param    domain_id query string false "domain id filter"
// @Param    mailbox_id query string false "owning mailbox id filter"
// @Success  200 {array} response.AliasRow
// @Security Bearer
// @Router   /aliases [get]
func (h *Handlers) AliasList(w http.ResponseWriter, r *http.Request) {
	domainID, ok := optionalQueryUUID(w, r, "domain_id")
	if !ok {
		return
	}
	mailboxID, ok := optionalQueryUUID(w, r, "mailbox_id")
	if !ok {
		return
	}
	result, err := h.Services.Aliases.List(r.Context(), actorFrom(r), domainID, mailboxID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapRows(result, mapAliasRow))
}

// AliasCreate godoc
// @Summary  Create an alias (exactly one target: mailbox or external)
// @Tags     aliases
// @Accept   json
// @Produce  json
// @Param    body body request.AliasCreateRequest true "alias"
// @Success  201 {object} map[string]string
// @Security Bearer
// @Router   /aliases [post]
func (h *Handlers) AliasCreate(w http.ResponseWriter, r *http.Request) {
	var req request.AliasCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid body")
		return
	}
	result, err := h.Services.Aliases.Create(r.Context(), actorFrom(r), domain.AliasCreateRequest(req))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": result.String()})
}

// AliasDelete godoc
// @Summary  Delete an alias
// @Tags     aliases
// @Param    id path string true "alias id"
// @Success  204
// @Security Bearer
// @Router   /aliases/{id} [delete]
func (h *Handlers) AliasDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	if err := h.Services.Aliases.Delete(r.Context(), actorFrom(r), id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
