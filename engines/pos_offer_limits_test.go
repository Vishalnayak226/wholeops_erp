package engines

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"wholeops_erp/db"
)

// TestOfferCostLimits (663.6): an offer's budget is a hard stop, its margin
// floor trims it item by item, and two tills cannot take the last use together.
func TestOfferCostLimits(t *testing.T) {
	f := newOfferFixture(t, "T663LIM-")
	hundred := func(sku string, qty int) []OfferCartLine {
		return []OfferCartLine{{Sku: sku, Qty: qty, SalePrice: 100}}
	}
	sold := func(id, status, customer string, off float64) {
		f.add(id, "POSCart", status, map[string]interface{}{"customer_id": customer,
			"applied_offers": []map[string]interface{}{{"offer_id": f.p + "O1", "discount": off}, {"offer_id": "ANOTHER", "discount": 900}}})
	}

	// --- budget ----------------------------------------------------------------------
	f.offers(map[string]interface{}{"offer_type": offerTypePercentage, "discount_pct": 10, "budget_amount": 100})
	sold("B1", "Paid", "C1", 40)
	sold("B2", "Settled", "C1", 20.5)
	sold("B3", "Cancelled", "C1", 500)
	for _, c := range []struct {
		qty int
		off float64
	}{{3, 30}, {4, 0}} { // 39.50 is left
		e := f.price(OfferEvaluationInput{Lines: hundred("A", c.qty)})
		if e.TotalDiscount != c.off {
			t.Errorf("%d items with 39.50 left: %.2f off, want %.2f", c.qty, e.TotalDiscount, c.off)
		}
		if c.off == 0 && e.why[f.p+"O1"] != "has used up its budget" {
			t.Errorf("why: %q", e.why[f.p+"O1"])
		}
	}
	if e := f.price(OfferEvaluationInput{Lines: hundred("A", 4), CartNumber: f.p + "B1"}); e.TotalDiscount != 40 {
		t.Errorf("a bill never counts itself: %.2f", e.TotalDiscount)
	}

	// --- margin floor -----------------------------------------------------------------
	f.add("COSTED", "Item", "Active", map[string]interface{}{"code": f.p + "COSTED", "name": "Costed", "sale_price": 100, "standard_cost": 80})
	inc := 80.0
	if info, err := GetItemTaxInfo("default", f.p+"COSTED"); err == nil && info.Taxable() {
		inc = round2(80 * (1 + info.GSTRate/100))
	}
	for _, c := range []struct {
		margin interface{}
		sku    string
		off    float64
	}{
		{nil, "COSTED", 60}, {"", "COSTED", 60}, {0, "COSTED", round2(2 * (100 - inc))}, {"0", "COSTED", round2(2 * (100 - inc))},
		{20, "COSTED", 0}, {0, "NOCOST", 60},
	} {
		f.offers(map[string]interface{}{"offer_type": offerTypePercentage, "discount_pct": 30, "keep_margin_pct": c.margin})
		if e := f.price(OfferEvaluationInput{Lines: hundred(f.p+c.sku, 2)}); e.TotalDiscount != c.off || e.LineDiscounts[0] != c.off {
			t.Errorf("keep %v on %s: %.2f off, want %.2f (cost with GST %.2f)", c.margin, c.sku, e.TotalDiscount, c.off, inc)
		}
	}

	// --- the last use, at the sale itself ---------------------------------------------
	check := func(o map[string]interface{}, cart posCart, want string) {
		t.Helper()
		f.offers(o)
		db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.documents WHERE id LIKE $1 AND doctype = 'POSCart'`, f.schema), f.p+"%")
		first, err := db.DB.Begin()
		if err != nil {
			t.Fatal(err)
		}
		defer first.Rollback()
		if err := holdOfferLimitsTx(first, f.schema, &cart, f.p+"T1"); err != nil {
			t.Fatalf("the first till: %v", err)
		}
		done := make(chan error, 1)
		go func() {
			second, err := db.DB.Begin()
			if err != nil {
				done <- err
				return
			}
			defer second.Rollback()
			done <- holdOfferLimitsTx(second, f.schema, &cart, f.p+"T2")
		}()
		if want != "" {
			select {
			case err := <-done:
				t.Fatalf("the second till did not wait: %v", err)
			case <-time.After(300 * time.Millisecond):
			}
		}
		if _, err := first.Exec(fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1, 'POSCart', $2, 'Paid', 'system')`, f.schema),
			f.p+"T1", fmt.Sprintf(`{"customer_id":"C1","applied_offers":[{"offer_id":"%[1]sO1","discount":60}],"items":[{"sku":"MUG","promotion_ref":"%[1]sO1"}]}`, f.p)); err != nil {
			t.Fatal(err)
		}
		if err := first.Commit(); err != nil {
			t.Fatal(err)
		}
		if err := <-done; (want == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), want)) {
			t.Errorf("%v: the second till: %v, want %q", o, err, want)
		}
	}
	bill := posCart{CustomerID: "C1", AppliedOffers: []AppliedOffer{{OfferID: f.p + "O1", Discount: 60}}}
	offline := bill
	offline.OfflineSynced = true
	giftBill := posCart{CustomerID: "C1", Items: []posCartLine{{Sku: "MUG", PromotionRef: f.p + "O1"}}}
	rule := func(k string, v interface{}) map[string]interface{} {
		return map[string]interface{}{"offer_type": offerTypeFlat, "discount_amount": 60, k: v}
	}
	check(rule("max_uses", 1), bill, "reached its limit")
	check(rule("max_uses_per_customer", 1), bill, "reached its limit")
	check(rule("budget_amount", 100), bill, "used up its budget")
	check(rule("max_uses", 1), offline, "")
	check(rule("min_qty", 1), bill, "")
	check(map[string]interface{}{"offer_type": offerTypeGiftWithPurchase, "gift_item": "MUG", "max_uses": 1}, giftBill, "reached its limit")

	// A gift that is all given away is no longer offered.
	if e := f.price(OfferEvaluationInput{Lines: hundred("A", 1)}); len(e.Gifts) != 0 || e.why[f.p+"O1"] != "has reached its limit" {
		t.Errorf("a gift at its limit: %+v %q", e.Gifts, e.why[f.p+"O1"])
	}

	// A line of two gifts from two offers is a use of each.
	db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.documents WHERE id LIKE $1 AND doctype = 'POSCart'`, f.schema), f.p+"%")
	if e := f.price(OfferEvaluationInput{Lines: hundred("A", 1)}); len(e.Gifts) != 1 {
		t.Errorf("a gift with its use left: %+v %q", e.Gifts, e.why[f.p+"O1"])
	}
	f.add("TWO", "POSCart", "Paid", map[string]interface{}{"customer_id": "C1", "items": POSCartItemsFromQuote(&QuoteResult{Lines: []QuoteLine{
		{Sku: "MUG", Qty: 2, PromotionRef: "ANOTHER," + f.p + "O1"}}})})
	if e := f.price(OfferEvaluationInput{Lines: hundred("A", 1)}); len(e.Gifts) != 0 || e.why[f.p+"O1"] != "has reached its limit" {
		t.Errorf("a gift given beside another: %+v %q", e.Gifts, e.why[f.p+"O1"])
	}

	// --- what an offer may be saved with ------------------------------------------------
	for k, v := range map[string]interface{}{"budget_amount": -1, "keep_margin_pct": 100, "discount_on": "Half", "offer_group": "A, B"} {
		if err := validateOffer(map[string]interface{}{"offer_type": offerTypeFlat, k: v}); err == nil {
			t.Errorf("%s = %v is refused", k, v)
		}
	}
}
