CREATE OR REPLACE FUNCTION sp_account_touch_login(p_id uuid)
RETURNS void
LANGUAGE sql AS $$
    UPDATE accounts SET last_login_at = now() WHERE id = p_id;
$$;
