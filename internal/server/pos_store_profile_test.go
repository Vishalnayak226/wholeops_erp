package server

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"wholeops_erp/db"
	"wholeops_erp/engines"
)

// 610.2: the till's session check carries its store, so a till role with no
// Read on Location or Legal entity (Store Keeper on minn, 2026-12-20) still
// gets the shop's name and GSTIN for its receipt. Pinned: the store comes for a
// store the user may work at, and never for one they may not (the wrong scope).
func TestPOSSessionCurrentCarriesTheTillStore(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID := "default"
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		t.Fatalf("schema: %v", err)
	}
	const (
		user   = "s610-keeper"
		role   = "S610 Till Role"
		home   = "S610-HOME"
		other  = "S610-OTHER"
		entity = "S610-ENT"
	)
	cleanup := func() {
		db.DB.Exec("DELETE FROM " + schema + ".documents WHERE id LIKE 'S610-%'")
		db.DB.Exec("DELETE FROM "+schema+".users WHERE id = $1", user)
		engines.ResetLiveUserStateCache()
	}
	cleanup()
	defer cleanup()

	ins := func(id, doctype string, data map[string]interface{}) {
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec("INSERT INTO "+schema+".documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, 'Active', 'system')", id, doctype, raw); err != nil {
			t.Fatalf("insert %s: %v", id, err)
		}
	}
	ins(entity, "LegalEntity", map[string]interface{}{"code": entity, "name": "S610 Retail LLP", "gstin": "29AAAAA0000A1Z5", "state": "Karnataka", "status": "Active"})
	ins(home, "Location", map[string]interface{}{"code": home, "name": "S610 HSR Store", "type": "Store", "legal_entity": entity, "status": "Active"})
	ins(other, "Location", map[string]interface{}{"code": other, "name": "S610 Other Store", "type": "Store", "legal_entity": entity, "status": "Active"})
	if _, err := db.DB.Exec("INSERT INTO "+schema+".users (id, username, password_hash, role, status, location_code) VALUES ($1, $1, 'x', $2, 'Active', $3)", user, role, home); err != nil {
		t.Fatalf("user: %v", err)
	}

	ask := func(location string) map[string]json.RawMessage {
		r := httptest.NewRequest("GET", "/api/v1/pos/session/current?location="+location, nil)
		r.Header.Set("Resolved-Tenant-ID", tenantID)
		r.Header.Set("Resolved-Username", user)
		r.Header.Set("Resolved-User-ID", user)
		w := httptest.NewRecorder()
		handlePOSSessionCurrent(w, r)
		var out map[string]json.RawMessage
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil {
			t.Fatalf("%s: %d %s", location, w.Code, w.Body.String())
		}
		return out
	}

	t.Run("the user's own store comes with its name and GSTIN", func(t *testing.T) {
		raw, ok := ask(home)["store"]
		if !ok {
			t.Fatal("no store in the session check for the user's own store")
		}
		var s engines.POSStore
		if err := json.Unmarshal(raw, &s); err != nil {
			t.Fatalf("store: %v", err)
		}
		if s.Name != "S610 HSR Store" || s.GSTIN != "29AAAAA0000A1Z5" || s.EntityName != "S610 Retail LLP" || s.State != "Karnataka" {
			t.Errorf("store = %+v, want the shop's name and its entity's GSTIN", s)
		}
		if !s.Registered || !s.Sellable || s.Type != "Store" {
			t.Errorf("store = %+v, want a registered selling Store", s)
		}
	})

	t.Run("a store the user may not work at sends nothing", func(t *testing.T) {
		if _, ok := ask(other)["store"]; ok {
			t.Error("the session check named a store outside the user's access")
		}
	})
}
