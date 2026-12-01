CREATE OR REPLACE FUNCTION sp_auth_attempts_recent(
    p_ip inet DEFAULT NULL,
    p_limit integer DEFAULT 100
) RETURNS TABLE (
    id bigint,
    ip inet,
    protocol text,
    username text,
    success boolean,
    attempted_at timestamptz
)
LANGUAGE sql STABLE AS $$
    SELECT a.id, a.ip, a.protocol, a.username, a.success, a.attempted_at
    FROM auth_attempts a
    WHERE p_ip IS NULL OR a.ip = p_ip
    ORDER BY a.attempted_at DESC
    LIMIT p_limit;
$$;
