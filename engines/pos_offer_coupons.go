// engines: a coupon that gives offers, at the till.

package engines

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"wholeops_erp/db"
)

// Ask 663.2: a coupon (Voucher) of type Offer names one or more offers and is
// the key to them, so one code can give a % off, an amount off, a slab, a free
// item or any mix, and many unique codes can share one offer. The offer holds
// what is given and its limits; the coupon holds who may use it, where, until
// when and how often.
//
// EvaluatePOSOffers finds such a coupon among the typed codes, prices the bill
// with and without it and keeps the coupon unless the bill's own offers save
// more. The offers it gave carry its code (AppliedOffer.Voucher), and the sale
// takes one use of it (couponUses).

// voucherTypeOffer is the discount_type of a coupon that gives offers.
const voucherTypeOffer = "Offer"

// couponGrant is what one typed coupon opens while a bill is priced.
type couponGrant struct {
	code   string
	offers map[string]bool
	// alone: the coupon's offers without the bill's other discounts. Free
	// gifts stay - they take nothing off the bill.
	alone bool
}

// offerCodes is the state of the typed codes while the offers are walked.
type offerCodes struct {
	typed []string
	is    map[string]bool // typed, for look-up
	used  map[string]bool
	had   map[string]bool   // an active offer answers to it
	why   map[string]string // why it gave nothing; the first reason stays
	grant *couponGrant
}

func newOfferCodes(typed []string, rules []offerRule, grant *couponGrant) *offerCodes {
	c := &offerCodes{typed: normalizedCoupons(typed), is: map[string]bool{}, used: map[string]bool{},
		had: map[string]bool{}, why: map[string]string{}, grant: grant}
	for _, code := range c.typed {
		c.is[code] = true
	}
	for _, r := range rules {
		if own := strings.ToUpper(r.couponCode); own != "" && c.is[own] {
			c.had[own] = true
		}
		if c.grant != nil && c.grant.offers[r.id] {
			c.had[c.grant.code] = true
		}
	}
	return c
}

// opens says whether this bill may look at a rule at all, with the typed code
// that opened it and, when that is an issued coupon, the coupon. An offer's
// own shared code wins over a coupon that gives the same offer, so the coupon
// is not spent for nothing.
func (c *offerCodes) opens(rule offerRule, gift bool) (code, voucher string, ok bool) {
	own := strings.ToUpper(rule.couponCode)
	granted := c.grant != nil && c.grant.offers[rule.id]
	alone := c.grant != nil && c.grant.alone && !gift
	if own != "" && c.is[own] && !alone {
		if granted {
			c.note(c.grant.code, "gives an offer this bill already has")
		}
		return own, "", true
	}
	if granted && (own != "" || rule.couponOnly) {
		return c.grant.code, c.grant.code, true
	}
	if own != "" || rule.couponOnly || alone {
		if own != "" && c.is[own] {
			c.note(own, "is not with coupon %s", c.grant.code)
		}
		return "", "", false
	}
	if granted {
		c.note(c.grant.code, "gives an offer every bill gets - no code is needed")
	}
	return "", "", true
}

func (c *offerCodes) note(code, format string, args ...interface{}) {
	if code != "" && c.why[code] == "" {
		c.why[code] = fmt.Sprintf("coupon %q ", code) + fmt.Sprintf(format, args...)
	}
}

func (c *offerCodes) use(code string) {
	if code != "" {
		c.used[code] = true
	}
}

// finish puts the codes that gave nothing on the answer, with the reason.
func (c *offerCodes) finish(result *OfferEvaluation) {
	for _, code := range c.typed {
		if c.used[code] {
			if c.grant != nil && code == c.grant.code {
				result.couponUsed = code
			}
			continue
		}
		result.UnmatchedCodes = append(result.UnmatchedCodes, code)
		if c.why[code] == "" {
			if c.had[code] {
				c.note(code, "is not for this customer")
			} else if c.grant != nil && code == c.grant.code {
				c.note(code, "gives an offer that is not running")
			}
		}
		result.addCouponMessage(code, c.why[code])
	}
}

