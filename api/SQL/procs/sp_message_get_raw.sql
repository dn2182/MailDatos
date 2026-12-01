CREATE OR REPLACE FUNCTION sp_message_get_raw(p_folder_id uuid, p_uid bigint)
RETURNS bytea
LANGUAGE sql STABLE AS $$
    SELECT b.raw
    FROM messages m
    JOIN message_bodies b ON b.message_id = m.id
    WHERE m.folder_id = p_folder_id AND m.uid = p_uid;
$$;
