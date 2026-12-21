package server

import (
	"net/http"
	"testing"

	"wholeops_erp/db"
	"wholeops_erp/engines"

	"golang.org/x/crypto/bcrypt"
)

// Item 606.2: a user switches off their own two-factor from Profile. It needs
// their password, clears the authenticator and recovery codes, and is refused
// for a role that must use two-factor and while the client's policy is
// Required - in each refusal nothing changes.

func seedMFATurnOffUser(t *testing.T, id, role string) string {
	t.Helper()
	pw := randomTestPassword()
	hash, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	cleanup := func() {
		db.DB.Exec(`DELETE FROM tenant_default.mfa_recovery_codes WHERE user_id = $1`, id)
		db.DB.Exec(`DELETE FROM tenant_default.users WHERE id = $1`, id)
		engines.ResetLiveUserStateCache()
	}
	cleanup()
	t.Cleanup(cleanup)
	secret, _ := engines.GenerateTOTPSecret()
	if _, err := db.DB.Exec(`INSERT INTO tenant_default.users (id, username, password_hash, email, role, status, location_code, mfa_enabled, mfa_secret)
		VALUES ($1, $1, $2, $3, $4, 'Active', 'HO', TRUE, $5)`, id, string(hash), id+"@turnoff.invalid", role, secret); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	codes, _ := engines.GenerateRecoveryCodes()
	if err := engines.ReplaceRecoveryCodes("default", id, codes); err != nil {
		t.Fatalf("seed recovery codes: %v", err)
	}
	return pw
}

func mfaStillOn(t *testing.T, id string) bool {
	t.Helper()
	var on bool
	if err := db.DB.QueryRow(`SELECT mfa_enabled FROM tenant_default.users WHERE id = $1`, id).Scan(&on); err != nil {
		t.Fatal(err)
	}
	return on
}

func TestMFATurnOffByTheUser(t *testing.T) {
	db.InitDB(testConnStr())
	engines.ResetLiveUserStateCache()
	turnOff := apiMiddleware(handleMFATurnOff)

	const cashier = "__mfaoff_cashier__"
	pw := seedMFATurnOffUser(t, cashier, "Cashier")
	token := engines.SignToken(cashier, cashier, "Cashier", "default", "HO", 1)

	if rec := doRequest(t, turnOff, http.MethodPost, "/api/v1/me/mfa/turn-off", token, map[string]string{"password": "not-the-password"}); rec.Code == http.StatusOK || !mfaStillOn(t, cashier) {
		t.Fatalf("a wrong password must be refused and change nothing: %d %s", rec.Code, rec.Body.String())
	}

	// Required (enforce) keeps two-factor on for everyone who has it.
	if err := engines.SetSetting("default", engines.SettingMFATierPolicy, "enforce", "test"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = engines.SetSetting("default", engines.SettingMFATierPolicy, "off", "test")
		db.DB.Exec(`DELETE FROM tenant_default.system_settings WHERE key = $1`, engines.SettingMFATierPolicy)
	})
	if rec := doRequest(t, turnOff, http.MethodPost, "/api/v1/me/mfa/turn-off", token, map[string]string{"password": pw}); rec.Code != http.StatusForbidden || !mfaStillOn(t, cashier) {
		t.Fatalf("while Required, turning off must be refused: %d %s", rec.Code, rec.Body.String())
	}
	if err := engines.SetSetting("default", engines.SettingMFATierPolicy, "off", "test"); err != nil {
		t.Fatal(err)
	}

	rec := doRequest(t, turnOff, http.MethodPost, "/api/v1/me/mfa/turn-off", token, map[string]string{"password": pw})
	if rec.Code != http.StatusOK {
		t.Fatalf("turn off: %d %s", rec.Code, rec.Body.String())
	}
	if mfaStillOn(t, cashier) {
		t.Fatal("two-factor is still on after Turn off")
	}
	if n, _ := engines.CountUnusedRecoveryCodes("default", cashier); n != 0 {
		t.Fatalf("%d recovery codes left after Turn off, want 0", n)
	}
}

func TestMFATurnOffRefusedForRolesThatRequireIt(t *testing.T) {
	db.InitDB(testConnStr())
	for _, role := range []string{"Admin", "Super Admin"} {
		if engines.CanTurnOffOwnMFA("default", role) {
			t.Errorf("%s must not be able to turn off two-factor", role)
		}
	}
	if !engines.CanTurnOffOwnMFA("default", "Cashier") && engines.MFATierPolicy("default") != engines.MFAPolicyEnforce {
		t.Error("a Cashier must be able to turn off two-factor while the policy is not Required")
	}

	const admin = "__mfaoff_admin__"
	pw := seedMFATurnOffUser(t, admin, "Admin")
	token := engines.SignToken(admin, admin, "Admin", "default", "HO", 1)
	rec := doRequest(t, apiMiddleware(handleMFATurnOff), http.MethodPost, "/api/v1/me/mfa/turn-off", token, map[string]string{"password": pw})
	if rec.Code == http.StatusOK || !mfaStillOn(t, admin) {
		t.Fatalf("an Admin turning off two-factor must be refused and change nothing: %d %s", rec.Code, rec.Body.String())
	}
}
