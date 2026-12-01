-- p_domain_id NULL lists every domain's keys (the flat /api/dkim-keys
-- resource with no filter); restricting a domain admin to their own domain
-- happens in Go — this SP has no session/scope visibility.
CREATE OR REPLACE FUNCTION sp_dkim_key_list(p_domain_id uuid DEFAULT NULL)
RETURNS TABLE (id uuid, domain_id uuid, selector text, algorithm text, public_txt text, is_active boolean, status text, created_at timestamptz, rotated_at timestamptz)
LANGUAGE sql STABLE AS $$
    SELECT k.id, k.domain_id, k.selector, k.algorithm, k.public_txt, k.is_active, k.status, k.created_at, k.rotated_at
    FROM domain_dkim_keys k
    WHERE p_domain_id IS NULL OR k.domain_id = p_domain_id
    ORDER BY k.domain_id, k.created_at DESC;
$$;
