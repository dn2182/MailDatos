-- Called on inbound delivery. Returns the reply to send, or no rows if none is due
-- (disabled, outside window, or this sender already got one within the cooldown).
-- Marks the sender as replied-to when it does return a row.
CREATE OR REPLACE FUNCTION sp_autoreply_check_and_mark(
    p_mailbox_id uuid,
    p_sender citext,
    p_cooldown interval DEFAULT '7 days'
) RETURNS TABLE (subject text, body text)
LANGUAGE plpgsql AS $$
DECLARE
    v_ar autoreplies%ROWTYPE;
BEGIN
    SELECT * INTO v_ar
    FROM autoreplies a
    WHERE a.mailbox_id = p_mailbox_id AND a.enabled
      AND (a.starts_at IS NULL OR a.starts_at <= now())
      AND (a.ends_at IS NULL OR a.ends_at >= now());

    IF NOT FOUND THEN
        RETURN;
    END IF;

    IF EXISTS (
        SELECT 1 FROM autoreply_log l
        WHERE l.mailbox_id = p_mailbox_id AND l.sender = p_sender
          AND l.sent_at > now() - p_cooldown
    ) THEN
        RETURN;
    END IF;

    INSERT INTO autoreply_log (mailbox_id, sender, sent_at)
    VALUES (p_mailbox_id, p_sender, now())
    ON CONFLICT (mailbox_id, sender) DO UPDATE SET sent_at = now();

    RETURN QUERY SELECT v_ar.subject, v_ar.body;
END;
$$;
