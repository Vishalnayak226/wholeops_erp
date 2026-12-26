package engines

import (
	"encoding/json"
	"fmt"
	"testing"

	"wholeops_erp/db"
)

// Item 647.4: a cashier is marked only when clearly above the others over
// weeks, never on a burst, a small sample or a store-wide habit; and only
// managers and the owner may run the report.
func TestTillPatternsRating(t *testing.T) {
	who := func(c string) tillWho { return tillWho{"S1", c} }
	run := func(bills map[tillWho]int, cases ...[]tillCase) map[string]tillPattern {
		b := &tillBook{bills: bills, drawers: map[tillWho]int{}}
		for _, c := range cases {
			b.cases = append(b.cases, c...)
		}
		out := map[string]tillPattern{}
		for _, p := range tillPatterns(b) {
			out[p.who.cashier+"/"+p.kind] = p
		}
		return out
	}
	add := func(c, kind string, n int, days ...string) []tillCase {
		var out []tillCase
		for i := 0; i < n; i++ {
			out = append(out, tillCase{kind: kind, store: "S1", cashier: c, day: days[i%len(days)], value: 10})
		}
		return out
	}
	weeks := []string{"2026-11-02", "2026-11-10", "2026-11-18"}
	bills := map[tillWho]int{who("A"): 200, who("B"): 200, who("C"): 200, who("D"): 20}
	got := run(bills,
		add("A", tillCancelled, 20, weeks...), add("B", tillCancelled, 4, weeks...), add("C", tillCancelled, 4, weeks...),
		add("A", tillReturns, 20, "2026-11-02"),
		add("A", tillDiscounts, 60, weeks...), add("B", tillDiscounts, 60, weeks...), add("C", tillDiscounts, 60, weeks...),
		add("D", tillCancelled, 6, weeks...))
	for key, want := range map[string]string{
		"A/" + tillCancelled: tillLook,   // 10 per 100 against about 3
		"B/" + tillCancelled: "",         // below the others
		"A/" + tillReturns:   "",         // all in one week: a burst, not a pattern
		"A/" + tillDiscounts: "",         // everyone does it
		"D/" + tillCancelled: tillTooFew, // twenty bills say nothing
	} {
		if p, ok := got[key]; !ok || p.note != want {
			t.Errorf("%s: %q (%+v), want %q", key, p.note, p, want)
		}
	}
	// Alone at the store: compared with the other stores, or with nobody.
	alone := run(map[tillWho]int{who("A"): 100, {"S2", "Z"}: 100}, add("A", tillCancelled, 12, weeks...))
	if p := alone["A/"+tillCancelled]; p.against != "All stores" || p.note != tillLook {
		t.Errorf("compared with the other stores: %+v", p)
	}
	nobody := run(map[tillWho]int{who("A"): 100}, add("A", tillCancelled, 12, weeks...))
	if p := nobody["A/"+tillCancelled]; p.against != "" || p.note != tillTooFew {
		t.Errorf("nobody to compare with: %+v", p)
	}
}

