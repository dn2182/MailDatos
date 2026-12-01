-- p_alias_of makes the new domain an alias: every local part on the target
-- domain answers here too. Target must be a real domain (no alias chains).
DROP FUNCTION IF EXISTS sp_domain_create(citext);
CREATE OR REPLACE FUNCTION sp_domain_create(p_name citext, p_alias_of uuid DEFAULT NULL)
RETURNS uuid
LANGUAGE plpgsql AS $$
DECLARE
    v_id uuid;
    v_target_alias_of uuid;
BEGIN
    IF p_alias_of IS NOT NULL THEN
        SELECT alias_of INTO v_target_alias_of FROM domains WHERE id = p_alias_of;

        IF NOT FOUND THEN
            RAISE EXCEPTION 'MD_DOMAIN_NOT_FOUND: %', p_alias_of;
        END IF;

        IF v_target_alias_of IS NOT NULL THEN
            RAISE EXCEPTION 'MD_ALIAS_CHAIN_NOT_ALLOWED: domain % is itself an alias', p_alias_of;
        END IF;
    END IF;

    INSERT INTO domains (name, alias_of) VALUES (p_name, p_alias_of) RETURNING id INTO v_id;
    IF p_alias_of IS NULL THEN
        PERFORM sp_account_bind_domain(v_id);
    END IF;
    RETURN v_id;
END;
$$;
