-- MailDatos — database schema (tables + indexes)
-- Requires PostgreSQL 16+
-- Stored procedures live in SQL/procs/, one file per procedure.

CREATE EXTENSION IF NOT EXISTS citext;
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- ============================================================
-- Settings / admin
-- ============================================================

CREATE TABLE settings (
    key          text PRIMARY KEY,
    value        text NOT NULL,
    category     text NOT NULL DEFAULT 'general',
    description  text NOT NULL DEFAULT '',
    is_secret    boolean NOT NULL DEFAULT false,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);

INSERT INTO settings (key, value, category, description, is_secret)
VALUES
    ('mail.public_ip', '', 'mail', 'Public server IP used by DNS and direct-transport readiness checks.', false),
    ('mail.helo_name', '', 'mail', 'Server mail FQDN used for HELO and direct-transport readiness checks.', false),
    ('mail.mx_addr', '', 'mail', 'Inbound MX listener address; blank disables the direct-mode listener.', false),
    ('mail.mx_override', '', 'mail', 'Optional SMTP relay override for direct-transport testing.', false),
    ('resend_webhook_secret', '', 'resend', 'Webhook signing secret used to validate Resend events.', true)
ON CONFLICT (key) DO NOTHING;

-- ============================================================
-- Domains / mailboxes / aliases
-- ============================================================

-- alias_of NULL = real domain; set = alias domain, and every local part on the
-- target (mailboxes, aliases, groups, catch-all) answers here too. An alias
-- domain still runs the full Resend pipeline (inbound MX + verification).
-- alias_of is write-once (set at INSERT only, no update path) so a domain can
-- never later become an alias out from under aliases already pointing at it.
CREATE TABLE domains (
    id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name                 citext NOT NULL UNIQUE,
    alias_of             uuid REFERENCES domains(id),
    transport            text NOT NULL DEFAULT 'resend'
                         CHECK (transport IN ('resend', 'direct')),
    resend_domain_id     text,
    outbound_status      text NOT NULL DEFAULT 'pending'
                         CHECK (outbound_status IN ('pending', 'verified', 'failed')),
    inbound_status       text NOT NULL DEFAULT 'pending'
                         CHECK (inbound_status IN ('pending', 'verified', 'failed', 'disabled')),
    dns_last_checked_at  timestamptz,
    dns_ok               boolean NOT NULL DEFAULT false,
    dns_results          jsonb NOT NULL DEFAULT '{}',
    is_active            boolean NOT NULL DEFAULT true,
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_at           timestamptz NOT NULL DEFAULT now(),
    CHECK (alias_of <> id)
);

