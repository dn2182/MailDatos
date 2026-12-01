DROP FUNCTION IF EXISTS sp_account_set_limits(uuid, integer, integer, integer);
-- Send/receive limits are counts of emails per day; message size is MB.
-- NULL leaves a limit unchanged; 0 = unlimited.
CREATE OR REPLACE FUNCTION sp_account_set_limits(
    p_id uuid,
    p_daily_send_limit integer DEFAULT NULL,
    p_daily_receive_limit integer DEFAULT NULL,
    p_max_message_mb integer DEFAULT NULL
) RETURNS void
LANGUAGE sql AS $$
    UPDATE accounts
    SET daily_send_limit    = COALESCE(p_daily_send_limit, daily_send_limit),
        daily_receive_limit = COALESCE(p_daily_receive_limit, daily_receive_limit),
        max_message_mb      = COALESCE(p_max_message_mb, max_message_mb),
        updated_at = now()
    WHERE id = p_id;
$$;