// addCouponMessage keeps the first reason a code was given.
func (e *OfferEvaluation) addCouponMessage(code, why string) {
	if why == "" || e.CouponMessages[code] != "" {
		return
	}
	if e.CouponMessages == nil {
		e.CouponMessages = map[string]string{}
	}
	e.CouponMessages[code] = why
}

// offerWhyNot is every condition an offer puts on the bill itself - dates,
// days and hours, store, tier, bill value and pieces - as the words a cashier
// tells the customer, blank when the bill meets them all.
func offerWhyNot(rule offerRule, lines []OfferCartLine, location string, gross float64, tier, today string, now time.Time) string {
	switch {
	case !offerIsLive(rule, today):
		return "is not running today"
	case !offerOpenNow(rule, now): // 215.8
		return "is not running at this time"
	case !storeListed(rule.stores, location):
		return "is not for this store"
	case rule.customerTier != "" && !strings.EqualFold(rule.customerTier, tier):
		return "is for " + rule.customerTier + " customers"
	case rule.minBillAmount > 0 && gross < rule.minBillAmount:
		return fmt.Sprintf("needs a bill of at least Rs %s - Rs %s more", couponNumber(rule.minBillAmount), couponNumber(round2(rule.minBillAmount-gross)))
	}
	if rule.minQty > 0 {
		if have := offerQualifyingQty(rule, lines); have < rule.minQty {
			return fmt.Sprintf("needs at least %d items - %d more", rule.minQty, rule.minQty-have)
		}
	}
	return ""
}

// offerNothingWhy is why an offer open on the bill still takes nothing off it.
func offerNothingWhy(rule offerRule, lines []OfferCartLine, gross float64) string {
	qty := offerQualifyingQty(rule, lines)
	if qty <= 0 {
		return "is for other items - none on this bill"
	}
	if len(rule.slabs) > 0 {
		start := rule.slabs[0].from // the lowest: parseOfferSlabs sorts them
		if more := start - offerScopedAmount(rule, lines, gross); rule.offerType == offerTypeSpendSlabs && more > 0 {
			return fmt.Sprintf("starts at Rs %s - Rs %s more", couponNumber(start), couponNumber(more))
		}
		if more := start - float64(qty); rule.offerType == offerTypeQtySlabs && more > 0 {
			return fmt.Sprintf("starts at %s items - %s more", couponNumber(start), couponNumber(more))
		}
	}
	return "takes nothing off the items on this bill"
}

// couponNumber writes 15 as "15" and 12.5 as "12.5".
func couponNumber(v float64) string {
	return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
}

// EvaluatePOSOffers prices a bill's offers: the automatic ones, the ones a
// typed code opens, and the ones an issued coupon gives. One issued coupon
// counts per bill, the first typed that is of use.
func EvaluatePOSOffers(tenantID string, input OfferEvaluationInput) (*OfferEvaluation, error) {
	coupons, refused, err := typedOfferCoupons(tenantID, input)
	if err != nil {
		return nil, err
	}
	run, err := newOfferRun(tenantID, input, nil)
	if err != nil {
		return nil, err
	}
	base := run.price(nil)
	best := base
	for _, v := range coupons {
		code := strings.ToUpper(v.Code)
		if best.couponUsed != "" {
			refused[code] = "one voucher per bill"
			continue
		}
		with, why, err := run.withCoupon(v, base)
		if err != nil {
			return nil, err
		}
		if with == nil {
			refused[code] = why
			continue
		}
		best = with
	}
	for _, code := range best.UnmatchedCodes {
		best.addCouponMessage(code, refused[code])
	}
	best.PayOffers = run.payOffers(best) // 663.8
	best.NearOffer = run.nearOffer(best) // 663.11
	return best, nil
}

