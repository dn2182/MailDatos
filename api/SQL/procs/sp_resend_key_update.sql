-- p_key_value NULL leaves the stored key unchanged (the panel's edit form
-- never receives key_value back from sp_resend_key_get/list to resend it, so
-- a label/domain/status-only edit must be able to omit it). Empty string is
-- still rejected, matching sp_resend_key_create's validation.
CREATE OR REPLACE FUNCTION sp_resend_key_update(p_id uuid, p_label text, p_key_value text, p_domain_id uuid, p_status text)
RETURNS void LANGUAGE plpgsql AS $$
BEGIN
    IF p_label = '' OR p_key_value = '' OR p_status NOT IN ('active', 'disabled', 'revoked') THEN RAISE EXCEPTION 'MD_INVALID_RESEND_KEY'; END IF;
    IF NOT EXISTS (SELECT 1 FROM resend_api_keys WHERE id = p_id) THEN RAISE EXCEPTION 'MD_RESEND_KEY_NOT_FOUND: %', p_id; END IF;
    IF p_domain_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM domains WHERE id = p_domain_id) THEN RAISE EXCEPTION 'MD_DOMAIN_NOT_FOUND: %', p_domain_id; END IF;
    UPDATE resend_api_keys SET
        label = p_label,
        key_value = COALESCE(p_key_value, key_value),
        domain_id = p_domain_id,
        status = p_status,
        updated_at = now(),
        revoked_at = CASE WHEN p_status = 'revoked' THEN COALESCE(revoked_at, now()) ELSE NULL END
    WHERE id = p_id;
END; $$;
