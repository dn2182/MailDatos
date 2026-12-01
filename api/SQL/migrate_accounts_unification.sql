-- One-shot pre-1.0 migration to the unified accounts model.
BEGIN;

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM admin_users WHERE role = 'viewer') THEN
        RAISE EXCEPTION 'MD_VIEWER_ROWS_PRESENT: accounts unification cannot migrate viewer admin rows';
    END IF;
END;
$$;

ALTER TABLE mailboxes RENAME TO accounts;
ALTER TABLE accounts ADD COLUMN email citext;
ALTER TABLE accounts ADD COLUMN is_admin boolean NOT NULL DEFAULT false;
ALTER TABLE accounts ALTER COLUMN domain_id DROP NOT NULL;
ALTER TABLE accounts ALTER COLUMN local_part DROP NOT NULL;
UPDATE accounts a
SET email = a.local_part || '@' || d.name
FROM domains d WHERE d.id = a.domain_id;
ALTER TABLE accounts ALTER COLUMN email SET NOT NULL;
ALTER TABLE accounts ADD CONSTRAINT accounts_email_key UNIQUE (email);
ALTER TABLE accounts ADD CONSTRAINT accounts_domain_local_pair CHECK ((domain_id IS NULL) = (local_part IS NULL));

CREATE TEMP TABLE account_id_map (
    old_admin_id uuid PRIMARY KEY,
    account_id uuid NOT NULL
) ON COMMIT DROP;

-- Existing mailbox passwords intentionally survive collisions.
INSERT INTO account_id_map (old_admin_id, account_id)
SELECT u.id, a.id
FROM admin_users u
JOIN accounts a ON a.email = u.email;

UPDATE accounts a SET is_admin = true
FROM admin_users u
WHERE a.email = u.email;

INSERT INTO accounts (email, password_hash, display_name, is_admin)
SELECT u.email, u.password_hash, u.display_name, true
FROM admin_users u
WHERE NOT EXISTS (SELECT 1 FROM accounts a WHERE a.email = u.email);

INSERT INTO account_id_map (old_admin_id, account_id)
SELECT u.id, a.id
FROM admin_users u JOIN accounts a ON a.email = u.email
ON CONFLICT (old_admin_id) DO NOTHING;

-- Materialize formerly-dormant admins on real hosted domains and make folders.
UPDATE accounts a
SET domain_id = d.id, local_part = split_part(a.email::text, '@', 1)::citext, updated_at = now()
FROM domains d
WHERE a.domain_id IS NULL
  AND d.alias_of IS NULL
  AND d.name = split_part(a.email::text, '@', 2)::citext;

INSERT INTO folders (mailbox_id, name, special_use)
SELECT a.id, f.name, f.special_use
FROM accounts a
CROSS JOIN (VALUES ('INBOX', NULL::text), ('Sent', '\Sent'), ('Drafts', '\Drafts'),
                    ('Trash', '\Trash'), ('Junk', '\Junk')) AS f(name, special_use)
WHERE a.domain_id IS NOT NULL
  AND NOT EXISTS (SELECT 1 FROM folders x WHERE x.mailbox_id = a.id AND x.name = f.name);

ALTER TABLE audit_log DROP CONSTRAINT IF EXISTS audit_log_admin_user_id_fkey;
ALTER TABLE audit_log RENAME COLUMN admin_user_id TO account_id;
UPDATE audit_log l SET account_id = m.account_id FROM account_id_map m WHERE l.account_id = m.old_admin_id;
ALTER TABLE audit_log ADD CONSTRAINT audit_log_account_id_fkey
    FOREIGN KEY (account_id) REFERENCES accounts(id);

ALTER TABLE admin_sessions RENAME TO sessions;
ALTER TABLE sessions RENAME COLUMN admin_user_id TO account_id;
TRUNCATE sessions;
ALTER TABLE sessions DROP CONSTRAINT IF EXISTS admin_sessions_admin_user_id_fkey;
ALTER TABLE sessions DROP CONSTRAINT IF EXISTS sessions_admin_user_id_fkey;
ALTER TABLE sessions ADD CONSTRAINT sessions_account_id_fkey
    FOREIGN KEY (account_id) REFERENCES accounts(id) ON DELETE CASCADE;
ALTER INDEX IF EXISTS idx_admin_sessions_user RENAME TO idx_sessions_account;
ALTER INDEX IF EXISTS idx_admin_sessions_expiry RENAME TO idx_sessions_expiry;

DROP TABLE admin_users;

-- Preserve procedure OIDs for mechanical renames; the refreshed procedure
-- files then replace their definitions with the unified signatures.
DROP FUNCTION IF EXISTS sp_admin_create(citext, text, text, text);
DROP FUNCTION IF EXISTS sp_admin_get_by_email(citext);
DROP FUNCTION IF EXISTS sp_admin_list();
DROP FUNCTION IF EXISTS sp_admin_set_active(uuid, boolean);
DROP FUNCTION IF EXISTS sp_admin_touch_login(uuid);
DROP FUNCTION IF EXISTS sp_mailbox_create(uuid, citext, text, text, numeric);
ALTER FUNCTION sp_mailbox_can_send_as(uuid, citext, citext) RENAME TO sp_account_can_send_as;
ALTER FUNCTION sp_mailbox_create_with_aliases(uuid, citext, text, text, numeric, jsonb) RENAME TO sp_account_create_with_aliases;
ALTER FUNCTION sp_mailbox_get_auth(citext, citext) RENAME TO sp_account_get_auth;
ALTER FUNCTION sp_mailbox_list(uuid) RENAME TO sp_account_list;
ALTER FUNCTION sp_mailbox_set_active(uuid, boolean) RENAME TO sp_account_set_active;
ALTER FUNCTION sp_mailbox_set_forward(uuid, citext, boolean) RENAME TO sp_account_set_forward;
ALTER FUNCTION sp_mailbox_set_limits(uuid, integer, integer, integer) RENAME TO sp_account_set_limits;
ALTER FUNCTION sp_mailbox_set_password(uuid, text) RENAME TO sp_account_set_password;
ALTER FUNCTION sp_mailbox_set_quota(uuid, numeric) RENAME TO sp_account_set_quota;
ALTER FUNCTION sp_mailbox_stats(uuid, integer) RENAME TO sp_account_stats;
ALTER FUNCTION sp_mailbox_touch_login(uuid) RENAME TO sp_account_touch_login;
COMMIT;
