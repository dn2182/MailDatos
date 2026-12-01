#!/usr/bin/env bash
# Native systemd installation for Ubuntu and Debian. Migrations ship inside the binary.
#
# Layout (everything MailDatos-owned lives here):
#   /opt/MailDatos/
#   ├── bin/maildatos      the binary       (symlinked as /usr/local/bin/maildatos for PATH)
#   ├── etc/.env           config           (640 root:maildatos — holds secrets)
#   ├── certs/             cert copies published by the certbot deploy hook (750)
#   └── docs/              operator copy of docs/*.md
# Integration points the OS requires elsewhere still POINT here: the systemd
# unit (/etc/systemd/system/maildatos.service), the certbot deploy hook
# (/etc/letsencrypt/renewal-hooks/deploy/maildatos), the nginx vhosts, the
# Roundcube config, and the fail2ban filter/jail.
#
# Usage:
#   sudo bash ./scripts/install.sh                  # build from source, run the wizard
#   sudo bash ./scripts/install.sh --binary PATH     # stage a prebuilt binary instead of building
#   sudo bash ./scripts/install.sh --reconfigure     # re-prompt and rewrite /opt/MailDatos/etc/.env
#   sudo bash ./scripts/install.sh --skip-db         # skip applying schema/procs
#   sudo bash ./scripts/install.sh --skip-fail2ban   # skip the OS-level jail
#   sudo bash ./scripts/install.sh --skip-roundcube  # skip the optional Roundcube webmail step
#   sudo bash ./scripts/install.sh --with-roundcube  # full install AND Roundcube (skip the prompt)
#   sudo bash ./scripts/install.sh --roundcube-only  # add Roundcube to an already-installed server
#   sudo bash ./scripts/install.sh --admin-proxy=MODE # http (default, :80 no TLS) | ssl | none
#   sudo bash ./scripts/install.sh --admin-host FQDN  # hostname for the HTTPS vhost (--admin-proxy=ssl)
#   sudo bash ./scripts/install.sh --webmail-host FQDN  # OPTIONAL dedicated webmail subdomain (default: none — path-only)
#   sudo bash ./scripts/install.sh --webmail-proxy=MODE # TLS mode for that optional subdomain: plain|ssl
#   sudo bash ./scripts/install.sh --behind-cloudflare # accepted for compatibility; no-op (see below)
#   sudo bash ./scripts/install.sh --yes             # non-interactive: accept every default
#   sudo bash ./scripts/install.sh --dry-run         # print every action without changing anything
#   sudo bash ./scripts/install.sh --uninstall       # stop/disable/remove (DB + .env + certs kept; vhosts removed)
#   sudo bash ./scripts/install.sh --uninstall --purge # ALSO remove etc/.env, certs, and the system user
#
# Three install paths:
#   1. full install            — the whole wizard; asks to add Roundcube at the end (default Yes)
#   2. --with-roundcube        — the full wizard plus Roundcube, no prompt
#   3. --roundcube-only        — ONLY Roundcube, reading the existing /opt/MailDatos/etc/.env,
#                                for a box where MailDatos already runs
#
# Routine updates and --reconfigure runs may reuse an existing installation.
# For a full reinstall, first run `sudo bash ./scripts/uninstall.sh` and choose the
# safe uninstall so the database, etc/.env, and certificates are preserved.
# Use --purge only when those retained files and the database should be deleted.
set -euo pipefail

SERVICE_NAME="maildatos"
SERVICE_USER="maildatos"
SERVICE_GROUP="maildatos"
# Everything MailDatos owns lives under one tree: /opt/MailDatos (also the
# system user's home). Only the OS-mandated integration files (systemd unit,
# certbot hook, nginx vhosts, fail2ban, Roundcube) live elsewhere and point here.
MD_HOME="/opt/MailDatos"
BIN_DIR="$MD_HOME/bin"
BIN_PATH="$BIN_DIR/maildatos"
BIN_SYMLINK="/usr/local/bin/maildatos"   # convenience symlink so the CLI stays on PATH
CONFIG_DIR="$MD_HOME/etc"
ENV_FILE="$CONFIG_DIR/.env"
CERTS_DIR="$MD_HOME/certs"
SQL_DIR="$MD_HOME/SQL"                    # legacy pre-0.6 source copy; removed during install/uninstall
DOCS_DIR="$MD_HOME/docs"                  # operator copy of docs/*.md
SYSTEMD_UNIT="/etc/systemd/system/${SERVICE_NAME}.service"
FAIL2BAN_FILTER="/etc/fail2ban/filter.d/${SERVICE_NAME}.conf"
FAIL2BAN_JAIL="/etc/fail2ban/jail.d/${SERVICE_NAME}.local"
CERTBOT_HOOK="/etc/letsencrypt/renewal-hooks/deploy/maildatos"

# Roundcube (Ubuntu/Debian native package layout).
RC_WEBROOT="/var/lib/roundcube"
RC_CONFIG="/etc/roundcube/config.inc.php"
RC_OVERRIDE="/etc/roundcube/maildatos.inc.php"
NGINX_SITE_AVAIL="/etc/nginx/sites-available/maildatos-webmail"
NGINX_SITE_ENABLED="/etc/nginx/sites-enabled/maildatos-webmail"
# Pre-1.1 domain-less test vhost (http://<server-ip>:8090) — superseded by the
# always-on /webmail/ path (works by IP/local-IP/localhost with no port to
# open). Names kept only so uninstall still cleans up leftovers from older
# installs; nothing writes these files anymore.
NGINX_WEBMAIL_TEST_AVAIL="/etc/nginx/sites-available/maildatos-webmail-test"
NGINX_WEBMAIL_TEST_ENABLED="/etc/nginx/sites-enabled/maildatos-webmail-test"
# Domain-less test access for the ADMIN PANEL at plain http://<server-ip>/ —
# a catch-all :80 vhost proxying to the panel. Only written when nginx is
# already being installed (Roundcube and/or an admin proxy mode).
NGINX_IP_AVAIL="/etc/nginx/sites-available/maildatos-ip"
NGINX_IP_ENABLED="/etc/nginx/sites-enabled/maildatos-ip"
# Admin-panel reverse-proxy vhost (separate file from the webmail one).
NGINX_ADMIN_AVAIL="/etc/nginx/sites-available/maildatos-admin"
NGINX_ADMIN_ENABLED="/etc/nginx/sites-enabled/maildatos-admin"
# Roundcube-under-/webmail/ snippet: written only when Roundcube is installed;
# the admin + by-IP vhosts include it via a [.] glob, which nginx treats as
# "no match, no error" when the snippet is absent.
NGINX_WEBMAIL_SNIPPET="/etc/nginx/snippets/maildatos-webmail-path.conf"
NGINX_WEBMAIL_SNIPPET_INCLUDE="include /etc/nginx/snippets/maildatos-webmail-path[.]conf;"
MAILDATOS_MARKER="# managed by MailDatos scripts/install.sh"

# nginx is deliberately generic: it carries no Cloudflare-specific config
# (no CF-Connecting-IP real-ip trust, no CF proxy blocks). Cloudflare, when
# used, is a firewall-level restriction in front of the server — nginx and
# the app behave identically with or without it. The app's own
# middleware.TrustedRealIP only trusts X-Real-IP from the loopback peer
# (i.e. nginx itself), so a direct :8080/:80 client can never spoof it.

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(dirname "$SCRIPT_DIR")"
API_DIR="$REPO_ROOT/api"

# Self-heal execute bits: copying the deploy directory through Windows or a
# zip strips them, and the operator instruction must stay a plain
# `sudo bash ./scripts/install.sh` with no chmod incantation before it.
chmod +x "$SCRIPT_DIR"/*.sh 2>/dev/null || true
[ ! -f "$REPO_ROOT/bin/maildatos" ] || chmod +x "$REPO_ROOT/bin/maildatos" 2>/dev/null || true

BINARY_OVERRIDE=""
STAGED_BINARY=""
DO_UNINSTALL=0
PURGE=0
RECONFIGURE=0
SKIP_DB=0
SKIP_FAIL2BAN=0
SKIP_ROUNDCUBE=0
WITH_ROUNDCUBE=0
ROUNDCUBE_ONLY=0
ASSUME_YES=0
DRY_RUN=0

# Reverse-proxy options (empty = ask interactively / default when non-interactive).
ADMIN_PROXY=""        # http|ssl|none — default http: nginx on :80, no TLS, works by IP
ADMIN_HOST=""         # server_name for the admin vhost
# Webmail is served at /webmail/ on the main vhost(s) unconditionally — that is
# the default and needs no DNS. A dedicated webmail.<domain> subdomain vhost is
# OPT-IN: only written when WEBMAIL_HOST is explicitly set (--webmail-host/
# MD_WEBMAIL_HOST) or the operator says yes to the interactive prompt.
WEBMAIL_HOST=""        # server_name for the OPTIONAL dedicated webmail vhost; empty = path-only
WEBMAIL_PROXY=""      # ssl|plain — TLS mode for that optional subdomain vhost (ignored if none configured)
ADMIN_URL=""          # filled in by configure_admin_proxy for the summary
# Derived by the Roundcube step (set_env_var MD_WEBMAIL_URL) and read back by
# load_env_values. Carried through a rewrite of etc/.env so a --reconfigure run
# that does not re-run the Roundcube step cannot silently break the panel's
# /webmail redirect: this is an installer-derived value, not operator input.
WEBMAIL_URL=""
ROUNDCUBE_INSTALLED=0   # 1 once the Roundcube step actually completed — gates the webmail summary line

STEP_NUM=0
TOTAL_STEPS=11

# Configuration values, populated by the config step (or loaded from an
# existing .env). Kept in memory so later steps and --dry-run don't depend on
# the file having been written.
DB_URL=""
PRIMARY_DOMAIN=""   # MD_PRIMARY_DOMAIN — asked ONCE; mail/admin/webmail hostnames derive from it
HTTP_ADDR=""
SMTP_ADDR=""
IMAP_ADDR=""
PUBLIC_IP=""
HELO_NAME=""   # MD_HELO_NAME  — direct-transport mail FQDN, optional
MX_ADDR=""     # MD_MX_ADDR    — direct-transport inbound MX listen address, optional
TLS_CERT=""
TLS_KEY=""
RESEND_KEY=""
RESEND_SECRET=""
LOG_LEVEL=""
MAIL_HOSTNAME=""

# Summary accumulators.
SUMMARY_LINES=()
NEXT_STEPS=()

log()  { printf '\033[1;32m==>\033[0m %s\n' "$*"; }
warn() { printf '\033[1;33m!!\033[0m %s\n' "$*" >&2; }
die()  { printf '\033[1;31mERROR:\033[0m %s\n' "$*" >&2; exit 1; }
have() { command -v "$1" >/dev/null 2>&1; }

banner() {
    printf '\033[1;34m'
    cat <<'EOF'
 ____  _            ____        _
| __ )| |_   _  ___|  _ \  __ _| |_ ___  ___   ___ ___  _ __ ___
|  _ \| | | | |/ _ \ | | |/ _` | __/ _ \/ __| / __/ _ \| '_ ` _ \
| |_) | | |_| |  __/ |_| | (_| | || (_) \__ \| (_| (_) | | | | | |
|____/|_|\__,_|\___|____/ \__,_|\__\___/|___(_)___\___/|_| |_| |_|

      MailDatos install wizard
EOF
    printf '\033[0m'
    [ "$DRY_RUN" -eq 1 ] && printf '\033[0;36m      (dry run — no changes will be made)\033[0m\n'
    printf '\n'
}

step() {
    STEP_NUM=$((STEP_NUM + 1))
    printf '\n\033[1;36m[%d/%d] %s\033[0m\n' "$STEP_NUM" "$TOTAL_STEPS" "$1"
}

# run: execute a mutating command, or (in dry-run) print what would run.
run() {
    if [ "$DRY_RUN" -eq 1 ]; then
        printf '\033[0;36m  [dry-run]\033[0m %s\n' "$*"
        return 0
    fi
    "$@"
}

# write_file PATH  (content on stdin): write a file, honouring dry-run.
# Always ends the file with exactly one newline ($(cat) strips trailing ones):
# a .env with no final newline would corrupt on set_env_var's append path.
write_file() {
    local path="$1" content
    content="$(cat)"
    if [ "$DRY_RUN" -eq 1 ]; then
        printf '\033[0;36m  [dry-run]\033[0m write %s (%d bytes)\n' "$path" "${#content}"
        return 0
    fi
    printf '%s\n' "$content" > "$path"
}

# append_once FILE MARKER  (content on stdin): append a marked block once.
append_once() {
    local file="$1" marker="$2" content
    content="$(cat)"
    if [ "$DRY_RUN" -eq 0 ] && [ -f "$file" ] && grep -qF "$marker" "$file" 2>/dev/null; then
        log "$file already carries the MailDatos block; leaving it as-is"
        return 0
    fi
    if [ "$DRY_RUN" -eq 1 ]; then
        printf '\033[0;36m  [dry-run]\033[0m append MailDatos block to %s\n' "$file"
        return 0
    fi
    printf '%s\n' "$content" >> "$file"
}

# --- nginx / reverse-proxy helpers (used by the admin proxy AND webmail steps,
#     so they live outside the full-install-only block below) ---

# detect_local_ips: this box's non-loopback IPv4 addresses (private/LAN and
# public alike — we don't try to classify them, just list every address nginx
# should answer on by name). Best-effort: prints nothing on failure, callers
# treat that as "none detected" and fall back to the catch-all alone. Skipped
# in dry-run (kept offline for reproducibility, like detect_public_ip).
detect_local_ips() {
    [ "$DRY_RUN" -eq 1 ] && return 0
    if have hostname && hostname -I >/dev/null 2>&1; then
        # IPv4 only: an IPv6 address would need [brackets] in server_name;
        # loopback v6 is already covered by the explicit [::1] entry.
        hostname -I 2>/dev/null | tr ' ' '\n' | grep -v '^$' | grep -v ':'
        return 0
    fi
    if have ip; then
        ip -4 -o addr show scope global 2>/dev/null | awk '{print $4}' | cut -d/ -f1
    fi
}

# ensure_nginx_pkg: make sure nginx is installed (Debian/RHEL family).
ensure_nginx_pkg() {
    have nginx && return 0
    log "installing nginx"
    if have apt-get; then
        run env DEBIAN_FRONTEND=noninteractive apt-get update -qq
        run env DEBIAN_FRONTEND=noninteractive apt-get install -y -qq nginx
    elif have dnf; then
        run dnf install -y -q nginx
    elif have yum; then
        run yum install -y -q nginx
    else
        warn "no supported package manager (apt-get/dnf/yum); install nginx manually"
        return 1
    fi
}

# ensure_certbot_nginx: certbot + its nginx authenticator plugin (for --nginx).
# The plugin can be absent even when certbot exists, so install is unconditional
# (apt/dnf/yum make it idempotent).
ensure_certbot_nginx() {
    log "installing certbot + nginx plugin"
    if have apt-get; then
        run env DEBIAN_FRONTEND=noninteractive apt-get update -qq
        run env DEBIAN_FRONTEND=noninteractive apt-get install -y -qq certbot python3-certbot-nginx
    elif have dnf; then
        run dnf install -y -q certbot python3-certbot-nginx
    elif have yum; then
        run yum install -y -q certbot python3-certbot-nginx
    else
        warn "no supported package manager; install certbot + the nginx plugin manually"
        return 1
    fi
}

# enable_nginx_site AVAIL ENABLED: symlink the vhost, test the config, and only
# reload nginx if the test passes. Mirrors the webmail step's existing behaviour.
# set_env_var KEY VALUE — update or append a single line in the .env in place.
# Lives with the shared helpers (NOT inside the full-wizard-only sections):
# the --roundcube-only path also writes MD_WEBMAIL_URL through it.
set_env_var() {
    local key="$1" val="$2" esc
    if [ "$DRY_RUN" -eq 1 ]; then
        printf '\033[0;36m  [dry-run]\033[0m set %s=%s in %s\n' "$key" "$val" "$ENV_FILE"
        return 0
    fi
    if grep -q "^${key}=" "$ENV_FILE" 2>/dev/null; then
        # Use a non-/ delimiter so file paths don't collide with sed, and
        # escape the replacement's metacharacters (& = whole match, \ and the
        # | delimiter) so e.g. a DB URL containing & survives verbatim.
        esc=$(printf '%s' "$val" | sed -e 's/[&|\\]/\\&/g')
        sed -i "s|^${key}=.*|${key}=${esc}|" "$ENV_FILE"
    else
        printf '%s=%s\n' "$key" "$val" >> "$ENV_FILE"
    fi
}

enable_nginx_site() {
    local avail="$1" enabled="$2"
    run ln -sf "$avail" "$enabled"
    log "testing and reloading nginx"
    if run nginx -t; then
        run systemctl reload nginx
    else
        # A vhost that fails nginx -t must not stay enabled: nginx refuses the
        # whole config, every other site (including the panel catch-all) goes
        # dark, and anything proxying to this box starts returning 503s.
        warn "nginx -t failed with $avail enabled — disabling that vhost again so the rest of nginx keeps serving"
        run rm -f "$enabled"
        if run nginx -t; then
            run systemctl reload nginx
            warn "nginx is serving WITHOUT $avail; fix that vhost, re-enable it, then: systemctl reload nginx"
        else
            warn "nginx -t still fails without it — broken config elsewhere. Fix it, then: systemctl reload nginx"
        fi
    fi
}

# prune_vhost_missing_certs AVAIL ENABLED: remove a MailDatos-written vhost
# whose ssl_certificate/ssl_certificate_key files no longer exist (certs purged
# by uninstall while the vhost survived, or a certbot issue that never
# completed). Left in place, such a vhost fails nginx -t and takes every other
# site down with it.
prune_vhost_missing_certs() {
    local avail="$1" enabled="$2" cert
    [ -f "$avail" ] || return 0
    while IFS= read -r cert; do
        [ -f "$cert" ] && continue
        warn "nginx site $avail references missing certificate $cert — removing the stale vhost (HTTPS for it can be re-issued later with certbot or a --reconfigure run)"
        run rm -f "$enabled" "$avail"
        return 0
    done < <(sed -n 's/^[[:space:]]*ssl_certificate\(_key\)\{0,1\}[[:space:]]\{1,\}\([^;]*\);.*/\2/p' "$avail")
}

