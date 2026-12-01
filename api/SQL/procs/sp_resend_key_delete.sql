CREATE OR REPLACE FUNCTION sp_resend_key_delete(p_id uuid)
RETURNS void LANGUAGE plpgsql AS $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM resend_api_keys WHERE id = p_id) THEN RAISE EXCEPTION 'MD_RESEND_KEY_NOT_FOUND: %', p_id; END IF;
    DELETE FROM resend_api_keys WHERE id = p_id;
END; $$;
