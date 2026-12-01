# TLS — certificates, hardening, and renewal

**Owner:** Dan · **Updated:** 2026-07-23 · Companion docs:
[RESEND_SETUP.md](RESEND_SETUP.md) · [ROUNDCUBE.md](ROUNDCUBE.md)

MailDatos terminates TLS itself for the two mail-client protocols:

| Port | Protocol | TLS mode |
|------|----------|----------|
| 587  | SMTP submission | **STARTTLS** (plaintext greeting → `STARTTLS` upgrade before AUTH) |
| 993  | IMAP | **Implicit TLS** (the connection is TLS from the first byte) |

Both listeners share **one certificate keypair**, configured once:

```ini
# /opt/MailDatos/etc/.env
MD_TLS_CERT=/opt/MailDatos/certs/fullchain.pem
MD_TLS_KEY=/opt/MailDatos/certs/privkey.pem
```

> **Why not point straight at `/etc/letsencrypt/live/...`?** The service runs as
> the unprivileged `maildatos` user (systemd unit from `scripts/install.sh`), and
> Let's Encrypt keeps `privkey.pem` readable by root only — the server would
> fail at boot with a keypair load error. The deploy hook in §3 copies each
> renewal into `/opt/MailDatos/certs` with group-readable permissions instead.

When both are set, SMTP advertises STARTTLS and refuses AUTH until the client
upgrades, and IMAP serves implicit TLS on 993. When either is empty the server
runs in **insecure dev mode** (see the last section).

