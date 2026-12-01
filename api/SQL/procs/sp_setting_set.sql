CREATE OR REPLACE FUNCTION sp_setting_set(p_key text, p_value text)
RETURNS void
LANGUAGE sql AS $$
    INSERT INTO settings (key, value) VALUES (p_key, p_value)
    ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now();
$$;
