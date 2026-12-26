package engines

import (
	"encoding/json"
	"math"
	"testing"

	"wholeops_erp/db"
)

// Item 647.1: the parts of a change in sales always add up to the change, each
// lands on the factor that moved, and a cancelled bill's return is left out.
func TestSplitSalesChange(t *testing.T) {
	fig := func(bills int, returned float64, lines ...salesChangeLine) *salesChangeFig {
		f := newSalesChangeFig()
		for i := 0; i < bills; i++ {
			f.bills[string(rune('a'+i))] = true
		}
		for _, l := range lines {
			l.bill = "a"
			f.add(&l)
		}
		f.returned = returned
		return f
	}
	line := func(sku string, qty, full, net float64) salesChangeLine {
		return salesChangeLine{sku: sku, qty: qty, full: full, net: net}
	}
	base := fig(2, 0, line("A", 4, 400, 400))
	for _, c := range []struct {
		what string
		a, b *salesChangeFig
		want salesChangeParts
		main string
	}{
		{"one bill more", base, fig(3, 0, line("A", 6, 600, 600)), salesChangeParts{bills: 200}, "More bills"},
		{"more on each bill", base, fig(2, 0, line("A", 6, 600, 600)), salesChangeParts{units: 200}, "More units a bill"},
		{"the same item dearer", base, fig(2, 0, line("A", 4, 480, 480)), salesChangeParts{price: 80}, "Higher prices"},
		{"a cheaper item instead", base, fig(2, 0, line("B", 4, 200, 200)), salesChangeParts{mix: -200}, "Cheaper items sold"},
		{"a discount", base, fig(2, 0, line("A", 4, 400, 300)), salesChangeParts{discount: -100}, "More discount"},
		{"a return", base, fig(2, 50, line("A", 4, 400, 400)), salesChangeParts{returns: -50}, "More returns"},
		{"nothing before", fig(0, 0), base, salesChangeParts{bills: 400}, "More bills"},
		{"nothing now, one return", base, fig(0, 30), salesChangeParts{bills: -400, returns: -30}, "Fewer bills"},
		{"no change", base, base, salesChangeParts{}, "No change"},
	} {
		got := splitSalesChange(c.a, c.b)
		if got != c.want {
			t.Errorf("%s: %+v, want %+v", c.what, got, c.want)
		}
		if m := got.mainReason(round2(c.b.sales() - c.a.sales())); m != c.main {
			t.Errorf("%s: main reason %q, want %q", c.what, m, c.main)
		}
	}
	// Everything at once, with thirds: still to the paisa.
	a := fig(3, 17.35, line("A", 7, 701.4, 633.33), line("B", 2, 99.99, 80.01))
	b := fig(7, 41.1, line("A", 11, 1333.37, 1001.01), line("C", 3, 700, 699.99))
	p := splitSalesChange(a, b)
	sum := p.bills + p.units + p.price + p.mix + p.discount + p.returns
	if want := round2(b.sales()) - round2(a.sales()); math.Abs(sum-want) > 0.001 {
		t.Errorf("the parts add up to %.4f, the change is %.4f", sum, want)
	}
}

