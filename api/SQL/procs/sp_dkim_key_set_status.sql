-- Status-only edit for the panel: activating a key deactivates any other
-- active key on the same selector, mirroring sp_dkim_key_create/_update.
-- Key material is never touched here (the panel never has it to resend —
-- sp_dkim_key_get/list withhold private_key); use sp_dkim_key_rotate to
-- replace material.
CREATE OR REPLACE FUNCTION sp_dkim_key_set_status(p_id uuid, p_status text)
RETURNS void LANGUAGE plpgsql AS $$
DECLARE v_domain_id uuid; v_selector text;
BEGIN
    SELECT domain_id, selector INTO v_domain_id, v_selector FROM domain_dkim_keys WHERE id = p_id;
    IF v_domain_id IS NULL THEN RAISE EXCEPTION 'MD_DKIM_KEY_NOT_FOUND: %', p_id; END IF;
    IF p_status NOT IN ('active', 'inactive', 'revoked') THEN RAISE EXCEPTION 'MD_INVALID_DKIM_KEY'; END IF;
    IF p_status = 'active' THEN
        UPDATE domain_dkim_keys SET is_active = false, status = 'inactive', rotated_at = now()
        WHERE domain_id = v_domain_id AND selector = v_selector AND id <> p_id AND is_active;
    END IF;
    UPDATE domain_dkim_keys SET status = p_status, is_active = (p_status = 'active'),
        rotated_at = CASE WHEN p_status = 'active' THEN now() ELSE rotated_at END
    WHERE id = p_id;
END; $$;
