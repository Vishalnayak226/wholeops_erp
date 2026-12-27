package engines

import (
	"encoding/json"
	"fmt"
	"testing"

	"wholeops_erp/db"
)

// Item 672.6: Run heal moves the items a company buys for itself to the
// Company item master under the code they have, and leaves every item that
// holds stock or can be sold where it is.
func TestCompanyItemsHeal(t *testing.T) {
	tenant, schema := healTestTenant(t)
	text := func(v interface{}) string { b, _ := json.Marshal(v); return string(b) }
	item := func(id string, more map[string]interface{}) {
		d := map[string]interface{}{"code": id, "name": id + " name", "category": "T672 Kit", "uom": "PCS", "hsn_code": "8471",
			"tax_treatment": "Taxable", "gst_rate": 18.0, "status": "Active"}
		for k, v := range more {
			d[k] = v
		}
		healSeed(t, schema, "Item", id, d)
	}
	unsold := map[string]interface{}{"stock_tracking": policyLabel(StockNotTracked), "sellability": policyLabel(SellNot),
		"accounting_treatment": policyLabel(AccountingExpense), "expense_account": "5180"}
	item("T672-LAP", map[string]interface{}{"item_type": ItemTypeFixedAsset, "sale_price": 0})
	item("T672-DESK", map[string]interface{}{"item_type": ItemTypeFixedAsset, "status": "Inactive"})
	item("T672-PEN", unsold)
	item("T672-TAPE", unsold)                    // never bought for company use
	item("T672-SHIRT", nil)                      // stock, though someone put it on a Company use order
	item("T672-SERVICE", map[string]interface{}{ // no stock, but sold
		"stock_tracking": policyLabel(StockNotTracked), "sellability": policyLabel(SellNormal)})
	healSeed(t, schema, "Asset", "T672-AST", map[string]interface{}{"code": "T672-AST", "item_code": "T672-LAP", "useful_life_years": 4})
	healSeed(t, schema, "PurchaseOrder", "T672-PO", map[string]interface{}{"code": "T672-PO", "po_kind": poKindCompanyUse, "items": text([]map[string]interface{}{
		{"sku": "T672-PEN", "qty": 10, "rate": 5}, {"sku": "T672-SHIRT", "qty": 1, "rate": 300}, {"sku": "T672-SERVICE", "qty": 1, "rate": 100}})})
	healSeed(t, schema, "PurchaseOrder", "T672-PO2", map[string]interface{}{"code": "T672-PO2", "items": text([]map[string]interface{}{
		{"sku": "T672-TAPE", "qty": 10, "rate": 5}})})

	st, recs, err := HealRecords(tenant, healCompanyItems)
	if err != nil {
		t.Fatalf("HealRecords: %v", err)
	}
	want := map[string]string{"T672-LAP": "Asset · 4 years", "T672-DESK": "Asset · no life yet", "T672-PEN": companyKindUsedUp}
	if st.Status != HealStatusWaiting || st.Count != len(want) || len(recs) != len(want) {
		t.Fatalf("want %d items waiting, got %+v %+v", len(want), st, recs)
	}
	for _, r := range recs {
		if r.Proposed != want[r.ID] {
			t.Errorf("%s becomes %q, want %q", r.ID, r.Proposed, want[r.ID])
		}
	}

	res, err := RunHeal(tenant, healCompanyItems, "tester", nil)
	if err != nil || res.Fixed != len(want) {
		t.Fatalf("RunHeal: %+v, %v", res, err)
	}
	read := func(id string) (doctype string, d map[string]interface{}) {
		var raw string
		if err := db.DB.QueryRow(fmt.Sprintf(`SELECT doctype, data::text FROM %s.documents WHERE id = $1`, schema), id).Scan(&doctype, &raw); err != nil {
			t.Fatalf("read %s: %v", id, err)
		}
		json.Unmarshal([]byte(raw), &d)
		return doctype, d
	}
	for _, id := range []string{"T672-TAPE", "T672-SHIRT", "T672-SERVICE"} {
		if doctype, _ := read(id); doctype != "Item" {
			t.Errorf("%s was moved to %s", id, doctype)
		}
	}
	doctype, lap := read("T672-LAP")
	if doctype != CompanyItemDoctype || strField(lap, "code") != "T672-LAP" || strField(lap, "kind") != companyKindAsset ||
		numFromInterface(lap["useful_life_years"]) != 4 || strField(lap, "hsn_code") != "8471" || lap["item_type"] != nil {
		t.Errorf("the laptop became %s %v", doctype, lap)
	}
	if _, desk := read("T672-DESK"); strField(desk, "status") != "Inactive" {
		t.Errorf("an inactive item came across as %v", desk)
	}
	if _, pen := read("T672-PEN"); strField(pen, "kind") != companyKindUsedUp || strField(pen, "expense_account_code") != "5180" {
		t.Errorf("the pen became %v", pen)
	}

	// What moved is found under its old code, and passes its new master's rules
	// once it has a life.
	it, err := ResolveItemBySKU(tenant, "T672-LAP")
	if err != nil || !it.Company {
		t.Errorf("the laptop is not found as a company item: %+v, %v", it, err)
	}
	if err := validateCompanyItemRules(tenant, lap); err != nil {
		t.Errorf("the laptop does not pass the company item rules: %v", err)
	}
	if again, err := RunHeal(tenant, healCompanyItems, "tester", nil); err != nil || !again.AlreadyDone {
		t.Errorf("a second run: %+v, %v", again, err)
	}
}
