-- Enqueue with daily send-limit enforcement (protects the operator's Resend bill
-- if a mailbox is compromised). Raises MD_SEND_LIMIT_EXCEEDED past the limit.
CREATE OR REPLACE FUNCTION sp_outbound_enqueue(
    p_mailbox_id uuid,
    p_from_addr text,
    p_to_addrs text[],
    p_subject text,
    p_raw bytea
) RETURNS uuid
LANGUAGE plpgsql AS $$
DECLARE
    v_limit integer;
    v_max_mb integer;
    v_sent bigint;
    v_id uuid;
BEGIN
    -- FOR UPDATE serializes concurrent enqueues for this mailbox so the
    -- sent_count check below can't race past daily_send_limit (matches the
    -- lock pattern in sp_message_insert for the receive-limit/quota checks).
    SELECT daily_send_limit, max_message_mb INTO v_limit, v_max_mb
    FROM accounts WHERE id = p_mailbox_id FOR UPDATE;

    IF v_limit IS NULL THEN
        RAISE EXCEPTION 'MD_MAILBOX_NOT_FOUND: %', p_mailbox_id;
    END IF;

    IF v_max_mb > 0 AND octet_length(p_raw) > v_max_mb * 1048576 THEN
        RAISE EXCEPTION 'MD_MESSAGE_TOO_LARGE: % bytes exceeds % MB limit',
            octet_length(p_raw), v_max_mb;
    END IF;

    IF v_limit > 0 THEN
        SELECT COALESCE(sent_count, 0) INTO v_sent
        FROM mailbox_stats
        WHERE mailbox_id = p_mailbox_id AND day = current_date;
        IF COALESCE(v_sent, 0) >= v_limit THEN
            RAISE EXCEPTION 'MD_SEND_LIMIT_EXCEEDED: mailbox % limit %', p_mailbox_id, v_limit;
        END IF;
    END IF;

    INSERT INTO mailbox_stats (mailbox_id, day, sent_count)
    VALUES (p_mailbox_id, current_date, 1)
    ON CONFLICT (mailbox_id, day)
    DO UPDATE SET sent_count = mailbox_stats.sent_count + 1;

    INSERT INTO outbound_messages (mailbox_id, from_addr, to_addrs, subject, raw)
    VALUES (p_mailbox_id, p_from_addr, p_to_addrs, p_subject, p_raw)
    RETURNING id INTO v_id;

    RETURN v_id;
END;
$$;
