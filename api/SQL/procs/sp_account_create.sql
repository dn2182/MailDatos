-- Creates a unified account. Admins may be dormant until their domain is hosted.
-- p_admin_domain_id scopes an admin to one domain (NULL = super admin).
DROP FUNCTION IF EXISTS sp_account_create(citext, text, text, boolean, numeric);
CREATE OR REPLACE FUNCTION sp_account_create(
    p_email citext,
    p_password_hash text,
    p_display_name text DEFAULT '',
    p_is_admin boolean DEFAULT false,
    p_quota_gb numeric DEFAULT 1,
    p_admin_domain_id uuid DEFAULT NULL
) RETURNS uuid
LANGUAGE plpgsql AS $$
DECLARE
    v_id uuid;
    v_domain_id uuid;
    v_local_part citext;
BEGIN
    IF p_admin_domain_id IS NOT NULL THEN
        IF NOT p_is_admin THEN
            RAISE EXCEPTION 'MD_ADMIN_SCOPE_INVALID: admin_domain_id only applies to admin accounts';
        END IF;
        IF NOT EXISTS (SELECT 1 FROM domains WHERE id = p_admin_domain_id AND alias_of IS NULL) THEN
            RAISE EXCEPTION 'MD_DOMAIN_NOT_FOUND: %', p_admin_domain_id;
        END IF;
    END IF;

    v_local_part := split_part(p_email::text, '@', 1)::citext;
    SELECT id INTO v_domain_id
    FROM domains
    WHERE name = split_part(p_email::text, '@', 2)::citext AND alias_of IS NULL;

    IF v_domain_id IS NULL AND NOT p_is_admin THEN
        RAISE EXCEPTION 'MD_DOMAIN_NOT_HOSTED: domain for % is not hosted', p_email;
    END IF;
    IF v_domain_id IS NOT NULL AND EXISTS (SELECT 1 FROM aliases WHERE domain_id = v_domain_id AND local_part = v_local_part AND is_active) THEN
        RAISE EXCEPTION 'MD_ADDRESS_CONFLICT: % already used by an alias', v_local_part;
    END IF;
    IF v_domain_id IS NOT NULL AND EXISTS (SELECT 1 FROM mail_groups WHERE domain_id = v_domain_id AND local_part = v_local_part AND is_active) THEN
        RAISE EXCEPTION 'MD_ADDRESS_CONFLICT: % already used by a group', v_local_part;
    END IF;

    INSERT INTO accounts (email, domain_id, local_part, password_hash, display_name, is_admin, admin_domain_id, quota_bytes)
    VALUES (p_email, v_domain_id, CASE WHEN v_domain_id IS NULL THEN NULL ELSE v_local_part END,
            p_password_hash, p_display_name, p_is_admin, p_admin_domain_id, (p_quota_gb * 1073741824)::bigint)
    RETURNING id INTO v_id;
    IF v_domain_id IS NOT NULL THEN
        INSERT INTO folders (mailbox_id, name, special_use) VALUES
            (v_id, 'INBOX', NULL), (v_id, 'Sent', '\Sent'), (v_id, 'Drafts', '\Drafts'),
            (v_id, 'Trash', '\Trash'), (v_id, 'Junk', '\Junk');
    END IF;
    RETURN v_id;
END;
$$;
