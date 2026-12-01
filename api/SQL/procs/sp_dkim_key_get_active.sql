-- The direct signer is the sole consumer allowed to read a DKIM private key.
CREATE OR REPLACE FUNCTION sp_dkim_key_get_active(p_domain_id uuid)
RETURNS TABLE (
    id uuid,
    domain_id uuid,
    selector text,
    algorithm text,
    private_key text,
    public_txt text,
    created_at timestamptz
)
LANGUAGE sql STABLE AS $$
    SELECT k.id, k.domain_id, k.selector, k.algorithm, k.private_key, k.public_txt, k.created_at
    FROM domain_dkim_keys k
    WHERE k.domain_id = p_domain_id AND k.is_active
    ORDER BY k.created_at DESC
    LIMIT 1;
$$;
