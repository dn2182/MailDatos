-- Records and claims an incoming event for processing. Any unprocessed event
-- can be reclaimed by a provider retry; only completed duplicates return NULL.
CREATE OR REPLACE FUNCTION sp_webhook_record(
    p_event_id text,
    p_event_type text,
    p_payload jsonb,
    p_provider text DEFAULT 'resend'
) RETURNS uuid
LANGUAGE sql AS $$
    INSERT INTO webhook_events (
        provider, event_id, event_type, payload, attempts, processing_started_at
    )
    VALUES (p_provider, p_event_id, p_event_type, p_payload, 1, now())
    ON CONFLICT (provider, event_id) DO UPDATE
    SET attempts = webhook_events.attempts + 1,
        processing_started_at = now(),
        error = NULL
    WHERE NOT webhook_events.processed
    RETURNING id;
$$;
