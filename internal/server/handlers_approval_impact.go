// server: what approving a waiting purchase order does, for the approval drawer.

package server

import (
	"encoding/json"
	"net/http"

	"wholeops_erp/engines"
)

// handleApprovalImpact (item 647.3) answers the "What this order does" rows of
// the approval drawer. It follows the order's own read rule, as the ledger
// preview does (340.16), and adds the vendor's record only for a role that may
// read vendors.
func handleApprovalImpact(w http.ResponseWriter, r *http.Request) {
	tenantID := r.Header.Get("Resolved-Tenant-ID")
	doctype := r.URL.Query().Get("doctype")
	documentID := r.URL.Query().Get("document_id")
	if doctype == "" || documentID == "" {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Query parameters 'doctype' and 'document_id' are required")
		return
	}
	rule, ok := newDocumentReadRule(w, r, tenantID, doctype)
	if !ok {
		return
	}
	docs, err := engines.LoadAttachmentParents(tenantID, doctype, []string{documentID})
	if err != nil {
		writeAPIErrorGeneric(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	doc, found := docs[documentID]
	if !found || !rule.visible(doc.Data) {
		writeAPIError(w, r, "GLOBAL-0011", "")
		return
	}
	role := r.Header.Get("Resolved-Role")
	vendorToo, err := checkPermission(tenantID, role, "Vendor", "read")
	if err != nil {
		writeAPIErrorGeneric(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	rows, err := engines.ApprovalImpact(tenantID, doctype, documentID, role, vendorToo)
	if err != nil {
		writeEngineError(w, r, err, http.StatusInternalServerError)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"rows": rows})
}
