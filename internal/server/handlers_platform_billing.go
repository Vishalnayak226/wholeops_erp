// server: the platform operator's own bills to clients (ask 626), for a platform operator only.

package server

import (
	"encoding/json"
	"net/http"
	"strconv"

	"wholeops_erp/engines"
)

// platformBillingBodyLimit is far above the largest bill (50 charges).
const platformBillingBodyLimit = 256 << 10

// readPlatformBilling reads a JSON body for these routes, after the operator
// check every one of them makes first.
func readPlatformBilling(w http.ResponseWriter, r *http.Request, into interface{}) bool {
	if !requirePlatformOperator(w, r) {
		return false
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, platformBillingBodyLimit)).Decode(into); err != nil {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Invalid request body")
		return false
	}
	return true
}

func writePlatformBilling(w http.ResponseWriter, r *http.Request, v interface{}, err error) {
	if err != nil {
		writeEngineError(w, r, err, http.StatusInternalServerError)
		return
	}
	_ = json.NewEncoder(w).Encode(v)
}

func platformBillingID(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id
}

// GET /api/v1/platform/billing/profile
func handlePlatformBillingProfile(w http.ResponseWriter, r *http.Request) {
	if !requirePlatformOperator(w, r) {
		return
	}
	p, err := engines.GetPlatformBillingProfile()
	writePlatformBilling(w, r, map[string]interface{}{"profile": p, "states": engines.IndianStateNames(), "modes": engines.PlatformPaymentModes}, err)
}

// POST /api/v1/platform/billing/profile
func handleSavePlatformBillingProfile(w http.ResponseWriter, r *http.Request) {
	var p engines.PlatformBillingProfile
	if !readPlatformBilling(w, r, &p) {
		return
	}
	saved, err := engines.SavePlatformBillingProfile(p, operatorTenant(r), r.Header.Get("Resolved-Username"))
	writePlatformBilling(w, r, saved, err)
}

// GET /api/v1/platform/billing/clients
func handlePlatformBillClients(w http.ResponseWriter, r *http.Request) {
	if !requirePlatformOperator(w, r) {
		return
	}
	clients, err := engines.PlatformBillClients()
	writePlatformBilling(w, r, clients, err)
}

// GET /api/v1/platform/billing/clients/{tenant} - a client on this ERP, from
// its own Legal Entity.
func handlePlatformBillClient(w http.ResponseWriter, r *http.Request) {
	if !requirePlatformOperator(w, r) {
		return
	}
	target, ok := platformTargetTenant(w, r)
	if !ok {
		return
	}
	writePlatformBilling(w, r, engines.PlatformBillClientDetails(target), nil)
}

// GET /api/v1/platform/billing/bills?view=due|paid|cancelled&q=&offset=
func handlePlatformBills(w http.ResponseWriter, r *http.Request) {
	if !requirePlatformOperator(w, r) {
		return
	}
	q := r.URL.Query()
	offset, _ := strconv.Atoi(q.Get("offset"))
	page, err := engines.ListPlatformBills(q.Get("view"), q.Get("q"), offset)
	writePlatformBilling(w, r, page, err)
}

// GET /api/v1/platform/billing/bills/{id}
func handlePlatformBill(w http.ResponseWriter, r *http.Request) {
	if !requirePlatformOperator(w, r) {
		return
	}
	bill, err := engines.GetPlatformBill(platformBillingID(r))
	writePlatformBilling(w, r, bill, err)
}

// POST /api/v1/platform/billing/bills
func handleCreatePlatformBill(w http.ResponseWriter, r *http.Request) {
	var in engines.PlatformBillInput
	if !readPlatformBilling(w, r, &in) {
		return
	}
	bill, err := engines.CreatePlatformBill(in, operatorTenant(r), r.Header.Get("Resolved-Username"))
	writePlatformBilling(w, r, bill, err)
}

// POST /api/v1/platform/billing/bills/{id}/payments
func handleAddPlatformBillPayment(w http.ResponseWriter, r *http.Request) {
	var in engines.PlatformPaymentInput
	if !readPlatformBilling(w, r, &in) {
		return
	}
	bill, err := engines.AddPlatformBillPayment(platformBillingID(r), in, operatorTenant(r), r.Header.Get("Resolved-Username"))
	writePlatformBilling(w, r, bill, err)
}

type platformCancelRequest struct {
	Reason string `json:"reason"`
}

// POST /api/v1/platform/billing/bills/{id}/cancel
func handleCancelPlatformBill(w http.ResponseWriter, r *http.Request) {
	var in platformCancelRequest
	if !readPlatformBilling(w, r, &in) {
		return
	}
	bill, err := engines.CancelPlatformBill(platformBillingID(r), in.Reason, operatorTenant(r), r.Header.Get("Resolved-Username"))
	writePlatformBilling(w, r, bill, err)
}

// POST /api/v1/platform/billing/payments/{id}/cancel
func handleCancelPlatformBillPayment(w http.ResponseWriter, r *http.Request) {
	var in platformCancelRequest
	if !readPlatformBilling(w, r, &in) {
		return
	}
	bill, err := engines.CancelPlatformBillPayment(platformBillingID(r), in.Reason, operatorTenant(r), r.Header.Get("Resolved-Username"))
	writePlatformBilling(w, r, bill, err)
}
