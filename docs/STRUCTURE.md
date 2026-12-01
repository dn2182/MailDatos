# Repository structure

## Top level

```text
MailDatos/
├── README.md                 product, install, and operations overview
├── LICENSE                   Apache License 2.0
├── get.sh                    one-line installer: downloads and verifies the latest release
├── api/                      Go module, embedded UI, and database source
├── www/                      React/Vite admin panel
├── docs/                     maintainer and operator guides
├── scripts/
│   ├── install.sh             Ubuntu/Debian native installer and reconfigure flow
│   ├── uninstall.sh           safe/purge uninstall front end
│   ├── make_deploy.sh         stable dist/maildatos directory builder
│   ├── make_release.sh        source-free Linux bundle builder
│   └── imap_smoke.py          external IMAP acceptance harness
└── dist/                     generated release artifacts (ignored)
```

## Database source and migration model

```text
api/SQL/
├── assets.go                  embeds schema, migrations, and procedures
├── assets_test.go             release-asset completeness guard
├── schema.sql                 current fresh-install schema (21 tables)
├── migrate_*.sql              ordered compatibility migrations
└── procs/                     PostgreSQL stored procedures
```

`api/internal/infrastructure/migrations` owns fresh bootstrap and upgrades. It takes a PostgreSQL advisory lock, records versions in `schema_migrations`, conditionally upgrades older layouts, and reapplies all current procedures. `maildatos db-migrate`, `make db-init`, and the production installer all use this same path.

The binary embeds the SQL assets so operators can upgrade directly from an installation bundle.

The data-access rule remains: application behavior calls `sp_*` functions through bound pgx parameters. Table-oriented SQL is confined to migration/bootstrap code and test setup/cleanup.

## Go module

```text
api/
├── cmd/maildatos/             CLI: serve, seed-admin, db-ping, db-migrate, version
└── internal/
    ├── domain/                mail and account entities, commands, errors, auth primitives
    ├── dto/request/           HTTP input contracts
    ├── dto/response/          HTTP output contracts
    ├── usecase/               repository ports and application workflows
    │   ├── panel/              admin services, access checks, audit and webhook processing
    │   ├── mail/               mailbox access, SMTP submission and protocol authentication
    │   ├── dns/                hosted-domain DNS reconciliation
    │   ├── delivery/           inbound resolution, forwarding and autoreplies
    │   ├── queue/              outbound delivery, retries and bounces
    │   ├── provider/           provider client contract
    │   ├── transport/          mail sender contract
    │   └── system/             bootstrap and maintenance
    ├── adapter/               HTTP, SMTP, IMAP, DNS, readiness, senders and job scheduling
    │   ├── http/               router, middleware, handlers, DTO mappers, Swagger, embedded UI
    │   └── repository/         PostgreSQL stored procedure calls and typed positional scans
    ├── infrastructure/        configuration, pool creation, migrations and certificate loading
    └── testsupport/           disposable database connections for integration tests
```

The CLI wires the listeners, services, provider clients, and PostgreSQL repository. Handlers decode the wire request and call a service. Services apply business rules through typed ports. The repository binds parameters to static stored procedure calls and scans the results into domain values. HTTP mappers own field names, nullability, and the public response shape. The queue and DNS pollers run each job sequentially.

## Admin frontend

```text
www/
├── package.json               pnpm scripts: dev, build, typecheck, preview
├── vite.config.ts             dev proxy and output to api/internal/adapter/http/webui/dist
└── src/
    ├── api/                   typed API clients; cookie-authenticated same-origin fetch
    ├── components/            layout, icons, shared states, and UI primitives
    ├── features/              auth, dashboard, domains, users, aliases, groups,
    │                         queue, events, security, settings, help
    ├── hooks/                 auth/theme/confirmation state
    └── lib/                   formatting, class merge, constants
```

The browser panel never persists the opaque session token. The backend sets an HttpOnly SameSite cookie; local storage contains only non-secret UI state such as the signed-in marker, admin scope display, theme, and webmail URL.

The installer’s default browser entry point is an nginx catch-all on port 80, with the Go HTTP listener rebound to loopback. The same vhost serves Roundcube at `/webmail/` when installed. Optional hostname vhosts add HTTPS without removing by-IP HTTP access; operator guides therefore treat TLS/firewall configuration as a production acceptance requirement.

## Maintainer commands

| Command | Purpose |
|---|---|
| `make -C api dev` | Run the API/listeners with local `.env` |
| `make -C api test` | Run the default Go tests |
| `make -C api lint` | Run vet and formatting checks |
| `make -C api db-init` | Run embedded migrations against `MD_DB_URL` |
| `make -C api db-procs` | Development-only direct procedure refresh |
| `make -C api swagger` | Regenerate committed OpenAPI output |
| `make -C api help-sync` | Copy the operator Resend guide into embedded Help |
| `make -C api build` | Build UI/help and the local single binary |
| `make deploy` | Replace `dist/maildatos/` with a source-free Ubuntu install directory |
| `ARCH=arm64 make deploy` | Build that stable directory for Linux/arm64 |
| `VERSION=vX.Y.Z scripts/make_release.sh` | Cross-build, source-scan, checksum, and package Linux/amd64 |
| `ARCH=arm64 VERSION=vX.Y.Z scripts/make_release.sh` | Build the Linux/arm64 bundle |

DB-backed acceptance tests use a disposable PostgreSQL database:

```bash
MD_DB_URL_TEST='<disposable-database-url>' \
  go test -tags dbsmoke -count=1 -p 1 ./...
```

Use a clean database for every run because several smoke tests intentionally exercise fixed identifiers and queue state.

## Change workflow

1. Update the SQL procedure and its Go wrapper together when a database contract changes.
2. Add an idempotent versioned migration for every installed-schema change; update `schema.sql` for fresh installs.
3. Re-run `make swagger` after handler annotations or response shapes change.
4. Re-run `make help-sync` after `docs/RESEND_SETUP.md` changes.
5. Validate Go tests/race/vet, tagged DB smoke tests, frontend typecheck/build, shellcheck, dependency audits, and `git diff --check`.
6. Refresh `THIRD_PARTY_NOTICES.txt` when changing linked Go modules, the Go runtime, Swagger UI, or bundled frontend dependencies.
7. Build a release bundle and inspect its file list/checksum before publishing it.

Use comments for non-obvious business rules, constraints, and decisions. Keep protocol references and tool directives that maintainers rely on.
