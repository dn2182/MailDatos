CREATE OR REPLACE FUNCTION sp_domain_deactivate(p_id uuid)
RETURNS void
LANGUAGE sql AS $$
    UPDATE domains SET is_active = false, updated_at = now() WHERE id = p_id;
$$;
