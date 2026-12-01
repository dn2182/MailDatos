-- Runtime-only secret reader. Administrative endpoints must use sp_resend_key_get/list.
CREATE OR REPLACE FUNCTION sp_resend_key_get_active(p_domain_id uuid DEFAULT NULL)
RETURNS TABLE (id uuid, label text, key_value text, domain_id uuid, created_at timestamptz)
LANGUAGE sql STABLE AS $$
    SELECT k.id, k.label, k.key_value, k.domain_id, k.created_at
    FROM resend_api_keys k
    WHERE k.status = 'active' AND (k.domain_id = p_domain_id OR k.domain_id IS NULL)
    ORDER BY (k.domain_id IS NOT NULL) DESC, k.created_at DESC LIMIT 1;
$$;
