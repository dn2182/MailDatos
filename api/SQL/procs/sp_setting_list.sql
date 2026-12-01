-- Administrative listing deliberately redacts secret values.
CREATE OR REPLACE FUNCTION sp_setting_list(p_category text DEFAULT NULL)
RETURNS TABLE (key text, value text, category text, description text, is_secret boolean, created_at timestamptz, updated_at timestamptz)
LANGUAGE sql STABLE AS $$
    SELECT s.key, CASE WHEN s.is_secret THEN NULL ELSE s.value END,
           s.category, s.description, s.is_secret, s.created_at, s.updated_at
    FROM settings s
    WHERE p_category IS NULL OR s.category = p_category
    ORDER BY s.category, s.key;
$$;
