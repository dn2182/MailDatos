-- p_domain_id guards domain-admin calls: when set, only an alias on that
-- domain is deleted; an alias elsewhere is reported as not found.
DROP FUNCTION IF EXISTS sp_alias_delete(uuid);
CREATE OR REPLACE FUNCTION sp_alias_delete(p_id uuid, p_domain_id uuid DEFAULT NULL)
RETURNS void
LANGUAGE plpgsql AS $$
BEGIN
    DELETE FROM aliases WHERE id = p_id AND (p_domain_id IS NULL OR domain_id = p_domain_id);
    IF NOT FOUND AND p_domain_id IS NOT NULL THEN
        RAISE EXCEPTION 'MD_MAILBOX_NOT_FOUND: alias % not found in your domain', p_id;
    END IF;
END;
$$;
