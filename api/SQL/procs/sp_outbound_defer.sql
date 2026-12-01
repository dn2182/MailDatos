CREATE OR REPLACE FUNCTION sp_outbound_defer(
    p_id uuid,
    p_error text,
    p_next_attempt_at timestamptz
) RETURNS void
LANGUAGE sql AS $$
    UPDATE outbound_messages
    SET status = 'queued',
        last_error = p_error,
        next_attempt_at = p_next_attempt_at,
        updated_at = now()
    WHERE id = p_id;
$$;
