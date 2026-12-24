// server: the digital copy of a till bill that its QR opens, where the signed link is the credential.

package server

import (
	"encoding/json"
	"net/http"

	"wholeops_erp/engines"
)

// handleBillCopyPublic (620.3) carries no session: the signed link names one
// bill, and the answer holds nothing about the customer (engines.PublicBill).
func handleBillCopyPublic(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet {
		writeAPIErrorGeneric(w, r, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	v, err := engines.PublicBillView(r.Header.Get("Resolved-Tenant-ID"), r.URL.Query().Get("t"))
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(v)
}
