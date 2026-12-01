CREATE OR REPLACE FUNCTION sp_message_list(
    p_folder_id uuid,
    p_uid_from bigint DEFAULT 1,
    p_uid_to bigint DEFAULT NULL,
    p_limit integer DEFAULT 500
) RETURNS TABLE (
    id uuid,
    uid bigint,
    message_id text,
    subject text,
    from_addr text,
    to_addrs text[],
    internal_date timestamptz,
    size_bytes integer,
    flag_seen boolean,
    flag_answered boolean,
    flag_flagged boolean,
    flag_deleted boolean,
    flag_draft boolean,
    keywords text[]
)
LANGUAGE sql STABLE AS $$
    SELECT m.id, m.uid, m.message_id, m.subject, m.from_addr, m.to_addrs,
           m.internal_date, m.size_bytes,
           m.flag_seen, m.flag_answered, m.flag_flagged, m.flag_deleted, m.flag_draft,
           m.keywords
    FROM messages m
    WHERE m.folder_id = p_folder_id
      AND m.uid >= p_uid_from
      AND (p_uid_to IS NULL OR m.uid <= p_uid_to)
    ORDER BY m.uid
    LIMIT p_limit;
$$;