// typedOfferCoupons are the typed codes that are coupons of type Offer: the
// ones this customer can use at this till, and why the others cannot be.
func typedOfferCoupons(tenantID string, input OfferEvaluationInput) ([]Voucher, map[string]string, error) {
	refused := map[string]string{}
	codes := normalizedCoupons(input.CouponCodes)
	if len(codes) == 0 {
		return nil, refused, nil
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, nil, err
	}
	var out []Voucher
	for _, code := range codes {
		_, data, err := fetchVoucherByCode(schema, code)
		if err != nil || strField(data, "discount_type") != voucherTypeOffer {
			continue
		}
		v := voucherFromData(data)
		if err := checkVoucherUsable(v, input.CustomerID, VoucherChannelPOS); err != nil {
			refused[code] = err.Error()
			continue
		}
		if err := checkVoucherCustomerUses(db.DB, schema, v, input.CustomerID, input.CartNumber); err != nil {
			refused[code] = err.Error()
			continue
		}
		if ok, err := voucherStoreAllowed(schema, v, input.Location); err != nil {
			return nil, nil, err
		} else if !ok {
			refused[code] = fmt.Sprintf("coupon %q is not for this store", v.Code)
			continue
		}
		out = append(out, v)
	}
	return out, refused, nil
}

// withCoupon prices the bill with one coupon's offers: beside the
// bill's own offers, or in their place when the two cannot go together and
// the coupon saves more. Nil with the reason when the coupon is of no use
// here, so the customer keeps it for another day.
func (r *offerRun) withCoupon(v Voucher, base *OfferEvaluation) (*OfferEvaluation, string, error) {
	if v.MinBill > 0 && base.NetAmount < v.MinBill {
		return nil, fmt.Sprintf("coupon %q needs a bill of at least Rs %.0f", v.Code, v.MinBill), nil
	}
	if v.NotWithOffers && len(base.Gifts) > 0 {
		return nil, fmt.Sprintf("coupon %q is not with offers, and this bill has a free gift", v.Code), nil
	}
	code := strings.ToUpper(v.Code)
	offers := map[string]bool{}
	for _, id := range splitSKUList(v.Offers) {
		offers[id] = true
	}
	why := ""
	try := func(alone bool, wins func(e *OfferEvaluation) bool) (*OfferEvaluation, error) {
		e := r.price(&couponGrant{code: code, offers: offers, alone: alone})
		if e.couponUsed == "" {
			if why == "" {
				why = e.CouponMessages[code]
			}
			return nil, nil
		}
		if !wins(e) {
			why = fmt.Sprintf("coupon %q is not with the offers on this bill, and they save more (Rs %.2f against Rs %.2f)",
				v.Code, base.TotalDiscount, e.TotalDiscount)
			return nil, nil
		}
		if v.CampaignID != "" {
			schema, err := db.GetTenantSchema(r.tenantID)
			if err != nil {
				return nil, err
			}
			if err := checkVoucherBudget(db.DB, schema, v, r.input.CartNumber, e.voucherPaise()); err != nil {
				why = err.Error()
				return nil, nil
			}
		}
		return e, nil
	}
	if !v.NotWithOffers {
		if e, err := try(false, func(e *OfferEvaluation) bool { return e.TotalDiscount >= base.TotalDiscount }); err != nil || e != nil {
			return e, "", err
		}
	}
	e, err := try(true, func(e *OfferEvaluation) bool { return e.TotalDiscount > base.TotalDiscount || base.TotalDiscount == 0 })
	if err != nil || e != nil {
		return e, "", err
	}
	return nil, why, nil
}

// voucherPaise is what the bill's issued coupon took off.
func (e *OfferEvaluation) voucherPaise() int64 {
	var sum int64
	for _, a := range e.Applied {
		if a.Voucher != "" {
			sum += RupeesToPaise(a.Discount)
		}
	}
	return sum
}

// couponUse is one issued coupon a sale spends, with what it took off.
type couponUse struct {
	Code          string
	DiscountPaise int64
}

