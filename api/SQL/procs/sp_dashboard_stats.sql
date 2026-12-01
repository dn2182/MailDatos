DROP FUNCTION IF EXISTS sp_dashboard_stats();
CREATE OR REPLACE FUNCTION sp_dashboard_stats()
RETURNS TABLE (
    domains_total bigint,
    domains_verified bigint,
    mailboxes_total bigint,
    storage_used_gb numeric,
    sent_today bigint,
    received_today bigint,
    outbound_queued bigint,
    outbound_failed bigint,
    inbound_last_24h bigint,
    webhook_errors_last_24h bigint
)
LANGUAGE sql STABLE AS $$
    SELECT
        (SELECT count(*) FROM domains WHERE is_active),
        (SELECT count(*) FROM domains WHERE is_active AND outbound_status = 'verified'),
        (SELECT count(*) FROM accounts WHERE domain_id IS NOT NULL AND is_active),
        (SELECT round(COALESCE(sum(used_bytes), 0) / 1073741824.0, 3) FROM accounts),
        (SELECT COALESCE(sum(sent_count), 0)::bigint FROM mailbox_stats WHERE day = current_date),
        (SELECT COALESCE(sum(received_count), 0)::bigint FROM mailbox_stats WHERE day = current_date),
        (SELECT count(*) FROM outbound_messages WHERE status = 'queued'),
        (SELECT count(*) FROM outbound_messages WHERE status = 'failed'),
        (SELECT count(*) FROM webhook_events
         WHERE event_type = 'email.received' AND received_at > now() - interval '24 hours'),
        (SELECT count(*) FROM webhook_events
         WHERE error IS NOT NULL AND received_at > now() - interval '24 hours');
$$;
