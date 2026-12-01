CREATE OR REPLACE FUNCTION sp_dkim_key_rotate(p_domain_id uuid, p_selector text, p_algorithm text, p_private_key text, p_public_txt text)
RETURNS uuid LANGUAGE plpgsql AS $$
BEGIN
    RETURN sp_dkim_key_create(p_domain_id, p_selector, p_algorithm, p_private_key, p_public_txt, 'active');
END; $$;
