-- Rotate a domain's (or the default's) Resend key: demote the current active
-- row for the same slot to 'disabled', then insert a new active row with the
-- new secret. Same label carries over. Returns the new row id.
CREATE OR REPLACE FUNCTION sp_resend_key_rotate(p_id uuid, p_new_key_value text)
RETURNS uuid LANGUAGE plpgsql AS $$
DECLARE v_label text; v_domain uuid; v_new uuid;
BEGIN
    IF COALESCE(p_new_key_value, '') = '' THEN RAISE EXCEPTION 'MD_INVALID_RESEND_KEY'; END IF;
    SELECT label, domain_id INTO v_label, v_domain FROM resend_api_keys WHERE id = p_id;
    IF NOT FOUND THEN RAISE EXCEPTION 'MD_RESEND_KEY_NOT_FOUND: %', p_id; END IF;
    UPDATE resend_api_keys
        SET status = 'disabled', updated_at = now()
        WHERE id = p_id;
    INSERT INTO resend_api_keys (label, key_value, domain_id, status)
        VALUES (v_label, p_new_key_value, v_domain, 'active')
        RETURNING id INTO v_new;
    RETURN v_new;
END; $$;