usage() {
    cat <<'EOF'
MailDatos native install wizard (no Docker — apt + systemd only).

Everything MailDatos owns lives under /opt/MailDatos:
  bin/maildatos   the binary   (symlinked to /usr/local/bin/maildatos for PATH)
  etc/.env        config        (640 root:maildatos)
  certs/          cert copies published by the certbot deploy hook
  docs/           operator copy of the docs

Reinstalling:
  Before a full reinstall, run `sudo bash ./scripts/uninstall.sh` and choose the safe
  uninstall. It removes the application while preserving the database, etc/.env,
  and certificates. Use --purge only when you intentionally want to delete them.

Routine updates and `--reconfigure` runs do not require uninstalling first.

Usage:
  sudo bash ./scripts/install.sh                  build from source, run the wizard
  sudo bash ./scripts/install.sh --binary PATH     stage a prebuilt binary instead of building
  sudo bash ./scripts/install.sh --reconfigure     re-prompt and rewrite /opt/MailDatos/etc/.env
  sudo bash ./scripts/install.sh --skip-db         skip embedded database migrations
  sudo bash ./scripts/install.sh --skip-fail2ban   skip the OS-level jail
  sudo bash ./scripts/install.sh --skip-roundcube  skip the optional Roundcube webmail step
  sudo bash ./scripts/install.sh --with-roundcube  full install AND Roundcube (skip the prompt)
  sudo bash ./scripts/install.sh --roundcube-only  add Roundcube to an already-installed server
  sudo bash ./scripts/install.sh --yes             non-interactive: accept every default
  sudo bash ./scripts/install.sh --dry-run         print every action without changing anything
  sudo bash ./scripts/install.sh --uninstall       stop/disable/remove (DB + etc/.env + certs kept; vhosts removed, packages kept)
  sudo bash ./scripts/install.sh --uninstall --purge  ALSO remove etc/.env, certs, and the maildatos system user

Reverse proxy (nginx) options:
  --admin-proxy=MODE     how the panel is served. MODE is one of:
                           http  DEFAULT — nginx on port 80, no TLS. Reachable at
                                 http://<server-ip>/ on EVERY address the box answers
                                 to (public IP, local/LAN IP, localhost) and at any
                                 domain pointed here; webmail rides along at /webmail/.
                           ssl   ALSO serve --admin-host over HTTPS on 443 (certbot or
                                 your own cert). By-IP/LAN-IP/localhost access on :80
                                 keeps working.
                           none  no nginx; app served directly on MD_HTTP_ADDR
                         http/ssl leave the app listening on MD_HTTP_ADDR (all interfaces,
                         default :8080) in addition to nginx, so the panel answers both
                         through nginx and directly on :8080. The app only trusts
                         X-Real-IP from nginx's loopback connection, so a direct request
                         can never spoof its own ban-system identity.
  --admin-host FQDN      hostname for the HTTPS vhost (only used with --admin-proxy=ssl)
  --webmail-host FQDN    OPTIONAL dedicated webmail hostname (e.g. webmail.example.com).
                         Webmail works out of the box with NO DNS at /webmail/ on the
                         same host/IP as the admin panel — this flag is only needed if
                         you also want a separate subdomain. Omit it (the default) and
                         no subdomain vhost is created.
  --webmail-proxy=MODE   TLS mode for that OPTIONAL subdomain vhost, when --webmail-host
                         is set: plain (default) or ssl. Ignored otherwise.
  --behind-cloudflare    accepted for compatibility; no-op. nginx carries no
                         Cloudflare-specific config — Cloudflare, if used, is purely a
                         firewall-level restriction in front of the server.

Three install paths:
  1. full install       the whole wizard; asks to add Roundcube at the end (default Yes)
  2. --with-roundcube   the full wizard plus Roundcube, no prompt
  3. --roundcube-only   ONLY Roundcube, reading the existing /opt/MailDatos/etc/.env
EOF
}

# --- argument parsing ---

while [ $# -gt 0 ]; do
    case "$1" in
        --binary) BINARY_OVERRIDE="$2"; shift 2 ;;
        --uninstall) DO_UNINSTALL=1; shift ;;
        --purge) PURGE=1; shift ;;
        --purge-db) PURGE=1; export PURGE_DB=y; shift ;;  # read indirectly by confirm()
        --reconfigure) RECONFIGURE=1; shift ;;
        --skip-db) SKIP_DB=1; shift ;;
        --skip-fail2ban) SKIP_FAIL2BAN=1; shift ;;
        --skip-roundcube) SKIP_ROUNDCUBE=1; shift ;;
        --with-roundcube) WITH_ROUNDCUBE=1; shift ;;
        --roundcube-only) ROUNDCUBE_ONLY=1; shift ;;
        --admin-proxy=*) ADMIN_PROXY="${1#*=}"; shift ;;
        --admin-proxy) ADMIN_PROXY="$2"; shift 2 ;;
        --admin-host=*) ADMIN_HOST="${1#*=}"; shift ;;
        --admin-host) ADMIN_HOST="$2"; shift 2 ;;
        --webmail-proxy=*) WEBMAIL_PROXY="${1#*=}"; shift ;;
        --webmail-proxy) WEBMAIL_PROXY="$2"; shift 2 ;;
        --webmail-host=*) WEBMAIL_HOST="${1#*=}"; shift ;;
        --webmail-host) WEBMAIL_HOST="$2"; shift 2 ;;
        --behind-cloudflare) shift ;;  # accepted for compatibility; no-op (see usage)
        --yes|-y) ASSUME_YES=1; shift ;;
        --dry-run) DRY_RUN=1; shift ;;
        -h|--help) usage; exit 0 ;;
        *) die "unknown argument: $1 (see --help)" ;;
    esac
done

# "plain" is the pre-1.0 name for "http"; accepted so existing scripts keep working.
[ "${ADMIN_PROXY:-}" = "plain" ] && ADMIN_PROXY="http"
case "${ADMIN_PROXY:-}" in
    ''|none|ssl|http) ;;
    *) die "invalid --admin-proxy '$ADMIN_PROXY' (want http|ssl|none)" ;;
esac
case "${WEBMAIL_PROXY:-}" in
    ''|ssl|plain) ;;
    *) die "invalid --webmail-proxy '$WEBMAIL_PROXY' (want ssl|plain)" ;;
esac

require_root() {
    [ "$DRY_RUN" -eq 1 ] && return 0
    [ "$(id -u)" -eq 0 ] || die "must run as root (sudo $0 ...)"
}

# --- prompt helpers ---

# prompt VAR "message" "default" -> echoes the answer.
prompt() {
    local var_name="$1" msg="$2" default="$3" value
    if [ "$ASSUME_YES" -eq 1 ] || [ ! -t 0 ]; then
        printf '%s\n' "${!var_name:-$default}"
        return
    fi
    read -rp "$msg [$default]: " value
    printf '%s\n' "${value:-$default}"
}

# confirm VAR "message" default(y/n) -> returns 0 for yes.
# Honours an env override named VAR (e.g. RUN_CERTBOT=y) for automation/demo.
confirm() {
    local var_name="$1" msg="$2" default="${3:-n}" ans hint="y/N"
    case "$default" in [Yy]*) hint="Y/n" ;; esac
    if [ -n "${!var_name:-}" ]; then
        ans="${!var_name}"
    elif [ "$ASSUME_YES" -eq 1 ] || [ ! -t 0 ]; then
        ans="$default"
    else
        read -rp "$msg [$hint]: " ans
        ans="${ans:-$default}"
    fi
    case "$ans" in [Yy]*) return 0 ;; *) return 1 ;; esac
}

valid_port() {
    case "$1" in
        ''|*[!0-9]*) return 1 ;;
        *) [ "$1" -ge 1 ] && [ "$1" -le 65535 ] ;;
    esac
}

port_of() { local addr="$1"; printf '%s' "${addr##*:}"; }

interactive() { [ "$ASSUME_YES" -eq 0 ] && [ -t 0 ] && [ "$DRY_RUN" -eq 0 ]; }

load_env_values() {
    # Populate globals from an existing .env (used when we skip re-prompting, and
    # as the sole source of config in --roundcube-only mode).
    [ -f "$ENV_FILE" ] || return 0
    local line key val
    while IFS= read -r line; do
        case "$line" in ''|'#'*) continue ;; esac
        key="${line%%=*}"; val="${line#*=}"
        case "$key" in
            MD_DB_URL) DB_URL="$val" ;;
            MD_PRIMARY_DOMAIN) PRIMARY_DOMAIN="$val" ;;
            MD_WEBMAIL_URL) WEBMAIL_URL="$val" ;;  # re-written by the Roundcube step; carried through otherwise
            MD_HTTP_ADDR) HTTP_ADDR="$val" ;;
            MD_SMTP_ADDR) SMTP_ADDR="$val" ;;
            MD_IMAP_ADDR) IMAP_ADDR="$val" ;;
            MD_PUBLIC_IP) PUBLIC_IP="$val" ;;
            MD_HELO_NAME) HELO_NAME="$val" ;;
            MD_MX_ADDR) MX_ADDR="$val" ;;
            MD_TLS_CERT) TLS_CERT="$val" ;;
            MD_TLS_KEY) TLS_KEY="$val" ;;
            RESEND_API_KEY) RESEND_KEY="$val" ;;
            RESEND_WEBHOOK_SECRET) RESEND_SECRET="$val" ;;
            MD_LOG_LEVEL) LOG_LEVEL="$val" ;;
        esac
    done < "$ENV_FILE"
}

# In the normal wizard, if MailDatos is already installed and running,
# offer to switch to the add-webmail-only path (interactive only).
maybe_offer_roundcube_only() {
    [ "$ROUNDCUBE_ONLY" -eq 1 ] && return
    [ "$RECONFIGURE" -eq 1 ] && return
    [ "$WITH_ROUNDCUBE" -eq 1 ] && return
    interactive || return 0
    [ -f "$ENV_FILE" ] || return 0
    systemctl is-active --quiet "${SERVICE_NAME}.service" 2>/dev/null || return 0
    # Default No: a re-run over a live install is normally a routine UPDATE
    # (new binary + procs) — Enter must not divert it into webmail-only mode.
    if confirm ROUTE_ROUNDCUBE_ONLY "MailDatos already installed here. SKIP updating it (binary stays as-is) and only touch Roundcube webmail? Answer No to run the normal update" n; then
        ROUNDCUBE_ONLY=1
    fi
}

# --roundcube-only preflight: the mail server must already exist. Read its
# config so Roundcube's hosts and the TLS decision mirror the running server.
roundcube_only_preflight() {
    if [ ! -f "$ENV_FILE" ]; then
        if [ "$DRY_RUN" -eq 1 ]; then
            warn "[dry-run] $ENV_FILE not present on this host; using placeholder mail config to show the flow"
            HTTP_ADDR=":8080"; IMAP_ADDR=":993"; SMTP_ADDR=":587"
            TLS_CERT="$CERTS_DIR/fullchain.pem"; TLS_KEY="$CERTS_DIR/privkey.pem"
            return 0
        fi
        die "MailDatos not found at $ENV_FILE — run a full install first."
    fi
    load_env_values
    local tls="plaintext (dev)"
    [ -n "$TLS_CERT" ] && [ -n "$TLS_KEY" ] && tls="TLS"
    log "using existing config from $ENV_FILE: IMAP $IMAP_ADDR · SMTP $SMTP_ADDR · $tls"
}

# --- preflight (dummy-proofing: fail early, loudly, with a fix hint) ---

# check_port_free LABEL PORT — warn (never fail) if PORT already has a listener,
# naming the conflicting process/socket. Uses ss, falling back to lsof.
check_port_free() {
    local label="$1" port="$2" hit=""
    valid_port "$port" || return 0
    # || true: under pipefail a free port makes lsof (and a failing ss) exit
    # non-zero through the pipeline, which set -e would turn into a fatal —
    # an empty $hit is the expected "port is free" answer, not an error.
    if have ss; then
        hit="$(ss -ltnpH 2>/dev/null | awk -v pat=":${port}$" '$4 ~ pat' || true)"
    elif have lsof; then
        hit="$(lsof -nP -iTCP:"$port" -sTCP:LISTEN 2>/dev/null | tail -n +2 || true)"
    else
        return 0
    fi
    if [ -n "$hit" ]; then
        warn "$label port $port is already in use by another listener:"
        printf '%s\n' "$hit" | sed 's/^/       /' >&2
        warn "  -> stop that listener or choose a different port, or MailDatos will fail to bind $port."
    fi
}

