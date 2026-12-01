-- One address = one entity: rejects a (domain, local_part) already claimed by
-- an active mailbox or group, and rejects alias domains as the alias's domain
-- (aliases live on the real domain; the alias domain answers automatically).
CREATE OR REPLACE FUNCTION sp_alias_create(
    p_domain_id uuid,
    p_local_part citext,
    p_target_mailbox_id uuid DEFAULT NULL,
    p_target_external citext DEFAULT NULL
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
        SELECT 1 FROM mail_groups
        WHERE domain_id = p_domain_id AND local_part = p_local_part AND is_active
    ) THEN
        RAISE EXCEPTION 'MD_ADDRESS_CONFLICT: % already used by a group', p_local_part;
    END IF;

    INSERT INTO aliases (domain_id, local_part, target_mailbox_id, target_external)
    VALUES (p_domain_id, p_local_part, p_target_mailbox_id, p_target_external)
    RETURNING id INTO v_id;

    RETURN v_id;
END;
$$;
