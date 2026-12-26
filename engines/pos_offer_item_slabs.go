// engines: the Item Price Slabs offer - each piece gets the discount of the
// price slab it falls in, by itself, with no code.

package engines

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Ask 663.1 (user, 2026-12-25): "0-500 5%, 500-1000 10%, above 1000 15%, item
// level". Unlike Spend Slabs, which measure what the whole scope adds up to,
// every item is judged by its own selling price before any offer: two pieces
// of 300 are 5% off each, never 10% off 600. The rate is on the whole piece,
// not progressive.
//
// The slabs are written one after another in the same field the other slab
// types use: "0-500=5%; 500-1000=10%; 1000+=15%". A value ending in % is a
// percentage, a plain number is rupees off, "@499" is the price itself. A
// slab can add "max 300" (rupees at most) and "(paused)" (kept, gives
// nothing). The first slab a price fits is used, so a price on a shared edge
// takes the lower slab: 500 gets 5%, 500.01 gets 10%.

const (
	// offerTypeItemSlabs: each item by the slab its own price falls in.
	offerTypeItemSlabs = "Item Price Slabs"

	// The slab_basis options. Blank is Each piece.
	offerSlabEachPiece = "Each piece"
	offerSlabWholeLine = "Whole line"
)

// offerItemSlab is one price slab. Amounts are paise; to < 0 is "and above".
type offerItemSlab struct {
	from, to int64
	kind     byte    // '%' percent off, '-' rupees off, '@' the price itself
	value    float64 // the percentage, or rupees
	max      int64   // most it takes off, 0 = no limit
	paused   bool
}

var offerItemSlabRE = regexp.MustCompile(`(?i)^(\d+(?:\.\d+)?)(?:-(\d+(?:\.\d+)?)|(\+))=(@?)(\d+(?:\.\d+)?)(%?)(?:max(\d+(?:\.\d+)?))?(\(?(?:paused|off)\)?)?$`)

// parseOfferItemSlabs reads the slabs, sorted by price. Two slabs may share
// an edge (500) but not a range.
func parseOfferItemSlabs(v string) ([]offerItemSlab, error) {
	var out []offerItemSlab
	clean := strings.NewReplacer(",", "", "₹", "", "–", "-", "—", "-", " ", "", "\t", "")
	for _, part := range strings.FieldsFunc(v, func(r rune) bool { return r == ';' || r == '|' || r == '\n' || r == '\r' }) {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		m := offerItemSlabRE.FindStringSubmatch(clean.Replace(part))
		if m == nil {
			return nil, fmt.Errorf("slab %q is not like 0-500=5%% or 1000+=15%%", part)
		}
		num := func(s string) float64 { f, _ := strconv.ParseFloat(s, 64); return f }
		s := offerItemSlab{from: RupeesToPaise(num(m[1])), to: -1, kind: '-', value: num(m[5]), max: RupeesToPaise(num(m[7])), paused: m[8] != ""}
		if m[3] == "" {
			s.to = RupeesToPaise(num(m[2]))
			if s.to < s.from {
				return nil, fmt.Errorf("slab %q ends before it starts", part)
			}
		}
		switch {
		case m[4] != "" && m[6] != "":
			return nil, fmt.Errorf("slab %q: a price each cannot be a %%", part)
		case m[4] != "":
			s.kind = '@'
		case m[6] != "":
			s.kind = '%'
		}
		if s.value <= 0 || (s.kind == '%' && s.value > 100) {
			return nil, fmt.Errorf("slab %q: the discount must be above 0, and a percentage up to 100%%", part)
		}
		out = append(out, s)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].from != out[j].from {
			return out[i].from < out[j].from
		}
		return out[i].to >= 0 && (out[j].to < 0 || out[i].to < out[j].to)
	})
	for i := 1; i < len(out); i++ {
		if a, b := out[i-1], out[i]; a.to < 0 || b.from < a.to || a.from == b.from {
			return nil, fmt.Errorf("slabs %s and %s overlap: an item can be in one only", a.span(), b.span())
		}
	}
	return out, nil
}

