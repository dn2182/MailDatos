-- Permanently removes \Deleted messages and reclaims quota. Returns expunged UIDs.
CREATE OR REPLACE FUNCTION sp_folder_expunge(p_folder_id uuid)
RETURNS SETOF bigint
LANGUAGE plpgsql AS $$
DECLARE
    v_mailbox_id uuid;
    v_freed bigint;
BEGIN
    SELECT mailbox_id INTO v_mailbox_id FROM folders WHERE id = p_folder_id;

    RETURN QUERY
    WITH gone AS (
        DELETE FROM messages
        WHERE folder_id = p_folder_id AND flag_deleted
        RETURNING uid, size_bytes
    ),
    acc AS (
        SELECT COALESCE(sum(size_bytes), 0) AS freed FROM gone
    ),
    upd AS (
        UPDATE accounts
        SET used_bytes = greatest(0, used_bytes - (SELECT freed FROM acc)),
            updated_at = now()
        WHERE id = v_mailbox_id
    )
    SELECT uid FROM gone ORDER BY uid;
END;
$$;
