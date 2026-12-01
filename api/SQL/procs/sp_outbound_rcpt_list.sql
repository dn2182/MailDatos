-- p_domain_id guards domain-admin calls: rows only come back when the message
-- was sent by a mailbox on that domain (NULL = no restriction).
DROP FUNCTION IF EXISTS sp_outbound_rcpt_list(uuid);
CREATE OR REPLACE FUNCTION sp_outbound_rcpt_list(p_outbound_id uuid, p_domain_id uuid DEFAULT NULL)
RETURNS TABLE (
    rcpt citext,
    status text,
    attempts integer,
    last_code integer,
    last_error text,
    updated_at timestamptz
)
LANGUAGE sql STABLE AS $$
    SELECT r.rcpt, r.status, r.attempts, r.last_code, r.last_error, r.updated_at
    FROM outbound_recipients r
    JOIN outbound_messages o ON o.id = r.outbound_id
    WHERE r.outbound_id = p_outbound_id
      AND (p_domain_id IS NULL OR EXISTS (
            SELECT 1 FROM accounts a WHERE a.id = o.mailbox_id AND a.domain_id = p_domain_id))
    ORDER BY r.rcpt;
$$;