# check_port25_egress — informational only, never fails the install. Probes
# outbound TCP/25 to a well-known MX host: a prerequisite for the
# optional direct-transport mode, not for
# anything the default resend-mode install needs. Many clouds (default AWS,
# GCP, Hetzner new accounts, all residential) block it.
check_port25_egress() {
    local host="gmail-smtp-in.l.google.com" port=25
    if [ "$DRY_RUN" -eq 1 ]; then
        log "port 25 egress: [dry-run] would probe $host:$port (informational — resend mode needs nothing)"
        return 0
    fi
    if have timeout && timeout 5 bash -c "echo >/dev/tcp/$host/$port" 2>/dev/null; then
        log "port 25 egress: OK (reached $host:$port) — direct-mode transport is possible on this box"
    else
        warn "port 25 egress: blocked or unreachable ($host:$port) — informational only, resend mode is unaffected. direct-mode transport (optional) needs this open; ask your hosting provider if you plan to use it."
    fi
}

# preflight — run near the top of every real (non-uninstall) run. Every check
# either fails early with a clear fix hint, or warns and continues. In --dry-run
# nothing is fatal so the whole flow can be shown on a non-Ubuntu box.
preflight() {
    printf '\n\033[1;36mPreflight checks\033[0m\n'

    # 1. Running as root (require_root already hard-fails a non-root real run).
    if [ "$DRY_RUN" -eq 1 ]; then
        log "root: not required in --dry-run"
    else
        log "root: OK"
    fi

    # 2. Debian/Ubuntu family — this installer drives apt + systemd directly.
    if have apt-get; then
        log "OS: Debian/Ubuntu family (apt-get present) — OK"
    elif [ "$DRY_RUN" -eq 1 ]; then
        warn "OS: no apt-get found — this installer targets Ubuntu/Debian. (dry-run continues anyway)"
    else
        die "no apt-get found: this installer targets Ubuntu/Debian (22.04/24.04). Run it on a Debian-family host, or perform the apt steps by hand."
    fi

    # 3. psql client — used for local database provisioning and admin discovery.
    if have psql; then
        log "psql client: present — OK"
    elif [ "$SKIP_DB" -eq 1 ]; then
        log "psql client: absent, but --skip-db is set — OK"
    elif have apt-get && confirm INSTALL_PSQL "psql (postgresql-client) not found — install it now? (used for local Postgres provisioning)" y; then
        log "installing postgresql-client"
        run env DEBIAN_FRONTEND=noninteractive apt-get update -qq
        run env DEBIAN_FRONTEND=noninteractive apt-get install -y -qq postgresql-client
    else
        warn "psql client absent — managed/remote databases still work, but automatic local Postgres provisioning and admin discovery are unavailable."
    fi

    # 4. Postgres reachability, when a URL is already known (existing .env or
    #    MD_DB_URL in the environment) — surface a dead DB before any real work.
    local url="${MD_DB_URL:-}"
    if [ -z "$url" ] && [ -f "$ENV_FILE" ]; then
        load_env_values
        url="$DB_URL"
    fi
    if [ "$SKIP_DB" -eq 0 ] && [ -n "$url" ] && have psql; then
        if [ "$DRY_RUN" -eq 1 ]; then
            log "Postgres: [dry-run] would test the configured MD_DB_URL before any install work"
        elif psql "$url" -tAc 'SELECT 1' >/dev/null 2>&1; then
            log "Postgres: reachable with the configured MD_DB_URL — OK"
        else
            warn "Postgres: NOT reachable with the configured MD_DB_URL. Check the host/credentials/network; the database step will re-prompt for a URL."
        fi
    fi

    # 5. Ports we intend to bind. Skip the mail ports when our own service is
    #    already up (a re-run/reconfigure would just see itself holding them).
    if [ "$ROUNDCUBE_ONLY" -eq 0 ] && ! systemctl is-active --quiet "${SERVICE_NAME}.service" 2>/dev/null; then
        check_port_free "Admin API" "$(port_of "${MD_HTTP_ADDR:-${HTTP_ADDR:-:8080}}")"
        check_port_free "SMTP"      "$(port_of "${MD_SMTP_ADDR:-${SMTP_ADDR:-:587}}")"
        check_port_free "IMAP"      "$(port_of "${MD_IMAP_ADDR:-${IMAP_ADDR:-:993}}")"
    fi
    case " $ADMIN_PROXY $WEBMAIL_PROXY " in
        *\ ssl\ *) check_port_free "nginx HTTP" 80; check_port_free "nginx HTTPS" 443 ;;
        *)          check_port_free "nginx HTTP" 80 ;;
    esac
    [ "$ROUNDCUBE_ONLY" -eq 1 ] && check_port_free "nginx HTTP" 80

    # 6. Existing install — distinguish an update/reconfigure from a reinstall.
    if [ -d "$MD_HOME" ]; then
        log "$MD_HOME already exists — routine updates and --reconfigure may continue in place."
        warn "For a full reinstall, stop here and run: sudo bash ./scripts/uninstall.sh"
        warn "Choose the safe uninstall to preserve the database, etc/.env, and certificates; use --purge only to delete them."
    fi

    # 7. Port 25 egress — informational only (direct-mode prerequisite).
    check_port25_egress
}

# --- uninstall ---

drop_local_database() {
    # Only ever drops a LOCAL database — never a remote/managed one — and only
    # the database + role that MD_DB_URL actually names. Irreversible, so it
    # always confirms (unless --purge-db / PURGE_DB=y pre-authorizes it).
    [ -f "$ENV_FILE" ] || { warn "no $ENV_FILE — cannot identify a database to drop; leaving Postgres alone"; return; }
    local url
    # || true: under pipefail a missing MD_DB_URL line would abort the whole
    # uninstall via set -e; an empty url is handled by the case below.
    url=$(grep -E '^MD_DB_URL=' "$ENV_FILE" 2>/dev/null | head -1 | cut -d= -f2- || true)
    case "$url" in
        *@localhost:*|*@127.0.0.1:*) ;;
        *) log "database is remote/managed (not local) — leaving it untouched"; return ;;
    esac
    # Drop what MD_DB_URL actually names, not a hardcoded pair: an operator who
    # pointed MailDatos at a hand-made local database would otherwise keep the
    # data they asked to destroy while a same-named database from another
    # install got dropped instead.
    local creds hostpart dbname dbuser
    creds="${url#*://}"          # user:pass@host:port/dbname?params
    hostpart="${creds#*@}"       # host:port/dbname?params
    dbname="${hostpart#*/}"      # dbname?params  (no slash -> unchanged)
    case "$hostpart" in */*) dbname="${dbname%%\?*}" ;; *) dbname="" ;; esac
    case "$creds" in *@*) dbuser="${creds%%@*}"; dbuser="${dbuser%%:*}" ;; *) dbuser="" ;; esac
    if [ -z "$dbname" ] || [ -z "$dbuser" ]; then
        warn "could not parse a database/role out of MD_DB_URL — drop them by hand"; return
    fi
    if ! confirm PURGE_DB "PERMANENTLY DROP the local '$dbname' database and role '$dbuser'? This deletes ALL mailboxes and messages" n; then
        log "keeping the PostgreSQL database and role."; return
    fi
    have psql || { warn "psql not available — drop the '$dbname' database + role '$dbuser' by hand"; return; }
    log "dropping local database '$dbname' + role '$dbuser'"
    run sudo -u postgres dropdb --if-exists "$dbname"
    run sudo -u postgres psql -q -c "DROP ROLE IF EXISTS \"$dbuser\"" 2>/dev/null || warn "could not drop role '$dbuser' (still in use?)"
}

uninstall() {
    require_root
    banner
    log "stopping and disabling ${SERVICE_NAME}.service"
    run systemctl stop "${SERVICE_NAME}.service" 2>/dev/null || true
    run systemctl disable "${SERVICE_NAME}.service" 2>/dev/null || true
    run rm -f "$SYSTEMD_UNIT"
    run systemctl daemon-reload

    log "removing fail2ban jail (if installed)"
    run rm -f "$FAIL2BAN_JAIL" "$FAIL2BAN_FILTER"
    if have fail2ban-client && systemctl is-active --quiet fail2ban 2>/dev/null; then
        run systemctl reload fail2ban 2>/dev/null || run systemctl restart fail2ban
    fi

    # The certbot deploy hook runs on EVERY renewal on this box and ends with
    # "systemctl reload maildatos" — with the unit gone it would fail each
    # renewal from now on. A reinstall puts it back (certbot step).
    log "removing certbot deploy hook (if installed)"
    run rm -f "$CERTBOT_HOOK"

    log "removing admin-panel nginx vhost + by-IP catch-all (if installed)"
    run rm -f "$NGINX_ADMIN_AVAIL" "$NGINX_ADMIN_ENABLED"
    run rm -f "$NGINX_IP_AVAIL" "$NGINX_IP_ENABLED"

    log "removing Roundcube nginx vhost(s) + MailDatos config include (if installed)"
    run rm -f "$NGINX_SITE_AVAIL" "$NGINX_SITE_ENABLED" "$RC_OVERRIDE"
    run rm -f "$NGINX_WEBMAIL_TEST_AVAIL" "$NGINX_WEBMAIL_TEST_ENABLED"
    run rm -f "$NGINX_WEBMAIL_SNIPPET"
    # Strip the @include line we appended to the package's config.inc.php.
    if [ "$DRY_RUN" -eq 0 ] && [ -f "$RC_CONFIG" ]; then
        sed -i "\|$MAILDATOS_MARKER|d; \|@include('$RC_OVERRIDE')|d" "$RC_CONFIG"
    fi
    if have nginx && systemctl is-active --quiet nginx 2>/dev/null; then
        if [ "$DRY_RUN" -eq 1 ] || nginx -t >/dev/null 2>&1; then
            run systemctl reload nginx 2>/dev/null || true
        else
            warn "nginx -t failed after removing the vhost — check 'nginx -t' by hand"
        fi
    fi

    log "removing the binary, its PATH symlink, operator docs, and any legacy copied SQL under $MD_HOME"
    run rm -f "$BIN_SYMLINK"
    run rm -rf "$BIN_DIR" "$SQL_DIR" "$DOCS_DIR"

    if [ "$PURGE" -eq 1 ]; then
        log "--purge: removing config, cert copies, the local database, and the system user too"
        drop_local_database   # reads MD_DB_URL before we delete .env; local-only + confirmed
        run rm -rf "$CONFIG_DIR" "$CERTS_DIR"
        # Drop the now-empty tree if nothing else is left in it.
        run rmdir "$MD_HOME" 2>/dev/null || true
        if id "$SERVICE_USER" >/dev/null 2>&1; then
            run userdel "$SERVICE_USER" 2>/dev/null || warn "could not remove the $SERVICE_USER user (still referenced by files?)"
        fi
        log "purged. Left untouched on purpose:"
        log "  · a remote/managed database (only a local one is dropped — the database and role MD_DB_URL names, and only if confirmed)"
        log "  · the apt packages (roundcube, nginx, php-fpm, fail2ban, postgresql) and Roundcube's own"
        log "    prefs/contacts DB, plus any Let's Encrypt certs under /etc/letsencrypt."
    else
        log "uninstalled. Left untouched on purpose:"
        log "  · $ENV_FILE and the $CERTS_DIR certificate copies (config + secrets)"
        log "  · the $SERVICE_USER system user and the database"
        log "  · the apt packages (roundcube, nginx, php-fpm, fail2ban) and Roundcube's own"
        log "    prefs/contacts DB — only the MailDatos nginx vhosts (admin + webmail) + config"
        log "    include were removed. TLS certs (Let's Encrypt) are kept too."
        log "  · Re-add --purge to also remove etc/.env, certs, and the system user."
        log "    See docs/ROUNDCUBE.md to fully remove the webmail packages."
        log "Safe uninstall complete; you may now run scripts/install.sh for the reinstall."
    fi
    exit 0
}

[ "$DO_UNINSTALL" -eq 1 ] && uninstall

require_root
banner
preflight

# Auto-detect: on an already-installed, running box the normal wizard offers to
# switch to the add-webmail-only path.
maybe_offer_roundcube_only

if [ "$ROUNDCUBE_ONLY" -eq 1 ]; then
    # Only the Roundcube step runs; everything else is the operator's existing,
    # untouched install. Read its config so the webmail points at the real server.
    TOTAL_STEPS=1
    roundcube_only_preflight
fi

if [ "$ROUNDCUBE_ONLY" -eq 0 ]; then

# --- 1. system user ---

step "System user + install tree ($MD_HOME)"
create_system_user() {
    if id "$SERVICE_USER" >/dev/null 2>&1; then
        log "system user $SERVICE_USER already exists"
    else
        log "creating system user $SERVICE_USER (home = $MD_HOME, nologin)"
        run useradd --system --home-dir "$MD_HOME" --no-create-home --shell /usr/sbin/nologin "$SERVICE_USER"
    fi
}

# ensure_md_dirs: lay out /opt/MailDatos with the right owners/modes.
#   $MD_HOME, bin/, docs/       : maildatos:maildatos (the app owns its tree)
#   etc/                        : root:maildatos 750 (holds the secret .env)
#   certs/                      : root:maildatos 750 (cert copies from the hook)
ensure_md_dirs() {
    log "creating $MD_HOME (owned by $SERVICE_USER, config + certs kept root-owned)"
    run install -d -o "$SERVICE_USER" -g "$SERVICE_GROUP" -m 755 "$MD_HOME"
    run install -d -o "$SERVICE_USER" -g "$SERVICE_GROUP" -m 755 "$BIN_DIR"
    run install -d -o "$SERVICE_USER" -g "$SERVICE_GROUP" -m 755 "$DOCS_DIR"
    run install -d -o root -g "$SERVICE_GROUP" -m 750 "$CONFIG_DIR"
    run install -d -o root -g "$SERVICE_GROUP" -m 750 "$CERTS_DIR"
}
create_system_user
ensure_md_dirs
SUMMARY_LINES+=("System user:   $SERVICE_USER (system, nologin, home=$MD_HOME)")
SUMMARY_LINES+=("Install tree:  $MD_HOME (bin, etc, certs, docs)")

# --- 2. build or stage + install the binary ---

step "Binary (build/stage + install)"
stage_binary() {
    if [ "$DRY_RUN" -eq 1 ]; then
        if [ -n "$BINARY_OVERRIDE" ]; then
            log "[dry-run] would stage provided binary: $BINARY_OVERRIDE"
            STAGED_BINARY="$BINARY_OVERRIDE"
        else
            local cand
            for cand in "$REPO_ROOT/maildatos" "$SCRIPT_DIR/maildatos" "$REPO_ROOT/bin/maildatos"; do
                if [ -x "$cand" ]; then
                    log "[dry-run] would use the bundled binary: $cand"
                    STAGED_BINARY="$cand"
                    break
                fi
            done
            if [ -z "$STAGED_BINARY" ]; then
                STAGED_BINARY="$API_DIR/bin/maildatos"
                log "[dry-run] would build from source (make -C api build) or reuse $STAGED_BINARY"
            fi
        fi
        return
    fi

    if [ -n "$BINARY_OVERRIDE" ]; then
        [ -f "$BINARY_OVERRIDE" ] || die "--binary $BINARY_OVERRIDE not found"
        log "using provided binary: $BINARY_OVERRIDE"
        STAGED_BINARY="$BINARY_OVERRIDE"
        return
    fi

    # Auto-detect a prebuilt binary shipped alongside the installer (deploy
    # bundle layout: ./maildatos next to this script's parent). Its presence
    # means "use this, don't build" — so no --binary flag is needed.
    for cand in "$REPO_ROOT/maildatos" "$SCRIPT_DIR/maildatos" "$REPO_ROOT/bin/maildatos"; do
        if [ -x "$cand" ]; then
            log "using bundled binary: $cand"
            STAGED_BINARY="$cand"
            return
        fi
    done

    if have go && have make && have pnpm; then
        log "building from source (make -C api build)"
        mkdir -p "$API_DIR/bin"
        make -C "$API_DIR" build
        STAGED_BINARY="$API_DIR/bin/maildatos"
        return
    fi

    if [ -x "$API_DIR/bin/maildatos" ]; then
        warn "go/make/pnpm not all available; reusing existing $API_DIR/bin/maildatos"
        STAGED_BINARY="$API_DIR/bin/maildatos"
        return
    fi

    die "no binary found. This deploy bundle should include a 'maildatos' binary next to the installer — run from the extracted bundle dir, or pass --binary /path/to/maildatos. (To build from source instead, install go + make + pnpm.)"
}
stage_binary

log "installing binary to $BIN_PATH"
run install -o "$SERVICE_USER" -g "$SERVICE_GROUP" -m 755 "$STAGED_BINARY" "$BIN_PATH"
log "linking $BIN_SYMLINK -> $BIN_PATH (keeps the CLI on PATH: maildatos seed-admin, ...)"
run install -d "$(dirname "$BIN_SYMLINK")"
run ln -sf "$BIN_PATH" "$BIN_SYMLINK"
SUMMARY_LINES+=("Binary:        $BIN_PATH (on PATH via $BIN_SYMLINK)")


stage_assets() {
    if [ -d "$SQL_DIR" ]; then
        log "removing legacy on-disk SQL; migrations are embedded in the binary"
        run rm -rf "$SQL_DIR"
    fi

    local notice
    for notice in LICENSE THIRD_PARTY_NOTICES.txt; do
        if [ -f "$REPO_ROOT/$notice" ]; then
            run install -o "$SERVICE_USER" -g "$SERVICE_GROUP" -m 644 "$REPO_ROOT/$notice" "$DOCS_DIR/$notice"
        fi
    done
    if [ -d "$REPO_ROOT/docs" ]; then
        log "copying docs into $DOCS_DIR"
        if [ "$DRY_RUN" -eq 1 ]; then
            printf '\033[0;36m  [dry-run]\033[0m copy %s/docs/*.md -> %s/\n' "$REPO_ROOT" "$DOCS_DIR"
        else
            local d
            for d in "$REPO_ROOT"/docs/*.md; do
                [ -f "$d" ] && install -o "$SERVICE_USER" -g "$SERVICE_GROUP" -m 644 "$d" "$DOCS_DIR/$(basename "$d")"
            done
        fi
    fi
}
stage_assets

# --- 3. /opt/MailDatos/etc/.env ---

step "Configuration ($ENV_FILE)"

gen_password() {
    # URL-safe secret (hex — no characters that need escaping in a connection string).
    if have openssl; then openssl rand -hex 24
    else head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n'; fi
}

# detect_public_ip: best-effort detection so the wizard can offer the box's
# public IP as the default (non-technical operators rarely know it). Empty on
# any failure — the prompt then falls back to blank = skip DNS checks. Skipped
# in dry-run (kept offline for reproducibility).
detect_public_ip() {
    [ "$DRY_RUN" -eq 1 ] && return 0
    have curl || return 0
    local ip
    ip="$(curl -fsS --max-time 3 https://api.ipify.org 2>/dev/null || curl -fsS --max-time 3 https://ifconfig.me 2>/dev/null || true)"
    case "$ip" in
        '') ;;
        *[!0-9a-fA-F:.]*) ;;   # anything but a bare IPv4/IPv6 literal — discard
        *) printf '%s' "$ip" ;;
    esac
}

provision_local_postgres() {
    # Ensure a local PostgreSQL server, create the maildatos role + database with
    # a generated password, and set DB_URL to localhost. Idempotent + re-run safe.
    local dbuser="maildatos" dbname="maildatos" pw

    if [ "$DRY_RUN" -eq 1 ]; then
        log "[dry-run] would install/ensure local PostgreSQL, create role+db '$dbuser', and set MD_DB_URL to postgres://$dbuser:***@localhost:5432/$dbname"
        DB_URL="postgres://$dbuser:GENERATED@localhost:5432/$dbname"
        return 0
    fi

    # 1. Ensure the server is installed and running.
    if ! have pg_ctlcluster && ! ls /usr/lib/postgresql/*/bin/postgres >/dev/null 2>&1; then
        have apt-get || { warn "no apt-get; install PostgreSQL manually, then re-run"; return 1; }
        log "installing PostgreSQL server"
        run apt-get update -qq
        run env DEBIAN_FRONTEND=noninteractive apt-get install -y -qq postgresql
    fi
    run systemctl enable --now postgresql >/dev/null 2>&1 || true
    local n=0
    until sudo -u postgres pg_isready -q >/dev/null 2>&1 || [ "$n" -ge 15 ]; do sleep 1; n=$((n + 1)); done
    sudo -u postgres pg_isready -q >/dev/null 2>&1 || { warn "local PostgreSQL not answering; falling back to manual URL"; return 1; }

    # 2. Password: the ONLY thing we ever ask about the database — and it's optional.
    #    Enter = strong auto-generated password; or type your own. (User & database
    #    name are always 'maildatos'; the connection URL is built for you.)
    pw="${MD_DB_PASSWORD:-}"
    if [ -z "$pw" ] && interactive && [ "$ASSUME_YES" -eq 0 ]; then
        read -rsp "  Database password for '$dbuser' (Enter = auto-generate a strong one): " pw
        echo
    fi
    # The password lands verbatim in the postgres:// URL, which has no escaping
    # for its reserved characters — a pw containing them would produce a URL the
    # server can never parse. Quotes and backslashes are rejected for a second
    # reason: the URL is written into etc/.env, which systemd parses as an
    # EnvironmentFile with its own quoting rules, so they would silently mangle
    # MD_DB_URL and leave the service unable to connect.
    case "$pw" in
        *[@:/?#%\'\"\\\ ]*)
            warn "password contains characters that would break the connection URL or the systemd environment file (@ : / ? # % ' \" \\ or spaces) — auto-generating a safe one instead"
            pw=""
            ;;
    esac
    [ -n "$pw" ] || { pw="$(gen_password)"; log "generated a strong database password (stored in $ENV_FILE)"; }
    # SQL string literals escape ' by doubling it. The statement is fed to psql
    # over stdin (printf is a builtin) so the password never appears in the
    # process list, and nothing in it is shell-expanded.
    local pw_sql
    pw_sql="${pw//"'"/"''"}"
    if sudo -u postgres psql -tAc "SELECT 1 FROM pg_roles WHERE rolname='$dbuser'" 2>/dev/null | grep -q 1; then
        log "postgres role '$dbuser' exists — refreshing its password"
        printf "ALTER ROLE %s LOGIN PASSWORD '%s';\n" "$dbuser" "$pw_sql" \
            | sudo -u postgres psql -q -v ON_ERROR_STOP=1 || { warn "could not alter role $dbuser"; return 1; }
    else
        log "creating postgres role '$dbuser'"
        printf "CREATE ROLE %s LOGIN PASSWORD '%s';\n" "$dbuser" "$pw_sql" \
            | sudo -u postgres psql -q -v ON_ERROR_STOP=1 || { warn "could not create role $dbuser"; return 1; }
    fi
    if ! sudo -u postgres psql -tAc "SELECT 1 FROM pg_database WHERE datname='$dbname'" 2>/dev/null | grep -q 1; then
        log "creating database '$dbname' owned by '$dbuser'"
        sudo -u postgres createdb -O "$dbuser" "$dbname" || { warn "could not create database $dbname"; return 1; }
    else
        log "database '$dbname' already exists — reusing"
    fi

    DB_URL="postgres://$dbuser:$pw@localhost:5432/$dbname"
    log "local PostgreSQL ready — MailDatos will use $dbuser@localhost/$dbname (password stored in $ENV_FILE)"
    return 0
}

