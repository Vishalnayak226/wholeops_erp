package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"testing"
	"time"
	"wholeops_erp/db"
	"wholeops_erp/engines"
)

// 618.1: the list's field__not filter. The Purchase Orders page asks for
// po_kind__not=Company use and the Company use page for po_kind=Company use, so
// a PO with no po_kind at all (every PO raised before Service and Company use
// existed) must stay on the Purchase Orders page; the count must agree with the
// rows; a __not on a field the doctype lacks is refused like any unknown filter.
func TestDocListNotFilter(t *testing.T) {
	db.InitDB(testConnStr())
	tag := fmt.Sprintf("LNF%d", time.Now().UnixNano())
	clean := func() {
		db.DB.Exec(`DELETE FROM tenant_default.documents WHERE doctype = 'PurchaseOrder' AND id LIKE $1`, "%"+tag+"%")
	}
	clean()
	defer clean()

	insert := func(suffix, kind string) {
		t.Helper()
		data := map[string]interface{}{"code": "PO-" + tag + "-" + suffix, "po_number": "PO-" + tag + "-" + suffix, "vendor": tag, "status": "Draft"}
		if kind != "" {
			data["po_kind"] = kind
		}
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec(`INSERT INTO tenant_default.documents (id, doctype, data, status, created_by) VALUES ($1, 'PurchaseOrder', $2, 'Draft', 'admin')`, "PO-"+tag+"-"+suffix, raw); err != nil {
			t.Fatalf("insert %s: %v", suffix, err)
		}
	}
	insert("OLD", "")
	insert("GOODS", "Goods")
	insert("SVC", "Service")
	insert("CPO", "Company use")

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/doc/{doctype}", apiMiddleware(handleGenericDoc))
	admin := engines.SignToken("admin", "admin", engines.RoleSuperAdmin, "default", "HO", currentCredentialVersion("admin"))

	list := func(filter url.Values) (string, string) {
		t.Helper()
		filter.Set("q", tag)
		filter.Set("count", "true")
		rec := doRequest(t, mux.ServeHTTP, http.MethodGet, "/api/v1/doc/PurchaseOrder?"+filter.Encode(), admin, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("list %v: %d %s", filter, rec.Code, rec.Body.String())
		}
		var rows []map[string]interface{}
		if err := json.Unmarshal(rec.Body.Bytes(), &rows); err != nil {
			t.Fatalf("list %v: %v", filter, err)
		}
		ids := make([]string, len(rows))
		for i, r := range rows {
			ids[i] = strings.TrimPrefix(fmt.Sprint(r["id"]), "PO-"+tag+"-")
		}
		sort.Strings(ids)
		return strings.Join(ids, ","), rec.Header().Get("X-Total-Count")
	}

	if got, total := list(url.Values{"po_kind__not": {"Company use"}}); got != "GOODS,OLD,SVC" || total != "3" {
		t.Errorf("po_kind__not=Company use: got %q (total %s), want GOODS,OLD,SVC (3) - a PO with no type must stay on the Purchase Orders page", got, total)
	}
	if got, total := list(url.Values{"po_kind": {"Company use"}}); got != "CPO" || total != "1" {
		t.Errorf("po_kind=Company use: got %q (total %s), want CPO (1)", got, total)
	}
	if got, _ := list(url.Values{"po_kind__not": {"Company use"}, "status": {"Draft"}}); got != "GOODS,OLD,SVC" {
		t.Errorf("__not with another filter: got %q, want GOODS,OLD,SVC", got)
	}
	if rec := doRequest(t, mux.ServeHTTP, http.MethodGet, "/api/v1/doc/PurchaseOrder?no_such_field__not=x", admin, nil); rec.Code == http.StatusOK {
		t.Errorf("a __not on a field PurchaseOrder lacks must be refused, got %d", rec.Code)
	}
}
