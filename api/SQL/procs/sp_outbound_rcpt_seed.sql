CREATE OR REPLACE FUNCTION sp_outbound_rcpt_seed(p_outbound_id uuid, p_rcpts citext[])
RETURNS void
LANGUAGE sql AS $$
    INSERT INTO outbound_recipients (outbound_id, rcpt)
    SELECT p_outbound_id, unnest(p_rcpts)
    ON CONFLICT (outbound_id, rcpt) DO NOTHING;
$$;
