CREATE OR REPLACE FUNCTION sp_account_set_forward(
    p_id uuid,
    p_forward_to citext,
    p_keep_copy boolean DEFAULT true
) RETURNS void
LANGUAGE sql AS $$
    UPDATE accounts
    SET forward_to = NULLIF(p_forward_to, ''), forward_keep_copy = p_keep_copy,
        updated_at = now()
    WHERE id = p_id;
$$;
