package engines

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"wholeops_erp/db"
)

// Item 647.2: sales are shared between receipts oldest first, never more than
// a receipt brought in or than was sold, and never before it came in.
func TestShareSales(t *testing.T) {
	at := func(day string) time.Time { d, _ := time.Parse("2006-01-02", day); return d }
	layer := func(day string, qty float64) *soldLayer { return &soldLayer{day: day, at: at(day), qty: qty} }
	type got struct {
		sold, sale float64
		exact      bool
	}
	for _, c := range []struct {
		what   string
		layers []*soldLayer
		days   []soldDay
		held   float64
		want   []got
	}{
		{"received once", []*soldLayer{layer("2026-11-01", 10)}, []soldDay{{"2026-11-05", 4, 400}}, 6, []got{{4, 400, true}}},
		{"written off is not sold", []*soldLayer{layer("2026-11-01", 10)}, []soldDay{{"2026-11-05", 4, 400}}, 0, []got{{4, 400, true}}},
		{"older stock behind the sales", []*soldLayer{layer("2026-11-01", 10)}, []soldDay{{"2026-10-20", 5, 500}, {"2026-11-05", 4, 400}}, 6, []got{{4, 400, false}}},
		{"two receipts, oldest first", []*soldLayer{layer("2026-11-10", 10), layer("2026-11-01", 10)},
			[]soldDay{{"2026-11-05", 8, 800}, {"2026-11-12", 6, 900}}, 6, []got{{10, 1100, false}, {4, 600, false}}},
		{"sold before the second came", []*soldLayer{layer("2026-11-01", 5), layer("2026-11-10", 5)}, []soldDay{{"2026-11-05", 9, 900}}, 0, []got{{5, 500, false}, {0, 0, false}}},
		{"a return takes back the day before", []*soldLayer{layer("2026-11-01", 10)}, []soldDay{{"2026-11-05", 4, 400}, {"2026-11-06", -1, -100}}, 7, []got{{3, 300, true}}},
		{"all returned", []*soldLayer{layer("2026-11-01", 10)}, []soldDay{{"2026-11-05", 4, 400}, {"2026-11-06", -4, -400}}, 10, []got{{0, 0, true}}},
		{"more on the shelf than came in", []*soldLayer{layer("2026-11-01", 10)}, []soldDay{{"2026-11-05", 4, 400}}, 12, []got{{0, 0, false}}},
	} {
		shareSales(c.layers, c.days, c.held)
		for i, l := range c.layers {
			if g := (got{math.Round(l.sold*100) / 100, math.Round(l.sale*100) / 100, l.exact}); g != c.want[i] {
				t.Errorf("%s, receipt %d: %+v, want %+v", c.what, i, g, c.want[i])
			}
		}
	}
}

