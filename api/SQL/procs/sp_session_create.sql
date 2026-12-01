DROP FUNCTION IF EXISTS sp_session_create(text, uuid, interval);
DROP FUNCTION IF EXISTS sp_session_create(uuid, text, interval);
CREATE OR REPLACE FUNCTION sp_session_create(
    p_account_id uuid,
    p_token_hash text,
    p_ttl interval DEFAULT '12 hours'
) RETURNS uuid
LANGUAGE sql AS $$
    INSERT INTO sessions (account_id, token_hash, expires_at)
    VALUES (p_account_id, p_token_hash, now() + p_ttl)
    RETURNING id;
$$;
