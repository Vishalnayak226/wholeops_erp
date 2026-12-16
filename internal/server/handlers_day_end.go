// What a store still has open before it closes for the day (item 556.8).

package server

import (
	"encoding/json"
	"net/http"

	"wholeops_erp/engines"
)

// handleDayEnd is GET /api/v1/day-end[?store=]: the open work of the store the
// person works at, or of another one they may work at. Each line is there only
// for a role that may read the records behind it.
func handleDayEnd(w http.ResponseWriter, r *http.Request) {
	tenantID, role := r.Header.Get("Resolved-Tenant-ID"), r.Header.Get("Resolved-Role")
	home := r.Header.Get("Resolved-Location")
	store := r.URL.Query().Get("store")
	if store == "" {
		store = home
	}
	if store != home {
		access, err := engines.UserStoreAccess(tenantID, r.Header.Get("Resolved-User-ID"))
		if err != nil {
			writeEngineError(w, r, err, http.StatusInternalServerError)
			return
		}
		if !access.Allows(store) {
			writeAPIErrorGeneric(w, r, http.StatusForbidden, "You do not work at this store.")
			return
		}
	}
	day, err := engines.LoadDayEnd(tenantID, store, func(doctype string) bool {
		ok, _ := checkPermission(tenantID, role, doctype, "read")
		return ok
	})
	if err != nil {
		writeEngineError(w, r, err, http.StatusInternalServerError)
		return
	}
	_ = json.NewEncoder(w).Encode(day)
}
