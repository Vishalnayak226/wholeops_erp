// Checks who may ask Guide about a record, and that each person reads only their own learning (ask 648).

package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"wholeops_erp/db"
	"wholeops_erp/engines"
)

func TestGuideRoutesKeepToTheirReader(t *testing.T) {
	db.InitDB(testConnStr())
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/guide/why", apiMiddleware(handleGuideWhy))
	mux.HandleFunc("GET /api/v1/guide/catalog", apiMiddleware(handleGuideCatalog))
	mux.HandleFunc("GET /api/v1/guide/me", apiMiddleware(handleGuideMeGet))
	mux.HandleFunc("POST /api/v1/guide/me", apiMiddleware(handleGuideMeSave))
	mux.HandleFunc("DELETE /api/v1/guide/me", apiMiddleware(handleGuideMeForget))

	clean := func() {
		db.DB.Exec(`DELETE FROM tenant_default.documents WHERE id LIKE 'TEST648S%'`)
		db.DB.Exec(`DELETE FROM tenant_default.guide_signals WHERE target LIKE 'Test648S%'`)
	}
	clean()
	t.Cleanup(clean)
	if _, err := db.DB.Exec(`INSERT INTO tenant_default.documents (id, doctype, data, status, created_by)
		VALUES ('TEST648S-JV', 'JournalVoucher', '{"voucher_date":"2026-12-01","lines":"[]"}', 'Draft', 'admin')`); err != nil {
		t.Fatal(err)
	}
	admin := engines.SignToken("admin", "admin", engines.RoleSuperAdmin, "default", "HO", currentCredentialVersion("admin"))
	user, drop := seedStage47User(t, engines.RoleCashier, "HO")
	t.Cleanup(func() {
		db.DB.Exec(`DELETE FROM tenant_default.guide_signals WHERE user_id = $1`, user)
		db.DB.Exec(`DELETE FROM tenant_default.guide_progress WHERE user_id = $1`, user)
		drop()
	})
	cashier := stage47Token(user, engines.RoleCashier, "HO")

	why := "/api/v1/guide/why?doctype=JournalVoucher&id="
	if rec := doRequest(t, mux.ServeHTTP, http.MethodGet, why+"TEST648S-JV", admin, nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"lines"`) {
		t.Fatalf("the administrator: %d %s", rec.Code, rec.Body.String())
	}
	// A cashier has no vouchers: theirs is the same answer as for one that is not there.
	hidden := doRequest(t, mux.ServeHTTP, http.MethodGet, why+"TEST648S-JV", cashier, nil)
	absent := doRequest(t, mux.ServeHTTP, http.MethodGet, why+"TEST648S-NONE", cashier, nil)
	if hidden.Code != http.StatusNotFound || absent.Code != http.StatusNotFound {
		t.Errorf("a cashier asking about a voucher: %d, a missing one %d", hidden.Code, absent.Code)
	}
	if rec := doRequest(t, mux.ServeHTTP, http.MethodGet, why, admin, nil); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("no record named: %d", rec.Code)
	}
	if rec := doRequest(t, mux.ServeHTTP, http.MethodGet, "/api/v1/guide/catalog", cashier, nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "sales.return") {
		t.Errorf("the catalogue: %d", rec.Code)
	}

	save := map[string]interface{}{"signals": []map[string]interface{}{{"kind": "done", "target": "Test648S x"}}, "key": "week", "data": map[string]bool{"a": true}}
	if rec := doRequest(t, mux.ServeHTTP, http.MethodPost, "/api/v1/guide/me", cashier, save); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"kept":1`) {
		t.Fatalf("keeping an outcome: %d %s", rec.Code, rec.Body.String())
	}
	mine := func(token string) (out engines.GuideMine) {
		rec := doRequest(t, mux.ServeHTTP, http.MethodGet, "/api/v1/guide/me", token, nil)
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%d %s", rec.Code, rec.Body.String())
		}
		return out
	}
	if m := mine(cashier); len(m.Mine) != 1 || len(m.Progress) != 1 {
		t.Errorf("their own: %+v", m)
	}
	for _, target := range mine(admin).Mine {
		if target == "Test648S x" {
			t.Error("another person's choice was shown")
		}
	}
	if rec := doRequest(t, mux.ServeHTTP, http.MethodPost, "/api/v1/guide/me", cashier, map[string]interface{}{"key": "nope", "data": map[string]int{"a": 1}}); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("an unknown key: %d", rec.Code)
	}
	if rec := doRequest(t, mux.ServeHTTP, http.MethodDelete, "/api/v1/guide/me", cashier, nil); rec.Code != http.StatusOK {
		t.Errorf("forgetting: %d", rec.Code)
	}
	if m := mine(cashier); len(m.Mine) != 0 || len(m.Progress) != 0 {
		t.Errorf("after forgetting: %+v", m)
	}
}
