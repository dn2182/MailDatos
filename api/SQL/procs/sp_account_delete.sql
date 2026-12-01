-- Permanent account delete (full erasure). sp_account_set_active remains the
-- soft-off path. Everything the account owns that carries ON DELETE CASCADE —
-- its folders and their messages/bodies, aliases targeting it, group
-- memberships, autoreply config/log, per-day stats, and login sessions — goes
-- with the row. Two references have no cascade and are handled first:
--   * outbound_messages.mailbox_id (NOT NULL, RESTRICT) — its queued/sent
--     history is purged here; outbound_recipients cascades from it.
--   * audit_log.account_id (nullable, RESTRICT) — nulled so the trail survives
--     with the actor anonymized rather than the delete failing.
-- Refuses to remove the last active admin, mirroring sp_account_set_active.
CREATE OR REPLACE FUNCTION sp_account_delete(p_id uuid)
RETURNS void
LANGUAGE plpgsql AS $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM accounts WHERE id = p_id) THEN
        RAISE EXCEPTION 'MD_MAILBOX_NOT_FOUND: %', p_id;
    END IF;

    -- Counts SUPER admins only: domain admins cannot manage admin accounts,
    -- so they cannot restore access once the last super admin is gone.
    IF EXISTS (SELECT 1 FROM accounts WHERE id = p_id AND is_admin AND admin_domain_id IS NULL AND is_active)
       AND NOT EXISTS (SELECT 1 FROM accounts WHERE is_admin AND admin_domain_id IS NULL AND is_active AND id <> p_id) THEN
        RAISE EXCEPTION 'MD_LAST_ACTIVE_ADMIN: cannot delete the last active super admin';
    END IF;

    DELETE FROM outbound_messages WHERE mailbox_id = p_id;
    UPDATE audit_log SET account_id = NULL WHERE account_id = p_id;
    DELETE FROM accounts WHERE id = p_id;
END;
$$;
