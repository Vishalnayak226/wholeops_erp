// engines: coupons the CRM gives out by itself, such as a coupon on purchase.

package engines

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"
	"wholeops_erp/db"
)

// Ask 416: coupons the CRM gives out by itself.
//
//   - 397.4 coupon on purchase: a CouponOnPurchase rule gives a paid bill of
//     Rs X or more (counting only its brands / categories when it names any,
//     at its stores) one coupon for the customer's next visit. It is issued
//     with the sale, printed on the bill and sent on the rule's channel when
//     the customer agreed to offers there. Returning the whole bill ends it if
//     it was not used.
//   - 397.5 referral coupons: a friend who joins with a code gets a welcome
//     coupon (crm.referral_welcome_coupon, 0 = none), and the referrer's
//     reward can be a coupon instead of points (crm.referral_reward_as).
//
// Every coupon here is a Voucher for one customer, used once.

const (
	CouponOnPurchaseDoctype = "CouponOnPurchase"

	SettingReferralWelcomeCoupon = "crm.referral_welcome_coupon"
	SettingReferralWelcomeDays   = "crm.referral_welcome_days"
	SettingReferralRewardAs      = "crm.referral_reward_as"
	SettingReferralRewardCoupon  = "crm.referral_reward_coupon"
	SettingReferralRewardDays    = "crm.referral_reward_days"
	SettingReferralRewardWhen    = "crm.referral_reward_when"
	SettingReferralLimitMonth    = "crm.referral_limit_month"
	SettingReferralLimitTotal    = "crm.referral_limit_total"

	couponSendNone = "None"
	// couponAuditActor names a coupon rule's own record changes in the Audit
	// trail (406.3).
	couponAuditActor = "system:coupon_on_purchase"
)

// referralCouponKeys are the settings that shape one side's referral coupon.
type referralCouponKeys struct{ Kind, Value, MaxOff, Offers, MinBill, Days string }

const (
	referralRewardBoth   = "both"
	referralRewardAtOnce = "bill"
)

var (
	referralWelcomeKeys = referralCouponKeys{Kind: "crm.referral_welcome_type", Value: SettingReferralWelcomeCoupon, MaxOff: "crm.referral_welcome_max",
		Offers: "crm.referral_welcome_offers", MinBill: "crm.referral_welcome_min_bill", Days: SettingReferralWelcomeDays}
	referralRewardKeys = referralCouponKeys{Kind: "crm.referral_reward_type", Value: SettingReferralRewardCoupon, MaxOff: "crm.referral_reward_max",
		Offers: "crm.referral_reward_offers", MinBill: "crm.referral_reward_min_bill", Days: SettingReferralRewardDays}
)

