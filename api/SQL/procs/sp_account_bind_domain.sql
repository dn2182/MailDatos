-- Materializes every dormant account for a newly hosted real domain.
CREATE OR REPLACE FUNCTION sp_account_bind_domain(p_domain_id uuid)
RETURNS bigint
LANGUAGE plpgsql AS $$
DECLARE
    v_count bigint;
BEGIN
    UPDATE accounts a
    SET domain_id = p_domain_id,
        local_part = split_part(a.email::text, '@', 1)::citext,
        updated_at = now()
    WHERE a.domain_id IS NULL
      AND split_part(a.email::text, '@', 2)::citext = (SELECT name FROM domains WHERE id = p_domain_id AND alias_of IS NULL);

    GET DIAGNOSTICS v_count = ROW_COUNT;
    INSERT INTO folders (mailbox_id, name, special_use)
    SELECT a.id, f.name, f.special_use
    FROM accounts a
    CROSS JOIN (VALUES ('INBOX', NULL::text), ('Sent', '\Sent'), ('Drafts', '\Drafts'),
                        ('Trash', '\Trash'), ('Junk', '\Junk')) AS f(name, special_use)
    WHERE a.domain_id = p_domain_id
      AND NOT EXISTS (SELECT 1 FROM folders x WHERE x.mailbox_id = a.id AND x.name = f.name);
    RETURN v_count;
END;
$$;
