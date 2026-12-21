package engines

import (
	"testing"
	"wholeops_erp/db"
)

// setPasswordRules sets the default tenant's two password settings for one
// test and puts the previous values back afterwards (the test database is
// shared, so a stored value from elsewhere must not decide the result). A
// value that was only the default leaves no row behind.
func setPasswordRules(t *testing.T, minLen, blockEasy string) {
	t.Helper()
	spInitDB()
	schema, err := db.GetTenantSchema("default")
	if err != nil {
		t.Fatal(err)
	}
	for key, value := range map[string]string{SettingPasswordMinLength: minLen, SettingPasswordBlockEasy: blockEasy} {
		key, before := key, rawSetting("default", key)
		if err := SetSetting("default", key, value, "test"); err != nil {
			t.Fatalf("SetSetting(%s=%s): %v", key, value, err)
		}
		t.Cleanup(func() {
			_ = SetSetting("default", key, before, "test")
			if before == settingsRegistry[key].Default {
				_, _ = db.DB.Exec(`DELETE FROM `+schema+`.system_settings WHERE key=$1`, key)
			}
		})
	}
}

// Item 606.1: with the shipped defaults any non-empty password is accepted -
// short, common, sequential or the username itself - and only an empty one
// is refused.
func TestValidatePasswordStrengthAcceptsAnythingByDefault(t *testing.T) {
	setPasswordRules(t, settingsRegistry[SettingPasswordMinLength].Default, settingsRegistry[SettingPasswordBlockEasy].Default)
	for _, p := range []string{"1", "ab", "1234", "password", "aaaaaaaa", "priya"} {
		if err := ValidatePasswordStrength("default", p, "priya"); err != nil {
			t.Errorf("ValidatePasswordStrength(%q) = %v, want accepted with the default rules", p, err)
		}
	}
	if err := ValidatePasswordStrength("default", "", "priya"); err == nil {
		t.Error("an empty password must still be refused")
	}
}

// Stage 49.2.2/49.2.8: the old baseline, still available per client as
// Minimum password length 12 plus Refuse easy passwords - handlers_profile.go,
// password_reset.go and handlers_admin_identity.go all funnel through this one
// choke point, so a gap caught here is caught everywhere a human chooses
// their own password.
func TestValidatePasswordStrengthBaseline(t *testing.T) {
	setPasswordRules(t, "12", "true")
	cases := []struct {
		name     string
		password string
		username string
		wantErr  bool
	}{
		{"too short is rejected", "Ab1!Ab1!", "priya", true},
		{"a common password is rejected even at full length", "welcome123456", "priya", true},
		{"the password equal to the username is rejected", "priyapriya12", "priyapriya12", true},
		{"an ascending sequence is rejected", "abcdefghijkl", "priya", true},
		{"a descending sequence is rejected", "nmlkjihgfedc", "priya", true},
		{"every character the same is rejected", "aaaaaaaaaaaa", "priya", true},
		{"a genuinely random-looking long passphrase passes", "Kb7$mQdx29zT!wR", "priya", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidatePasswordStrength("default", tc.password, tc.username)
			if tc.wantErr && err == nil {
				t.Errorf("ValidatePasswordStrength(%q) = nil, want a rejection", tc.password)
			}
			if !tc.wantErr && err != nil {
				t.Errorf("ValidatePasswordStrength(%q) = %v, want no error", tc.password, err)
			}
		})
	}
}

// The length and easy-password rules are independent: a length alone does not
// switch the easy-password checks on, and the switch works at any length.
func TestValidatePasswordStrengthRulesAreSeparate(t *testing.T) {
	setPasswordRules(t, "12", "false")
	if err := ValidatePasswordStrength("default", "welcome123456", "priya"); err != nil {
		t.Errorf("length 12 without Refuse easy passwords must accept a common 13-character password, got %v", err)
	}
	if err := ValidatePasswordStrength("default", "short", "priya"); err == nil {
		t.Error("length 12 must still refuse a 5-character password")
	}
	setPasswordRules(t, "1", "true")
	if err := ValidatePasswordStrength("default", "password", "priya"); err == nil {
		t.Error("Refuse easy passwords must refuse a common password at any length")
	}
	if err := ValidatePasswordStrength("default", "Kx9", "priya"); err != nil {
		t.Errorf("length 1 with Refuse easy passwords must accept a short uncommon password, got %v", err)
	}
}

func TestValidatePasswordStrengthIsCaseInsensitive(t *testing.T) {
	setPasswordRules(t, "12", "true")
	if err := ValidatePasswordStrength("default", "WELCOME123456", "someone"); err == nil {
		t.Error("a common password must be rejected regardless of case")
	}
	if err := ValidatePasswordStrength("default", "PRIYASHARMA12", "priyasharma12"); err == nil {
		t.Error("a password equal to the username must be rejected regardless of case")
	}
}
