# Setup Guide — Resend + DNS

Quick, straight to the point. This is also the content of the admin panel's **Help** page.

## Hostname convention

| Host                  | Points to                 | Purpose                                        |
|-----------------------|---------------------------|------------------------------------------------|
| `domain.com`          | Resend (their records)    | Your mail domain: addresses are `user@domain.com` |
| `mail.domain.com`     | your MailDatos server IP  | The server's own identity (TLS cert, HELO)     |
| `imap.domain.com`     | your MailDatos server IP  | IMAP endpoint for mail clients (port 993)      |
| `smtp.domain.com`     | your MailDatos server IP  | SMTP submission for mail clients (port 587)    |

This matches the install wizard: you enter `domain.com` once and it derives the rest.
**Want addresses on a subdomain instead** (`user@mail.domain.com`)? Host and verify
`mail.domain.com` as the mail domain — MailDatos doesn't care which you pick;
everything else is identical.

## Steps

1. **Resend account + API key**
   Create an account at resend.com → API Keys → create a key with full access.
   Add it in the panel under **Integrations** (super admins) — it applies immediately,
   no restart. Add the webhook signing secret there too once you create the webhook
   (step 4). The installer's `.env` values act as a fallback; a key saved in the
   panel overrides them.

   MailDatos always saves a newly entered key, then tries to validate it. If Resend
   or the network is temporarily unavailable, the panel warns that validation failed
   without discarding the key; registration and delivery can retry later. Use a
   full-access key: sending-only keys cannot register domains, enable receiving, or
   fetch inbound mail.

2. **Add the domain in the admin panel**
   Domains → Add → `domain.com` (the install wizard already did this if you entered
   your domain there). With the API key in place the panel registers it with Resend
   and displays the exact DNS records Resend requires (DKIM TXT, SPF TXT + MX for the
   send subdomain, and the inbound MX). Values come live from the Resend API — copy
   them as shown. Already added the domain before the key? Fine — return to the domain
   page and click **Register with Resend**. The periodic DNS sweep also retries within
   the hour.

3. **Create the DNS records at your DNS provider**
   - All records from step 2, exactly as displayed.
   - `A mail.domain.com → <server IP>`
   - `A imap.domain.com → <server IP>`
   - `A smtp.domain.com → <server IP>`

   ⚠️ If your DNS is on Cloudflare: the `mail`, `imap` and `smtp` records must be
   **DNS-only (grey cloud)**. Cloudflare's proxy does not carry mail ports; proxying
   them breaks client connections. The admin panel and webhook endpoint MAY be proxied.

4. **Wait for the green board**
   The panel runs a DNS health check (manual button + periodic sweep) that verifies
   **both** groups: Resend's records resolve with the expected values, and
   `imap.`/`smtp.` resolve to this server. A domain is marked **functional** only when
   every check passes and Resend reports the domain verified. Until then, mailboxes on
   that domain can be created but the dashboard shows the domain as not ready.

   In Resend, create the MailDatos webhook endpoint and subscribe to inbound,
   delivered, bounced, and failed email events. Copy the signing secret into
   **Integrations**. Unsigned webhooks are rejected in production; processing failures
   return a retryable response and remain visible on the Events page.

5. **Create a user and test**
   Users & Mailboxes → New user (optionally with admin panel access). Then configure
   any mail client:

   | Setting        | Value                              |
   |----------------|------------------------------------|
   | IMAP           | `imap.domain.com` · 993 · SSL/TLS  |
   | SMTP           | `smtp.domain.com` · 587 · STARTTLS |
   | Username       | full address (`user@domain.com`)   |
   | Password       | mailbox password                   |

   Send yourself a message from an external account (Gmail) and reply to it. Both
   directions working = done.

## Webmail

