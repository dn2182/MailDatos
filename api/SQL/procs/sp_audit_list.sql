CREATE OR REPLACE FUNCTION sp_audit_list(
    p_entity text DEFAULT NULL,
    p_limit integer DEFAULT 100
) RETURNS TABLE (
    id bigint,
    account_id uuid,
    account_email text,
    action text,
    entity text,
    entity_id text,
    details jsonb,
    created_at timestamptz
)
LANGUAGE sql STABLE AS $$
    SELECT a.id, a.account_id, u.email, a.action, a.entity, a.entity_id, a.details, a.created_at
    FROM audit_log a
    LEFT JOIN accounts u ON u.id = a.account_id
    WHERE p_entity IS NULL OR a.entity = p_entity
    ORDER BY a.created_at DESC
    LIMIT p_limit;
$$;
