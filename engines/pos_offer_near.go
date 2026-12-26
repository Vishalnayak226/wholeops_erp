// engines: the automatic offer a bill is close to - "Rs 500 more" - for the
// till to tell the customer (item 663.11; BRD §14).

package engines

import (
	"math"
	"strings"
)

// NearOffer is an automatic offer the bill gets once it is Amount bigger.
type NearOffer struct {
	Name   string  `json:"name"`
	Amount float64 `json:"amount"`
	// OwnItems: only what the offer is for counts towards the amount.
	OwnItems bool `json:"own_items,omitempty"`
}

// nearOffer is the closest one, nil when there is none. It is told only when
// it is true: the amount is all that keeps the offer off, and with it the
// offer gives something here. Before half of the amount is on the bill it is
// not close.
func (r *offerRun) nearOffer(e *OfferEvaluation) *NearOffer {
	var near *NearOffer
	for i, rule := range r.rules {
		if rule.couponOnly || rule.couponCode != "" || r.dropsApplied(i, e) {
			continue
		}
		lines := r.linesLeft(e, rule.offerType == offerTypeGiftWithPurchase)
		more, own := r.amountShort(rule, lines, e.why[rule.id])
		if more <= 0 || (near != nil && more >= near.Amount) || !r.givesOnceMet(rule, lines) {
			continue
		}
		near = &NearOffer{Name: rule.name, Amount: more, OwnItems: own}
	}
	return near
}

// linesLeft are the bill's lines with what its offers left of each: the paid
// ones only for a gift, which is judged on them.
func (r *offerRun) linesLeft(e *OfferEvaluation, paidOnly bool) []OfferCartLine {
	var out []OfferCartLine
	for i, l := range r.input.Lines {
		if paidOnly && l.SalePrice <= 0 {
			continue
		}
		for _, shares := range e.shares {
			l.left -= shares[i]
		}
		out = append(out, l)
	}
	return out
}

// amountShort is how many rupees more the offer needs, 0 when something else
// keeps it off (why is what the bill was told) or the bill is not half way.
func (r *offerRun) amountShort(rule offerRule, lines []OfferCartLine, why string) (more float64, own bool) {
	met := rule
	met.minBillAmount = 0
	if r.whyNot(met, lines) != "" {
		return 0, false
	}
	have, need, told := r.gross, rule.minBillAmount, r.whyNot(rule, lines)
	if rule.offerType == offerTypeSpendSlabs && len(rule.slabs) > 0 {
		if told == "" {
			told = offerNothingWhy(rule, lines, r.gross)
		}
		if start, spent := rule.slabs[0].from, offerScopedAmount(rule, lines, r.gross); spent < start {
			own = !offerWholeBill(rule) || len(rule.excludeSet) > 0
			if own && need > have {
				return 0, false // two amounts to reach: no one figure is true
			}
			if own {
				have, need = spent, start
			} else {
				need = math.Max(need, start)
			}
		}
	}
	if need <= have || told != why || have*2 < need {
		return 0, false
	}
	return round2(need - have), own
}

// givesOnceMet: with its amount met, the offer gives something on this bill.
func (r *offerRun) givesOnceMet(rule offerRule, lines []OfferCartLine) bool {
	gross := math.Max(r.gross, rule.minBillAmount)
	rule.minBillAmount = 0
	qty := offerQualifyingQty(rule, lines)
	if qty <= 0 || !r.hasUses(rule) {
		return false
	}
	if rule.offerType == offerTypeGiftWithPurchase {
		return qty >= rule.buyQty
	}
	if rule.offerType == offerTypeSpendSlabs && len(rule.slabs) > 0 {
		rule.slabs = append([]offerSlab(nil), rule.slabs...)
		rule.slabs[0].from = 0
	}
	discount, _ := offerDiscountFor(rule, lines, gross)
	if rule.maxDiscountAmount > 0 {
		discount = math.Min(discount, rule.maxDiscountAmount)
	}
	if discount <= 0 {
		return false
	}
	shares := offerShares(rule, lines, RupeesToPaise(round2(discount)))
	r.keepFloor(rule, lines, shares)
	given := PaiseToRupees(sumPaise(shares))
	return given > 0 && r.inBudget(rule, given)
}

// dropsApplied: getting offer i would take away one the bill already has - the
// other offer of its group, or one that comes after an offer that stands alone.
func (r *offerRun) dropsApplied(i int, e *OfferEvaluation) bool {
	rule := r.rules[i]
	on := map[string]bool{}
	for _, a := range e.Applied {
		on[a.OfferID] = true
	}
	for _, g := range e.Gifts {
		on[g.OfferID] = true
	}
	for j, other := range r.rules {
		if j == i || !on[other.id] {
			continue
		}
		if rule.group != "" && strings.EqualFold(rule.group, other.group) {
			return true
		}
		if j > i && !rule.stackable && rule.offerType != offerTypeGiftWithPurchase && other.offerType != offerTypeGiftWithPurchase {
			return true
		}
	}
	return false
}
