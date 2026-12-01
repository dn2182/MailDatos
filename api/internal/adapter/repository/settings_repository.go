package repository

import (
	"context"
)

// SettingGet returns the stored value, or nil when the key was never set.
func (s *Store) SettingGet(ctx context.Context, key string) (*string, error) {
	var value *string
	err := s.pool.QueryRow(ctx, "SELECT sp_setting_get($1)", key).Scan(&value)
	if err != nil {
		return nil, wrapErr(err)
	}
	return value, nil
}

func (s *Store) SettingSet(ctx context.Context, key, value string) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_setting_set($1, $2)", key, value)
	return wrapErr(err)
}

func (s *Store) SettingDelete(ctx context.Context, key string) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_setting_delete($1)", key)
	return wrapErr(err)
}

// SettingsResendUpdate sets or clears the webhook secret. A nil pointer means
// unchanged; an empty string clears the panel override and restores the
// environment fallback. The api_key half of sp_settings_resend_update is
// retired on the Go side — always called with has_api_key=false — since
// resend_api_key is no longer a live-read setting (per-domain keys replace
// it; see ResendKeyResolve).
func (s *Store) SettingsResendUpdate(ctx context.Context, webhookSecret *string) error {
	_, err := s.pool.Exec(ctx, "SELECT sp_settings_resend_update($1, $2, $3, $4)",
		false, nil, webhookSecret != nil, webhookSecret)
	return wrapErr(err)
}