// couponUses are the issued coupons a stored bill spends: a coupon's own
// discount, the offers a coupon gave, and a free item a coupon gave (its line
// carries the code). Each counts one use however many offers it opened.
func couponUses(applied []AppliedOffer, lines []posCartLine) []couponUse {
	var out []couponUse
	add := func(code string, paise int64) {
		if code == "" {
			return
		}
		for i := range out {
			if strings.EqualFold(out[i].Code, code) {
				out[i].DiscountPaise += paise
				return
			}
		}
		out = append(out, couponUse{Code: code, DiscountPaise: paise})
	}
	for _, o := range applied {
		code := o.Voucher
		if o.OfferType == OfferTypeVoucher {
			code = o.CouponCode
		}
		add(code, RupeesToPaise(o.Discount))
	}
	for _, l := range lines {
		add(l.PromotionCode, 0)
	}
	return out
}

// --- the coupon record -----------------------------------------------------------

// checkCouponOffers: a coupon of type Offer names offers that only a code
// opens; one every bill gets already would make the coupon worth nothing.
func checkCouponOffers(tenantID string, data map[string]interface{}) error {
	if strField(data, "discount_type") != voucherTypeOffer {
		return nil
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	for _, id := range splitSKUList(strField(data, "offers")) {
		var name, offerType, own, only string
		if err := db.DB.QueryRow(fmt.Sprintf(`SELECT COALESCE(data->>'name', ''), COALESCE(data->>'offer_type', ''),
			COALESCE(data->>'coupon_code', ''), COALESCE(data->>'coupon_only', '')
			FROM %s.documents WHERE doctype = 'Offer' AND id = $1 AND deleted_at IS NULL`, schema), id).Scan(&name, &offerType, &own, &only); err != nil {
			return couponErr("offers", "offer %s was not found - pick it from the list", id)
		}
		if offerType == offerTypeBonusPoints {
			return couponErr("offers", "%s gives points, and points come with every sale - pick a discount or a gift", name)
		}
		if strings.TrimSpace(own) == "" && !strings.EqualFold(only, "Yes") {
			return couponErr("offers", "every bill gets %s already - set Only with a coupon to Yes on that offer first", name)
		}
	}
	return nil
}

// couponWords says in a few words what a coupon gives - "15% off, up to Rs
// 1500", "Rs 200 off", or the names of its offers - for a list of coupons: it
// reads each offer's name once.
type couponWords struct {
	schema string
	names  map[string]string
}

func newCouponWords(schema string) *couponWords {
	return &couponWords{schema: schema, names: map[string]string{}}
}

func (w *couponWords) gives(v Voucher) string {
	if v.DiscountType != voucherTypeOffer {
		return couponValueWords(v.DiscountType, v.DiscountValue, v.MaxDiscount)
	}
	var names []string
	for _, id := range splitSKUList(v.Offers) {
		name, known := w.names[id]
		if !known {
			if err := db.DB.QueryRow(fmt.Sprintf(`SELECT COALESCE(NULLIF(data->>'name', ''), id) FROM %s.documents WHERE doctype = 'Offer' AND id = $1`, w.schema), id).Scan(&name); err != nil {
				name = id
			}
			w.names[id] = name
		}
		names = append(names, name)
	}
	return strings.Join(names, " + ")
}

// couponGivesSQL is the same for a query that reads Voucher documents as v.
func couponGivesSQL(schema string) string {
	return fmt.Sprintf(`CASE v.data->>'discount_type'
		WHEN 'Offer' THEN COALESCE((SELECT string_agg(COALESCE(NULLIF(o.data->>'name', ''), o.id), ' + ' ORDER BY o.data->>'name') FROM %s.documents o
			WHERE o.doctype = 'Offer' AND o.id = ANY(regexp_split_to_array(trim(COALESCE(v.data->>'offers', '')), '\s*[,;]\s*'))), 'Offer')
		WHEN 'Flat' THEN COALESCE(v.data->>'discount_value', '') || ' off'
		ELSE COALESCE(v.data->>'discount_value', '') || '%% off' END`, schema)
}

func couponValueWords(discountType string, value, maxOff float64) string {
	if discountType != "Percentage" {
		return "Rs " + couponNumber(value) + " off"
	}
	words := couponNumber(value) + "% off"
	if maxOff > 0 {
		words += ", up to Rs " + couponNumber(maxOff)
	}
	return words
}
