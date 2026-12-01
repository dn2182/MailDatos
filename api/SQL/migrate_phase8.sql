-- Phase 8 one-shot migration for installations that predate direct transport.
-- Run before reapplying schema.sql and the procedures.
BEGIN;

ALTER TABLE domains
    ADD COLUMN IF NOT EXISTS transport text NOT NULL DEFAULT 'resend'
    CHECK (transport IN ('resend', 'direct'));

CREATE TABLE IF NOT EXISTS domain_dkim_keys (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    domain_id    uuid NOT NULL REFERENCES domains(id) ON DELETE CASCADE,
    selector     text NOT NULL,
    algorithm    text NOT NULL DEFAULT 'rsa-2048'
                 CHECK (algorithm IN ('rsa-2048', 'ed25519')),
    private_key  text NOT NULL,
    public_txt   text NOT NULL,
    is_active    boolean NOT NULL DEFAULT true,
    created_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (domain_id, selector)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_dkim_one_active
    ON domain_dkim_keys (domain_id) WHERE is_active;

ALTER TABLE outbound_messages
    ADD COLUMN IF NOT EXISTS next_attempt_at timestamptz NOT NULL DEFAULT now(),
    ADD COLUMN IF NOT EXISTS transport text
    CHECK (transport IN ('resend', 'direct', 'local'));

CREATE TABLE IF NOT EXISTS outbound_recipients (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    outbound_id  uuid NOT NULL REFERENCES outbound_messages(id) ON DELETE CASCADE,
    rcpt         citext NOT NULL,
    status       text NOT NULL DEFAULT 'pending'
                 CHECK (status IN ('pending', 'sent', 'deferred', 'bounced')),
    attempts     integer NOT NULL DEFAULT 0,
    last_code    integer,
    last_error   text,
    updated_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (outbound_id, rcpt)
);

COMMIT;
