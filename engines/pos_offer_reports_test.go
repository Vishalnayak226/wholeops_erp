package engines

import (
	"fmt"
	"testing"

	"wholeops_erp/db"
)

// TestOfferReports (663.7): each report on sold bills. A bill with two offers
// is in both rows once, a coupon's offer and its free item count for the
// coupon's batch, and an unpaid bill counts nowhere.
func TestOfferReports(t *testing.T) {
	f := newOfferFixture(t, "T663RPT-")
	f.offers(
		map[string]interface{}{"offer_type": offerTypePercentage, "discount_pct": 10.0, "budget_amount": 500.0},
		map[string]interface{}{"offer_type": offerTypeGiftWithPurchase, "gift_item": "X", "gift_qty": 1.0},
		map[string]interface{}{"offer_type": offerTypeFlat, "discount_amount": 50.0},
	)
	o1, o2 := f.p+"O1", f.p+"O2"
	coupon := func(id, code, batch, status, expiry string, used int) {
		f.add(id, "Voucher", status, map[string]interface{}{"code": code, "batch": batch, "discount_type": "Percentage", "discount_value": 15, "used_count": used, "expiry_date": expiry})
	}
	coupon("V1", f.p+"A1", f.p+"BATCH", "Active", "2099-01-01", 1)
	coupon("V2", f.p+"A2", f.p+"BATCH", "Active", "2099-01-01", 0)
	coupon("V3", f.p+"A3", f.p+"BATCH", "Active", "2020-01-01", 0)
	coupon("V4", f.p+"A4", f.p+"BATCH", "Inactive", "", 0)
	coupon("V5", f.p+"LONE", "", "Active", "", 2)
	bill := func(id, status, customer string, paid float64, extra map[string]interface{}) {
		d := map[string]interface{}{"location": f.p + "ST", "customer_id": customer, "amount_paid": paid,
			"gst_breakdown": map[string]interface{}{"total_tax": 100}, "sale_costs": []map[string]interface{}{{"sku": "A", "qty": 1, "value_paise": 30000}}}
		for k, v := range extra {
			d[k] = v
		}
		f.add(id, "POSCart", status, d)
	}
	bill("B1", "Paid", "C1", 900, map[string]interface{}{
		"applied_offers": []AppliedOffer{{OfferID: o1, OfferType: offerTypePercentage, Discount: 100}, {OfferID: "MANUAL", OfferType: OfferTypeManual, Discount: 7}},
		"items":          []map[string]interface{}{{"sku": "A", "qty": 1, "sale_price": 1000}, {"sku": "X", "qty": 2, "sale_price": 0, "promotion_ref": o2, "promotion_code": f.p + "lone"}}})
	bill("B2", "Paid", "C1", 800, map[string]interface{}{
		"applied_offers": []AppliedOffer{{OfferID: o1, OfferType: offerTypePercentage, Discount: 150, Voucher: f.p + "A1"}, {OfferID: "VOUCHER", OfferType: OfferTypeVoucher, CouponCode: f.p + "LONE", Discount: 20}}})
	bill("B3", "Draft", "C2", 700, map[string]interface{}{"applied_offers": []AppliedOffer{{OfferID: o1, OfferType: offerTypePercentage, Discount: 70}}})
	f.add("R1", "ReturnRequest", "Closed", map[string]interface{}{"original_order_id": f.p + "B2", "total_refund_eligible": 200})
	f.add("R2", "ReturnRequest", "Rejected", map[string]interface{}{"original_order_id": f.p + "B2", "total_refund_eligible": 300})

	check := func(what string, row map[string]interface{}, want map[string]interface{}) {
		t.Helper()
		if row == nil {
			t.Fatalf("%s: no row", what)
		}
		for k, v := range want {
			if fmt.Sprint(row[k]) != fmt.Sprint(v) {
				t.Errorf("%s: %s is %v, want %v", what, k, row[k], v)
			}
		}
	}
	rows, err := OfferResults("default", "", "")
	if err != nil {
		t.Fatal(err)
	}
	find := func(rows []map[string]interface{}, key, value, store string) map[string]interface{} {
		for _, r := range rows {
			if r[key] == value && (store == "-" || r["store"] == store) {
				return r
			}
		}
		return nil
	}
	check("O1", find(rows, "offer", "O1", f.p+"ST"), map[string]interface{}{"bills": 2, "customers": 1, "discount": 250, "free_items": 0, "sales": 1700, "returned": 200,
		"discount_pct": 12.8, "cost": 600, "margin": 900, "budget": 500, "budget_left": 250, "status": "Active"})
	check("O2, a gift", find(rows, "offer", "O2", f.p+"ST"), map[string]interface{}{"bills": 1, "discount": 0, "free_items": 2, "sales": 900, "budget": ""})
	check("O3, never used", find(rows, "offer", "O3", ""), map[string]interface{}{"bills": 0, "discount": 0, "sales": 0})
	if r := find(rows, "offer", "MANUAL", f.p+"ST"); r != nil {
		t.Errorf("the cashier's own discount is not an offer: %v", r)
	}
	if rows, err = OfferResults("default", "2001-01-01", "2001-01-31"); err != nil || find(rows, "offer", "O1", f.p+"ST") != nil {
		t.Errorf("a date range with no bills: %v %v", rows, err)
	}

	rows, err = CouponsByBatch("default", "", "")
	if err != nil {
		t.Fatal(err)
	}
	check("the batch", find(rows, "batch", f.p+"BATCH", "-"), map[string]interface{}{"coupons": 4, "used": 1, "used_pct": 25, "uses": 1, "live": 1, "expired": 1, "off": 1,
		"discount": 150, "sales": 800, "gives": "15% off"})
	check("a coupon made alone", find(rows, "batch", f.p+"LONE", "-"), map[string]interface{}{"coupons": 1, "used": 1, "uses": 2, "discount": 20, "sales": 1700})

	t.Cleanup(func() {
		db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.crm_referrals WHERE id LIKE $1`, f.schema), f.p+"%")
	})
	before, err := ReferralSteps("default", "", "")
	if err != nil {
		t.Fatal(err)
	}
	refer := func(n, referrer, status string, first, welcome, reward interface{}) {
		if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.crm_referrals (id, code, referrer_id, friend_id, status, first_bill_id, welcome_coupon_id, reward_coupon_id)
			VALUES ($1, 'T663R', $2, $1, $3, $4, $5, $6)`, f.schema), f.p+n, f.p+referrer, status, first, welcome, reward); err != nil {
			t.Fatal(err)
		}
	}
	refer("F1", "R", "Released", f.p+"B1", f.p+"V1", f.p+"V2")
	refer("F2", "R", "Waiting", nil, f.p+"V2", nil)
	refer("F3", "S", "Flagged", nil, nil, nil)
	after, err := ReferralSteps("default", "", "")
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []int{2, 3, 1, 1, 1, 0, 1, 0} {
		if got := after[i]["count"].(int) - before[i]["count"].(int); got != want {
			t.Errorf("%s: %d more, want %d", after[i]["step"], got, want)
		}
	}
	if got := after[2]["sales"].(float64) - before[2]["sales"].(float64); got != 900 {
		t.Errorf("friends' first bills: %.2f more, want 900", got)
	}
}
