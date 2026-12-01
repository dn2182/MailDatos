-- Atomic insert: claims the next UID, enforces storage quota (bytes) and — when
-- p_count_received (the inbound-delivery path) — the daily receive-count limit.
-- The 12-argument form (with p_observe_dedup=true) returns (uid, was_dedup),
-- where was_dedup=true means the same-folder Message-ID guard performed a no-op.
-- The legacy 11-argument form continues to return only bigint uid for existing callers.
DROP FUNCTION IF EXISTS sp_message_insert(uuid, bytea, text, text, text, text[], timestamptz, boolean, boolean, boolean);
DROP FUNCTION IF EXISTS sp_message_insert(uuid, bytea, text, text, text, text[], timestamptz, boolean, boolean, boolean, boolean);
DROP FUNCTION IF EXISTS sp_message_insert(uuid, bytea, text, text, text, text[], timestamptz, boolean, boolean, boolean, boolean, boolean);

CREATE OR REPLACE FUNCTION sp_message_insert(
    p_folder_id uuid,
    p_raw bytea,
    p_message_id text,
    p_subject text,
    p_from_addr text,
    p_to_addrs text[],
    p_internal_date timestamptz,
    p_flag_seen boolean,
    p_flag_draft boolean,
    p_count_received boolean,
    p_deduplicate boolean,
    p_observe_dedup boolean
) RETURNS TABLE (uid bigint, was_dedup boolean)
LANGUAGE plpgsql AS $$
DECLARE
    v_uid bigint;
    v_mailbox_id uuid;
    v_size integer := octet_length(p_raw);
    v_quota bigint;
    v_used bigint;
    v_recv_limit integer;
    v_recv_today integer;
    v_max_mb integer;
    v_msg_id uuid;
BEGIN
    -- During MX cutover, a retry may arrive once via webhook and once via :25.
    IF p_deduplicate AND NULLIF(p_message_id, '') IS NOT NULL THEN
        PERFORM pg_advisory_xact_lock(hashtextextended(p_folder_id::text || p_message_id, 0));

        SELECT m.uid INTO v_uid
        FROM messages m
        WHERE m.folder_id = p_folder_id
          AND m.message_id = p_message_id
          AND m.created_at >= now() - interval '24 hours'
        ORDER BY m.created_at DESC
        LIMIT 1;

        IF v_uid IS NOT NULL THEN
            RETURN QUERY SELECT v_uid, true;
            RETURN;
        END IF;
    END IF;

    UPDATE folders
    SET uidnext = uidnext + 1
    WHERE id = p_folder_id
    RETURNING uidnext - 1, mailbox_id INTO v_uid, v_mailbox_id;

    IF v_uid IS NULL THEN
        RAISE EXCEPTION 'MD_FOLDER_NOT_FOUND: %', p_folder_id;
    END IF;

    SELECT quota_bytes, used_bytes, daily_receive_limit, max_message_mb
    INTO v_quota, v_used, v_recv_limit, v_max_mb
    FROM accounts WHERE id = v_mailbox_id FOR UPDATE;

    IF v_quota > 0 AND v_used + v_size > v_quota THEN
        RAISE EXCEPTION 'MD_QUOTA_EXCEEDED: mailbox %', v_mailbox_id;
    END IF;

    IF v_max_mb > 0 AND v_size > v_max_mb * 1048576 THEN
        RAISE EXCEPTION 'MD_MESSAGE_TOO_LARGE: % bytes exceeds % MB limit', v_size, v_max_mb;
    END IF;

    IF p_count_received AND v_recv_limit > 0 THEN
        SELECT COALESCE(received_count, 0) INTO v_recv_today
        FROM mailbox_stats
        WHERE mailbox_id = v_mailbox_id AND day = current_date;

        IF COALESCE(v_recv_today, 0) >= v_recv_limit THEN
            RAISE EXCEPTION 'MD_RECEIVE_LIMIT_EXCEEDED: mailbox % limit %',
                v_mailbox_id, v_recv_limit;
        END IF;
    END IF;

    IF p_count_received THEN
        INSERT INTO mailbox_stats (mailbox_id, day, received_count)
        VALUES (v_mailbox_id, current_date, 1)
        ON CONFLICT (mailbox_id, day)
        DO UPDATE SET received_count = mailbox_stats.received_count + 1;
    END IF;

    INSERT INTO messages (folder_id, uid, message_id, subject, from_addr, to_addrs,
                          internal_date, size_bytes, flag_seen, flag_draft)
    VALUES (p_folder_id, v_uid, p_message_id, p_subject, p_from_addr, COALESCE(p_to_addrs, ARRAY[]::text[]),
            p_internal_date, v_size, p_flag_seen, p_flag_draft)
    RETURNING id INTO v_msg_id;

    INSERT INTO message_bodies (message_id, raw) VALUES (v_msg_id, p_raw);

    UPDATE accounts SET used_bytes = used_bytes + v_size, updated_at = now()
    WHERE id = v_mailbox_id;

    RETURN QUERY SELECT v_uid, false;
END;
$$;

CREATE OR REPLACE FUNCTION sp_message_insert(
    p_folder_id uuid,
    p_raw bytea,
    p_message_id text,
    p_subject text,
    p_from_addr text,
    p_to_addrs text[],
    p_internal_date timestamptz DEFAULT now(),
    p_flag_seen boolean DEFAULT false,
    p_flag_draft boolean DEFAULT false,
    p_count_received boolean DEFAULT false,
    p_deduplicate boolean DEFAULT false
) RETURNS bigint
LANGUAGE sql AS $$
    SELECT uid
    FROM sp_message_insert(
        p_folder_id, p_raw, p_message_id, p_subject, p_from_addr, p_to_addrs,
        p_internal_date, p_flag_seen, p_flag_draft, p_count_received, p_deduplicate, true
    );
$$;
