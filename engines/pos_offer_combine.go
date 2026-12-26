// engines: how a bill's offers combine (item 663.5). Offers of one group never
// meet on the same item: the customer gets the best of them. An offer can also
// take its % on what the offers before it left, instead of the full price.

package engines

import (
	"fmt"
	"sort"
	"strings"
)

// The two answers of Offer.discount_on; blank is the full price.
const (
	offerOnFullPrice  = "Full price"
	offerOnWhatIsLeft = "What is left"
)

// offerChoice is how the groups of a bill were settled: the offers that lost
// and to which offer, and the lines left to an offer that shares its group.
type offerChoice struct {
	lost  map[string]string // offer id -> the name of the offer used instead
	lines map[string][]bool // offer id -> the lines it may discount
}

func (c offerChoice) copy() offerChoice {
	out := offerChoice{lost: map[string]string{}, lines: map[string][]bool{}}
	for k, v := range c.lost {
		out.lost[k] = v
	}
	for k, v := range c.lines {
		out.lines[k] = v
	}
	return out
}

// offerByLine is true for the types that price each item by itself, so one
// can cover the items another of its group left.
func offerByLine(typ string) bool {
	return typ == offerTypePercentage || typ == offerTypeItemSlabs || typ == offerTypeFixedPrice
}

// gives is what an answer is worth to the customer: the money off and the
// price of the gifts it offers.
func (e *OfferEvaluation) gives() float64 {
	sum := e.TotalDiscount
	for _, g := range e.Gifts {
		sum += g.worth
	}
	return round2(sum)
}

// settleGroups picks, for each group with two or more offers of use on this
// bill, the way of using them that gives the customer the most. Offers of the
// same worth keep their order, so the first by priority wins.
func (r *offerRun) settleGroups(grant *couponGrant) offerChoice {
	choice := offerChoice{}.copy()
	var names []string
	groups := map[string][]offerRule{}
	codes := newOfferCodes(r.input.CouponCodes, r.all, grant)
	for _, rule := range r.rules {
		if rule.group == "" || rule.offerType == offerTypeBonusPoints {
			continue
		}
		if _, _, open := codes.opens(rule, rule.offerType == offerTypeGiftWithPurchase); !open ||
			r.whyNot(rule, r.input.Lines) != "" {
			continue
		}
		name := strings.ToLower(rule.group)
		if len(groups[name]) == 0 {
			names = append(names, name)
		}
		groups[name] = append(groups[name], rule)
	}
	for _, name := range names {
		if len(groups[name]) > 1 {
			choice = r.settleGroup(grant, groups[name], choice)
		}
	}
	return choice
}

// groupOffer is one offer of a group with what it does when it is the only
// one of its group on the bill.
type groupOffer struct {
	offerRule
	solo  *OfferEvaluation
	takes []int64 // what it takes off each line, in paise
	gives int64
}

func (r *offerRun) settleGroup(grant *couponGrant, rules []offerRule, so offerChoice) offerChoice {
	lose := func(c offerChoice, by string, keep map[string]bool) offerChoice {
		out := c.copy()
		for _, rule := range rules {
			if !keep[rule.id] {
				out.lost[rule.id] = by
			}
		}
		return out
	}

	var offers []groupOffer
	for _, rule := range rules {
		o := groupOffer{offerRule: rule, solo: r.once(grant, lose(so, rule.name, map[string]bool{rule.id: true}))}
		o.takes = o.solo.shares[rule.id]
		o.gives = sumPaise(o.takes)
		for _, g := range o.solo.Gifts {
			if g.OfferID != rule.id {
				continue
			}
			// A gift is earned by the items its offer is for.
			o.takes, o.gives = make([]int64, len(r.input.Lines)), RupeesToPaise(g.worth)
			for i, l := range r.input.Lines {
				if offerInScope(rule, l) {
					o.takes[i] = 1
				}
			}
		}
		if o.takes != nil {
			offers = append(offers, o)
		}
	}
	if len(offers) < 2 {
		return so // each says for itself why it gives nothing
	}

	var best offerChoice
	most := -1.0
	try := func(c offerChoice, e *OfferEvaluation) {
		if e == nil {
			e = r.once(grant, c)
		}
		if g := e.gives(); g > most+0.004 {
			best, most = c, g
		}
	}
	// Each in turn takes its items, and the others, biggest first, what is left.
	order := append([]groupOffer(nil), offers...)
	sort.SliceStable(order, func(i, j int) bool { return order[i].gives > order[j].gives })
	for _, lead := range offers {
		c, joined := r.groupLedBy(lead, order, lose(so, lead.name, map[string]bool{lead.id: true}))
		if joined {
			try(c, nil)
		} else {
			try(c, lead.solo)
		}
	}
	if c, ok := r.groupPerLine(offers, lose(so, "", nil)); ok {
		try(c, nil)
	}
	return best
}

