package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/dn2182/MailDatos/api/internal/adapter/http/middleware"
	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/domain/auth"
	"github.com/dn2182/MailDatos/api/internal/dto/request"
	"github.com/dn2182/MailDatos/api/internal/usecase/panel"
)

// Login godoc
// @Summary  Account login (panel and, once built, portal share this endpoint)
// @Tags     auth
// @Accept   json
// @Produce  json
// @Param    body body request.LoginRequest true "credentials"
// @Success  200 {object} response.LoginResponse
// @Failure  401 {object} map[string]string
// @Router   /auth/login [post]
func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var req request.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}

	result, err := h.Services.Auth.Login(r.Context(), remoteIP(r), domain.LoginRequest(req))
	if err != nil {
		writeErr(w, err)
		return
	}
	secureCookie := r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    result.Token,
		Path:     "/",
		MaxAge:   int(panel.SessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   secureCookie,
		SameSite: http.SameSiteStrictMode,
	})
	writeJSON(w, http.StatusOK, mapLoginResponse(result))
}

// Logout godoc
// @Summary  Admin logout (revokes the current session)
// @Tags     auth
// @Success  204
// @Security Bearer
// @Router   /auth/logout [post]
func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	token := middleware.SessionToken(r)
	if err := h.Services.Auth.Logout(r.Context(), token); err != nil {
		writeErr(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: auth.SessionCookieName, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https"),
		SameSite: http.SameSiteStrictMode,
	})
	w.WriteHeader(http.StatusNoContent)
}
