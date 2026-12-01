-- Atomically updates the two runtime-editable Resend credentials. A false
-- p_set_* flag leaves that field unchanged; a NULL/empty value clears the
-- panel override so the environment fallback becomes effective again.
CREATE OR REPLACE FUNCTION sp_settings_resend_update(
    p_set_api_key boolean,
    p_api_key text,
    p_set_webhook_secret boolean,
    p_webhook_secret text
) RETURNS void
LANGUAGE plpgsql AS $$
BEGIN
    IF p_set_api_key THEN
        IF COALESCE(p_api_key, '') = '' THEN
            DELETE FROM settings WHERE key = 'resend_api_key';
        ELSE
            INSERT INTO settings (key, value, updated_at)
            VALUES ('resend_api_key', p_api_key, now())
            ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now();
        END IF;
    END IF;

    IF p_set_webhook_secret THEN
        IF COALESCE(p_webhook_secret, '') = '' THEN
            DELETE FROM settings WHERE key = 'resend_webhook_secret';
        ELSE
            INSERT INTO settings (key, value, updated_at)
            VALUES ('resend_webhook_secret', p_webhook_secret, now())
            ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now();
        END IF;
    END IF;
END;
$$;
