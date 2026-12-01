-- Per-domain Resend API keys. Operators with an environment-only key must import
-- it into the default row before starting the new binary:
-- psql "$MD_DB_URL" -v resend_api_key="$RESEND_API_KEY" -f SQL/migrate_legacy_config.sql
BEGIN;

ALTER TABLE resend_api_keys
    ADD COLUMN IF NOT EXISTS webhook_secret text;
-- Reserved for per-domain Resend inbound webhook signing secrets.
-- Not read or written by any code path yet.

-- Drop every FK on domain_id by catalog lookup: live DBs may carry a
-- differently named (or duplicate) constraint, and a name-guessing
-- DROP IF EXISTS would silently no-op.
DO $$
DECLARE fk record;
BEGIN
    FOR fk IN
        SELECT conname
        FROM pg_constraint
        WHERE conrelid = 'resend_api_keys'::regclass
          AND contype = 'f'
          AND EXISTS (
              SELECT 1
              FROM unnest(conkey) AS k(attnum)
              JOIN pg_attribute a
                ON a.attrelid = conrelid AND a.attnum = k.attnum
              WHERE a.attname = 'domain_id'
          )
    LOOP
        EXECUTE format('ALTER TABLE resend_api_keys DROP CONSTRAINT %I', fk.conname);
    END LOOP;
END $$;
ALTER TABLE resend_api_keys
    ADD CONSTRAINT resend_api_keys_domain_id_fkey
    FOREIGN KEY (domain_id) REFERENCES domains(id) ON DELETE CASCADE;

WITH ranked AS (
    SELECT id, row_number() OVER (
        PARTITION BY domain_id ORDER BY created_at DESC, id DESC
    ) AS position
    FROM resend_api_keys
    WHERE status = 'active'
)
UPDATE resend_api_keys k
SET status = 'disabled', updated_at = now()
FROM ranked r
WHERE k.id = r.id AND r.position > 1;

CREATE UNIQUE INDEX IF NOT EXISTS idx_resend_api_keys_one_active
    ON resend_api_keys (domain_id) NULLS NOT DISTINCT
    WHERE status = 'active';

DROP FUNCTION IF EXISTS sp_resend_key_list();
ALTER TABLE resend_api_keys
    DROP CONSTRAINT IF EXISTS resend_api_keys_label_domain_id_key;
CREATE UNIQUE INDEX IF NOT EXISTS idx_resend_api_keys_active_label
    ON resend_api_keys (label, domain_id) NULLS NOT DISTINCT
    WHERE status = 'active';

INSERT INTO resend_api_keys (label, key_value, domain_id, status)
SELECT 'default', s.value, NULL, 'active'
FROM settings s
WHERE s.key = 'resend_api_key' AND COALESCE(s.value, '') <> ''
  AND NOT EXISTS (
      SELECT 1 FROM resend_api_keys
      WHERE domain_id IS NULL AND status = 'active'
  );

COMMIT;
