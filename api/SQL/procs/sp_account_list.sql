-- admin_domain_id/name: NULL for super admins and non-admins; set for domain
-- admins (scoped to that one domain).
DROP FUNCTION IF EXISTS sp_account_list(uuid);
DROP FUNCTION IF EXISTS sp_account_list(uuid, boolean);
CREATE OR REPLACE FUNCTION sp_account_list(p_domain_id uuid DEFAULT NULL, p_admins_only boolean DEFAULT false)
RETURNS TABLE (
    id uuid,
    email citext,
    domain_id uuid,
    domain_name citext,
    local_part citext,
    display_name text,
    quota_gb numeric,
    used_gb numeric,
    forward_to citext,
    forward_keep_copy boolean,
    daily_send_limit integer,
    daily_receive_limit integer,
    max_message_mb integer,
    sent_today integer,
    received_today integer,
    last_login_at timestamptz,
    is_active boolean,
    is_admin boolean,
    admin_domain_id uuid,
    admin_domain_name citext,
    created_at timestamptz
)
LANGUAGE sql STABLE AS $$
    SELECT m.id, m.email, m.domain_id, d.name, m.local_part, m.display_name,
           round(m.quota_bytes / 1073741824.0, 3),
           round(m.used_bytes / 1073741824.0, 3),
           m.forward_to, m.forward_keep_copy,
           m.daily_send_limit, m.daily_receive_limit, m.max_message_mb,
           COALESCE(s.sent_count, 0), COALESCE(s.received_count, 0),
           m.last_login_at, m.is_active, m.is_admin, m.admin_domain_id, ad.name, m.created_at
    FROM accounts m
    LEFT JOIN domains d ON d.id = m.domain_id
    LEFT JOIN domains ad ON ad.id = m.admin_domain_id
    LEFT JOIN mailbox_stats s ON s.mailbox_id = m.id AND s.day = current_date
    WHERE (p_domain_id IS NULL OR m.domain_id = p_domain_id)
      AND (NOT p_admins_only OR m.is_admin)
    ORDER BY d.name NULLS FIRST, m.local_part NULLS FIRST, m.email;
$$;
