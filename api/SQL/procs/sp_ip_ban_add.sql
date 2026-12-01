CREATE OR REPLACE FUNCTION sp_ip_ban_add(
    p_ip inet,
    p_reason text,
    p_duration interval DEFAULT NULL
) RETURNS timestamptz
LANGUAGE sql AS $$
    INSERT INTO ip_bans (ip, reason, source, banned_until)
    VALUES (p_ip, p_reason, 'manual',
            CASE WHEN p_duration IS NULL THEN NULL ELSE now() + p_duration END)
    RETURNING COALESCE(banned_until, 'infinity'::timestamptz);
$$;
