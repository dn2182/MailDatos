package domain

// Panel-editable server settings stored in the settings table. A stored value
// overrides the matching .env variable; deleting it reverts to .env.
//
// resend_api_key is retired as a live setting — per-domain keys in
// resend_api_keys replace it (see ResendKeyResolve). It is still populated at
// deploy time by the legacy config import, but no longer read or written
// through this package.
const (
	SettingResendWebhookSecret = "resend_webhook_secret"
)
