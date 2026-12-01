-- Permanent delete (sp_domain_deactivate remains the soft-off path). Guards
-- against orphaning user-facing data: refuses while the domain still has
-- mailboxes, aliases, or groups (its own domain_id), or while another domain
-- aliases it (alias_of). Alias domains with no dependents — the normal case,
-- since everything routes through the target — delete freely. dns_results
-- and the other domain-row columns go with the row; nothing else references
-- a domain directly, so no further cascade is needed.
CREATE OR REPLACE FUNCTION sp_domain_delete(p_id uuid)
RETURNS void
LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM accounts WHERE domain_id = p_id) THEN
        RAISE EXCEPTION 'MD_DOMAIN_HAS_DEPENDENTS: domain % still has mailboxes', p_id;
    END IF;

    IF EXISTS (SELECT 1 FROM aliases WHERE domain_id = p_id) THEN
        RAISE EXCEPTION 'MD_DOMAIN_HAS_DEPENDENTS: domain % still has aliases', p_id;
    END IF;

    IF EXISTS (SELECT 1 FROM mail_groups WHERE domain_id = p_id) THEN
        RAISE EXCEPTION 'MD_DOMAIN_HAS_DEPENDENTS: domain % still has groups', p_id;
    END IF;

    IF EXISTS (SELECT 1 FROM domains WHERE alias_of = p_id) THEN
        RAISE EXCEPTION 'MD_DOMAIN_HAS_ALIAS_CHILDREN: domain % is aliased by other domains', p_id;
    END IF;

    IF EXISTS (SELECT 1 FROM accounts WHERE admin_domain_id = p_id) THEN
        RAISE EXCEPTION 'MD_DOMAIN_HAS_DEPENDENTS: domain % still has domain admins scoped to it', p_id;
    END IF;

    DELETE FROM domains WHERE id = p_id;
END;
$$;
