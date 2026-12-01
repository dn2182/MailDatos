-- Returns the fields needed by domain-admin authorization checks. Domain
-- administrators manage regular mailboxes in their own domain; administrator
-- accounts remain super-admin-only even when they also own a mailbox there.
CREATE OR REPLACE FUNCTION sp_account_access_info(p_id uuid)
RETURNS TABLE (domain_id uuid, is_admin boolean)
LANGUAGE plpgsql STABLE AS $$
BEGIN
    RETURN QUERY
    SELECT a.domain_id, a.is_admin
    FROM accounts a
    WHERE a.id = p_id;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'MD_MAILBOX_NOT_FOUND: %', p_id;
    END IF;
END;
$$;
