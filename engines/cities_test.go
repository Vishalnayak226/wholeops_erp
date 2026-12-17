package engines

import (
	"strings"
	"testing"
	"wholeops_erp/db"

	"github.com/lib/pq"
)

// Ask 563: the built-in list is whole and its states are the ERP's own names.
func TestAsk563BuiltInCities(t *testing.T) {
	m := cityMaster()
	if m.err != nil || len(m.list) < 6000 {
		t.Fatalf("%d cities, err %v", len(m.list), m.err)
	}
	for _, c := range m.list {
		if r, ok := ResolveRegion("IN", c.State); !ok || r.Name != c.State {
			t.Fatalf("%s: state %q is not on the State list", c.Name, c.State)
		}
	}
	for name, state := range map[string]string{"Bengaluru": "Karnataka", "Mumbai": "Maharashtra", "Gurugram": "Haryana", "Chennai": "Tamil Nadu", "New Delhi": "Delhi"} {
		if i, ok := m.byKey[name+"|"+state]; !ok || m.list[i].District == "" {
			t.Errorf("%s, %s is missing or has no district", name, state)
		}
	}
	fields := []FieldMeta{{Fieldname: "city", Fieldtype: "Data"}, {Fieldname: "shipping_city", Fieldtype: "Data"}, {Fieldname: "capacity", Fieldtype: "Data"}}
	doc := map[string]interface{}{"city": " navi  MUMBAI", "shipping_city": "Chhota Gaon", "capacity": "surat"}
	applyDocumentCities("IN", fields, doc)
	if doc["city"] != "Navi Mumbai" || doc["shipping_city"] != "Chhota Gaon" || doc["capacity"] != "surat" {
		t.Errorf("spelling: %v", doc)
	}
}

// A client adds a city, switches a built-in one off, and cannot name one twice.
func TestAsk563ClientCities(t *testing.T) {
	spInitDB()
	const tenant = "default"
	schema, err := db.GetTenantSchema(tenant)
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{"TEST-A563-1", "TEST-A563-2"}
	cleanup := func() {
		if _, err := db.DB.Exec(`DELETE FROM `+schema+`.documents WHERE id = ANY($1)`, pq.Array(ids)); err != nil {
			t.Fatal(err)
		}
	}
	cleanup()
	t.Cleanup(cleanup)
	for i, data := range []string{
		`{"name":"Testpuram 563","state":"Karnataka","district":"Mandya","also":"Testoor","status":"Active"}`,
		`{"name":"Surat","state":"Gujarat","builtin":"Surat|Gujarat","status":"Inactive"}`,
	} {
		if _, err := db.DB.Exec(`INSERT INTO `+schema+`.documents (id, doctype, data, status, created_by) VALUES ($1, 'City', $2, 'Active', 'system')`, ids[i], data); err != nil {
			t.Fatal(err)
		}
	}
	list, err := ListCities(tenant, false)
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]int{}
	for _, c := range list {
		found[c.Name+"|"+c.State]++
	}
	if found["Testpuram 563|Karnataka"] != 1 || found["Surat|Gujarat"] != 0 || found["Mumbai|Maharashtra"] != 1 {
		t.Errorf("the client's changes are not over the list: own %d, Surat %d, Mumbai %d",
			found["Testpuram 563|Karnataka"], found["Surat|Gujarat"], found["Mumbai|Maharashtra"])
	}
	rows, total, err := CityPage(tenant, "testoor", "", "", 0, 10)
	if err != nil || total != 1 || len(rows) != 1 || rows[0].ID != ids[0] {
		t.Errorf("search by another name: %v, %d, %v", rows, total, err)
	}
	if rows, _, _ := CityPage(tenant, "surat", "Gujarat", "Inactive", 0, 10); len(rows) != 1 || rows[0].ID != ids[1] {
		t.Errorf("the one switched off: %v", rows)
	}
	for name, p := range map[string]map[string]interface{}{
		"a built-in city":          {"name": "mumbai", "state": "Maharashtra"},
		"the client's own":         {"name": "Testpuram  563", "state": "Karnataka"},
		"a second change to one":   {"name": "Surat City", "state": "Gujarat", "builtin": "Surat|Gujarat"},
		"an unknown built-in city": {"name": "X", "state": "Goa", "builtin": "X|Goa"},
	} {
		if err := validateCityRules(tenant, "", p); err == nil || !strings.Contains(err.Error(), "already") && !strings.Contains(err.Error(), "not a built-in") {
			t.Errorf("%s was accepted: %v", name, err)
		}
	}
	for name, p := range map[string]map[string]interface{}{
		"a new city":            {"name": "Nayapur 563", "state": "Bihar"},
		"a built-in one edited": {"name": "Mumbai", "state": "Maharashtra", "builtin": "Mumbai|Maharashtra", "also": "Bambai"},
	} {
		if err := validateCityRules(tenant, "", p); err != nil {
			t.Errorf("%s was refused: %v", name, err)
		}
	}
	if err := validateCityRules(tenant, ids[0], map[string]interface{}{"name": "Testpuram 563", "state": "Karnataka"}); err != nil {
		t.Errorf("saving a city again was refused: %v", err)
	}
}
