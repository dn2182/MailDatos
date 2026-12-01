-- Records an attempt; on failure, auto-bans past the threshold with escalating
-- duration (15m, 1h, 4h, ... capped at 24h based on bans in the last 24h).
-- Returns banned_until if this attempt triggered a ban, else NULL.
CREATE OR REPLACE FUNCTION sp_auth_record(
    p_ip inet,
    p_protocol text,
    p_username text,
    p_success boolean,
    p_window interval DEFAULT '15 minutes',
    p_threshold integer DEFAULT 5
) RETURNS timestamptz
LANGUAGE plpgsql AS $$
DECLARE
    v_fails integer;
    v_prior_bans integer;
    v_duration interval;
    v_until timestamptz;
BEGIN
    INSERT INTO auth_attempts (ip, protocol, username, success)
    VALUES (p_ip, p_protocol, p_username, p_success);

    IF p_success THEN
        RETURN NULL;
    END IF;

    SELECT count(*) INTO v_fails
    FROM auth_attempts
    WHERE ip = p_ip AND NOT success AND attempted_at > now() - p_window;

    IF v_fails < p_threshold THEN
        RETURN NULL;
    END IF;

    IF sp_ip_is_banned(p_ip) IS NOT NULL THEN
        RETURN NULL;
    END IF;

    SELECT count(*) INTO v_prior_bans
    FROM ip_bans
    WHERE ip = p_ip AND source = 'auto' AND banned_at > now() - interval '24 hours';

    v_duration := LEAST(interval '24 hours',
                        interval '15 minutes' * power(4, v_prior_bans));
    v_until := now() + v_duration;

    INSERT INTO ip_bans (ip, reason, source, fail_count, banned_until)
    VALUES (p_ip,
            format('%s auth failures within %s on %s', v_fails, p_window, p_protocol),
            'auto', v_fails, v_until);

    RETURN v_until;
END;
$$;
