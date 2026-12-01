-- Import legacy environment values through stored procedures.
-- Invoke with psql variables, for example:
-- psql "$MD_DB_URL" -v resend_api_key="$RESEND_API_KEY" -v resend_webhook_secret="$RESEND_WEBHOOK_SECRET" -f SQL/migrate_legacy_config.sql
SELECT sp_legacy_config_import(
    NULLIF(:'resend_api_key', ''),
    NULLIF(:'resend_webhook_secret', ''),
    NULLIF(:'mail_public_ip', ''),
    NULLIF(:'mail_helo_name', ''),
    NULLIF(:'mail_mx_addr', ''),
    NULLIF(:'mail_mx_override', '')
);
