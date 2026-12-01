# Roundcube webmail — optional, self-hosted on this box

**Owner:** Dan · **Updated:** 2026-07-23 · Companion docs:
[TLS.md](TLS.md) · [RESEND_SETUP.md](RESEND_SETUP.md) · [BACKUP.md](BACKUP.md)

[Roundcube](https://roundcube.net) is a browser-based IMAP client — a webmail
UI your users can log into instead of configuring Thunderbird / Apple Mail /
Outlook. MailDatos does **not** require it: the product ships an IMAP (993)
and SMTP submission (587) endpoint, and any standards-compliant mail client
works out of the box (that's the stance — operators bring their own client).
Roundcube is here for operators who want a zero-install-for-end-users webmail on
the same server. It remains optional, but the interactive wizard defaults its
Roundcube question to **Yes** so an all-default installation has browser mail.
Use `--skip-roundcube` to omit it.

When enabled, Roundcube is installed **natively** — apt packages + systemd, no
Docker, no source build — and pointed at this host's own IMAP/SMTP over the
loopback interface. Users log in with their **full mailbox address and
password**; those are the exact credentials MailDatos's IMAP/SMTP AUTH
already validates, so there is no second user store to manage.

Tested-against target: **Ubuntu 22.04 / 24.04** (Debian-family; `apt` + systemd).

| Piece            | What it is                                             |
|------------------|--------------------------------------------------------|
| Roundcube        | PHP webmail app (apt: `roundcube`)                     |
| php-fpm          | Runs the PHP (apt: `php-fpm`)                          |
| nginx            | Serves `/webmail/` and the optional dedicated vhost    |
| sqlite3          | Roundcube's **own** prefs/contacts store (not our DB)  |

> Roundcube keeps a small database of its own for user preferences, contacts,
> and caches. The installer configures it as a local **sqlite3** file via
> `dbconfig-common` — entirely separate from MailDatos's Postgres and
> holding no mailbox data. Mail lives on the IMAP server and is fetched live.

---

## 1. Install it (the one-command path)

> **Full MailDatos reinstall:** run `sudo bash ./scripts/uninstall.sh` first and choose the
> safe uninstall, then run the installer again. The safe path preserves the MailDatos
> database, `/opt/MailDatos/etc/.env`, and certificates. Adding only Roundcube with
> `--roundcube-only`, performing a routine update, or using `--reconfigure` does not
> require uninstalling first.

Roundcube is optional. Three equivalent ways to get it, all native:

```bash
# a) During a fresh install — the wizard asks to install Roundcube webmail (default Yes — press Enter)
sudo bash ./scripts/install.sh

# b) Fresh install, no prompt — provision the mail server AND Roundcube
sudo bash ./scripts/install.sh --with-roundcube

# c) You ALREADY run MailDatos here — just add webmail, touch nothing else
sudo bash ./scripts/install.sh --roundcube-only
```

Path **(c)** is the "I already have MailDatos, just add webmail" flow. It
skips the binary build, the system user, the `.env` prompts, the database, the
systemd unit, fail2ban, admin seeding, and certbot entirely. Instead it **reads
your live `/opt/MailDatos/etc/.env`** to discover `MD_IMAP_ADDR`, `MD_SMTP_ADDR`,
and whether `MD_TLS_CERT`/`MD_TLS_KEY` are set, so Roundcube's connection
settings mirror the running server rather than fresh guesses. If
`/opt/MailDatos/etc/.env` is missing it stops with a clear error — run a full install
first. The normal wizard also **offers** this shortcut automatically: if it
detects an installed, running `maildatos.service`, it asks *"MailDatos
already installed here — install Roundcube only?"*.

Webmail works immediately at `/webmail/` on whatever host/IP the panel already
answers on (public IP, local/LAN IP, or localhost) — **no DNS record needed**.
A dedicated subdomain (`webmail.example.com`) is a separate, **opt-in** step:
every path asks *"Also serve webmail at a dedicated subdomain?"* and defaults
to **No**. Answer yes (or pass `--webmail-host webmail.example.com` /
`MD_WEBMAIL_HOST` up front to skip the question) to also get a named vhost.
`--skip-roundcube` skips the whole Roundcube step in a full run (and is
ignored under `--roundcube-only`, which is an explicit request). Re-running is
safe and idempotent: an existing dedicated vhost is left untouched — and kept
even if you don't pass `--webmail-host` again, since the installer detects it
from the existing vhost file — the Roundcube override is refreshed, and the
encryption key (`des_key`) is preserved across runs so logged-in sessions
survive.

Not on Ubuntu/Debian (no `apt-get`)? The installer detects that and skips the
Roundcube step with a pointer here. Install Roundcube by hand for your OS and
apply the config values in §3.

### Optional dedicated subdomain: `--webmail-host` + `--webmail-proxy=ssl|plain`

Roundcube is always served at `/webmail/` on the by-IP, local-IP, localhost,
and admin-panel vhosts, so it is immediately reachable at
`http://<server-ip>/webmail/` with **zero DNS setup**. `--webmail-host FQDN`
(or the interactive "also serve webmail at a dedicated subdomain?" question,
default No) additionally provisions a named vhost for that hostname. Without
`--webmail-host`, no subdomain vhost is written at all — `/webmail/` is the
only access path, which is the recommended default until DNS is ready.

Once a subdomain is requested, `--webmail-proxy=` controls **its** edge TLS
and defaults to **`plain`**, even when a primary domain exists. HTTPS is opt-in.

| `--webmail-proxy=` | nginx listens on | Edge TLS | Use when |
|--------------------|------------------|----------|----------|
| `plain` (default)  | 80 only          | none     | first access, a trusted network, or a secured upstream proxy |
| `ssl`              | 443 (+ 80→443)   | nginx holds the cert | production browser access on the dedicated hostname |

In **`ssl`** mode the installer either runs `certbot --nginx -d <webmail-host>`
for you (Let's Encrypt), or writes a 443 vhost pointing at an existing
cert/key path you supply — the same cert flow the admin-panel proxy uses (see
[TLS.md §5](TLS.md#5-the-admin-panel--webmail-behind-nginx)). It adds a
`80 → 443` redirect automatically.

```bash
# provision webmail with edge TLS via Let's Encrypt in one go:
sudo bash ./scripts/install.sh --roundcube-only --webmail-host webmail.example.com --webmail-proxy=ssl
#   → offers certbot --nginx for webmail.example.com
```

If the dedicated vhost already exists in **`plain`** mode, add HTTPS afterwards
with certbot (point DNS first, then):

```bash
# A  webmail.example.com  ->  <this server's public IP>
sudo certbot --nginx -d webmail.example.com
```

The installer deliberately leaves an existing dedicated vhost untouched on
re-runs, so use certbot directly or remove/edit that vhost intentionally before
reprovisioning it.

The webmail hostname's certificate is **separate** from the mail server's TLS
keypair (`MD_TLS_CERT`/`MD_TLS_KEY` in [TLS.md](TLS.md)) — one secures the
browser↔nginx hop, the other secures the mail protocols. They can be different
certs from different issuers; that's expected. Getting one does not get you the
other — provision both.

> **Behind Cloudflare?** Keep `--webmail-proxy=plain` (Cloudflare terminates
> TLS) and lock :80 down to Cloudflare's IPs — same origin-firewall pattern as
> the admin panel in [TLS.md §5](TLS.md#5-the-admin-panel--webmail-behind-nginx).

> **Do not use plain HTTP for customer credentials on an untrusted network.**
> It exists for immediate by-IP access and controlled proxy/private-network
> setups. Enable browser HTTPS or restrict origin access before onboarding users.

---

## 2. How Roundcube reaches our mail server (loopback)

Roundcube connects to MailDatos over **`127.0.0.1`** — the same host — so
credentials never leave the box on their way from the webmail app to the mail
server. The installer picks the connection mode from your TLS configuration:

| MailDatos TLS   | IMAP (`default_host`)                | SMTP (`smtp_host`)               |
|----------------------|--------------------------------------|----------------------------------|
| **configured** (prod) | `ssl://127.0.0.1:993` (implicit TLS) | `tls://127.0.0.1:587` (STARTTLS) |
| **empty** (dev only)  | `127.0.0.1:993` (plaintext)          | `127.0.0.1:587` (plaintext)      |

> **TLS is required in production.** MailDatos only offers a secure channel
> (implicit TLS on 993, STARTTLS on 587) when `MD_TLS_CERT`/`MD_TLS_KEY` are
> set. With no cert the listeners speak plaintext on those same ports — usable
> for a local dev box, but **never** for a real deployment: set the mail cert
> (see [TLS.md](TLS.md)) before putting Roundcube in front of users. The
> installer prints a loud `DEV ONLY` warning when it configures the plaintext
> path.

**Certificate trust on the loopback hop.** Your mail cert is issued for the
public `imap.`/`smtp.` names, not for `127.0.0.1`, so a strict TLS handshake to
the loopback address would fail the hostname check. Because the connection never
leaves the host, the installer relaxes *name* verification for this hop only —
encryption stays on, but Roundcube does not reject the cert for not being issued
to `127.0.0.1`:

```php
$config['imap_conn_options'] = array('ssl' => array(
    'verify_peer' => false, 'verify_peer_name' => false, 'allow_self_signed' => true));
$config['smtp_conn_options'] = array('ssl' => array(
    'verify_peer' => false, 'verify_peer_name' => false, 'allow_self_signed' => true));
```

This also lets a self-signed dev cert work unchanged. If you'd rather verify the
cert fully, point Roundcube at your real `imap.`/`smtp.` hostname instead of
`127.0.0.1` (so the name matches) and drop the `conn_options` — at the cost of a
DNS round-trip out to the public IP and back.

---

## 3. Manual configuration (if you install Roundcube yourself)

The installer writes these into `/etc/roundcube/maildatos.inc.php` and pulls them
in with a single marked `@include(...)` appended to
`/etc/roundcube/config.inc.php`, so the package's own config is never clobbered.
If you set Roundcube up by hand, drop the same values into your
`config.inc.php`.

Both the modern keys (`imap_host` / `smtp_host`, Roundcube ≥ 1.5, e.g. Ubuntu
24.04) and the legacy keys (`default_host` / `smtp_server`, Roundcube ≤ 1.4,
e.g. Ubuntu 22.04) are written so one block works across versions:

```php
<?php
// Point Roundcube at this host's MailDatos over loopback.

// IMAP — implicit TLS on 993:
$config['imap_host']    = 'ssl://127.0.0.1:993';   // Roundcube >= 1.5
$config['default_host'] = 'ssl://127.0.0.1:993';   // Roundcube <= 1.4 (legacy)
$config['default_port'] = 993;

// SMTP submission — STARTTLS on 587:
$config['smtp_host']    = 'tls://127.0.0.1:587';   // Roundcube >= 1.5
$config['smtp_server']  = 'tls://127.0.0.1:587';   // Roundcube <= 1.4 (legacy)
$config['smtp_port']    = 587;

// Full-address login: the logged-in user's own credentials authenticate SMTP.
$config['smtp_user'] = '%u';   // %u = the address the user typed at login
$config['smtp_pass'] = '%p';   // %p = that user's password

$config['product_name'] = 'MailDatos Webmail';
$config['des_key']      = '<24-char random>';       // MUST be unique per install
```

Config keys verified against Roundcube's documentation:
[`config/defaults.inc.php`](https://github.com/roundcube/roundcubemail/blob/master/config/defaults.inc.php)
and the [Configuration wiki](https://github.com/roundcube/roundcubemail/wiki/Configuration)
(`imap_host`/`default_host`, `smtp_host`/`smtp_server`, `smtp_user`/`smtp_pass`,
`des_key`). `des_key` must be exactly 24 characters for the default cipher and
**must not** stay at Roundcube's built-in default — generate one with
`openssl rand -base64 18`.

### The login model

There is no separate webmail account list. A user logs in with:

| Field    | Value                                                     |
|----------|-----------------------------------------------------------|
| Username | their **full mailbox address** (`user@mail.example.com`)  |
| Password | their **mailbox password**                                |

Roundcube passes those straight to MailDatos's IMAP `LOGIN`; on success the
same credentials (`%u`/`%p`) are reused for SMTP `AUTH` when they send, so
outbound flows through MailDatos → the outbound queue → Resend exactly as
usual. Creating or disabling a mailbox in the admin panel is all it takes —
nothing to sync into Roundcube.

### Apache instead of nginx

The installer standardizes on **nginx** (matching the rest of the ecosystem) and
preseeds the roundcube package to *not* reconfigure a webserver
(`reconfigure-webserver = none`). If apt still pulls in **apache2** as a
dependency and it grabs port 80, stand it down so nginx can own the port:

```bash
sudo systemctl disable --now apache2
```

Prefer apache? Leave it enabled, remove the nginx site
(`/etc/nginx/sites-enabled/maildatos-webmail`), and serve the Roundcube docroot
(`/var/lib/roundcube`) from an apache vhost instead — the `maildatos.inc.php`
config values in §3 are webserver-agnostic and apply unchanged.

---

## 4. Uninstalling

`sudo bash ./scripts/install.sh --uninstall` removes the Roundcube **nginx vhost**
(`/etc/nginx/sites-available|enabled/maildatos-webmail`), the
`/etc/roundcube/maildatos.inc.php` override, and the marked `@include` line we
added to `config.inc.php`, then reloads nginx. Mirroring the DB-untouched policy
for the mail server, it deliberately **leaves the apt packages** (`roundcube`,
`nginx`, `php-fpm`) and Roundcube's own sqlite prefs DB in place — removing
someone's installed webmail packages is not the uninstaller's call.

To remove the packages and prefs store too:

```bash
sudo apt-get purge --auto-remove roundcube roundcube-core roundcube-sqlite3
```

The `apt-get purge` also removes Roundcube's SQLite database (its contacts and
preferences). MailDatos's Postgres — the actual mail — is never touched by
any of this.

---

## 5. Troubleshooting

- **Browser warns the webmail cert is untrusted** → that's the *webmail
  hostname's* cert (nginx), not the mail cert. Issue one with
  `sudo certbot --nginx -d webmail.example.com` (§1). This is unrelated to the
  loopback IMAP/SMTP hop, which is handled in §2.

- **Login fails ("Connection to storage server failed")** →
  1. Is `maildatos.service` up? `systemctl status maildatos` and
     `journalctl -u maildatos -f`.
  2. In **production**, is TLS configured? Roundcube→IMAP uses `ssl://` (993);
     if `MD_TLS_CERT`/`MD_TLS_KEY` are empty the server speaks plaintext and
     the `ssl://` connection can't complete. Set the cert ([TLS.md](TLS.md)) and
     `systemctl reload maildatos`, then re-run `--roundcube-only` so the config
     switches to the TLS hosts.
  3. Confirm the credentials by hand:
     `python3 scripts/imap_smoke.py --host 127.0.0.1 --imap-port 993 --tls --insecure`
     with `MD_IMAP_USER`/`MD_IMAP_PASS` set.

- **Login is rejected even with the right password** → the account may be
  **IP-banned** after failed attempts. Check the admin panel → **Security →
  auth log / Banned IPs**; every failed SMTP AUTH / IMAP LOGIN is recorded
  there (and layered with fail2ban). Lift the ban or wait out the window
  (15 min first offense, escalating). With Roundcube on the same host, bans key
  on the **connecting IP**, which from Roundcube is the loopback/local address.

- **`nginx -t` fails after install** → almost always the php-fpm socket path.
  The installer auto-detects `/run/php/php*-fpm.sock`; verify the running
  version with `ls /run/php/` and that the `fastcgi_pass` line in
  `/etc/nginx/sites-available/maildatos-webmail` matches, then
  `systemctl reload nginx`.

- **Sending fails but receiving works** → SMTP submission (587) issue: confirm
  `smtp_host` is `tls://127.0.0.1:587` and that STARTTLS is available, i.e. the
  mail cert is configured. In dev/plaintext mode `smtp_host` is bare
  `127.0.0.1:587` — do not mix the two.
