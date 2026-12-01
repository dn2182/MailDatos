-- Promote a mailbox user to admin, or demote an admin back to a regular
-- user — the account row (and with it the mailbox, folders, messages,
-- aliases) is untouched either way; only panel rights change.
--   promote: p_is_admin = true, p_admin_domain_id NULL = super admin,
--            set = domain admin for that real (non-alias) domain.
--   demote:  p_is_admin = false (p_admin_domain_id is ignored and cleared).
-- Guards mirror delete/deactivate: never leave zero active super admins, and
-- a dormant admin (no mailbox) has nothing to preserve — delete it instead.
-- Demotion also revokes the account's panel sessions immediately.
CREATE OR REPLACE FUNCTION sp_account_set_admin(
    p_id uuid,
    p_is_admin boolean,
    p_admin_domain_id uuid DEFAULT NULL
) RETURNS void
LANGUAGE plpgsql AS $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM accounts WHERE id = p_id) THEN
        RAISE EXCEPTION 'MD_MAILBOX_NOT_FOUND: %', p_id;
    END IF;

    IF NOT p_is_admin THEN
        IF EXISTS (SELECT 1 FROM accounts WHERE id = p_id AND is_admin AND admin_domain_id IS NULL AND is_active)
           AND NOT EXISTS (SELECT 1 FROM accounts WHERE is_admin AND admin_domain_id IS NULL AND is_active AND id <> p_id) THEN
            RAISE EXCEPTION 'MD_LAST_ACTIVE_ADMIN: cannot demote the last active super admin';
        END IF;
        IF (SELECT domain_id FROM accounts WHERE id = p_id) IS NULL THEN
            RAISE EXCEPTION 'MD_ADMIN_SCOPE_INVALID: account has no mailbox to preserve — delete the admin instead of demoting';
        END IF;
        UPDATE accounts SET is_admin = false, admin_domain_id = NULL, updated_at = now() WHERE id = p_id;
        DELETE FROM sessions WHERE account_id = p_id;
        RETURN;
    END IF;

    IF p_admin_domain_id IS NOT NULL THEN
        IF NOT EXISTS (SELECT 1 FROM domains WHERE id = p_admin_domain_id AND alias_of IS NULL) THEN
            RAISE EXCEPTION 'MD_DOMAIN_NOT_FOUND: %', p_admin_domain_id;
        END IF;
        IF EXISTS (SELECT 1 FROM accounts WHERE id = p_id AND is_admin AND admin_domain_id IS NULL AND is_active)
           AND NOT EXISTS (SELECT 1 FROM accounts WHERE is_admin AND admin_domain_id IS NULL AND is_active AND id <> p_id) THEN
            RAISE EXCEPTION 'MD_LAST_ACTIVE_ADMIN: cannot scope down the last active super admin';
        END IF;
    END IF;

    UPDATE accounts SET is_admin = true, admin_domain_id = p_admin_domain_id, updated_at = now() WHERE id = p_id;
END;
$$;
