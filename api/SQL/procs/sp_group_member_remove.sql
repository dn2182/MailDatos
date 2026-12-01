CREATE OR REPLACE FUNCTION sp_group_member_remove(p_group_id uuid, p_mailbox_id uuid)
RETURNS void
LANGUAGE sql AS $$
    DELETE FROM mail_group_members WHERE group_id = p_group_id AND mailbox_id = p_mailbox_id;
$$;
