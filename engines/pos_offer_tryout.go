// offers: an offer in plain words, and what an unsaved one gives on sample lines ("Try it" on the Offer form).
package engines

import (
	"fmt"
	"sort"
	"strings"
)

// Ask 663.4. Try it prices sample lines with the same run the till uses
// (offerRun), the form's offer standing in for its saved self. Nothing is
// written: no use, budget or coupon is counted.

// OfferTryLine is one sample line. A blank Sku stands for an item the offer
// covers.
type OfferTryLine struct {
	Sku       string  `json:"sku"`
	Qty       int     `json:"qty"`
	SalePrice float64 `json:"sale_price"`
	Discount  float64 `json:"discount"`   // this offer's
	OtherOff  float64 `json:"other_off"`  // the live offers beside it
	Net       float64 `json:"net_amount"` // what the line comes to
}

// OfferTryOther is another live offer on the same lines.
type OfferTryOther struct {
	Name     string  `json:"name"`
	Discount float64 `json:"discount,omitempty"`
	Why      string  `json:"why,omitempty"` // why it gave nothing
}

// OfferTryout is what the form shows.
type OfferTryout struct {
	Words    string          `json:"words"`
	Lines    []OfferTryLine  `json:"lines"`
	Gross    float64         `json:"gross_amount"`
	Discount float64         `json:"discount"`
	Net      float64         `json:"net_amount"`
	Why      string          `json:"why,omitempty"` // why this offer gave nothing
	Gift     string          `json:"gift,omitempty"`
	Charged  []string        `json:"charged,omitempty"` // gifts the till would charge for
	Others   []OfferTryOther `json:"others,omitempty"`
}

const offerTryMaxLines = 20

// TryOffer prices the lines with the offer on a form. It is tried as if it
// were running now, in its store, for its customers and with its coupon:
// Words says those conditions, and the sums are what is being asked. Its use
// limit and budget are kept, so an offer that has run out says so.
func TryOffer(tenantID string, doc map[string]interface{}, lines []OfferTryLine) (*OfferTryout, error) {
	if len(lines) == 0 || len(lines) > offerTryMaxLines {
		return nil, &ValidationError{Code: "POSOFF-0882", Message: fmt.Sprintf("Try from 1 to %d lines.", offerTryMaxLines)}
	}
	if err := validateOffer(doc); err != nil {
		return nil, err
	}
	if err := validateOfferPaidBy(tenantID, doc); err != nil { // 663.8
		return nil, err
	}
	rule := offerRuleFrom(strField(doc, "id"), doc)
	if rule.id == "" {
		rule.id = "NEW"
	}
	if rule.name == "" {
		rule.name = "This offer"
	}
	out := &OfferTryout{Words: offerWords(rule), Lines: lines}
	rule.couponCode, rule.couponOnly = "", false
	rule.validFrom, rule.validTo, rule.days, rule.timed, rule.never = "", "", nil, false, false
	rule.stores, rule.customerTier, rule.customerTag = "", "", ""
	rule.payModes = nil
	rule.tryout = true

	cart := make([]OfferCartLine, len(lines))
	for i := range lines {
		l := &lines[i]
		l.Sku = strings.TrimSpace(l.Sku)
		if l.Qty <= 0 || l.Qty > 10000 || l.SalePrice < 0 || l.SalePrice > 1e8 {
			return nil, &ValidationError{Code: "POSOFF-0882", Message: "Each line needs a price and a quantity of at least 1."}
		}
		cart[i] = OfferCartLine{Sku: l.Sku, Qty: l.Qty, SalePrice: l.SalePrice, sample: l.Sku == ""}
		if cart[i].sample {
			cart[i].Sku = fmt.Sprintf("SAMPLE-%d", i+1)
		}
	}
	run, err := newOfferRun(tenantID, OfferEvaluationInput{Lines: cart}, &rule)
	if err != nil {
		return nil, err
	}
	eval := run.price(nil)

	mine := eval.shares[rule.id]
	for i := range lines {
		value := RupeesToPaise(lines[i].SalePrice) * int64(lines[i].Qty)
		off := RupeesToPaise(eval.LineDiscounts[i])
		if mine != nil {
			lines[i].Discount = PaiseToRupees(mine[i])
			lines[i].OtherOff = PaiseToRupees(off - mine[i])
		} else {
			lines[i].OtherOff = PaiseToRupees(off)
		}
		lines[i].Net = PaiseToRupees(value - off)
		out.Discount += lines[i].Discount
	}
	out.Gross, out.Net, out.Discount = eval.GrossAmount, eval.NetAmount, round2(out.Discount)

	for _, a := range eval.Applied {
		if a.OfferID != rule.id {
			out.Others = append(out.Others, OfferTryOther{Name: a.Name, Discount: a.Discount})
		}
	}
	for _, g := range eval.Gifts {
		if g.OfferID == rule.id {
			out.Gift = fmt.Sprintf("%d × %s", g.Qty, g.GiftName)
		} else {
			out.Others = append(out.Others, OfferTryOther{Name: g.Name, Why: "gives a gift"})
		}
	}
	if rule.offerType == offerTypeGiftWithPurchase {
		out.Charged = run.chargedGifts(rule)
	}
	names := map[string]string{}
	for _, r := range run.all {
		names[r.id] = r.name
	}
	var skipped []OfferTryOther
	for id, why := range eval.why {
		if id != rule.id {
			skipped = append(skipped, OfferTryOther{Name: names[id], Why: why})
		}
	}
	sort.Slice(skipped, func(i, j int) bool { return skipped[i].Name < skipped[j].Name })
	out.Others = append(out.Others, skipped...)
	if out.Discount == 0 && out.Gift == "" {
		if out.Why = eval.why[rule.id]; rule.offerType == offerTypeBonusPoints {
			out.Why = "gives points, not money off"
		}
	}
	return out, nil
}

