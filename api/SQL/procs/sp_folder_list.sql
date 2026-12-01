CREATE OR REPLACE FUNCTION sp_folder_list(p_mailbox_id uuid)
RETURNS TABLE (
    id uuid,
    name text,
    special_use text,
    uidvalidity bigint,
    uidnext bigint,
    total_count bigint,
    unseen_count bigint
)
LANGUAGE sql STABLE AS $$
    SELECT f.id, f.name, f.special_use, f.uidvalidity, f.uidnext,
           count(m.id),
           count(m.id) FILTER (WHERE NOT m.flag_seen)
    FROM folders f
    LEFT JOIN messages m ON m.folder_id = f.id AND NOT m.flag_deleted
    WHERE f.mailbox_id = p_mailbox_id
    GROUP BY f.id
    ORDER BY f.name;
$$;
