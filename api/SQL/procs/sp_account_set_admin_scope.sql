-- Changes an admin's scope: p_domain_id NULL = super admin (all domains),
-- set = domain admin restricted to that one real (non-alias) domain.
-- Scoping down the last active super admin is refused — domain admins cannot
-- manage admin accounts, so no one could ever scope anyone back up.
CREATE OR REPLACE FUNCTION sp_account_set_admin_scope(p_id uuid, p_domain_id uuid)
RETURNS void
LANGUAGE plpgsql AS $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM accounts WHERE id = p_id AND is_admin) THEN
        RAISE EXCEPTION 'MD_MAILBOX_NOT_FOUND: % is not an admin account', p_id;
    END IF;

    IF p_domain_id IS NOT NULL THEN
        IF NOT EXISTS (SELECT 1 FROM domains WHERE id = p_domain_id AND alias_of IS NULL) THEN
            RAISE EXCEPTION 'MD_DOMAIN_NOT_FOUND: %', p_domain_id;
        END IF;
        IF EXISTS (SELECT 1 FROM accounts WHERE id = p_id AND admin_domain_id IS NULL AND is_active)
           AND NOT EXISTS (SELECT 1 FROM accounts WHERE is_admin AND admin_domain_id IS NULL AND is_active AND id <> p_id) THEN
            RAISE EXCEPTION 'MD_LAST_ACTIVE_ADMIN: cannot scope down the last active super admin';
        END IF;
    END IF;

    UPDATE accounts SET admin_domain_id = p_domain_id, updated_at = now() WHERE id = p_id;
END;
$$;
