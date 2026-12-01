-- Resolves an inbound address to delivery targets.
-- Handles: domain aliases (via domains.alias_of), direct mailboxes (with
-- forward_to expansion), multi-target aliases (distribution lists), mail
-- groups (fan-out to active members), and catch-all ('*') fallback.
-- kind = 'mailbox' (deliver locally) or 'external' (forward via Resend).
CREATE OR REPLACE FUNCTION sp_resolve_recipient(p_local_part citext, p_domain citext)
RETURNS TABLE (
    kind text,
    mailbox_id uuid,
    external_addr citext
)
LANGUAGE plpgsql STABLE AS $$
DECLARE
    v_domain_id uuid;
    v_alias_of uuid;
    r record;
    v_found boolean := false;
BEGIN
    SELECT d.id, d.alias_of INTO v_domain_id, v_alias_of
    FROM domains d
    WHERE d.name = p_domain AND d.is_active;

    IF v_domain_id IS NULL THEN
        RETURN;
    END IF;

    IF v_alias_of IS NOT NULL THEN
        SELECT t.id INTO v_domain_id
        FROM domains t
        WHERE t.id = v_alias_of AND t.is_active;

        IF v_domain_id IS NULL THEN
            RETURN;
        END IF;
    END IF;

    FOR r IN
        SELECT m.id, m.forward_to, m.forward_keep_copy
        FROM accounts m
        WHERE m.domain_id = v_domain_id AND m.local_part = p_local_part AND m.is_active
    LOOP
        v_found := true;
        IF r.forward_to IS NOT NULL AND r.forward_to <> '' THEN
            RETURN QUERY SELECT 'external'::text, NULL::uuid, r.forward_to;
            IF r.forward_keep_copy THEN
                RETURN QUERY SELECT 'mailbox'::text, r.id, NULL::citext;
            END IF;
        ELSE
            RETURN QUERY SELECT 'mailbox'::text, r.id, NULL::citext;
        END IF;
    END LOOP;

    IF v_found THEN
        RETURN;
    END IF;

    FOR r IN
        SELECT a.target_mailbox_id, a.target_external,
               m.forward_to, m.forward_keep_copy,
               COALESCE(m.is_active, false) AS mbx_active
        FROM aliases a
        LEFT JOIN accounts m ON m.id = a.target_mailbox_id
        WHERE a.domain_id = v_domain_id AND a.local_part = p_local_part AND a.is_active
    LOOP
        v_found := true;
        IF r.target_external IS NOT NULL THEN
            RETURN QUERY SELECT 'external'::text, NULL::uuid, r.target_external;
        ELSIF r.mbx_active THEN
            IF r.forward_to IS NOT NULL AND r.forward_to <> '' THEN
                RETURN QUERY SELECT 'external'::text, NULL::uuid, r.forward_to;
                IF r.forward_keep_copy THEN
                    RETURN QUERY SELECT 'mailbox'::text, r.target_mailbox_id, NULL::citext;
                END IF;
            ELSE
                RETURN QUERY SELECT 'mailbox'::text, r.target_mailbox_id, NULL::citext;
            END IF;
        END IF;
    END LOOP;

    IF v_found THEN
        RETURN;
    END IF;

    FOR r IN
        SELECT m.id, m.forward_to, m.forward_keep_copy
        FROM mail_groups g
        JOIN mail_group_members gm ON gm.group_id = g.id
        JOIN accounts m ON m.id = gm.mailbox_id AND m.is_active
        WHERE g.domain_id = v_domain_id AND g.local_part = p_local_part AND g.is_active
    LOOP
        v_found := true;
        IF r.forward_to IS NOT NULL AND r.forward_to <> '' THEN
            RETURN QUERY SELECT 'external'::text, NULL::uuid, r.forward_to;
            IF r.forward_keep_copy THEN
                RETURN QUERY SELECT 'mailbox'::text, r.id, NULL::citext;
            END IF;
        ELSE
            RETURN QUERY SELECT 'mailbox'::text, r.id, NULL::citext;
        END IF;
    END LOOP;

    IF v_found THEN
        RETURN;
    END IF;

    FOR r IN
        SELECT a.target_mailbox_id, a.target_external,
               COALESCE(m.is_active, false) AS mbx_active
        FROM aliases a
        LEFT JOIN accounts m ON m.id = a.target_mailbox_id
        WHERE a.domain_id = v_domain_id AND a.local_part = '*' AND a.is_active
    LOOP
        IF r.target_external IS NOT NULL THEN
            RETURN QUERY SELECT 'external'::text, NULL::uuid, r.target_external;
        ELSIF r.mbx_active THEN
            RETURN QUERY SELECT 'mailbox'::text, r.target_mailbox_id, NULL::citext;
        END IF;
    END LOOP;
END;
$$;
