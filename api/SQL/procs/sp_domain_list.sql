DROP FUNCTION IF EXISTS sp_domain_list();
CREATE OR REPLACE FUNCTION sp_domain_list()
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
    is_active boolean,
    mailbox_count bigint,
    created_at timestamptz
)
LANGUAGE sql STABLE AS $$
    SELECT d.id, d.name, d.alias_of, t.name, d.transport,
           d.resend_domain_id, d.outbound_status, d.inbound_status,
           d.dns_ok, d.dns_last_checked_at, d.is_active,
           (SELECT count(*) FROM accounts m WHERE m.domain_id = d.id),
           d.created_at
    FROM domains d
    LEFT JOIN domains t ON t.id = d.alias_of
    ORDER BY d.name;
$$;
