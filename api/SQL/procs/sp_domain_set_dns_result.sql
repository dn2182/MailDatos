-- Stores the outcome of a DNS health sweep (Resend records + imap/smtp A records).
-- p_results shape: {"checks":[{"record":"...","type":"TXT","expected":"...","found":"...","ok":true}, ...]}
CREATE OR REPLACE FUNCTION sp_domain_set_dns_result(
    p_id uuid,
    p_ok boolean,
    p_results jsonb
) RETURNS void
LANGUAGE sql AS $$
    UPDATE domains
    SET dns_ok = p_ok, dns_results = p_results,
        dns_last_checked_at = now(), updated_at = now()
    WHERE id = p_id;
$$;