prompt_db_url() {
    # Manual entry — for a remote/managed Postgres or an existing database.
    local val
    while true; do
        val=$(prompt MD_DB_URL "PostgreSQL URL (postgres://user:pass@host:5432/dbname)" "${MD_DB_URL:-postgres://maildatos:CHANGE_ME@localhost:5432/maildatos}")
        case "$val" in
            postgres://*|postgresql://*) DB_URL="$val"; return ;;
        esac
        warn "MD_DB_URL must start with postgres:// (got: ${val:-<empty>})"
        interactive || { DB_URL="$val"; warn "non-interactive; keeping it as-is"; return; }
    done
}

configure_database() {
    # If a URL is already configured (--reconfigure over an existing .env), keep it by default.
    if [ -n "${MD_DB_URL:-}" ]; then
        local masked="${MD_DB_URL%%://*}://…@${MD_DB_URL##*@}"
        if confirm KEEP_DB "Keep the existing database ($masked)?" y; then
            DB_URL="$MD_DB_URL"; return
        fi
    fi
    # Default (recommended for most users): let the installer set up PostgreSQL locally.
    if confirm AUTO_DB "Set up a local PostgreSQL database automatically? (recommended — no database knowledge needed)" y; then
        provision_local_postgres && return
        warn "automatic setup didn't complete — enter a PostgreSQL URL manually"
    fi
    # Advanced: remote/managed Postgres, or an existing DB.
    prompt_db_url
}

validate_addr() {
    # validate_addr LABEL ADDR — warn (do not die) on an unparseable port.
    local label="$1" addr="$2" port
    port="$(port_of "$addr")"
    valid_port "$port" || warn "$label listen address '$addr' has no valid port; the service may fail to bind"
}

validate_tls_pair() {
    # Both set or both empty; if set, the files must exist and be readable by
    # the maildatos user. Warnings only — never fatal.
    if [ -n "$TLS_CERT" ] && [ -z "$TLS_KEY" ]; then
        warn "MD_TLS_CERT is set but MD_TLS_KEY is empty — TLS will not activate"
    elif [ -z "$TLS_CERT" ] && [ -n "$TLS_KEY" ]; then
        warn "MD_TLS_KEY is set but MD_TLS_CERT is empty — TLS will not activate"
    fi
    if [ -n "$TLS_CERT" ] && [ -n "$TLS_KEY" ] && [ "$DRY_RUN" -eq 0 ]; then
        local f
        for f in "$TLS_CERT" "$TLS_KEY"; do
            if [ ! -f "$f" ]; then
                warn "TLS file $f does not exist yet (certbot step or your deploy hook must create it)"
            elif ! sudo -u "$SERVICE_USER" test -r "$f" 2>/dev/null; then
                warn "TLS file $f is not readable by the $SERVICE_USER user — fix ownership (see docs/TLS.md)"
            fi
        done
    fi
}

write_env_file() {
    if [ -f "$ENV_FILE" ] && [ "$RECONFIGURE" -eq 0 ]; then
        log "$ENV_FILE already exists; keeping it (pass --reconfigure to rewrite)"
        load_env_values
        validate_addr "SMTP" "$SMTP_ADDR"
        validate_addr "IMAP" "$IMAP_ADDR"
        validate_addr "Admin API" "$HTTP_ADDR"
        [ -n "$MX_ADDR" ] && validate_addr "Direct-transport MX" "$MX_ADDR"
        validate_tls_pair
        return
    fi

    if [ ! -t 0 ] && [ "$ASSUME_YES" -eq 0 ] && [ "$DRY_RUN" -eq 0 ] && [ -z "${MD_DB_URL:-}" ]; then
        die "$ENV_FILE does not exist and this is a non-interactive run with no MD_DB_URL set; export config vars first, pass --yes, or run interactively"
    fi

    # Reconfigure rewrites etc/.env from scratch by design (nothing is backed up
    # or restored). The prompts below therefore offer FACTORY defaults, not the
    # values currently in the file — so say that plainly before the operator
    # starts pressing Enter through a live configuration.
    if [ -f "$ENV_FILE" ] && [ "$RECONFIGURE" -eq 1 ]; then
        warn "--reconfigure rewrites $ENV_FILE FROM SCRATCH. The prompts below start from factory defaults, NOT your current settings — anything you do not re-enter (TLS paths, Resend keys, listen addresses) is cleared. The current file is shown below; copy anything you want to keep."
        if [ "$DRY_RUN" -eq 0 ]; then
            sed -e 's/^\(MD_DB_URL=\).*/\1<hidden>/' \
                -e 's/^\(RESEND_API_KEY=\).*/\1<hidden>/' \
                -e 's/^\(RESEND_WEBHOOK_SECRET=\).*/\1<hidden>/' "$ENV_FILE" | sed 's/^/      /'
        fi
        interactive && { printf '  Press Enter to continue, or Ctrl-C to abort: '; read -r _; }
    fi

    log "configuring $ENV_FILE"
    # THE domain question — asked once. Everything domain-shaped later (the
    # direct-transport FQDN, the certbot/admin/webmail hostnames, the admin
    # email, and the DNS summary) derives its default from this, using the
    # standard record names mail.<domain>, admin.<domain>, webmail.<domain>.
    PRIMARY_DOMAIN=$(prompt MD_PRIMARY_DOMAIN "Mail domain this server will host, e.g. yourcompany.com (blank = add domains later in the admin panel)" "${MD_PRIMARY_DOMAIN:-}")
    configure_database
    HTTP_ADDR=$(prompt MD_HTTP_ADDR "Admin API listen address" "${MD_HTTP_ADDR:-:8080}")
    SMTP_ADDR=$(prompt MD_SMTP_ADDR "SMTP submission listen address" "${MD_SMTP_ADDR:-:587}")
    IMAP_ADDR=$(prompt MD_IMAP_ADDR "IMAP listen address" "${MD_IMAP_ADDR:-:993}")
    PUBLIC_IP=$(prompt MD_PUBLIC_IP "This server's public IP (for DNS checks; blank = skip)" "${MD_PUBLIC_IP:-$(detect_public_ip)}")
    HELO_NAME=$(prompt MD_HELO_NAME "Mail server FQDN for direct transport (direct mode only)" "${MD_HELO_NAME:-${PRIMARY_DOMAIN:+mail.$PRIMARY_DOMAIN}}")
    MX_ADDR=$(prompt MD_MX_ADDR "Direct-transport inbound MX listen address, e.g. :25 (optional — blank = disabled)" "${MD_MX_ADDR:-}")
    TLS_CERT=$(prompt MD_TLS_CERT "TLS certificate path (blank = plaintext dev mode / configure via certbot step)" "${MD_TLS_CERT:-}")
    TLS_KEY=$(prompt MD_TLS_KEY "TLS key path" "${MD_TLS_KEY:-}")
    RESEND_KEY=$(prompt RESEND_API_KEY "Resend API key (blank = configure later)" "${RESEND_API_KEY:-}")
    RESEND_SECRET=$(prompt RESEND_WEBHOOK_SECRET "Resend webhook signing secret" "${RESEND_WEBHOOK_SECRET:-}")
    LOG_LEVEL=$(prompt MD_LOG_LEVEL "Log level" "${MD_LOG_LEVEL:-info}")

    validate_addr "SMTP" "$SMTP_ADDR"
    validate_addr "IMAP" "$IMAP_ADDR"
    validate_addr "Admin API" "$HTTP_ADDR"
    [ -n "$MX_ADDR" ] && validate_addr "Direct-transport MX" "$MX_ADDR"
    validate_tls_pair

    persist_env_file

    if [ -z "$TLS_CERT" ]; then
        warn "no TLS cert configured — SMTP/IMAP will run in plaintext dev mode until MD_TLS_CERT/KEY are set (certbot step below can do this)"
    fi
}

