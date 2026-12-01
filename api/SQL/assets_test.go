package sqlassets

import (
	"io/fs"
	"testing"
)

func TestReleaseDatabaseAssetsEmbedded(t *testing.T) {
	required := []string{
		"schema.sql",
		"migrate_phase6.sql",
		"migrate_phase8.sql",
		"migrate_accounts_unification.sql",
		"migrate_admin_scope.sql",
		"migrate_release_hardening.sql",
		"migrate_phase9_db_settings.sql",
		"migrate_phase10_resend_per_domain.sql",
		"migrate_legacy_config.sql",
		"procs/sp_setting_set_detail.sql",
		"procs/sp_resend_key_create.sql",
		"procs/sp_account_access_info.sql",
		"procs/sp_settings_resend_update.sql",
		"procs/sp_webhook_record.sql",
	}
	for _, path := range required {
		if _, err := Files.ReadFile(path); err != nil {
			t.Errorf("required embedded database asset %q: %v", path, err)
		}
	}
	procs, err := fs.Glob(Files, "procs/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	if len(procs) < 60 {
		t.Fatalf("only %d stored procedures embedded; expected the complete set", len(procs))
	}
}
