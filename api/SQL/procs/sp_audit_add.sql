CREATE OR REPLACE FUNCTION sp_audit_add(
    p_account_id uuid,
    p_action text,
    p_entity text,
    p_entity_id text,
    p_details jsonb DEFAULT '{}'
) RETURNS void
LANGUAGE sql AS $$
    INSERT INTO audit_log (account_id, action, entity, entity_id, details)
    VALUES (p_account_id, p_action, p_entity, p_entity_id, p_details);
$$;