// offerWords is an offer in one plain line: what it gives, then on what
// terms. An approver reads it too (663.6).
func offerWords(r offerRule) string {
	rs := func(v float64) string { return "Rs " + couponNumber(v) }
	on := offerScopeWords(r)
	var parts []string
	add := func(format string, args ...interface{}) { parts = append(parts, fmt.Sprintf(format, args...)) }

	free := "free"
	if r.getDiscountPct > 0 && r.getDiscountPct < 100 {
		free = "at " + couponNumber(r.getDiscountPct) + "% off"
	}
	switch r.offerType {
	case offerTypePercentage:
		add("%s%% off %s", couponNumber(r.discountPct), on)
	case offerTypeFlat:
		add("%s off %s", rs(r.discountAmount), on)
	case offerTypeItemSlabs:
		var steps []string
		for _, s := range r.itemSlabs {
			if !s.paused {
				steps = append(steps, s.words())
			}
		}
		by := "each item"
		if r.slabWholeLine {
			by = "each line"
		}
		add("By the price of %s in %s: %s", by, on, strings.Join(steps, ", "))
	case offerTypeBuyXGetY:
		add("Buy %d get %d %s on %s", r.buyQty, r.getQty, free, on)
	case offerTypeBuyAGetB:
		add("Buy %d of %s, get %d of %s %s", r.buyQty, on, r.getQty, offerCount(len(splitSKUList(r.getList)), "listed item"), free)
	case offerTypeBundlePrice:
		add("Any %d of %s for %s", r.bundleQty, on, rs(r.bundlePrice))
	case offerTypeSpendSlabs, offerTypeQtySlabs:
		var steps []string
		for _, s := range r.slabs {
			from, off := "from "+rs(s.from), rs(s.value)
			if r.offerType == offerTypeQtySlabs {
				from = "from " + offerCount(int(s.from), "item")
			}
			if s.pct {
				off = couponNumber(s.value) + "%"
			}
			steps = append(steps, from+" "+off+" off")
		}
		add("On %s: %s", on, strings.Join(steps, ", "))
	case offerTypeFixedPrice:
		add("%s each on %s", rs(r.offerPrice), on)
	case offerTypeCombo:
		add("One from each of %d lists for %s", len(r.comboLists), rs(r.offerPrice))
	case offerTypeGiftWithPurchase:
		gift := r.giftItem
		switch codes := giftCodes(r); { // 663.8
		case len(codes) > giftNamesShown:
			gift = fmt.Sprintf("any of %d items", len(codes))
		case len(codes) > 0:
			gift = strings.Join(codes, " or ")
		}
		add("Free gift with %s: %d × %s", on, max(r.giftQty, 1), gift)
		if r.buyQty > 0 {
			add("one for every %s", offerCount(r.buyQty, "item"))
		}
	case offerTypeBonusPoints:
		per := map[string]string{"Spend": "for every " + rs(r.bonusStep) + " spent", "Unit": "for every item"}[r.bonusBasis]
		if per == "" {
			per = "a bill"
		}
		add("%s %s on %s", offerCount(r.bonusPoints, "bonus point"), per, on)
	default:
		add("%s on %s", r.offerType, on)
	}
	if n := len(splitSKUList(r.excludeList)); n > 0 {
		add("not %s", offerCount(n, "excluded item"))
	}
	if r.maxDiscountAmount > 0 {
		add("up to %s", rs(r.maxDiscountAmount))
	}
	if r.minBillAmount > 0 {
		add("on a bill of %s or more", rs(r.minBillAmount))
	}
	if r.minQty > 0 {
		add("from %s", offerCount(r.minQty, "item"))
	}
	switch {
	case r.couponCode != "":
		add("with code %s", r.couponCode)
	case r.couponOnly:
		add("with a coupon")
	}
	if r.customerTier != "" {
		add("%s customers", r.customerTier)
	}
	if r.customerTag != "" {
		add("customers tagged %s", r.customerTag)
	}
	if r.stores != "" {
		add("at %s", strings.Join(splitSKUList(r.stores), ", "))
	}
	switch {
	case r.validFrom != "" && r.validTo != "":
		add("%s to %s", r.validFrom, r.validTo)
	case r.validFrom != "":
		add("from %s", r.validFrom)
	case r.validTo != "":
		add("until %s", r.validTo)
	}
	if r.days != nil {
		var days []string
		for d, name := range []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"} {
			if d < len(r.days) && r.days[d] {
				days = append(days, name)
			}
		}
		add("on %s", strings.Join(days, ", "))
	}
	if r.timed {
		clock := func(m, blank int) string {
			if m < 0 {
				m = blank
			}
			return fmt.Sprintf("%02d:%02d", m/60, m%60)
		}
		add("%s to %s", clock(r.hourFrom, 0), clock(r.hourTo, 24*60-1))
	}
	if len(r.payModes) > 0 {
		add("paid by %s", strings.Join(r.payModes, " or "))
	}
	if r.maxUses > 0 {
		add("%s in all", offerCount(r.maxUses, "bill"))
	}
	if r.maxUsesPerCustomer > 0 {
		add("%s a customer", offerCount(r.maxUsesPerCustomer, "bill"))
	}
	if r.budget > 0 {
		add("budget %s", rs(r.budget))
	}
	if r.hasFloor {
		if r.floorMargin > 0 {
			add("keeps %s%% margin", couponNumber(r.floorMargin))
		} else {
			add("never below cost")
		}
	}
	if r.onLeft && offerTakesPct(r.offerType) {
		add("on what other offers leave")
	}
	if r.group != "" {
		add("best of group %s", r.group)
	}
	if !r.stackable {
		add("not with other offers")
	}
	return strings.Join(parts, " · ")
}

