package engines

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// Ask 672: a company item has its own master, so a reader that looks a purchase
// line's code up in the Item master alone shows no name. On a client whose
// orders, receipts, bills and returns hold one company item, every report that
// lists it, the shared item lookup and the PO and GRN prints must name it. A
// new report or print that reads the Item master by itself fails here.
func TestEveryReaderNamesACompanyItem(t *testing.T) {
	tenant, schema := healTestTenant(t)
	const code, name = "T672-LAP", "Laptop 672"
	today := BusinessToday()

	healSeed(t, schema, "Location", "T672-HO", map[string]interface{}{"code": "T672-HO", "name": "Office 672", "status": "Active"})
	healSeed(t, schema, "Vendor", "T672-V", map[string]interface{}{"code": "T672-V", "name": "Vendor 672", "status": "Active"})
	healSeed(t, schema, CompanyItemDoctype, code, testCompanyItem(code, map[string]interface{}{"name": name, "useful_life_years": 3.0}))

	// The documents as the app saves them: lines are JSON text.
	text := func(v interface{}) string { b, _ := json.Marshal(v); return string(b) }
	healSeed(t, schema, "PurchaseOrder", "T672-PO", map[string]interface{}{"code": "T672-PO", "po_kind": poKindCompanyUse, "vendor_id": "T672-V",
		"order_date": today, "location": "T672-HO", "status": "Approved", "items": text([]map[string]interface{}{{"sku": code, "qty": 2, "rate": 50000}})})
	healSeed(t, schema, "GRN", "T672-GRN", map[string]interface{}{"code": "T672-GRN", "po_id": "T672-PO", "po_kind": poKindCompanyUse, "vendor": "T672-V",
		"posting_date": today, "received_on": today, "location": "T672-HO", "received_items": text([]map[string]interface{}{
			{"po_id": "T672-PO", "sku": code, "qty": 2, "accepted_qty": 2, "po_rate": 50000, "invoice_rate": 50000, "gst_rate": 18}})})

	// And one of every purchase-side type a catalog report reads.
	purchaseSide := map[string]bool{"PurchaseOrder": true, "PurchaseRequisition": true, "GRN": true, "ASN": true, "PurchaseReturn": true,
		"VendorInvoice": true, "VendorQuote": true, "VendorCreditNote": true, "DebitNote": true, "QualityInspection": true, "Asset": true}
	docs := map[string]map[string]interface{}{}
	for _, spec := range catalogSpecs {
		w, ok := catalogWiring[spec.ID]
		if !ok {
			continue
		}
		for _, src := range w.sources() {
			if src.Rows != nil || !purchaseSide[src.Doctype] {
				continue
			}
			d := docs[src.Doctype]
			if d == nil {
				d = map[string]interface{}{"code": "T672-" + src.Doctype, "status": "Active", "location": "T672-HO", "vendor": "T672-V", "vendor_id": "T672-V", "item_code": code}
				docs[src.Doctype] = d
			}
			if src.DateField != "" {
				d[src.DateField] = today
			}
			skuField, qtyField := firstNonEmpty(src.SKU, "sku"), firstNonEmpty(src.Qty, "qty")
			if src.Lines == "" {
				d[skuField], d[qtyField] = code, 1
				continue
			}
			d[src.Lines] = []interface{}{map[string]interface{}{skuField: code, qtyField: 1}}
		}
	}
	for doctype, d := range docs {
		healSeed(t, schema, doctype, "T672-DOC-"+doctype, d)
	}

	nameKeys := map[string]bool{"item_name": true, reportItemNameKey: true}
	named := []string{}
	for _, id := range reportRegistryOrder {
		def, rows, _, err := RunReportContext(context.Background(), tenant, id, RoleSuperAdmin, "tester", map[string]string{"from": today, "to": today})
		if err != nil {
			continue // a report that needs a choice, such as one vendor
		}
		shown := false
		for _, row := range rows {
			holds := false
			for _, v := range row {
				holds = holds || strings.TrimSpace(fmt.Sprint(v)) == code
			}
			if !holds {
				continue
			}
			for _, c := range def.Columns {
				if !nameKeys[c.Key] {
					continue
				}
				if got := strings.TrimSpace(fmt.Sprint(row[c.Key])); !strings.HasPrefix(got, name) {
					t.Errorf("report %s: %q is %q for the company item, want %q", id, c.Label, got, name)
				} else {
					shown = true
				}
			}
		}
		if shown {
			named = append(named, id)
		}
	}
	if len(named) < 8 {
		t.Errorf("only %d reports showed the company item's name: %v", len(named), named)
	}
	t.Logf("%d reports named the company item", len(named))

	if got, err := DescribeItems(tenant, []string{code}); err != nil || got[code].Name != name {
		t.Errorf("DescribeItems: %+v, %v", got, err)
	}
	for txn, id := range map[string]string{PrintTxnPurchaseOrder: "T672-PO", PrintTxnGRN: "T672-GRN"} {
		d, err := BuildPrintDocument(tenant, txn, id, "", false)
		if err != nil || len(d.Lines) != 1 {
			t.Errorf("print %s: %v, %d lines", txn, err, len(d.Lines))
			continue
		}
		if s := fmt.Sprint(d.Lines[0]["description"]); !strings.HasPrefix(s, name) {
			t.Errorf("print %s describes the company item as %q", txn, s)
		}
	}
}