persist_env_file() {
    # etc/.env holds secrets (DB URL, Resend keys): dir + file are root-owned,
    # group-readable by the service user only (640 root:maildatos).
    run install -d -o root -g "$SERVICE_GROUP" -m 750 "$CONFIG_DIR"
    write_file "$ENV_FILE" <<EOF
# Written by scripts/install.sh — re-run with --reconfigure to regenerate.
MD_PRIMARY_DOMAIN=$PRIMARY_DOMAIN
MD_DB_URL=$DB_URL
MD_HTTP_ADDR=$HTTP_ADDR
MD_SMTP_ADDR=$SMTP_ADDR
MD_IMAP_ADDR=$IMAP_ADDR
MD_PUBLIC_IP=$PUBLIC_IP
MD_HELO_NAME=$HELO_NAME
MD_MX_ADDR=$MX_ADDR
MD_TLS_CERT=$TLS_CERT
MD_TLS_KEY=$TLS_KEY
MD_WEBMAIL_URL=$WEBMAIL_URL
RESEND_API_KEY=$RESEND_KEY
RESEND_WEBHOOK_SECRET=$RESEND_SECRET
MD_ALLOW_UNSIGNED_WEBHOOKS=false
MD_LOG_LEVEL=$LOG_LEVEL
EOF
    run chown "root:$SERVICE_GROUP" "$ENV_FILE"
    run chmod 640 "$ENV_FILE"
}

write_env_file
SUMMARY_LINES+=("Config file:   $ENV_FILE (root:$SERVICE_GROUP 640)")

# --- 4. database schema + procs ---

step "Database (embedded versioned migrations)"

# Set to 1 only once migrations have actually run, so the summary can never
# claim a schema that --skip-db, an empty MD_DB_URL, or --dry-run skipped.
DB_APPLIED=0

apply_database() {
    if [ "$SKIP_DB" -eq 1 ]; then
        log "skipping database setup (--skip-db)"
        return
    fi
    [ -n "$DB_URL" ] || { warn "MD_DB_URL empty; skipping database setup"; return; }
    if [ "$DRY_RUN" -eq 1 ]; then
        log "[dry-run] would run $BIN_PATH db-migrate using MD_DB_URL from $ENV_FILE"
        return
    fi
    log "applying embedded versioned migrations + stored procedures"
    # Run from the etc dir so the binary's godotenv picks up the full .env:
    # db-migrate also imports legacy env config (RESEND_API_KEY, webhook
    # secret, direct-mode settings) into the database, and those values are
    # only present in $ENV_FILE, not in the installer's own environment.
    if ! (cd "$(dirname "$ENV_FILE")" && env MD_DB_URL="$DB_URL" "$BIN_PATH" db-migrate); then
        die "database migration failed; fix MD_DB_URL in $ENV_FILE, then re-run with --reconfigure"
    fi
    DB_APPLIED=1
}
apply_database
if [ "$DB_APPLIED" -eq 1 ]; then
    SUMMARY_LINES+=("Database:      embedded versioned migrations applied")
elif [ "$DRY_RUN" -eq 1 ] && [ "$SKIP_DB" -eq 0 ] && [ -n "$DB_URL" ]; then
    SUMMARY_LINES+=("Database:      would apply embedded versioned migrations (dry run)")
else
    SUMMARY_LINES+=("Database:      NOT applied — schema/procs were skipped; run without --skip-db (and with MD_DB_URL set) before using the server")
    NEXT_STEPS+=("Apply the database schema: sudo bash ./scripts/install.sh --reconfigure  (the server cannot serve requests until migrations run)")
fi

# --- 5. systemd unit ---

step "systemd unit"
install_systemd_unit() {
    log "installing systemd unit at $SYSTEMD_UNIT"
    write_file "$SYSTEMD_UNIT" <<EOF
[Unit]
Description=MailDatos (SMTP/IMAP/Admin API)
Documentation=file://$DOCS_DIR
After=network-online.target postgresql.service
Wants=network-online.target

[Service]
Type=simple
User=$SERVICE_USER
Group=$SERVICE_GROUP
WorkingDirectory=$MD_HOME
EnvironmentFile=$ENV_FILE
ExecStart=$BIN_PATH serve
# SIGHUP = reload TLS certs without restart (docs/TLS.md §2; certbot hook
# relies on "systemctl reload maildatos" working).
ExecReload=/bin/kill -HUP \$MAINPID
Restart=on-failure
RestartSec=5

# 587/993 are unprivileged ports already, but this also covers an operator
# choosing a privileged listen port (e.g. 25/465/443) without running as root.
AmbientCapabilities=CAP_NET_BIND_SERVICE
CapabilityBoundingSet=CAP_NET_BIND_SERVICE
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
PrivateTmp=true
PrivateDevices=true
ProtectKernelTunables=true
ProtectKernelModules=true
ProtectControlGroups=true
ProtectClock=true
ProtectProc=invisible
RestrictSUIDSGID=true
RestrictAddressFamilies=AF_UNIX AF_INET AF_INET6
LockPersonality=true
MemoryDenyWriteExecute=true
UMask=0077

[Install]
WantedBy=multi-user.target
EOF
    run systemctl daemon-reload
}
install_systemd_unit
SUMMARY_LINES+=("systemd unit:  $SYSTEMD_UNIT")

# --- 6. fail2ban (OS-level banning layered on the in-app ban system) ---

step "fail2ban jail"
install_fail2ban_pkg() {
    # python3-systemd backs fail2ban's "backend = systemd" (journal reading);
    # without it the jail below silently never matches anything.
    if have fail2ban-client; then return 0; fi
    if have apt-get; then
        run env DEBIAN_FRONTEND=noninteractive apt-get update -qq
        run env DEBIAN_FRONTEND=noninteractive apt-get install -y -qq fail2ban python3-systemd
    elif have dnf; then
        run dnf install -y -q fail2ban python3-systemd
    elif have yum; then
        run yum install -y -q fail2ban python3-systemd
    else
        warn "no supported package manager (apt-get/dnf/yum) found; install fail2ban manually"
        return 1
    fi
}

install_fail2ban() {
    if [ "$SKIP_FAIL2BAN" -eq 1 ]; then
        log "skipping fail2ban setup (--skip-fail2ban)"
        return
    fi
    if ! install_fail2ban_pkg; then
        return
    fi

    log "configuring fail2ban jail for $SERVICE_NAME"
    write_file "$FAIL2BAN_FILTER" <<'EOF'
# Matches MailDatos's "auth failure" log line, emitted on every failed
# SMTP AUTH / IMAP LOGIN / admin API login (see internal/usecase/mail/identity.go and
# internal/usecase/panel/auth.go). This is OS-level banning
# layered on top of the app's own escalating in-memory ban (sp_auth_record) —
# belt and suspenders, not a replacement.
[Definition]
failregex = msg="auth failure" proto=\S+ ip=<HOST>
ignoreregex =
EOF

    local http_port smtp_port imap_port
    http_port="$(port_of "$HTTP_ADDR")"
    smtp_port="$(port_of "$SMTP_ADDR")"
    imap_port="$(port_of "$IMAP_ADDR")"

    write_file "$FAIL2BAN_JAIL" <<EOF
[$SERVICE_NAME]
enabled = true
backend = systemd
journalmatch = _SYSTEMD_UNIT=${SERVICE_NAME}.service
filter = $SERVICE_NAME
port = ${smtp_port:-587},${imap_port:-993},${http_port:-8080}
protocol = tcp
maxretry = 5
findtime = 15m
bantime = 1h
bantime.increment = true
bantime.maxtime = 1d
EOF

    run systemctl enable --now fail2ban
    run systemctl reload fail2ban 2>/dev/null || run systemctl restart fail2ban
}
install_fail2ban
[ "$SKIP_FAIL2BAN" -eq 1 ] || SUMMARY_LINES+=("fail2ban:      jail '$SERVICE_NAME' (journald backend)")

# --- 7. enable + start ---

step "Enable + start service"
if systemctl is-active --quiet "${SERVICE_NAME}.service" 2>/dev/null; then
    # Routine-update re-run: enable --now is a no-op on an active unit and
    # would leave the OLD binary running — restart so the update takes effect.
    log "service already running — restarting ${SERVICE_NAME}.service to pick up the updated binary + config"
    run systemctl restart "${SERVICE_NAME}.service"
else
    log "enabling and starting ${SERVICE_NAME}.service"
    run systemctl enable --now "${SERVICE_NAME}.service"
fi
if [ "$DRY_RUN" -eq 0 ]; then
    sleep 1
    systemctl --no-pager status "${SERVICE_NAME}.service" || true
fi

# --- 8. first-admin seeding ---

step "First admin account"

admin_exists() {
    [ "$DRY_RUN" -eq 1 ] && return 1   # pretend none so the flow is shown
    have psql || return 1
    local n
    # Admins live in the unified accounts table (is_admin flag) — the old
    # admin_users table no longer exists.
    n=$(psql "$DB_URL" -tAc 'SELECT count(*) FROM accounts WHERE is_admin' 2>/dev/null || echo 0)
    [ "${n:-0}" -gt 0 ] 2>/dev/null
}

seed_first_admin() {
    if [ "$SKIP_DB" -eq 1 ]; then
        log "database step was skipped; skipping admin seeding too"
        NEXT_STEPS+=("Create your first admin: maildatos seed-admin --email you@example.com --password '...'")
        return
    fi
    if admin_exists; then
        log "an admin account already exists; skipping seeding"
        return
    fi
    if ! interactive && [ "$DRY_RUN" -eq 0 ]; then
        log "non-interactive run; not prompting for an admin"
        NEXT_STEPS+=("Create your first admin: maildatos seed-admin --email you@example.com --password '...'")
        return
    fi

    local email name pw pw2
    if [ "$DRY_RUN" -eq 1 ]; then
        log "[dry-run] would prompt for admin email + password (min 10 chars, entered twice)"
        log "[dry-run] would offer to host the email's domain (default Yes) so the admin gets a real mailbox"
        log "[dry-run] would run: maildatos seed-admin --email <email> --password <hidden> --name <name> [--host-domain]"
        NEXT_STEPS+=("Log in at http://<server-ip>/ with the admin you seed (nginx :80 front door)")
        return
    fi

    # This is the panel login — an empty or malformed address would make
    # seed-admin fail at the very end of the wizard, so validate up front.
    # With a mail domain configured, Enter accepts admin@<that domain>.
    while true; do
        if [ -n "$PRIMARY_DOMAIN" ]; then
            read -rp "Admin email [admin@$PRIMARY_DOMAIN]: " email
            email="${email:-admin@$PRIMARY_DOMAIN}"
        else
            read -rp "Admin email: " email
        fi
        case "$email" in
            *@*.*) break ;;
            *) warn "enter a valid email address (you@example.com) — it becomes your admin panel login" ;;
        esac
    done
    name=$(prompt ADMIN_NAME "Admin display name" "Owner")
    while true; do
        read -rsp "Admin password (min 10 chars): " pw; printf '\n'
        read -rsp "Confirm password: " pw2; printf '\n'
        if [ "$pw" != "$pw2" ]; then
            warn "passwords did not match; try again"
        elif [ "${#pw}" -lt 10 ]; then
            warn "password must be at least 10 characters; try again"
        else
            break
        fi
    done

    # Host the admin's domain right away (default Yes) so the admin is a real
    # mailbox from day one instead of a dormant panel-only account. Say No when
    # the login address lives on a foreign provider (e.g. a gmail address) —
    # hosting that domain here would wrongly claim its mail as local.
    local admin_domain host_args=()
    admin_domain="${email##*@}"
    if [ "$admin_domain" = "${PRIMARY_DOMAIN:-}" ]; then
        # It's the mail domain the operator already told us about — host it,
        # no extra question.
        log "hosting $admin_domain so $email gets a real mailbox"
        host_args=(--host-domain)
    elif confirm HOST_ADMIN_DOMAIN "Host $admin_domain on this server now so $email gets a real mailbox? (No if it's a foreign address, e.g. gmail)" y; then
        host_args=(--host-domain)
    fi

    log "seeding first admin ($email)"
    # seed-admin needs MD_DB_URL. Read it literally (grep, not sourcing): a DB
    # password containing $ or quotes must reach the binary exactly as written —
    # sourcing lets the shell expand it, while systemd's EnvironmentFile (which
    # the service uses) does not, so the two would silently disagree.
    local db_url
    db_url=$(grep -E '^MD_DB_URL=' "$ENV_FILE" 2>/dev/null | head -1 | cut -d= -f2- || true)
    if env MD_DB_URL="$db_url" "$BIN_PATH" seed-admin --email "$email" --password "$pw" --name "$name" "${host_args[@]}"; then
        if [ "${#host_args[@]}" -gt 0 ]; then
            SUMMARY_LINES+=("First admin:   $email (owner) — $admin_domain hosted, mailbox ready")
        else
            SUMMARY_LINES+=("First admin:   $email (owner) — panel-only until $admin_domain is hosted")
        fi
    else
        warn "seed-admin FAILED — without an admin you cannot log in to the panel."
        warn "Seed one manually after install finishes (command also listed under Next steps)."
        NEXT_STEPS+=("Seed your first admin: url=\$(sudo grep '^MD_DB_URL=' $ENV_FILE | cut -d= -f2-) && sudo env MD_DB_URL=\"\$url\" $BIN_PATH seed-admin --email you@example.com --password 'min 10 chars'")
    fi
}
seed_first_admin

# --- 9. optional: Let's Encrypt certificate via certbot ---

step "TLS certificate (Let's Encrypt / certbot, optional)"

install_certbot_hook() {
    log "installing certbot deploy hook at $CERTBOT_HOOK"
    run install -d -m 755 "$(dirname "$CERTBOT_HOOK")"
    write_file "$CERTBOT_HOOK" <<EOF
#!/bin/sh
# Publishes each Let's Encrypt renewal to a path the unprivileged $SERVICE_USER
# user can read, then reloads MailDatos (SIGHUP). See docs/TLS.md §3.
set -eu
install -d -m 750 -o root -g $SERVICE_GROUP $CERTS_DIR
install -m 644 -o root -g $SERVICE_GROUP "\$RENEWED_LINEAGE/fullchain.pem" $CERTS_DIR/fullchain.pem
install -m 640 -o root -g $SERVICE_GROUP "\$RENEWED_LINEAGE/privkey.pem"  $CERTS_DIR/privkey.pem
systemctl reload $SERVICE_NAME
EOF
    run chmod 755 "$CERTBOT_HOOK"
}

