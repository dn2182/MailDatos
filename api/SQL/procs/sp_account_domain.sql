-- The domain an account's mailbox lives on (NULL for dormant panel-only
-- accounts). Backs the API's domain-admin ownership checks on per-mailbox
-- endpoints.
CREATE OR REPLACE FUNCTION sp_account_domain(p_id uuid)
RETURNS uuid
LANGUAGE plpgsql STABLE AS $$
DECLARE
    v_domain uuid;
BEGIN
    SELECT domain_id INTO v_domain FROM accounts WHERE id = p_id;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'MD_MAILBOX_NOT_FOUND: %', p_id;
    END IF;
    RETURN v_domain;
END;
$$;
