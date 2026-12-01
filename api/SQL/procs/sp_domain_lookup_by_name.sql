CREATE OR REPLACE FUNCTION sp_domain_lookup_by_name(p_name citext)
RETURNS TABLE (
    id uuid,
    alias_of uuid,
    is_active boolean,
    inbound_status text
)
LANGUAGE sql STABLE AS $$
    SELECT d.id, d.alias_of, d.is_active, d.inbound_status
    FROM domains d
    WHERE d.name = p_name;
$$;
