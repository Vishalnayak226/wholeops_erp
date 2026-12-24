package server

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"wholeops_erp/db"
	"wholeops_erp/engines"
)

// Stage 139.3: doc-find names the record type holding a number - and only to
// a session that could open that record itself. Anything else, including a
// number held at a store the session cannot see, is "not found".
func TestStage139DocFindAnswersOnlyWhatTheSessionCanOpen(t *testing.T) {
	db.InitDB(testConnStr())
	const id = "T139/HO/26-27/00042"
	db.DB.Exec(`DELETE FROM tenant_default.documents WHERE id = $1`, id)
	defer db.DB.Exec(`DELETE FROM tenant_default.documents WHERE id = $1`, id)
	if _, err := db.DB.Exec(`INSERT INTO tenant_default.documents (id, doctype, data, status, created_by) VALUES ($1, 'SalesInvoice', $2, 'Draft', 'admin')`,
		id, `{"invoice_number":"T139/HO/26-27/00042","customer":"T139 Customer","location":"HO","total_amount":10}`); err != nil {
		t.Fatalf("seed: %v", err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/doc-find", apiMiddleware(handleDocFind))
	find := func(token, number string) (int, map[string]string) {
		rec := doRequest(t, mux.ServeHTTP, http.MethodGet, "/api/v1/doc-find?id="+url.QueryEscape(number), token, nil)
		var body map[string]string
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		return rec.Code, body
	}

	admin := engines.SignToken("admin", "admin", engines.RoleSuperAdmin, "default", "HO", currentCredentialVersion("admin"))
	if code, body := find(admin, id); code != http.StatusOK || body["doctype"] != "SalesInvoice" || body["id"] != id {
		t.Fatalf("Super Admin finding %s: %d %v, want 200 SalesInvoice", id, code, body)
	}
	if code, _ := find(admin, "T139/NO/SUCH/1"); code != http.StatusNotFound {
		t.Errorf("an unknown number: %d, want 404", code)
	}

	// A voucher keeps an internal id: its printed number finds it (648.3).
	const jv = "JV-T648-1"
	db.DB.Exec(`DELETE FROM tenant_default.documents WHERE id = $1`, jv)
	defer db.DB.Exec(`DELETE FROM tenant_default.documents WHERE id = $1`, jv)
	if _, err := db.DB.Exec(`INSERT INTO tenant_default.documents (id, doctype, data, status, created_by) VALUES ($1, 'JournalVoucher', $2, 'Draft', 'admin')`,
		jv, `{"code":"JV/T648/000042","voucher_number":"JV/T648/000042","location":"HO"}`); err != nil {
		t.Fatalf("seed voucher: %v", err)
	}
	for _, typed := range []string{jv, "JV/T648/000042", "jv/t648/000042"} {
		if code, body := find(admin, typed); code != http.StatusOK || body["doctype"] != "JournalVoucher" || body["id"] != jv {
			t.Errorf("finding voucher by %s: %d %v, want 200 with its id %s", typed, code, body, jv)
		}
	}

	here, cleanHere := seedStage47User(t, engines.RoleStoreManager, "HO")
	defer cleanHere()
	if code, body := find(stage47Token(here, engines.RoleStoreManager, "HO"), id); code != http.StatusOK || body["doctype"] != "SalesInvoice" {
		t.Errorf("a Store Manager at the invoice's own store: %d %v, want 200", code, body)
	}
	till, cleanTill := seedStage47User(t, engines.RoleCashier, "HO")
	defer cleanTill()
	if code, _ := find(stage47Token(till, engines.RoleCashier, "HO"), "JV/T648/000042"); code != http.StatusNotFound {
		t.Errorf("a Cashier finding a voucher by its printed number: %d, want 404", code)
	}
	there, cleanThere := seedStage47User(t, engines.RoleStoreManager, "T139X")
	defer cleanThere()
	if code, body := find(stage47Token(there, engines.RoleStoreManager, "T139X"), id); code != http.StatusNotFound || body["doctype"] != "" {
		t.Errorf("a Store Manager at another store: %d %v, want 404 with no record type named", code, body)
	}
}
