#!/usr/bin/env bash
# MailDatos one-line installer.
#
#   curl -fsSL https://raw.githubusercontent.com/dn2182/MailDatos/main/get.sh | sudo bash
#
# Downloads the latest release bundle for this machine, verifies its SHA-256
# checksum, unpacks it, and starts the guided installer. Anything after
# `bash -s --` is passed straight to the installer:
#
#   curl -fsSL .../get.sh | sudo bash -s -- --with-roundcube
#   curl -fsSL .../get.sh | sudo bash -s -- --dry-run
#
# Environment:
#   MAILDATOS_VERSION   release tag to install (default: latest), e.g. v1.0.0
#   MAILDATOS_DIR       where the bundle is unpacked (default: /usr/local/src)
#   MAILDATOS_REPO      GitHub owner/name (default: dn2182/MailDatos)
set -euo pipefail

REPO="${MAILDATOS_REPO:-dn2182/MailDatos}"
VERSION="${MAILDATOS_VERSION:-latest}"
DEST="${MAILDATOS_DIR:-/usr/local/src}"

log()  { printf '\033[1;32m==>\033[0m %s\n' "$*"; }
die()  { printf '\033[1;31mERROR:\033[0m %s\n' "$*" >&2; exit 1; }
have() { command -v "$1" >/dev/null 2>&1; }

# fetch <url> <output-file>
fetch() {
    if have curl; then
        curl -fsSL --retry 3 -o "$2" "$1"
    else
        wget -q -O "$2" "$1"
    fi
}

# Resolves "latest" to a tag by following the releases/latest redirect, which
# needs no API token and is not subject to the API rate limit.
latest_tag() {
    local url
    if have curl; then
        url="$(curl -fsSLI -o /dev/null -w '%{url_effective}' "https://github.com/$REPO/releases/latest")"
    else
        url="$(wget -q --max-redirect=5 --server-response --spider "https://github.com/$REPO/releases/latest" 2>&1 \
            | awk '/^ *Location: /{loc=$2} END{print loc}')"
    fi
    case "$url" in
        */releases/tag/*) printf '%s\n' "${url##*/}" ;;
        *) return 1 ;;
    esac
}

main() {
    [ "$(uname -s)" = "Linux" ] || die "MailDatos runs on Linux (Ubuntu/Debian with systemd); this is $(uname -s)"
    [ "$(id -u)" -eq 0 ] || die "run as root: curl -fsSL https://raw.githubusercontent.com/$REPO/main/get.sh | sudo bash"

    local arch
    case "$(uname -m)" in
        x86_64|amd64)  arch=amd64 ;;
        aarch64|arm64) arch=arm64 ;;
        *) die "unsupported architecture '$(uname -m)' (need x86_64 or arm64)" ;;
    esac

    have curl || have wget || die "curl or wget is required (apt-get install -y curl)"
    have tar || die "tar is required (apt-get install -y tar)"
    have sha256sum || die "sha256sum is required (apt-get install -y coreutils)"

    if [ "$VERSION" = "latest" ]; then
        VERSION="$(latest_tag)" || die "could not find the latest release of $REPO; set MAILDATOS_VERSION=vX.Y.Z"
    fi
    case "$VERSION" in ''|*[!A-Za-z0-9._-]*) die "invalid version '$VERSION'" ;; esac

    local bundle="maildatos-${VERSION}-linux-${arch}"
    local base="https://github.com/$REPO/releases/download/$VERSION"
    local tmp
    tmp="$(mktemp -d)"
    # shellcheck disable=SC2064  # expand now: tmp is local to main
    trap "rm -rf '$tmp'" EXIT

    log "downloading MailDatos $VERSION (linux/$arch)"
    fetch "$base/$bundle.tar.gz" "$tmp/$bundle.tar.gz" \
        || die "download failed: $base/$bundle.tar.gz"
    fetch "$base/$bundle.tar.gz.sha256" "$tmp/$bundle.tar.gz.sha256" \
        || die "download failed: $base/$bundle.tar.gz.sha256"

    log "verifying checksum"
    ( cd "$tmp" && sha256sum -c "$bundle.tar.gz.sha256" >/dev/null ) \
        || die "checksum mismatch for $bundle.tar.gz; refusing to install"

    log "unpacking to $DEST/$bundle"
    mkdir -p "$DEST"
    rm -rf "${DEST:?}/$bundle"
    tar xzf "$tmp/$bundle.tar.gz" -C "$DEST"
    [ -f "$DEST/$bundle/scripts/install.sh" ] || die "bundle is missing scripts/install.sh"
    rm -rf "$tmp"
    trap - EXIT

    log "starting the installer (rerun or uninstall later from $DEST/$bundle/scripts/)"
    # When piped from curl, stdin is the pipe. Hand the installer the terminal
    # so its wizard can ask questions; without one it runs non-interactively.
    if [ ! -t 0 ] && ( : </dev/tty ) 2>/dev/null; then
        exec bash "$DEST/$bundle/scripts/install.sh" "$@" </dev/tty
    fi
    exec bash "$DEST/$bundle/scripts/install.sh" "$@"
}

# Everything runs from main so a truncated download never executes half a script.
main "$@"
