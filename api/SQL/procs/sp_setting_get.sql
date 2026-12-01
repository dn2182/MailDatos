-- Server-wide key/value settings (runtime-editable config, e.g. the Resend
-- API key). Returns NULL when the key has never been set.
CREATE OR REPLACE FUNCTION sp_setting_get(p_key text)
RETURNS text
LANGUAGE sql STABLE AS $$
    SELECT value FROM settings WHERE key = p_key;
$$;
