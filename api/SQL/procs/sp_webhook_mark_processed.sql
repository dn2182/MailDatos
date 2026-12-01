CREATE OR REPLACE FUNCTION sp_webhook_mark_processed(p_id uuid, p_error text DEFAULT NULL)
RETURNS void
LANGUAGE sql AS $$
    UPDATE webhook_events
    SET processed = (p_error IS NULL), error = p_error, processed_at = now(),
        processing_started_at = NULL
    WHERE id = p_id;
$$;
