CREATE OR REPLACE FUNCTION sp_autoreply_upsert(
    p_mailbox_id uuid,
    p_enabled boolean,
    p_subject text,
    p_body text,
    p_starts_at timestamptz DEFAULT NULL,
    p_ends_at timestamptz DEFAULT NULL
) RETURNS void
LANGUAGE sql AS $$
    INSERT INTO autoreplies (mailbox_id, enabled, subject, body, starts_at, ends_at, updated_at)
    VALUES (p_mailbox_id, p_enabled, p_subject, p_body, p_starts_at, p_ends_at, now())
    ON CONFLICT (mailbox_id) DO UPDATE
    SET enabled = EXCLUDED.enabled, subject = EXCLUDED.subject, body = EXCLUDED.body,
        starts_at = EXCLUDED.starts_at, ends_at = EXCLUDED.ends_at, updated_at = now();
$$;
