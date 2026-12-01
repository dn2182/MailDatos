CREATE OR REPLACE FUNCTION sp_domain_set_resend(p_id uuid, p_resend_domain_id text)
RETURNS void
LANGUAGE sql AS $$
    UPDATE domains
    SET resend_domain_id = p_resend_domain_id, updated_at = now()
    WHERE id = p_id;
$$;
