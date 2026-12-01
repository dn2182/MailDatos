CREATE OR REPLACE FUNCTION sp_group_get(p_id uuid)
RETURNS TABLE (
    id uuid,
    domain_id uuid,
    domain_name citext,
    local_part citext,
    display_name text,
    is_active boolean,
    created_at timestamptz,
    updated_at timestamptz,
    members jsonb
)
LANGUAGE sql STABLE AS $$
    SELECT g.id, g.domain_id, d.name, g.local_part, g.display_name, g.is_active,
           g.created_at, g.updated_at,
           COALESCE((
               SELECT jsonb_agg(jsonb_build_object(
                   'mailbox_id', m.id,
                   'local_part', m.local_part,
                   'display_name', m.display_name,
                   'is_active', m.is_active,
                   'forward_to', m.forward_to,
                   'forward_keep_copy', m.forward_keep_copy,
                   'added_at', gm.added_at
               ) ORDER BY m.local_part)
               FROM mail_group_members gm
               JOIN accounts m ON m.id = gm.mailbox_id
               WHERE gm.group_id = g.id
           ), '[]'::jsonb)
    FROM mail_groups g
    JOIN domains d ON d.id = g.domain_id
    WHERE g.id = p_id;
$$;
