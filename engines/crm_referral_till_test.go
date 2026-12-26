package engines

import (
	"strings"
	"testing"
)

// 663.3 and 663.10: a referral at the till, end to end. BRD cases U11-U13: the
// friend's 15% up to Rs 1500 on 6000 is 900; the referrer's own coupon gives
// at most 1500 on 12000 and never works for the friend; self-referral and an
// existing customer are refused; returning the first bill takes the reward back.
func TestReferralRewardsAtTill(t *testing.T) {
	e := newCRMTestEnv(t)
	e.strictOwners()
	type m = map[string]interface{}
	put := func(id, doctype string, d m) {
		t.Helper()
		e.exec(`INSERT INTO {s}.documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, 'Active', 'test')`, id, doctype, crmJSON(d))
	}
	const loc = "STORE-REF"
	put("SHOE", "Item", m{"code": "SHOE", "name": "Shoe", "sale_price": 6000.0, "hsn_code": "6403", "tax_treatment": "Exempt"})
	put("CAP", "Item", m{"code": "CAP", "name": "Cap", "sale_price": 100.0, "hsn_code": "6505", "tax_treatment": "Exempt", "sellability": SellPromoOnly})
	if _, err := PostInventoryLedger(e.tenantID, loc, []interface{}{m{"sku": "SHOE", "qty": 50.0}, m{"sku": "CAP", "qty": 10.0}}, false); err != nil {
		t.Fatal(err)
	}
	put("OF-CAP", "Offer", m{"name": "Free cap", "offer_type": offerTypeGiftWithPurchase, "scope": "Bill", "gift_item": "CAP", "gift_qty": 1, "min_bill_amount": 1000, "coupon_only": "Yes"})
	quote := func(cust string, qty int, codes ...string) *QuoteResult {
		t.Helper()
		q, err := ResolvePOSQuote(e.tenantID, QuoteRequest{Location: loc, CustomerID: cust, CouponCodes: codes, Lines: []QuoteLineRequest{{Sku: "SHOE", Qty: qty}}})
		if err != nil {
			t.Fatalf("quote %v: %v", codes, err)
		}
		return q
	}
	refer := func(friend, code string) *CRMReferral {
		t.Helper()
		r, err := RecordCRMReferral(e.tenantID, friend, code, "test")
		if err != nil {
			t.Fatalf("referral: %v", err)
		}
		return r
	}
	rewards := func(cust string) int {
		return e.count(`SELECT COUNT(*) FROM {s}.documents WHERE doctype = 'Voucher' AND status = 'Active' AND data->>'customer_id' = $1 AND data->>'issued_by' = 'referral_reward'`, cust)
	}
	points := func(cust string) int {
		return e.count(`SELECT COALESCE(SUM(CASE WHEN transaction_type = 'Earn' THEN points ELSE -points END), 0) FROM {s}.loyalty_point_ledger WHERE customer_id = $1 AND reference_doctype = 'CRMReferral'`, cust)
	}
	for k, v := range map[string]string{
		"crm.referral_welcome_type": "Percentage", SettingReferralWelcomeCoupon: "15", "crm.referral_welcome_max": "1500",
		"crm.referral_reward_type": "Percentage", SettingReferralRewardCoupon: "15", "crm.referral_reward_max": "1500", "crm.referral_reward_min_bill": "5000",
		SettingReferralRewardAs: referralRewardBoth, "crm.referral_reward_points": "50", SettingReferralRewardWhen: referralRewardAtOnce,
	} {
		e.set(k, v)
	}

	// --- the code in the coupon box ------------------------------------------------
	ref, _ := e.customer("Asha Rao", nil)
	friend, _ := e.customer("Bala Iyer", nil)
	old, _ := e.customer("Old Customer", nil)
	e.bill(old, 500, 40, 1)
	code, err := CRMReferralCode(e.tenantID, ref)
	if err != nil {
		t.Fatal(err)
	}
	for who, want := range map[string]string{"": "add the customer", ref: "own referral code", old: "first bill"} {
		if q := quote(who, 1, code); q.ReferralCode != "" || !strings.Contains(q.CouponMessages[code], want) || q.OfferDiscount != 0 {
			t.Errorf("customer %q: %q %q, want %q", who, q.ReferralCode, q.CouponMessages[code], want)
		}
	}
	if q := quote(friend, 1, "NOSUCH"); q.ReferralCode != "" || q.CouponMessages["NOSUCH"] != "" {
		t.Errorf("a wrong code is still a wrong code: %+v", q.CouponMessages)
	}
	q := quote(friend, 1, strings.ToLower(code))
	if q.ReferralCode != code || q.OfferDiscount != 0 {
		t.Fatalf("a new customer can use it, and nothing is off yet: %q %.2f %v", q.ReferralCode, q.OfferDiscount, q.CouponMessages)
	}
	if n := e.count(`SELECT COUNT(*) FROM {s}.crm_referrals`); n != 0 {
		t.Fatalf("a quote records nothing: %d", n)
	}

	// --- the friend's bill ---------------------------------------------------------
	r := refer(friend, code)
	if r.WelcomeCode == "" || r.WelcomeCoupon != "15% off, up to Rs 1500" {
		t.Fatalf("the answer carries the friend's coupon: %+v", r)
	}
	if list, _ := ListCRMReferrals(e.tenantID, ""); len(list) != 1 || list[0].WelcomeCode != "" {
		t.Fatalf("the list never shows the code: %+v", list)
	}
	if q := quote(friend, 1, r.WelcomeCode); q.OfferDiscount != 900 {
		t.Errorf("15%% of 6000: %.2f %v", q.OfferDiscount, q.CouponMessages)
	}
	if q := quote(old, 1, r.WelcomeCode); q.OfferDiscount != 0 {
		t.Errorf("another customer cannot use it: %.2f", q.OfferDiscount)
	}
	if q := quote(friend, 1, code); q.ReferralCode != "" || !strings.Contains(q.CouponMessages[code], "already referred") {
		t.Errorf("a second try: %q", q.CouponMessages[code])
	}

	// --- the referrer's reward, at once ----------------------------------------------
	bill := e.bill(friend, 6000, 0, 1)
	crmReferralOnBill(e.schema, crmEvent{CustomerID: friend, RefID: bill})
	if rewards(ref) != 1 || points(ref) != 50 {
		t.Fatalf("points and one coupon with the first bill: %d coupons, %d points", rewards(ref), points(ref))
	}
	reward := e.str(`SELECT data->>'code' FROM {s}.documents WHERE doctype = 'Voucher' AND data->>'issued_by' = 'referral_reward'`)
	if q := quote(ref, 2, reward); q.OfferDiscount != 1500 {
		t.Errorf("15%% of 12000 is held at 1500: %.2f %v", q.OfferDiscount, q.CouponMessages)
	}
	if q := quote(friend, 2, reward); q.OfferDiscount != 0 {
		t.Errorf("the friend cannot use the referrer's coupon: %.2f", q.OfferDiscount)
	}

	// --- the first bill comes back: unused reward and points go -----------------------
	put("RET-1", "ReturnRequest", m{"original_order_id": bill, "total_refund_eligible": 6000})
	e.exec(`UPDATE {s}.documents SET status = 'Closed' WHERE id = 'RET-1'`)
	for _, h := range crmEventHandlers[CRMEventReturn] {
		h(e.schema, crmEvent{CustomerID: friend, RefID: "RET-1", Payload: m{"bill": bill}})
		h(e.schema, crmEvent{CustomerID: friend, RefID: "RET-1", Payload: m{"bill": bill}})
	}
	if rewards(ref) != 0 || points(ref) != 0 {
		t.Errorf("a full return takes the reward back once: %d coupons, %d points", rewards(ref), points(ref))
	}
	if st := e.str(`SELECT status FROM {s}.crm_referrals WHERE id = $1`, r.ID); st != "Cancelled" {
		t.Errorf("the referral is cancelled: %s", st)
	}

	// --- offers as the reward, and the limit ----------------------------------------
	if err := SetSetting(e.tenantID, "crm.referral_reward_offers", "OF-NONE", "test"); err == nil {
		t.Error("an offer that does not exist is refused")
	}
	e.set("crm.referral_reward_type", voucherTypeOffer)
	e.set("crm.referral_reward_offers", "OF-CAP")
	e.set(SettingReferralRewardAs, "coupon")
	e.set(SettingReferralLimitTotal, "1")
	for i, want := range []string{"Released", "Cancelled"} {
		f, _ := e.customer("Friend "+string(rune('A'+i)), nil)
		r := refer(f, code)
		crmReferralOnBill(e.schema, crmEvent{CustomerID: f, RefID: e.bill(f, 2000, 0, 1)})
		if st := e.str(`SELECT status FROM {s}.crm_referrals WHERE id = $1`, r.ID); st != want {
			t.Errorf("friend %d with a limit of 1: %s, want %s", i+1, st, want)
		}
	}
	if rewards(ref) != 1 {
		t.Fatalf("one reward within the limit: %d", rewards(ref))
	}
	gift := e.str(`SELECT data->>'code' FROM {s}.documents WHERE doctype = 'Voucher' AND status = 'Active' AND data->>'issued_by' = 'referral_reward'`)
	if q := quote(ref, 1, gift); len(q.Gifts) != 1 || q.Gifts[0].Voucher != gift {
		t.Errorf("the reward is a free cap: %+v %v", q.Gifts, q.CouponMessages)
	}
}
