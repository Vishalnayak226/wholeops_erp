// engines: opening every lock on one person's sign-in at once (item 655.2).

package engines

import (
	"fmt"
	"strings"
	"time"
	"wholeops_erp/db"
)

// UnlockUserSignIn opens every lock a person can meet: the account lock and
// its failure count, the wait after wrong passwords, the staff PIN lock and
// the coupon-code lock. Password, PIN and two-factor stay as they are, so an
// unlock lets nobody in who does not know them. The caller writes the audit
// row. It is the one place locks are opened: Users > Unlock, an administrator's
// password reset and the host command all come through here.
func UnlockUserSignIn(tenantID, userID string) error {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	tx, err := db.DB.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.Exec(fmt.Sprintf(
		`UPDATE %s.users SET failed_login_count = 0, locked_until = NULL, signin_unlocked_at = clock_timestamp() WHERE id = $1`, schema), userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return fmt.Errorf("user not found")
	}
	if _, err := tx.Exec(fmt.Sprintf(
		`UPDATE %s.store_app_pins SET failed_count = 0, locked_until = NULL WHERE user_id = $1`, schema), userID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	couponEntry.Lock()
	delete(couponEntry.users, tenantID+"|"+userID)
	couponEntry.Unlock()
	return nil
}

// SignInUnlockedSince reports whether the name's locks were opened after a
// failure that happened `since` ago. The age is worked out by the database, so
// the server's and the database's time zones never meet.
func SignInUnlockedSince(tenantID, username string, since time.Duration) bool {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return false
	}
	var after bool
	err = db.DB.QueryRow(fmt.Sprintf(
		`SELECT signin_unlocked_at > clock_timestamp() - make_interval(secs => $2)
		 FROM %s.users WHERE LOWER(username) = LOWER($1) AND signin_unlocked_at IS NOT NULL
		 ORDER BY signin_unlocked_at DESC LIMIT 1`, schema),
		strings.TrimSpace(username), since.Seconds()).Scan(&after)
	return err == nil && after
}

// CouponEntryIsLocked reports whether code entry is locked for this person.
func CouponEntryIsLocked(tenantID, userID string) bool {
	return CouponEntryLocked(tenantID, userID) != nil
}

// ResetPasswordFromHost installs a one-time password for the host command
// (655.4). It skips the second Super Admin on purpose: it exists for a client
// whose only Super Admin is the one locked out, and whoever can run it already
// holds the server.
func ResetPasswordFromHost(tenantID, userID string) (string, error) {
	username, _, email, err := lookupPasswordResetTarget(tenantID, userID)
	if err != nil {
		return "", err
	}
	return executePasswordReset(tenantID, userID, username, email)
}
