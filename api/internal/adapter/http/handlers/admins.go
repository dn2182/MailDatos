package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/dto/request"
)

// AdminList godoc
// @Summary  List admin accounts (a filtered view of the accounts table)
// @Tags     admins
// @Produce  json
// @Success  200 {array} response.AccountRow
// @Security Bearer
// @Router   /admins [get]
func (h *Handlers) AdminList(w http.ResponseWriter, r *http.Request) {
	result, err := h.Services.Admins.List(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapRows(result, mapAccountRow))
}

// AdminCreate godoc
// @Summary  Create an admin account (dormant until its domain is hosted)
// @Tags     admins
// @Accept   json
// @Produce  json
// @Param    body body request.AdminCreateRequest true "admin"
// @Success  201 {object} map[string]string
// @Security Bearer
// @Router   /admins [post]
func (h *Handlers) AdminCreate(w http.ResponseWriter, r *http.Request) {
	var req request.AdminCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	result, err := h.Services.Admins.Create(r.Context(), actorFrom(r), domain.AdminCreateRequest(req))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": result.String()})
}

// AdminSetActive godoc
// @Summary  Activate or deactivate an admin account
// @Tags     admins
// @Accept   json
// @Param    id path string true "admin id"
// @Param    body body request.ActiveRequest true "active flag"
// @Success  204
// @Security Bearer
// @Router   /admins/{id}/active [patch]
func (h *Handlers) AdminSetActive(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	var req request.ActiveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid body")
		return
	}
	if err := h.Services.Admins.SetActive(r.Context(), actorFrom(r), id, domain.ActiveRequest(req)); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// AdminUpdate godoc
// @Summary  Update an admin's display name
// @Tags     admins
// @Accept   json
// @Param    id path string true "admin id"
// @Param    body body request.AdminUpdateRequest true "display name"
// @Success  204
// @Security Bearer
// @Router   /admins/{id} [patch]
func (h *Handlers) AdminUpdate(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	var req request.AdminUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid body")
		return
	}
	if err := h.Services.Admins.Update(r.Context(), actorFrom(r), id, domain.AdminUpdateRequest(req)); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// AdminSetPassword godoc
// @Summary  Change an admin's password
// @Tags     admins
// @Accept   json
// @Param    id path string true "admin id"
// @Param    body body request.PasswordRequest true "password"
// @Success  204
// @Security Bearer
// @Router   /admins/{id}/password [patch]
func (h *Handlers) AdminSetPassword(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	var req request.PasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid body")
		return
	}
	if err := h.Services.Admins.SetPassword(r.Context(), actorFrom(r), id, domain.PasswordRequest(req)); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// AdminDelete godoc
// @Summary  Permanently delete an admin account
// @Tags     admins
// @Param    id path string true "admin id"
// @Success  204
// @Security Bearer
// @Router   /admins/{id} [delete]
func (h *Handlers) AdminDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	if err := h.Services.Admins.Delete(r.Context(), actorFrom(r), id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// AdminSetRole godoc
// @Summary  Promote a mailbox user to admin, or demote an admin to a regular user (mailbox preserved)
// @Tags     admins
// @Accept   json
// @Param    id path string true "account id"
// @Param    body body request.AdminRoleRequest true "role"
// @Success  204
// @Security Bearer
// @Router   /admins/{id}/role [patch]
func (h *Handlers) AdminSetRole(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	var req request.AdminRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid body")
		return
	}
	if err := h.Services.Admins.SetRole(r.Context(), actorFrom(r), id, domain.AdminRoleRequest(req)); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// AdminSetScope godoc
// @Summary  Change an admin's scope (null = super admin, set = domain admin)
// @Tags     admins
// @Accept   json
// @Param    id path string true "admin id"
// @Param    body body request.AdminScopeRequest true "scope"
// @Success  204
// @Security Bearer
// @Router   /admins/{id}/scope [patch]
func (h *Handlers) AdminSetScope(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	var req request.AdminScopeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid body")
		return
	}
	if err := h.Services.Admins.SetScope(r.Context(), actorFrom(r), id, domain.AdminScopeRequest(req)); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
