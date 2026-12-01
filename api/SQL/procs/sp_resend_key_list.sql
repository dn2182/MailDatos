CREATE OR REPLACE FUNCTION sp_resend_key_list(p_domain_id uuid DEFAULT NULL)
RETURNS TABLE (id uuid, label text, domain_id uuid, status text, created_at timestamptz, updated_at timestamptz, revoked_at timestamptz)
LANGUAGE sql STABLE AS $$
    SELECT k.id, k.label, k.domain_id, k.status, k.created_at, k.updated_at, k.revoked_at
    FROM resend_api_keys k
    WHERE p_domain_id IS NULL OR k.domain_id = p_domain_id
    ORDER BY k.created_at DESC;
$$;