If Roundcube was installed (the wizard's default), the sidebar shows a **Webmail**
link. It is served at **`/webmail/` on the same address as the panel** — so
`http://<server-ip>/webmail/` works immediately (public IP, local/LAN IP, or
localhost), and any domain you point here works too, no DNS required. A
dedicated `webmail.example.com` vhost is optional — the installer only creates
one if you pass `--webmail-host webmail.example.com` (see
[ROUNDCUBE.md](ROUNDCUBE.md)). Users log in with their full address and
mailbox password; nothing extra to configure.

## How the panel is served

By default nginx serves everything on **plain HTTP port 80**: the panel at
`http://<server-ip>/` and webmail at `/webmail/`. No domain, DNS, or certificate
is needed. The generated nginx config has no Cloudflare-specific handling; if
you put Cloudflare or another proxy in front, see
[TLS.md §5](TLS.md#5-the-admin-panel--webmail-behind-nginx) for what that means
for the in-app ban system, and restrict the origin at your own firewall.

HTTPS is **opt-in**. When you have a hostname pointed at the server:

```
sudo bash ./scripts/install.sh --admin-proxy=ssl --admin-host admin.domain.com
```

That adds a certificate-backed vhost on 443 (Let's Encrypt via certbot, or your
own cert) while by-IP access on :80 keeps working. Plain HTTP exposes login
credentials and session traffic to the network, so use it only for first access
over a trusted network or behind a correctly secured TLS proxy. Enable HTTPS before
customer use, or restrict direct port-80 access at the firewall.

## Internal mail works before any of this

Mail between users on domains hosted here is delivered directly inside the server —
it never touches Resend and needs no API key, DNS, or verification. Only mail to and
from the outside world depends on the steps above.

## Admin levels

A **super admin** manages everything, including other admins, on every domain. A
**domain admin** (set per user under Panel access on their user page) sees and
manages a single domain's users, addresses, groups, and queue — nothing global.

## Domain aliases

If `company.net` should deliver to the same mailboxes as `company.com`: add it under
Domains → Add domain and pick `company.com` as the alias target (or change it later
on the domain's Settings tab). The alias domain **also needs its own Resend
registration** (inbound MX + verification) so Resend will accept mail for it — the
panel's DNS check covers it. No mailboxes are created on the alias;
`user@company.net` lands in `user@company.com`.

## What you never need (in Resend mode)

- No MX pointing at the MailDatos server, no PTR record, no port 25 anywhere.
- No IP reputation management — delivery is Resend's job.

Prefer no third party at all? Each domain's **Transport** tab can switch to **direct**
mode: mail then flows through this server's own port-25 MTA, which *does* need those
things — the switch dialog walks through DKIM, DNS, and readiness (with an
override for test boxes). The **Records** tab can generate or rotate the MailDatos
DKIM key in either transport mode and shows the TXT record to publish, so direct-mode
DNS can be prepared before switching. The same DKIM keys are also visible on the panel's
standalone **Keys** page — a domain admin sees their own domain's DKIM key there; a
super admin sees every domain's DKIM key plus a separate Resend API keys tab for keeping
a labeled inventory. The API key actually used for sending/receiving is still the one
configured under **Integrations** (step 1 above).

## Troubleshooting

- **Domain stuck unverified** → re-check step 3 values; DKIM TXT is the usual typo victim.
  Use the panel's DNS check detail view: it shows expected vs. found per record.
- **Internal mail arrives instantly but external mail sits queued** → no working
  Resend API key. Add one under Integrations; if the save warning persists, verify
  that it is a full-access key. Queued mail retries automatically.
- **API key is configured but the domain is not registered** → open the domain and
  click **Register with Resend**; the hourly sweep is the automatic fallback.
- **Client can't connect** → `imap`/`smtp` records proxied (orange cloud) or a firewall
  blocking 587/993. The DNS check flags the proxy case: found IPs ≠ server IP.
- **Mail sends but never arrives inbound** → inbound MX record missing or domain's
  inbound not enabled with Resend; check the domain detail page.
- **Locked out (IP banned after failed logins)** → Security → Banned IPs → lift the ban,
  or wait out the window (15 min first offense, escalating after).
