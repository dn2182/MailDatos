-- Returns the admin behind a live session and refreshes last_used_at; no rows
-- if the token is unknown, expired, or the admin is deactivated.
-- admin_domain_id: NULL = super admin, set = domain admin for that domain.
DROP FUNCTION IF EXISTS sp_session_validate(text);
CREATE OR REPLACE FUNCTION sp_session_validate(p_token_hash text)
RETURNS TABLE (
    account_id uuid,
    is_admin boolean,
    admin_domain_id uuid,
    display_name text,
    is_active boolean
)
LANGUAGE plpgsql AS $$
BEGIN
    UPDATE sessions s
    SET last_used_at = now()
    FROM accounts a
    WHERE s.token_hash = p_token_hash
      AND s.expires_at > now()
      AND a.id = s.account_id
      AND a.is_active;

    IF NOT FOUND THEN
        RETURN;
    END IF;

    RETURN QUERY
    SELECT a.id, a.is_admin, a.admin_domain_id, a.display_name, a.is_active
    FROM sessions s
    JOIN accounts a ON a.id = s.account_id
    WHERE s.token_hash = p_token_hash;
END;
$$;
