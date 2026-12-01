CREATE OR REPLACE FUNCTION sp_account_update(p_id uuid, p_display_name text)
RETURNS void
LANGUAGE sql AS $$
    UPDATE accounts
    SET display_name = p_display_name,
        updated_at = now()
    WHERE id = p_id;
$$;
