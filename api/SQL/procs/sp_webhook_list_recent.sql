CREATE OR REPLACE FUNCTION sp_webhook_list_recent(p_limit integer DEFAULT 100)
RETURNS TABLE (
    id uuid,
    event_id text,
    event_type text,
    processed boolean,
    error text,
    received_at timestamptz
)
LANGUAGE sql STABLE AS $$
    SELECT w.id, w.event_id, w.event_type, w.processed, w.error, w.received_at
    FROM webhook_events w
    ORDER BY w.received_at DESC
    LIMIT p_limit;
$$;
