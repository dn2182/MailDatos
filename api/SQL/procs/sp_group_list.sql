CREATE OR REPLACE FUNCTION sp_group_list(p_domain_id uuid DEFAULT NULL)
RETURNS TABLE (
    id uuid,
    domain_id uuid,
    domain_name citext,
    local_part citext,
    display_name text,
    is_active boolean,
    member_count bigint,
    created_at timestamptz
)
LANGUAGE sql STABLE AS $$
    SELECT g.id, g.domain_id, d.name, g.local_part, g.display_name, g.is_active,
           (SELECT count(*) FROM mail_group_members gm WHERE gm.group_id = g.id),
           g.created_at
    FROM mail_groups g
    JOIN domains d ON d.id = g.domain_id
    WHERE p_domain_id IS NULL OR g.domain_id = p_domain_id
    ORDER BY d.name, g.local_part;
$$;
