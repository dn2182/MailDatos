-- Purges expired sessions; call periodically.
CREATE OR REPLACE FUNCTION sp_session_cleanup()
RETURNS bigint
LANGUAGE sql AS $$
    WITH gone AS (
        DELETE FROM sessions WHERE expires_at < now() RETURNING token_hash
    )
    SELECT count(*) FROM gone;
$$;
