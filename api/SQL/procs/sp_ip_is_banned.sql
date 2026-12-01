-- Returns the moment the ban expires ('infinity' for permanent), NULL if not banned.
CREATE OR REPLACE FUNCTION sp_ip_is_banned(p_ip inet)
RETURNS timestamptz
LANGUAGE sql STABLE AS $$
    SELECT max(COALESCE(banned_until, 'infinity'::timestamptz))
    FROM ip_bans
    WHERE ip = p_ip
      AND lifted_at IS NULL
      AND (banned_until IS NULL OR banned_until > now());
$$;