// groupLedBy lets one offer have its items, then each other offer the items
// nobody took: only items priced one by one can be split like that, any other
// offer needs all of its items free.
func (r *offerRun) groupLedBy(lead groupOffer, order []groupOffer, c offerChoice) (offerChoice, bool) {
	taken := make([]bool, len(r.input.Lines))
	for i, p := range lead.takes {
		taken[i] = p > 0
	}
	joined := false
	for _, o := range order {
		if o.id == lead.id {
			continue
		}
		free, all := make([]bool, len(taken)), true
		some := false
		for i, p := range o.takes {
			if p <= 0 {
				continue
			}
			free[i] = !taken[i]
			all = all && free[i]
			some = some || free[i]
		}
		if !some || (!all && !offerByLine(o.offerType)) {
			continue
		}
		delete(c.lost, o.id)
		if !all {
			c.lines[o.id] = free
		}
		for i := range free {
			taken[i] = taken[i] || free[i]
		}
		joined = true
	}
	return c, joined
}

// groupPerLine gives each item the offer that takes the most off it.
func (r *offerRun) groupPerLine(offers []groupOffer, c offerChoice) (offerChoice, bool) {
	var by []groupOffer
	for _, o := range offers {
		if offerByLine(o.offerType) {
			by = append(by, o)
		}
	}
	if len(by) < 2 {
		return c, false
	}
	lines := make([][]bool, len(by))
	for i := range lines {
		lines[i] = make([]bool, len(r.input.Lines))
	}
	winners, first := map[string]bool{}, ""
	for l := range r.input.Lines {
		win := -1
		for i, o := range by {
			if o.takes[l] > 0 && (win < 0 || o.takes[l] > by[win].takes[l]) {
				win = i
			}
		}
		if win < 0 {
			continue
		}
		lines[win][l] = true
		winners[by[win].id] = true
		if first == "" {
			first = by[win].name
		}
	}
	if len(winners) < 2 {
		return c, false // one offer is best everywhere: already tried
	}
	for i, o := range by {
		if winners[o.id] {
			delete(c.lost, o.id)
			c.lines[o.id] = lines[i]
		}
	}
	for id, name := range c.lost {
		if name == "" {
			c.lost[id] = first
		}
	}
	return c, true
}

// offerPctBase is the amount an offer's % is taken on: the full price of its
// items, or what earlier offers left of it.
func offerPctBase(rule offerRule, lines []OfferCartLine, gross float64) float64 {
	if !rule.onLeft {
		return offerScopedAmount(rule, lines, gross)
	}
	var left int64
	for _, l := range lines {
		if offerInScope(rule, l) {
			left += l.left
		}
	}
	return PaiseToRupees(left)
}

// offerTakesPct is true when an offer of this type can give a %.
func offerTakesPct(typ string) bool {
	switch typ {
	case offerTypePercentage, offerTypeItemSlabs, offerTypeSpendSlabs, offerTypeQtySlabs:
		return true
	}
	return false
}

// validateOfferCombine checks what 663.5 and 663.6 added to an Offer.
func validateOfferCombine(docData map[string]interface{}) error {
	bad := func(format string, args ...interface{}) error {
		return &ValidationError{Code: "POSOFF-0882", Message: fmt.Sprintf(format, args...)}
	}
	if on := strField(docData, "discount_on"); on != "" && on != offerOnFullPrice && on != offerOnWhatIsLeft {
		return bad("Discount on must be %s or %s.", offerOnFullPrice, offerOnWhatIsLeft)
	}
	if strings.ContainsAny(strField(docData, "offer_group"), ",;\n") {
		return bad("An offer is in one group only.")
	}
	if numFromInterface(docData["budget_amount"]) < 0 {
		return bad("Budget cannot be below 0.")
	}
	if m := numFromInterface(docData["keep_margin_pct"]); m < 0 || m >= 100 {
		return bad("Keep margin %% must be from 0 to 99 (blank is no floor).")
	}
	return validateOfferFunding(docData) // 663.9
}
