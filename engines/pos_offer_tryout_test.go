package engines

import (
	"strings"
	"testing"

	"wholeops_erp/db"
)

// TestTryOffer (663.4): the form's offer on sample lines - the BRD's slab sum,
// its saved self left out, live offers beside it, and nothing written.
func TestTryOffer(t *testing.T) {
	f := newOfferFixture(t, "T663TRY-")
	try := func(doc map[string]interface{}, prices ...float64) *OfferTryout {
		t.Helper()
		var lines []OfferTryLine
		for _, p := range prices {
			lines = append(lines, OfferTryLine{Qty: 1, SalePrice: p})
		}
		out, err := TryOffer("default", doc, lines)
		if err != nil {
			t.Fatalf("try: %v", err)
		}
		return out
	}

	slabs := map[string]interface{}{"name": "Slabs", "offer_type": offerTypeItemSlabs, "scope": offerScopeCategory, "scope_value": "Shoes",
		"slabs": "0-500=5%; 500-1000=10%; 1000+=15%", "coupon_code": "SECRET", "valid_from": "2099-01-01", "stores": "S9"}
	f.offers(map[string]interface{}{"offer_type": offerTypePercentage, "discount_pct": 50, "scope": offerScopeItem, "scope_value": "OTHER"})
	var before int
	count := func() (n int) {
		if err := db.DB.QueryRow(`SELECT COUNT(*) FROM ` + f.schema + `.documents`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return
	}
	before = count()

	out := try(slabs, 500, 750, 1000, 1200)
	var got []float64
	for _, l := range out.Lines {
		got = append(got, l.Discount)
	}
	if len(got) != 4 || got[0] != 25 || got[1] != 75 || got[2] != 100 || got[3] != 180 || out.Discount != 380 || out.Net != 3070 {
		t.Errorf("slabs: %v, off %v, net %v; want 25 75 100 180, 380, 3070", got, out.Discount, out.Net)
	}
	want := "By the price of each item in category Shoes: Rs 0 to 500 5% off, Rs 500 to 1000 10% off, Rs 1000 and above 15% off · with code SECRET · at S9 · from 2099-01-01"
	if out.Words != want {
		t.Errorf("words:\n%s\nwant\n%s", out.Words, want)
	}
	if len(out.Others) != 1 || out.Others[0].Name != "O1" || out.Others[0].Why == "" {
		t.Errorf("the live offer that gave nothing says why: %+v", out.Others)
	}

	// The saved offer gives 10%; the form says 20%: only the form's counts.
	f.offers(map[string]interface{}{"offer_type": offerTypePercentage, "discount_pct": 10},
		map[string]interface{}{"offer_type": offerTypeFlat, "discount_amount": 30})
	out = try(map[string]interface{}{"id": f.p + "O1", "name": "O1", "offer_type": offerTypePercentage, "discount_pct": 20.0, "scope": offerScopeBill}, 1000)
	if out.Discount != 200 || out.Net != 770 || out.Lines[0].OtherOff != 30 || len(out.Others) != 1 || out.Others[0].Discount != 30 {
		t.Errorf("edited offer beside a live one: %+v", out)
	}
	// One that does not apply says what is missing.
	out = try(map[string]interface{}{"offer_type": offerTypePercentage, "discount_pct": 15.0, "scope": offerScopeBill, "min_bill_amount": 2000.0, "max_discount_amount": 1500.0}, 1500)
	if out.Discount != 0 || !strings.Contains(out.Why, "Rs 500 more") || out.Words != "15% off the bill · up to Rs 1500 · on a bill of Rs 2000 or more" {
		t.Errorf("below the minimum: %+v", out)
	}
	// Slabs not reached yet say where they start, not that the items are wrong.
	for _, c := range []struct{ typ, slabs, why string }{
		{offerTypeSpendSlabs, "2000=200; 5000=10%", "starts at Rs 2000 - Rs 500 more"},
		{offerTypeQtySlabs, "3=10%; 2=5%", "starts at 2 items - 1 more"},
		{offerTypeItemSlabs, "2000+=10%", "takes nothing off the items on this bill"},
	} {
		if out = try(map[string]interface{}{"offer_type": c.typ, "slabs": c.slabs, "scope": offerScopeBill}, 1500); out.Discount != 0 || out.Why != c.why {
			t.Errorf("%s %s on 1500: %.2f off, why %q, want %q", c.typ, c.slabs, out.Discount, out.Why, c.why)
		}
	}
	if n := count(); n != before+1 { // the fixture's second offer
		t.Errorf("trying an offer wrote records: %d, had %d", n, before)
	}

	for name, doc := range map[string]map[string]interface{}{
		"overlapping slabs": {"offer_type": offerTypeItemSlabs, "scope": offerScopeBill, "slabs": "0-600=5%; 500+=10%"},
		"no get qty":        {"offer_type": offerTypeBuyXGetY, "scope": offerScopeBill, "buy_qty": 2.0},
	} {
		if _, err := TryOffer("default", doc, []OfferTryLine{{Qty: 1, SalePrice: 100}}); err == nil {
			t.Errorf("%s: want the save's own error", name)
		}
	}
	if _, err := TryOffer("default", slabs, []OfferTryLine{{Qty: 0, SalePrice: 100}}); err == nil {
		t.Error("a line with no quantity is refused")
	}
}

// TestOfferWords: every offer type reads as a sentence, conditions included.
func TestOfferWords(t *testing.T) {
	for _, c := range []struct {
		doc  map[string]interface{}
		want string
	}{
		{map[string]interface{}{"offer_type": offerTypeFlat, "discount_amount": 200.0, "scope": offerScopeBill, "stackable": "No"}, "Rs 200 off the bill · not with other offers"},
		{map[string]interface{}{"offer_type": offerTypeBuyXGetY, "buy_qty": 2.0, "get_qty": 1.0, "scope": offerScopeSKUList, "scope_value": "A,B"}, "Buy 2 get 1 free on 2 listed items"},
		{map[string]interface{}{"offer_type": offerTypeBuyAGetB, "buy_qty": 1.0, "get_qty": 1.0, "get_discount_pct": 50.0, "get_list": "C", "scope": offerScopeItem, "scope_value": "A"}, "Buy 1 of item A, get 1 of 1 listed item at 50% off"},
		{map[string]interface{}{"offer_type": offerTypeItemSlabs, "slabs": "0-5000=300", "scope": offerScopeItem}, "By the price of each item in the bill: Rs 0 to 5000 Rs 300 off"},
		{map[string]interface{}{"offer_type": offerTypeBundlePrice, "bundle_qty": 3.0, "bundle_price": 999.0, "scope": offerScopeCategory, "scope_value": "Tees"}, "Any 3 of category Tees for Rs 999"},
		{map[string]interface{}{"offer_type": offerTypeSpendSlabs, "slabs": "2000=200; 5000=10%", "scope": offerScopeBill}, "On the bill: from Rs 2000 Rs 200 off, from Rs 5000 10% off"},
		{map[string]interface{}{"offer_type": offerTypeQtySlabs, "slabs": "2=5%; 3=10%", "scope": offerScopeBill}, "On the bill: from 2 items 5% off, from 3 items 10% off"},
		{map[string]interface{}{"offer_type": offerTypeGiftWithPurchase, "gift_item": "MUG", "gift_qty": 1.0, "min_bill_amount": 3000.0, "scope": offerScopeBill}, "Free gift with the bill: 1 × MUG · on a bill of Rs 3000 or more"},
		{map[string]interface{}{"offer_type": offerTypeBonusPoints, "bonus_basis": "Spend", "bonus_spend_step": 100.0, "bonus_points": 2.0, "scope": offerScopeBill}, "2 bonus points for every Rs 100 spent on the bill"},
		{map[string]interface{}{"offer_type": offerTypePercentage, "discount_pct": 12.5, "scope": offerScopeBill, "days": "Sat, Sun", "hour_from": "10:00", "budget_amount": 5000.0,
			"keep_margin_pct": 0.0, "offer_group": "EOSS", "discount_on": offerOnWhatIsLeft, "max_uses": 1.0, "coupon_only": "Yes"},
			"12.5% off the bill · with a coupon · on Sun, Sat · 10:00 to 23:59 · 1 bill in all · budget Rs 5000 · never below cost · on what other offers leave · best of group EOSS"},
	} {
		if got := offerWords(offerRuleFrom("X", c.doc)); got != c.want {
			t.Errorf("\n got %s\nwant %s", got, c.want)
		}
	}
}
