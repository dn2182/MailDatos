-- Applied from Resend delivery webhooks (email.delivered / email.bounced).
CREATE OR REPLACE FUNCTION sp_outbound_set_delivery_status(
    p_resend_email_id text,
    p_status text
) RETURNS void
LANGUAGE sql AS $$
    UPDATE outbound_messages
    SET status = p_status, updated_at = now()
    WHERE resend_email_id = p_resend_email_id
      AND p_status IN ('delivered', 'bounced');
$$;
