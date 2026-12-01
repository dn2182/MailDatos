CREATE OR REPLACE FUNCTION sp_outbound_rcpt_update(
    p_outbound_id uuid,
    p_rcpt citext,
    p_status text,
    p_code integer,
    p_error text
) RETURNS void
LANGUAGE plpgsql AS $$
BEGIN
    IF p_status NOT IN ('pending', 'sent', 'deferred', 'bounced') THEN
        RAISE EXCEPTION 'MD_INVALID_OUTBOUND_RECIPIENT_STATUS: %', p_status;
    END IF;

    UPDATE outbound_recipients
    SET status = p_status,
        attempts = attempts + 1,
        last_code = p_code,
        last_error = p_error,
        updated_at = now()
    WHERE outbound_id = p_outbound_id AND rcpt = p_rcpt;
END;
$$;
