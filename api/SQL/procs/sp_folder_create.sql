CREATE OR REPLACE FUNCTION sp_folder_create(p_mailbox_id uuid, p_name text)
RETURNS uuid
LANGUAGE sql AS $$
    INSERT INTO folders (mailbox_id, name) VALUES (p_mailbox_id, p_name)
    RETURNING id;
$$;
