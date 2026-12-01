package middleware

import (
	"context"
	"errors"
	"github.com/dn2182/MailDatos/api/internal/domain"
	"net/http"
	"strings"

	"github.com/dn2182/MailDatos/api/internal/domain/auth"
)

type ctxKey string

const ClaimsKey ctxKey = "claims"

// RequireAuth validates the opaque bearer token against sp_session_validate and
// attaches the resolved account identity to the request context. Any active
// account passes — admin-only routes additionally need RequireAdmin.
func RequireAuth(sessions SessionValidator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := SessionToken(r)
			if token == "" {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			claims, err := sessions.Validate(r.Context(), token)
			if err != nil {
				if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrCredentials) {
					http.Error(w, "unauthorized", http.StatusUnauthorized)
				} else {
					http.Error(w, "session validation unavailable", http.StatusServiceUnavailable)
				}
				return
			}
			next.ServeHTTP(w, r.WithContext(
				context.WithValue(r.Context(), ClaimsKey, claims)))
		})
	}
}

// RequireAdmin is RequireAuth plus an is_admin gate: everything under the
// panel's admin surface. A non-admin session 403s here instead of proceeding.
func RequireAdmin(sessions SessionValidator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return RequireAuth(sessions)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := ClaimsFrom(r.Context())
			if claims == nil || !claims.IsAdmin {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		}))
	}
}

// RequireSuperAdmin gates routes to super admins (admin with no domain
// scope): admin management, security, events, dashboard, and domain
// lifecycle. A domain admin 403s here.
func RequireSuperAdmin(sessions SessionValidator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return RequireAdmin(sessions)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := ClaimsFrom(r.Context())
			if claims == nil || claims.AdminDomainID != nil {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		}))
	}
}

func ClaimsFrom(ctx context.Context) *auth.Claims {
	claims, _ := ctx.Value(ClaimsKey).(*auth.Claims)
	return claims
}

type SessionValidator interface {
	Validate(context.Context, string) (*auth.Claims, error)
}

func SessionToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	token, ok := strings.CutPrefix(header, "Bearer ")
	if !ok || token == "" {
		token = ""
		if cookie, err := r.Cookie(auth.SessionCookieName); err == nil {
			token = cookie.Value
		}
	}
	return token
}
