-- Settings-only domain edit (the name is identity and is never changed here).
-- p_set_alias distinguishes "change alias_of" from "leave it alone": when true,
-- p_alias_of NULL un-aliases the domain (making it a real domain and binding
-- the account-domain link) and non-NULL (re)targets it, with the same guards as
-- sp_domain_create (target must exist and not itself be an alias) plus the
-- dependency guards: a domain with mailboxes/aliases/groups or alias children
-- cannot become an alias. p_is_active NULL leaves the active flag unchanged.
CREATE OR REPLACE FUNCTION sp_domain_update_settings(
    p_id uuid,
    p_set_alias boolean DEFAULT false,
    p_alias_of uuid DEFAULT NULL,
    p_is_active boolean DEFAULT NULL
) RETURNS void
LANGUAGE plpgsql AS $$
DECLARE
    v_current_alias uuid;
    v_target_alias uuid;
BEGIN
    SELECT alias_of INTO v_current_alias FROM domains WHERE id = p_id;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'MD_DOMAIN_NOT_FOUND: %', p_id;
    END IF;

    IF p_set_alias THEN
        IF p_alias_of IS NOT NULL THEN
            IF p_alias_of = p_id THEN
                RAISE EXCEPTION 'MD_ALIAS_CHAIN_NOT_ALLOWED: domain cannot alias itself';
            END IF;

            SELECT alias_of INTO v_target_alias FROM domains WHERE id = p_alias_of;
            IF NOT FOUND THEN
                RAISE EXCEPTION 'MD_DOMAIN_NOT_FOUND: %', p_alias_of;
            END IF;
            IF v_target_alias IS NOT NULL THEN
                RAISE EXCEPTION 'MD_ALIAS_CHAIN_NOT_ALLOWED: domain % is itself an alias', p_alias_of;
            END IF;

            -- Becoming an alias orphans anything hosted directly on the domain.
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
        END IF;

        UPDATE domains SET alias_of = p_alias_of, updated_at = now() WHERE id = p_id;

        -- Un-aliasing turns it into a real domain: bind the account-domain link
        -- exactly as sp_domain_create does for real domains.
        IF p_alias_of IS NULL AND v_current_alias IS NOT NULL THEN
            PERFORM sp_account_bind_domain(p_id);
        END IF;
    END IF;

    IF p_is_active IS NOT NULL THEN
        UPDATE domains SET is_active = p_is_active, updated_at = now() WHERE id = p_id;
    END IF;
END;
$$;
