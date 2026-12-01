-- Re-queues a failed/bounced message (admin retry). Returns false if the
-- message is not in a retryable state. p_domain_id guards domain-admin calls:
-- when set, only a message sent by a mailbox on that domain is touched.
DROP FUNCTION IF EXISTS sp_outbound_requeue(uuid);
CREATE OR REPLACE FUNCTION sp_outbound_requeue(p_id uuid, p_domain_id uuid DEFAULT NULL)
RETURNS boolean
LANGUAGE sql AS $$
    WITH upd AS (
        UPDATE outbound_messages o
        SET status = 'queued', attempts = 0, last_error = NULL, next_attempt_at = now(), updated_at = now()
        WHERE o.id = p_id AND o.status IN ('failed', 'bounced')
          AND (p_domain_id IS NULL OR EXISTS (
                SELECT 1 FROM accounts a WHERE a.id = o.mailbox_id AND a.domain_id = p_domain_id))
        RETURNING o.id
    ), reset_recipients AS (
        UPDATE outbound_recipients r
        SET status = 'pending', attempts = 0, last_code = NULL, last_error = NULL, updated_at = now()
        FROM upd WHERE r.outbound_id = upd.id AND r.status = 'bounced'
    )
    SELECT EXISTS (SELECT 1 FROM upd);
$$;
