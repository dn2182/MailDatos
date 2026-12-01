package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/dto/request"
)

// GroupList godoc
// @Summary  List mail groups (optionally filtered by domain)
// @Tags     groups
// @Produce  json
// @Param    domain_id query string false "domain id filter"
// @Success  200 {array} response.GroupRow
// @Security Bearer
// @Router   /groups [get]
func (h *Handlers) GroupList(w http.ResponseWriter, r *http.Request) {
	domainID, ok := optionalQueryUUID(w, r, "domain_id")
	if !ok {
		return
	}
	result, err := h.Services.Groups.List(r.Context(), actorFrom(r), domainID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapRows(result, mapGroupRow))
}

// GroupCreate godoc
// @Summary  Create a mail group (distribution list) on a registered domain
// @Tags     groups
// @Accept   json
// @Produce  json
// @Param    body body request.GroupCreateRequest true "group"
// @Success  201 {object} map[string]string
// @Security Bearer
// @Router   /groups [post]
func (h *Handlers) GroupCreate(w http.ResponseWriter, r *http.Request) {
	var req request.GroupCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid body")
		return
	}
	result, err := h.Services.Groups.Create(r.Context(), actorFrom(r), domain.GroupCreateRequest(req))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": result.String()})
}

// GroupGet godoc
// @Summary  Get a mail group with its members
// @Tags     groups
// @Produce  json
// @Param    id path string true "group id"
// @Success  200 {object} response.GroupDetailRow
// @Security Bearer
// @Router   /groups/{id} [get]
func (h *Handlers) GroupGet(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	result, err := h.Services.Groups.Get(r.Context(), actorFrom(r), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapOptional(result, mapGroupDetailRow))
}

// GroupUpdate godoc
// @Summary  Update a mail group's display name or active flag (null fields left unchanged)
// @Tags     groups
// @Accept   json
// @Param    id path string true "group id"
// @Param    body body request.GroupUpdateRequest true "update"
// @Success  204
// @Security Bearer
// @Router   /groups/{id} [patch]
func (h *Handlers) GroupUpdate(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	var req request.GroupUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid body")
		return
	}
	if err := h.Services.Groups.Update(r.Context(), actorFrom(r), id, domain.GroupUpdateRequest(req)); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GroupDelete godoc
// @Summary  Delete a mail group
// @Tags     groups
// @Param    id path string true "group id"
// @Success  204
// @Security Bearer
// @Router   /groups/{id} [delete]
func (h *Handlers) GroupDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	if err := h.Services.Groups.Delete(r.Context(), actorFrom(r), id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GroupMemberAdd godoc
// @Summary  Add a mailbox to a mail group (idempotent)
// @Tags     groups
// @Accept   json
// @Param    id path string true "group id"
// @Param    body body request.GroupMemberRequest true "member"
// @Success  204
// @Security Bearer
// @Router   /groups/{id}/members [post]
func (h *Handlers) GroupMemberAdd(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	var req request.GroupMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid body")
		return
	}
	if err := h.Services.Groups.MemberAdd(r.Context(), actorFrom(r), id, domain.GroupMemberRequest(req)); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GroupMemberRemove godoc
// @Summary  Remove a mailbox from a mail group
// @Tags     groups
// @Param    id path string true "group id"
// @Param    mailbox_id path string true "mailbox id"
// @Success  204
// @Security Bearer
// @Router   /groups/{id}/members/{mailbox_id} [delete]
func (h *Handlers) GroupMemberRemove(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	mailboxID, ok := urlID(w, r, "mailbox_id")
	if !ok {
		return
	}
	if err := h.Services.Groups.MemberRemove(r.Context(), actorFrom(r), id, mailboxID); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
