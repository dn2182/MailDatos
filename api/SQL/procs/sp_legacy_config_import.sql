CREATE OR REPLACE FUNCTION sp_legacy_config_import(p_resend_api_key text, p_resend_webhook_secret text, p_public_ip text, p_helo_name text, p_mx_addr text, p_mx_override text)
RETURNS void LANGUAGE plpgsql AS $$
BEGIN
    IF p_resend_api_key IS NOT NULL THEN
        INSERT INTO resend_api_keys (label, key_value) VALUES ('default', p_resend_api_key)
        ON CONFLICT (label, domain_id) WHERE status = 'active' DO NOTHING;
        INSERT INTO settings (key, value, category, description, is_secret)
        VALUES ('resend_api_key', p_resend_api_key, 'resend', 'Default Resend API key.', true)
        ON CONFLICT (key) DO NOTHING;
    END IF;
    IF p_resend_webhook_secret IS NOT NULL THEN INSERT INTO settings (key, value, category, description, is_secret) VALUES ('resend_webhook_secret', p_resend_webhook_secret, 'resend', 'Webhook signing secret used to validate Resend events.', true) ON CONFLICT (key) DO NOTHING; END IF;
    IF p_public_ip IS NOT NULL THEN INSERT INTO settings (key, value, category, description) VALUES ('mail.public_ip', p_public_ip, 'mail', 'Public server IP used by DNS and direct-transport readiness checks.') ON CONFLICT (key) DO NOTHING; END IF;
    IF p_helo_name IS NOT NULL THEN INSERT INTO settings (key, value, category, description) VALUES ('mail.helo_name', p_helo_name, 'mail', 'Server mail FQDN used for HELO and direct-transport readiness checks.') ON CONFLICT (key) DO NOTHING; END IF;
    IF p_mx_addr IS NOT NULL THEN INSERT INTO settings (key, value, category, description) VALUES ('mail.mx_addr', p_mx_addr, 'mail', 'Inbound MX listener address; blank disables the direct-mode listener.') ON CONFLICT (key) DO NOTHING; END IF;
    IF p_mx_override IS NOT NULL THEN INSERT INTO settings (key, value, category, description) VALUES ('mail.mx_override', p_mx_override, 'mail', 'Optional SMTP relay override for direct-transport testing.') ON CONFLICT (key) DO NOTHING; END IF;
END; $$;
