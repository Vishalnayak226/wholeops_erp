package engines

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"wholeops_erp/db"
)

// Item 647.5: the same correction on four documents is one row with the record
// to change; fewer, mixed, cancelled or a job's own edits are none; and once the
// record is changed the row is Fixed.
func TestRepeatedCorrections(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID, schema := uniqueLifecycleTenant(t)
	if _, err := ProvisionTenantSchema(tenantID, schema, "0.1.0-test"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { dropLifecycleTenant(tenantID, schema) })
	type kv = map[string]interface{}
	add := func(id, doctype, status string, data kv) {
		t.Helper()
		b, _ := json.Marshal(data)
		if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, status, data, created_by) VALUES ($1,$2,$3,$4,'system')`, schema), id, doctype, status, string(b)); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
	}
	day := func(back int) string { return time.Now().AddDate(0, 0, -back).Format("2006-01-02") }
	edit := func(doctype, id, who string, back int, field string, old, now interface{}) {
		t.Helper()
		b, _ := json.Marshal(kv{field: kv{"old": old, "new": now}})
		var spaced string // the database writes the change as jsonb text
		if err := db.DB.QueryRow(`SELECT $1::jsonb::text`, string(b)).Scan(&spaced); err != nil {
			t.Fatal(err)
		}
		if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.audit_logs (user_id, action, status, details, entity_type, entity_id, created_at)
			VALUES ($1, $2, 'SUCCESS', $3, $4, $5, now() - make_interval(days => $6))`, schema),
			who, "UPDATE_"+doctype, "Fields changed: "+spaced+" for Document ID: "+id, doctype, id, back); err != nil {
			t.Fatal(err)
		}
	}
	add("V1", "Vendor", "Active", kv{"code": "V1", "name": "Mehta Mills", "payment_term": "N30"})
	add("V2", "Vendor", "Active", kv{"code": "V2", "name": "Rao Threads"})
	add("C1", "Customer", "Active", kv{"code": "C1", "name": "Anil Stores"})
	add("PT30", "PaymentTerm", "Active", kv{"code": "N30", "name": "Net 30", "net_days": 30})
	add("PT45", "PaymentTerm", "Active", kv{"code": "N45", "name": "Net 45", "net_days": 45})
	bill := func(id, vendor, status, who string, back, from, to int) {
		add(id, "VendorInvoice", status, kv{"vendor_id": vendor, "invoice_date": day(50), "due_date": day(50 - to)})
		edit("VendorInvoice", id, who, back, "due_date", day(50-from), day(50-to))
	}
	for i := 1; i <= 4; i++ {
		bill(fmt.Sprintf("B%d", i), "V1", "Pending", "asha", 10-i, 30, 45)
		bill(fmt.Sprintf("J%d", i), "V2", "Pending", "system:billing", 5, 30, 45) // a job's edits
		ord := fmt.Sprintf("SO%d", i)
		add(ord, "SalesOrder", "Draft", kv{"customer_id": "C1", "payment_term": "N45"})
		edit("SalesOrder", ord, "ravi", 4, "payment_term", "N30", "N45")
		po := fmt.Sprintf("PO%d", i)
		add(po, "PurchaseOrder", "Draft", kv{"vendor": "V1"})
		edit("PurchaseOrder", po, "asha", 3, "items", `[{"sku":"S1","rate":100,"qty":5},{"sku":"S2","rate":50}]`, `[{"sku":"S1","rate":112,"qty":9},{"sku":"S2","rate":50}]`)
		add(fmt.Sprintf("SP%d", i), "SupplyProposal", "Reviewed", kv{"location": "ST1", "sku": "S9", "original_qty": 6, "suggested_qty": 12, "approved_qty": 12,
			"overridden": true, "reviewed_by": "asha", "reviewed_at": time.Now().AddDate(0, 0, -i).Format(time.RFC3339)})
	}
	bill("B1b", "V1", "Cancelled", "asha", 2, 30, 45) // cancelled: not counted
	// Edited twice, and put back: no correction.
	bill("BACK", "V1", "Pending", "asha", 6, 30, 45)
	edit("VendorInvoice", "BACK", "asha", 5, "due_date", day(5), day(20))
	// Three only: too few.
	for i := 1; i <= 3; i++ {
		bill(fmt.Sprintf("F%d", i), "V2", "Pending", "asha", 5, 30, 60)
	}

	run := func(show string) map[string]map[string]interface{} {
		t.Helper()
		rows, err := repeatedCorrectionsReport(tenantID, map[string]string{"show": show})
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]map[string]interface{}{}
		for _, r := range rows {
			out[r["correction"].(string)] = r
		}
		return out
	}
	const due, term, rate, qty = "Bill due date · Mehta Mills · later", "Order payment term · Anil Stores · N45", "Order rate · Mehta Mills · S1 · up", "Suggested quantity · S9 · ST1 · up"
	got := run("")
	want := map[string][4]string{
		due:  {"Payment term: Net 45", "Vendor", "V1", "later, to 45 days"},
		term: {"Payment term: N45", "Customer", "C1", "to N45"},
		rate: {"Price agreement at 112.00", "Vendor", "V1", "up, to 112.00"},
		qty:  {"Min order qty 12", "", "", "up, to 12"},
	}
	if len(got) != len(want) {
		t.Fatalf("%d rows, want %d: %+v", len(got), len(want), got)
	}
	for key, w := range want {
		r := got[key]
		if r == nil || r["do"] != w[0] || r["fix_doctype"] != w[1] || r["fix_id"] != w[2] || r["usual"] != w[3] || r["cases"] != 4 || r["state"] != correctionToDo {
			t.Errorf("%s: %+v, want %v", key, r, w)
		}
	}
	cases, err := repeatedCorrectionCases(tenantID, due, map[string]string{})
	if err != nil || len(cases) != 4 || cases[0]["record_id"] != "B4" || cases[0]["old"] != day(20) || cases[0]["new"] != day(5) {
		t.Errorf("the bills behind it: %v %+v", err, cases)
	}

	// The fixes are made: each row says so.
	set := func(id string, patch kv) {
		b, _ := json.Marshal(patch)
		if _, err := db.DB.Exec(fmt.Sprintf(`UPDATE %s.documents SET data = data || $2::jsonb, updated_by = 'asha', updated_at = now() WHERE id = $1`, schema), id, string(b)); err != nil {
			t.Fatal(err)
		}
	}
	set("V1", kv{"payment_term": "N45"})
	set("C1", kv{"payment_term": "N45"})
	add("AG1", "PriceListVersion", "Approved", kv{"vendor": "V1", "effective_from": day(0), "items": `[{"sku":"S1","price":112}]`})
	add("RP1", "ReorderPointConfig", "Active", kv{"code": "RP1", "item": "S9", "location_code": "ST1", "min_order_qty": 12})
	if left := run(""); len(left) != 0 {
		t.Errorf("still to do after the fixes: %+v", left)
	}
	fixed := run(correctionFixed)
	if len(fixed) != 4 || fixed[rate]["fix_id"] != "AG1" || fixed[qty]["fix_id"] != "RP1" {
		t.Errorf("fixed: %+v", fixed)
	}
	if _, err := repeatedCorrectionsReport(tenantID, map[string]string{"show": "x"}); validationCode(err) != "GLOBAL-0002" {
		t.Errorf("a wrong choice: %v", err)
	}
	def, _ := GetReportDefinition(RepeatedCorrectionsReportID)
	if reportRightAllows(tenantID, def, RoleStoreManager) && !RoleOwnsRight(tenantID, RoleStoreManager, "audit.logs") {
		t.Error("it reads the audit trail: it needs that right")
	}
}

// Left alone for two months with few documents, a row steps back by itself.
func TestRepeatedCorrectionsLeftAlone(t *testing.T) {
	long := time.Now().AddDate(0, 0, -80).Format("2006-01-02")
	c := repeatedCorrection{Shown: long, Cases: make([]correctionCase, 5)}
	if c.state() != correctionLeft {
		t.Errorf("five documents, 80 days: %s", c.state())
	}
	c.Cases = make([]correctionCase, 8)
	if c.state() != correctionToDo {
		t.Errorf("eight documents: %s", c.state())
	}
	c.FixedOn = long
	if c.state() != correctionFixed {
		t.Errorf("fixed: %s", c.state())
	}
}
