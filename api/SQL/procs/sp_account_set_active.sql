-- Guard counts SUPER admins only (admin_domain_id IS NULL): domain admins
-- cannot manage admin accounts, so leaving only domain admins active would
-- lock admin management out entirely.
CREATE OR REPLACE FUNCTION sp_account_set_active(p_id uuid, p_active boolean)
RETURNS void
LANGUAGE plpgsql AS $$
BEGIN
    IF NOT p_active
       AND EXISTS (SELECT 1 FROM accounts WHERE id = p_id AND is_admin AND admin_domain_id IS NULL AND is_active)
       AND NOT EXISTS (SELECT 1 FROM accounts WHERE is_admin AND admin_domain_id IS NULL AND is_active AND id <> p_id) THEN
        RAISE EXCEPTION 'MD_LAST_ACTIVE_ADMIN: cannot deactivate the last active super admin';
    END IF;
    UPDATE accounts SET is_active = p_active, updated_at = now() WHERE id = p_id;
END;
$$;
