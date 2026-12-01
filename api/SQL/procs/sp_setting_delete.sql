-- Removing a setting reverts callers to their .env fallback.
CREATE OR REPLACE FUNCTION sp_setting_delete(p_key text)
RETURNS void
LANGUAGE sql AS $$
    DELETE FROM settings WHERE key = p_key;
$$;
