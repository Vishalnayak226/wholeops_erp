package engines

import (
	"encoding/json"
	"strings"
	"testing"
	"wholeops_erp/db"
)

// 553.1, 553.2: a new client's first store, imported, becomes its administrator's
// home store and fits the untouched number series to the 16-character cap. A
// later store moves nobody, and a series saved or used keeps its digits.
func TestFirstStoreSetsHomeStoreAndUnusedSeries(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID, schemaName := uniqueLifecycleTenant(t)
	defer dropLifecycleTenant(tenantID, schemaName)
	if _, err := ProvisionTenantSchema(tenantID, schemaName, "0.1.0-test"); err != nil {
		t.Fatalf("ProvisionTenantSchema: %v", err)
	}
	exec := func(q string, args ...interface{}) {
		t.Helper()
		if _, err := db.DB.Exec(strings.ReplaceAll(q, "{s}", schemaName), args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	home := func() (code string) {
		t.Helper()
		if err := db.DB.QueryRow(`SELECT location_code FROM ` + schemaName + `.users WHERE id = 'admin'`).Scan(&code); err != nil {
			t.Fatal(err)
		}
		return code
	}
	digits := func(docType string) (n int) {
		t.Helper()
		if err := db.DB.QueryRow(`SELECT padding_width FROM `+schemaName+`.prefix_configs WHERE doc_type = $1`, docType).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	importStore := func(code, short string) {
		t.Helper()
		res, err := BulkImportCSV(tenantID, "Location", strings.NewReader(
			"code,name,type,status,legal_entity,short_code\n"+code+","+code+" Shop,Store,Active,LE1,"+short+"\n"), "admin", "Admin", false)
		if err != nil {
			t.Fatal(err)
		}
		if len(res.CreatedIDs) != 1 || len(res.Errors) != 0 {
			t.Fatalf("import of %s: created %v, errors %+v", code, res.CreatedIDs, res.Errors)
		}
	}

	// A new client copies the default tenant's series, which other tests on a
	// shared database change; start from the shipped form.
	exec(`UPDATE {s}.prefix_configs SET prefix = doc_type, separator = '/', padding_width = 5, include_store = true,
		year_format = 'FY_COMPACT', reset_frequency = 'ANNUAL', confirmed_at = NULL
		WHERE doc_type IN ('SI', 'DN', 'OB', 'CN', 'PO', 'TO')`)
	if home() != defaultHomeStore {
		t.Fatalf("a new client's administrator starts at %s, not %s: the gap this test is about has changed", home(), defaultHomeStore)
	}
	entity, _ := json.Marshal(map[string]interface{}{"code": "LE1", "name": "Test Entity", "status": "Active"})
	exec(`INSERT INTO {s}.documents (id, doctype, data, status, created_by) VALUES ('LE1', 'LegalEntity', $1, 'Active', 'system')`, entity)
	exec(`UPDATE {s}.prefix_configs SET confirmed_at = NOW() WHERE doc_type = 'PO'`)
	exec(`INSERT INTO {s}.sequence_counters (doc_type, store_code, financial_year, current_val) VALUES ('TO', 'HO', '26-27', 7)`)

	// The session signed in before any store exists: it works at HO.
	before, err := ResolveLiveUserState(tenantID, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if got := before.WorkingStore("HO"); got != "HO" {
		t.Errorf("before the first store: working store %q, want HO", got)
	}

	importStore("S00001", "MSH")
	if home() != "S00001" {
		t.Errorf("the administrator's home store is %s, want the first store S00001", home())
	}
	after, err := ResolveLiveUserState(tenantID, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if got := after.WorkingStore("HO"); got != "S00001" {
		t.Errorf("a session that still claims HO works at %q, want S00001", got)
	}
	for docType, want := range map[string]int{"SI": 4, "DN": 4, "OB": 4, "CN": 4, "PO": 5, "TO": 5} {
		if got := digits(docType); got != want {
			t.Errorf("%s has %d digits after a store with a three-letter code, want %d", docType, got, want)
		}
	}
	number, err := GenerateSequence(tenantID, "SI", "S00001", "26-27")
	if err != nil {
		t.Fatal(err)
	}
	if len(number) > gstNumberMaxLength || !strings.HasPrefix(number, "SI/MSH/") {
		t.Errorf("the first sales invoice number is %q (%d characters), want SI/MSH/... of at most %d", number, len(number), gstNumberMaxLength)
	}

	// The second store: nobody moves, the used SI series stays, an unused one fits it.
	importStore("S00002", "MAIN")
	if home() != "S00001" {
		t.Errorf("a second store moved the administrator to %s", home())
	}
	if digits("SI") != 4 {
		t.Errorf("SI has issued a number, yet it went to %d digits", digits("SI"))
	}
	if digits("OB") != 3 {
		t.Errorf("OB is unused and has %d digits at a four-letter store, want 3", digits("OB"))
	}
}
