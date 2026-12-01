-- NULL flag parameters are left unchanged.
CREATE OR REPLACE FUNCTION sp_message_set_flags(
    p_folder_id uuid,
    p_uid bigint,
    p_seen boolean DEFAULT NULL,
    p_answered boolean DEFAULT NULL,
    p_flagged boolean DEFAULT NULL,
    p_deleted boolean DEFAULT NULL,
    p_draft boolean DEFAULT NULL,
    p_keywords text[] DEFAULT NULL
) RETURNS void
LANGUAGE sql AS $$
    UPDATE messages
    SET flag_seen     = COALESCE(p_seen, flag_seen),
        flag_answered = COALESCE(p_answered, flag_answered),
        flag_flagged  = COALESCE(p_flagged, flag_flagged),
        flag_deleted  = COALESCE(p_deleted, flag_deleted),
        flag_draft    = COALESCE(p_draft, flag_draft),
        keywords      = COALESCE(p_keywords, keywords)
    WHERE folder_id = p_folder_id AND uid = p_uid;
$$;
