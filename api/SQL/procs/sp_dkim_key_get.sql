CREATE OR REPLACE FUNCTION sp_dkim_key_get(p_id uuid)
RETURNS TABLE (id uuid, domain_id uuid, selector text, algorithm text, public_txt text, is_active boolean, status text, created_at timestamptz, rotated_at timestamptz)
LANGUAGE sql STABLE AS $$
    SELECT k.id, k.domain_id, k.selector, k.algorithm, k.public_txt, k.is_active, k.status, k.created_at, k.rotated_at
    FROM domain_dkim_keys k WHERE k.id = p_id;
$$;
