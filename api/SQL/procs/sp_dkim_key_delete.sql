CREATE OR REPLACE FUNCTION sp_dkim_key_delete(p_id uuid)
RETURNS void LANGUAGE plpgsql AS $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM domain_dkim_keys WHERE id = p_id) THEN RAISE EXCEPTION 'MD_DKIM_KEY_NOT_FOUND: %', p_id; END IF;
    DELETE FROM domain_dkim_keys WHERE id = p_id;
END; $$;