-- Direct-mode signing keys. Rotation retains inactive rows so their DNS records
-- remain verifiable until the operator removes them.
CREATE TABLE domain_dkim_keys (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    domain_id    uuid NOT NULL REFERENCES domains(id) ON DELETE CASCADE,
    selector     text NOT NULL,
    algorithm    text NOT NULL DEFAULT 'rsa-2048'
                 CHECK (algorithm IN ('rsa-2048', 'ed25519')),
    private_key  text NOT NULL,
    public_txt   text NOT NULL,
    is_active    boolean NOT NULL DEFAULT true,
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX idx_dkim_one_active_selector
    ON domain_dkim_keys (domain_id, selector) WHERE is_active;

-- Keys may be rotated independently by selector.  Private material is only
-- exposed by the signer-specific procedure, never by administrative reads.
ALTER TABLE domain_dkim_keys
    ADD COLUMN IF NOT EXISTS status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive', 'revoked')),
    ADD COLUMN IF NOT EXISTS rotated_at timestamptz;

CREATE TABLE resend_api_keys (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    label       text NOT NULL,
    key_value   text NOT NULL,
    domain_id   uuid REFERENCES domains(id) ON DELETE CASCADE,
    status      text NOT NULL DEFAULT 'active'
                CHECK (status IN ('active', 'disabled', 'revoked')),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    revoked_at  timestamptz,
    webhook_secret text
);
CREATE INDEX idx_resend_api_keys_active ON resend_api_keys (domain_id, created_at DESC)
    WHERE status = 'active';
CREATE UNIQUE INDEX idx_resend_api_keys_one_active
    ON resend_api_keys (domain_id) NULLS NOT DISTINCT WHERE status = 'active';
CREATE UNIQUE INDEX idx_resend_api_keys_active_label
    ON resend_api_keys (label, domain_id) NULLS NOT DISTINCT WHERE status = 'active';


-- Quotas: storage quota in bytes (interfaces speak GB); send/receive limits are
-- # of emails per calendar day; max_message_mb includes attachments. 0 = unlimited.
CREATE TABLE accounts (
    id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email                citext NOT NULL UNIQUE,
    domain_id            uuid REFERENCES domains(id),
    local_part           citext,
    password_hash        text NOT NULL,
    display_name         text NOT NULL DEFAULT '',
    is_admin             boolean NOT NULL DEFAULT false,
    -- Admin scope: NULL = super admin (all domains); set = domain admin,
    -- restricted to that one domain. Meaningless unless is_admin.
    admin_domain_id      uuid REFERENCES domains(id),
    quota_bytes          bigint NOT NULL DEFAULT 1073741824,
    used_bytes           bigint NOT NULL DEFAULT 0,
    forward_to           citext,
    forward_keep_copy    boolean NOT NULL DEFAULT true,
    daily_send_limit     integer NOT NULL DEFAULT 500,
    daily_receive_limit  integer NOT NULL DEFAULT 0,
    max_message_mb       integer NOT NULL DEFAULT 25,
    last_login_at        timestamptz,
    is_active            boolean NOT NULL DEFAULT true,
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_at           timestamptz NOT NULL DEFAULT now(),
    UNIQUE (domain_id, local_part),
    CHECK ((domain_id IS NULL) = (local_part IS NULL)),
    CONSTRAINT accounts_admin_scope_valid CHECK (is_admin OR admin_domain_id IS NULL)
);

-- Multi-target aliases: several rows may share (domain_id, local_part), one per
-- destination — that is the distribution-list mechanism. local_part '*' = catch-all.
CREATE TABLE aliases (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    domain_id          uuid NOT NULL REFERENCES domains(id),
    local_part         citext NOT NULL,
    target_mailbox_id  uuid REFERENCES accounts(id) ON DELETE CASCADE,
    target_external    citext,
    is_active          boolean NOT NULL DEFAULT true,
    created_at         timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT aliases_unique_target
        UNIQUE NULLS NOT DISTINCT (domain_id, local_part, target_mailbox_id, target_external),
    CHECK (num_nonnulls(target_mailbox_id, target_external) = 1)
);

-- Distribution lists: local mailboxes only in v1 (no external members,
-- no send-as-group). Resolution mirrors the alias -> mailbox fan-out.
CREATE TABLE mail_groups (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    domain_id     uuid NOT NULL REFERENCES domains(id),
    local_part    citext NOT NULL,
    display_name  text NOT NULL DEFAULT '',
    is_active     boolean NOT NULL DEFAULT true,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (domain_id, local_part)
);

CREATE TABLE mail_group_members (
    group_id    uuid NOT NULL REFERENCES mail_groups(id) ON DELETE CASCADE,
    mailbox_id  uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    added_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (group_id, mailbox_id)
);

-- ============================================================
-- Folders / messages (IMAP storage)
-- ============================================================

CREATE TABLE folders (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    mailbox_id   uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    name         text NOT NULL,
    special_use  text CHECK (special_use IN ('\Sent', '\Trash', '\Drafts', '\Junk', '\Archive')),
    uidvalidity  bigint NOT NULL DEFAULT floor(extract(epoch FROM now()))::bigint,
    uidnext      bigint NOT NULL DEFAULT 1,
    created_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (mailbox_id, name)
);

CREATE TABLE messages (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    folder_id      uuid NOT NULL REFERENCES folders(id) ON DELETE CASCADE,
    uid            bigint NOT NULL,
    message_id     text,                     -- Message-ID header
    subject        text,
    from_addr      text,
    to_addrs       text[] NOT NULL DEFAULT '{}',
    internal_date  timestamptz NOT NULL DEFAULT now(),
    size_bytes     integer NOT NULL,
    flag_seen      boolean NOT NULL DEFAULT false,
    flag_answered  boolean NOT NULL DEFAULT false,
    flag_flagged   boolean NOT NULL DEFAULT false,
    flag_deleted   boolean NOT NULL DEFAULT false,
    flag_draft     boolean NOT NULL DEFAULT false,
    keywords       text[] NOT NULL DEFAULT '{}',
    created_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (folder_id, uid)
);

CREATE INDEX idx_messages_folder_date ON messages (folder_id, internal_date DESC);
CREATE INDEX idx_messages_folder_unseen ON messages (folder_id) WHERE NOT flag_seen;

CREATE TABLE message_bodies (
    message_id  uuid PRIMARY KEY REFERENCES messages(id) ON DELETE CASCADE,
    raw         bytea NOT NULL
);

-- ============================================================
-- Outbound queue
-- ============================================================

CREATE TABLE outbound_messages (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    mailbox_id       uuid NOT NULL REFERENCES accounts(id),
    from_addr        text NOT NULL,
    to_addrs         text[] NOT NULL,
    subject          text,
    raw              bytea NOT NULL,
    status           text NOT NULL DEFAULT 'queued'
                     CHECK (status IN ('queued', 'sending', 'sent', 'delivered', 'failed', 'bounced')),
    resend_email_id  text,
    attempts         integer NOT NULL DEFAULT 0,
    last_error       text,
    next_attempt_at  timestamptz NOT NULL DEFAULT now(),
    transport        text CHECK (transport IN ('resend', 'direct', 'local')),
    queued_at        timestamptz NOT NULL DEFAULT now(),
    sent_at          timestamptz,
    updated_at       timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_outbound_claimable ON outbound_messages (queued_at)
    WHERE status = 'queued';
CREATE INDEX idx_outbound_stale_sending ON outbound_messages (updated_at)
    WHERE status = 'sending';
CREATE INDEX idx_outbound_resend_id ON outbound_messages (resend_email_id)
    WHERE resend_email_id IS NOT NULL;

-- Per-recipient state exists only for direct sends, whose SMTP outcomes may differ.
CREATE TABLE outbound_recipients (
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

-- ============================================================
-- Webhook idempotency ledger / audit
-- ============================================================

CREATE TABLE webhook_events (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    provider      text NOT NULL DEFAULT 'resend',
    event_id      text NOT NULL,
    event_type    text NOT NULL,
    payload       jsonb NOT NULL,
    processed     boolean NOT NULL DEFAULT false,
    error         text,
    attempts      integer NOT NULL DEFAULT 0,
    processing_started_at timestamptz,
    received_at   timestamptz NOT NULL DEFAULT now(),
    processed_at  timestamptz,
    UNIQUE (provider, event_id)
);

CREATE INDEX idx_webhook_unprocessed ON webhook_events (received_at)
    WHERE NOT processed;

CREATE TABLE audit_log (
    id             bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_id     uuid REFERENCES accounts(id),
    action         text NOT NULL,
    entity         text NOT NULL,
    entity_id      text,
    details        jsonb NOT NULL DEFAULT '{}',
    created_at     timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_audit_entity ON audit_log (entity, entity_id);

-- ============================================================
-- Auth security (fail2ban-style banning)
-- ============================================================

-- Every auth attempt on every surface; feeds the auto-ban logic.
CREATE TABLE auth_attempts (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ip            inet NOT NULL,
    protocol      text NOT NULL CHECK (protocol IN ('smtp', 'imap', 'api')),
    username      text,
    success       boolean NOT NULL,
    attempted_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_auth_attempts_ip_time ON auth_attempts (ip, attempted_at DESC);
CREATE INDEX idx_auth_attempts_cleanup ON auth_attempts (attempted_at);

-- banned_until NULL = permanent; lifted_at set = ban removed (history kept).
CREATE TABLE ip_bans (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ip            inet NOT NULL,
    reason        text NOT NULL,
    source        text NOT NULL DEFAULT 'auto' CHECK (source IN ('auto', 'manual')),
    fail_count    integer,
    banned_at     timestamptz NOT NULL DEFAULT now(),
    banned_until  timestamptz,
    lifted_at     timestamptz
);

CREATE INDEX idx_ip_bans_active ON ip_bans (ip) WHERE lifted_at IS NULL;

-- ============================================================
-- Autoreply (vacation / out-of-office)
-- ============================================================

CREATE TABLE autoreplies (
    mailbox_id  uuid PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE,
    enabled     boolean NOT NULL DEFAULT false,
    subject     text NOT NULL DEFAULT '',
    body        text NOT NULL DEFAULT '',
    starts_at   timestamptz,
    ends_at     timestamptz,
    updated_at  timestamptz NOT NULL DEFAULT now()
);

-- One auto-reply per sender per cooldown window.
CREATE TABLE autoreply_log (
    mailbox_id  uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    sender      citext NOT NULL,
    sent_at     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (mailbox_id, sender)
);

-- ============================================================
-- Daily counters (count-based quotas + activity graphs)
-- ============================================================

-- One row per mailbox per day; the source of truth for count-based quotas
-- and the panel's activity graphs. Survives message deletion/expunge.
CREATE TABLE mailbox_stats (
    mailbox_id      uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    day             date NOT NULL,
    sent_count      integer NOT NULL DEFAULT 0,
    received_count  integer NOT NULL DEFAULT 0,
    PRIMARY KEY (mailbox_id, day)
);

-- ============================================================
-- Sessions (opaque bearer tokens — revocable)
-- ============================================================

CREATE TABLE sessions (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id    uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    token_hash    text NOT NULL UNIQUE,       -- sha256 hex of the opaque token
    created_at    timestamptz NOT NULL DEFAULT now(),
    expires_at    timestamptz NOT NULL,
    last_used_at  timestamptz
);

CREATE INDEX idx_sessions_account ON sessions (account_id);
CREATE INDEX idx_sessions_expiry ON sessions (expires_at);
