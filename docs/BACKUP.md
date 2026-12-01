# Backups

MailDatos keeps **all durable application state in Postgres** — mailboxes,
aliases, message bodies, the outbound queue, bans, sessions, audit log, and any
Resend credentials saved through the panel. There is no other application
datastore to back up. `/opt/MailDatos/etc/.env` still holds the database URL and
may hold fallback Resend credentials, while the binary is stateless. Back up the
database, the protected `.env`, and any externally managed TLS material. Keep
backups encrypted and off the mail server.

> **Before a full reinstall**, run `sudo bash ./scripts/uninstall.sh` and choose the safe
> uninstall. This preserves the database, `/opt/MailDatos/etc/.env`, and certificates
> for the new installation. Use `--purge` only when those retained items should be deleted.

## Daily `pg_dump`

A plain custom-format dump, cron'd nightly, is enough for a single-server deployment:

```bash
#!/usr/bin/env bash
# /usr/local/bin/maildatos-backup.sh
set -euo pipefail
BACKUP_DIR=/var/backups/maildatos
KEEP_DAYS=14
DB_URL=$(grep '^MD_DB_URL=' /opt/MailDatos/etc/.env | cut -d= -f2-)

mkdir -p "$BACKUP_DIR"
STAMP=$(date +%Y%m%d-%H%M%S)
pg_dump "$DB_URL" -Fc -f "$BACKUP_DIR/maildatos-$STAMP.dump"

find "$BACKUP_DIR" -name 'maildatos-*.dump' -mtime "+$KEEP_DAYS" -delete
```

```
# /etc/cron.d/maildatos-backup
0 3 * * * root /usr/local/bin/maildatos-backup.sh >> /var/log/maildatos-backup.log 2>&1
```

Ship `$BACKUP_DIR` off-box (rsync/rclone to object storage or a second host) — a nightly
dump sitting next to the database it backs up survives a bad `DROP TABLE`, not a dead disk.

## Restore

If this restore is part of a full MailDatos reinstall, run
`sudo bash ./scripts/uninstall.sh` first and choose the safe uninstall before running the
installer again. This is not required for a routine update or `--reconfigure` run.

Stop MailDatos so no SMTP, IMAP, webhook, or queue write races the restore. Restore into
the intended empty database (or use `--clean --if-exists` only after confirming the URL),
then let the installed binary upgrade the restored schema and refresh its embedded stored
procedures. Release bundles intentionally contain no SQL source files.

```bash
sudo systemctl stop maildatos

# Confirm this points at the restore target before using --clean.
DB_URL=$(grep '^MD_DB_URL=' /opt/MailDatos/etc/.env | cut -d= -f2-)
pg_restore -d "$DB_URL" --clean --if-exists --exit-on-error \
  maildatos-20260717-030000.dump

sudo -u maildatos env MD_DB_URL="$DB_URL" \
  /opt/MailDatos/bin/maildatos db-migrate
sudo systemctl start maildatos
curl --fail http://127.0.0.1:8080/healthz
```

For a brand-new database, create the database and role first, restore without `--clean`,
run `maildatos db-migrate`, then start the service. Test IMAP, SMTP, an inbound message,
and an outbound message before declaring the restore complete.

## What's explicitly out of scope here

- **Point-in-time recovery / WAL archiving** — if you need sub-day RPO, configure
  Postgres's own `archive_command`/replication; that's an operator's Postgres choice,
  not something MailDatos prescribes.
- **Message body storage growth** — `message_bodies.raw` is the full MIME source per
  message; dump size tracks mailbox quotas. Nothing to tune here beyond normal
  `pg_dump` compression (`-Fc` already compresses).