func TestTillPatternsReport(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID, schema := uniqueLifecycleTenant(t)
	defer dropLifecycleTenant(tenantID, schema)
	if _, err := ProvisionTenantSchema(tenantID, schema, "0.1.0-test"); err != nil {
		t.Fatalf("ProvisionTenantSchema: %v", err)
	}
	pfx := NewDocID("TP")
	add := func(id, doctype, status, by, day string, data map[string]interface{}) {
		t.Helper()
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec("INSERT INTO "+schema+".documents (id, doctype, data, status, created_by, created_at) VALUES ($1, $2, $3, $4, $5, $6::timestamp)",
			pfx+id, doctype, raw, status, by, day+" 12:00:00"); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
	}
	type kv = map[string]interface{}
	days := []string{"2026-11-02", "2026-11-10", "2026-11-18"}
	items := []kv{{"sku": "SKU1", "qty": 2, "sale_price": 50, "original_unit_price": 50}}
	for _, who := range []string{"asha", "ravi"} {
		for i := 0; i < 60; i++ {
			id, data := fmt.Sprintf("-%s-%d", who, i), kv{"location": "TP1", "bill_number": fmt.Sprintf("%s/%d", who, i), "amount_paid": 100, "items": items, "discount_types": kv{}}
			if who == "asha" {
				switch {
				case i < 9: // cancelled after payment: still Paid, with a mark, and with its own return
					data["bill_cancelled"], data["cancel_reason"], data["cancelled_by"] = true, "Wrong size", "boss"
					add(id+"-RET", "ReturnRequest", "Closed", who, days[i%3], kv{"original_order_id": pfx + id, "requested_by": who, "items": items})
				case i < 18:
					data["discount_types"] = kv{DiscountManualBill: 15, "offers": 40}
				case i < 27: // two changed prices on one bill are one case
					add(id+"-O1", "POSPriceOverride", "Consumed", who, days[i%3], kv{"cart_number": pfx + id, "sku": "SKU1", "reference_price": 60, "override_price": 50, "reason": "Stain"})
					add(id+"-O2", "POSPriceOverride", "Consumed", who, days[i%3], kv{"cart_number": pfx + id, "sku": "SKU9", "reference_price": 9, "override_price": 8})
					add(id+"-O3", "POSPriceOverride", "Rejected", who, days[i%3], kv{"cart_number": pfx + id, "sku": "SKU1", "reference_price": 60, "override_price": 1})
				case i < 36:
					add(id+"-RET", "ReturnRequest", "Closed", who, days[i%3], kv{"original_order_id": pfx + id, "requested_by": who, "items": items, "reason": "Too small"})
				}
			}
			add(id, "POSCart", "Paid", who, days[i%3], data)
		}
		for i := 0; i < 12; i++ {
			variance := 0
			if who == "asha" && i < 8 {
				variance = -200
			}
			add(fmt.Sprintf("-%s-S%d", who, i), "POSSession", "Closed", who, days[i%3], kv{"location": "TP1", "cashier": who, "closing_counted_cash": 900, "variance": variance, "variance_reason": "Counted twice"})
		}
	}
	add("-DROP", "POSCart", "Cancelled", "asha", days[0], kv{"location": "TP1", "items": items}) // never a bill
	add("-OPEN", "POSSession", "Open", "asha", days[0], kv{"location": "TP1", "cashier": "asha"})
	add("-OLD", "POSCart", "Paid", "asha", "2026-08-01", kv{"location": "TP1", "bill_cancelled": true, "bill_number": "OLD"})

	params := map[string]string{"from": "2026-11-01", "to": "2026-11-30"}
	rows, err := TillPatterns(tenantID, params)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]struct {
		count, of int
		value     float64
	}{
		tillCancelled: {9, 60, 900}, tillDiscounts: {9, 60, 135}, tillPrices: {9, 60, 180}, tillReturns: {9, 60, 900}, tillDrawer: {8, 12, 1600},
	}
	if len(rows) != len(want) {
		t.Fatalf("%d rows, want one for each check: %+v", len(rows), rows)
	}
	for kind, w := range want {
		one, err := TillPatterns(tenantID, map[string]string{"from": params["from"], "to": params["to"], "check": kind, "location": "TP1"})
		if err != nil || len(one) != 1 {
			t.Fatalf("%s: %v %+v", kind, err, one)
		}
		r := one[0]
		if r["cashier"] != "asha" || r["note"] != tillLook || r["count"] != w.count || r["of"] != w.of || r["value"] != w.value || r["weeks"] != 3 {
			t.Errorf("%s: %+v, want %+v", kind, r, w)
		}
		bills, err := tillPatternBills(tenantID, r["pattern"].(string), params)
		if err != nil || len(bills) != w.count {
			t.Fatalf("%s: %d bills behind it, want %d (%v)", kind, len(bills), w.count, err)
		}
		sum := 0.0
		for _, b := range bills {
			sum += b["value"].(float64)
		}
		if round2(sum) != w.value || bills[0]["store"] != "TP1" || bills[0]["date"] != "2026-11-18" {
			t.Errorf("%s: the bills add up to %.2f, the row says %.2f: %+v", kind, sum, w.value, bills[0])
		}
	}
	for field, bad := range map[string]map[string]string{"show": {"show": "x"}, "check": {"check": "x"}, "to": {"from": "2026-11-02", "to": "2026-11-01"}, "from": {"from": "2024-01-01", "to": "2026-11-01"}} {
		if _, err := TillPatterns(tenantID, bad); validationCode(err) != "GLOBAL-0002" {
			t.Errorf("bad %s: %v", field, err)
		}
	}

	def, ok := GetReportDefinition(TillPatternsReportID)
	if !ok {
		t.Fatal("not registered")
	}
	for role, may := range map[string]bool{RoleSuperAdmin: true, RoleAdmin: true, RoleStoreManager: true, RoleCashier: false, "Accountant": false} {
		if reportRightAllows(tenantID, def, role) != may {
			t.Errorf("%s may run it: %v, want %v", role, !may, may)
		}
	}
	if _, _, _, err := RunReport(tenantID, TillPatternsReportID, RoleCashier, "cashier1", params); validationCode(err) != "GLOBAL-0011" {
		t.Errorf("a cashier ran it: %v", err)
	}
}
