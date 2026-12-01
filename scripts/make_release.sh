#!/usr/bin/env bash
# Builds a downloadable MailDatos release bundle: compiled binary + installer
# + operator docs — NO application or SQL source. The binary embeds the UI,
# schema, migrations, and stored procedures.
#
# Usage:
#   scripts/make_release.sh                 # linux/amd64, version = git describe
#   ARCH=arm64 scripts/make_release.sh       # cross-compile target arch
#   VERSION=v1.2.3 scripts/make_release.sh   # override the version string
#   ALLOW_DIRTY=1 VERSION=review scripts/make_release.sh  # local validation only
#
# Output: dist/maildatos-<version>-linux-<arch>.tar.gz (+ .sha256) and the
# unpacked dist/maildatos-<version>-linux-<arch>/ directory it was built from.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(dirname "$SCRIPT_DIR")"
API_DIR="$REPO_ROOT/api"
DIST_DIR="$REPO_ROOT/dist"

ARCH="${ARCH:-amd64}"
VERSION="${VERSION:-$(git -C "$REPO_ROOT" describe --tags --always --dirty 2>/dev/null || echo dev)}"

# Operator-facing docs only — explicit allowlist so any new internal/
# engineering doc (phase contracts, planning notes, etc.) never leaks into a
# release just by existing under docs/. Add here only when a doc is meant
# for end users running the installer, not for MailDatos developers.
RELEASE_DOCS=(TLS.md RESEND_SETUP.md ROUNDCUBE.md BACKUP.md)

log()  { printf '\033[1;32m==>\033[0m %s\n' "$*"; }
die()  { printf '\033[1;31mERROR:\033[0m %s\n' "$*" >&2; exit 1; }

case "$ARCH" in amd64|arm64) ;; *) die "unsupported ARCH '$ARCH' (want amd64 or arm64)" ;; esac
case "$VERSION" in ''|*[!A-Za-z0-9._-]*) die "VERSION may contain only letters, numbers, dot, underscore, and dash" ;; esac
if [ "${ALLOW_DIRTY:-0}" != "1" ] && [ -n "$(git -C "$REPO_ROOT" status --porcelain 2>/dev/null)" ]; then
    die "working tree is dirty — commit/stash first, or use ALLOW_DIRTY=1 only for a local review bundle"
fi

BUNDLE_NAME="maildatos-${VERSION}-linux-${ARCH}"
BUNDLE_DIR="$DIST_DIR/$BUNDLE_NAME"

log "building maildatos $VERSION for linux/$ARCH (embedded UI + database migrations)"
rm -f "$API_DIR/bin/maildatos"
if ! ( cd "$API_DIR" && GOOS=linux GOARCH="$ARCH" CGO_ENABLED=0 make build VERSION="$VERSION" ); then
    die "binary build failed — refusing to package a partial bundle"
fi
[ -x "$API_DIR/bin/maildatos" ] || die "build reported success but $API_DIR/bin/maildatos is missing"

log "assembling $BUNDLE_DIR"
rm -rf "$BUNDLE_DIR"
install -d "$BUNDLE_DIR/bin" "$BUNDLE_DIR/scripts" "$BUNDLE_DIR/docs"

install -m 644 "$REPO_ROOT/LICENSE" "$REPO_ROOT/THIRD_PARTY_NOTICES.txt" "$BUNDLE_DIR/"
install -m 755 "$API_DIR/bin/maildatos" "$BUNDLE_DIR/bin/maildatos"
install -m 755 "$SCRIPT_DIR/install.sh" "$SCRIPT_DIR/uninstall.sh" "$BUNDLE_DIR/scripts/"

for doc in "${RELEASE_DOCS[@]}"; do
    [ -f "$REPO_ROOT/docs/$doc" ] || die "$REPO_ROOT/docs/$doc not found — RELEASE_DOCS is out of date"
    install -m 644 "$REPO_ROOT/docs/$doc" "$BUNDLE_DIR/docs/$doc"
done

cat > "$BUNDLE_DIR/INSTALL.txt" <<EOF
MailDatos $VERSION — prebuilt release bundle (linux/$ARCH)

1. Untar (if you haven't already): tar xzf ${BUNDLE_NAME}.tar.gz
2. cd $BUNDLE_NAME
3. sudo bash ./scripts/install.sh

No Go, pnpm, or SQL files are needed — the binary embeds the admin UI and
versioned database migrations. See docs/ for the operator guides.
EOF

log "checking the bundle carries no source files"
if find "$BUNDLE_DIR" \( -name '*.go' -o -name '*.sql' -o -name '*.ts' -o -name '*.tsx' -o -name '*.map' \) -print -quit | grep -q .; then
    die "source files found in the assembled bundle — aborting"
fi

log "checking the bundle carries no internal/engineering docs"
if find "$BUNDLE_DIR" \( -iname 'PLAN.md' -o -iname 'PHASE*.md' -o -iname 'STRUCTURE.md' \) -print -quit | grep -q .; then
    die "internal doc found in the assembled bundle — aborting"
fi

log "packing tarball"
( cd "$DIST_DIR" && tar czf "${BUNDLE_NAME}.tar.gz" "$BUNDLE_NAME" )
if command -v sha256sum >/dev/null 2>&1; then
    ( cd "$DIST_DIR" && sha256sum "${BUNDLE_NAME}.tar.gz" > "${BUNDLE_NAME}.tar.gz.sha256" )
else
    ( cd "$DIST_DIR" && shasum -a 256 "${BUNDLE_NAME}.tar.gz" > "${BUNDLE_NAME}.tar.gz.sha256" )
fi

log "done: dist/${BUNDLE_NAME}.tar.gz"
