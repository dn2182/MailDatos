CREATE OR REPLACE FUNCTION sp_ip_ban_lift(p_ip inet)
RETURNS integer
LANGUAGE sql AS $$
    WITH lifted AS (
        UPDATE ip_bans SET lifted_at = now()
        WHERE ip = p_ip AND lifted_at IS NULL
          AND (banned_until IS NULL OR banned_until > now())
        RETURNING id
    )
    SELECT count(*)::integer FROM lifted;
$$;
