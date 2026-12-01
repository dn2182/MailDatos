-- A failed Sent copy or enqueue rolls back both writes and their accounting.
CREATE OR REPLACE FUNCTION sp_outbound_submit(
    p_mailbox_id uuid, p_from_addr text, p_to_addrs text[], p_subject text,
    p_raw bytea, p_message_id text
) RETURNS void
LANGUAGE plpgsql AS $$
DECLARE
    v_sent uuid;
BEGIN
    SELECT id INTO v_sent FROM folders
    WHERE mailbox_id = p_mailbox_id AND special_use = '\Sent'
    ORDER BY id LIMIT 1;

    IF v_sent IS NOT NULL THEN
        PERFORM sp_message_insert(v_sent, p_raw, p_message_id, p_subject, p_from_addr,
            p_to_addrs, now(), true, false, false, false);
    END IF;

    PERFORM sp_outbound_enqueue(p_mailbox_id, p_from_addr, p_to_addrs, p_subject, p_raw);
END;
$$;
