CREATE OR REPLACE FUNCTION sp_setting_set_detail(p_key text, p_value text, p_category text, p_description text, p_is_secret boolean)
RETURNS void LANGUAGE plpgsql AS $$
BEGIN
    IF p_key = '' OR p_category = '' THEN RAISE EXCEPTION 'MD_INVALID_SETTING'; END IF;
    INSERT INTO settings (key, value, category, description, is_secret)
    VALUES (p_key, p_value, p_category, p_description, p_is_secret)
    ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, category = EXCLUDED.category,
        description = EXCLUDED.description, is_secret = EXCLUDED.is_secret, updated_at = now();
END; $$;
