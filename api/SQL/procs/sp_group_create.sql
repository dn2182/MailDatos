-- One address = one entity: rejects alias domains, and rejects a
-- (domain, local_part) already claimed by an active mailbox or alias.
CREATE OR REPLACE FUNCTION sp_group_create(
    p_domain_id uuid,
    p_local_part citext,
    p_display_name text DEFAULT ''
) RETURNS uuid
LANGUAGE plpgsql AS $$
DECLARE
    v_id uuid;
BEGIN
    IF EXISTS (SELECT 1 FROM domains WHERE id = p_domain_id AND alias_of IS NOT NULL) THEN
        RAISE EXCEPTION 'MD_DOMAIN_IS_ALIAS: domain % is an alias domain', p_domain_id;
    END IF;

    IF EXISTS (
        SELECT 1 FROM accounts
        WHERE domain_id = p_domain_id AND local_part = p_local_part AND is_active
    ) THEN
        RAISE EXCEPTION 'MD_ADDRESS_CONFLICT: % already used by a mailbox', p_local_part;
    END IF;

    IF EXISTS (
        SELECT 1 FROM aliases
        WHERE domain_id = p_domain_id AND local_part = p_local_part AND is_active
    ) THEN
        RAISE EXCEPTION 'MD_ADDRESS_CONFLICT: % already used by an alias', p_local_part;
    END IF;

    INSERT INTO mail_groups (domain_id, local_part, display_name)
    VALUES (p_domain_id, p_local_part, p_display_name)
    RETURNING id INTO v_id;

    RETURN v_id;
END;
$$;