func TestWhySalesChangedReport(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID, schema := uniqueLifecycleTenant(t)
	defer dropLifecycleTenant(tenantID, schema)
	if _, err := ProvisionTenantSchema(tenantID, schema, "0.1.0-test"); err != nil {
		t.Fatalf("ProvisionTenantSchema: %v", err)
	}
	add := func(id, doctype, status, day string, data map[string]interface{}) {
		t.Helper()
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec("INSERT INTO "+schema+".documents (id, doctype, data, status, created_by, created_at) VALUES ($1, $2, $3, $4, 'system', $5::timestamp)",
			id, doctype, raw, status, day+" 12:00:00"); err != nil {
			t.Fatalf("%s %s: %v", doctype, id, err)
		}
	}
	type kv = map[string]interface{}
	bill := func(id, store, day string, extra kv, items ...interface{}) {
		data := kv{"location": store, "items": items}
		for k, v := range extra {
			data[k] = v
		}
		add(id, "POSCart", "Paid", day, data)
	}
	line := func(sku string, qty, ref, net float64) interface{} {
		return kv{"sku": sku, "qty": qty, "reference_price": ref, "sale_price": ref, "net_total": net}
	}
	p := NewDocID("WSC")
	chair, lamp := p+"-CH", p+"-LA"
	add(chair, "Item", "Active", "2026-01-01", kv{"item_name": "Chair", "category": "Chairs", "mrp": 100})
	add(lamp, "Item", "Active", "2026-01-01", kv{"item_name": "Lamp", "category": "Lamps", "mrp": 50})

	// Before: 2026-11-02 to 11-08. Now: 11-09 to 11-15.
	bill(p+"-1", "WS1", "2026-11-03", nil, line(chair, 2, 100, 200))
	bill(p+"-2", "WS1", "2026-11-04", nil, line(lamp, 1, 50, 50))
	bill(p+"-3", "WS1", "2026-11-10", nil, line(chair, 2, 100, 150)) // discounted
	bill(p+"-4", "WS1", "2026-11-15", nil, kv{"sku": lamp, "qty": 1, "sale_price": 50})
	bill(p+"-5", "WS1", "2026-11-11", kv{"bill_cancelled": "true"}, line(chair, 9, 100, 900))
	bill(p+"-6", "WS2", "2026-11-12", nil, line(lamp, 2, 50, 100))
	bill(p+"-7", "WS1", "2026-11-16", nil, line(lamp, 9, 50, 450)) // the day after
	ret := func(id, status, against string, net float64) {
		add(id, "ReturnRequest", status, "2026-11-13", kv{"return_location": "WS1", "original_order_id": against,
			"items": []interface{}{kv{"sku": lamp, "qty": 1, "original_unit_price": net}}})
	}
	ret(p+"-R1", "Closed", p+"-2", 50)
	ret(p+"-R2", "Rejected", p+"-2", 50)
	ret(p+"-R3", "Closed", p+"-5", 900) // the cancelled bill's own return
	if _, err := db.DB.Exec("INSERT INTO "+schema+".pos_lost_sales (sku, location_code, qty, created_at) VALUES ($1, 'WS1', 3, '2026-11-10 12:00:00'), ($1, 'WS1', 8, '2026-11-01 12:00:00')", lamp); err != nil {
		t.Fatalf("asked: %v", err)
	}

	week := func(more map[string]string) map[string]string {
		out := map[string]string{"from": "2026-11-09", "to": "2026-11-15"}
		for k, v := range more {
			out[k] = v
		}
		return out
	}
	sums := func(r kv) float64 {
		s := 0.0
		for _, k := range []string{"bills", "units", "price", "mix", "discount", "returns"} {
			s += r[k].(float64)
		}
		return s
	}
	rows, err := WhySalesChanged(tenantID, week(nil))
	if err != nil || len(rows) != 2 {
		t.Fatalf("two stores: %v %+v", err, rows)
	}
	// WS1: 250 before; 200 less a return of 50 now. The biggest move is first.
	ws1, ws2 := rows[1], rows[0]
	if ws1["store"] != "WS1" {
		ws1, ws2 = ws2, ws1
	}
	if ws1["before"] != 250.0 || ws1["now"] != 150.0 || ws1["change"] != -100.0 || ws1["change_pct"] != "-40%" || ws1["bills_before"] != 2 || ws1["bills_now"] != 2 ||
		ws1["discount"] != -50.0 || ws1["returns"] != -50.0 || ws1["asked"] != 3.0 {
		t.Fatalf("WS1: %+v", ws1)
	}
	if ws2["before"] != 0.0 || ws2["now"] != 100.0 || ws2["bills"] != 100.0 || ws2["main"] != "More bills" || ws2["change_pct"] != "" {
		t.Fatalf("WS2 sold nothing before: %+v", ws2)
	}
	cats, err := WhySalesChanged(tenantID, week(map[string]string{"show": "Categories", "location": "WS1"}))
	if err != nil || len(cats) != 2 {
		t.Fatalf("two categories: %v %+v", err, cats)
	}
	total := 0.0
	for _, r := range append(append([]map[string]interface{}{}, rows...), cats...) {
		if math.Abs(sums(r)-r["change"].(float64)) > 0.001 {
			t.Errorf("the parts of %v %v add up to %.2f, the change is %v", r["store"], r["category"], sums(r), r["change"])
		}
	}
	for _, r := range cats {
		total += r["change"].(float64)
	}
	if total != ws1["change"] {
		t.Errorf("the categories change by %v, the store by %v", total, ws1["change"])
	}

	items, err := whySalesChangedItems(tenantID, "WS1", week(nil))
	if err != nil || len(items) != 2 {
		t.Fatalf("WS1's items: %v %+v", err, items)
	}
	for _, r := range items {
		if r["store"] != "WS1" {
			t.Errorf("an item row without its store cannot be held to a user's stores: %+v", r)
		}
		if r["sku"] == chair && (r["price_before"] != 100.0 || r["price_now"] != 75.0 || r["item"] != "Chair") {
			t.Errorf("the chair: %+v", r)
		}
	}

	// Last year is 52 weeks back, on the same weekdays.
	if s, err := salesChangeDates(week(map[string]string{"compare": salesChangeLastYear})); err != nil || s.pastFrom != "2025-11-10" || s.pastTo != "2025-11-16" {
		t.Errorf("last year: %+v %v", s, err)
	}
	for _, bad := range []map[string]string{{"from": "09/11/2026"}, {"from": "2026-11-15", "to": "2026-11-09"}, {"from": "2020-01-01", "to": "2026-11-09"}, {"compare": "Never"}, {"show": "Cashiers"}} {
		if _, err := WhySalesChanged(tenantID, bad); validationCode(err) != "GLOBAL-0002" {
			t.Errorf("%v was taken: %v", bad, err)
		}
	}
}
