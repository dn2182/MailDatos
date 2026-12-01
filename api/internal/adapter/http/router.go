package api

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "github.com/dn2182/MailDatos/api/internal/adapter/http/apidocs"
	"github.com/dn2182/MailDatos/api/internal/adapter/http/handlers"
	"github.com/dn2182/MailDatos/api/internal/adapter/http/middleware"
	"github.com/dn2182/MailDatos/api/internal/adapter/http/webui"
	"github.com/dn2182/MailDatos/api/internal/domain/auth"
	"github.com/dn2182/MailDatos/api/internal/usecase/panel"
)

func NewRouter(services *panel.Services, bans *auth.BanCache, webmailURL string) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.TrustedRealIP)
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.LimitRequestBody(6 << 20))
	r.Use(middleware.Logging)
	r.Use(chimw.Recoverer)

	h := &handlers.Handlers{Services: services}

	r.Get("/healthz", h.Health)

	// Convenience: /webmail on the panel's own port bounces to wherever
	// Roundcube actually lives. The nginx vhosts serve /webmail/ themselves,
	// so this only fires on direct :8080 access.
	if strings.HasPrefix(webmailURL, "http") {
		webmailRedirect := func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, webmailURL, http.StatusFound)
		}
		r.Get("/webmail", webmailRedirect)
		r.Get("/webmail/*", webmailRedirect)
	}

	// Resend delivery webhook — svix-signature verified, no bearer auth, so it
	// is registered outside the RequireAuth group.
	r.Post("/webhooks/resend", h.ResendWebhook)

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(middleware.BanGate(bans))

		r.Post("/auth/login", h.Login)

		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireAuth(services.Auth))

			r.Post("/auth/logout", h.Logout)
		})

		// Super-admin-only surface: admin management, global security and
		// event logs, the all-domains dashboard, and domain lifecycle
		// (create/delete/alias). Domain admins 403 here.
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireSuperAdmin(services.Auth))

			r.Get("/dashboard", h.Dashboard)

			r.Post("/domains", h.DomainCreate)
			r.Patch("/domains/{id}", h.DomainUpdate)
			r.Delete("/domains/{id}", h.DomainDelete)

			r.Get("/admins", h.AdminList)
			r.Post("/admins", h.AdminCreate)
			r.Patch("/admins/{id}", h.AdminUpdate)
			r.Patch("/admins/{id}/active", h.AdminSetActive)
			r.Patch("/admins/{id}/password", h.AdminSetPassword)
			r.Patch("/admins/{id}/scope", h.AdminSetScope)
			r.Patch("/admins/{id}/role", h.AdminSetRole)
			r.Delete("/admins/{id}", h.AdminDelete)

			r.Get("/security/bans", h.BanList)
			r.Post("/security/bans", h.BanCreate)
			r.Delete("/security/bans/{ip}", h.BanDelete)
			r.Get("/security/auth-log", h.AuthLog)
			r.Get("/security/audit-log", h.AuditLog)

			r.Get("/events", h.EventList)

			r.Get("/settings/resend", h.SettingsResendGet)
			r.Put("/settings/resend", h.SettingsResendPut)
		})

		// Admin surface (super OR domain admin) — handlers restrict domain
		// admins to their own domain's data.
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireAdmin(services.Auth))

			r.Get("/domains", h.DomainList)
			r.Get("/domains/{id}", h.DomainGet)
			r.Patch("/domains/{id}/transport", h.DomainSetTransport)
			r.Post("/domains/{id}/dkim", h.DomainDKIMGenerate)

			r.Get("/dkim-keys", h.DKIMKeyList)
			r.Post("/dkim-keys", h.DKIMKeyPost)
			r.Get("/dkim-keys/{id}", h.DKIMKeyGet)
			r.Put("/dkim-keys/{id}", h.DKIMKeyPut)
			r.Delete("/dkim-keys/{id}", h.DKIMKeyDelete)
			r.Post("/dkim-keys/{id}/rotate", h.DKIMKeyRotatePost)

			// Default-row (domain_id NULL) create/update/delete stays
			// super-admin-only, enforced in the handlers via inScope, not here.
			r.Get("/resend-keys", h.ResendKeyList)
			r.Post("/resend-keys", h.ResendKeyPost)
			r.Put("/resend-keys/{id}", h.ResendKeyPut)
			r.Delete("/resend-keys/{id}", h.ResendKeyDelete)
			r.Post("/resend-keys/{id}/rotate", h.ResendKeyRotatePost)

			r.Post("/domains/{id}/dns-check", h.DomainDNSCheck)
			r.Get("/domains/{id}/records", h.DomainRecords)
			r.Post("/domains/{id}/deactivate", h.DomainDeactivate)

			r.Get("/mailboxes", h.MailboxList)
			r.Post("/mailboxes", h.MailboxCreate)
			r.Patch("/mailboxes/{id}", h.MailboxUpdate)
			r.Patch("/mailboxes/{id}/password", h.MailboxSetPassword)
			r.Patch("/mailboxes/{id}/quota", h.MailboxSetQuota)
			r.Patch("/mailboxes/{id}/limits", h.MailboxSetLimits)
			r.Patch("/mailboxes/{id}/forward", h.MailboxSetForward)
			r.Patch("/mailboxes/{id}/active", h.MailboxSetActive)
			r.Get("/mailboxes/{id}/autoreply", h.MailboxAutoreplyGet)
			r.Put("/mailboxes/{id}/autoreply", h.MailboxAutoreplyPut)
			r.Get("/mailboxes/{id}/stats", h.MailboxStats)
			r.Delete("/mailboxes/{id}", h.MailboxDelete)

			r.Get("/aliases", h.AliasList)
			r.Post("/aliases", h.AliasCreate)
			r.Delete("/aliases/{id}", h.AliasDelete)

			r.Get("/groups", h.GroupList)
			r.Post("/groups", h.GroupCreate)
			r.Get("/groups/{id}", h.GroupGet)
			r.Patch("/groups/{id}", h.GroupUpdate)
			r.Delete("/groups/{id}", h.GroupDelete)
			r.Post("/groups/{id}/members", h.GroupMemberAdd)
			r.Delete("/groups/{id}/members/{mailbox_id}", h.GroupMemberRemove)

			r.Get("/queue", h.QueueList)
			r.Get("/queue/{id}/recipients", h.QueueRecipients)
			r.Post("/queue/{id}/retry", h.QueueRetry)

			r.Get("/server/readiness", h.ServerReadiness)

			r.Get("/help", h.Help)
		})
	})

	// Swagger UI. RequireAuth checks a Bearer header, which a plain browser
	// navigation to this URL never carries — gating the page behind it would
	// make the docs unreachable, not "admin-authed". BanGate still applies;
	// the spec itself has no secrets (route shapes only, no data).
	r.Group(func(r chi.Router) {
		r.Use(middleware.BanGate(bans))
		r.Get("/api/docs/*", httpSwagger.Handler(httpSwagger.URL("/api/docs/doc.json")))
	})

	r.NotFound(webui.Serve)
	return r
}
