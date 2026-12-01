CREATE OR REPLACE FUNCTION sp_session_delete(p_token_hash text)
RETURNS void
LANGUAGE sql AS $$
    DELETE FROM sessions WHERE token_hash = p_token_hash;
$$;
