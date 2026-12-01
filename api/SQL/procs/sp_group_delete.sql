CREATE OR REPLACE FUNCTION sp_group_delete(p_id uuid)
RETURNS void
LANGUAGE sql AS $$
    DELETE FROM mail_groups WHERE id = p_id;
$$;
