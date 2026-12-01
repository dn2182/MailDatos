CREATE OR REPLACE FUNCTION sp_group_update(
    p_id uuid,
    p_display_name text DEFAULT NULL,
    p_is_active boolean DEFAULT NULL
) RETURNS void
LANGUAGE sql AS $$
    UPDATE mail_groups
    SET display_name = COALESCE(p_display_name, display_name),
        is_active = COALESCE(p_is_active, is_active),
        updated_at = now()
    WHERE id = p_id;
$$;
