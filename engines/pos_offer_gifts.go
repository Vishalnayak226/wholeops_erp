// engines: which gift on a bill an offer pays for, and offers that let the
// customer choose the gift (item 663.8; BRD §19).

package engines

import (
	"fmt"
	"sort"
	"strings"
)

// A Gift With Purchase offer names its gift in gift_item, or lists the ones
// the customer may choose from in get_list, or both. The bill earns Qty of
// them in any mix. Only an item sold as a gift alone (Item Type, Sellability
// Promotional gift only) is free; authorizePromoLines pairs those lines with
// the gifts the bill earned.

// giftNamesShown is how many choices the till names before "N more".
const giftNamesShown = 3

// giftCodes is every code an offer's gift may be, its own gift first.
func giftCodes(rule offerRule) []string {
	var out []string
	seen := map[string]bool{}
	for _, c := range append([]string{rule.giftItem}, splitSKUList(rule.getList)...) {
		if k := strings.ToUpper(strings.TrimSpace(c)); k != "" && !seen[k] {
			seen[k] = true
			out = append(out, strings.TrimSpace(c))
		}
	}
	return out
}

// giftChoice is the gift a rule gives: what the till calls it, what one is
// worth at most, and the lines of the bill that can be it.
func (r *offerRun) giftChoice(rule offerRule, qty int) EligibleGift {
	codes := giftCodes(rule)
	g := EligibleGift{OfferID: rule.id, Name: rule.name, Qty: qty, set: offerCodeSet(strings.Join(codes, ","))}
	var names []string
	for i, c := range codes {
		if i == giftNamesShown {
			names = append(names[:1], fmt.Sprintf("any of %d more", len(codes)-1))
			break
		}
		item := r.giftItem(c)
		if i == 0 {
			g.GiftItem = item.code
		}
		g.set[strings.ToUpper(item.code)] = true
		names = append(names, item.name)
		if w := item.price * float64(qty); w > g.worth {
			g.worth = w
		}
	}
	g.GiftName = strings.Join(names, " or ")
	g.covers = make([]bool, len(r.input.Lines))
	for i, l := range r.input.Lines {
		g.covers[i] = offerSetHas(g.set, l)
	}
	return g
}

// chargedGifts names the gifts that are ordinary items: only a promo-only item
// is free at the till, any other one on the bill is sold (authorizePromoLines).
func (r *offerRun) chargedGifts(rule offerRule) []string {
	var out []string
	for _, c := range giftCodes(rule) {
		if policy, _, known := ItemPolicyForSKU(r.tenantID, c); known && policy.Sellability != SellPromoOnly {
			out = append(out, r.giftItem(c).name)
		}
	}
	return out
}

// canBe is true when a bill line is one of the gift's choices. code is the
// line's item code, for a line scanned by another of its codes.
func (g EligibleGift) canBe(line int, sku, code string) bool {
	return (line < len(g.covers) && g.covers[line]) || g.set[strings.ToUpper(strings.TrimSpace(sku))] ||
		(code != "" && g.set[strings.ToUpper(strings.TrimSpace(code))])
}

// giftPairing pairs the gift units on a bill with the gifts it earned, one
// unit at a time: a gift already full lets go of a unit another gift can take.
type giftPairing struct {
	gifts []EligibleGift
	fits  map[int][]bool // bill line -> which gifts it can be
	units map[int][]int  // bill line -> units paired with each gift
	taken []int
}

func newGiftPairing(gifts []EligibleGift) *giftPairing {
	return &giftPairing{gifts: gifts, fits: map[int][]bool{}, units: map[int][]int{}, taken: make([]int, len(gifts))}
}