func init() {
	reg := func(d SettingDefinition) {
		d.Module = "CRM"
		RegisterSetting(d)
	}
	// 663.10: each side of a referral has its own coupon - Rs off, % off up to
	// a limit, or offers.
	side := func(k referralCouponKeys, who, value, valueNote, days string) {
		reg(SettingDefinition{Key: k.Kind, Label: who + " coupon gives", Type: SettingTypeSelect, Default: "Flat",
			Options: []SettingOption{{Value: "Flat", Label: "Rs off"}, {Value: "Percentage", Label: "% off"}, {Value: voucherTypeOffer, Label: "Offers"}}})
		reg(SettingDefinition{Key: k.Value, Label: value, Type: SettingTypeFloat, Default: "0", Unit: "Rs or %", Min: settingBound(0), Description: valueNote})
		reg(SettingDefinition{Key: k.MaxOff, Label: who + " coupon, at most", Type: SettingTypeFloat, Default: "0", Unit: "Rs", Min: settingBound(0),
			Description: "The most a % coupon takes off. 0: no limit."})
		reg(SettingDefinition{Key: k.Offers, Label: who + " coupon, offers", Type: SettingTypeString, Default: "",
			Description: "Used when the coupon gives offers: the offers' ids, split by commas. CRM > Referrals > Rewards picks them by name."})
		reg(SettingDefinition{Key: k.MinBill, Label: who + " coupon, minimum bill", Type: SettingTypeFloat, Default: "0", Unit: "Rs", Min: settingBound(0)})
		reg(SettingDefinition{Key: k.Days, Label: days, Type: SettingTypeInt, Default: "30", Unit: "days", Min: settingBound(1)})
		settingChangeHooks[k.Offers] = func(tenantID, _, to, _ string) error {
			if strings.TrimSpace(to) == "" {
				return nil
			}
			return checkCouponOffers(tenantID, map[string]interface{}{"discount_type": voucherTypeOffer, "offers": to})
		}
	}
	side(referralWelcomeKeys, "Friend's", "Friend's welcome coupon",
		"A friend who joins with a referral code gets a coupon of this much off their next bill, sent on WhatsApp when they agreed to offers. 0: no welcome coupon.", "Welcome coupon valid for")
	reg(SettingDefinition{Key: SettingReferralRewardAs, Label: "Referrer's reward", Type: SettingTypeSelect, Default: "points",
		Options:     []SettingOption{{Value: "points", Label: "Points"}, {Value: "coupon", Label: "A coupon"}, {Value: referralRewardBoth, Label: "Points and a coupon"}},
		Description: "What the customer who referred a friend gets for the friend's first bill: the points above, a coupon as set below, or both."})
	side(referralRewardKeys, "Referrer's", "Referrer's coupon",
		"Used when the referrer's reward is a coupon. 0: the referrer gets nothing.", "Referrer's coupon valid for")
	reg(SettingDefinition{Key: SettingReferralRewardWhen, Label: "Referrer is rewarded", Type: SettingTypeSelect, Default: "window",
		Options:     []SettingOption{{Value: "window", Label: "After the return window"}, {Value: referralRewardAtOnce, Label: "With the friend's first bill"}},
		Description: "Returning the whole first bill takes back a reward that was not used."})
	reg(SettingDefinition{Key: SettingReferralLimitMonth, Label: "Referral rewards per customer in a month", Type: SettingTypeInt, Default: "0", Min: settingBound(0), Description: "0: no limit."})
	reg(SettingDefinition{Key: SettingReferralLimitTotal, Label: "Referral rewards per customer in all", Type: SettingTypeInt, Default: "0", Min: settingBound(0), Description: "0: no limit."})
}

// IssuedCoupon is a coupon the CRM gave a customer, as a bill prints it.
type IssuedCoupon struct {
	ID    string `json:"id"`
	Code  string `json:"code"`
	Gives string `json:"gives"`
	From  string `json:"from"`
	To    string `json:"to"`
}

// Line is the coupon as one line of a receipt.
func (c *IssuedCoupon) Line(tenantID string) string {
	if c == nil {
		return ""
	}
	return fmt.Sprintf("Next visit: %s with code %s, %s to %s", c.Gives, c.Code, ClientDay(tenantID, c.From), ClientDay(tenantID, c.To))
}

// crmRewardCoupon is one coupon to give one customer.
type crmRewardCoupon struct {
	Source       string // purchase, referral_welcome, referral_reward
	RuleID       string
	CustomerID   string
	DiscountType string
	Value        float64
	Offers       string // the offers it gives, when DiscountType is Offer
	MaxDiscount  float64
	MinBill      float64
	StartsAfter  int
	ValidDays    int
	Bill         string
	Referral     string
	Channel      string // CRM channel to send it on; "" = not sent
	TemplateID   string
}

