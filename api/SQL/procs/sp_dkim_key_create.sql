CREATE OR REPLACE FUNCTION sp_dkim_key_create(p_domain_id uuid, p_selector text, p_algorithm text, p_private_key text, p_public_txt text, p_status text DEFAULT 'active')
RETURNS uuid LANGUAGE plpgsql AS $$
DECLARE v_id uuid;
BEGIN
    IF p_selector = '' OR p_private_key = '' OR p_public_txt = '' OR p_algorithm NOT IN ('rsa-2048', 'ed25519') OR p_status NOT IN ('active', 'inactive', 'revoked') THEN
        RAISE EXCEPTION 'MD_INVALID_DKIM_KEY';
    END IF;
    IF NOT EXISTS (SELECT 1 FROM domains WHERE id = p_domain_id) THEN RAISE EXCEPTION 'MD_DOMAIN_NOT_FOUND: %', p_domain_id; END IF;
    IF p_status = 'active' THEN
        UPDATE domain_dkim_keys SET is_active = false, status = 'inactive', rotated_at = now()
        WHERE domain_id = p_domain_id AND selector = p_selector AND is_active;
    END IF;
    INSERT INTO domain_dkim_keys (domain_id, selector, algorithm, private_key, public_txt, is_active, status)
    VALUES (p_domain_id, p_selector, p_algorithm, p_private_key, p_public_txt, p_status = 'active', p_status)
    RETURNING id INTO v_id;
    RETURN v_id;
END; $$;