func TestSoldBeforeDueReport(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID, schema := uniqueLifecycleTenant(t)
	defer dropLifecycleTenant(tenantID, schema)
	if _, err := ProvisionTenantSchema(tenantID, schema, "0.1.0-test"); err != nil {
		t.Fatalf("ProvisionTenantSchema: %v", err)
	}
	type kv = map[string]interface{}
	today, _ := time.Parse("2006-01-02", BusinessToday())
	day := func(n int) string { return today.AddDate(0, 0, n).Format("2006-01-02") }
	add := func(id, doctype, status string, n int, data kv) {
		t.Helper()
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec("INSERT INTO "+schema+".documents (id, doctype, data, status, created_by, created_at) VALUES ($1, $2, $3, $4, 'system', $5::timestamp)",
			id, doctype, raw, status, day(n)+" 12:00:00"); err != nil {
			t.Fatalf("%s %s: %v", doctype, id, err)
		}
	}
	p := NewDocID("SBD")
	lines := func(l ...interface{}) string { raw, _ := json.Marshal(l); return string(raw) }
	stock := func(sku string, n int) {
		t.Helper()
		if _, err := db.DB.Exec("INSERT INTO "+schema+".inventory_availability (sku, location_code, on_hand, available) VALUES ($1, 'S1', $2, $2)", sku, n); err != nil {
			t.Fatalf("stock %s: %v", sku, err)
		}
	}
	add(p+"-V", "Vendor", "Active", -90, kv{"name": "Kiran Traders"})
	item := func(n string, held int) string {
		sku := p + "-" + n
		add(sku, "Item", "Active", -90, kv{"name": n, "tax_treatment": "Taxable", "gst_rate": 18})
		stock(sku, held)
		return sku
	}
	fast, slow, twice, desk := item("fast", 2), item("slow", 9), item("twice", 5), item("desk", 5)
	grn := func(id, status string, n int, extra kv, l ...interface{}) {
		data := kv{"vendor": p + "-V", "location": "S1", "received_items": lines(l...)}
		for k, v := range extra {
			data[k] = v
		}
		add(id, "GRN", status, n, data)
	}
	got := func(sku string, qty, price float64) interface{} {
		return kv{"sku": sku, "qty": qty, "accepted_qty": qty, "grn_price": price}
	}
	bill := func(grn, status, due string) {
		add("VI-"+grn, "VendorInvoice", status, -40, kv{"grn_id": grn, "invoice_number": "B-" + grn, "due_date": due})
	}
	sale := func(id string, n int, sku string, qty, price float64) {
		add(id, "POSCart", "Paid", n, kv{"location": "S1", "items": []interface{}{kv{"sku": sku, "qty": qty, "sale_price": price}}})
	}
	grn(p+"-G1", "Approved", -50, nil, got(fast, 10, 100))
	bill(p+"-G1", "Matched", day(-5))
	grn(p+"-G2", "Approved", -50, nil, got(slow, 12, 100))
	bill(p+"-G2", "Matched", day(-3))
	grn(p+"-G3", "Approved", -45, nil, got(twice, 10, 50))
	bill(p+"-G3", "Matched", day(10))
	bill(p+"-G4x", "Cancelled", day(-9))
	grn(p+"-G4", "Approved", -20, nil, got(twice, 10, 50))
	grn(p+"-G5", "Approved", -20, kv{"po_kind": poKindCompanyUse}, got(desk, 5, 900))
	grn(p+"-G6", "Draft", -20, nil, got(slow, 50, 100))
	add(p+"-PR", "PurchaseReturn", "Posted", -30, kv{"grn_id": p + "-G2", "return_items": lines(kv{"sku": slow, "qty": 2})})
	add(p+"-PRd", "PurchaseReturn", "Draft", -30, kv{"grn_id": p + "-G2", "return_items": lines(kv{"sku": slow, "qty": 5})})
	sale(p+"-B1", -40, fast, 8, 236) // 200 each without GST
	sale(p+"-B2", -40, slow, 1, 236)
	sale(p+"-B3", -30, twice, 9, 118)
	sale(p+"-B4", -10, twice, 6, 118)

	rows, err := SoldBeforeDue(tenantID, map[string]string{})
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	by := map[string]kv{}
	for _, r := range rows {
		by[r["grn"].(string)] = r
	}
	if len(rows) != 4 {
		t.Fatalf("the four trading receipts that came in: %+v", rows)
	}
	want := func(g string, w kv) {
		t.Helper()
		for k, v := range w {
			if by[p+g][k] != v {
				t.Errorf("%s %s = %v, want %v", g, k, by[p+g][k], v)
			}
		}
	}
	want("-G1", kv{"vendor": "Kiran Traders", "qty": 10.0, "cost": 1000.0, "sold": 8.0, "sold_pct": "80%", "sales": 1600.0, "to_recover": 0.0,
		"bill": "B-" + p + "-G1", "due": day(-5), "paid": soldBillOpen, "check": soldPaidFor, "traced": soldExact})
	want("-G2", kv{"qty": 10.0, "cost": 1000.0, "sold": 1.0, "sales": 200.0, "to_recover": 800.0, "check": soldOverdue, "traced": soldExact})
	want("-G3", kv{"sold": 10.0, "sales": 1000.0, "check": soldPaidFor, "traced": soldOldest})
	want("-G4", kv{"sold": 5.0, "sales": 500.0, "check": soldPaidFor, "paid": soldNotBilled, "bill": "", "due": "", "traced": soldOldest})
	if rows[0]["grn"] != p+"-G2" {
		t.Errorf("the overdue receipt is not first: %v", rows[0]["grn"])
	}

	// Paid in the ledger, and still not sold.
	if _, err := db.DB.Exec("INSERT INTO "+schema+".gl_postings (account_code, debit, credit, document_type, document_id) VALUES ('2100', 0, 100000, 'VendorInvoice', $1), ('2100', 100000, 0, 'VendorInvoice', $1)",
		"VI-"+p+"-G2"); err != nil {
		t.Fatalf("ledger: %v", err)
	}
	paid, err := SoldBeforeDue(tenantID, map[string]string{"check": soldPaidFirst, "vendor": "kiran", "location": "s1"})
	if err != nil || len(paid) != 1 || paid[0]["grn"] != p+"-G2" || paid[0]["paid"] != soldPaid {
		t.Errorf("paid before it sold: %v %+v", err, paid)
	}
	for _, f := range []map[string]string{{"vendor": "nobody"}, {"location": "S2"}, {"to": day(-60)}} {
		if r, err := SoldBeforeDue(tenantID, f); err != nil || len(r) != 0 {
			t.Errorf("%v: %v %+v", f, err, r)
		}
	}
	for _, f := range []map[string]string{{"days": "soon"}, {"days": "-1"}, {"from": "01/11/2026"}} {
		if _, err := SoldBeforeDue(tenantID, f); validationCode(err) != "GLOBAL-0002" {
			t.Errorf("%v was taken: %v", f, err)
		}
	}
	items, err := soldBeforeDueItems(tenantID, p+"-G2", nil)
	if err != nil || len(items) != 1 || items[0]["store"] != "S1" || items[0]["item"] != "slow" || items[0]["to_recover"] != 800.0 {
		t.Errorf("the receipt's items: %v %+v", err, items)
	}
}
