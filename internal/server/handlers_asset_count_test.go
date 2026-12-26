package server

import (
	"encoding/json"
	"net/http"
	"testing"

	"wholeops_erp/db"
	"wholeops_erp/engines"
)

// 646.13: a count needs the asset grant, belongs to its store, and cannot be
// typed through the plain save.
func TestAssetCountRoutes(t *testing.T) {
	db.InitDB(testConnStr())
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/asset-counts", apiMiddleware(handleAssetCounts))
	mux.HandleFunc("POST /api/v1/asset-counts", apiMiddleware(handleStartAssetCount))
	mux.HandleFunc("GET /api/v1/asset-counts/{id}", apiMiddleware(handleAssetCount))
	mux.HandleFunc("POST /api/v1/asset-counts/{id}/scan", apiMiddleware(handleScanAssetCount))
	mux.HandleFunc("POST /api/v1/asset-counts/{id}/finish", apiMiddleware(handleFinishAssetCount))
	mux.HandleFunc("POST /api/v1/asset-counts/{id}/decide", apiMiddleware(handleDecideAssetCount))
	mux.HandleFunc("POST /api/v1/asset-counts/{id}/cancel", apiMiddleware(handleCancelAssetCount))
	mux.HandleFunc("POST /api/v1/doc/{doctype}", apiMiddleware(handleGenericDoc))
	admin := engines.SignToken("admin", "admin", engines.RoleSuperAdmin, "default", "", currentCredentialVersion("admin"))
	tillUser, cleanup := seedContractUser(t, engines.RoleCashier, "HO")
	defer cleanup()
	till := engines.SignToken(tillUser, tillUser, engines.RoleCashier, "default", "HO", 1)
	call := func(method, path, token string, body interface{}, out interface{}) int {
		rec := doRequest(t, mux.ServeHTTP, method, path, token, body)
		_ = json.Unmarshal(rec.Body.Bytes(), out)
		return rec.Code
	}

	const loc = "T64613-LOC"
	drop := func() {
		db.DB.Exec(`DELETE FROM tenant_default.documents WHERE id = $1 OR (doctype IN ('AssetCount', 'AssetCountScan') AND data->>'location' = $1)`, loc)
	}
	drop()
	defer drop()
	if _, err := db.DB.Exec(`INSERT INTO tenant_default.documents (id, doctype, data, status, created_by)
		VALUES ($1::text, 'Location', jsonb_build_object('code', $1::text, 'name', $1::text, 'type', 'Store'), 'Active', 'system')`, loc); err != nil {
		t.Fatal(err)
	}
	var made map[string]interface{}
	if status := call(http.MethodPost, "/api/v1/asset-counts", admin, map[string]string{"location": loc}, &made); status != 200 {
		t.Fatalf("start: %d %v", status, made)
	}
	id, _ := made["id"].(string)
	for _, c := range [][2]string{{http.MethodGet, ""}, {http.MethodPost, ""}, {http.MethodGet, "/" + id}, {http.MethodPost, "/" + id + "/scan"},
		{http.MethodPost, "/" + id + "/finish"}, {http.MethodPost, "/" + id + "/decide"}, {http.MethodPost, "/" + id + "/cancel"}} {
		var got map[string]interface{}
		if call(c[0], "/api/v1/asset-counts"+c[1], till, map[string]string{"location": loc, "code": "x"}, &got); got["code"] != "GLOBAL-0011" {
			t.Errorf("%s %s without the grant: %v", c[0], c[1], got)
		}
	}
	var got map[string]interface{}
	if status := call(http.MethodPost, "/api/v1/doc/AssetCount", admin, map[string]string{"location": loc, "status": "Closed"}, &got); status != http.StatusForbidden {
		t.Errorf("a typed count: %d %v", status, got)
	}
	if status := call(http.MethodPost, "/api/v1/asset-counts/"+id+"/scan", admin, map[string]string{"code": "T64613-STRAY"}, &got); status != 200 || got["known"] != false {
		t.Errorf("scan: %d %v", status, got)
	}
	if status := call(http.MethodPost, "/api/v1/asset-counts/"+id+"/finish", admin, map[string]string{}, &got); status != 200 || got["status"] != "Second count" {
		t.Errorf("finish: %d %v", status, got)
	}
	var list []map[string]interface{}
	call(http.MethodGet, "/api/v1/asset-counts", admin, nil, &list)
	found := false
	for _, c := range list {
		found = found || c["id"] == id
	}
	if !found {
		t.Errorf("the count is not on the list of %d", len(list))
	}
}
