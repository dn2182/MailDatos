-- Moves a message to another folder, assigning it a fresh UID there.
CREATE OR REPLACE FUNCTION sp_message_move(
    p_src_folder_id uuid,
    p_uid bigint,
    p_dst_folder_id uuid
) RETURNS bigint
LANGUAGE plpgsql AS $$
DECLARE
    v_new_uid bigint;
BEGIN
    UPDATE folders SET uidnext = uidnext + 1
    WHERE id = p_dst_folder_id
    RETURNING uidnext - 1 INTO v_new_uid;

    IF v_new_uid IS NULL THEN
        RAISE EXCEPTION 'MD_FOLDER_NOT_FOUND: %', p_dst_folder_id;
    END IF;

    UPDATE messages
    SET folder_id = p_dst_folder_id, uid = v_new_uid
    WHERE folder_id = p_src_folder_id AND uid = p_uid;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'MD_MESSAGE_NOT_FOUND: folder % uid %', p_src_folder_id, p_uid;
    END IF;

    RETURN v_new_uid;
END;
$$;
