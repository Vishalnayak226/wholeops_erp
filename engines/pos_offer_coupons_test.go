package engines

import (
	"encoding/json"
	"strings"
	"testing"
	"wholeops_erp/db"
)

// Item 663.2's rules without a database: which offers a code opens, the words
// for an offer a bill does not meet, and one use per coupon however many
// offers and free items it gave.
func TestCouponOffersPure(t *testing.T) {
	grant := func(alone bool) *couponGrant {
		return &couponGrant{code: "CPN", offers: map[string]bool{"SHARED": true, "HIDDEN": true, "OPEN": true}, alone: alone}
	}
	rules := []offerRule{{id: "SHARED", couponCode: "save10"}, {id: "HIDDEN", couponOnly: true}, {id: "OPEN"}, {id: "OTHER", couponOnly: true}}
	for _, c := range []struct {
		name          string
		typed         []string
		alone, gift   bool
		rule          int
		code, voucher string
		ok            bool
	}{
		{"the offer's own code", []string{"SAVE10"}, false, false, 0, "SAVE10", "", true},
		{"its own code wins over the coupon", []string{"SAVE10", "CPN"}, false, false, 0, "SAVE10", "", true},
		{"the coupon opens a coded offer", []string{"CPN"}, false, false, 0, "CPN", "CPN", true},
		{"the coupon opens a hidden offer", []string{"CPN"}, false, false, 1, "CPN", "CPN", true},
		{"an offer every bill gets is not the coupon's", []string{"CPN"}, false, false, 2, "", "", true},
		{"a hidden offer the coupon does not give", []string{"CPN"}, false, false, 3, "", "", false},
		{"alone closes the bill's own offers", []string{"CPN"}, true, false, 2, "", "", false},
		{"alone leaves free gifts", []string{"CPN"}, true, true, 2, "", "", true},
	} {
		var g *couponGrant
		if strings.Contains(strings.Join(c.typed, " "), "CPN") {
			g = grant(c.alone)
		}
		code, voucher, ok := newOfferCodes(c.typed, rules, g).opens(rules[c.rule], c.gift)
		if code != c.code || voucher != c.voucher || ok != c.ok {
			t.Errorf("%s: %q %q %v, want %q %q %v", c.name, code, voucher, ok, c.code, c.voucher, c.ok)
		}
	}
	uses := couponUses([]AppliedOffer{
		{OfferID: "A", Voucher: "CPN", Discount: 100}, {OfferID: "B", Voucher: "CPN", Discount: 50.5},
		{OfferID: "AUTO", Discount: 10}, {OfferID: "VOUCHER:X", OfferType: OfferTypeVoucher, CouponCode: "X", Discount: 20},
	}, []posCartLine{{Sku: "MUG", PromotionCode: "cpn"}, {Sku: "PEN", PromotionCode: "GIFT1"}, {Sku: "SHIRT"}})
	if len(uses) != 3 || uses[0] != (couponUse{"CPN", 15050}) || uses[1] != (couponUse{"X", 2000}) || uses[2] != (couponUse{"GIFT1", 0}) {
		t.Errorf("one use per coupon: %+v", uses)
	}
	for _, c := range []struct {
		v    Voucher
		want string
	}{
		{Voucher{DiscountType: "Percentage", DiscountValue: 12.5}, "12.5% off"},
		{Voucher{DiscountType: "Percentage", DiscountValue: 15, MaxDiscount: 1500}, "15% off, up to Rs 1500"},
		{Voucher{DiscountType: "Flat", DiscountValue: 200}, "Rs 200 off"},
	} {
		if got := newCouponWords("x").gives(c.v); got != c.want {
			t.Errorf("coupon words %q, want %q", got, c.want)
		}
	}
	if d, err := voucherAmountPaise(Voucher{Code: "H", DiscountType: "Percentage", DiscountValue: 12.5}, 100000); err != nil || d != 12500 {
		t.Errorf("12.5%% of 1000: %d %v", d, err)
	}
	if _, err := voucherAmountPaise(Voucher{Code: "O", DiscountType: voucherTypeOffer}, 100000); err == nil {
		t.Errorf("a coupon that gives an offer has no amount of its own")
	}
	for _, c := range []struct{ prefix, want string }{{"", "C"}, {"diwali-", "DIWALI-"}} {
		if p, n, err := couponCodeShape(CouponBatchInput{Prefix: c.prefix}); err != nil || p != c.want || n != 10 {
			t.Errorf("code shape %q: %q %d %v", c.prefix, p, n, err)
		}
	}
	for _, in := range []CouponBatchInput{{Prefix: "TOO LONG"}, {Prefix: "ABCDEFGHIJKLM"}, {Length: 5}, {Length: 17}} {
		if _, _, err := couponCodeShape(in); err == nil {
			t.Errorf("code shape %+v is refused", in)
		}
	}
}

