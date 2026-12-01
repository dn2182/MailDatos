-- Migration: two-level admins (super admin vs domain admin).
-- Fresh installs get the column from schema.sql; run this ONCE against an
-- existing database (then reapply procs/*.sql as usual):
--   psql "$MD_DB_URL" -f api/SQL/migrate_admin_scope.sql
-- Idempotent — safe to re-run.
--
-- admin_domain_id: NULL + is_admin = super admin (all domains); set = domain
-- admin restricted to that one domain. Existing admins stay super admins.
ALTER TABLE accounts ADD COLUMN IF NOT EXISTS admin_domain_id uuid REFERENCES domains(id);
