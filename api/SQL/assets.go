// Package sqlassets embeds the SQL needed to bootstrap and upgrade an installation.
package sqlassets

import "embed"

// Files contains schema.sql, every migrate_*.sql file, and procs/*.sql.
//
//go:embed schema.sql migrate_*.sql procs/*.sql
var Files embed.FS