run_certbot() {
    if [ -n "$TLS_CERT" ] && [ -n "$TLS_KEY" ] && [ "$RECONFIGURE" -eq 0 ]; then
        # A reinstall after the safe uninstall lands here: .env still points at
        # our published cert copies, but the uninstall removed the deploy hook.
        # Put it back or renewals stop publishing into $CERTS_DIR (and stop
        # reloading the service).
        case "$TLS_CERT" in
            "$CERTS_DIR"/*) [ -f "$CERTBOT_HOOK" ] || install_certbot_hook ;;
        esac
        log "TLS already configured (MD_TLS_CERT/KEY set); leaving it. Renewal is handled by certbot's timer."
        NEXT_STEPS+=("Verify TLS from a client per docs/TLS.md §4 (openssl s_client on :993 and :587)")
        return
    fi
    local cert_default=n
    [ -n "$PRIMARY_DOMAIN" ] && cert_default=y
    if ! confirm RUN_CERTBOT "Obtain a Let's Encrypt certificate now with certbot --standalone?" "$cert_default"; then
        log "skipping certbot. To enable TLS later, follow docs/TLS.md (§3 certbot deploy hook)"
        NEXT_STEPS+=("Enable TLS: issue a cert and set MD_TLS_CERT/KEY — see docs/TLS.md")
        return
    fi

    MAIL_HOSTNAME=$(prompt MAIL_HOSTNAME "Mail server hostname for the certificate" "${MAIL_HOSTNAME:-mail.${PRIMARY_DOMAIN:-example.com}}")

    if ! have certbot; then
        log "installing certbot"
        if have apt-get; then
            run env DEBIAN_FRONTEND=noninteractive apt-get update -qq
            run env DEBIAN_FRONTEND=noninteractive apt-get install -y -qq certbot
        else
            warn "no apt-get; install certbot manually then re-run with --reconfigure"
            return
        fi
    fi

    install_certbot_hook

    log "requesting certificate for $MAIL_HOSTNAME (certbot --standalone; needs :80 reachable)"
    if run certbot certonly --standalone --non-interactive --agree-tos \
            -m "${CERTBOT_EMAIL:-admin@${MAIL_HOSTNAME#*.}}" -d "$MAIL_HOSTNAME"; then
        # Point the service at the published (group-readable) copies from the hook.
        set_env_var MD_TLS_CERT "$CERTS_DIR/fullchain.pem"
        set_env_var MD_TLS_KEY  "$CERTS_DIR/privkey.pem"
        TLS_CERT="$CERTS_DIR/fullchain.pem"
        TLS_KEY="$CERTS_DIR/privkey.pem"
        log "reloading $SERVICE_NAME to pick up the certificate"
        run systemctl reload "$SERVICE_NAME"
        SUMMARY_LINES+=("TLS:           Let's Encrypt cert for $MAIL_HOSTNAME (auto-renew via certbot timer)")
    else
        warn "certbot failed — TLS not configured. Check DNS/port 80 and see docs/TLS.md, then re-run with --reconfigure"
    fi
}
run_certbot

# --- 10. optional: nginx reverse proxy in front of the admin panel ---

step "Admin panel reverse proxy (nginx, optional)"

# admin_proxy_body PORT: emit (stdout) the nginx location block that proxies the
# whole host to the admin backend on loopback. All the forwarded headers the
# app's trusted-proxy middleware consumes (X-Real-IP / X-Forwarded-For) are set
# here, plus websocket-safe Upgrade/Connection (harmless, future-proof).
admin_proxy_body() {
    local port="$1" forwarded_proto="${2:-\$scheme}"
    cat <<EOF
    # Webmail at /webmail/ when Roundcube is installed (glob = optional).
    $NGINX_WEBMAIL_SNIPPET_INCLUDE

    location / {
        proxy_pass http://127.0.0.1:$port;
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $forwarded_proto;
        proxy_set_header Upgrade \$http_upgrade;
        proxy_set_header Connection \$connection_upgrade;
    }
EOF
}

# write_admin_plain HOST PORT COMMENT: a :80-only proxy vhost.
write_admin_plain() {
    local host="$1" port="$2" comment="$3" body
    # Plain origin mode is intended for an upstream TLS terminator, whose
    # X-Forwarded-Proto=https must survive so browser session cookies stay Secure.
    body="$(admin_proxy_body "$port" "\$http_x_forwarded_proto")"
    write_file "$NGINX_ADMIN_AVAIL" <<EOF
$MAILDATOS_MARKER
$comment
map \$http_upgrade \$connection_upgrade { default upgrade; '' close; }
server {
    listen 80;
    listen [::]:80;
    server_name $host;

$body
}
EOF
}

# write_admin_ssl HOST PORT CERT KEY: 443 proxy vhost + a 80→443 redirect.
write_admin_ssl() {
    local host="$1" port="$2" cert="$3" key="$4" body
    body="$(admin_proxy_body "$port" "\$scheme")"
    write_file "$NGINX_ADMIN_AVAIL" <<EOF
$MAILDATOS_MARKER
# MailDatos admin panel reverse proxy — HTTPS (edge TLS). Port 80 redirects to 443.
map \$http_upgrade \$connection_upgrade { default upgrade; '' close; }
server {
    listen 80;
    listen [::]:80;
    server_name $host;
    location / { return 301 https://\$host\$request_uri; }
}
server {
    listen 443 ssl;
    listen [::]:443 ssl;
    server_name $host;

    ssl_certificate $cert;
    ssl_certificate_key $key;

$body
}
EOF
}

configure_admin_proxy() {
    local mode="$ADMIN_PROXY" panel_port
    # Same self-heal as the webmail step: a surviving admin vhost pointing at
    # purged certificates would fail nginx -t and take every site down.
    [ "$DRY_RUN" -eq 1 ] || prune_vhost_missing_certs "$NGINX_ADMIN_AVAIL" "$NGINX_ADMIN_ENABLED"
    if [ -z "$mode" ]; then
        if interactive; then
            log "How should the admin panel be served?"
            log "  http = nginx on port 80 (default) — reachable at http://<server-ip>/ and"
            log "         at any domain pointed here. Webmail rides along at /webmail/."
            log "  ssl  = additionally serve a hostname over HTTPS on 443 (needs DNS + a cert)"
            log "  none = no nginx; the app is served directly on $HTTP_ADDR"
            mode=$(prompt ADMIN_PROXY "Admin panel serving mode (http/ssl/none)" "http")
        else
            mode="http"
        fi
    fi
    [ "$mode" = "plain" ] && mode="http"
    case "$mode" in
        none|ssl|http) ;;
        *) warn "unknown admin proxy mode '$mode'; using http"; mode="http" ;;
    esac
    ADMIN_PROXY="$mode"

    if [ "$mode" = "none" ]; then
        log "no nginx — the panel is served directly on $HTTP_ADDR"
        SUMMARY_LINES+=("Admin proxy:   none — panel served directly on $HTTP_ADDR")
        case "$HTTP_ADDR" in
            127.0.0.1:*|localhost:*) ;;
            *) SUMMARY_LINES+=("Admin panel (by IP): http://<server-ip>${HTTP_ADDR}  (open port ${HTTP_ADDR#*:} in your firewall)") ;;
        esac
        return
    fi

    if ! ensure_nginx_pkg; then
        warn "nginx unavailable — skipping the proxy; app left on $HTTP_ADDR"
        ADMIN_PROXY="none"
        return
    fi

    panel_port="$(port_of "$HTTP_ADDR")"; valid_port "$panel_port" || panel_port=8080

    # The catch-all :80 vhost is written in every nginx mode (see
    # write_ip_access_vhost) so http://<server-ip>/ and /webmail/ always work,
    # domain or not. Only the optional HTTPS hostname vhost is added here.
    if [ "$mode" = "ssl" ]; then
        ADMIN_HOST=$(prompt ADMIN_HOST "Hostname to serve over HTTPS (needs DNS pointing here)" "${ADMIN_HOST:-admin.${PRIMARY_DOMAIN:-example.com}}")
        local use_certbot=0
        if confirm RUN_CERTBOT_ADMIN "Obtain a Let's Encrypt cert for $ADMIN_HOST now with certbot --nginx?" y; then
            use_certbot=1
        fi
        if [ "$use_certbot" -eq 1 ]; then
            log "writing starter :80 vhost for $ADMIN_HOST, then letting certbot --nginx add 443 + redirect"
            write_admin_plain "$ADMIN_HOST" "$panel_port" \
"# MailDatos admin panel (HTTPS hostname vhost) — certbot --nginx upgrades this to 443 + redirect.
# By-IP access stays on the catch-all :80 vhost (maildatos-ip)."
            enable_nginx_site "$NGINX_ADMIN_AVAIL" "$NGINX_ADMIN_ENABLED"
            # A failed certbot install must not abort the install: the vhost is
            # already serving :80 and TLS can be added later.
            ensure_certbot_nginx || warn "certbot unavailable — $ADMIN_HOST stays on plain :80 for now"
            log "requesting + installing certificate for $ADMIN_HOST (needs :80 reachable + DNS pointed)"
            if run certbot --nginx --non-interactive --agree-tos --redirect \
                    -m "${CERTBOT_EMAIL:-admin@${ADMIN_HOST#*.}}" -d "$ADMIN_HOST"; then
                ADMIN_URL="https://$ADMIN_HOST"
                SUMMARY_LINES+=("Admin proxy:   nginx :443 for $ADMIN_HOST (Let's Encrypt) → 127.0.0.1:$panel_port")
            else
                warn "certbot failed — $ADMIN_HOST is serving plain :80 until DNS/port 80 is fixed; re-run with --admin-proxy=ssl"
                ADMIN_URL="http://$ADMIN_HOST"
                SUMMARY_LINES+=("Admin proxy:   nginx :80 for $ADMIN_HOST (certbot pending) → 127.0.0.1:$panel_port")
            fi
        else
            local cert key
            cert=$(prompt ADMIN_TLS_CERT "TLS certificate path (fullchain)" "${ADMIN_TLS_CERT:-/etc/letsencrypt/live/$ADMIN_HOST/fullchain.pem}")
            key=$(prompt ADMIN_TLS_KEY "TLS private key path" "${ADMIN_TLS_KEY:-/etc/letsencrypt/live/$ADMIN_HOST/privkey.pem}")
            log "writing HTTPS vhost $NGINX_ADMIN_AVAIL for $ADMIN_HOST"
            write_admin_ssl "$ADMIN_HOST" "$panel_port" "$cert" "$key"
            enable_nginx_site "$NGINX_ADMIN_AVAIL" "$NGINX_ADMIN_ENABLED"
            ADMIN_URL="https://$ADMIN_HOST"
            SUMMARY_LINES+=("Admin proxy:   nginx :443 for $ADMIN_HOST (cert $cert) → 127.0.0.1:$panel_port")
        fi
        NEXT_STEPS+=("Point DNS A $ADMIN_HOST → this server; the panel is at $ADMIN_URL (by-IP http://<server-ip>/ keeps working)")
    fi

    # The app keeps listening on $HTTP_ADDR (all interfaces, default :8080) —
    # it is not rebound to loopback. The panel therefore answers both through
    # nginx AND directly on :8080; access control for the direct port is a
    # firewall decision, not nginx's. middleware.TrustedRealIP only trusts
    # X-Real-IP from nginx's own loopback connection, so a direct :8080
    # client can never spoof the address the ban system acts on.
    SUMMARY_LINES+=("Admin panel (direct): http://<server-ip>:$panel_port  (also served via nginx above; open/restrict :$panel_port in your firewall as needed)")
}
configure_admin_proxy

fi  # end full-install-only steps (skipped in --roundcube-only mode)

# --- 11. optional: Roundcube webmail (also the sole step in --roundcube-only) ---

if [ "$ROUNDCUBE_ONLY" -eq 1 ]; then
    step "Roundcube webmail (add to existing server)"
else
    step "Roundcube webmail (optional)"
fi

detect_php_sock() {
    local sock="" candidate
    # Highest php version wins; glob (not ls) keeps shellcheck happy.
    for candidate in /run/php/php*-fpm.sock; do
        [ -S "$candidate" ] && sock="$candidate"
    done
    if [ -z "$sock" ]; then
        if [ "$DRY_RUN" -eq 1 ]; then sock="/run/php/php8.3-fpm.sock  # (detected at runtime on Ubuntu)"
        else sock="/run/php/php-fpm.sock"; fi
    fi
    printf '%s' "$sock"
}

# Roundcube <= 1.6.10 declares array_first()/array_last() with no
# function_exists guard; PHP 8.5 ships those natively, so loading Roundcube
# dies with "Cannot redeclare function" (HTTP 500 on every webmail page).
# Upstream fixed it in release-1.6 by adding the guard — apply the identical
# guard whenever the packaged file still lacks it. Harmless on older PHP,
# idempotent, and verified with `php -l` before we keep the change.
patch_roundcube_php85_polyfills() {
    local bootstrap="/usr/share/roundcube/program/lib/Roundcube/bootstrap.php" fn changed=0
    if [ "$DRY_RUN" -eq 1 ]; then
        log "[dry-run] would guard array_first/array_last in Roundcube's bootstrap.php if unguarded"
        return
    fi
    [ -f "$bootstrap" ] || return 0
    for fn in array_first array_last; do
        grep -q "function_exists('$fn')" "$bootstrap" && continue
        grep -q "^function $fn(" "$bootstrap" || continue
        log "guarding Roundcube's $fn() polyfill (PHP 8.5 ships it natively)"
        perl -0777 -pi.maildatos-bak -e \
            "s/^(function $fn\\(.*?\\n\\})/if (!function_exists('$fn')) {\\n\$1\\n}/sm" \
            "$bootstrap"
        changed=1
    done
    [ "$changed" -eq 1 ] || return 0
    if command -v php >/dev/null 2>&1 && ! php -l "$bootstrap" >/dev/null 2>&1; then
        warn "patched bootstrap.php failed php -l; restoring the packaged file (webmail may 500 on PHP >= 8.5 until roundcube >= 1.6.11)"
        mv -f "$bootstrap.maildatos-bak" "$bootstrap"
        return 0
    fi
    rm -f "$bootstrap.maildatos-bak"
}

install_roundcube() {
    # --skip-roundcube only applies to the full wizard; --roundcube-only is an
    # explicit request and overrides it.
    if [ "$SKIP_ROUNDCUBE" -eq 1 ] && [ "$ROUNDCUBE_ONLY" -eq 0 ]; then
        log "skipping Roundcube (--skip-roundcube)"
        return
    fi
    # --roundcube-only and --with-roundcube mean "yes" without prompting; the
    # bare wizard asks (default No).
    if [ "$ROUNDCUBE_ONLY" -eq 1 ] || [ "$WITH_ROUNDCUBE" -eq 1 ]; then
        :
    elif ! confirm INSTALL_ROUNDCUBE "Install Roundcube webmail so users can read mail in a browser? (native, sqlite3, nginx + php-fpm)" y; then
        # Default Yes: an all-defaults install must end with webmail AND the
        # nginx that gives http://<server-ip>/ panel access — a non-technical
        # operator pressing Enter throughout should get a usable mail server,
        # not one that needs a separate IMAP client to read anything.
        log "skipping Roundcube. Users can already reach mail with any IMAP/SMTP client."
        NEXT_STEPS+=("Optional: add Roundcube later with: sudo bash ./scripts/install.sh --roundcube-only  (docs/ROUNDCUBE.md)")
        return
    fi
    if ! have apt-get; then
        warn "Roundcube auto-install targets Ubuntu/Debian (apt-get); install manually elsewhere. See docs/ROUNDCUBE.md"
        return
    fi
    # --admin-proxy=none means no MailDatos vhost is written at all, so the
    # /webmail/ snippet this step produces would never be included by anything
    # and webmail would be silently unreachable. Refuse rather than install a
    # Roundcube nobody can open — unless a dedicated subdomain vhost is being
    # requested, which is self-contained and works without the panel vhost.
    if [ "$ADMIN_PROXY" = "none" ] && [ -z "${WEBMAIL_HOST:-}" ]; then
        warn "skipping Roundcube: --admin-proxy=none writes no nginx vhost, so /webmail/ would have nothing to attach to and could never be opened."
        NEXT_STEPS+=("To add webmail with --admin-proxy=none, give it its own hostname: sudo bash ./scripts/install.sh --roundcube-only --webmail-host webmail.<domain>")
        NEXT_STEPS+=("Or serve the panel through nginx (--admin-proxy=http) and re-run with --roundcube-only for /webmail/ path access")
        return
    fi

    local webmail_host imap_host smtp_host des_key php_sock imap_port smtp_port conn_options tls_on
    local wmode rc_body webmail_url="" want_subdomain=0 existing_webmail_host=""

    # Webmail works out of the box at /webmail/ on whatever host/IP the panel
    # already answers on — no DNS required. A dedicated subdomain vhost
    # (webmail.<domain>) is OPT-IN: only offered/created when the operator
    # explicitly asks for one, via --webmail-host/MD_WEBMAIL_HOST or by saying
    # yes below. Declining (the default) leaves MD_WEBMAIL_URL at /webmail/.
    # Drop a leftover vhost whose certs are gone BEFORE sniffing/reusing it —
    # a broken survivor from a purge+reinstall must not drive decisions here.
    [ "$DRY_RUN" -eq 1 ] || prune_vhost_missing_certs "$NGINX_SITE_AVAIL" "$NGINX_SITE_ENABLED"
    if [ "$DRY_RUN" -eq 0 ] && [ -f "$NGINX_SITE_AVAIL" ]; then
        existing_webmail_host="$(sed -n 's/^[[:space:]]*server_name[[:space:]]\+\([^;]*\);.*/\1/p' "$NGINX_SITE_AVAIL" 2>/dev/null | head -n1 | awk '{print $1}')"
    fi
    if [ -n "${WEBMAIL_HOST:-}" ]; then
        want_subdomain=1
        webmail_host="$WEBMAIL_HOST"
    elif [ -n "$existing_webmail_host" ]; then
        # A subdomain vhost from a prior run already exists — keep serving it;
        # this run's default answer must not silently drop existing config.
        want_subdomain=1
        webmail_host="$existing_webmail_host"
    elif confirm WEBMAIL_SUBDOMAIN "Also serve webmail at a dedicated subdomain (optional — needs its own DNS A record)? Webmail already works with no DNS at /webmail/ on this server's IP/domain." n; then
        want_subdomain=1
        webmail_host=$(prompt WEBMAIL_HOST "Webmail subdomain (nginx server_name)" "${WEBMAIL_HOST:-webmail.${PRIMARY_DOMAIN:-example.com}}")
    fi

    imap_port="$(port_of "$IMAP_ADDR")"; valid_port "$imap_port" || imap_port=993
    smtp_port="$(port_of "$SMTP_ADDR")"; valid_port "$smtp_port" || smtp_port=587

    # Roundcube talks to OUR mail server over the loopback interface (127.0.0.1),
    # so the credentials never leave the host. Users log in with their FULL
    # mailbox address + password; smtp_user/smtp_pass = %u/%p reuse those same
    # creds, which our IMAP/SMTP AUTH validates. Config keys verified against
    # Roundcube's config/defaults.inc.php and the Configuration wiki page:
    #   https://github.com/roundcube/roundcubemail/blob/master/config/defaults.inc.php
    #   https://github.com/roundcube/roundcubemail/wiki/Configuration
    if [ -n "$TLS_CERT" ] && [ -n "$TLS_KEY" ]; then
        # Production: our IMAP is implicit-TLS on 993, SMTP is STARTTLS on 587.
        imap_host="ssl://127.0.0.1:${imap_port}"
        smtp_host="tls://127.0.0.1:${smtp_port}"
        tls_on=1
    else
        # DEV ONLY: no cert => our listeners speak plaintext on the same ports.
        # Roundcube→IMAP over TLS is REQUIRED in production (docs/ROUNDCUBE.md).
        warn "no TLS on the mail server — Roundcube will talk PLAINTEXT loopback IMAP/SMTP. DEV ONLY; do not expose to the internet."
        imap_host="127.0.0.1:${imap_port}"
        smtp_host="127.0.0.1:${smtp_port}"
        tls_on=0
    fi

    # dbconfig-common does NOT honor debconf-set-selections for its database
    # questions — the supported preseed is a config file under
    # /etc/dbconfig-common/. Without it, a non-interactive install lets
    # dbconfig pick its own driver (it chose pgsql on a box with local
    # PostgreSQL, whose PHP driver we don't install → webmail died with
    # "DB Error: could not find driver"). Write the file BEFORE apt runs.
    log "preconfiguring dbconfig-common (sqlite3) + debconf (non-interactive)"
    if [ "$DRY_RUN" -eq 1 ]; then
        log "[dry-run] would write /etc/dbconfig-common/roundcube.conf (dbc_dbtype=sqlite3) and preseed reconfigure-webserver=none"
    else
        install -d /etc/dbconfig-common
        if [ -f /etc/dbconfig-common/roundcube.conf ]; then
            sed -i "s/^dbc_install=.*/dbc_install='true'/; s/^dbc_dbtype=.*/dbc_dbtype='sqlite3'/" /etc/dbconfig-common/roundcube.conf
        else
            printf "dbc_install='true'\ndbc_dbtype='sqlite3'\n" > /etc/dbconfig-common/roundcube.conf
        fi
        debconf-set-selections <<'EOF'
roundcube-core roundcube-core/reconfigure-webserver multiselect none
roundcube-core roundcube/reconfigure-webserver multiselect none
EOF
    fi

    log "installing roundcube + nginx + php-fpm"
    run env DEBIAN_FRONTEND=noninteractive apt-get update -qq
    # php-sqlite3 must be explicit: roundcube's DB dependency is an
    # alternation (mysql|pgsql|sqlite), so apt may satisfy it with a driver
    # our sqlite3-backed config can't use ("DB Error: could not find driver").
    run env DEBIAN_FRONTEND=noninteractive apt-get install -y -qq \
        roundcube roundcube-core roundcube-sqlite3 nginx php-fpm php-sqlite3

    patch_roundcube_php85_polyfills

    # Self-heal a Roundcube that an earlier run left configured for
    # mysql/pgsql (see the dbconfig-common note above): reconfigure it to
    # sqlite3 so it matches the driver set we actually install.
    if [ "$DRY_RUN" -eq 0 ] && [ -f /etc/roundcube/debian-db.php ] \
        && ! grep -q "dbtype='sqlite3'" /etc/roundcube/debian-db.php; then
        warn "Roundcube was configured for a non-sqlite3 database — reconfiguring it to sqlite3"
        sed -i "s/^dbc_install=.*/dbc_install='true'/; s/^dbc_dbtype=.*/dbc_dbtype='sqlite3'/" /etc/dbconfig-common/roundcube.conf 2>/dev/null || true
        # A conf converted from mysql/pgsql lacks dbc_basepath; without it the
        # generated debian-db.php points sqlite at an empty path ("unable to
        # open database file").
        if grep -q '^dbc_basepath=' /etc/dbconfig-common/roundcube.conf 2>/dev/null; then
            sed -i "s|^dbc_basepath=.*|dbc_basepath='/var/lib/dbconfig-common/sqlite3/roundcube'|" /etc/dbconfig-common/roundcube.conf
        else
            echo "dbc_basepath='/var/lib/dbconfig-common/sqlite3/roundcube'" >> /etc/dbconfig-common/roundcube.conf
        fi
        install -d -o www-data -g www-data /var/lib/dbconfig-common/sqlite3/roundcube
        run env DEBIAN_FRONTEND=noninteractive dpkg-reconfigure -fnoninteractive roundcube-core
    fi

    php_sock="$(detect_php_sock)"
    # Reuse an existing des_key across re-runs so live sessions aren't
    # invalidated (idempotency); mint one (exactly 24 chars) on first install.
    # The `|| true` matters: on a first install $RC_OVERRIDE does not exist yet,
    # so `sed` exits non-zero — and a bare `des_key=$(...)` assignment under
    # `set -e` would abort the whole step right here (before any config/vhost is
    # written). An empty result is fine; the next line mints a fresh key.
    des_key="$(sed -n "s/.*des_key'\] = '\([^']*\)'.*/\1/p" "$RC_OVERRIDE" 2>/dev/null | head -n1)" || true
    [ -n "$des_key" ] || des_key="$(head -c 18 /dev/urandom | base64 | tr -d '\n' | cut -c1-24)"

    # Loopback traffic never leaves the host, and our cert is issued for the
    # public imap./smtp. names (not 127.0.0.1) — so relax peer-name verification
    # for this in-host connection only. Encryption is still active on the wire.
    if [ "$tls_on" -eq 1 ]; then
        conn_options="\$config['imap_conn_options'] = array('ssl' => array('verify_peer' => false, 'verify_peer_name' => false, 'allow_self_signed' => true));
\$config['smtp_conn_options'] = array('ssl' => array('verify_peer' => false, 'verify_peer_name' => false, 'allow_self_signed' => true));"
    else
        conn_options="// TLS not configured on MailDatos — plaintext loopback, no ssl conn options (dev mode)."
    fi

    # Write our override and include it once from the package config so an
    # operator-customised config.inc.php is never clobbered. Both the modern
    # (imap_host/smtp_host, Roundcube >= 1.5) and legacy
    # (default_host/default_port/smtp_server/smtp_port, Roundcube <= 1.4) keys
    # are written so the same block works on Ubuntu 22.04 (RC 1.4) and 24.04 (RC 1.6).
    log "writing Roundcube override $RC_OVERRIDE"
    write_file "$RC_OVERRIDE" <<EOF
<?php
$MAILDATOS_MARKER
// Points Roundcube at the local MailDatos over loopback. Operator overrides
// belong in $RC_CONFIG (loaded before this include); values here win where they overlap.

// IMAP — modern key (Roundcube >= 1.5) + legacy keys (Roundcube <= 1.4):
\$config['imap_host'] = '$imap_host';
\$config['default_host'] = '$imap_host';
\$config['default_port'] = $imap_port;

// SMTP submission — modern key (Roundcube >= 1.5) + legacy keys (Roundcube <= 1.4):
\$config['smtp_host'] = '$smtp_host';
\$config['smtp_server'] = '$smtp_host';
\$config['smtp_port'] = $smtp_port;
// Log in to SMTP with the user's own mailbox credentials:
\$config['smtp_user'] = '%u';
\$config['smtp_pass'] = '%p';

$conn_options

\$config['product_name'] = 'MailDatos Webmail';
\$config['des_key'] = '$des_key';
\$config['login_username_maxlen'] = 254;

// MailDatos itself copies every accepted submission into the Sent folder, so
// Roundcube must NOT save its own IMAP copy — that produced duplicates.
\$config['no_save_sent_messages'] = true;
EOF
    append_once "$RC_CONFIG" "$MAILDATOS_MARKER" <<EOF

$MAILDATOS_MARKER
@include('$RC_OVERRIDE');
EOF

    # Webmail edge TLS: ssl (443 + a redirect) or plain (:80). Note this is the
    # browser↔nginx hop and is SEPARATE from the mail server's own TLS
    # (MD_TLS_CERT/KEY) on the loopback IMAP/SMTP hop. Webmail is ALWAYS
    # reachable at /webmail/ on the by-IP/local-IP/localhost and admin-panel
    # vhosts regardless of this setting — this block only runs at all when a
    # dedicated subdomain was requested (want_subdomain=1), and only governs
    # that subdomain vhost's TLS: plain :80 (default) or ssl (--webmail-proxy=ssl).
    if [ "$want_subdomain" -eq 1 ]; then
        wmode="$WEBMAIL_PROXY"
        if [ -z "$wmode" ]; then
            # No --webmail-proxy given: ask, defaulting to HTTPS. A dedicated
            # subdomain implies real DNS, and only ssl mode makes the panel's
            # Webmail button link to it (plain keeps the relative /webmail/).
            if confirm WEBMAIL_SSL "Serve $webmail_host over HTTPS (Let's Encrypt via certbot)? Recommended; needs its DNS record pointing here." y; then
                wmode="ssl"
            else
                wmode="plain"
            fi
        fi
        case "$wmode" in ssl|plain) ;; *) warn "unknown webmail proxy mode '$wmode'; using plain"; wmode="plain" ;; esac

        # The Roundcube server body (docroot + php-fpm) is identical in both modes;
        # build it once and wrap it in the plain or ssl server block. nginx runtime
        # variables are kept literal (\$…); $php_sock is expanded now.
        rc_body="$(cat <<EOF
    root $RC_WEBROOT;
    index index.php;

    location / {
        try_files \$uri \$uri/ /index.php?\$query_string;
    }

    location ~ ^/(config|temp|logs)/ { deny all; }

    location ~ \.php\$ {
        include snippets/fastcgi-php.conf;
        fastcgi_pass unix:$php_sock;
    }
EOF
)"

        # Idempotent: only (re)write our site file if it is absent.
        if [ "$DRY_RUN" -eq 0 ] && [ -f "$NGINX_SITE_AVAIL" ]; then
            log "nginx site $NGINX_SITE_AVAIL already exists; leaving it untouched"
            enable_nginx_site "$NGINX_SITE_AVAIL" "$NGINX_SITE_ENABLED"
            if grep -q "listen 443" "$NGINX_SITE_AVAIL" 2>/dev/null; then webmail_url="https://$webmail_host"; else webmail_url="http://$webmail_host"; fi
        elif [ "$wmode" = "ssl" ]; then
            if confirm RUN_CERTBOT_WEBMAIL "Obtain/enable a Let's Encrypt cert for $webmail_host now with certbot --nginx?" y; then
                log "writing starter :80 webmail vhost; certbot --nginx will add 443 + redirect"
                write_file "$NGINX_SITE_AVAIL" <<EOF
