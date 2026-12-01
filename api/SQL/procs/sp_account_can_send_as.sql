-- True when the mailbox may use local@domain as its From address:
-- its own address (including via domain alias) or an exact alias pointing at it.
-- Groups grant nothing in v1.
CREATE OR REPLACE FUNCTION sp_account_can_send_as(
    p_mailbox_id uuid,
    p_local_part citext,
    p_domain citext
) RETURNS boolean
LANGUAGE sql STABLE AS $$
    SELECT EXISTS (
        SELECT 1
        FROM accounts m
        JOIN domains d ON d.id = m.domain_id
        WHERE m.id = p_mailbox_id AND m.local_part = p_local_part
          AND (d.name = p_domain OR EXISTS (
                SELECT 1 FROM domains da
                WHERE da.name = p_domain
                  AND da.alias_of = d.id AND da.is_active))
        UNION ALL
        SELECT 1
        FROM aliases a
        JOIN domains ad ON ad.id = a.domain_id
        WHERE a.target_mailbox_id = p_mailbox_id AND a.is_active
          AND a.local_part = p_local_part AND a.local_part <> '*'
          AND (ad.name = p_domain OR EXISTS (
                SELECT 1 FROM domains da
                WHERE da.name = p_domain
                  AND da.alias_of = ad.id AND da.is_active))
    );
$$;
