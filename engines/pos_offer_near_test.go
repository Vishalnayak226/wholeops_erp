// The automatic offer a bill is close to (item 663.11).

package engines

import (
	"testing"
)

// TestNearOffer: the till says "Rs 500 more" only when that much more really
// brings the offer - each case that says so is then bought and priced again.
func TestNearOffer(t *testing.T) {
	f := newOfferFixture(t, "T663NEAR-")
	type m = map[string]interface{}
	f.add("MUG", "Item", "Active", m{"code": f.p + "MUG", "name": "Mug", "sale_price": 300, "hsn_code": "6912", "tax_treatment": "Exempt"})
	f.add("COSTED", "Item", "Active", m{"code": f.p + "COSTED", "name": "Costed", "sale_price": 1500, "standard_cost": 1500})
	pct := func(more m) m {
		o := m{"offer_type": offerTypePercentage, "discount_pct": 10, "min_bill_amount": 2000}
		for k, v := range more {
			o[k] = v
		}
		return o
	}
	spend := func(more m) m {
		o := pct(more)
		o["offer_type"], o["slabs"] = offerTypeSpendSlabs, "2000=200; 5000=10%"
		if more["min_bill_amount"] == nil {
			delete(o, "min_bill_amount")
		}
		return o
	}
	bill := func(price float64) []OfferCartLine { return []OfferCartLine{{Sku: "A", Qty: 1, SalePrice: price}} }

	for _, c := range []struct {
		name   string
		offers []m
		lines  []OfferCartLine
		in     OfferEvaluationInput
		near   string
		more   float64
		own    bool
	}{
		{name: "Rs 500 short", offers: []m{pct(nil)}, lines: bill(1500), near: "O1", more: 500},
		{name: "to the paisa", offers: []m{pct(nil)}, lines: bill(1999.5), near: "O1", more: 0.5},
		{name: "half way", offers: []m{pct(nil)}, lines: bill(1000), near: "O1", more: 1000},
		{name: "not yet half way", offers: []m{pct(nil)}, lines: bill(999)},
		{name: "already there", offers: []m{pct(nil)}, lines: bill(2000)},
		{name: "the closest of two", offers: []m{pct(m{"min_bill_amount": 2500}), pct(nil)}, lines: bill(1500), near: "O2", more: 500},
		{name: "beside one the bill has", offers: []m{pct(m{"min_bill_amount": 0}), pct(nil)}, lines: bill(1500), near: "O2", more: 500},
		{name: "a spend slab", offers: []m{spend(nil)}, lines: bill(1500), near: "O1", more: 500},
		{name: "a slab and a higher minimum bill", offers: []m{spend(m{"min_bill_amount": 2400})}, lines: bill(1500), near: "O1", more: 900},
		{name: "a slab on some items", offers: []m{spend(m{"scope": offerScopeItem, "scope_value": "A"})},
			lines: append(bill(1500), OfferCartLine{Sku: "B", Qty: 1, SalePrice: 9000}), near: "O1", more: 500, own: true},
		{name: "a gift", offers: []m{pct(m{"offer_type": offerTypeGiftWithPurchase, "gift_item": f.p + "MUG", "gift_qty": 1})}, lines: bill(1500), near: "O1", more: 500},

		{name: "none of its items here", offers: []m{pct(m{"scope": offerScopeItem, "scope_value": "Z"})}, lines: bill(1500)},
		{name: "for another store", offers: []m{pct(m{"stores": "ELSEWHERE"})}, lines: bill(1500)},
		{name: "for gold customers", offers: []m{pct(m{"customer_tier": "Gold"})}, lines: bill(1500)},
		{name: "over", offers: []m{pct(m{"valid_to": "2020-01-31"})}, lines: bill(1500)},
		{name: "more items as well", offers: []m{pct(m{"min_qty": 3})}, lines: bill(1500)},
		{name: "a gift for two items", offers: []m{pct(m{"offer_type": offerTypeGiftWithPurchase, "gift_item": f.p + "MUG", "gift_qty": 1, "buy_qty": 2})}, lines: bill(1500)},
		{name: "a quantity slab", offers: []m{pct(m{"offer_type": offerTypeQtySlabs, "slabs": "5=10%"})}, lines: bill(1500)},
		{name: "only with a coupon", offers: []m{pct(m{"coupon_only": "Yes"})}, lines: bill(1500)},
		{name: "with its own code", offers: []m{pct(m{"coupon_code": "T663NEAR"})}, lines: bill(1500), in: OfferEvaluationInput{CouponCodes: []string{"T663NEAR"}}},
		{name: "paid another way", offers: []m{pct(m{"pay_modes": "UPI"})}, lines: bill(1500), in: OfferEvaluationInput{PaidBy: POSPaidBy("Cash", "")}},
		{name: "after an offer that stands alone", offers: []m{pct(m{"min_bill_amount": 0, "stackable": "No"}), pct(nil)}, lines: bill(1500)},
		{name: "one that would end the offer it has", offers: []m{pct(m{"stackable": "No"}), pct(m{"min_bill_amount": 0})}, lines: bill(1500)},
		{name: "another of its group is on", offers: []m{pct(m{"offer_group": "G"}), pct(m{"min_bill_amount": 0, "offer_group": "g"})}, lines: bill(1500)},
		{name: "its budget is too small", offers: []m{pct(m{"budget_amount": 100})}, lines: bill(1500)},
		{name: "at the price floor", offers: []m{pct(m{"keep_margin_pct": 0})}, lines: []OfferCartLine{{Sku: f.p + "COSTED", Qty: 1, SalePrice: 1500}}},
		{name: "taken off by the cashier", offers: []m{pct(nil)}, lines: bill(1500), in: OfferEvaluationInput{SkipOffers: []string{f.p + "O1"}}},
	} {
		f.offers(c.offers...)
		c.in.Lines = c.lines
		e := f.price(c.in)
		switch near := e.NearOffer; {
		case c.near == "" && near != nil:
			t.Errorf("%s: %+v, want nothing said", c.name, *near)
		case c.near != "" && (near == nil || *near != NearOffer{Name: c.near, Amount: c.more, OwnItems: c.own}):
			t.Errorf("%s: %+v, want %s for Rs %.2f more", c.name, near, c.near, c.more)
		case c.near != "":
			had := len(e.Applied) + len(e.Gifts)
			c.in.Lines = append([]OfferCartLine{{Sku: "A", Qty: 1, SalePrice: c.more}}, c.lines...)
			if e := f.price(c.in); len(e.Applied)+len(e.Gifts) != had+1 {
				t.Errorf("%s: Rs %.2f more brought nothing", c.name, c.more)
			}
		}
	}

	// It reaches the till with the quote, and never the price.
	f.offers(pct(nil))
	q, err := ResolvePOSQuote("default", QuoteRequest{Location: "STORE-663", Lines: []QuoteLineRequest{{Sku: f.p + "MUG", Qty: 5}}})
	if err != nil {
		t.Fatal(err)
	}
	if q.NearOffer == nil || q.NearOffer.Amount != 500 || q.OfferDiscount != 0 {
		t.Errorf("the quote says %+v with %.2f off", q.NearOffer, q.OfferDiscount)
	}
}