$MAILDATOS_MARKER
# MailDatos Webmail (Roundcube) — certbot --nginx will upgrade this to 443 + redirect.
server {
    listen 80;
    listen [::]:80;
    server_name $webmail_host;

$rc_body
}
EOF
                enable_nginx_site "$NGINX_SITE_AVAIL" "$NGINX_SITE_ENABLED"
                ensure_certbot_nginx
                log "requesting + installing certificate for $webmail_host (certbot --nginx)"
                run certbot --nginx --non-interactive --agree-tos --redirect \
                    -m "${CERTBOT_EMAIL:-admin@${webmail_host#*.}}" -d "$webmail_host" \
                    || warn "certbot --nginx failed — webmail is serving plain :80 until DNS/port 80 is fixed and you re-run"
            else
                local wcert wkey
                wcert=$(prompt WEBMAIL_TLS_CERT "Webmail TLS certificate path (fullchain)" "${WEBMAIL_TLS_CERT:-/etc/letsencrypt/live/$webmail_host/fullchain.pem}")
                wkey=$(prompt WEBMAIL_TLS_KEY "Webmail TLS private key path" "${WEBMAIL_TLS_KEY:-/etc/letsencrypt/live/$webmail_host/privkey.pem}")
                log "writing nginx site $NGINX_SITE_AVAIL (HTTPS with existing cert)"
                write_file "$NGINX_SITE_AVAIL" <<EOF
