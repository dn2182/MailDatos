#!/usr/bin/env bash
#
# MailDatos uninstaller — a friendly front door for removing MailDatos.
#
# It delegates to install.sh (the single source of truth for what gets removed),
# so behaviour never drifts. Two modes:
#
#   sudo bash ./scripts/uninstall.sh            # safe: remove the app, KEEP your data
#   sudo bash ./scripts/uninstall.sh --purge    # full: also remove config, certs,
#                                          #   the local database, and the user
#
# With no flags it asks you which one you want.
#
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
INSTALLER="$SCRIPT_DIR/install.sh"

# Validate arguments first: --help needs neither root nor install.sh, and a
# typo'd flag must fail loudly rather than be silently dropped.
for a in "$@"; do
    case "$a" in
        -h|--help)
            cat <<'EOF'
MailDatos uninstaller — delegates to install.sh --uninstall.

  sudo bash ./scripts/uninstall.sh             safe: remove the app; KEEP the database,
                                          etc/.env, certs, and the system user
  sudo bash ./scripts/uninstall.sh --purge     full: also remove config, certs, the
                                          local database (asks again), and the user
  sudo bash ./scripts/uninstall.sh --purge-db  as --purge, pre-confirming the DB drop

With no flags it asks which mode you want.
EOF
            exit 0
            ;;
        --purge|--purge-db) ;;
        *)
            echo "error: unknown argument: $a (see --help)" >&2
            exit 1
            ;;
    esac
done

[ -f "$INSTALLER" ] || {
    echo "error: install.sh not found next to this script ($INSTALLER)" >&2
    echo "Run uninstall.sh from the MailDatos bundle/repo (its scripts/ dir)." >&2
    exit 1
}

# Re-exec under root if needed, preserving any arguments.
if [ "$(id -u)" -ne 0 ]; then
    exec sudo bash "$0" "$@"
fi

# If the caller already passed removal flags, just delegate verbatim.
if [ $# -gt 0 ]; then
    exec bash "$INSTALLER" --uninstall "$@"
fi

# Otherwise, ask what to do.
cat <<'EOF'

MailDatos uninstaller
─────────────────────
This removes the MailDatos service, binary, PATH symlink, nginx site(s), and the
fail2ban jail.

By default it KEEPS your data so nothing is lost by accident:
  • /opt/MailDatos/etc/.env  (config + secrets)
  • /opt/MailDatos/certs     (TLS certificates)
  • the PostgreSQL database   (all mailboxes and messages)
  • the maildatos system user

Use this safe uninstall before a full MailDatos reinstall, then run
scripts/install.sh again from the new official release bundle.

EOF

read -rp "Remove EVERYTHING, including config, certs, the local database, and the user? [y/N]: " ans
case "$ans" in
    [Yy]*)
        echo
        echo "Full removal selected. You'll be asked once more to confirm the irreversible database drop."
        exec bash "$INSTALLER" --uninstall --purge
        ;;
    *)
        echo "Safe uninstall (data kept)."
        exec bash "$INSTALLER" --uninstall
        ;;
esac
