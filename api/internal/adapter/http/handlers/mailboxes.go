package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/dto/request"
)

// MailboxList godoc
// @Summary  List all accounts (optionally filtered by domain) — including dormant panel-only admins, which have no mailbox until their domain is hosted
// @Tags     mailboxes
// @Produce  json
// @Param    domain_id query string false "domain id filter"
// @Success  200 {array} response.AccountRow
// @Security Bearer
// @Router   /mailboxes [get]
func (h *Handlers) MailboxList(w http.ResponseWriter, r *http.Request) {
	domainID, ok := optionalQueryUUID(w, r, "domain_id")
	if !ok {
		return
	}
	result, err := h.Services.Mailboxes.List(r.Context(), actorFrom(r), domainID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapRows(result, mapAccountRow))
}

// MailboxCreate godoc
// @Summary  Create a mailbox, optionally with initial aliases (atomic — any address conflict rolls back the whole create)
// @Tags     mailboxes
// @Accept   json
// @Produce  json
// @Param    body body request.MailboxCreateRequest true "mailbox"
// @Success  201 {object} map[string]string
// @Security Bearer
// @Router   /mailboxes [post]
func (h *Handlers) MailboxCreate(w http.ResponseWriter, r *http.Request) {
	var req request.MailboxCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid body")
		return
	}
	result, err := h.Services.Mailboxes.Create(r.Context(), actorFrom(r), mailboxCommand(req))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": result.String()})
}

// MailboxUpdate godoc
// @Summary  Update a mailbox's display name
// @Tags     mailboxes
// @Accept   json
// @Param    id path string true "mailbox id"
// @Param    body body request.MailboxUpdateRequest true "display name"
// @Success  204
// @Security Bearer
// @Router   /mailboxes/{id} [patch]
func (h *Handlers) MailboxUpdate(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	var req request.MailboxUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid body")
		return
	}
	if err := h.Services.Mailboxes.Update(r.Context(), actorFrom(r), id, domain.MailboxUpdateRequest(req)); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// MailboxSetPassword godoc
// @Summary  Change a mailbox password
// @Tags     mailboxes
// @Accept   json
// @Param    id path string true "mailbox id"
// @Param    body body request.PasswordRequest true "password"
// @Success  204
// @Security Bearer
// @Router   /mailboxes/{id}/password [patch]
func (h *Handlers) MailboxSetPassword(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	var req request.PasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid body")
		return
	}
	if err := h.Services.Mailboxes.SetPassword(r.Context(), actorFrom(r), id, domain.PasswordRequest(req)); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// MailboxSetQuota godoc
// @Summary  Set a mailbox storage quota (GB, 0 = unlimited)
// @Tags     mailboxes
// @Accept   json
// @Param    id path string true "mailbox id"
// @Param    body body request.QuotaRequest true "quota"
// @Success  204
// @Security Bearer
// @Router   /mailboxes/{id}/quota [patch]
func (h *Handlers) MailboxSetQuota(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	var req request.QuotaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid body")
		return
	}
	if err := h.Services.Mailboxes.SetQuota(r.Context(), actorFrom(r), id, domain.QuotaRequest(req)); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// MailboxSetLimits godoc
// @Summary  Set mailbox send/receive/size limits (null = unchanged, 0 = unlimited)
// @Tags     mailboxes
// @Accept   json
// @Param    id path string true "mailbox id"
// @Param    body body request.LimitsRequest true "limits"
// @Success  204
// @Security Bearer
// @Router   /mailboxes/{id}/limits [patch]
func (h *Handlers) MailboxSetLimits(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	var req request.LimitsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid body")
		return
	}
	if err := h.Services.Mailboxes.SetLimits(r.Context(), actorFrom(r), id, domain.LimitsRequest(req)); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// MailboxSetForward godoc
// @Summary  Set mailbox forwarding (empty forward_to clears it)
// @Tags     mailboxes
// @Accept   json
// @Param    id path string true "mailbox id"
// @Param    body body request.ForwardRequest true "forwarding"
// @Success  204
// @Security Bearer
// @Router   /mailboxes/{id}/forward [patch]
func (h *Handlers) MailboxSetForward(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	var req request.ForwardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid body")
		return
	}
	if err := h.Services.Mailboxes.SetForward(r.Context(), actorFrom(r), id, domain.ForwardRequest(req)); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// MailboxSetActive godoc
// @Summary  Activate or deactivate a mailbox
// @Tags     mailboxes
// @Accept   json
// @Param    id path string true "mailbox id"
// @Param    body body request.ActiveRequest true "active flag"
// @Success  204
// @Security Bearer
// @Router   /mailboxes/{id}/active [patch]
func (h *Handlers) MailboxSetActive(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	var req request.ActiveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid body")
		return
	}
	if err := h.Services.Mailboxes.SetActive(r.Context(), actorFrom(r), id, domain.ActiveRequest(req)); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// MailboxDelete godoc
// @Summary  Permanently delete a mailbox and its stored mail
// @Tags     mailboxes
// @Param    id path string true "mailbox id"
// @Success  204
// @Security Bearer
// @Router   /mailboxes/{id} [delete]
func (h *Handlers) MailboxDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	if err := h.Services.Mailboxes.Delete(r.Context(), actorFrom(r), id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// MailboxAutoreplyGet godoc
// @Summary  Get a mailbox autoreply
// @Tags     mailboxes
// @Produce  json
// @Param    id path string true "mailbox id"
// @Success  200 {object} response.AutoreplyRow
// @Security Bearer
// @Router   /mailboxes/{id}/autoreply [get]
func (h *Handlers) MailboxAutoreplyGet(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	result, err := h.Services.Mailboxes.AutoreplyGet(r.Context(), actorFrom(r), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapOptional(result, mapAutoreplyRow))
}

// MailboxAutoreplyPut godoc
// @Summary  Set a mailbox autoreply
// @Tags     mailboxes
// @Accept   json
// @Param    id path string true "mailbox id"
// @Param    body body request.AutoreplyBody true "autoreply"
// @Success  204
// @Security Bearer
// @Router   /mailboxes/{id}/autoreply [put]
func (h *Handlers) MailboxAutoreplyPut(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	var req request.AutoreplyBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid body")
		return
	}
	if err := h.Services.Mailboxes.AutoreplyPut(r.Context(), actorFrom(r), id, domain.AutoreplyBody(req)); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// MailboxStats godoc
// @Summary  Daily send/received counts for a mailbox
// @Tags     mailboxes
// @Produce  json
// @Param    id path string true "mailbox id"
// @Param    days query int false "window in days (default 30)"
// @Success  200 {array} response.AccountStatRow
// @Security Bearer
// @Router   /mailboxes/{id}/stats [get]
func (h *Handlers) MailboxStats(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	days := 30
	if raw := r.URL.Query().Get("days"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			badRequest(w, "invalid days")
			return
		}
		days = n
	}
	result, err := h.Services.Mailboxes.Stats(r.Context(), actorFrom(r), id, days)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapRows(result, mapAccountStatRow))
}
