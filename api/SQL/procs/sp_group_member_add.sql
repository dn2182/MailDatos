-- Idempotent: re-adding an existing member is a no-op.
CREATE OR REPLACE FUNCTION sp_group_member_add(p_group_id uuid, p_mailbox_id uuid)
RETURNS void
LANGUAGE plpgsql AS $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM mail_groups WHERE id = p_group_id) THEN
        RAISE EXCEPTION 'MD_GROUP_NOT_FOUND: %', p_group_id;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM accounts WHERE id = p_mailbox_id) THEN
        RAISE EXCEPTION 'MD_MAILBOX_NOT_FOUND: %', p_mailbox_id;
    END IF;

    INSERT INTO mail_group_members (group_id, mailbox_id)
    VALUES (p_group_id, p_mailbox_id)
    ON CONFLICT (group_id, mailbox_id) DO NOTHING;
END;
$$;
