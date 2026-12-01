DROP FUNCTION IF EXISTS sp_outbound_mark_sent(uuid, text);
CREATE OR REPLACE FUNCTION sp_outbound_mark_sent(
    p_id uuid,
    p_resend_email_id text,
    p_transport text
)
RETURNS void
LANGUAGE sql AS $$
    UPDATE outbound_messages
    SET status = 'sent', resend_email_id = p_resend_email_id, transport = p_transport,
        sent_at = now(), last_error = NULL, updated_at = now()
    WHERE id = p_id;
$$;
