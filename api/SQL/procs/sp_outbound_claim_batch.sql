-- Worker claim: SKIP LOCKED makes concurrent workers safe.
CREATE OR REPLACE FUNCTION sp_outbound_claim_batch(p_limit integer DEFAULT 10)
RETURNS TABLE (
    id uuid,
    mailbox_id uuid,
    from_addr text,
    to_addrs text[],
    subject text,
    raw bytea,
    attempts integer
)
LANGUAGE sql AS $$
    UPDATE outbound_messages o
    SET status = 'sending', attempts = o.attempts + 1, updated_at = now()
    WHERE o.id IN (
        SELECT q.id FROM outbound_messages q
        WHERE (q.status = 'queued' AND q.next_attempt_at <= now())
           OR (q.status = 'sending' AND q.updated_at <= now() - interval '10 minutes')
        ORDER BY q.queued_at
        LIMIT p_limit
        FOR UPDATE SKIP LOCKED
    )
    RETURNING o.id, o.mailbox_id, o.from_addr, o.to_addrs, o.subject, o.raw, o.attempts;
$$;
