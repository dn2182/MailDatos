CREATE OR REPLACE FUNCTION sp_ip_ban_list(p_active_only boolean DEFAULT true)
RETURNS TABLE (
    id bigint,
    ip inet,
    reason text,
    source text,
    fail_count integer,
    banned_at timestamptz,
    banned_until timestamptz,
    lifted_at timestamptz
)
LANGUAGE sql STABLE AS $$
    SELECT b.id, b.ip, b.reason, b.source, b.fail_count,
           b.banned_at, b.banned_until, b.lifted_at
    FROM ip_bans b
    WHERE NOT p_active_only
       OR (b.lifted_at IS NULL AND (b.banned_until IS NULL OR b.banned_until > now()))
    ORDER BY b.banned_at DESC;
$$;
