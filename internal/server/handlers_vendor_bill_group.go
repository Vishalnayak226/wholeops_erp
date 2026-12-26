// server: one vendor bill over several receipts (item 646.10), made, matched
// and paid as one from Accounts Payable.

package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"wholeops_erp/engines"
)

// vendorBillScope is the store the caller is held to when picking receipts.
func vendorBillScope(w http.ResponseWriter, r *http.Request) (engines.SessionScope, bool) {
	scope, err := engines.ResolveSessionScope(r.Header.Get("Resolved-Tenant-ID"), "GRN", engines.SessionScope{Role: r.Header.Get("Resolved-Role"), UserID: r.Header.Get("Resolved-User-ID"), LocationCode: r.Header.Get("Resolved-Location")})
	if err != nil {
		writeAPIError(w, r, "GLOBAL-0011", "")
		return scope, false
	}
	return scope, true
}

func handleVendorOpenReceipts(w http.ResponseWriter, r *http.Request) {
	if !expenseBillAllowed(w, r, "read") {
		return
	}
	scope, ok := vendorBillScope(w, r)
	if !ok {
		return
	}
	rows, err := engines.ListOpenReceiptsForVendor(r.Header.Get("Resolved-Tenant-ID"), r.URL.Query().Get("vendor"), scope)
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"receipts": rows})
}

func handleCreateVendorBill(w http.ResponseWriter, r *http.Request) {
	if !expenseBillAllowed(w, r, "create") {
		return
	}
	scope, ok := vendorBillScope(w, r)
	if !ok {
		return
	}
	var req engines.VendorBillGroupInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Fields 'vendor_id', 'invoice_number', 'invoice_date', 'invoice_amount' and 'receipts' are required")
		return
	}
	res, err := engines.CreateVendorBillGroup(r.Header.Get("Resolved-Tenant-ID"), r.Header.Get("Resolved-User-ID"), scope, req)
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(res)
}

// vendorBillGroupBody reads the bill a match or a payment is for.
func vendorBillGroupBody(w http.ResponseWriter, r *http.Request) (string, engines.SettlementOptions, bool) {
	var req struct {
		Group          string `json:"bill_group"`
		SettlementDate string `json:"settlement_date"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Group) == "" {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Field 'bill_group' is required")
		return "", engines.SettlementOptions{}, false
	}
	return strings.TrimSpace(req.Group), engines.SettlementOptions{SettlementDate: strings.TrimSpace(req.SettlementDate)}, true
}

func handleMatchVendorBill(w http.ResponseWriter, r *http.Request) {
	// The same rule as matching one bill: a finance.post role, or one that may update it.
	tenantID, role := r.Header.Get("Resolved-Tenant-ID"), r.Header.Get("Resolved-Role")
	if !engines.HasFullAccess(role) && !engines.RoleMayUseRight(tenantID, role, "finance.post") && !requireUpdate(w, r, "VendorInvoice") {
		return
	}
	group, _, ok := vendorBillGroupBody(w, r)
	if !ok {
		return
	}
	res, err := engines.MatchVendorBillGroup(tenantID, r.Header.Get("Resolved-User-ID"), group)
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(res)
}

func handlePayVendorBill(w http.ResponseWriter, r *http.Request) {
	group, opts, ok := vendorBillGroupBody(w, r)
	if !ok {
		return
	}
	res, paid, err := engines.PayVendorBillGroup(r.Header.Get("Resolved-Tenant-ID"), r.Header.Get("Resolved-User-ID"), group, opts)
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"amount_paid": paid, "bill": res})
}