// words is a slab as "Rs 500 to 1000 10%".
func (s offerItemSlab) words() string {
	span := couponNumber(PaiseToRupees(s.from))
	if s.to < 0 {
		span = "Rs " + span + " and above "
	} else {
		span = "Rs " + span + " to " + couponNumber(PaiseToRupees(s.to)) + " "
	}
	switch s.kind {
	case '%':
		span += couponNumber(s.value) + "% off"
	case '@':
		span += "at Rs " + couponNumber(s.value)
	default:
		span += "Rs " + couponNumber(s.value) + " off"
	}
	if s.max > 0 {
		span += " up to Rs " + couponNumber(PaiseToRupees(s.max))
	}
	return span
}

func offerScopeWords(r offerRule) string {
	if r.scopeValue == "" && (r.scope == offerScopeItem || r.scope == offerScopeCategory) {
		return "the bill" // 690.1: none named is the whole bill (offerWholeBill)
	}
	switch r.scope {
	case offerScopeItem:
		return "item " + r.scopeValue
	case offerScopeCategory:
		return "category " + r.scopeValue
	case offerScopeProductGroup:
		return "product group " + r.scopeValue
	case offerScopeSKUList:
		return offerCount(len(splitSKUList(r.scopeValue)), "listed item")
	case offerScopeDesignList:
		return offerCount(len(splitSKUList(r.scopeValue)), "listed design")
	}
	return "the bill"
}

func offerCount(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}
