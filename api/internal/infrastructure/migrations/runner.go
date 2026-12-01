package migrations

import (
	"context"
	"fmt"
	"io/fs"
	"sort"

	"github.com/jackc/pgx/v5"

	sqlassets "github.com/dn2182/MailDatos/api/SQL"
)

const migrationTableSQL = `
CREATE TABLE IF NOT EXISTS schema_migrations (
    version text PRIMARY KEY,
    applied_at timestamptz NOT NULL DEFAULT now()
)`

type migration struct {
	version string
	path    string
	needed  func(context.Context, *pgx.Conn) (bool, error)
}

// LegacyConfig holds the optional values imported from an existing environment
// file after the stored procedures are current.
type LegacyConfig struct {
	ResendAPIKey, ResendWebhookSecret, PublicIP, HELOName, MXAddr, MXOverride string
}

// Run upgrades an existing database or bootstraps a fresh one, then reapplies
// all current stored procedures. The advisory lock makes concurrent installer
// or service invocations safe.
func Run(ctx context.Context, dbURL string) error {
	conn, err := pgx.Connect(ctx, dbURL)
	if err != nil {
		return fmt.Errorf("connect for migrations: %w", err)
	}
	defer conn.Close(ctx)

	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock(hashtext('maildatos-schema-migrations'))"); err != nil {
		return fmt.Errorf("lock migrations: %w", err)
	}
	defer conn.Exec(context.Background(), "SELECT pg_advisory_unlock(hashtext('maildatos-schema-migrations'))") //nolint:errcheck

	fresh, err := tableMissing(ctx, conn, "settings")
	if err != nil {
		return err
	}
	if fresh {
		if err := execAsset(ctx, conn, "schema.sql"); err != nil {
			return fmt.Errorf("bootstrap schema: %w", err)
		}
	}
	if _, err := conn.Exec(ctx, migrationTableSQL); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	migrations := []migration{
		{"0006_domain_aliases", "migrate_phase6.sql", func(ctx context.Context, c *pgx.Conn) (bool, error) {
			return tableExists(ctx, c, "domain_aliases")
		}},
		{"0008_direct_transport", "migrate_phase8.sql", func(ctx context.Context, c *pgx.Conn) (bool, error) {
			return columnMissing(ctx, c, "domains", "transport")
		}},
		{"0009_unified_accounts", "migrate_accounts_unification.sql", func(ctx context.Context, c *pgx.Conn) (bool, error) {
			admins, err := tableExists(ctx, c, "admin_users")
			if err != nil || !admins {
				return false, err
			}
			return tableExists(ctx, c, "mailboxes")
		}},
		{"0010_admin_scope", "migrate_admin_scope.sql", func(ctx context.Context, c *pgx.Conn) (bool, error) {
			return columnMissing(ctx, c, "accounts", "admin_domain_id")
		}},
		{"0011_release_hardening", "migrate_release_hardening.sql", func(context.Context, *pgx.Conn) (bool, error) {
			return true, nil
		}},
		{"0012_database_settings", "migrate_phase9_db_settings.sql", func(ctx context.Context, c *pgx.Conn) (bool, error) {
			return columnMissing(ctx, c, "settings", "category")
		}},
		{"0013_resend_per_domain", "migrate_phase10_resend_per_domain.sql", func(ctx context.Context, c *pgx.Conn) (bool, error) {
			return columnMissing(ctx, c, "resend_api_keys", "webhook_secret")
		}},
	}

	for _, m := range migrations {
		applied, err := isApplied(ctx, conn, m.version)
		if err != nil {
			return err
		}
		if applied {
			continue
		}
		needed, err := m.needed(ctx, conn)
		if err != nil {
			return fmt.Errorf("check migration %s: %w", m.version, err)
		}
		if needed {
			if err := execAsset(ctx, conn, m.path); err != nil {
				return fmt.Errorf("apply migration %s: %w", m.version, err)
			}
		}
		if _, err := conn.Exec(ctx, "INSERT INTO schema_migrations(version) VALUES($1)", m.version); err != nil {
			return fmt.Errorf("record migration %s: %w", m.version, err)
		}
	}

	paths, err := fs.Glob(sqlassets.Files, "procs/*.sql")
	if err != nil {
		return fmt.Errorf("list procedures: %w", err)
	}
	sort.Strings(paths)
	for _, path := range paths {
		if err := execAsset(ctx, conn, path); err != nil {
			return fmt.Errorf("apply %s: %w", path, err)
		}
	}
	return nil
}

// ImportLegacyConfig copies non-empty legacy environment values through the
// database procedure. It is safe to run on every installer invocation.
func ImportLegacyConfig(ctx context.Context, dbURL string, cfg LegacyConfig) error {
	conn, err := pgx.Connect(ctx, dbURL)
	if err != nil {
		return fmt.Errorf("connect for legacy config import: %w", err)
	}
	defer conn.Close(ctx)
	_, err = conn.Exec(ctx, `SELECT sp_legacy_config_import($1, $2, $3, $4, $5, $6)`,
		nullIfEmpty(cfg.ResendAPIKey), nullIfEmpty(cfg.ResendWebhookSecret), nullIfEmpty(cfg.PublicIP),
		nullIfEmpty(cfg.HELOName), nullIfEmpty(cfg.MXAddr), nullIfEmpty(cfg.MXOverride))
	if err != nil {
		return fmt.Errorf("import legacy config: %w", err)
	}
	return nil
}

func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func execAsset(ctx context.Context, conn *pgx.Conn, path string) error {
	sql, err := sqlassets.Files.ReadFile(path)
	if err != nil {
		return err
	}
	_, err = conn.Exec(ctx, string(sql))
	return err
}

func isApplied(ctx context.Context, conn *pgx.Conn, version string) (bool, error) {
	var applied bool
	err := conn.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version=$1)", version).Scan(&applied)
	return applied, err
}

func tableExists(ctx context.Context, conn *pgx.Conn, table string) (bool, error) {
	var exists bool
	err := conn.QueryRow(ctx, "SELECT to_regclass('public.' || $1) IS NOT NULL", table).Scan(&exists)
	return exists, err
}

func tableMissing(ctx context.Context, conn *pgx.Conn, table string) (bool, error) {
	exists, err := tableExists(ctx, conn, table)
	return !exists, err
}

func columnMissing(ctx context.Context, conn *pgx.Conn, table, column string) (bool, error) {
	var exists bool
	err := conn.QueryRow(ctx, `SELECT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema='public' AND table_name=$1 AND column_name=$2
    )`, table, column).Scan(&exists)
	return !exists, err
}
