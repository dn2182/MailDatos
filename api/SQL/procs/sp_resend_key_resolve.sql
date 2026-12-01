-- Runtime-only secret reader for the send path. Resolves the active key for
-- the given sending domain, falling back to the active instance-wide default.
-- Returns zero rows when neither exists. Never exposed to admin endpoints.
CREATE OR REPLACE FUNCTION sp_resend_key_resolve(p_from_domain citext)
RETURNS TABLE (id uuid, key_value text, domain_id uuid)
LANGUAGE sql STABLE AS $$
    SELECT k.id, k.key_value, k.domain_id
    FROM resend_api_keys k
    LEFT JOIN domains d ON d.id = k.domain_id
    WHERE k.status = 'active'
      AND (d.name = p_from_domain OR k.domain_id IS NULL)
    ORDER BY (k.domain_id IS NOT NULL) DESC, k.created_at DESC
    LIMIT 1;
$$;