// add pairs qty units of a line and returns how many found a gift. A gift a
// coupon gives is used only when no other is left, so the coupon is kept.
func (p *giftPairing) add(line, qty int, sku, code string) int {
	fits, any := make([]bool, len(p.gifts)), false
	for i, g := range p.gifts {
		fits[i] = g.canBe(line, sku, code)
		any = any || fits[i]
	}
	p.fits[line], p.units[line] = fits, make([]int, len(p.gifts))
	if !any {
		return 0
	}
	for n := 0; n < qty; n++ {
		if !p.place(line, false, make([]bool, len(p.gifts))) && !p.place(line, true, make([]bool, len(p.gifts))) {
			return n
		}
	}
	return qty
}

func (p *giftPairing) place(line int, coupons bool, seen []bool) bool {
	for i, g := range p.gifts {
		if seen[i] || !p.fits[line][i] || (g.Voucher != "" && !coupons) {
			continue
		}
		seen[i] = true
		if p.taken[i] < g.Qty {
			p.taken[i]++
			p.units[line][i]++
			return true
		}
		for other, units := range p.units {
			if units[i] > 0 && p.place(other, coupons, seen) {
				units[i]--
				p.units[line][i]++
				return true
			}
		}
	}
	return false
}

// earned is how many gifts the bill earned that a line can be.
func (p *giftPairing) earned(line int) int {
	n := 0
	for i, ok := range p.fits[line] {
		if ok {
			n += p.gifts[i].Qty
		}
	}
	return n
}

// paidFor names the offers a line's units are paired with, and the coupon
// when one of them needs it.
func (p *giftPairing) paidFor(line int) (offers, coupon string) {
	var ids []string
	for i, n := range p.units[line] {
		if n == 0 {
			continue
		}
		ids = append(ids, p.gifts[i].OfferID)
		if coupon == "" {
			coupon = p.gifts[i].Voucher
		}
	}
	sort.Strings(ids)
	return strings.Join(ids, ","), coupon
}

// authorizePromoLines checks every promo-only line against what authorises it
// (blueprint 10.2, ITM-004): its parent item on the bill (a Free With Item
// type - resolveFreeItemLines has already checked the quantity) or a Gift
// With Purchase offer this cart qualifies for, up to the offer's quantity.
func authorizePromoLines(tenantID string, req QuoteRequest, result *QuoteResult) error {
	pairs := newGiftPairing(result.Gifts)
	var gifts []int
	for i := range result.Lines {
		line := &result.Lines[i]
		policy, item, known := ItemPolicyForSKU(tenantID, line.Sku)
		code := ""
		if known {
			code = pimString(item["code"])
		}
		if !known || policy.Sellability != SellPromoOnly {
			for g := range result.Gifts { // charged for, but it was handed over
				if result.Gifts[g].canBe(i, line.Sku, code) {
					result.Gifts[g].Taken += line.Qty
				}
			}
			continue
		}
		if ItemRules(tenantID, item).NeedsParentItem {
			continue // authorised by its parent item, checked in resolveFreeItemLines
		}
		if free := pairs.add(i, line.Qty, line.Sku, code); free < line.Qty {
			label := posLineLabel(item, line.Sku)
			msg := fmt.Sprintf("%s is a promotional gift and this bill has not earned it", label)
			switch earned := pairs.earned(i); {
			case earned > 0 && line.Qty > earned:
				msg = fmt.Sprintf("this bill has earned %d of %s, not %d - remove the extra", earned, label, line.Qty)
			case earned > 0:
				msg = fmt.Sprintf("this bill has more gifts than the %d it earned - remove %s or another", earned, label)
			}
			logPOSPolicyAttempt(tenantID, req.CartNumber, req.Location, line.Sku, ItemExceptionPromoOnly, "POSOFF-0412", msg)
			return &ValidationError{Code: "POSOFF-0412", SubFor: line.Sku, Message: msg + " (a Gift With Purchase offer has to qualify it)"}
		}
		gifts = append(gifts, i)
	}
	for _, i := range gifts {
		result.Lines[i].PriceSource = PriceSourceGWP
		result.Lines[i].PromotionRef, result.Lines[i].PromotionCode = pairs.paidFor(i)
	}
	for g, n := range pairs.taken {
		result.Gifts[g].Taken += n
	}
	return nil
}