// span is "0 to 500" or "1000 and above".
func (s offerItemSlab) span() string {
	if s.to < 0 {
		return fmt.Sprintf("%v and above", PaiseToRupees(s.from))
	}
	return fmt.Sprintf("%v to %v", PaiseToRupees(s.from), PaiseToRupees(s.to))
}

func (s offerItemSlab) label() string {
	switch s.kind {
	case '%':
		return fmt.Sprintf("%.4g%%", s.value)
	case '@':
		return fmt.Sprintf("at %.2f", s.value)
	}
	return fmt.Sprintf("%.2f off", s.value)
}

// offerItemSlabFor is the slab an amount falls in: the first that holds it.
func offerItemSlabFor(slabs []offerItemSlab, amount int64) (offerItemSlab, bool) {
	for _, s := range slabs {
		if amount >= s.from && (s.to < 0 || amount <= s.to) {
			return s, true
		}
	}
	return offerItemSlab{}, false
}

// off is what the slab takes off an amount: rounded to the paisa, never more
// than its limit or the amount itself.
func (s offerItemSlab) off(amount int64) int64 {
	if s.paused || amount <= 0 {
		return 0
	}
	var d int64
	switch s.kind {
	case '%':
		d = int64(math.Round(float64(amount) * s.value / 100))
	case '@':
		d = amount - RupeesToPaise(s.value)
	default:
		d = RupeesToPaise(s.value)
	}
	if s.max > 0 && d > s.max {
		d = s.max
	}
	if d > amount {
		d = amount
	}
	if d < 0 {
		return 0
	}
	return d
}

// offerItemSlabShares is what an Item Price Slabs offer takes off each line,
// in paise, and how many pieces each slab took, in a few words.
func offerItemSlabShares(rule offerRule, lines []OfferCartLine) ([]int64, string) {
	shares := make([]int64, len(lines))
	pieces := map[string]int{}
	var order []string
	for i, l := range lines {
		if l.Qty <= 0 || !offerInScope(rule, l) {
			continue
		}
		amount, times := RupeesToPaise(l.SalePrice), int64(l.Qty)
		if rule.slabWholeLine {
			amount, times = amount*times, 1
		}
		s, ok := offerItemSlabFor(rule.itemSlabs, amount)
		if !ok {
			continue
		}
		if rule.onLeft && s.kind == '%' { // 663.5: judged on the price, taken on what is left
			amount = l.left / times
		}
		if shares[i] = s.off(amount) * times; shares[i] <= 0 {
			continue
		}
		k := s.label()
		if pieces[k] == 0 {
			order = append(order, k)
		}
		pieces[k] += l.Qty
	}
	parts := make([]string, 0, len(order))
	for _, k := range order {
		parts = append(parts, fmt.Sprintf("%s on %d", k, pieces[k]))
	}
	return shares, strings.Join(parts, ", ")
}

// offerItemSlabDiscount is the same as one amount, for offerDiscountFor.
func offerItemSlabDiscount(rule offerRule, lines []OfferCartLine) (float64, string) {
	shares, how := offerItemSlabShares(rule, lines)
	return PaiseToRupees(sumPaise(shares)), how
}

// offerItemSlabWeights is what each line can still give of its own share:
// another offer may already have used part of its value. A line never gives
// more, so no line pays for another line's slab.
func offerItemSlabWeights(rule offerRule, lines []OfferCartLine) []int64 {
	w, _ := offerItemSlabShares(rule, lines)
	for i := range w {
		if w[i] > lines[i].left {
			w[i] = lines[i].left
		}
	}
	return w
}

func sumPaise(v []int64) int64 {
	var n int64
	for _, p := range v {
		n += p
	}
	return n
}

// validateOfferItemSlabs is the save check; blank text is a missing setup.
func validateOfferItemSlabs(slabs, basis string) string {
	got, err := parseOfferItemSlabs(slabs)
	if err != nil {
		return err.Error()
	}
	if len(got) == 0 {
		return offerTypeItemSlabs + " needs slabs, for example 0-500=5%; 500-1000=10%; 1000+=15%."
	}
	switch basis {
	case "", offerSlabEachPiece:
	case offerSlabWholeLine:
		for _, s := range got {
			if s.kind == '@' {
				return "A price each needs Slab by: Each piece."
			}
		}
	default:
		return "Slab by is Each piece or Whole line."
	}
	return ""
}
