package engines

import (
	"fmt"
	"testing"

	"wholeops_erp/db"
)

// TestVendorClaims (663.9): what a vendor owes for an offer - a % of what it
// gave, rupees a piece or one amount - with free items at cost, returns taken
// back on their own day, and month-by-month claims that never pass the most
// the vendor pays.
func TestVendorClaims(t *testing.T) {
	f := newOfferFixture(t, "T663VND-")
	f.add("V", "Vendor", "Active", map[string]interface{}{"name": f.p + "Vendor"})
	pays := func(how string, rate, most float64) map[string]interface{} {
		return map[string]interface{}{"offer_type": offerTypePercentage, "discount_pct": 10.0, "vendor": f.p + "V", "vendor_pays": how, "vendor_rate": rate, "vendor_max_claim": most}
	}
	own := pays("", 0, 0)
	delete(own, "vendor")
	f.offers(pays(vendorPaysPct, 50, 100), pays(vendorPaysPiece, 5, 0), pays(vendorPaysFixed, 1000, 0), own)
	o := func(n int) string { return fmt.Sprintf("%sO%d", f.p, n) }
	line := func(sku string, qty int, share float64, ref string) map[string]interface{} {
		return map[string]interface{}{"sku": sku, "qty": qty, "sale_price": 100, "offer_share": share, "promotion_ref": ref}
	}
	on := func(id, day string) {
		t.Helper()
		if _, err := db.DB.Exec(fmt.Sprintf(`UPDATE %s.documents SET created_at = $2::timestamp, updated_by = created_by WHERE id = $1`, f.schema), f.p+id, day+" 12:00"); err != nil {
			t.Fatal(err)
		}
	}
	bill := func(id, day string, applied []AppliedOffer, items ...map[string]interface{}) {
		f.add(id, "POSCart", "Paid", map[string]interface{}{"location": f.p + "ST", "bill_number": id, "applied_offers": applied, "items": items,
			"sale_costs": []map[string]interface{}{{"sku": "GIFT", "qty": 2, "value_paise": 8000}}})
		on(id, day)
	}
	// March: offer 1 gave 120 (A 90, B 30) and two free items costing 80; offer 2
	// is on three pieces of A only; offer 4 has no vendor behind it.
	bill("B1", "2021-03-10", []AppliedOffer{
		{OfferID: o(1), Discount: 120, LinePaise: []int64{9000, 3000, 0}},
		{OfferID: o(2), Discount: 30, LinePaise: []int64{3000, 0, 0}},
		{OfferID: o(4), Discount: 10, LinePaise: []int64{1000, 0, 0}}},
		line("A", 3, 130, ""), line("B", 1, 30, ""), line("GIFT", 2, 0, o(1)))
	// April: a bill from before the line shares were kept, and offer 3's bill.
	bill("B2", "2021-04-05", []AppliedOffer{{OfferID: o(1), Discount: 40}}, line("A", 1, 40, ""), line("B", 1, 0, ""))
	bill("B3", "2021-04-06", []AppliedOffer{{OfferID: o(3), Discount: 60, LinePaise: []int64{6000}}}, line("A", 2, 60, ""))
	// One A of B1 came back in April, then the other two; a rejected return counts for nothing.
	back := func(id, day, status string, qty int) {
		f.add(id, "ReturnRequest", status, map[string]interface{}{"original_order_id": f.p + "B1", "items": []map[string]interface{}{{"sku": "A", "qty": qty}}})
		on(id, day)
	}
	back("R1", "2021-04-20", "Closed", 1)
	back("R2", "2021-04-21", "Rejected", 2)
	back("R3", "2021-05-02", "Approved", 2)

	claims := func(from, to string) map[string]map[string]interface{} {
		t.Helper()
		rows, err := VendorClaims("default", from, to, f.p+"V")
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]map[string]interface{}{}
		for _, r := range rows {
			out[r["offer"].(string)] = r
		}
		return out
	}
	check := func(what string, row, want map[string]interface{}) {
		t.Helper()
		if row == nil {
			t.Errorf("%s: no row", what)
			return
		}
		for k, v := range want {
			if fmt.Sprint(row[k]) != fmt.Sprint(v) {
				t.Errorf("%s: %s is %v, want %v", what, k, row[k], v)
			}
		}
	}
	type m = map[string]interface{}
	march := claims("2021-03-01", "2021-03-31")
	check("March, half of the discount and the gifts", march["O1"], m{"vendor": f.p + "Vendor", "pays": "50% of the discount", "bills": 1, "pieces": 6, "discount": 120, "gift_cost": 80, "share": 100, "max_claim": 100, "claim": 100})
	check("March, Rs 5 a piece", march["O2"], m{"pays": "Rs 5 a piece", "pieces": 3, "share": 15, "max_claim": "", "claim": 15})
	if march["O3"] != nil || march["O4"] != nil {
		t.Errorf("March has only offers a vendor pays for, on March's bills: %v", march)
	}
	// April: 40 more given, one A of three (30) back. The most is already claimed.
	april := claims("2021-04-01", "2021-04-30")
	check("April, at the most they pay", april["O1"], m{"bills": 1, "pieces": 0, "discount": 10, "share": 5, "claim": 0})
	check("April, a piece came back", april["O2"], m{"bills": 0, "pieces": -1, "claim": -5})
	check("April, one amount for the offer", april["O3"], m{"pays": "Rs 1000 in all", "bills": 1, "claim": 1000})
	check("May, the rest came back", claims("2021-05-01", "2021-05-31")["O1"], m{"bills": 0, "discount": -60, "share": -30, "claim": -25})
	check("all of it", claims("", "")["O1"], m{"bills": 2, "discount": 70, "gift_cost": 80, "share": 75, "claim": 75})
	check("all of the pieces", claims("", "")["O2"], m{"pieces": 0, "claim": 0})

	bills, err := VendorClaimBills("default", "2021-04-01", "2021-04-30", f.p+"V")
	if err != nil || len(bills) != 4 {
		t.Fatalf("April's bills behind the claim: %d, want 4 (%v) %v", len(bills), err, bills)
	}
	for _, b := range bills {
		if b["what"] == "Return" && b["offer"] == "O1" {
			check("the return", b, m{"bill": "B1", "date": "2021-04-20", "pieces": -1, "discount": -30, "gift_cost": 0, "store": f.p + "ST"})
		}
	}

	for _, c := range []struct {
		d  m
		ok bool
	}{
		{m{}, true}, {m{"vendor_pays": vendorPaysPct}, true}, {m{"vendor_rate": 5.0}, false},
		{m{"vendor": "V"}, false}, {m{"vendor": "V", "vendor_pays": vendorPaysPct}, false}, {m{"vendor": "V", "vendor_pays": vendorPaysPct, "vendor_rate": 101.0}, false},
		{m{"vendor": "V", "vendor_pays": vendorPaysFixed, "vendor_rate": 5000.0, "vendor_max_claim": -1.0}, false},
		{m{"vendor": "V", "vendor_pays": vendorPaysPiece, "vendor_rate": 150.0, "vendor_max_claim": 900.0}, true},
	} {
		if err := validateOfferFunding(c.d); (err == nil) != c.ok {
			t.Errorf("%v: %v", c.d, err)
		}
	}
}

// TestOfferLinePaise (663.9): the quote keeps each offer's share of each line.
func TestOfferLinePaise(t *testing.T) {
	f := newOfferFixture(t, "T663LNP-")
	f.offers(map[string]interface{}{"offer_type": offerTypeFlat, "discount_amount": 150})
	eval := f.price(OfferEvaluationInput{Lines: []OfferCartLine{{Sku: "A", Qty: 1, SalePrice: 600}, {Sku: "B", Qty: 1, SalePrice: 400}}})
	for _, a := range eval.Applied {
		if a.OfferID == f.p+"O1" && fmt.Sprint(a.LinePaise) == "[9000 6000]" {
			return
		}
	}
	t.Errorf("150 off 600 and 400 is 90 and 60: %+v", eval.Applied)
}
