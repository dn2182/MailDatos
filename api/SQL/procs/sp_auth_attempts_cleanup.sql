CREATE OR REPLACE FUNCTION sp_auth_attempts_cleanup(p_keep interval DEFAULT '7 days')
RETURNS bigint
LANGUAGE sql AS $$
    WITH gone AS (
        DELETE FROM auth_attempts
        WHERE attempted_at < now() - p_keep
        RETURNING id
    )
    SELECT count(*) FROM gone;
$$;
