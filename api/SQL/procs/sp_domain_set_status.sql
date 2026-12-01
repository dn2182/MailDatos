CREATE OR REPLACE FUNCTION sp_domain_set_status(
    p_id uuid,
    p_outbound_status text,
    p_inbound_status text
) RETURNS void
LANGUAGE sql AS $$
    UPDATE domains
    SET outbound_status = COALESCE(p_outbound_status, outbound_status),
        inbound_status  = COALESCE(p_inbound_status, inbound_status),
        updated_at = now()
    WHERE id = p_id;
$$;
