-- admin_domain_id: NULL = super admin, set = domain admin for that domain.
DROP FUNCTION IF EXISTS sp_account_get_by_email(citext);
CREATE OR REPLACE FUNCTION sp_account_get_by_email(p_email citext)
RETURNS TABLE (id uuid, email citext, password_hash text, display_name text, is_admin boolean, admin_domain_id uuid, is_active boolean)
LANGUAGE sql STABLE AS $$
    SELECT id, email, password_hash, display_name, is_admin, admin_domain_id, is_active FROM accounts WHERE email = p_email;
$$;
