#!/usr/bin/env bash
# Builds the stable, source-free Ubuntu installation directory requested by
# `make deploy`. Unlike make_release.sh, this creates no versioned directory,
# tarball, date suffix, or checksum sidecar.
#
# Output:
#   dist/maildatos/
#   ├── README.md
#   ├── bin/maildatos
#   ├── scripts/install.sh
#   ├── scripts/uninstall.sh
#   └── docs/{TLS,RESEND_SETUP,ROUNDCUBE,BACKUP}.md
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(dirname "$SCRIPT_DIR")"
API_DIR="$REPO_ROOT/api"
DIST_DIR="$REPO_ROOT/dist"
DEPLOY_DIR="$DIST_DIR/maildatos"
STAGING_DIR="$DIST_DIR/.maildatos.deploy.$$"

ARCH="${ARCH:-amd64}"
VERSION="${VERSION:-deploy}"

DEPLOY_DOCS=(TLS.md RESEND_SETUP.md ROUNDCUBE.md BACKUP.md)

log() { printf '\033[1;32m==>\033[0m %s\n' "$*"; }
die() { printf '\033[1;31mERROR:\033[0m %s\n' "$*" >&2; exit 1; }

case "$ARCH" in amd64|arm64) ;; *) die "unsupported ARCH '$ARCH' (want amd64 or arm64)" ;; esac
case "$VERSION" in ''|*[!A-Za-z0-9._-]*) die "VERSION may contain only letters, numbers, dot, underscore, and dash" ;; esac
[ "$DEPLOY_DIR" = "$REPO_ROOT/dist/maildatos" ] || die "refusing unexpected deploy path: $DEPLOY_DIR"

cleanup() {
    rm -rf -- "$STAGING_DIR"
}
trap cleanup EXIT

log "building the embedded MailDatos binary for linux/$ARCH"
rm -f -- "$API_DIR/bin/maildatos"
if ! (cd "$API_DIR" && GOOS=linux GOARCH="$ARCH" CGO_ENABLED=0 make build VERSION="$VERSION"); then
    die "binary build failed — existing dist/maildatos was left untouched"
fi
[ -x "$API_DIR/bin/maildatos" ] || die "build succeeded but api/bin/maildatos is missing"

log "assembling source-free deploy directory"
rm -rf -- "$STAGING_DIR"
install -d "$STAGING_DIR/bin" "$STAGING_DIR/scripts" "$STAGING_DIR/docs"

install -m 644 "$REPO_ROOT/LICENSE" "$REPO_ROOT/THIRD_PARTY_NOTICES.txt" "$STAGING_DIR/"
install -m 755 "$API_DIR/bin/maildatos" "$STAGING_DIR/bin/maildatos"
install -m 755 "$SCRIPT_DIR/install.sh" "$STAGING_DIR/scripts/install.sh"
install -m 755 "$SCRIPT_DIR/uninstall.sh" "$STAGING_DIR/scripts/uninstall.sh"

for doc in "${DEPLOY_DOCS[@]}"; do
    [ -f "$REPO_ROOT/docs/$doc" ] || die "required operator guide is missing: docs/$doc"
    install -m 644 "$REPO_ROOT/docs/$doc" "$STAGING_DIR/docs/$doc"
done

cat > "$STAGING_DIR/README.md" <<EOF
# MailDatos — Ubuntu installation

This is a prebuilt, source-free MailDatos deployment for **Linux/$ARCH**. The
binary already contains the admin panel, database schema, migrations, and stored
procedures. The server does not need Go, pnpm, or separate SQL files.

## Install

Supported targets are Ubuntu 22.04 and 24.04, or a compatible Debian-family
server with systemd. Run the installer as root:

\`\`\`bash
sudo bash ./scripts/install.sh
\`\`\`

The guided installer can provision PostgreSQL, creates the MailDatos system
service, applies the embedded database migrations, creates the first
administrator, configures nginx/fail2ban, and offers Roundcube webmail.

The panel is available by default at \`http://<server-ip>/\`. This plain-HTTP
entry point is for first access over a trusted network. Enable HTTPS before
using production credentials across an untrusted network:

\`\`\`bash
sudo bash ./scripts/install.sh --admin-proxy=ssl --admin-host admin.example.com
\`\`\`

## Reinstall, update, and uninstall

Before a **full reinstall**, run the uninstaller first:

\`\`\`bash
sudo bash ./scripts/uninstall.sh
\`\`\`

Choose the safe uninstall to retain PostgreSQL data, configuration, and
certificates. Use purge only when that retained data should be destroyed.
Routine updates and \`--reconfigure\` runs do not require uninstalling first.

For an in-place update, back up PostgreSQL, replace this deploy directory with
the new one, and run \`sudo bash ./scripts/install.sh\` again.

## More help

- \`docs/RESEND_SETUP.md\` — Resend, DNS, first domain, and mail-client setup
- \`docs/TLS.md\` — SMTP/IMAP certificates and browser HTTPS
- \`docs/ROUNDCUBE.md\` — optional webmail
- \`docs/BACKUP.md\` — backup and restore
EOF

log "checking binary bundle contents"
if find "$STAGING_DIR" \
    \( -name '*.go' -o -name '*.sql' -o -name '*.ts' -o -name '*.tsx' -o \
       -name '*.jsx' -o -name '*.map' -o -name 'package.json' -o \
       -name 'go.mod' -o -name 'go.sum' \) \
    -print -quit | grep -q .; then
    die "source files found in deploy directory — refusing to publish it"
fi

log "checking operator documentation allowlist"
if find "$STAGING_DIR" \
    \( -iname 'PLAN.md' -o -iname 'PHASE*.md' -o -iname 'PROGRESS.md' -o \
       -iname 'STRUCTURE.md' \) \
    -print -quit | grep -q .; then
    die "development documentation found in deploy directory"
fi

log "replacing dist/maildatos"
install -d "$DIST_DIR"
rm -rf -- "$DEPLOY_DIR"
mv "$STAGING_DIR" "$DEPLOY_DIR"
trap - EXIT

log "done: dist/maildatos/"
