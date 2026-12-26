// Which gift a bill gets, and offers that let the customer choose it (item
// 663.8).

package engines

import (
	"strings"
	"testing"
)

// TestGiftPairing: every gift line finds a gift the bill earned when any way
// of pairing them does, and a coupon's gift is used last.
func TestGiftPairing(t *testing.T) {
	gift := func(offer, voucher string, qty int, codes string) EligibleGift {
		return EligibleGift{OfferID: offer, Voucher: voucher, Qty: qty, set: offerCodeSet(codes)}
	}
	type line struct {
		sku string
		qty int
	}
	for _, c := range []struct {
		name  string
		gifts []EligibleGift
		lines []line
		paid  string // units that found a gift, a line each
		used  string // offer[+coupon] a line
	}{
		{"one gift, one line", []EligibleGift{gift("O1", "", 1, "MUG")}, []line{{"MUG", 1}}, "1", "O1"},
		{"more than earned", []EligibleGift{gift("O1", "", 1, "MUG")}, []line{{"MUG", 3}}, "1", "O1"},
		{"another item", []EligibleGift{gift("O1", "", 1, "MUG")}, []line{{"PEN", 1}}, "0", ""},
		{"two of a choice, in any mix", []EligibleGift{gift("O1", "", 2, "MUG,PEN")}, []line{{"MUG", 1}, {"PEN", 1}}, "11", "O1 O1"},
		{"the first line gives way", []EligibleGift{gift("O1", "", 1, "MUG,PEN"), gift("O2", "", 1, "MUG")}, []line{{"MUG", 1}, {"PEN", 1}}, "11", "O2 O1"},
		{"one line from two offers", []EligibleGift{gift("O1", "", 1, "MUG"), gift("O2", "", 1, "MUG")}, []line{{"MUG", 2}}, "2", "O1,O2"},
		{"the coupon is kept", []EligibleGift{gift("O1", "CODE", 1, "MUG"), gift("O2", "", 1, "MUG")}, []line{{"MUG", 1}}, "1", "O2"},
		{"the coupon is needed", []EligibleGift{gift("O1", "CODE", 1, "MUG"), gift("O2", "", 1, "MUG")}, []line{{"MUG", 2}}, "2", "O1,O2+CODE"},
		{"the same gift on two lines", []EligibleGift{gift("O1", "", 2, "MUG")}, []line{{"MUG", 1}, {"mug", 1}}, "11", "O1 O1"},
	} {
		p := newGiftPairing(c.gifts)
		paid := ""
		for i, l := range c.lines {
			paid += string(rune('0' + p.add(i, l.qty, l.sku, "")))
		}
		var used []string
		for i := range c.lines {
			offers, coupon := p.paidFor(i)
			if coupon != "" {
				offers += "+" + coupon
			}
			used = append(used, offers)
		}
		if got := strings.Join(used, " "); paid != c.paid || got != c.used {
			t.Errorf("%s: %s units with %q, want %s with %q", c.name, paid, got, c.paid, c.used)
		}
	}
}

// TestGiftChoice: the till names the choices, the bill takes any of them, and
// the free line says which offer gave it.
func TestGiftChoice(t *testing.T) {
	f := newOfferFixture(t, "T663GFT-")
	type m = map[string]interface{}
	item := func(code, name string, price float64, more m) {
		d := m{"code": f.p + code, "name": name, "sale_price": price, "hsn_code": "6912", "tax_treatment": "Exempt"}
		for k, v := range more {
			d[k] = v
		}
		f.add(code, "Item", "Active", d)
	}
	promo := m{"sellability": SellPromoOnly}
	item("SHIRT", "Shirt", 1000, nil)
	item("MUG", "Mug", 100, promo)
	item("PEN", "Pen", 150, promo)
	item("CAP", "Cap", 120, promo)
	item("BAG", "Bag", 90, promo)
	list := func(codes ...string) string { return f.p + strings.Join(codes, ", "+f.p) }

	for _, c := range []struct {
		name string
		o    m
		want string
	}{
		{"one gift", m{"gift_item": f.p + "MUG"}, "Mug"},
		{"a gift or another", m{"gift_item": f.p + "MUG", "get_list": list("PEN", "MUG")}, "Mug or Pen"},
		{"a list alone", m{"get_list": list("PEN", "CAP", "MUG")}, "Pen or Cap or Mug"},
		{"a long list", m{"get_list": list("PEN", "CAP", "MUG", "BAG")}, "Pen or any of 3 more"},
	} {
		c.o["offer_type"], c.o["gift_qty"] = offerTypeGiftWithPurchase, 1.0
		f.offers(c.o)
		e := f.price(OfferEvaluationInput{Lines: []OfferCartLine{{Sku: f.p + "SHIRT", Qty: 1, SalePrice: 1000}}})
		if len(e.Gifts) != 1 || e.Gifts[0].GiftName != c.want || e.Gifts[0].GiftItem == "" {
			t.Errorf("%s: %+v, want %q", c.name, e.Gifts, c.want)
		}
	}

	// Try it says which gifts the till would charge for: only a promo-only item is free.
	tried, err := TryOffer("default", m{"offer_type": offerTypeGiftWithPurchase, "scope": offerScopeBill, "gift_item": f.p + "SHIRT", "get_list": list("MUG"), "gift_qty": 1.0},
		[]OfferTryLine{{Qty: 1, SalePrice: 1000}})
	if err != nil || strings.Join(tried.Charged, ",") != "Shirt" {
		t.Errorf("an ordinary item as a gift is named: %+v %v", tried, err)
	}

	quote := func(lines ...QuoteLineRequest) (*QuoteResult, error) {
		return ResolvePOSQuote("default", QuoteRequest{Location: "STORE-663", Lines: append([]QuoteLineRequest{{Sku: f.p + "SHIRT", Qty: 1}}, lines...)})
	}
	f.offers(m{"offer_type": offerTypeGiftWithPurchase, "get_list": list("MUG", "PEN"), "gift_qty": 2.0})
	q, err := quote(QuoteLineRequest{Sku: f.p + "PEN", Qty: 1}, QuoteLineRequest{Sku: f.p + "MUG", Qty: 1})
	if err != nil {
		t.Fatalf("one of each: %v", err)
	}
	if q.Total != 1000 || q.Gifts[0].Taken != 2 || q.Lines[1].PriceSource != PriceSourceGWP || q.Lines[1].PromotionRef != f.p+"O1" || q.Lines[2].PromotionRef != f.p+"O1" {
		t.Errorf("one of each: total %.2f, gifts %+v, lines %+v", q.Total, q.Gifts, q.Lines)
	}
	if q, err = quote(); err != nil || q.Gifts[0].Taken != 0 {
		t.Errorf("not taken yet: %+v %v", q, err)
	}
	for _, c := range []struct {
		name  string
		lines []QuoteLineRequest
		want  string
	}{
		{"not on the list", []QuoteLineRequest{{Sku: f.p + "CAP", Qty: 1}}, "has not earned it"},
		{"too many of one", []QuoteLineRequest{{Sku: f.p + "PEN", Qty: 3}}, "earned 2 of"},
		{"too many together", []QuoteLineRequest{{Sku: f.p + "PEN", Qty: 2}, {Sku: f.p + "MUG", Qty: 1}}, "more gifts than the 2 it earned"},
	} {
		if _, err := quote(c.lines...); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.name, err, c.want)
		}
	}
}
