-- Phase 9 one-shot migration: database-managed credentials and application settings.
-- Run before reapplying the procedures.  Safe to run repeatedly.
BEGIN;

ALTER TABLE domain_dkim_keys DROP CONSTRAINT IF EXISTS domain_dkim_keys_domain_id_selector_key;
DROP INDEX IF EXISTS idx_dkim_one_active;
ALTER TABLE domain_dkim_keys
    ADD COLUMN IF NOT EXISTS status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive', 'revoked')),
    ADD COLUMN IF NOT EXISTS rotated_at timestamptz;
UPDATE domain_dkim_keys
SET status = CASE WHEN is_active THEN 'active' ELSE 'inactive' END
WHERE status = 'active' AND NOT is_active;
CREATE UNIQUE INDEX IF NOT EXISTS idx_dkim_one_active_selector
    ON domain_dkim_keys (domain_id, selector) WHERE is_active;

CREATE TABLE IF NOT EXISTS resend_api_keys (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    label       text NOT NULL,
    key_value   text NOT NULL,
    domain_id   uuid REFERENCES domains(id) ON DELETE SET NULL,
    status      text NOT NULL DEFAULT 'active'
                CHECK (status IN ('active', 'disabled', 'revoked')),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    revoked_at  timestamptz,
    UNIQUE NULLS NOT DISTINCT (label, domain_id)
);
CREATE INDEX IF NOT EXISTS idx_resend_api_keys_active
    ON resend_api_keys (domain_id, created_at DESC) WHERE status = 'active';

ALTER TABLE settings
    ADD COLUMN IF NOT EXISTS category text NOT NULL DEFAULT 'general',
    ADD COLUMN IF NOT EXISTS description text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS is_secret boolean NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS created_at timestamptz NOT NULL DEFAULT now();

INSERT INTO settings (key, value, category, description, is_secret)
VALUES
    ('mail.public_ip', '', 'mail', 'Public server IP used by DNS and direct-transport readiness checks.', false),
    ('mail.helo_name', '', 'mail', 'Server mail FQDN used for HELO and direct-transport readiness checks.', false),
    ('mail.mx_addr', '', 'mail', 'Inbound MX listener address; blank disables the direct-mode listener.', false),
    ('mail.mx_override', '', 'mail', 'Optional SMTP relay override for direct-transport testing.', false),
    ('resend_webhook_secret', '', 'resend', 'Webhook signing secret used to validate Resend events.', true)
ON CONFLICT (key) DO NOTHING;

COMMIT;