// crmIssueRewardCouponTx writes the coupon and queues its message, both in
// tx. The send waits for the worker, which checks consent, quiet hours and
// caps like any offer.
func crmIssueRewardCouponTx(tx *sql.Tx, schema string, c crmRewardCoupon) (*IssuedCoupon, error) {
	channel := "Any"
	switch c.DiscountType {
	case voucherTypeOffer: // 663.2: the offers hold the discount; till only
		c.Value, c.MaxDiscount, channel = 0, 0, "POS"
	case "Percentage":
		c.Offers = ""
	default:
		c.DiscountType, c.Offers = "Flat", ""
	}
	if (c.Value <= 0 && strings.TrimSpace(c.Offers) == "") || strings.TrimSpace(c.CustomerID) == "" {
		return nil, nil
	}
	if c.ValidDays <= 0 {
		c.ValidDays = 30
	}
	code, err := crmCode("V", 10)
	if err != nil {
		return nil, err
	}
	loc := crmLocation(schema)
	from := time.Now().In(loc).AddDate(0, 0, c.StartsAfter)
	to := from.AddDate(0, 0, c.ValidDays-1)
	data := map[string]interface{}{"code": code, "discount_type": c.DiscountType, "discount_value": c.Value,
		"valid_from": from.Format("2006-01-02"), "expiry_date": to.Format("2006-01-02"), "max_uses": 1, "used_count": 0,
		"customer_id": c.CustomerID, "status": "Active", "channel": channel, "max_discount": crmMaxOff(c.DiscountType, c.MaxDiscount),
		"issued_by": c.Source}
	if c.MinBill > 0 {
		data["min_bill"] = c.MinBill
	}
	for k, v := range map[string]string{"offers": c.Offers, "issued_rule": c.RuleID, "issued_on_bill": c.Bill, "referral_id": c.Referral} {
		if v != "" {
			data[k] = v
		}
	}
	id := NewDocID("VCH")
	if _, err := tx.Exec(fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1, 'Voucher', $2, 'Active', %s)`, schema, ownerSQL(schema, "'crm'")),
		id, crmJSON(data)); err != nil {
		return nil, err
	}
	out := &IssuedCoupon{ID: id, Code: code, Gives: newCouponWords(schema).gives(Voucher{DiscountType: c.DiscountType, DiscountValue: c.Value, MaxDiscount: c.MaxDiscount, Offers: c.Offers}),
		From: from.Format("2006-01-02"), To: to.Format("2006-01-02")}
	if ch := crmChannel(c.Channel); ch != "" {
		// The message has its own savepoint: one that cannot be queued (a
		// template deleted since the rule was saved) never costs the coupon.
		if _, err := tx.Exec("SAVEPOINT coupon_send"); err != nil {
			return nil, err
		}
		tenantID, err := tenantIDForSchema(schema) // for its date order
		if err != nil {
			return nil, err
		}
		first, last := ClientDay(tenantID, out.From), ClientDay(tenantID, out.To)
		vars := map[string]string{"voucher.code": code, "voucher.value": out.Gives, "voucher.from": first, "voucher.expiry": last}
		body := ""
		if c.TemplateID == "" {
			body = fmt.Sprintf("%s: your coupon %s gives %s on your next visit, %s to %s.", firstNonEmpty(crmBusinessName(schema), "Thank you"), code, out.Gives, first, last)
		}
		if _, _, err := crmQueueSend(tx, schema, CRMSendRequest{RunKind: "coupon", RunID: id, CustomerID: c.CustomerID, Channel: ch, Purpose: CRMPurposeMarketing,
			TemplateID: c.TemplateID, Body: body, Vars: vars, ExpiresInHours: 72, CreatedBy: "coupon"}); err != nil {
			_, _ = tx.Exec("ROLLBACK TO SAVEPOINT coupon_send")
		}
		_, _ = tx.Exec("RELEASE SAVEPOINT coupon_send")
	}
	return out, nil
}

// --- 397.4 coupon on purchase --------------------------------------------------------

type couponOnPurchaseRule struct {
	ID         string
	MinBill    float64
	Brands     string
	Categories string
	Stores     string
	coupon     crmRewardCoupon
}

func couponRuleFromData(id string, d map[string]interface{}) couponOnPurchaseRule {
	send := strField(d, "send_on") // blank = WhatsApp
	switch send {
	case "":
		send = CRMChannelWhatsApp
	case couponSendNone:
		send = ""
	}
	return couponOnPurchaseRule{ID: id, MinBill: numFromInterface(d["min_bill"]), Brands: strField(d, "brands"), Categories: strField(d, "categories"),
		Stores: strField(d, "stores"), coupon: crmRewardCoupon{Source: "purchase", RuleID: id, DiscountType: strField(d, "discount_type"),
			Value: numFromInterface(d["discount_value"]), Offers: strField(d, "offers"), MaxDiscount: numFromInterface(d["max_discount"]), MinBill: numFromInterface(d["next_min_bill"]),
			StartsAfter: int(numFromInterface(d["starts_after_days"])), ValidDays: int(numFromInterface(d["valid_days"])),
			Channel: send, TemplateID: strField(d, "template_id")}}
}

// validateCouponOnPurchase is the save check every rule passes - the form,
// the API and a CSV import.
func validateCouponOnPurchase(tenantID string, d map[string]interface{}) error {
	if numFromInterface(d["min_bill"]) <= 0 {
		return couponErr("min_bill", "the bill that earns the coupon must be more than Rs 0")
	}
	value := numFromInterface(d["discount_value"])
	if strField(d, "discount_type") == voucherTypeOffer {
		if strField(d, "offers") == "" {
			return couponErr("offers", "pick the offers the coupon gives")
		}
		if numFromInterface(d["max_discount"]) > 0 {
			return couponErr("max_discount", "each offer has its own limit - leave Max discount blank")
		}
		if err := checkCouponOffers(tenantID, d); err != nil {
			return err
		}
	} else if value <= 0 {
		return couponErr("discount_value", "the coupon must take more than 0 off")
	}
	if strField(d, "discount_type") == "Percentage" && value > voucherMaxPercent {
		return couponErr("discount_value", "a percentage coupon takes 1 to %d%% off", voucherMaxPercent)
	}
	if numFromInterface(d["valid_days"]) < 1 {
		return couponErr("valid_days", "the coupon must be valid for at least 1 day")
	}
	for _, f := range []struct{ key, label string }{{"starts_after_days", "Starts after"}, {"max_discount", "Max discount"}, {"next_min_bill", "Next bill min"}} {
		if numFromInterface(d[f.key]) < 0 {
			return couponErr(f.key, "%s cannot be below 0", f.label)
		}
	}
	if send := strField(d, "send_on"); send != "" && send != couponSendNone && crmChannel(send) == "" {
		return couponErr("send_on", "send on WhatsApp, SMS, Email or None")
	}
	if t := strField(d, "template_id"); t != "" {
		schema, err := db.GetTenantSchema(tenantID)
		if err != nil {
			return err
		}
		if _, err := crmGetTemplate(schema, t); err != nil {
			return couponErr("template_id", "no message template %q - see CRM > Templates", t)
		}
	}
	return nil
}

// issuePurchaseCouponTx gives a paid bill its coupon, if a live rule earns
// one: the rule with the highest bill the sale reaches. It runs inside the
// sale under a savepoint, so a failure is logged and never stops the sale.
// lineNet is each line's value after offers, in paise.
func issuePurchaseCouponTx(tx *sql.Tx, tenantID, schema, cartNumber, customerID, location string, billPaise int64, lineSKUs []string, lineNet []int64, correlationID string) *IssuedCoupon {
	if customerID == "" || IsWalkInCustomer(tenantID, customerID) {
		return nil
	}
	if _, err := tx.Exec("SAVEPOINT coupon_on_purchase"); err != nil {
		return nil
	}
	issued, ruleID, err := purchaseCouponTx(tx, schema, cartNumber, customerID, location, billPaise, lineSKUs, lineNet)
	if err != nil {
		_, _ = tx.Exec("ROLLBACK TO SAVEPOINT coupon_on_purchase")
		LogSystemError(tenantID, correlationID, "WARN", "coupon_on_purchase", fmt.Sprintf("bill %s: coupon on purchase (rule %s) was not issued: %v", cartNumber, ruleID, err), "")
		return nil
	}
	_, _ = tx.Exec("RELEASE SAVEPOINT coupon_on_purchase")
	return issued
}

func purchaseCouponTx(tx *sql.Tx, schema, cartNumber, customerID, location string, billPaise int64, lineSKUs []string, lineNet []int64) (*IssuedCoupon, string, error) {
	rules, err := liveCouponRules(tx, schema)
	if err != nil || len(rules) == 0 {
		return nil, "", err
	}
	var pick *couponOnPurchaseRule
	for i := range rules {
		r := &rules[i]
		if pick != nil && r.MinBill <= pick.MinBill {
			continue
		}
		if ok, _ := voucherStoreAllowed(schema, Voucher{Stores: r.Stores}, location); !ok {
			continue
		}
		counted := billPaise
		if strings.TrimSpace(r.Brands) != "" || strings.TrimSpace(r.Categories) != "" {
			in, err := voucherLineScope(schema, Voucher{Brands: r.Brands, Categories: r.Categories}, lineSKUs)
			if err != nil {
				continue
			}
			counted = 0
			for i, n := range lineNet {
				if in == nil || (i < len(in) && in[i]) {
					counted += n
				}
			}
		}
		if counted > 0 && counted >= RupeesToPaise(r.MinBill) {
			pick = r
		}
	}
	if pick == nil {
		return nil, "", nil
	}
	c := pick.coupon
	c.CustomerID, c.Bill = customerID, cartNumber
	issued, err := crmIssueRewardCouponTx(tx, schema, c)
	if err != nil || issued == nil {
		return nil, pick.ID, err
	}
	// The note on the bill is the rule's doing, so the Audit trail names it
	// (406.3). The name lasts to the end of the sale's transaction, so the
	// sale's own (none today) is put back after this one statement.
	var prev string
	if err = tx.QueryRow(`SELECT COALESCE(current_setting('erp.actor', true), '')`).Scan(&prev); err != nil {
		return nil, pick.ID, err
	}
	if err = SetAuditActorTx(tx, couponAuditActor); err != nil {
		return nil, pick.ID, err
	}
	_, err = tx.Exec(fmt.Sprintf(`UPDATE %s.documents SET data = data || jsonb_build_object('next_coupon', $2::jsonb) WHERE doctype = 'POSCart' AND id = $1`, schema),
		cartNumber, crmJSON(issued))
	if err == nil {
		_, err = tx.Exec(`SELECT set_config('erp.actor', $1, true)`, prev)
	}
	if err != nil {
		return nil, pick.ID, err
	}
	return issued, pick.ID, nil
}

func liveCouponRules(tx *sql.Tx, schema string) ([]couponOnPurchaseRule, error) {
	rows, err := tx.Query(fmt.Sprintf(`SELECT id, data FROM %s.documents WHERE doctype = $1 AND deleted_at IS NULL
		AND COALESCE(NULLIF(data->>'status', ''), status) = 'Active' ORDER BY id`, schema), CouponOnPurchaseDoctype)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []couponOnPurchaseRule
	for rows.Next() {
		var id string
		var raw []byte
		if rows.Scan(&id, &raw) == nil {
			out = append(out, couponRuleFromData(id, couponJSONMap(raw)))
		}
	}
	return out, rows.Err()
}

func couponJSONMap(raw []byte) map[string]interface{} {
	m := map[string]interface{}{}
	_ = json.Unmarshal(raw, &m)
	return m
}

// issuedCouponFromCart reads back the coupon a paid bill earned (a reprint).
func issuedCouponFromCart(data map[string]interface{}) *IssuedCoupon {
	m, ok := data["next_coupon"].(map[string]interface{})
	if !ok || strField(m, "code") == "" {
		return nil
	}
	return &IssuedCoupon{ID: strField(m, "id"), Code: strField(m, "code"), Gives: strField(m, "gives"), From: strField(m, "from"), To: strField(m, "to")}
}

// endBillCoupon ends the unused coupon a fully returned bill earned, and
// its message if it has not gone yet, both or neither. The Audit trail names
// the rule (406.3).
func endBillCoupon(schema, bill string) {
	tx, err := db.DB.Begin()
	if err != nil {
		return
	}
	defer tx.Rollback()
	if SetAuditActorTx(tx, couponAuditActor) != nil {
		return
	}
	rows, err := tx.Query(fmt.Sprintf(`UPDATE %s.documents SET status = 'Ended', data = data || jsonb_build_object('status', 'Ended', 'ended_reason', 'The bill that earned it was returned'),
		updated_at = CURRENT_TIMESTAMP WHERE doctype = 'Voucher' AND deleted_at IS NULL AND data->>'issued_on_bill' = $1
		AND COALESCE((data->>'used_count')::int, 0) = 0 AND status IN ('Active', 'Paused', 'Draft') RETURNING id`, schema), bill)
	if err != nil {
		return
	}
	var ids []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	if err := rows.Err(); err != nil {
		log.Printf("endBillCoupon: rows: %v", err)
	}
	rows.Close()
	for _, id := range ids {
		if _, err := tx.Exec(fmt.Sprintf(`UPDATE %s.crm_sends SET status = 'Cancelled', reason_code = 'COUPON_ENDED', decided_at = LOCALTIMESTAMP, final_at = LOCALTIMESTAMP
			WHERE run_kind = 'coupon' AND run_id = $1 AND status IN ('Queued', 'Deferred')`, schema), id); err != nil {
			return
		}
	}
	_ = tx.Commit()
}

// --- 397.5 referral coupons ---------------------------------------------------------

// crmReferralCouponTx gives one side of a referral its coupon from that
// side's settings (nothing set = none). The coupon goes on WhatsApp. bill is
// the bill that earned it: returning all of it ends the coupon while unused.
func crmReferralCouponTx(tx *sql.Tx, schema, source, customerID, referralID, bill string, k referralCouponKeys) (*IssuedCoupon, error) {
	c := crmRewardCoupon{Source: source, CustomerID: customerID, DiscountType: GetSettingStringForSchema(schema, k.Kind),
		Value: GetSettingFloatForSchema(schema, k.Value), Offers: GetSettingStringForSchema(schema, k.Offers),
		MaxDiscount: GetSettingFloatForSchema(schema, k.MaxOff), MinBill: GetSettingFloatForSchema(schema, k.MinBill),
		ValidDays: GetSettingIntForSchema(schema, k.Days), Bill: bill, Referral: referralID, Channel: CRMChannelWhatsApp}
	if c.DiscountType == "Percentage" && c.Value > voucherMaxPercent {
		c.Value = voucherMaxPercent
	}
	return crmIssueRewardCouponTx(tx, schema, c)
}

// crmReferralFailed puts a referral coupon that could not be given in the
// system log: the referral stands, and nobody at the till would know.
func crmReferralFailed(schema, referralID string, err error) {
	tenantID, idErr := tenantIDForSchema(schema)
	if idErr != nil {
		log.Printf("referral %s: %v", referralID, err)
		return
	}
	LogSystemError(tenantID, "", "WARN", "crm_referral", fmt.Sprintf("referral %s: its coupon was not given: %v", referralID, err), "")
}

// crmGiveWelcomeCoupon gives a referred friend their welcome coupon, once.
func crmGiveWelcomeCoupon(schema, referralID string) {
	var friend string
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT friend_id FROM %s.crm_referrals WHERE id = $1 AND status = 'Waiting' AND welcome_coupon_id IS NULL`, schema), referralID).Scan(&friend); err != nil {
		return
	}
	tx, err := db.DB.Begin()
	if err != nil {
		return
	}
	defer tx.Rollback()
	c, err := crmReferralCouponTx(tx, schema, "referral_welcome", friend, referralID, "", referralWelcomeKeys)
	if err == nil && c == nil {
		return // no welcome coupon is set
	}
	var res sql.Result
	if err == nil {
		res, err = tx.Exec(fmt.Sprintf(`UPDATE %s.crm_referrals SET welcome_coupon_id = $2 WHERE id = $1 AND welcome_coupon_id IS NULL`, schema), referralID, c.ID)
	}
	if err == nil {
		if n, _ := res.RowsAffected(); n == 1 {
			err = tx.Commit()
		}
	}
	if err != nil {
		crmReferralFailed(schema, referralID, err)
	}
}

// crmReferralCouponLabel is a referral's coupon on the list: what it gives
// and its state, never its code.
func crmReferralCouponLabel(words *couponWords, raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	d := couponJSONMap(raw)
	label := words.gives(Voucher{DiscountType: strField(d, "discount_type"), DiscountValue: numFromInterface(d["discount_value"]),
		MaxDiscount: numFromInterface(d["max_discount"]), Offers: strField(d, "offers")})
	if numFromInterface(d["used_count"]) > 0 {
		return label + " · used"
	}
	if st := strField(d, "status"); st != "" && st != "Active" {
		return label + " · " + strings.ToLower(st)
	}
	return label
}
