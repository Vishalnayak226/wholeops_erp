package engines

import (
	"context"
	"strings"
	"testing"
	"wholeops_erp/db"

	"github.com/lib/pq"
)

// Ask 566: a report shows each item property in its own column, once.
func TestAsk566WithItemColumns(t *testing.T) {
	attrs := []DesignAttribute{{Code: "Color", Label: "Color"}, {Code: "Size", Label: "Size"}}
	labels := func(d ReportDefinition) string {
		out := []string{}
		for _, c := range d.Columns {
			out = append(out, c.Label)
		}
		return strings.Join(out, "|")
	}
	for _, c := range []struct {
		name string
		def  ReportDefinition
		want string
	}{
		{"stacked Item column", ReportDefinition{Columns: []ReportColumn{{Key: "store", Label: "Store"}, {Key: "sku", Label: "Item"}, {Key: "qty", Label: "Qty"}}},
			"Store|Combination ID|Item Name|Design No|Barcode|Color|Size|Qty"},
		{"what the report has is not repeated", ReportDefinition{Columns: []ReportColumn{{Key: "sku", Label: "SKU"}, {Key: "name", Label: "Item"}, {Key: "c", Label: "Colour"}, {Key: "d", Label: "Design"}}},
			"SKU|Barcode|Size|Item|Colour|Design"},
		{"a cash line is not an item", ReportDefinition{Category: "Finance", Columns: []ReportColumn{{Key: "item", Label: "Item"}}}, "Item"},
		{"no item", ReportDefinition{Columns: []ReportColumn{{Key: "vendor", Label: "Vendor"}}}, "Vendor"},
	} {
		if got := labels(withItemColumns(c.def, attrs)); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
	for _, id := range startupReportIDs {
		d := withItemColumns(reportRegistry[id], attrs)
		seen := map[string]bool{}
		for _, c := range d.Columns {
			if seen[c.Key] {
				t.Errorf("%s: column %s twice", id, c.Key)
			}
			seen[c.Key] = true
			if l := strings.ToLower(c.Label); (l == "item" || l == "product") && reportItemColumnKeys[c.Key] && c.Type == "" && reportItemColumn(reportRegistry[id]) >= 0 {
				t.Errorf("%s still shows the item code under %q", id, c.Label)
			}
		}
	}
}

// A run fills the columns from the item master, can filter on one, and a
// drill-down's rows carry the same properties.
func TestAsk566RunFillsItemColumns(t *testing.T) {
	spInitDB()
	schema, err := db.GetTenantSchema("default")
	if err != nil {
		t.Fatalf("schema: %v", err)
	}
	const design, sku, id = "TEST-A566-D1", "TEST-A566-D1-RED", "test-ask566"
	cleanup := func() {
		if _, err := db.DB.Exec(`DELETE FROM `+schema+`.documents WHERE id = ANY($1)`, pq.Array([]string{design, sku})); err != nil {
			t.Fatalf("cleanup: %v", err)
		}
	}
	cleanup()
	t.Cleanup(cleanup)
	for _, d := range []struct{ id, doctype, data string }{
		{design, "ProductFamily", `{"code":"` + design + `","name":"Necklace"}`},
		{sku, "Item", `{"code":"` + sku + `","name":"Necklace Red","family":"` + design + `","barcode":"8901450566"}`},
	} {
		if _, err := db.DB.Exec(`INSERT INTO `+schema+`.documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, 'Active', 'system')`, d.id, d.doctype, d.data); err != nil {
			t.Fatalf("insert %s: %v", d.id, err)
		}
	}
	rowsOf := func(string, map[string]string) ([]map[string]interface{}, error) {
		return []map[string]interface{}{{"sku": sku, "qty": 2.0}, {"sku": "TEST-A566-GONE", "qty": 1.0}}, nil
	}
	RegisterReport(ReportDefinition{ID: id, Label: "Ask 566", Category: "Inventory", ModuleKey: "inventory",
		Columns: []ReportColumn{{Key: "sku", Label: "Item"}, {Key: "qty", Label: "Qty"}}, Run: rowsOf, HasDrillDown: true,
		DrillDown: func(tenantID, _ string, params map[string]string) ([]map[string]interface{}, error) {
			return rowsOf(tenantID, params)
		}})
	def, rows, _, err := RunReport("default", id, RoleSuperAdmin, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if def.Columns[0].Label != "Combination ID" || len(rows) != 2 {
		t.Fatalf("columns %+v rows %+v", def.Columns, rows)
	}
	if rows[0]["sku"] != sku || rows[0][reportItemDesignKey] != design || rows[0][reportItemBarcodeKey] != "8901450566" || rows[0][reportItemNameKey] == "" {
		t.Fatalf("item columns not filled: %+v", rows[0])
	}
	_, rows, _, err = RunReport("default", id, RoleSuperAdmin, "", map[string]string{reportColumnFilterPrefix + reportItemDesignKey: design})
	if err != nil || len(rows) != 1 {
		t.Fatalf("filter on Design No: rows %+v err %v", rows, err)
	}
	rows, err = RunReportDrillDownContext(context.Background(), "default", id, RoleSuperAdmin, sku, nil)
	if err != nil || len(rows) != 2 || rows[0]["design_no"] != design {
		t.Fatalf("drill-down: rows %+v err %v", rows, err)
	}
}
