// server: what the role page can tick for a role beside its record types.

package server

import (
	"encoding/json"
	"net/http"
	"strings"

	"wholeops_erp/engines"
)

// handleRoleAccess (617.3) answers GET /api/v1/admin/roles/access?role=X: every
// screen with what it needs, the rights that can be ticked with those the
// role's template already holds, and every report with whether the role's record
// types give it. The stored ticks themselves come with the role's record types
// from GET /api/v1/admin/role-permissions, and are saved there too.
func handleRoleAccess(w http.ResponseWriter, r *http.Request) {
	if !requireHRAdmin(w, r, r.Header.Get("Resolved-Role")) {
		return
	}
	role := strings.TrimSpace(r.URL.Query().Get("role"))
	if role == "" {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Field 'role' is required")
		return
	}
	reports, err := engines.RoleReports(r.Header.Get("Resolved-Tenant-ID"), role)
	if err != nil {
		writeAPIErrorGeneric(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"screens":         engines.RoleScreens(),
		"rights":          engines.RoleRights(),
		"template_rights": engines.CapabilitiesForRole(role),
		"reports":         reports,
	})
}
