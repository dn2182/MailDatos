-- Mailbox plus its initial aliases in one transaction: every conflict check
-- (mailbox address, every alias address) runs before any insert, so a
-- collision anywhere in the batch rolls the whole create back with a typed
-- error naming the offending address. p_aliases is a jsonb array of
-- {"local_part": ..., "domain_id": ...} objects.
CREATE OR REPLACE FUNCTION sp_account_create_with_aliases(
    p_domain_id uuid,
    p_local_part citext,
    p_password_hash text,
    p_display_name text DEFAULT '',
    p_quota_gb numeric DEFAULT 1,
    p_aliases jsonb DEFAULT '[]'
) RETURNS uuid
LANGUAGE plpgsql AS $$
DECLARE
    v_id uuid;
    v_alias jsonb;
    v_alias_domain_id uuid;
    v_alias_local_part citext;
BEGIN
    IF EXISTS (SELECT 1 FROM domains WHERE id = p_domain_id AND alias_of IS NOT NULL) THEN
        RAISE EXCEPTION 'MD_DOMAIN_IS_ALIAS: domain % is an alias domain', p_domain_id;
    END IF;

    IF EXISTS (
        SELECT 1 FROM aliases
        WHERE domain_id = p_domain_id AND local_part = p_local_part AND is_active
    ) THEN
        RAISE EXCEPTION 'MD_ADDRESS_CONFLICT: % already used by an alias', p_local_part;
    END IF;

    IF EXISTS (
        SELECT 1 FROM mail_groups
        WHERE domain_id = p_domain_id AND local_part = p_local_part AND is_active
    ) THEN
        RAISE EXCEPTION 'MD_ADDRESS_CONFLICT: % already used by a group', p_local_part;
    END IF;

    FOR v_alias IN SELECT * FROM jsonb_array_elements(COALESCE(p_aliases, '[]'::jsonb))
    LOOP
        v_alias_local_part := (v_alias->>'local_part')::citext;
        v_alias_domain_id := (v_alias->>'domain_id')::uuid;

        IF EXISTS (SELECT 1 FROM domains WHERE id = v_alias_domain_id AND alias_of IS NOT NULL) THEN
            RAISE EXCEPTION 'MD_DOMAIN_IS_ALIAS: domain % is an alias domain (address %)',
                v_alias_domain_id, v_alias_local_part;
        END IF;

        IF EXISTS (
            SELECT 1 FROM accounts
            WHERE domain_id = v_alias_domain_id AND local_part = v_alias_local_part AND is_active
        ) THEN
            RAISE EXCEPTION 'MD_ADDRESS_CONFLICT: % already used by a mailbox', v_alias_local_part;
        END IF;

        IF EXISTS (
            SELECT 1 FROM aliases
            WHERE domain_id = v_alias_domain_id AND local_part = v_alias_local_part AND is_active
        ) THEN
            RAISE EXCEPTION 'MD_ADDRESS_CONFLICT: % already used by an alias', v_alias_local_part;
        END IF;

        IF EXISTS (
            SELECT 1 FROM mail_groups
            WHERE domain_id = v_alias_domain_id AND local_part = v_alias_local_part AND is_active
        ) THEN
            RAISE EXCEPTION 'MD_ADDRESS_CONFLICT: % already used by a group', v_alias_local_part;
        END IF;
    END LOOP;

    INSERT INTO accounts (email, domain_id, local_part, password_hash, display_name, quota_bytes)
    SELECT p_local_part || '@' || d.name, p_domain_id, p_local_part, p_password_hash, p_display_name,
           (p_quota_gb * 1073741824)::bigint
    FROM domains d WHERE d.id = p_domain_id
    RETURNING id INTO v_id;

    INSERT INTO folders (mailbox_id, name, special_use) VALUES
        (v_id, 'INBOX',  NULL),
        (v_id, 'Sent',   '\Sent'),
        (v_id, 'Drafts', '\Drafts'),
        (v_id, 'Trash',  '\Trash'),
        (v_id, 'Junk',   '\Junk');

    FOR v_alias IN SELECT * FROM jsonb_array_elements(COALESCE(p_aliases, '[]'::jsonb))
    LOOP
        INSERT INTO aliases (domain_id, local_part, target_mailbox_id)
        VALUES ((v_alias->>'domain_id')::uuid, (v_alias->>'local_part')::citext, v_id);
    END LOOP;

    RETURN v_id;
END;
$$;
