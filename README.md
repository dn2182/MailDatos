# MailDatos

**English** | [Español](README.es.md)

**A complete mail server built around the [Resend](https://resend.com) API.**

Resend is very good at the hard part of email: getting messages delivered and accepting them from the rest of the internet. What it does not give you is a mail server. There are no mailboxes, no IMAP, no place for your team to open Thunderbird or Outlook and read their inbox.

MailDatos is that missing half. It is a single Go binary that turns a Resend account into real corporate email: users and mailboxes, IMAP and SMTP for any mail client, webmail, and an admin panel to run it all. Resend moves the mail across the internet. MailDatos stores it, serves it, and manages it.

You get your own mail server without running port 25, warming up an IP, or fighting blocklists.

Made by [BlueDatos](https://bluedatos.com). Open source under the [Apache License 2.0](LICENSE).

> MailDatos is an independent project. It is not affiliated with or endorsed by Resend, Inc. You bring your own Resend account, and your use of it is governed by Resend's terms.

## How it works

```text
   Thunderbird, Outlook, Apple Mail, K-9         Admin browser / Roundcube
        │ SMTP 587          │ IMAP 993                  │ HTTP / HTTPS
        ▼                   ▼                           ▼
   ┌──────────────────────────────────────────────────────────────┐
   │                maildatos  (single Go binary)                 │
   │     SMTP submission · IMAP · REST API · admin panel          │
   └───────────────┬──────────────────────────────┬───────────────┘
                   │                              │
          ┌────────▼─────────┐            ┌───────▼────────┐
          │      Resend      │            │ PostgreSQL 16+ │
          │  send API        │            │ mailboxes,     │
          │  inbound webhook │            │ queue, config  │
          └────────┬─────────┘            └────────────────┘
                   │
            the rest of the internet
```

**Sending.** A user sends from their mail client to MailDatos on port 587. MailDatos authenticates them, applies quotas and daily limits, saves a copy to Sent, and puts the message in a durable queue. A worker hands it to the Resend API, with retries and backoff if Resend is unreachable.

**Receiving.** Your domain's MX points at Resend. When mail arrives, Resend calls a signed webhook on your MailDatos server. MailDatos verifies the signature, fetches the message, resolves aliases, groups, catch-alls and forwarding rules, and stores it in the right mailboxes. Users read it over IMAP or webmail.

**Tracking.** Delivery, bounce and failure events come back through the same webhook and show up in the admin panel next to the message that caused them.

**Setup.** When you add a domain, MailDatos registers it with Resend through the API, shows you the exact DNS records to create, and keeps checking them until everything is green.

## Features

- **Domains:** hosting, domain aliases, automatic Resend registration, DNS readiness checks, per-domain Resend API keys
- **People:** users and mailboxes, super admins, domain-scoped admins, groups, aliases, catch-all addresses
- **Policies:** quotas, daily send limits, maximum message size, forwarding, auto-replies
- **Protocols:** SMTP submission on 587 and IMAP on 993, compatible with any standard mail client
- **Delivery:** durable outbound queue, exponential retries, bounce notifications, recovery of abandoned jobs
- **Webhooks:** signature verification, idempotency, retry-safe inbound processing
- **Admin panel:** React app embedded in the binary, with a REST API and Swagger reference
- **Webmail:** optional Roundcube, installed and wired up by the installer
- **Security:** Argon2id passwords, HttpOnly SameSite sessions, two-level authorization, auto-bans on API/SMTP/IMAP, fail2ban, audit log, hardened systemd unit
- **Upgrades:** schema, migrations and stored procedures are embedded in the binary and applied under an advisory lock

### Direct mode

Resend is the default and the reason MailDatos exists, but it is not a hard dependency. Any domain can be switched to **direct** transport, where MailDatos receives on port 25 and sends by itself with per-domain DKIM keys and SPF/DKIM/DMARC checks on inbound mail. In that mode you own reverse DNS, port-25 reachability, abuse handling and IP reputation. Transport is chosen per domain, so both can live on the same server.

## Requirements

- Ubuntu 22.04 or 24.04, or a compatible Debian-family server with systemd
- PostgreSQL 16 or later (the installer can set up a local instance)
- A domain and access to its DNS
- A Resend account with a **full-access** API key and a webhook signing secret
- Firewall access to ports 587 and 993, plus 80/443 for the panel and the webhook
- Publicly trusted TLS certificates for SMTP/IMAP, and HTTPS for the panel and webmail, before production use

Direct mode additionally needs port 25 open in both directions, a stable public IP, and matching forward and reverse DNS.

## Install

On a fresh Ubuntu or Debian server, one command does everything:

```bash
curl -fsSL https://raw.githubusercontent.com/dn2182/MailDatos/main/get.sh | sudo bash
```

It detects your architecture (x86-64 or arm64), downloads the latest release, verifies its checksum, and starts a guided wizard that asks a few questions. Press Enter to accept the defaults.

Installer options go after `bash -s --`. For example, to include webmail:

```bash
curl -fsSL https://raw.githubusercontent.com/dn2182/MailDatos/main/get.sh | sudo bash -s -- --with-roundcube
```

The bundle is unpacked to `/usr/local/src/maildatos-<version>-linux-<arch>/`. Its `scripts/` folder holds `install.sh` and `uninstall.sh`, which the commands further down refer to.

### Manual install

If you prefer not to pipe a script into a shell, download the bundle for your architecture from the [Releases](https://github.com/dn2182/MailDatos/releases) page and run the same steps by hand:

```bash
sha256sum -c maildatos-<version>-linux-amd64.tar.gz.sha256
tar xzf maildatos-<version>-linux-amd64.tar.gz
cd maildatos-<version>-linux-amd64
sudo bash ./scripts/install.sh
```

### What the installer does

The wizard installs under `/opt/MailDatos`, applies the embedded database migrations, creates a restricted system user and a hardened systemd service, configures fail2ban, creates the first administrator, and offers mail TLS and Roundcube setup.

When it finishes, the panel is at `http://<server-ip>/` and webmail at `http://<server-ip>/webmail/`. No domain, DNS or certificate is needed to get that far. HTTPS is opt-in:

```bash
sudo bash ./scripts/install.sh --admin-proxy=ssl --admin-host admin.example.com
```

The server needs no Go toolchain, no Node, no repository checkout and no separate SQL files.

### Other installer commands

Run these from the unpacked bundle directory:

```bash
sudo bash ./scripts/install.sh --dry-run
sudo bash ./scripts/install.sh --reconfigure
sudo bash ./scripts/install.sh --with-roundcube
sudo bash ./scripts/install.sh --roundcube-only
sudo bash ./scripts/install.sh --webmail-host webmail.example.com --webmail-proxy=ssl
sudo bash ./scripts/install.sh --admin-proxy=none
sudo bash ./scripts/install.sh --help
```

`--admin-proxy=http` is the default. `--admin-proxy=none` skips nginx and exposes the application directly on `MD_HTTP_ADDR`. Without `--webmail-host`, webmail stays at `/webmail/` only, which is the recommended start when no DNS is in place yet.

When HTTPS is added, the hostname is served on 443 and the by-IP HTTP entry point stays available. Restrict port 80 at your firewall if you do not want it public. See [docs/TLS.md](docs/TLS.md).

### Reinstalling

For a full reinstall, run the bundled uninstaller first:

```bash
sudo bash ./scripts/uninstall.sh
```

The safe uninstall keeps PostgreSQL data, `/opt/MailDatos/etc/.env` and certificate copies. `--purge` discards the database and configuration, and asks for confirmation. A routine update or `--reconfigure` is not a reinstall and does not need this step.

## First steps

1. Sign in with the administrator the installer created.
2. Open **Integrations** and save your Resend API key. The key is always stored; if Resend cannot be reached to verify it right now, the panel shows a warning and tries again later.
3. Add your domain. MailDatos registers it with Resend and shows the DNS records to create. If the domain existed before the key did, use **Register with Resend** on the domain page.
4. Create the DNS records and run **DNS Check** until the domain is marked functional.
5. In Resend, create a webhook pointing at `https://<admin-host>/webhooks/resend`, subscribe it to received, delivered, bounced and failed events, and save its signing secret in **Integrations**.
6. Create users, then aliases, groups, quotas and forwarding as needed.
7. Connect a mail client and test both directions before onboarding people.

Mail client settings:

| Service | Host | Port | Security | Username |
|---|---|---:|---|---|
| IMAP | `imap.example.com` | 993 | SSL/TLS | Full email address |
| SMTP | `smtp.example.com` | 587 | STARTTLS | Full email address |

The full walkthrough is in [docs/RESEND_SETUP.md](docs/RESEND_SETUP.md).

## Operations

```bash
maildatos version
maildatos db-ping
maildatos db-migrate
maildatos seed-admin --email admin@example.com --password 'use-a-long-password'
systemctl status maildatos
journalctl -u maildatos -f
```

- **Updates:** back up PostgreSQL, extract the new bundle and rerun its `install.sh`. Only missing migrations are applied, and stored procedures are refreshed.
- **Backups and restore:** [docs/BACKUP.md](docs/BACKUP.md)
- **Health:** `GET /healthz`. Operational readiness is shown in the admin panel.
- **API reference:** `/api/docs/index.html` on your server, or [docs/API.md](docs/API.md). API clients use bearer tokens; the browser panel uses an HttpOnly cookie.

## Security notes

- Unsigned Resend webhooks are rejected. `MD_ALLOW_UNSIGNED_WEBHOOKS=true` exists only for local development.
- If the API key or signing secret is missing, the integration reports the problem instead of accepting unverified payloads.
- The browser panel never keeps the session secret in `localStorage`.
- A domain admin manages ordinary accounts in their own domain only, and cannot view or change any administrator account.
- Mail TLS and browser HTTPS are separate certificates. Configure both for production.
- In direct mode, passing the readiness checks does not create IP reputation or guarantee that remote servers accept your mail.

To report a vulnerability, please use GitHub's private vulnerability reporting on this repository instead of opening a public issue.

## Documentation

| Guide | Covers |
|---|---|
| [Resend setup](docs/RESEND_SETUP.md) | Resend account, DNS records, webhook, first mailbox |
| [TLS](docs/TLS.md) | Certificates for mail and web, reverse proxies |
| [Roundcube](docs/ROUNDCUBE.md) | Webmail installation and configuration |
| [Backup](docs/BACKUP.md) | Backup and restore |
| [API](docs/API.md) | REST API overview |
| [Repository structure](docs/STRUCTURE.md) | Go architecture, database model, integration tests |

## Build from source

You need the Go version declared in [api/go.mod](api/go.mod), Node.js 22.12 or later, and pnpm 10.

```sh
cd api
make test lint build
./bin/maildatos version
```

For local development, copy `api/.env.example` to `api/.env`, point `MD_DB_URL` at a development PostgreSQL database, run `make db-init`, then `make dev`.

To build a Linux release bundle from the repository root:

```sh
make deploy                                # installer directory at dist/maildatos/
VERSION=v1.0.0 scripts/make_release.sh     # versioned tarball and checksum
```

Both include the binary, installer, operator guides, license and third-party notices.

## Contributing

Issues and pull requests are welcome. Two rules keep the codebase consistent:

- **No dynamic SQL in the backend.** Every database access is a stored procedure with one Go wrapper. See [docs/STRUCTURE.md](docs/STRUCTURE.md).
- **Run the checks before opening a pull request:** `make test lint build` in `api/`, and `pnpm build` in `www/`.

## License

MailDatos is licensed under the [Apache License 2.0](LICENSE). Bundled dependencies keep their own licenses, listed in [THIRD_PARTY_NOTICES.txt](THIRD_PARTY_NOTICES.txt).
