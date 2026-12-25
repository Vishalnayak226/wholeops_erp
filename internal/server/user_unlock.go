// server: Users > Unlock, and the same recovery from the server's own shell.

package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"wholeops_erp/db"
	"wholeops_erp/engines"
)

// handleUnlockUser (655.2) opens every sign-in lock on one person. Before it
// an administrator could only wait out the lock.
func handleUnlockUser(w http.ResponseWriter, r *http.Request) {
	if !requireHRAdmin(w, r, r.Header.Get("Resolved-Role")) {
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Field 'id' is required")
		return
	}
	if forbidSupportUserTarget(w, r, req.ID) {
		return
	}
	tenantID := r.Header.Get("Resolved-Tenant-ID")
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		writeAPIErrorGeneric(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	var username string
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT username FROM %s.users WHERE id = $1`, schema), req.ID).Scan(&username); err != nil {
		writeAPIErrorGeneric(w, r, http.StatusNotFound, "User not found")
		return
	}
	if err := engines.UnlockUserSignIn(tenantID, req.ID); err != nil {
		writeAPIErrorGeneric(w, r, http.StatusInternalServerError, "Failed to unlock the user")
		return
	}
	engines.LogAuditEventCtx(r.Context(), tenantID, r.Header.Get("Resolved-Username"), "USER_MANAGEMENT", "USER_UNLOCKED",
		fmt.Sprintf("Sign-in, PIN and coupon-code locks opened for %s; password and two-factor unchanged", username))
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

// HostUnlock is what erp-server -unlock-user was asked to do (655.4).
type HostUnlock struct {
	Tenant, Username, By  string
	NewPassword, ResetMFA bool
}

// UnlockUserFromHost opens a person's locks from the server's shell, for the
// one case the app cannot serve: nobody else can sign in to press Unlock. It
// returns the one-time password, if one was asked for.
func UnlockUserFromHost(req HostUnlock) (string, error) {
	by := strings.TrimSpace(req.By)
	if by == "" {
		return "", fmt.Errorf("-by is required: it is written to the audit log")
	}
	schema, err := db.GetTenantSchema(req.Tenant)
	if err != nil {
		return "", err
	}
	var id, status string
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT id, status FROM %s.users WHERE username = $1`, schema),
		strings.TrimSpace(req.Username)).Scan(&id, &status); err != nil {
		return "", fmt.Errorf("no user %q in %s", req.Username, req.Tenant)
	}
	if engines.IsPlatformSupportUser(req.Tenant, id) {
		return "", fmt.Errorf("%s is the support user; it has no sign-in to open", req.Username)
	}
	if status != "Active" {
		return "", fmt.Errorf("%s is %s; an administrator reactivates it in Users", req.Username, status)
	}
	if err := engines.UnlockUserSignIn(req.Tenant, id); err != nil {
		return "", err
	}
	done, password := "locks opened", ""
	if req.ResetMFA {
		if err := clearMFAEnrollment(schema, id); err != nil {
			return "", fmt.Errorf("locks opened, but two-factor was not reset: %w", err)
		}
		done += ", two-factor reset"
	}
	if req.NewPassword {
		if password, err = engines.ResetPasswordFromHost(req.Tenant, id); err != nil {
			return "", fmt.Errorf("%s, but the password was not reset: %w", done, err)
		}
		done += ", one-time password issued"
	}
	engines.LogAuditEvent(req.Tenant, req.Username, "USER_MANAGEMENT", "USER_UNLOCKED_FROM_HOST",
		fmt.Sprintf("%s for %s from the server's shell by %s", done, req.Username, by))
	return password, nil
}
