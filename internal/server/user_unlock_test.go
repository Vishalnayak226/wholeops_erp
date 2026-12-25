package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"wholeops_erp/db"
	"wholeops_erp/engines"

	"golang.org/x/crypto/bcrypt"
)

// TestUnlockUserOpensEveryLock (655.2-655.4): one Unlock opens the account
// lock, the wait after wrong passwords at every address, the PIN lock and the
// coupon-code lock, and changes no password; a password reset does the same;
// the host command works for the only administrator; and nobody else can call it.
func TestUnlockUserOpensEveryLock(t *testing.T) {
	db.InitDB(testConnStr())
	var migrated bool
	_ = db.DB.QueryRow(`SELECT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema='tenant_default' AND table_name='users' AND column_name='signin_unlocked_at')`).Scan(&migrated)
	if !migrated {
		t.Skip("needs db/migrations/migrations_stage655_2_signin_unlocked_at.sql applied")
	}
	suffix := fmt.Sprintf("%d", time.Now().UnixNano()%1_000_000_000)
	tenantID, schema := "s655u"+suffix, "tenant_s655u"+suffix
	defer func() {
		db.DB.Exec("DROP SCHEMA IF EXISTS " + schema + " CASCADE")
		db.DB.Exec(`DELETE FROM public.tenants WHERE tenant_id = $1`, tenantID)
		db.DB.Exec(`DELETE FROM public.tenant_lifecycle_events WHERE tenant_id = $1`, tenantID)
		engines.InvalidateTenantLifecycleCache(tenantID)
	}()
	if _, err := engines.ProvisionTenantSchema(tenantID, schema, "0.1.0-test"); err != nil {
		t.Fatalf("ProvisionTenantSchema: %v", err)
	}
	const password = "Unlock-Every-655"
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	exec := func(q string, args ...interface{}) {
		t.Helper()
		if _, err := db.DB.Exec(fmt.Sprintf(q, schema), args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO %s.users (id, username, password_hash, email, role, status, location_code) VALUES ('u655','Asha655',$1,'','Cashier','Active','HO')`, string(hash))

	login := func(pass, addr string) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]string{"username": "Asha655", "password": pass})
		r := httptest.NewRequest(http.MethodPost, "/api/v1/login", strings.NewReader(string(body)))
		r.Header.Set("Resolved-Tenant-ID", tenantID)
		r.RemoteAddr = addr + ":5000"
		rec := httptest.NewRecorder()
		handleLogin(rec, r)
		return rec
	}
	unlock := func(role, id string) int {
		r := httptest.NewRequest(http.MethodPost, "/api/v1/admin/users/unlock", strings.NewReader(`{"id":"`+id+`"}`))
		r.Header.Set("Resolved-Tenant-ID", tenantID)
		r.Header.Set("Resolved-Role", role)
		r.Header.Set("Resolved-Username", "admin")
		rec := httptest.NewRecorder()
		handleUnlockUser(rec, r)
		return rec.Code
	}
	listed := func() bool {
		t.Helper()
		r := httptest.NewRequest(http.MethodGet, "/api/v1/admin/users", nil)
		r.Header.Set("Resolved-Tenant-ID", tenantID)
		r.Header.Set("Resolved-Role", "Super Admin")
		rec := httptest.NewRecorder()
		handleListUsers(rec, r)
		var rows []map[string]interface{}
		if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil {
			t.Fatalf("user list: %v %s", err, rec.Body)
		}
		for _, row := range rows {
			if row["id"] == "u655" {
				return row["locked"] == true
			}
		}
		t.Fatal("u655 is not in the user list")
		return false
	}
	addrs := []string{"203.0.113.61", "203.0.113.62"}
	lockAll := func() {
		t.Helper()
		for _, a := range addrs {
			for i := 0; i < 6; i++ {
				loginFailed(tenantID, "Asha655", a)
			}
			if rec := login(password, a); rec.Code != http.StatusTooManyRequests {
				t.Fatalf("setup: %s must be waiting, got %d %s", a, rec.Code, rec.Body)
			}
		}
		exec(`UPDATE %s.users SET failed_login_count = 10, locked_until = NOW() + interval '15 minutes' WHERE id = 'u655'`)
		exec(`INSERT INTO %s.store_app_pins (user_id, pin_hash, failed_count, locked_until) VALUES ('u655','x',5,NOW() + interval '15 minutes')
			ON CONFLICT (user_id) DO UPDATE SET failed_count = 5, locked_until = EXCLUDED.locked_until`)
		engines.NoteWrongCouponCodes(tenantID, "u655", []string{"A1", "A2", "A3", "A4", "A5", "A6"})
		if !engines.CouponEntryIsLocked(tenantID, "u655") {
			t.Fatal("setup: coupon entry must be locked")
		}
	}
	allOpen := func(pass string) {
		t.Helper()
		var accountOpen, pinOpen bool
		if err := db.DB.QueryRow(fmt.Sprintf(`SELECT u.failed_login_count = 0 AND u.locked_until IS NULL, p.failed_count = 0 AND p.locked_until IS NULL
			FROM %[1]s.users u JOIN %[1]s.store_app_pins p ON p.user_id = u.id WHERE u.id = 'u655'`, schema)).Scan(&accountOpen, &pinOpen); err != nil {
			t.Fatal(err)
		}
		if !accountOpen || !pinOpen || engines.CouponEntryIsLocked(tenantID, "u655") {
			t.Fatalf("still locked: account open %v, PIN open %v, coupon locked %v", accountOpen, pinOpen, engines.CouponEntryIsLocked(tenantID, "u655"))
		}
		for _, a := range addrs {
			if rec := login(pass, a); rec.Code != http.StatusOK {
				t.Fatalf("sign-in from %s after the unlock: %d %s", a, rec.Code, rec.Body)
			}
		}
	}

	if listed() {
		t.Fatal("nobody is locked yet")
	}
	lockAll()
	if !listed() {
		t.Fatal("the list must show the lock")
	}
	if code := unlock("Cashier", "u655"); code != http.StatusForbidden {
		t.Fatalf("a cashier must not unlock: %d", code)
	}
	if code := unlock("Super Admin", engines.PlatformSupportUsername); code == http.StatusOK {
		t.Fatal("the support user must be refused")
	}
	if code := unlock("Super Admin", "nobody"); code != http.StatusNotFound {
		t.Fatalf("an unknown id: %d", code)
	}
	if code := unlock("Super Admin", "u655"); code != http.StatusOK {
		t.Fatalf("unlock: %d", code)
	}
	allOpen(password)
	if listed() {
		t.Fatal("the badge must go")
	}
	var audited int
	_ = db.DB.QueryRow(fmt.Sprintf(`SELECT COUNT(*) FROM %s.audit_logs WHERE status = 'USER_UNLOCKED'`, schema)).Scan(&audited)
	if audited != 1 {
		t.Fatalf("one audit row expected, got %d", audited)
	}
	// Guessing after an unlock waits again.
	for i := 0; i < 6; i++ {
		loginFailed(tenantID, "Asha655", addrs[0])
	}
	if rec := login(password, addrs[0]); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("a wait that began after the unlock must stand: %d", rec.Code)
	}

	lockAll()
	temp, err := engines.ResetPasswordFromHost(tenantID, "u655")
	if err != nil {
		t.Fatal(err)
	}
	allOpen(temp)

	lockAll()
	req := HostUnlock{Tenant: tenantID, Username: "Asha655", NewPassword: true, ResetMFA: true}
	if _, err := UnlockUserFromHost(req); err == nil {
		t.Fatal("the host command must ask who runs it")
	}
	req.By = "owner"
	if temp, err = UnlockUserFromHost(req); err != nil || temp == "" {
		t.Fatalf("host unlock: %q %v", temp, err)
	}
	allOpen(temp)
	exec(`UPDATE %s.users SET status = 'Inactive' WHERE id = 'u655'`)
	if _, err := UnlockUserFromHost(req); err == nil {
		t.Fatal("an inactive user must be refused")
	}
}

// TestForgotPasswordSaysWhenMailIsOff (655.3): the answer is the same for a
// real and an unknown name, and never promises a mail that cannot go.
func TestForgotPasswordSaysWhenMailIsOff(t *testing.T) {
	db.InitDB(testConnStr())
	t.Setenv("SMTP_HOST", "")
	for _, name := range []string{"admin", "nobody-655"} {
		r := httptest.NewRequest(http.MethodPost, "/api/v1/auth/forgot-password", strings.NewReader(`{"username_or_email":"`+name+`"}`))
		r.Header.Set("Resolved-Tenant-ID", "default")
		rec := httptest.NewRecorder()
		handleForgotPassword(rec, r)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"no_mail"`) {
			t.Fatalf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
}
