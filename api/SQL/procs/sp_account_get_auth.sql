-- Auth lookup by full address; hash verification happens in Go (Argon2id).
CREATE OR REPLACE FUNCTION sp_account_get_auth(p_local_part citext, p_domain citext)
RETURNS TABLE (
    id uuid,
    password_hash text,
    is_active boolean,
    domain_active boolean
)
LANGUAGE sql STABLE AS $$
    SELECT m.id, m.password_hash, m.is_active, d.is_active
    FROM accounts m
    JOIN domains d ON d.id = m.domain_id
    WHERE d.name = p_domain AND m.local_part = p_local_part;
$$;
