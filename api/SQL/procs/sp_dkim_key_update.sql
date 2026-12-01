CREATE OR REPLACE FUNCTION sp_dkim_key_update(p_id uuid, p_selector text, p_algorithm text, p_private_key text, p_public_txt text, p_status text)
RETURNS void LANGUAGE plpgsql AS $$
DECLARE v_domain_id uuid;
BEGIN
    SELECT domain_id INTO v_domain_id FROM domain_dkim_keys WHERE id = p_id;
    IF v_domain_id IS NULL THEN RAISE EXCEPTION 'MD_DKIM_KEY_NOT_FOUND: %', p_id; END IF;
    IF p_selector = '' OR p_private_key = '' OR p_public_txt = '' OR p_algorithm NOT IN ('rsa-2048', 'ed25519') OR p_status NOT IN ('active', 'inactive', 'revoked') THEN RAISE EXCEPTION 'MD_INVALID_DKIM_KEY'; END IF;
    IF p_status = 'active' THEN UPDATE domain_dkim_keys SET is_active = false, status = 'inactive', rotated_at = now() WHERE domain_id = v_domain_id AND selector = p_selector AND id <> p_id AND is_active; END IF;
    UPDATE domain_dkim_keys SET selector = p_selector, algorithm = p_algorithm, private_key = p_private_key, public_txt = p_public_txt, status = p_status, is_active = (p_status = 'active'), rotated_at = CASE WHEN p_status = 'active' THEN now() ELSE rotated_at END WHERE id = p_id;
END; $$;
