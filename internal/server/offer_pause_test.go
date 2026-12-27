package server

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"wholeops_erp/db"
	"wholeops_erp/engines"
)

// TestOfferPauseAndResume (690.1, 690.2): the Offer list's own save, sent as
// view-documents.js sends it. A paused offer stops at the till and in Try it,
// keeps every other field, comes back on Resume, and a row changed since the
// list was read is refused. While it runs, trying it counts it once.
func TestOfferPauseAndResume(t *testing.T) {
	db.InitDB(testConnStr())
	const tenantID, sku = "default", "T690-SKU"
	schema, _ := db.GetTenantSchema(tenantID)
	clean := func() {
		db.DB.Exec("DELETE FROM "+schema+".documents WHERE doctype = 'Offer' AND data->>'scope_value' = $1", sku)
	}
	clean()
	defer clean()

	call := func(method, id string, body map[string]interface{}) (int, []byte) {
		path := "/api/v1/doc/Offer"
		if id != "" {
			path += "/" + url.PathEscape(id)
		} else if method == "GET" {
			path += "?limit=500&q=T690"
		}
		raw, _ := json.Marshal(body)
		r := httptest.NewRequest(method, path, strings.NewReader(string(raw)))
		r.SetPathValue("doctype", "Offer")
		r.SetPathValue("id", id)
		r.Header.Set("Resolved-Tenant-ID", tenantID)
		r.Header.Set("Resolved-Role", engines.RoleSuperAdmin)
		r.Header.Set("Resolved-User-ID", "admin")
		r.Header.Set("Resolved-Username", "admin")
		r.Header.Set("Resolved-Location", "HO")
		w := httptest.NewRecorder()
		handleGenericDoc(w, r)
		return w.Code, w.Body.Bytes()
	}

	code, raw := call("POST", "", map[string]interface{}{"name": "T690 slabs", "offer_type": "Item Price Slabs", "scope": "SKU List",
		"scope_value": sku, "slabs": "0-5000=300", "slab_basis": "Each piece", "stackable": "Yes", "priority": 10, "status": "Active"})
	var made map[string]interface{}
	if json.Unmarshal(raw, &made); code != 200 {
		t.Fatalf("create: %d %s", code, raw)
	}
	id, _ := made["id"].(string)

	row := func() map[string]interface{} {
		t.Helper()
		code, raw := call("GET", "", nil)
		var rows []map[string]interface{}
		if err := json.Unmarshal(raw, &rows); err != nil {
			t.Fatalf("list: %d %s", code, raw)
		}
		for _, r := range rows {
			if r["id"] == id {
				return r
			}
		}
		t.Fatalf("offer %s is not on the list", id)
		return nil
	}
	flip := func(from map[string]interface{}, to string) (int, []byte) {
		body := map[string]interface{}{"expected_version": from["version"]}
		for k, v := range from {
			if k != "version" && k != "updated_at" {
				body[k] = v
			}
		}
		body["status"] = to
		return call("POST", id, body)
	}
	given := func() float64 {
		t.Helper()
		e, err := engines.EvaluatePOSOffers(tenantID, engines.OfferEvaluationInput{Lines: []engines.OfferCartLine{{Sku: sku, Qty: 1, SalePrice: 2000}}})
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range e.Applied {
			if a.OfferID == id {
				return a.Discount
			}
		}
		return 0
	}

	first := row()
	if got := given(); got != 300 {
		t.Fatalf("the running offer gives %v, want 300", got)
	}
	// 690.1: the open form names its offer, so its saved copy is not a second one.
	tried, err := engines.TryOffer(tenantID, first, []engines.OfferTryLine{{Sku: sku, Qty: 1, SalePrice: 2000}})
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range tried.Others {
		if o.Name == "T690 slabs" {
			t.Errorf("the offer being edited is listed as another offer: %+v", tried.Others)
		}
	}
	if tried.Discount != 300 {
		t.Errorf("Try gives %v off 2000, want 300", tried.Discount)
	}

	if code, raw := flip(first, "Inactive"); code != 200 {
		t.Fatalf("pause: %d %s", code, raw)
	}
	if got := given(); got != 0 {
		t.Errorf("a paused offer gives %v at the till", got)
	}
	// A list still showing the row as it was does not switch it again.
	if code, _ := flip(first, "Active"); code != 409 {
		t.Errorf("a stale row was saved: %d, want 409", code)
	}
	paused := row()
	if code, raw := flip(paused, "Active"); code != 200 {
		t.Fatalf("resume: %d %s", code, raw)
	}
	if got := given(); got != 300 {
		t.Errorf("a resumed offer gives %v, want 300", got)
	}
	last := row()
	for k, v := range first {
		if k == "version" || k == "updated_at" {
			continue
		}
		if a, b := mustJSON(v), mustJSON(last[k]); a != b {
			t.Errorf("pausing and resuming changed %s from %s to %s", k, a, b)
		}
	}
}

func mustJSON(v interface{}) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}

// TestOfferFormNamesItsOffer (690.1): the form's boxes hold no id, so the Try
// must be handed the record's own; without it 300 off 2,000 showed as 600.
func TestOfferFormNamesItsOffer(t *testing.T) {
	for file, wants := range map[string][]string{
		"view-documents.js":  {"const savedID = editingDocID;", "m.attachOfferTry(body, savedID)"},
		"view-offer-form.js": {"function attachOfferTry(body, savedID)", "const offer = savedID ? { id: savedID } : {};"},
	} {
		src := readPublicAsset(t, file)
		for _, want := range wants {
			if !strings.Contains(src, want) {
				t.Errorf("%s no longer has %q: Try would count the offer being edited twice", file, want)
			}
		}
	}
}
