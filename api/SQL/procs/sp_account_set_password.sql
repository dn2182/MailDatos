CREATE OR REPLACE FUNCTION sp_account_set_password(p_id uuid, p_password_hash text)
RETURNS void
LANGUAGE sql AS $$
    UPDATE accounts SET password_hash = p_password_hash, updated_at = now()
    WHERE id = p_id;
$$;
