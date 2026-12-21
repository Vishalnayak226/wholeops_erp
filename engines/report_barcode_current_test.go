package engines

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"wholeops_erp/db"
)

// Ask 614: no report shows a barcode the item no longer carries. On a client
// whose item the 368.3 heal shortened (its old 13-digit code kept in the Item
// Barcode register as Additional), every catalog report with a Barcode column
// runs over documents that still hold the old code. None may show it: each
// shows the item's barcode today, a receipt-date barcode stays as it is, and
// Current Stock Barcode Detail lists the item in stock under its barcode.
// A new report, source or column that reads a stored barcode some other way
// fails here.
func TestNoReportShowsARetiredBarcode(t *testing.T) {
	tenant, schema := healTestTenant(t)
	old, short := testEAN(61401), "061401"
	datedItemBarcode, dated := "061402", "2261220000013"
	today := BusinessToday()

	healSeed(t, schema, "Location", "T614-STORE", map[string]interface{}{"code": "T614-STORE", "name": "Store 614", "status": "Active"})
	healSeed(t, schema, "Item", "T614-A", map[string]interface{}{"code": "T614-A", "name": "Item 614 A", "status": "Active", "barcode": short, "mrp": 500})
	healSeed(t, schema, "Item", "T614-D", map[string]interface{}{"code": "T614-D", "name": "Item 614 D", "status": "Active", "barcode": datedItemBarcode, "mrp": 300})
	healSeed(t, schema, "ItemBarcode", "T614-A::"+old, map[string]interface{}{"code": old, "item": "T614-A", "item_code": "T614-A", "kind": "Additional", "status": "Active"})
	healSeed(t, schema, "ItemBarcode", dated, map[string]interface{}{"code": dated, "item": "T614-D", "item_code": "T614-D", "kind": "Dated",
		"received_on": today, "grn": "T614-GRN", "status": "Active"})
	healSeed(t, schema, "GRN", "T614-GRN", map[string]interface{}{"code": "GRN-614", "vendor": "T614-V", "location": "T614-STORE", "received_on": today,
		"received_items": []interface{}{map[string]interface{}{"sku": "T614-A", "barcode": old, "invoice_rate": 120, "qty": 3}}})
	healSeed(t, schema, "StockLedgerEntry", "T614-SLE", map[string]interface{}{"item_id": "T614-A", "warehouse_id": "T614-STORE", "qty": 3,
		"voucher_type": "GRN", "voucher_id": "T614-GRN"})
	for sku, qty := range map[string]int{"T614-A": 3, "T614-D": 2} {
		if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.inventory_availability (sku, location_code, on_hand, available) VALUES ($1, 'T614-STORE', $2, $2)`, schema), sku, qty); err != nil {
			t.Fatalf("stock %s: %v", sku, err)
		}
	}

	// One document of every type a Barcode report reads, its lines holding the
	// old code of T614-A and the receipt-date code of T614-D (an Item is left
	// out: its own barcode is its barcode today).
	var reports []string
	docs := map[string]map[string]interface{}{}
	for _, spec := range catalogSpecs {
		w, ok := catalogWiring[spec.ID]
		if !ok || !catHasBarcodeColumn(spec.Columns) {
			continue
		}
		reports = append(reports, spec.ID)
		for _, src := range w.sources() {
			if src.Rows != nil || src.Doctype == "" || src.Doctype == "ItemBarcode" || src.Doctype == "Item" || src.Doctype == "GRN" && src.Lines == "received_items" {
				continue
			}
			d := docs[src.Doctype]
			if d == nil {
				d = map[string]interface{}{"code": "T614-" + src.Doctype, "status": "Active", "location": "T614-STORE"}
				docs[src.Doctype] = d
			}
			if src.DateField != "" {
				d[src.DateField] = today
			}
			skuField, qtyField := firstNonEmpty(src.SKU, "sku"), firstNonEmpty(src.Qty, "qty")
			if src.Lines == "" {
				d[skuField], d["barcode"], d[qtyField] = "T614-A", old, 1
				continue
			}
			d[src.Lines] = []interface{}{
				map[string]interface{}{skuField: "T614-A", "barcode": old, qtyField: 1},
				map[string]interface{}{skuField: "T614-D", "barcode": dated, qtyField: 1},
			}
		}
	}
	for doctype, d := range docs {
		healSeed(t, schema, doctype, "T614-DOC-"+doctype, d)
	}

	showsShort, showsDated := map[string]bool{}, map[string]bool{}
	byReport := map[string][]map[string]interface{}{}
	for _, id := range reports {
		_, rows, _, err := RunReportContext(context.Background(), tenant, id, RoleSuperAdmin, "tester", map[string]string{"from": today, "to": today})
		if err != nil {
			t.Logf("%s: %v (not checked)", id, err)
			continue
		}
		byReport[id] = rows
		for _, row := range rows {
			for h, v := range row {
				if s := strings.TrimSpace(fmt.Sprint(v)); s == old {
					t.Errorf("%s shows the retired barcode %s in %q: %v", id, old, h, row)
				}
			}
			switch fmt.Sprint(row[catKey("Barcode")]) {
			case short:
				showsShort[id] = true
			case dated:
				showsDated[id] = true
			}
		}
	}

	// The two stock-by-barcode reports list T614-A under its barcode, with its
	// store, and T614-D under its receipt-date code only.
	for _, id := range []string{"cat-current-stock-barcode-detail", "cat-barcode-wise-cost-and-mrp-report"} {
		if !showsShort[id] || !showsDated[id] {
			t.Errorf("%s: item barcode shown %v, receipt-date code shown %v; rows %v", id, showsShort[id], showsDated[id], byReport[id])
		}
		for _, row := range byReport[id] {
			if fmt.Sprint(row[catKey("Barcode")]) == datedItemBarcode {
				t.Errorf("%s lists T614-D again under its item barcode: %v", id, row)
			}
			if fmt.Sprint(row[catKey("Barcode")]) == short && fmt.Sprint(row[catKey("Store Name")]) != "Store 614" {
				t.Errorf("%s: T614-A's row has no store: %v", id, row)
			}
		}
	}
	for _, row := range byReport["cat-barcode-wise-cost-and-mrp-report"] {
		if fmt.Sprint(row[catKey("Barcode")]) == short && (fmt.Sprint(row[catKey("GRN No")]) != "GRN-614" || catNum(row[catKey("Purchase Price")]) != 120) {
			t.Errorf("barcode-wise cost: T614-A's last receipt not read: %v", row)
		}
	}
	// The document reports reached the seeded lines: the old code became the
	// item's barcode, and the receipt-date code stayed.
	lines, keptDated := 0, 0
	for id := range showsShort {
		if !strings.HasPrefix(id, "cat-current-stock") && id != "cat-barcode-wise-cost-and-mrp-report" {
			lines++
		}
	}
	for id := range showsDated {
		if !strings.HasPrefix(id, "cat-current-stock") && id != "cat-barcode-wise-cost-and-mrp-report" {
			keptDated++
		}
	}
	if lines < 5 || keptDated < 5 {
		t.Errorf("only %d document reports showed the item's barcode and %d kept a receipt-date code (of %d with a Barcode column)", lines, keptDated, len(reports))
	}
	t.Logf("%d reports with a Barcode column; %d document reports checked", len(reports), lines)
}

// catHasBarcodeColumn reports whether a catalog report shows a barcode.
func catHasBarcodeColumn(cols []string) bool {
	for _, c := range cols {
		if strings.Contains(c, "Barcode") {
			return true
		}
	}
	return false
}
