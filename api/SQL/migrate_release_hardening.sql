-- Release-hardening migration. Keep every statement idempotent so interrupted
-- upgrades can be safely resumed by the embedded migration runner.
ALTER TABLE accounts
    ADD COLUMN IF NOT EXISTS admin_domain_id uuid REFERENCES domains(id);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'accounts_admin_scope_valid'
    ) THEN
        ALTER TABLE accounts ADD CONSTRAINT accounts_admin_scope_valid
            CHECK (is_admin OR admin_domain_id IS NULL);
    END IF;
END;
$$;

CREATE INDEX IF NOT EXISTS idx_outbound_stale_sending
    ON outbound_messages (updated_at) WHERE status = 'sending';

ALTER TABLE webhook_events
    ADD COLUMN IF NOT EXISTS attempts integer NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS processing_started_at timestamptz;
