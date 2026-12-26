package server

import (
	"encoding/json"
	"net/http"
	"testing"

	"wholeops_erp/db"
	"wholeops_erp/engines"
)

// Item 646.10: the group routes need the vendor bill grant, and a generic save
// cannot write the group itself.
func TestVendorBillGroupRoutesAreGuarded(t *testing.T) {
	db.InitDB(testConnStr())
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/procurement/vendor-bills/open-receipts", apiMiddleware(handleVendorOpenReceipts))
	mux.HandleFunc("POST /api/v1/procurement/vendor-bills", apiMiddleware(handleCreateVendorBill))
	mux.HandleFunc("POST /api/v1/procurement/vendor-bills/match", apiMiddleware(handleMatchVendorBill))
	mux.HandleFunc("POST /api/v1/procurement/vendor-bills/pay", apiMiddleware(handlePayVendorBill))
	mux.HandleFunc("/api/v1/doc/{doctype}", apiMiddleware(handleGenericDoc))
	admin := engines.SignToken("admin", "admin", engines.RoleSuperAdmin, "default", "", currentCredentialVersion("admin"))
	tillUser, cleanup := seedContractUser(t, engines.RoleCashier, "HO")
	defer cleanup()
	till := engines.SignToken(tillUser, tillUser, engines.RoleCashier, "default", "HO", 1)
	code := func(method, path, token string, body interface{}) (int, string) {
		rec := doRequest(t, mux.ServeHTTP, method, path, token, body)
		var got struct {
			Code string `json:"code"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &got)
		return rec.Code, got.Code
	}
	const base = "/api/v1/procurement/vendor-bills"
	for _, c := range []struct {
		method, path string
		body         interface{}
	}{{http.MethodPost, base, map[string]interface{}{"vendor_id": "V1"}}, {http.MethodPost, base + "/match", map[string]string{"bill_group": "x"}},
		{http.MethodPost, base + "/pay", map[string]string{"bill_group": "x"}}, {http.MethodGet, base + "/open-receipts?vendor=V1", nil}} {
		if _, got := code(c.method, c.path, till, c.body); got != "GLOBAL-0011" {
			t.Errorf("%s %s without the grant: %q, want GLOBAL-0011", c.method, c.path, got)
		}
		if _, got := code(c.method, c.path, admin, c.body); got != "VENDOR-0313" {
			t.Errorf("%s %s for nothing real: %q, want VENDOR-0313", c.method, c.path, got)
		}
	}
	const number = "T64610-TYPED"
	drop := func() {
		db.DB.Exec(`DELETE FROM tenant_default.documents WHERE doctype = 'VendorInvoice' AND data->>'invoice_number' = $1`, number)
	}
	drop()
	defer drop()
	code(http.MethodPost, "/api/v1/doc/VendorInvoice", admin, map[string]interface{}{"invoice_number": number, "vendor_id": "V1", "invoice_amount": 5, "bill_group": "VBG:x", "status": "Draft"})
	var typed int
	db.DB.QueryRow(`SELECT count(*) FROM tenant_default.documents WHERE doctype = 'VendorInvoice' AND data->>'invoice_number' = $1 AND COALESCE(data->>'bill_group','') <> ''`, number).Scan(&typed)
	if typed != 0 {
		t.Error("a typed bill joined a group")
	}
}
