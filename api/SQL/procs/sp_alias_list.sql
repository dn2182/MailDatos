DROP FUNCTION IF EXISTS sp_alias_list(uuid);
CREATE OR REPLACE FUNCTION sp_alias_list(p_domain_id uuid DEFAULT NULL, p_mailbox_id uuid DEFAULT NULL)
RETURNS TABLE (
    id uuid,
    domain_id uuid,
    domain_name citext,
    local_part citext,
    target_mailbox_id uuid,
    target_mailbox citext,
    target_external citext,
    is_active boolean
)
LANGUAGE sql STABLE AS $$
    SELECT a.id, a.domain_id, d.name, a.local_part,
           a.target_mailbox_id,
           (m.local_part::text || '@' || md.name::text)::citext,
           a.target_external, a.is_active
    FROM aliases a
    JOIN domains d ON d.id = a.domain_id
    LEFT JOIN accounts m ON m.id = a.target_mailbox_id
    LEFT JOIN domains md ON md.id = m.domain_id
    WHERE (p_domain_id IS NULL OR a.domain_id = p_domain_id)
      AND (p_mailbox_id IS NULL OR a.target_mailbox_id = p_mailbox_id)
    ORDER BY d.name, a.local_part;
$$;
