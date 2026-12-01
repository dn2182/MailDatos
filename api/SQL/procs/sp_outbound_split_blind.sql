-- Each private delivery keeps its own provider ID, webhook state and retry history.
CREATE OR REPLACE FUNCTION sp_outbound_split_blind(p_id uuid) RETURNS void
LANGUAGE plpgsql AS $$
DECLARE
    msg outbound_messages%ROWTYPE;
    recipients text[];
BEGIN
    SELECT * INTO STRICT msg FROM outbound_messages WHERE id = p_id FOR UPDATE;
    IF msg.status <> 'sending' OR cardinality(msg.to_addrs) < 2 THEN
        RETURN;
    END IF;

    SELECT array_agg(address ORDER BY first_pos) INTO recipients
    FROM (
        SELECT (array_agg(addr ORDER BY pos))[1] AS address, min(pos) AS first_pos
        FROM unnest(msg.to_addrs) WITH ORDINALITY AS r(addr, pos)
        GROUP BY regexp_replace(addr, '@[^@]*$', '') , lower(substring(addr from '@[^@]*$'))
    ) addresses;

    UPDATE outbound_messages
    SET to_addrs = recipients[1:1], status = 'queued', attempts = attempts - 1,
        next_attempt_at = now(), updated_at = now()
    WHERE id = p_id;

    INSERT INTO outbound_messages(mailbox_id, from_addr, to_addrs, subject, raw, attempts)
    SELECT msg.mailbox_id, msg.from_addr, ARRAY[addr], msg.subject, msg.raw, msg.attempts - 1
    FROM unnest(recipients[2:]) AS addr;
END;
$$;
