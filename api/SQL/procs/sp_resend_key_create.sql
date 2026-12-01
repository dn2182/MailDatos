CREATE OR REPLACE FUNCTION sp_resend_key_create(p_label text, p_key_value text, p_domain_id uuid DEFAULT NULL, p_status text DEFAULT 'active')
RETURNS uuid LANGUAGE plpgsql AS $$
DECLARE v_id uuid;
BEGIN
    IF p_label = '' OR p_key_value = '' OR p_status NOT IN ('active', 'disabled', 'revoked') THEN RAISE EXCEPTION 'MD_INVALID_RESEND_KEY'; END IF;
    IF p_domain_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM domains WHERE id = p_domain_id) THEN RAISE EXCEPTION 'MD_DOMAIN_NOT_FOUND: %', p_domain_id; END IF;
    INSERT INTO resend_api_keys (label, key_value, domain_id, status, revoked_at)
    VALUES (p_label, p_key_value, p_domain_id, p_status, CASE WHEN p_status = 'revoked' THEN now() END)
    RETURNING id INTO v_id;
    RETURN v_id;
END; $$;
