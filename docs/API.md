# MailDatos API contract

Base path: `/api/v1`. The generated OpenAPI UI at `/api/docs/index.html` is the authoritative field-level reference for the running binary.

Browser login creates an opaque server-side session and sets an `HttpOnly`, `SameSite=Strict` cookie. The response also retains the token field for non-browser API compatibility; the bundled browser panel deliberately ignores and never persists that field. API clients may send it as `Authorization: Bearer <token>`. All authenticated requests return 401 for a missing, expired, revoked, or inactive-account session.

Errors use `{"error":"message"}` with the usual 400, 401, 403, 404, 409, 422, 500, and 503 statuses. JSON request bodies are size-limited. Timestamps use RFC 3339.

## Public routes

| Method | Path | Purpose |
|---|---|---|
| GET | `/healthz` | Process/database health |
| POST | `/api/v1/auth/login` | Authenticate an account and set the session cookie |
| POST | `/webhooks/resend` | Svix-signed Resend events; not bearer-authenticated |
| GET | `/api/docs/*` | OpenAPI documentation |

Unsigned Resend webhooks are rejected with 503 unless the development-only `MD_ALLOW_UNSIGNED_WEBHOOKS=true` switch is explicitly set. Events are recorded idempotently. A completed duplicate returns 204; an unprocessed retry is processed again. Temporary processing or state-persistence errors return 503 so Resend retries them.

## Authenticated account route

| Method | Path | Purpose |
|---|---|---|
| POST | `/auth/logout` | Revoke the active session and expire its cookie |

## Super-admin routes

These require an admin account with `admin_domain_id = NULL`.

| Area | Routes |
|---|---|
| Dashboard | `GET /dashboard` |
| Domain lifecycle | `POST /domains`, `PATCH /domains/{id}`, `DELETE /domains/{id}` |
| Administrator management | `GET/POST /admins`, update/active/password/scope/role/delete actions under `/admins/{id}` |
| Security | bans, auth log, and audit log under `/security/*` |
| Events | `GET /events` |
| Resend integration | `GET/PUT /settings/resend` — the API key/webhook secret actually used for sending and inbound |
| Resend API keys | `GET/POST /resend-keys`, `PUT/DELETE /resend-keys/{id}` — labeled key inventory, optionally scoped to a domain |

The admin UI presents panel access on a user’s mailbox page, but the dedicated administrator endpoints remain the backend contract. API keys and webhook secrets are never returned; settings expose only configured/source metadata and the API key’s final four characters.

`PUT /settings/resend` persists supplied values before attempting live API-key validation and returns HTTP 200 with `saved`, optional `api_key_valid`, and optional `api_key_warning` fields. Validation is advisory: a transient provider/network error does not discard the saved key. Omitting a field leaves it unchanged; an empty string or `null` clears the panel override and reveals any `.env` fallback.

## Admin routes

Both super admins and domain admins can use these. Handler-level scope checks restrict a domain admin to the assigned real domain. Domain admins cannot list, inspect, or mutate any administrator account, including one whose mailbox belongs to the same domain.

| Area | Routes |
|---|---|
| Domains | list/get, transport, DKIM generation, DNS check/Resend registration, records, deactivate under `/domains` |
| DKIM keys | list/create/get/update/delete/rotate under `/dkim-keys` — a domain admin sees only their assigned domain's keys |
| Users and mailboxes | list/create/update/password/quota/limits/forward/active/autoreply/stats/delete under `/mailboxes` |
| Aliases | list/create/delete under `/aliases` |
| Groups | list/create/get/update/delete and member add/remove under `/groups` |
| Queue | list, per-recipient state, retry under `/queue` |
| Readiness | `GET /server/readiness` |
| Help | `GET /help` (`text/markdown`) |

## Delivery contracts

### SMTP submission

- Full email address plus password via AUTH PLAIN/LOGIN
- MAIL FROM must be an address the authenticated account may send as
- Accepted DATA is durably queued and copied to Sent
- Internal recipients are delivered in process; unknown addresses on hosted domains bounce locally and are never leaked to an external relay
- Resend jobs use stable content-based idempotency keys, escalating retry delays, and stale-claim recovery
- Direct jobs track each recipient separately and generate a local DSN for terminal failures

### Resend inbound

The `email.received` event contains metadata; MailDatos fetches raw MIME with the configured full-access API key, resolves aliases/groups/catch-all/forwards, inserts mailbox copies idempotently, and triggers auto-replies. A failed mailbox target or external forward is returned as a retryable webhook error instead of being silently acknowledged.

### Direct MX inbound

The optional listener on `MD_MX_ADDR` accepts only resolvable hosted recipients, applies connection abuse limits, stamps locally evaluated SPF/DKIM/DMARC results, and calls the same inbound delivery pipeline as Resend. Temporary delivery failures return SMTP 451 so the sender retries.

### IMAP

IMAP uses the configured `MD_IMAP_ADDR`, authenticates with the full mailbox address, and supports the folder/message operations advertised by the server’s capability response. Password attempts feed the shared ban engine. Production endpoints require a publicly trusted TLS configuration.

## Status semantics

- Domain transport: `resend` or `direct`
- Domain readiness: `pending`, `verified`, or `failed` per inbound/outbound status plus `dns_ok`
- Outbound message: `queued`, `sending`, `sent`, `delivered`, `failed`, or `bounced`
- Direct recipient: `pending`, `sent`, `deferred`, or `bounced`
- Webhook event: pending when unprocessed, processed on success, or error with its latest processing message

All application mutations continue to go through stored procedures with bound parameters. Database upgrades are performed by `maildatos db-migrate` using the schema, versioned migrations, and procedure definitions embedded in the binary.
