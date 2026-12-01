-- Requeues for retry until max attempts, then fails permanently.
CREATE OR REPLACE FUNCTION sp_outbound_mark_failed(
    p_id uuid,
    p_error text,
    p_max_attempts integer DEFAULT 5
) RETURNS void
LANGUAGE sql AS $$
    UPDATE outbound_messages
    SET status = CASE WHEN attempts >= p_max_attempts THEN 'failed' ELSE 'queued' END,
        last_error = p_error,
        next_attempt_at = CASE
            WHEN attempts >= p_max_attempts THEN next_attempt_at
            ELSE now() + CASE
                WHEN attempts <= 1 THEN interval '1 minute'
                WHEN attempts = 2 THEN interval '5 minutes'
                WHEN attempts = 3 THEN interval '30 minutes'
                WHEN attempts = 4 THEN interval '2 hours'
                ELSE interval '6 hours'
            END
        END,
        updated_at = now()
    WHERE id = p_id;
$$;
