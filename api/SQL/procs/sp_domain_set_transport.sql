CREATE OR REPLACE FUNCTION sp_domain_set_transport(p_id uuid, p_transport text)
RETURNS void
LANGUAGE plpgsql AS $$
BEGIN
    IF p_transport NOT IN ('resend', 'direct') THEN
        RAISE EXCEPTION 'MD_INVALID_TRANSPORT: %', p_transport;
    END IF;

    IF NOT EXISTS (SELECT 1 FROM domains WHERE id = p_id) THEN
        RAISE EXCEPTION 'MD_DOMAIN_NOT_FOUND: %', p_id;
    END IF;

    IF p_transport = 'direct' AND NOT EXISTS (
        SELECT 1 FROM domain_dkim_keys WHERE domain_id = p_id AND is_active
    ) THEN
        RAISE EXCEPTION 'MD_NO_DKIM_KEY: domain % has no active DKIM key', p_id;
    END IF;

    UPDATE domains SET transport = p_transport, updated_at = now() WHERE id = p_id;
END;
$$;
