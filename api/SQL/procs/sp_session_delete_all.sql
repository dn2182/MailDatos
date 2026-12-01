-- Kills every session for an admin (password change / "sign out everywhere").
CREATE OR REPLACE FUNCTION sp_session_delete_all(p_account_id uuid)
RETURNS void
LANGUAGE sql AS $$
    DELETE FROM sessions WHERE account_id = p_account_id;
$$;
