// engines: tests that purchase reports show trading only until asked, that every purchase report chose a
// side, and that the heal stamps older receipts and bills.

package engines

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"wholeops_erp/db"
)

// Item 646.5. A new purchase report must either carry the Type filter or say
// in buyingTypeEverything why it keeps both.
func TestPurchaseReportsKeepTradingApart(t *testing.T) {
	for _, def := range ListReportDefinitions() {
		reads := false
		for _, typ := range ReportReadTypes(def) {
			reads = reads || buyingTypeDoctypes[typ]
		}
		if !reads && def.Category != "Procurement" && !buyingTypeReports[def.ID] {
			continue
		}
		has := false
		for _, p := range def.Params {
			has = has || p.Key == buyingTypeKey
		}
		if why := buyingTypeEverything[def.ID]; has == (why != "") {
			t.Errorf("%s: Type filter %v, kept whole because %q - it must be exactly one", def.ID, has, why)
		}
	}
	for id := range buyingTypeReports {
		if _, ok := reportRegistry[id]; !ok {
			t.Errorf("buyingTypeReports names %s, which is no report", id)
		}
	}
	if !strings.HasPrefix(buyingTypeParam.Options, buyingTypeTrading+",") {
		t.Error("the filter's first option is the default and must be Trading")
	}
}

func TestBuyingTypeFilterAndHeal(t *testing.T) {
	db.InitDB(testConnStr())
	const p = "T6465-"
	schema, err := db.GetTenantSchema("default")
	if err != nil {
		t.Fatal(err)
	}
	clean := func() {
		_, _ = db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.documents WHERE id LIKE $1`, schema), p+"%")
	}
	clean()
	defer clean()
	insert := func(doctype, id, status, data string) {
		t.Helper()
		if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, status, data, created_by, updated_by) VALUES ($1, $2, $3, $4, %s, %s)`,
			schema, ownerSQL(schema, "'system'"), ownerSQL(schema, "'system'")), p+id, doctype, status, data); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
	}
	line := `[{\"sku\":\"T6465-X\",\"qty\":2,\"rate\":10}]`
	insert("PurchaseOrder", "PO", "Approved", `{"po_number":"T6465-PO","vendor":"T6465-V","items":"`+line+`"}`)
	insert("PurchaseOrder", "CPO", "Approved", `{"po_number":"T6465-CPO","vendor":"T6465-V","po_kind":"Company use","department":"T6465-D","items":"`+line+`"}`)
	insert("GRN", "G", "Approved", `{"code":"T6465-G","po_id":"T6465-PO","vendor":"T6465-V"}`)
	insert("GRN", "CG", "Approved", `{"code":"T6465-CG","po_id":"T6465-CPO","vendor":"T6465-V"}`)
	insert("PurchaseReturn", "CR", "Approved", `{"code":"T6465-CR","grn_id":"T6465-CG","vendor_id":"T6465-V"}`)
	insert("VendorInvoice", "CB", "Matched", `{"po_id":"T6465-CPO","grn_id":"T6465-CG"}`)

	seen := func(report, kind string) (goods, company bool) {
		t.Helper()
		params := map[string]string{}
		if kind != "" {
			params[buyingTypeKey] = kind
		}
		rows, err := reportRegistry[report].Run("default", params)
		if err != nil {
			t.Fatalf("%s: %v", report, err)
		}
		for _, r := range rows {
			text := fmt.Sprint(r)
			company = company || strings.Contains(text, "T6465-CPO") || strings.Contains(text, "T6465-CG")
			goods = goods || strings.Contains(text, "T6465-PO") || strings.Contains(text, "T6465-G")
		}
		return
	}
	check := func(report string) {
		t.Helper()
		for kind, want := range map[string][2]bool{"": {true, false}, "Trading": {true, false}, "Company use": {false, true}, "All": {true, true}} {
			if g, c := seen(report, kind); g != want[0] || c != want[1] {
				t.Errorf("%s with Type %q: goods %v, company %v; want %v", report, kind, g, c, want)
			}
		}
	}
	check("cat-purchase-order-register")

	// The receipt was made before receipts carried the type: the heal stamps it.
	h, ok := findHeal(healBuyingType)
	if !ok {
		t.Fatal("the buying-type heal is not registered")
	}
	recs, err := h.records(db.DB, schema, 0)
	if err != nil {
		t.Fatal(err)
	}
	mine := map[string]bool{}
	for _, r := range recs {
		if strings.HasPrefix(r.ID, p) {
			mine[r.ID] = true
		}
	}
	if len(mine) != 3 || mine[p+"G"] {
		t.Fatalf("the heal lists %v, want the company receipt, return and bill", mine)
	}
	tx, err := db.DB.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := h.apply(tx, schema, nil); err != nil {
		tx.Rollback()
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"CG", "CR", "CB"} {
		var kind, dept string
		if err := db.DB.QueryRow(fmt.Sprintf(`SELECT COALESCE(data->>'po_kind',''), COALESCE(data->>'department','') FROM %s.documents WHERE id = $1`, schema), p+id).Scan(&kind, &dept); err != nil {
			t.Fatal(err)
		}
		if kind != poKindCompanyUse || dept != "T6465-D" {
			t.Errorf("%s after the heal: type %q, department %q", id, kind, dept)
		}
	}
	check("grn-register")
	check("cat-grn-register")

	// The dashboard's purchase tiles count trading only until a widget names the type.
	count := func(filters ...DatasetFilter) float64 {
		t.Helper()
		filters = append(filters, DatasetFilter{Field: "po_id", Op: "contains", Value: p})
		res, err := RunDatasetQuery("default", DatasetViewer{Role: RoleSuperAdmin}, DatasetQuery{Dataset: "purchase_orders",
			Measures: []DatasetMeasure{{Agg: "count"}}, Filters: filters})
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Rows) == 0 {
			return 0
		}
		n, _ := strconv.ParseFloat(fmt.Sprint(res.Rows[0]["count"]), 64)
		return n
	}
	if n := count(); n != 1 {
		t.Errorf("the purchase tile counts %v orders, want the trading one", n)
	}
	if n := count(DatasetFilter{Field: buyingTypeKey, Op: "in", Value: "Trading,Company use"}); n != 2 {
		t.Errorf("filtered to both types the tile counts %v, want 2", n)
	}
}
