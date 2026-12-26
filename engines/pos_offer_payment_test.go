// Offers for a way of paying (item 663.8).

package engines

import (
	"strings"
	"testing"
)

func TestOfferPaidBy(t *testing.T) {
	f := newOfferFixture(t, "T663PAY-")
	type m = map[string]interface{}
	const hdfc = "T663 HDFC Card"
	f.add("HDFC", "POSTender", "Active", m{"name": hdfc, "kind": "Card"})
	f.add("SHIRT", "Item", "Active", m{"code": f.p + "SHIRT", "name": "Shirt", "sale_price": 1000.0, "hsn_code": "6109", "tax_treatment": "Exempt"})
	line := []OfferCartLine{{Sku: "A", Qty: 1, SalePrice: 1000}}

	for _, c := range []struct {
		name string
		for_ string
		paid []POSTender
		off  float64
	}{
		{"any way", "", nil, 100},
		{"nothing chosen yet", "UPI", nil, 0},
		{"by UPI", "UPI", POSPaidBy("UPI", ""), 100},
		{"typed in small letters", "upi", POSPaidBy("UPI", ""), 100},
		{"by card instead", "UPI", POSPaidBy("Card", ""), 0},
		{"a blank mode is cash", "Cash", POSPaidBy("", ""), 100},
		{"one bank's card", hdfc, POSPaidBy("Card", hdfc), 100},
		{"another card", hdfc, POSPaidBy("Card", "Axis"), 0},
		{"any card takes the bank's", "Card", POSPaidBy("Card", hdfc), 100},
		{"part in cash", "UPI", POSPaidBy("UPI", "", POSTender{Mode: "Cash", Amount: 10}), 0},
		{"both parts listed", "UPI, Cash", POSPaidBy("UPI", "", POSTender{Mode: "Cash", Amount: 10}), 100},
		{"part by gift card", "UPI", POSPaidBy("UPI", "", POSTender{Mode: PaidByGiftCard, Amount: 10}), 0},
	} {
		f.offers(m{"offer_type": offerTypePercentage, "discount_pct": 10.0, "pay_modes": c.for_})
		e := f.price(OfferEvaluationInput{Lines: line, PaidBy: c.paid})
		if e.TotalDiscount != c.off {
			t.Errorf("%s: %.2f off, want %.2f", c.name, e.TotalDiscount, c.off)
		}
		if c.for_ == "" {
			if len(e.PayOffers) != 0 {
				t.Errorf("%s: %+v, want no payment offer", c.name, e.PayOffers)
			}
		} else if len(e.PayOffers) != 1 || e.PayOffers[0].On != (c.off > 0) || e.PayOffers[0].Name != "O1" {
			t.Errorf("%s: %+v, want one, on=%v", c.name, e.PayOffers, c.off > 0)
		}
	}

	// An offer the bill does not meet for another reason is not offered.
	f.offers(m{"offer_type": offerTypePercentage, "discount_pct": 10.0, "pay_modes": "UPI", "min_bill_amount": 5000.0})
	if e := f.price(OfferEvaluationInput{Lines: line}); len(e.PayOffers) != 0 {
		t.Errorf("a bill too small: %+v", e.PayOffers)
	}
	// A typed code says how to pay.
	f.offers(m{"offer_type": offerTypePercentage, "discount_pct": 10.0, "pay_modes": "UPI, " + hdfc, "coupon_code": "T663UPI"})
	q, err := ResolvePOSQuote("default", QuoteRequest{Location: "STORE-663", CouponCodes: []string{"T663UPI"}, PaidBy: POSPaidBy("Cash", ""),
		Lines: []QuoteLineRequest{{Sku: f.p + "SHIRT", Qty: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	if q.OfferDiscount != 0 || !strings.Contains(q.CouponMessages["T663UPI"], "paid by UPI or "+hdfc) {
		t.Errorf("a code for another way of paying: %.2f %v", q.OfferDiscount, q.CouponMessages)
	}

	// The price follows the payment, so checkout refuses the other price.
	f.offers(m{"offer_type": offerTypePercentage, "discount_pct": 10.0, "pay_modes": PaidByGiftCard})
	quote := func(paid ...POSTender) *QuoteResult {
		t.Helper()
		q, err := ResolvePOSQuote("default", QuoteRequest{Location: "STORE-663", PaidBy: POSPaidBy("Cash", "", paid...),
			Lines: []QuoteLineRequest{{Sku: f.p + "SHIRT", Qty: 1}}})
		if err != nil {
			t.Fatal(err)
		}
		return q
	}
	card := func(amount float64) POSTender { return POSTender{Mode: PaidByGiftCard, Amount: amount} }
	part, all := quote(card(899)), quote(card(900))
	if part.Total != 1000 || all.Total != 900 || !all.PayOffers[0].On {
		t.Errorf("a gift card for part of the bill %.2f, for all of it %.2f", part.Total, all.Total)
	}
	if !QuoteIsStale(part.Version, all) {
		t.Error("another way of paying keeps the old price")
	}

	for name, c := range map[string]struct{ typ, modes, want string }{
		"none":              {offerTypePercentage, "", ""},
		"kinds and a card":  {offerTypeFlat, "cash, UPI, " + hdfc + ", Store Credit", ""},
		"a typing slip":     {offerTypeFlat, "UPI, Csah", "Csah"},
		"points on payment": {offerTypeBonusPoints, "UPI", "leave Paid by blank"},
	} {
		err := validateOfferPaidBy("default", m{"offer_type": c.typ, "pay_modes": c.modes})
		if (err == nil) != (c.want == "") || (err != nil && !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}
