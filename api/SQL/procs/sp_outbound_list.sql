-- p_domain_id restricts to messages sent by mailboxes on that domain
-- (domain-admin view); NULL = all messages.
DROP FUNCTION IF EXISTS sp_outbound_list(text, integer);
CREATE OR REPLACE FUNCTION sp_outbound_list(
    p_status text DEFAULT NULL,
    p_limit integer DEFAULT 100,
    p_domain_id uuid DEFAULT NULL
) RETURNS TABLE (
    id uuid,
    mailbox_id uuid,
    from_addr text,
    to_addrs text[],
    subject text,
    status text,
    transport text,
    resend_email_id text,
    attempts integer,
    last_error text,
    queued_at timestamptz,
    sent_at timestamptz
)
LANGUAGE sql STABLE AS $$
    SELECT o.id, o.mailbox_id, o.from_addr, o.to_addrs, o.subject, o.status,
           o.transport, o.resend_email_id, o.attempts, o.last_error, o.queued_at, o.sent_at
    FROM outbound_messages o
    WHERE (p_status IS NULL OR o.status = p_status)
      AND (p_domain_id IS NULL OR EXISTS (
            SELECT 1 FROM accounts a WHERE a.id = o.mailbox_id AND a.domain_id = p_domain_id))
    ORDER BY o.queued_at DESC
    LIMIT p_limit;
$$;
