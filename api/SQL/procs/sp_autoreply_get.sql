CREATE OR REPLACE FUNCTION sp_autoreply_get(p_mailbox_id uuid)
RETURNS TABLE (
    enabled boolean,
    subject text,
    body text,
    starts_at timestamptz,
    ends_at timestamptz
)
LANGUAGE sql STABLE AS $$
    SELECT a.enabled, a.subject, a.body, a.starts_at, a.ends_at
    FROM autoreplies a
    WHERE a.mailbox_id = p_mailbox_id;
$$;
