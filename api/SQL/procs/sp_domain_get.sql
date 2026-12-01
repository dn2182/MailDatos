DROP FUNCTION IF EXISTS sp_domain_get(uuid);
CREATE OR REPLACE FUNCTION sp_domain_get(p_id uuid)
RETURNS TABLE (
    id uuid,
    name citext,
    alias_of uuid,
    alias_of_name citext,
    transport text,
    resend_domain_id text,
    outbound_status text,
    inbound_status text,
    dns_ok boolean,
    dns_last_checked_at timestamptz,
    dns_results jsonb,
    is_active boolean,
    created_at timestamptz,
    updated_at timestamptz
)
LANGUAGE sql STABLE AS $$
    SELECT d.id, d.name, d.alias_of, t.name, d.transport,
           d.resend_domain_id, d.outbound_status, d.inbound_status,
           d.dns_ok, d.dns_last_checked_at, d.dns_results,
           d.is_active, d.created_at, d.updated_at
    FROM domains d
    LEFT JOIN domains t ON t.id = d.alias_of
    WHERE d.id = p_id;
$$;
