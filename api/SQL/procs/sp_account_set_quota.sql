DROP FUNCTION IF EXISTS sp_account_set_quota(uuid, numeric);
CREATE OR REPLACE FUNCTION sp_account_set_quota(p_id uuid, p_quota_gb numeric)
RETURNS void
LANGUAGE sql AS $$
    UPDATE accounts SET quota_bytes = (p_quota_gb * 1073741824)::bigint, updated_at = now()
    WHERE id = p_id;
$$;