$MAILDATOS_MARKER
# MailDatos Webmail (Roundcube) — HTTPS. Port 80 redirects to 443. The webmail
# cert here is SEPARATE from the mail server's TLS (docs/ROUNDCUBE.md → TLS note).
server {
    listen 80;
    listen [::]:80;
    server_name $webmail_host;
    location / { return 301 https://\$host\$request_uri; }
}
server {
    listen 443 ssl;
    listen [::]:443 ssl;
    server_name $webmail_host;

    ssl_certificate $wcert;
    ssl_certificate_key $wkey;

$rc_body
}
EOF
                enable_nginx_site "$NGINX_SITE_AVAIL" "$NGINX_SITE_ENABLED"
            fi
            webmail_url="https://$webmail_host"
        else
            log "writing nginx site $NGINX_SITE_AVAIL (plain HTTP :80)"
            write_file "$NGINX_SITE_AVAIL" <<EOF
$MAILDATOS_MARKER
# MailDatos Webmail (Roundcube), plain HTTP on :80. To add HTTPS later, run:
#   certbot --nginx -d $webmail_host   (or re-run with --webmail-proxy=ssl)
# NOTE: the webmail hostname's cert is SEPARATE from the mail server's TLS
# cert (docs/ROUNDCUBE.md → TLS note).
server {
    listen 80;
    listen [::]:80;
    server_name $webmail_host;

$rc_body
}
EOF
            enable_nginx_site "$NGINX_SITE_AVAIL" "$NGINX_SITE_ENABLED"
            webmail_url="http://$webmail_host"
        fi
    else
        log "no dedicated webmail subdomain requested — webmail stays at /webmail/ (no DNS needed). Add one later with: sudo bash ./scripts/install.sh --roundcube-only --webmail-host <fqdn>"
    fi

    # Path access: /webmail/ on the by-IP catch-all and admin-panel vhosts.
    # Served directly (alias + php-fpm) rather than a prefix-stripping proxy,
    # which would break Roundcube's relative asset URLs.
    log "writing nginx snippet for /webmail/ path access"
    run install -d /etc/nginx/snippets
    write_file "$NGINX_WEBMAIL_SNIPPET" <<EOF
$MAILDATOS_MARKER
# Roundcube at /webmail/ on any MailDatos vhost that includes this snippet.
location = /webmail { return 301 /webmail/; }
location ^~ /webmail/ {
    alias $RC_WEBROOT/;
    index index.php;

    location ~ ^/webmail/(config|temp|logs)/ { deny all; }

    location ~ ^/webmail/(.+\.php)\$ {
        alias $RC_WEBROOT/\$1;
        include fastcgi_params;
        fastcgi_param SCRIPT_FILENAME $RC_WEBROOT/\$1;
        fastcgi_pass unix:$php_sock;
    }
}
EOF

    # Record where webmail lives so the panel can link to it (sidebar) and
    # redirect /webmail on its own port. Default to the path on whatever
    # host the operator is already using: it works by IP and by domain, over
    # http or https, with no extra DNS. Only an explicit ssl-mode subdomain
    # (opted into above) overrides this with its own absolute URL.
    local webmail_link="/webmail/"
    if [ "$want_subdomain" -eq 1 ] && [ -n "$webmail_url" ]; then
        # A requested subdomain is where the operator wants webmail linked,
        # in BOTH TLS modes. Plain mode links http:// — correct on a trusted
        # network, and an upstream TLS terminator (Cloudflare, Sophos, nginx
        # elsewhere) upgrades it to https on its own.
        webmail_link="$webmail_url"
    fi
    set_env_var MD_WEBMAIL_URL "$webmail_link"
    WEBMAIL_URL="$webmail_link"
    ROUNDCUBE_INSTALLED=1
    run systemctl try-restart "${SERVICE_NAME}.service" 2>/dev/null || true

    SUMMARY_LINES+=("Roundcube (path): /webmail/ on the by-IP, local-IP, localhost, and admin-panel vhosts (e.g. http://<server-ip>/webmail/) — no DNS needed")
    if [ "$want_subdomain" -eq 1 ]; then
        SUMMARY_LINES+=("Roundcube (subdomain): $webmail_url  (IMAP → $imap_host)")
        if [ "$wmode" = "ssl" ]; then
            NEXT_STEPS+=("Point DNS for $webmail_host at this server; webmail is also at $webmail_url")
        else
            NEXT_STEPS+=("Point DNS for $webmail_host at this server, then add HTTPS: certbot --nginx -d $webmail_host (or --webmail-proxy=ssl)")
        fi
    else
        NEXT_STEPS+=("Optional: also serve webmail at a dedicated subdomain with: sudo bash ./scripts/install.sh --roundcube-only --webmail-host webmail.<domain>")
    fi
    NEXT_STEPS+=("Roundcube login = full mailbox address + its password (docs/ROUNDCUBE.md)")
}
install_roundcube

# --- domain-less panel access: http://<server-ip>/ (catch-all :80 → panel) ---

# The primary front door: a catch-all :80 vhost serving the panel at / and
# Roundcube at /webmail/. Written in every nginx mode — by-IP access must keep
# working even after an HTTPS hostname vhost is added, and it needs no domain,
# no DNS and no certificate. Generic nginx config: no Cloudflare-specific
# real-ip trust — Cloudflare, if used, is a firewall-level restriction only.
#
# Reachability does NOT depend solely on winning nginx's default_server race:
# alongside the "_" catch-all (used when we can claim default_server) this
# vhost also lists localhost/127.0.0.1/::1 and every local IP detect_local_ips
# finds (LAN and public alike) as EXPLICIT server_name entries. nginx always
# prefers an exact server_name match over any vhost's default_server fallback,
# so http://<server-ip>/ keeps answering on every one of this box's addresses
# even if some unrelated site still holds default_server:80.
write_ip_access_vhost() {
    [ "$ROUNDCUBE_ONLY" -eq 1 ] && return 0
    if ! have nginx; then
        return 0
    fi
    case "$ADMIN_PROXY" in none) return 0 ;; esac

    local panel_port
    panel_port="$(port_of "$HTTP_ADDR")"; valid_port "$panel_port" || panel_port=8080

    # Ubuntu's stock 'default' site owns default_server on :80 (the nginx
    # welcome page) and would swallow by-IP requests. Standard practice is to
    # disable it; confirm first so we never silently break an existing setup.
    if [ -e /etc/nginx/sites-enabled/default ]; then
        if confirm DISABLE_NGINX_DEFAULT "Disable nginx's stock 'default' welcome site so http://<server-ip>/ reaches the MailDatos panel?" y; then
            log "disabling stock nginx default site (welcome page)"
            run rm -f /etc/nginx/sites-enabled/default
        else
            warn "stock default site kept on default_server:80 — MailDatos will still answer by name on localhost/127.0.0.1/its detected local IP(s), but any OTHER host/IP will show the nginx welcome page until you disable it by hand"
        fi
    fi
    # Any other site already claiming default_server on :80? We don't fight an
    # unrelated site for the catch-all role, but we still write our vhost with
    # explicit server_name entries below so by-name access (local IP,
    # localhost) works regardless of who wins default_server.
    local claim_default=1
    if grep -rlsE 'listen[^;]*\b80\b[^;]*default_server' /etc/nginx/sites-enabled/ 2>/dev/null | grep -qv "maildatos-ip"; then
        warn "another site claims default_server:80 — MailDatos will still answer by name on localhost/127.0.0.1/its detected local IP(s); a raw IP that doesn't match any of those falls through to the other site"
        claim_default=0
    fi

    local names="localhost 127.0.0.1 [::1]" ip
    while IFS= read -r ip; do
        # dedupe: 127.0.0.1 above already covers loopback, and detect_local_ips
        # can repeat an address across interfaces.
        case " $names " in *" $ip "*) continue ;; esac
        [ -n "$ip" ] && names="$names $ip"
    done < <(detect_local_ips | sort -u)
    [ "$claim_default" -eq 1 ] && names="_ $names"

    local listen_80 listen_80_6
    if [ "$claim_default" -eq 1 ]; then
        listen_80="listen 80 default_server;"
        listen_80_6="listen [::]:80 default_server;"
    else
        listen_80="listen 80;"
        listen_80_6="listen [::]:80;"
    fi

    log "writing by-IP/local-IP/localhost :80 vhost (http://<server-ip>/ and /webmail/ → 127.0.0.1:$panel_port)"
    write_file "$NGINX_IP_AVAIL" <<EOF
$MAILDATOS_MARKER
# MailDatos front door on plain HTTP :80 — the default. Answers on the public
# IP, every local/LAN IP detected on this box, and localhost/127.0.0.1 — plus
# any domain pointed here (server_name below is explicit, not IP-templated).
# Webmail rides along at /webmail/. HTTPS is opt-in: re-run the installer
# with --admin-proxy=ssl to add a certificate-backed hostname vhost; this one
# keeps serving by-IP/by-name access.
server {
    $listen_80
    $listen_80_6
    server_name $names;

    # Webmail at /webmail/ when Roundcube is installed (glob = optional).
    $NGINX_WEBMAIL_SNIPPET_INCLUDE

    location / {
        proxy_pass http://127.0.0.1:$panel_port;
        proxy_http_version 1.1;
        proxy_set_header Upgrade \$http_upgrade;
        proxy_set_header Connection \$http_connection;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
    }
}
EOF
    enable_nginx_site "$NGINX_IP_AVAIL" "$NGINX_IP_ENABLED"
    if [ "$claim_default" -eq 1 ]; then
        SUMMARY_LINES+=("Admin panel:   http://<server-ip>/  (nginx :80, no domain or TLS needed; also answers on localhost and this box's local/LAN IP)")
    else
        # Another site owns default_server:80, so only the explicit server_name
        # list resolves here — promising a bare <server-ip> would be a lie.
        SUMMARY_LINES+=("Admin panel:   nginx :80, but ANOTHER site holds default_server — reachable only on: $names (see Next steps)")
    fi
    [ "$ROUNDCUBE_INSTALLED" -eq 1 ] && SUMMARY_LINES+=("Webmail:       http://<server-ip>/webmail/")
    if [ "$claim_default" -eq 1 ]; then
        NEXT_STEPS+=("Served over plain HTTP on :80 — fine on a trusted network or behind Cloudflare; add TLS with: sudo bash ./scripts/install.sh --admin-proxy=ssl --admin-host <fqdn>")
    else
        NEXT_STEPS+=("Another nginx site still holds default_server:80 — MailDatos answers by name on: $names. A raw IP/host outside that list won't reach the panel until you free up default_server.")
    fi
}
write_ip_access_vhost

# Final smoke check: the panel must actually answer on :80 before we print a
# summary claiming it does. Catches anything that silently kept nginx from
# serving (a broken vhost, a bind conflict, a failed reload).
verify_panel_answers() {
    [ "$DRY_RUN" -eq 1 ] && return 0
    [ "$ADMIN_PROXY" = "none" ] && return 0
    have curl || return 0
    local code
    code="$(curl -s -o /dev/null -w '%{http_code}' -m 5 http://127.0.0.1/ 2>/dev/null)" || code=000
    case "$code" in
        2*|3*) log "panel answers on :80 (HTTP $code)" ;;
        *) warn "the panel did NOT answer on http://127.0.0.1/ (got '$code'). Check: nginx -t && systemctl status nginx, then journalctl -u nginx" ;;
    esac
}
verify_panel_answers

printf '\n\033[1;32m========================= SUMMARY =========================\033[0m\n'
if [ "$DRY_RUN" -eq 1 ]; then
    printf '\033[0;36m(dry run — nothing above was actually executed)\033[0m\n'
fi
if [ "$ROUNDCUBE_ONLY" -eq 1 ]; then
    printf 'Added to the existing MailDatos install:\n'
else
    printf 'Installed / configured:\n'
fi
if [ "${#SUMMARY_LINES[@]}" -gt 0 ]; then
    for line in "${SUMMARY_LINES[@]}"; do
        printf '  · %s\n' "$line"
    done
else
    printf '  · (nothing — see warnings above)\n'
fi

printf '\nService:\n'
if [ "$ROUNDCUBE_ONLY" -eq 1 ] && [ "$DRY_RUN" -eq 0 ]; then
    printf '  · %s (existing, untouched)\n' "$(systemctl is-active "${SERVICE_NAME}.service" 2>/dev/null || echo 'active state unknown')"
elif [ "$DRY_RUN" -eq 1 ]; then
    if [ "$ROUNDCUBE_ONLY" -eq 1 ]; then
        printf '  · %s.service left as-is (add-webmail-only mode)\n' "$SERVICE_NAME"
    else
        printf '  · would enable + start %s.service\n' "$SERVICE_NAME"
    fi
else
    printf '  · %s\n' "$(systemctl is-enabled "${SERVICE_NAME}.service" 2>/dev/null || echo 'enable state unknown')"
    printf '  · %s\n' "$(systemctl is-active  "${SERVICE_NAME}.service" 2>/dev/null || echo 'active state unknown')"
fi

printf '\nURLs:\n'
if [ -n "$ADMIN_URL" ]; then
    printf '  · Admin panel + API : %s  (nginx → 127.0.0.1:%s)\n' "$ADMIN_URL" "$(port_of "$HTTP_ADDR")"
    printf '  · Admin panel by IP : http://<this-host>/  (plain :80, still available)\n'
elif [ "$ADMIN_PROXY" = "none" ]; then
    printf '  · Admin panel + API : http://<this-host>%s\n' "$HTTP_ADDR"
else
    printf '  · Admin panel + API : http://<this-host>/  (nginx :80 → 127.0.0.1:%s)\n' "$(port_of "$HTTP_ADDR")"
fi
# WEBMAIL_URL non-empty means a previous run already installed webmail, so this
# stays accurate on a re-run where the operator declined the Roundcube step.
# It holds an absolute URL only for the subdomain vhost; the default path-based
# install stores a bare "/webmail/", which has to be shown against a host.
if [ "$ROUNDCUBE_INSTALLED" -eq 1 ] || [ -n "$WEBMAIL_URL" ]; then
    case "$WEBMAIL_URL" in
        http://*|https://*) printf '  · Webmail           : %s\n' "$WEBMAIL_URL" ;;
        *)                  printf '  · Webmail           : http://<this-host>%s\n' "${WEBMAIL_URL:-/webmail/}" ;;
    esac
else
    printf '  · Webmail           : not installed (add it with --roundcube-only)\n'
fi
printf '  · SMTP submission   : <this-host>:%s\n' "$(port_of "$SMTP_ADDR")"
printf '  · IMAP              : <this-host>:%s\n' "$(port_of "$IMAP_ADDR")"

if [ "$ROUNDCUBE_ONLY" -eq 0 ]; then
    dns_dom="${PRIMARY_DOMAIN:-<domain>}"
    printf '\nDNS records to create:\n'
    printf '  · mail.%s   — the Resend DKIM/SPF/MX records shown live on the admin\n' "$dns_dom"
    printf '                      panel Domains page (full walkthrough: docs/RESEND_SETUP.md)\n'
    printf '  · A imap.%s -> %s\n' "$dns_dom" "${PUBLIC_IP:-<this server public IP>}"
    printf '  · A smtp.%s -> %s\n' "$dns_dom" "${PUBLIC_IP:-<this server public IP>}"
    printf '    (on Cloudflare these two must be grey-cloud / DNS-only)\n'

    printf '\nFirst admin (if not already created):\n'
    # seed-admin reads MD_DB_URL from the environment (not the .env file), so
    # the hint must load it first — a bare "maildatos seed-admin" cannot work.
    printf "  · url=\$(sudo grep '^MD_DB_URL=' %s | cut -d= -f2-) && sudo env MD_DB_URL=\"\$url\" %s seed-admin --email you@example.com --password 'min 10 chars'\n" "$ENV_FILE" "$BIN_PATH"
fi

if [ "${#NEXT_STEPS[@]}" -gt 0 ]; then
    printf '\nNext steps:\n'
    for line in "${NEXT_STEPS[@]}"; do
        printf '  · %s\n' "$line"
    done
fi

printf '\n'
log "done. Config: $ENV_FILE · logs: journalctl -u ${SERVICE_NAME} -f"
