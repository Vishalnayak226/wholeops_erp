package engines

import (
	"strings"
	"testing"
	"time"
)

// Item 647.3: the approver's rows for a purchase order: the figures come from
// the order, and money stays hidden from a role that may not see it.

func TestImpactStock(t *testing.T) {
	rows := impactStock(map[string]float64{"A": 30, "B": 60}, map[string]float64{"A": 30, "B": 15}, map[string]float64{"A": 90, "B": -2})
	if len(rows) != 2 || *rows[0].From != 45 || *rows[0].To != 135 || rows[1].Text != "1 of 2 items" || !rows[1].Warn {
		t.Errorf("cover %+v", rows)
	}
	// A new item has no stock, so it is not called a slow one.
	rows = impactStock(map[string]float64{"NEW": 5}, map[string]float64{}, map[string]float64{})
	if len(rows) != 1 || rows[0].Text != "No sales in 90 days" || rows[0].Warn {
		t.Errorf("a new item: %+v", rows)
	}
	if rows := impactVendor(VendorScorecard{}); len(rows) != 1 || rows[0].Text != "No deliveries yet" {
		t.Errorf("a new vendor: %+v", rows)
	}
}

func TestApprovalImpact(t *testing.T) {
	m := newMC1481(t)
	cat := "Cat " + m.run
	fast, slow := m.item(map[string]interface{}{"category": cat}), m.item(map[string]interface{}{"category": cat})
	m.receive(fast, 20, 100)
	m.receive(slow, 5, 100)
	m.mustSell(fast, 9, nil) // 11 left at 0.1 a day: with 5 slow ones, 160 days

	today, _ := time.Parse("2006-01-02", BusinessToday())
	budget := m.id("BUD")
	m.doc(budget, "Budget", "Approved", map[string]interface{}{"code": budget, "account_code": "5000", "item_category": cat, "planned_amount": 3000,
		"period_start": today.AddDate(0, 0, -2).Format("2006-01-02"), "period_end": today.AddDate(0, 0, 2).Format("2006-01-02")})
	term, po, vendor := m.id("TERM"), m.id("PO"), m.id("V")
	m.doc(term, "PaymentTerm", "Active", map[string]interface{}{"code": term, "net_days": 30})
	m.doc(po, "PurchaseOrder", "Pending Approval", map[string]interface{}{"vendor": vendor, "target_warehouse": m.loc, "payment_term": term, "total_amount": 1000,
		"expected_delivery_date": today.AddDate(0, 0, 10).Format("2006-01-02"),
		"items":                  []interface{}{map[string]interface{}{"sku": fast, "qty": 8, "rate": 100}, map[string]interface{}{"sku": slow, "qty": 2, "rate": 100}}})

	read := func(role string, vendorToo bool) map[string]ImpactRow {
		t.Helper()
		rows, err := ApprovalImpact(m.tenant, "PurchaseOrder", po, role, vendorToo)
		if err != nil {
			t.Fatalf("impact: %v", err)
		}
		by := map[string]ImpactRow{}
		for _, r := range rows {
			by[r.Label] = r
		}
		return by
	}
	got := read(RoleAdmin, true)
	cash := got["Bank and cash"]
	if cash.From == nil || round2(*cash.From-*cash.To) != 1000 || cash.Day != today.AddDate(0, 0, 40).Format("2006-01-02") {
		t.Errorf("cash %+v, want 1000 less on the day 40 days out", cash)
	}
	// The two receipts' own orders (2000 + 500) may count too: read the budget back.
	schemaBook, err := loadOTBBook(m.schema, []string{fast})
	if err != nil {
		t.Fatal(err)
	}
	want := schemaBook.budgetFor(m.loc, fast, BusinessToday())
	otb := got["Open to buy · "+cat]
	if want == nil || want.Committed < 1000 || otb.To == nil || *otb.To != round2(3000-want.Committed) || *otb.Of != 3000 || otb.Warn != (want.Committed > 3000) {
		t.Errorf("open to buy %+v, book %+v", otb, want)
	}
	if c := got["Stock cover"]; c.From == nil || *c.From != 160 || *c.To != 260 {
		t.Errorf("cover %+v, want 160 to 260 days", c)
	}
	if s := got["In stock, not selling"]; s.Text != "1 of 2 items" {
		t.Errorf("not selling %+v", s)
	}
	if v := got["Vendor"]; v.Text != "No deliveries yet" {
		t.Errorf("vendor %+v", v)
	}
	for label := range read("Warehouse Staff", false) {
		if label == "Bank and cash" || strings.HasPrefix(label, "Vendor") {
			t.Errorf("%q shown to a role that may not see it", label)
		}
	}
	if rows, err := ApprovalImpact(m.tenant, "GRN", po, RoleAdmin, true); err != nil || len(rows) != 0 {
		t.Errorf("another record: %v %v", rows, err)
	}
}