// Item 663.2 on real bills: one coupon gives any offer or a mix of them, is
// refused with a reason when it cannot, and is spent once with the sale.
func TestCouponOffersAtTill(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID, schemaName := uniqueLifecycleTenant(t)
	defer dropLifecycleTenant(tenantID, schemaName)
	if _, err := ProvisionTenantSchema(tenantID, schemaName, "0.1.0-test"); err != nil {
		t.Fatalf("ProvisionTenantSchema: %v", err)
	}
	put := func(id, doctype, status string, data map[string]interface{}) {
		t.Helper()
		if data["code"] == nil {
			data["code"] = id
		}
		data["status"] = status
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec("INSERT INTO "+schemaName+`.documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, $4, 'system')
			ON CONFLICT (id) DO UPDATE SET data = EXCLUDED.data, status = EXCLUDED.status`, id, doctype, string(raw), status); err != nil {
			t.Fatalf("put %s: %v", id, err)
		}
	}
	type m = map[string]interface{}
	const loc = "STORE-663"
	put("SHIRT", "Item", "Active", m{"name": "Shirt", "sale_price": 1000.0, "hsn_code": "6109", "tax_treatment": "Exempt"})
	put("SOCKS", "Item", "Active", m{"name": "Socks", "sale_price": 400.0, "hsn_code": "6115", "tax_treatment": "Exempt"})
	put("MUG", "Item", "Active", m{"name": "Mug", "sale_price": 100.0, "hsn_code": "6912", "tax_treatment": "Exempt", "sellability": SellPromoOnly})
	if _, err := PostInventoryLedger(tenantID, loc, []interface{}{m{"sku": "SHIRT", "qty": 100.0}, m{"sku": "SOCKS", "qty": 100.0}, m{"sku": "MUG", "qty": 10.0}}, false); err != nil {
		t.Fatal(err)
	}
	put("OF-15", "Offer", "Active", m{"name": "15% up to 1500", "offer_type": offerTypePercentage, "scope": "Bill", "discount_pct": 15, "max_discount_amount": 1500, "coupon_only": "Yes", "stackable": "No", "priority": 5})
	put("OF-SLAB", "Offer", "Active", m{"name": "By price", "offer_type": offerTypeItemSlabs, "scope": "Bill", "slabs": testItemSlabs, "coupon_only": "Yes", "stackable": "Yes", "priority": 4})
	put("OF-MUG", "Offer", "Active", m{"name": "Free mug", "offer_type": offerTypeGiftWithPurchase, "scope": "Bill", "gift_item": "MUG", "gift_qty": 1, "min_bill_amount": 1000, "coupon_only": "Yes", "priority": 6})
	put("OF-BIG", "Offer", "Active", m{"name": "Big bill", "offer_type": offerTypeFlat, "scope": "Bill", "discount_amount": 500, "min_bill_amount": 5000, "coupon_only": "Yes", "priority": 7})
	coupon := func(code, offers string, more m) {
		t.Helper()
		d := m{"code": code, "discount_type": voucherTypeOffer, "offers": offers}
		for k, v := range more {
			d[k] = v
		}
		if err := validateVoucherFields(d); err != nil {
			t.Fatalf("coupon %s: %v", code, err)
		}
		if err := checkCouponOffers(tenantID, d); err != nil {
			t.Fatalf("coupon %s: %v", code, err)
		}
		put("V-"+code, "Voucher", "Active", d)
	}
	coupon("CAP15", "OF-15", nil)
	coupon("SLABS", "OF-SLAB", nil)
	coupon("MUGS", "OF-MUG", m{"max_uses": 1.0})
	coupon("MIX", "OF-SLAB, OF-MUG", m{"max_uses": 1.0})
	coupon("BIG", "OF-BIG", nil)
	coupon("VIPONLY", "OF-15", m{"customer_id": "CUST-VIP"})
	coupon("NOTWITH", "OF-15", m{"not_with_offers": "Yes"})
	put("V-FLAT", "Voucher", "Active", m{"code": "FLAT50", "discount_type": "Flat", "discount_value": 50.0})

	quoteOf := func(lines []QuoteLineRequest, cust string, codes ...string) *QuoteResult {
		t.Helper()
		q, err := ResolvePOSQuote(tenantID, QuoteRequest{Location: loc, CustomerID: cust, CouponCodes: codes, Lines: lines})
		if err != nil {
			t.Fatalf("quote %v: %v", codes, err)
		}
		return q
	}
	shirts := func(n int, codes ...string) *QuoteResult {
		t.Helper()
		return quoteOf([]QuoteLineRequest{{Sku: "SHIRT", Qty: n}}, "", codes...)
	}
	// U05: 15% capped at 1500.
	for n, want := range map[int]float64{2: 300, 10: 1500, 12: 1500} {
		if q := shirts(n, "cap15"); q.OfferDiscount != want || len(q.AppliedOffers) != 1 || q.AppliedOffers[0].Voucher != "CAP15" || len(q.UnmatchedCodes) != 0 {
			t.Fatalf("15%% up to 1500 on %d000: %.2f %+v unmatched %v", n, q.OfferDiscount, q.AppliedOffers, q.CouponMessages)
		}
	}
	// Coupon-only offers stay off bills without the coupon, and off the web price.
	if q := shirts(6); q.OfferDiscount != 0 || len(q.Gifts) != 0 {
		t.Fatalf("no coupon, no coupon offer: %.2f %+v", q.OfferDiscount, q.Gifts)
	}
	// Slabs by the piece: 1000 is 10%, 400 is 5%.
	two := []QuoteLineRequest{{Sku: "SHIRT", Qty: 1}, {Sku: "SOCKS", Qty: 2}}
	if q := quoteOf(two, "", "SLABS"); q.OfferDiscount != 140 || q.Lines[0].OfferShare != 100 || q.Lines[1].OfferShare != 40 {
		t.Fatalf("a slab coupon: %.2f, lines %+v", q.OfferDiscount, q.Lines)
	}
	// The reasons a cashier reads out.
	for code, want := range map[string]string{
		"BIG": "Rs 4000 more", "VIPONLY": "customer", "MUGS": "",
	} {
		q := shirts(1, code)
		if want == "" {
			if len(q.Gifts) != 1 || q.Gifts[0].Voucher != "MUGS" || len(q.UnmatchedCodes) != 0 {
				t.Fatalf("a coupon for a free mug: %+v %v", q.Gifts, q.CouponMessages)
			}
			continue
		}
		if q.OfferDiscount != 0 || !strings.Contains(q.CouponMessages[code], want) {
			t.Errorf("%s: %.2f %q, want words %q", code, q.OfferDiscount, q.CouponMessages[code], want)
		}
	}
	// One coupon on a bill, whichever kind comes second.
	if q := shirts(2, "CAP15", "FLAT50"); q.OfferDiscount != 300 || !strings.Contains(q.CouponMessages["FLAT50"], "one voucher per bill") {
		t.Errorf("two coupons: %.2f %v", q.OfferDiscount, q.CouponMessages)
	}
	if q := shirts(2, "CAP15", "SLABS"); q.OfferDiscount != 300 || !strings.Contains(q.CouponMessages["SLABS"], "one voucher per bill") {
		t.Errorf("two offer coupons: %.2f %v", q.OfferDiscount, q.CouponMessages)
	}

	stock := func(sku string) (n float64) {
		_ = db.DB.QueryRow(`SELECT COALESCE(SUM(available), 0) FROM `+schemaName+`.inventory_availability WHERE sku = $1`, sku).Scan(&n)
		return n
	}
	sell := func(cart string, q *QuoteResult) error {
		put(cart, "POSCart", "Processing", m{"location": loc, "payment_mode": "Cash", "items": POSCartItemsFromQuote(q), "offer_discount": q.OfferDiscount, "applied_offers": q.AppliedOffers})
		_, _, err := FinalizePOSCheckout(tenantID, cart, "")
		return err
	}
	state := func(id string) (status string, used int) {
		_ = db.DB.QueryRow(`SELECT status, COALESCE((data->>'used_count')::numeric, 0)::int FROM `+schemaName+`.documents WHERE id = $1`, id).Scan(&status, &used)
		return status, used
	}
	withMug := []QuoteLineRequest{{Sku: "SHIRT", Qty: 1}, {Sku: "MUG", Qty: 1}}
	// A coupon whose free item stays on the shelf is not spent.
	if err := sell("C663-KEEP", shirts(1, "MUGS")); err != nil {
		t.Fatal(err)
	}
	if status, used := state("V-MUGS"); status != "Active" || used != 0 {
		t.Errorf("the mug was not taken: coupon %s, used %d", status, used)
	}
	// A mix: slabs and a free mug from one coupon, one use.
	q := quoteOf(withMug, "", "MIX")
	if q.OfferDiscount != 100 || q.Lines[1].PromotionCode != "MIX" || q.Total != 900 {
		t.Fatalf("a mixed coupon: %.2f, total %.2f, %+v", q.OfferDiscount, q.Total, q.Lines)
	}
	mugs := stock("MUG")
	if err := sell("C663-MIX", q); err != nil {
		t.Fatalf("sell the mix: %v", err)
	}
	if status, used := state("V-MIX"); status != "Exhausted" || used != 1 {
		t.Errorf("one bill is one use: coupon %s, used %d", status, used)
	}
	if left := stock("MUG"); left != mugs-1 {
		t.Errorf("the free mug leaves stock: %v from %v", left, mugs)
	}
	if err := sell("C663-MIX2", q); err == nil {
		t.Errorf("the same priced bill cannot spend the coupon again")
	}
	// A gift-only coupon is spent by its gift line.
	if err := sell("C663-MUG", quoteOf(withMug, "", "MUGS")); err != nil {
		t.Fatalf("sell the free mug: %v", err)
	}
	if status, used := state("V-MUGS"); status != "Exhausted" || used != 1 {
		t.Errorf("a gift coupon: %s, used %d", status, used)
	}

	// Beside the bill's own offer: a stackable one adds, a coupon that is not
	// with offers takes its place only when it saves more.
	put("OF-AUTO", "Offer", "Active", m{"name": "10% today", "offer_type": offerTypePercentage, "scope": "Bill", "discount_pct": 10, "stackable": "Yes", "priority": 1})
	if q := shirts(2, "CAP15"); q.OfferDiscount != 500 || len(q.AppliedOffers) != 2 {
		t.Errorf("10%% for all and 15%% by coupon: %.2f %+v", q.OfferDiscount, q.AppliedOffers)
	}
	if q := shirts(2, "NOTWITH"); q.OfferDiscount != 300 || len(q.AppliedOffers) != 1 {
		t.Errorf("a coupon not with offers replaces a smaller one: %.2f %+v", q.OfferDiscount, q.AppliedOffers)
	}
	put("OF-AUTO", "Offer", "Active", m{"name": "20% today", "offer_type": offerTypePercentage, "scope": "Bill", "discount_pct": 20, "stackable": "No", "priority": 1})
	if q := shirts(2, "NOTWITH"); q.OfferDiscount != 400 || !strings.Contains(q.CouponMessages["NOTWITH"], "save more") {
		t.Errorf("the better offer stays: %.2f %v", q.OfferDiscount, q.CouponMessages)
	}

	// Saving the coupon.
	for name, d := range map[string]m{
		"no offer":             {"code": "B1", "discount_type": voucherTypeOffer},
		"an offer that is not": {"code": "B2", "discount_type": voucherTypeOffer, "offers": "NOPE"},
		"every bill's offer":   {"code": "B3", "discount_type": voucherTypeOffer, "offers": "OF-AUTO"},
		"its own cap":          {"code": "B4", "discount_type": voucherTypeOffer, "offers": "OF-15", "max_discount": 10.0},
		"online":               {"code": "B5", "discount_type": voucherTypeOffer, "offers": "OF-15", "channel": "Online"},
		"no value":             {"code": "B6", "discount_type": "Percentage"},
	} {
		err := validateVoucherFields(d)
		if err == nil {
			err = checkCouponOffers(tenantID, d)
		}
		if err == nil {
			t.Errorf("a coupon with %s is refused", name)
		}
	}
	batch, err := GenerateCoupons(tenantID, "system", "system", "Super Admin", CouponBatchInput{Count: 3, Prefix: "win", Length: 8, Terms: m{"discount_type": voucherTypeOffer, "offers": "OF-15", "max_uses": 1.0}})
	if err != nil {
		t.Fatalf("a batch of offer coupons: %v", err)
	}
	if batch.Gives != "15% up to 1500" || len(batch.Coupons) != 3 || !strings.HasPrefix(batch.Coupons[0].Code, "WIN") || len(batch.Coupons[0].Code) != 11 {
		t.Errorf("batch: %q %v", batch.Gives, batch.Coupons)
	}
	var words string
	if err := db.DB.QueryRow(`SELECT ` + couponGivesSQL(schemaName) + ` FROM ` + schemaName + `.documents v WHERE v.id = 'V-MIX'`).Scan(&words); err != nil || words != "By price + Free mug" {
		t.Errorf("a report names the coupon's offers: %q %v", words, err)
	}
}
