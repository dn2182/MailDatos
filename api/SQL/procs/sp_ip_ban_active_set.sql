-- Loads active bans for the in-memory cache at listener startup.
CREATE OR REPLACE FUNCTION sp_ip_ban_active_set()
RETURNS TABLE (ip inet, banned_until timestamptz)
LANGUAGE sql STABLE AS $$
    SELECT b.ip, max(COALESCE(b.banned_until, 'infinity'::timestamptz))
    FROM ip_bans b
    WHERE b.lifted_at IS NULL
      AND (b.banned_until IS NULL OR b.banned_until > now())
    GROUP BY b.ip;
$$;
