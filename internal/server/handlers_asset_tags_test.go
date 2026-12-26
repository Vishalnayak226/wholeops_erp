package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"wholeops_erp/db"
	"wholeops_erp/engines"
)

// Item 646.12: the tag routes need the assets grant, and a tag scanned at the
// till says "Store equipment" instead of "no item".
func TestAssetTagRoutesAndTillScan(t *testing.T) {
	db.InitDB(testConnStr())
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/assets/lookup", apiMiddleware(handleAssetLookup))
	mux.HandleFunc("POST /api/v1/assets/tags", apiMiddleware(handleAssetTags))
	mux.HandleFunc("POST /api/v1/assets/{id}/retag", apiMiddleware(handleRetagAsset))
	mux.HandleFunc("GET /api/v1/store-app/item", apiMiddleware(handleStoreAppItem))
	admin := engines.SignToken("admin", "admin", engines.RoleSuperAdmin, "default", "", currentCredentialVersion("admin"))
	tillUser, cleanup := seedContractUser(t, engines.RoleCashier, "HO")
	defer cleanup()
	till := engines.SignToken(tillUser, tillUser, engines.RoleCashier, "default", "HO", 1)

	const id = "T64612-CHAIR"
	drop := func() { db.DB.Exec(`DELETE FROM tenant_default.documents WHERE id = $1`, id) }
	drop()
	defer drop()
	if _, err := db.DB.Exec(`INSERT INTO tenant_default.documents (id, doctype, data, status, created_by)
		VALUES ($1::text, 'Asset', jsonb_build_object('code', $1::text, 'category', 'Chair', 'location', 'HO'), 'Capitalised', 'system')`, id); err != nil {
		t.Fatal(err)
	}
	call := func(method, path, token string, body interface{}) (int, map[string]interface{}) {
		rec := doRequest(t, mux.ServeHTTP, method, path, token, body)
		got := map[string]interface{}{}
		_ = json.Unmarshal(rec.Body.Bytes(), &got)
		return rec.Code, got
	}
	for _, c := range [][2]string{{http.MethodGet, "/api/v1/assets/lookup?code=" + id}, {http.MethodPost, "/api/v1/assets/tags"}, {http.MethodPost, "/api/v1/assets/" + id + "/retag"}} {
		if _, got := call(c[0], c[1], till, map[string]interface{}{"ids": []string{id}, "reason": "x"}); got["code"] != "GLOBAL-0011" {
			t.Errorf("%s %s without the grant: %v", c[0], c[1], got)
		}
	}
	if status, got := call(http.MethodPost, "/api/v1/assets/tags", admin, map[string]interface{}{"ids": []string{id}}); status != 200 {
		t.Fatalf("tag: %d %v", status, got)
	}
	var tag string
	db.DB.QueryRow(`SELECT COALESCE(data->>'tag_no', '') FROM tenant_default.documents WHERE id = $1`, id).Scan(&tag)
	if tag == "" {
		t.Fatal("no tag was given")
	}
	status, got := call(http.MethodGet, "/api/v1/store-app/item?code="+strings.ToLower(tag), till, nil)
	if said, _ := got["error"].(string); status != 422 || got["code"] != "ASSET-1731" || !strings.Contains(said, "Store equipment") {
		t.Errorf("tag at the till: %d %v", status, got)
	}
	if status, _ := call(http.MethodGet, "/api/v1/store-app/item?code=NO-SUCH-T64612", till, nil); status != 404 {
		t.Errorf("an unknown code: %d, want 404", status)
	}
}
