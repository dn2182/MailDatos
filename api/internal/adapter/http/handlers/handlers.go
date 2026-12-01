package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/dn2182/MailDatos/api/internal/adapter/http/middleware"
	"github.com/dn2182/MailDatos/api/internal/domain"
	"github.com/dn2182/MailDatos/api/internal/domain/auth"
	"github.com/dn2182/MailDatos/api/internal/usecase/panel"
)

type Handlers struct{ Services *panel.Services }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("encoding response", "err", err)
	}
}

func writeErr(w http.ResponseWriter, err error) {
	var invalid domain.InvalidInput
	var conflict domain.Conflict
	var unavailable domain.Unavailable
	switch {
	case errors.Is(err, domain.ErrCredentials):
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
	case errors.As(err, &unavailable):
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
	case errors.Is(err, domain.ErrForbidden):
		writeJSON(w, http.StatusForbidden, map[string]string{"error": err.Error()})
	case errors.As(err, &invalid):
		badRequest(w, invalid.Error())
	case errors.As(err, &conflict):
		writeJSON(w, http.StatusConflict, map[string]string{"error": conflict.Error()})
	case errors.Is(err, domain.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
	case errors.Is(err, domain.ErrDomainNotFound), errors.Is(err, domain.ErrGroupNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, domain.ErrDuplicate):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "already exists"})
	case errors.Is(err, domain.ErrAddressConflict),
		errors.Is(err, domain.ErrDomainHasDependents),
		errors.Is(err, domain.ErrDomainHasAliasChildren),
		errors.Is(err, domain.ErrNoDKIMKey),
		errors.Is(err, domain.ErrLastActiveAdmin):
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
	case errors.Is(err, domain.ErrInvalidTransport),
		errors.Is(err, domain.ErrInvalidDKIMKey),
		errors.Is(err, domain.ErrInvalidResendKey):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, domain.ErrQuotaExceeded),
		errors.Is(err, domain.ErrSendLimitExceeded),
		errors.Is(err, domain.ErrRecvLimitExceeded),
		errors.Is(err, domain.ErrMessageTooLarge),
		errors.Is(err, domain.ErrAliasChainNotAllowed),
		errors.Is(err, domain.ErrDomainIsAlias),
		errors.Is(err, domain.ErrDomainNotHosted),
		errors.Is(err, domain.ErrAdminScopeInvalid):
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
	default:
		slog.Error("internal error", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
	}
}

func badRequest(w http.ResponseWriter, msg string) {
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": msg})
}

// remoteIP strips the port from r.RemoteAddr (the trusted-proxy middleware has
// already resolved an installer-managed loopback proxy), falling back to the
// raw value if unparseable.
func remoteIP(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

func actorFrom(r *http.Request) auth.Claims { return *middleware.ClaimsFrom(r.Context()) }

// urlID parses a UUID path parameter, writing a 400 and returning ok=false on
// failure.
func urlID(w http.ResponseWriter, r *http.Request, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, name))
	if err != nil {
		badRequest(w, "invalid id")
		return uuid.Nil, false
	}
	return id, true
}

// optionalQueryUUID parses an optional UUID query parameter, writing a 400
// and returning ok=false on a malformed (non-empty) value.
func optionalQueryUUID(w http.ResponseWriter, r *http.Request, name string) (*uuid.UUID, bool) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return nil, true
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		badRequest(w, "invalid "+name)
		return nil, false
	}
	return &id, true
}

func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	if err := h.Services.Health(r.Context()); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "db unreachable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
