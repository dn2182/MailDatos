-- IMAP acknowledges APPEND only after the message and all requested flags are durable.
CREATE OR REPLACE FUNCTION sp_message_append(
    p_folder uuid, p_raw bytea, p_message_id text, p_subject text, p_from text,
    p_to text[], p_date timestamptz, p_seen boolean, p_draft boolean,
    p_answered boolean, p_flagged boolean, p_deleted boolean, p_keywords text[]
) RETURNS bigint
LANGUAGE plpgsql AS $$
DECLARE
    v_uid bigint;
BEGIN
    v_uid := sp_message_insert(p_folder, p_raw, p_message_id, p_subject, p_from,
        p_to, p_date, p_seen, p_draft, false, false);
    IF p_answered OR p_flagged OR p_deleted OR cardinality(p_keywords) > 0 THEN
        PERFORM sp_message_set_flags(p_folder, v_uid, NULL, p_answered, p_flagged,
            p_deleted, NULL, p_keywords);
    END IF;
    RETURN v_uid;
END;
$$;