The HTTP admin API (:8080) is **not** TLS-terminated by the binary — put it
behind nginx (the installer can do this for you: see
[§5 The admin panel & webmail behind nginx](#5-the-admin-panel--webmail-behind-nginx)),
another reverse proxy, or a load balancer, or reach it over a private network.

---

## 1. Modern TLS defaults (what's enforced)

Set in `internal/infrastructure/tlsx` and applied identically to both listeners:

- **Floor: TLS 1.2.** TLS 1.0/1.1 handshakes are refused. TLS 1.3 is preferred
  and negotiated whenever the client supports it.
- **Cipher policy (TLS 1.2 only):** forward-secret ECDHE key exchange with AEAD
  ciphers exclusively — the AES-GCM and CHACHA20-POLY1305 suites. RSA key
  exchange, CBC, and RC4 suites are not offered. (TLS 1.3 suites are fixed by
  the Go runtime and are all AEAD; the cipher list does not apply to 1.3.)

There is nothing to tune per deployment — the policy ships in the binary.

---

## 2. Certificate renewal without downtime (SIGHUP)

The certificate is held behind an atomic pointer and re-read from disk on
**`SIGHUP`**. On signal the process reloads `MD_TLS_CERT`/`MD_TLS_KEY`; the
next TLS handshake on either port uses the new certificate. Existing
connections are undisturbed and the listeners never stop:

```
kill -HUP <pid>        # or, under systemd:  systemctl reload maildatos
```

If the reload fails (e.g. certbot half-wrote the file), the previous
certificate is kept and the failure is logged — a bad renewal never takes TLS
offline. Success and failure are both logged:

```
INFO  tls certificate reloaded on SIGHUP  cert=/opt/MailDatos/certs/fullchain.pem
ERROR tls reload failed; keeping previous certificate  err=...
```

> The systemd unit (installed by `scripts/install.sh`) wires `ExecReload` to
> deliver `SIGHUP` to the main process, so `systemctl reload maildatos` is the
> operator-facing command.

---

## 3. Let's Encrypt + certbot deploy hook

First, install the deploy hook that publishes each renewal to the path the
service can read (see §"Why not point straight at /etc/letsencrypt" above):

```bash
# /etc/letsencrypt/renewal-hooks/deploy/maildatos  (chmod 755)
#!/bin/sh
set -eu
install -d -m 750 -o root -g maildatos /opt/MailDatos/certs
install -m 644 -o root -g maildatos "$RENEWED_LINEAGE/fullchain.pem" /opt/MailDatos/certs/fullchain.pem
install -m 640 -o root -g maildatos "$RENEWED_LINEAGE/privkey.pem"  /opt/MailDatos/certs/privkey.pem
systemctl reload maildatos
```

Then issue the certificate for the mail hostname (DNS-01 shown; HTTP-01 works
too if :80 is reachable):

```bash
certbot certonly --dns-cloudflare -d mail.example.com
```

Deploy hooks in `renewal-hooks/deploy/` run **only when a certificate actually
changes** — including the initial issuance. certbot's renew timer
(`systemctl list-timers certbot`) fires twice daily; on the renewal that
rotates the cert the hook re-copies the keypair and runs
`systemctl reload maildatos`, which sends `SIGHUP`, which triggers the reload
from §2. No restart, no dropped sessions.

Verify the whole loop without waiting 60 days:

```bash
certbot renew --force-renewal --cert-name mail.example.com
journalctl -u maildatos --since '1 min ago' | grep 'tls certificate reloaded'
```

If you are not running under systemd, point the hook straight at the process:

```
--deploy-hook 'kill -HUP $(cat /run/maildatos/maildatos.pid)'
```

---

## 4. Verifying TLS with real certs

After deploying with real (or self-signed) certs, confirm each port from the
operator's shell. `-CAfile` should be the issuing CA (Let's Encrypt's chain, or
your self-signed cert for a dev box); `Verify return code: 0 (ok)` is the goal.

**IMAP implicit TLS (993):**

```bash
openssl s_client -connect mail.example.com:993 -CAfile /path/chain.pem </dev/null
# expect:  * OK [CAPABILITY IMAP4rev1 ...] IMAP server ready
#          Protocol : TLSv1.3   Verify return code: 0 (ok)
```

**SMTP STARTTLS (587):**

```bash
openssl s_client -connect mail.example.com:587 -starttls smtp -CAfile /path/chain.pem </dev/null
# expect the EHLO to list 250-STARTTLS, then
#          Protocol : TLSv1.3   Verify return code: 0 (ok)
```

**TLS floor holds (TLS 1.1 must be refused):**

```bash
openssl s_client -connect mail.example.com:993 -tls1_1 </dev/null   # handshake fails — correct
```

**End-to-end IMAP over TLS** with the bundled harness:

```bash
MD_IMAP_USER=you@example.com MD_IMAP_PASS=... \
  python3 scripts/imap_smoke.py --host mail.example.com --imap-port 993 --tls
# add --insecure only against a self-signed dev cert
```

### Self-signed cert for a dev/staging box

```bash
openssl req -x509 -newkey rsa:2048 -nodes \
  -keyout key.pem -out cert.pem -days 90 \
  -subj "/CN=mail.example.com" \
  -addext "subjectAltName=DNS:mail.example.com"
```

Point `MD_TLS_CERT`/`MD_TLS_KEY` at those files. Clients must trust the cert
(or pass `--insecure`); the server-side behavior is identical to a real cert.

---

## 5. The admin panel & webmail behind nginx

Everything above is about the **mail** protocols (587/993), whose TLS the binary
terminates itself. The **admin panel** (the React SPA + REST API on
`MD_HTTP_ADDR`, default `:8080`) is plain HTTP — the binary never terminates
TLS for it. `scripts/install.sh` puts nginx in front by default and serves the
panel at `http://<server-ip>/`, answering on the public IP, every local/LAN IP
detected on the box, and `localhost` alike. Roundcube, when installed, is
available at `/webmail/` on the same vhost(s). This first-access path requires
no domain, DNS, or certificate.

Plain HTTP does not protect passwords or session traffic from observers. Use the
default only on a trusted network while commissioning the server, or behind a
properly secured upstream proxy. Add HTTPS before customer use and restrict
direct port-80 access if the by-IP entry point should not remain public.

### The three admin-panel modes

| `--admin-proxy=` | nginx listens on | Edge TLS | Result |
|------------------|------------------|----------|--------|
| `http` (default) | 80               | none     | panel at `http://<server-ip>/`; no domain required |
| `ssl`            | 80 and 443       | nginx holds the hostname certificate | HTTPS hostname is added; by-IP HTTP remains |
| `none`           | —                | —        | no nginx; application remains directly on `MD_HTTP_ADDR` |

The former `plain` value is accepted as an alias for `http`. In `ssl` mode,
the installer can run `certbot --nginx -d <admin-host>` or write a 443 vhost
using an existing certificate/key. If certbot installation or issuance fails,
the install continues and the hostname remains on HTTP until TLS is retried.

A dedicated `webmail.<domain>` vhost is **opt-in**: pass `--webmail-host
webmail.example.com` (nothing is created without it). Once requested,
`--webmail-proxy=plain|ssl` controls that subdomain's edge TLS and defaults to
`plain`. Roundcube remains available at `/webmail/` on the by-IP/local-IP/
localhost/admin vhosts regardless of whether a subdomain is configured. `ssl`
can use certbot or an existing keypair; its certificate is separate from the
mail-protocol certificate and may also be separate from the panel certificate.

### Why a direct `:8080` client can't spoof its own ban-system identity

`--admin-proxy=http|ssl` leave `MD_HTTP_ADDR` bound to all interfaces (default
`:8080`) — the panel answers both through nginx **and** directly on that port,
by design (so a firewall-only-restricted `:8080` is still usable without
nginx). Safety does not depend on the backend being unreachable directly: the
app derives the real client IP (for banning and the audit log) from
`X-Real-IP`/`X-Forwarded-For` only when its **immediate TCP peer is
loopback** (`middleware.TrustedRealIP`); for any other peer those headers are
stripped before they reach the router. A client hitting `:8080` directly is
therefore always treated as its own real address — it can set whatever
`X-Real-IP` it likes and the app simply ignores it. Only nginx's own loopback
connection to the backend is trusted to carry a different address.

> Because of this, opening `:8080` at the firewall is safe from a
> ban-evasion standpoint, but it is still plain, unauthenticated-at-the-network
> layer HTTP — restrict it the same way you would restrict `:80` on an
> untrusted network.

### The default proxy vhost

The generated catch-all normally owns `default_server` on port 80, includes the
Roundcube `/webmail/` snippet, and proxies every other path to the application.
Its `server_name` is not just `_`: it also lists `localhost`, `127.0.0.1`, and
every local IP the installer detects on the box (`hostname -I` / `ip addr`), so
reachability by name does not depend solely on winning the `default_server`
role — if some unrelated site still holds it, this vhost still answers exactly
on those names:

```nginx
server {
    listen 80 default_server;
    listen [::]:80 default_server;
    server_name _ localhost 127.0.0.1 10.0.0.5;

    include /etc/nginx/snippets/maildatos-webmail*.conf;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

### Cloudflare and other upstream proxies

The generated nginx config carries no Cloudflare-specific rules — no
`CF-Connecting-IP` trust, no provider IP allowlist. `TrustedRealIP` (above)
only ever trusts a forwarded client address from nginx's own loopback
connection to the backend; it does not recognize any proxy-supplied header
from the public side. `--behind-cloudflare` is retained as an accepted no-op
for old automation.

If Cloudflare or another proxy sits in front of this box, nginx and the app
see the proxy's edge IP as the connecting peer, not the original visitor's.
Traffic still delivers correctly, but the in-app ban system and audit log
will key on the proxy's IP rather than an abusive visitor's unless the
operator adds their own real-IP configuration for that specific provider.
Restricting origin port 80/443 to the proxy's published address ranges, so
the box is reachable only through it, is the operator's own firewall
configuration — MailDatos does not manage it. Prefer `--admin-proxy=ssl` with
a valid origin certificate and the provider's end-to-end strict TLS mode. If
an upstream proxy uses a plain-HTTP origin, understand that the proxy-to-origin
hop is not encrypted.

### Uninstall

`--uninstall` removes both nginx vhosts (`maildatos-admin`, `maildatos-webmail`)
and their symlinks, then reloads nginx. Certificates (Let's Encrypt), the
database, and the apt packages are left in place, matching the mail-server
uninstall policy.

For a full MailDatos reinstall, run `sudo bash ./scripts/uninstall.sh` first and choose
the safe uninstall. It preserves the database, `/opt/MailDatos/etc/.env`, and these
certificates for the subsequent installation. Use `--purge` only when they should be
deleted. Routine updates and `--reconfigure` runs do not require uninstalling first.

---

## 6. Insecure auth is DEV ONLY

When `MD_TLS_CERT`/`MD_TLS_KEY` are empty the mail servers permit
authentication over a plaintext connection (go-smtp `AllowInsecureAuth` /
go-imap `InsecureAuth`). This exists for local dev and for deployments that
terminate TLS at an upstream proxy on the same host. It is logged loudly at
startup:

```
WARN smtp: TLS not configured — AllowInsecureAuth enabled, plaintext AUTH permitted. DEV ONLY: ...
WARN imap: TLS not configured — InsecureAuth enabled, plaintext LOGIN permitted. DEV ONLY: ...
```

**In production, always set the cert paths** (or ensure a TLS terminator sits in
front on loopback). Never expose the plaintext ports to a network where
credentials could be observed. If you see those `WARN` lines on a production
box, TLS is misconfigured — mailbox passwords are crossing the wire in the
clear.
