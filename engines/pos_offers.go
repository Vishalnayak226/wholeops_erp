// engines: the till's offer evaluator.

package engines

import (
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"
	"wholeops_erp/db"

	"github.com/lib/pq"
)

// Stage 30.7: the POS offer evaluator. Offers are configured in the ERP as
// Offer documents (db/migrations/migrations_stage28_2_pos_offers.sql, a flat-schema
// Master so create/list/edit come free from the generic doctype machinery)
// and are applied here, server-side, at checkout - so a change to an offer in
// the ERP takes effect on the very next POS sale with no POS-side deploy or
// cache to clear.
//
// Server-side evaluation is the whole point: the POS screen shows what the
// evaluator returns, but the discount that actually reaches the sale is
// recomputed here from the tenant's own Offer rows. A tampered client can't
// invent a discount, and an offline-replayed cart is re-evaluated against the
// rules as they stand when it lands.

// OfferScope / OfferType values, mirroring the doctype's Select options.
const (
	offerScopeBill     = "Bill"
	offerScopeItem     = "Item"
	offerScopeCategory = "Category"
	// Stage 57.10 (user decision 2026-10-07): target a group of products, not
	// only one item or one category. A PIM Product Group (static or dynamic,
	// resolved live) or an explicit list of SKUs.
	offerScopeProductGroup = "Product Group"
	offerScopeSKUList      = "SKU List"

	offerTypePercentage  = "Percentage Off"
	offerTypeFlat        = "Flat Off"
	offerTypeBuyXGetY    = "Buy X Get Y"
	offerTypeBundlePrice = "Bundle Price"
	// Stage 72.7 (blueprint section 10): no discount - it makes a promo-only
	// gift item eligible, and the till prompts the cashier to scan it.
	offerTypeGiftWithPurchase = "Gift With Purchase"
	// Stage 146.2.1: no discount - extra loyalty points on the bill
	// (engines/loyalty_bonus.go reads these at the earn and the till preview).
	offerTypeBonusPoints = "Bonus Points"
)

// OfferCartLine is one line of the cart being priced. category is resolved
// server-side from the line's Item (never trusted from the client) and only
// when a category-scoped offer actually exists - see resolveLineCategories.
type OfferCartLine struct {
	Sku       string  `json:"sku"`
	Qty       int     `json:"qty"`
	SalePrice float64 `json:"sale_price"`

	category string
	keys     []string // 215.7: the item and design codes a list can name it by (resolveLineKeys)
	pos      int      // 663.5: its place on the bill
	left     int64    // 663.5: what earlier offers left of its value, in paise
	sample   bool     // 663.4: stands for an item the offer being tried covers
}

// OfferEvaluationInput is everything the evaluator needs about a sale.
type OfferEvaluationInput struct {
	Lines       []OfferCartLine `json:"lines"`
	CustomerID  string          `json:"customer_id"`
	CouponCodes []string        `json:"coupon_codes"`
	// 215.8: the store an offer's Stores list is checked against, and the
	// bill being priced, which never counts against an offer's use limit.
	Location   string `json:"location,omitempty"`
	CartNumber string `json:"cart_number,omitempty"`
	// SkipOffers (item 358.2, D2): automatic offers the cashier took off
	// this bill with the Savings panel's x. A coupon offer is not skipped
	// here - the cashier takes its code out instead.
	SkipOffers []string `json:"skip_offers,omitempty"`
	// PaidBy (663.8) is how the bill is paid (POSPaidBy). None: an offer for a
	// way of paying is not given.
	PaidBy []POSTender `json:"paid_by,omitempty"`
}

// AppliedOffer is one offer that matched, and what it took off the bill.
type AppliedOffer struct {
	OfferID     string  `json:"offer_id"`
	Name        string  `json:"name"`
	OfferType   string  `json:"offer_type"`
	Scope       string  `json:"scope"`
	ScopeValue  string  `json:"scope_value,omitempty"`
	CouponCode  string  `json:"coupon_code,omitempty"`
	Discount    float64 `json:"discount"`
	Description string  `json:"description"`
	// Voucher (663.2) is the issued coupon that gave this offer; the sale
	// takes one use of it.
	Voucher string `json:"voucher,omitempty"`
	// LinePaise (663.9) is its share of each bill line, line for line, kept on
	// the bill so a return or a vendor's claim is worked out exactly.
	LinePaise []int64 `json:"line_paise,omitempty"`
}

// OfferEvaluation is the evaluator's full answer.
type OfferEvaluation struct {
	Applied        []AppliedOffer `json:"applied"`
	TotalDiscount  float64        `json:"total_discount"`
	GrossAmount    float64        `json:"gross_amount"`
	NetAmount      float64        `json:"net_amount"`
	UnmatchedCodes []string       `json:"unmatched_codes,omitempty"`
	// Gifts are the Gift With Purchase offers this cart qualifies for.
	Gifts []EligibleGift `json:"gifts,omitempty"`
	// LineDiscounts (Stage 73.1.1) is each input line's share of
	// TotalDiscount, index for index: every applied offer is split across the
	// lines it applies to by what is left of their value, so the shares add
	// up to the bill's discount exactly and no line goes below zero.
	LineDiscounts []float64 `json:"line_discounts"`
	// CouponMessages (663.2) say why a typed code gave nothing here.
	CouponMessages map[string]string `json:"coupon_messages,omitempty"`
	// PayOffers (663.8) are the offers that hang on how the bill is paid.
	PayOffers  []PayOffer `json:"pay_offers,omitempty"`
	NearOffer  *NearOffer `json:"near_offer,omitempty"` // 663.11: the one it is close to
	couponUsed string     // the issued coupon whose offers are in this answer
	// 663.4/663.5: each applied offer's share of each line in paise, and why
	// each other offer gave nothing, by offer id.
	shares map[string][]int64
	why    map[string]string
}

// EligibleGift is one gift a cart has earned: up to Qty of GiftItem, free.
type EligibleGift struct {
	OfferID  string `json:"offer_id"`
	Name     string `json:"name"`
	GiftItem string `json:"gift_item"`
	GiftName string `json:"gift_name"`
	Qty      int    `json:"qty"`
	Voucher  string `json:"voucher,omitempty"` // 663.2: the issued coupon that gives it
	// Taken is how many of them are on the bill (663.8).
	Taken int `json:"taken"`

	worth  float64         // 663.5: the gift's price, to compare it with a discount
	set    map[string]bool // 663.8: the codes it can be (pos_offer_gifts.go)
	covers []bool          // the bill lines that are one of them
}

// offerRule is one Offer document parsed into its evaluated form.
type offerRule struct {
	id                string
	name              string
	offerType         string
	scope             string
	scopeValue        string
	discountPct       float64
	discountAmount    float64
	buyQty            int
	getQty            int
	bundleQty         int
	bundlePrice       float64
	minBillAmount     float64
	minQty            int
	maxDiscountAmount float64
	couponCode        string
	couponOnly        bool // 663.2: only a coupon opens it
	customerTier      string
	validFrom         string
	validTo           string
	priority          float64
	stackable         bool
	// skuSet is the resolved membership of a Product Group or SKU List
	// rule (upper-cased SKU codes and item ids), filled once per evaluation by
	// resolveOfferSKUSets. Nil for every other scope.
	skuSet map[string]bool
	// scopeName is what the till shows for the target - a product group's
	// name rather than its generated code (Stage 57.1 names, not codes).
	scopeName string
	// giftItem / giftQty: a Gift With Purchase offer's gift and how many per
	// qualifying bill (or per buy_qty qualifying units when buy_qty is set).
	giftItem string
	giftQty  int
	// Stage 146.2: a Bonus Points offer's basis (Spend, Unit or Bill), points,
	// rupees per step (Spend) and stores; customerTag targets any offer at
	// customers carrying that tag.
	bonusBasis  string
	bonusPoints int
	bonusStep   float64
	stores      string
	customerTag string

	// Ask 215.7/215.8 (pos_offer_types.go): the new types' values and the
	// conditions. getSet, comboSets and excludeSet are resolved per
	// evaluation like skuSet. days nil = every day; hourFrom/hourTo are
	// minutes after midnight, -1 = no bound, used only when timed. never is
	// a rule whose days or times do not read: it applies nowhere.
	getDiscountPct     float64
	getList            string
	getSet             map[string]bool
	slabs              []offerSlab
	itemSlabs          []offerItemSlab // 663.1: Item Price Slabs
	slabWholeLine      bool
	offerPrice         float64
	comboLists         []string
	comboSets          []map[string]bool
	excludeList        string
	excludeSet         map[string]bool
	days               []bool
	timed              bool
	hourFrom, hourTo   int
	never              bool
	maxUses            int
	maxUsesPerCustomer int

	// 663.5 (pos_offer_combine.go), 663.6 (pos_offer_limits.go).
	group       string  // offers of one group (any case) never meet on an item
	onLeft      bool    // a % is taken on what earlier offers left
	only        []bool  // the lines its group left it; nil = all
	budget      float64 // Rs it may give in total; 0 = no limit
	hasFloor    bool
	floorMargin float64 // % of the price before GST it must leave above cost
	tryout      bool    // 663.4: the form's offer, being tried

	payModes []string // 663.8: the ways of paying it is for; none = any
}

// offersNotSkipped drops the automatic offers the cashier removed (358.2), and
// the saved self of an offer being tried out (663.4).
func offersNotSkipped(rules []offerRule, skip []string, draft string) []offerRule {
	if len(skip) == 0 && draft == "" {
		return rules
	}
	drop := map[string]bool{}
	for _, id := range skip {
		drop[strings.TrimSpace(id)] = true
	}
	kept := rules[:0:0]
	for _, r := range rules {
		if (r.couponCode == "" && !r.couponOnly && drop[r.id]) || (draft != "" && r.id == draft) {
			continue
		}
		kept = append(kept, r)
	}
	return kept
}

// offerRun is one bill's offers, read once and priced as often as needed:
// alone, with a coupon, or with one offer of a group at a time.
type offerRun struct {
	tenantID string
	input    OfferEvaluationInput
	all      []offerRule // every active offer
	rules    []offerRule // the ones this customer and cashier can have, in order
	gross    float64
	tier     string
	today    string
	now      time.Time

	// Looked up once, whichever way the bill is priced.
	usesLeft  map[string]bool
	given     map[string]float64
	floors    map[string]int64
	giftItems map[string]giftOf
}

// newOfferRun reads the active offers and what they need to know of the bill.
// draft (663.4) is a form's offer being tried out: it is added to them, in
// place of its saved self.
func newOfferRun(tenantID string, input OfferEvaluationInput, draft *offerRule) (*offerRun, error) {
	r := &offerRun{tenantID: tenantID, input: input, today: BusinessToday(), now: offerClock(),
		usesLeft: map[string]bool{}, given: map[string]float64{}, floors: map[string]int64{}, giftItems: map[string]giftOf{}}
	for i := range input.Lines {
		l := &input.Lines[i]
		l.pos, l.left = i, RupeesToPaise(l.SalePrice)*int64(l.Qty)
		r.gross += l.SalePrice * float64(l.Qty)
	}
	r.gross = round2(r.gross)

	rules, err := loadActiveOffers(tenantID)
	if err != nil {
		return nil, err
	}
	if draft != nil {
		rules = append(offersNotSkipped(rules, nil, draft.id), *draft)
	}
	resolveOfferSKUSets(tenantID, rules)
	r.all = rules
	if len(rules) == 0 {
		return r, nil
	}
	if input.CustomerID != "" {
		if schema, schemaErr := db.GetTenantSchema(tenantID); schemaErr == nil {
			r.tier = customerLoyaltyTier(schema, input.CustomerID)
		}
	}
	// Only pay for the category lookup when a category-scoped offer exists.
	if offersUseCategoryScope(rules) {
		if err := resolveLineCategories(tenantID, input.Lines); err != nil {
			return nil, err
		}
	}
	if offersUseCodeLists(rules) { // 215.7: designs, get, combo and exclude lists
		if err := resolveLineKeys(tenantID, input.Lines); err != nil {
			return nil, err
		}
	}

	// 146.2.5: an offer for a customer tag is seen by customers carrying it only.
	rules = offersForCustomerTags(rules, tenantID, input.CustomerID)
	rules = offersNotSkipped(rules, input.SkipOffers, "")
	sort.SliceStable(rules, func(i, j int) bool {
		if rules[i].priority != rules[j].priority {
			return rules[i].priority < rules[j].priority
		}
		return rules[i].name < rules[j].name
	})
	r.rules = rules
	return r, nil
}

// price is the bill with its offers, and with what a coupon opens when grant
// is set: the offers of a group settled first, then every offer that applies.
func (r *offerRun) price(grant *couponGrant) *OfferEvaluation {
	return r.once(grant, r.settleGroups(grant))
}

// once walks the offers over the bill and returns the ones that apply plus
// the total discount.
//
// Ordering and stacking: offers are sorted by priority (lower first, then by
// name so the result is deterministic for equal priorities). A non-stackable
// offer that applies ends evaluation - nothing after it is considered, except
// the other offers of the same coupon. This keeps "one big offer OR several
// small ones" predictable for the cashier rather than depending on row order.
// Each offer is worked out on the bill's own prices, unless it takes its % on
// what is left (663.5).
func (r *offerRun) once(grant *couponGrant, choice offerChoice) *OfferEvaluation {
	lines := append([]OfferCartLine(nil), r.input.Lines...)
	result := &OfferEvaluation{Applied: []AppliedOffer{}, GrossAmount: r.gross, NetAmount: r.gross,
		LineDiscounts: make([]float64, len(lines)), shares: map[string][]int64{}, why: map[string]string{}}
	lineOff := make([]int64, len(lines))
	codes := newOfferCodes(r.input.CouponCodes, r.all, grant)
	no := func(rule offerRule, code, format string, args ...interface{}) {
		codes.note(code, format, args...)
		result.why[rule.id] = fmt.Sprintf(format, args...)
	}
	remaining := r.gross

	result.Gifts = r.gifts(codes, choice, no)

	stoppedBy, stoppedVoucher := "", ""
	for _, rule := range r.rules {
		if rule.offerType == offerTypeGiftWithPurchase || rule.offerType == offerTypeBonusPoints {
			continue
		}
		code, voucher, open := codes.opens(rule, false)
		if !open {
			continue
		}
		if stoppedBy != "" && (voucher == "" || voucher != stoppedVoucher) {
			no(rule, code, "is not with the offer %s", stoppedBy)
			continue
		}
		if why := r.whyNot(rule, lines); why != "" {
			no(rule, code, "%s", why)
			continue
		}
		if by := choice.lost[rule.id]; by != "" {
			no(rule, code, "is not with the offer %s, which saves more", by)
			continue
		}
		rule.only = choice.lines[rule.id]

		discount, description := offerDiscountFor(rule, lines, r.gross)
		if discount <= 0 {
			no(rule, code, "%s", offerNothingWhy(rule, lines, r.gross))
			continue
		}
		if rule.maxDiscountAmount > 0 && discount > rule.maxDiscountAmount {
			discount = rule.maxDiscountAmount
		}
		// Never let the stack drive the bill below zero.
		if discount > remaining {
			discount = remaining
		}
		if discount <= 0 {
			no(rule, code, "has nothing left to take off this bill")
			continue
		}
		// 215.8: checked last - it is the only check that counts past bills.
		if !r.hasUses(rule) {
			no(rule, code, "has reached its limit")
			continue
		}
		shares := offerShares(rule, lines, RupeesToPaise(round2(discount)))
		r.keepFloor(rule, lines, shares) // 663.6
		discount = PaiseToRupees(sumPaise(shares))
		if discount <= 0 {
			no(rule, code, "has nothing left to take off this bill")
			continue
		}
		if !r.inBudget(rule, discount) { // 663.6
			no(rule, code, "has used up its budget")
			continue
		}

		result.Applied = append(result.Applied, AppliedOffer{
			OfferID: rule.id, Name: rule.name, OfferType: rule.offerType,
			Scope: rule.scope, ScopeValue: rule.scopeValue, CouponCode: code,
			Discount: discount, Description: description, Voucher: voucher, LinePaise: shares,
		})
		result.shares[rule.id] = shares
		remaining = round2(remaining - discount)
		for i, share := range shares {
			lineOff[i] += share
			lines[i].left -= share
		}
		codes.use(code)
		if !rule.stackable && stoppedBy == "" {
			stoppedBy, stoppedVoucher = rule.name, voucher
		}
	}
	codes.finish(result)

	total := 0.0
	for _, a := range result.Applied {
		total += a.Discount
	}
	result.TotalDiscount = round2(total)
	result.NetAmount = round2(r.gross - result.TotalDiscount)
	for i, p := range lineOff {
		result.LineDiscounts[i] = PaiseToRupees(p)
	}
	return result
}

// offerShares splits an offer's discount across the lines it applies to by
// what is left of their value. On Item Price Slabs each line gives its own
// slab's discount (663.1), so the shares can add up to less.
func offerShares(rule offerRule, lines []OfferCartLine, discount int64) []int64 {
	if rule.offerType == offerTypeItemSlabs {
		weights := offerItemSlabWeights(rule, lines)
		if most := sumPaise(weights); discount > most {
			discount = most
		}
		return allocatePaise(discount, weights)
	}
	weights := make([]int64, len(lines))
	var inScope int64
	for i, l := range lines {
		if offerAppliesToLine(rule, l) {
			weights[i] = l.left
			inScope += l.left
		}
	}
	if inScope < discount {
		if rule.only != nil {
			discount = inScope // 663.5: the other lines have another offer of its group
		} else {
			// Stacked offers have already used up its own lines; the bill
			// still has the value (remaining capped it), so share it there.
			for i, l := range lines {
				weights[i] = l.left
			}
		}
	}
	return allocatePaise(discount, weights)
}

// offerAppliesToLine is the set of lines an applied offer's discount is
// shared across: the whole bill when it is bill-wide (or scoped to nothing),
// otherwise the lines in its scope - the same reading offerScopedAmount uses
// to size the discount in the first place.
func offerAppliesToLine(rule offerRule, line OfferCartLine) bool {
	switch rule.offerType {
	case offerTypeBuyAGetB: // 215.7: the discount is on the get items
		return !offerExcluded(rule, line) && offerSetHas(rule.getSet, line)
	case offerTypeCombo:
		return offerComboIndex(rule, line) >= 0
	}
	return offerInScope(rule, line)
}

// offerInScope is a line inside a rule's scope: every line of a whole-bill
// rule, else the lines its scope matches - never an excluded line (215.8).
func offerInScope(rule offerRule, line OfferCartLine) bool {
	if offerExcluded(rule, line) || (rule.only != nil && !rule.only[line.pos]) {
		return false
	}
	return offerWholeBill(rule) || offerLineMatches(rule, line)
}

// offerDiscountFor computes one rule's rupee discount against the cart, and a
// short human description of how it was arrived at (shown on the POS screen
// and stored on the cart for the receipt/audit trail).
func offerDiscountFor(rule offerRule, lines []OfferCartLine, gross float64) (float64, string) {
	switch rule.offerType {
	case offerTypePercentage:
		if rule.discountPct <= 0 {
			return 0, ""
		}
		return offerPctBase(rule, lines, gross) * rule.discountPct / 100, fmt.Sprintf("%.4g%% off %s", rule.discountPct, offerScopeLabel(rule))

	case offerTypeFlat:
		if rule.discountAmount <= 0 {
			return 0, ""
		}
		// A flat offer can't take off more than the scope it applies to is worth.
		base := offerScopedAmount(rule, lines, gross)
		if base <= 0 {
			return 0, ""
		}
		d := rule.discountAmount
		if d > base {
			d = base
		}
		return d, fmt.Sprintf("flat %.2f off %s", rule.discountAmount, offerScopeLabel(rule))

	case offerTypeBuyXGetY:
		if rule.buyQty <= 0 || rule.getQty <= 0 {
			return 0, ""
		}
		return offerBuyXGetYDiscount(rule, lines)

	case offerTypeBundlePrice:
		if rule.bundleQty <= 0 || rule.bundlePrice <= 0 {
			return 0, ""
		}
		return offerBundleDiscount(rule, lines)

	// 215.7 (pos_offer_types.go)
	case offerTypeBuyAGetB:
		if rule.buyQty <= 0 || rule.getQty <= 0 || len(rule.getSet) == 0 {
			return 0, ""
		}
		return offerBuyAGetBDiscount(rule, lines)
	case offerTypeSpendSlabs, offerTypeQtySlabs:
		return offerSlabDiscount(rule, lines, gross)
	case offerTypeItemSlabs: // 663.1 (pos_offer_item_slabs.go)
		return offerItemSlabDiscount(rule, lines)
	case offerTypeFixedPrice:
		return offerFixedPriceDiscount(rule, lines)
	case offerTypeCombo:
		return offerComboDiscount(rule, lines)
	}
	return 0, ""
}

// offerBuyXGetYDiscount gives the cheapest qualifying units away free, once
// per completed buy+get group. Cheapest-free is the industry-standard reading
// of "buy 2 get 1" and is also the customer-safe one (never over-discounts).
func offerBuyXGetYDiscount(rule offerRule, lines []OfferCartLine) (float64, string) {
	prices := offerQualifyingUnitPrices(rule, lines)
	group := rule.buyQty + rule.getQty
	if len(prices) < group {
		return 0, ""
	}
	sort.Float64s(prices) // cheapest first
	groups := len(prices) / group
	freeUnits := groups * rule.getQty
	pct := offerGetPct(rule) // 215.7: free, or the get units at a % off
	discount := 0.0
	for i := 0; i < freeUnits && i < len(prices); i++ {
		discount += prices[i] * pct / 100
	}
	if discount <= 0 {
		return 0, ""
	}
	if pct < 100 {
		return discount, fmt.Sprintf("buy %d get %d at %.4g%% off on %s (%d unit(s))", rule.buyQty, rule.getQty, pct, offerScopeLabel(rule), freeUnits)
	}
	return discount, fmt.Sprintf("buy %d get %d free on %s (%d free unit(s))", rule.buyQty, rule.getQty, offerScopeLabel(rule), freeUnits)
}

// offerBundleDiscount prices each complete group of bundleQty qualifying units
// at bundlePrice, discounting the difference. Units beyond a complete bundle
// stay at their normal price.
func offerBundleDiscount(rule offerRule, lines []OfferCartLine) (float64, string) {
	prices := offerQualifyingUnitPrices(rule, lines)
	if len(prices) < rule.bundleQty {
		return 0, ""
	}
	// Bundle the most expensive units first - that's what a customer expects
	// from "any 3 for 999", and it's the only reading where adding an item
	// can't make the bill go up.
	sort.Sort(sort.Reverse(sort.Float64Slice(prices)))
	bundles := len(prices) / rule.bundleQty
	discount := 0.0
	for b := 0; b < bundles; b++ {
		normal := 0.0
		for i := b * rule.bundleQty; i < (b+1)*rule.bundleQty; i++ {
			normal += prices[i]
		}
		if normal > rule.bundlePrice {
			discount += normal - rule.bundlePrice
		}
	}
	if discount <= 0 {
		return 0, ""
	}
	return discount, fmt.Sprintf("%d for %.2f on %s (%d bundle(s))", rule.bundleQty, rule.bundlePrice, offerScopeLabel(rule), bundles)
}

// offerQualifyingUnitPrices expands the lines a rule applies to into one entry
// per unit, so qty-based offers can reason about individual units.
func offerQualifyingUnitPrices(rule offerRule, lines []OfferCartLine) []float64 {
	var out []float64
	for _, l := range lines {
		if !offerLineMatches(rule, l) {
			continue
		}
		for i := 0; i < l.Qty; i++ {
			out = append(out, l.SalePrice)
		}
	}
	return out
}

// offerScopedAmount is the rupee value of the part of the cart a rule applies
// to - the whole bill for a Bill-scoped offer, otherwise just its lines.
func offerScopedAmount(rule offerRule, lines []OfferCartLine, gross float64) float64 {
	if offerWholeBill(rule) && len(rule.excludeSet) == 0 && rule.only == nil {
		return gross
	}
	sum := 0.0
	for _, l := range lines {
		if offerInScope(rule, l) {
			sum += l.SalePrice * float64(l.Qty)
		}
	}
	return sum
}

func offerQualifyingQty(rule offerRule, lines []OfferCartLine) int {
	total := 0
	for _, l := range lines {
		if offerInScope(rule, l) {
			total += l.Qty
		}
	}
	return total
}

// offerLineMatches decides whether one cart line falls inside a rule's scope.
// Category matching resolves the line's SKU to its Item category once per
// evaluation via the cache the caller primes (offerCategoryOf), so a
// category-scoped offer doesn't issue a query per line.
func offerLineMatches(rule offerRule, line OfferCartLine) bool {
	if offerExcluded(rule, line) { // 215.8
		return false
	}
	if rule.tryout && line.sample {
		return true
	}
	switch rule.scope {
	case offerScopeBill:
		return true
	case offerScopeDesignList: // 215.7: resolved by resolveOfferCodeLists
		return offerSetHas(rule.skuSet, line)
	case offerScopeItem:
		return strings.EqualFold(strings.TrimSpace(rule.scopeValue), strings.TrimSpace(line.Sku))
	case offerScopeCategory:
		return strings.EqualFold(strings.TrimSpace(rule.scopeValue), strings.TrimSpace(line.category))
	case offerScopeProductGroup, offerScopeSKUList:
		return rule.skuSet[strings.ToUpper(strings.TrimSpace(line.Sku))]
	}
	return false
}

func offerScopeLabel(rule offerRule) string {
	switch rule.scope {
	case offerScopeItem:
		return "item " + rule.scopeValue
	case offerScopeCategory:
		return "category " + rule.scopeValue
	case offerScopeProductGroup:
		if rule.scopeName != "" {
			return "product group " + rule.scopeName
		}
		return "product group " + rule.scopeValue
	case offerScopeSKUList:
		return fmt.Sprintf("%d selected SKU(s)", len(rule.skuSet))
	case offerScopeDesignList:
		return fmt.Sprintf("%d listed design(s)", len(splitSKUList(rule.scopeValue)))
	}
	return "the bill"
}

// splitSKUList reads a SKU List offer's scope_value: SKUs separated by
// commas, semicolons or new lines, blanks ignored.
func splitSKUList(v string) []string {
	var out []string
	for _, f := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ';' || r == '\n' || r == '\r' }) {
		if f = strings.TrimSpace(f); f != "" {
			out = append(out, f)
		}
	}
	return out
}

// resolveOfferSKUSets fills skuSet for every Product Group / SKU List rule.
// A group's members are Item document ids, while a till line carries the SKU
// code, so both are put in the set (one query maps ids to codes). A group
// that no longer resolves (deleted, inactive) leaves an empty set: the offer
// then matches nothing, which is the safe failure - it is logged, never
// widened to the whole bill.
func resolveOfferSKUSets(tenantID string, rules []offerRule) {
	for i := range rules {
		var members []string
		switch rules[i].scope {
		case offerScopeSKUList:
			members = splitSKUList(rules[i].scopeValue)
		case offerScopeProductGroup:
			var ids []string
			resolved, err := ResolvePIMProductGroup(tenantID, strings.TrimSpace(rules[i].scopeValue))
			if err != nil {
				LogSystemError(tenantID, "", "WARN", "EvaluatePOSOffers", fmt.Sprintf("offer %s: product group %q did not resolve, offer skipped: %v", rules[i].name, rules[i].scopeValue, err), "")
			} else {
				rules[i].scopeName = resolved.Name
				for _, m := range resolved.Members {
					ids = append(ids, m.ItemCode)
				}
			}
			members = append(members, ids...)
			members = append(members, itemCodesForIDs(tenantID, ids)...)
		default:
			continue
		}
		set := map[string]bool{}
		for _, m := range members {
			set[strings.ToUpper(strings.TrimSpace(m))] = true
		}
		rules[i].skuSet = set
	}
}

// itemCodesForIDs maps Item document ids to their SKU codes in one query.
func itemCodesForIDs(tenantID string, ids []string) []string {
	if len(ids) == 0 {
		return nil
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil
	}
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT COALESCE(data->>'code', '') FROM %s.documents WHERE doctype = 'Item' AND id = ANY($1) AND deleted_at IS NULL`, schema), pq.Array(ids))
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var code string
		if rows.Scan(&code) == nil && code != "" {
			out = append(out, code)
		}
	}
	if err := rows.Err(); err != nil {
		log.Printf("itemCodesForIDs: rows: %v", err)
	}
	return out
}

// offerIsLive checks an offer's validity window against today's date. Blank
// bounds mean open-ended in that direction.
func offerIsLive(rule offerRule, today string) bool {
	if rule.validFrom != "" && today < rule.validFrom {
		return false
	}
	if rule.validTo != "" && today > rule.validTo {
		return false
	}
	return true
}

func normalizedCoupons(codes []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, c := range codes {
		c = strings.ToUpper(strings.TrimSpace(c))
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	return out
}

func offersUseCategoryScope(rules []offerRule) bool {
	for _, r := range rules {
		if r.scope == offerScopeCategory {
			return true
		}
	}
	return false
}

// resolveLineCategories fills in each line's Item category in one query for
// the whole cart, rather than a lookup per line. Mutates lines in place, so
// callers must pass the slice the evaluator actually reads.
//
// A SKU with no Item row (or no category set) simply keeps an empty category
// and matches no category-scoped offer - an unknown item must never silently
// pick up someone else's discount.
func resolveLineCategories(tenantID string, lines []OfferCartLine) error {
	if len(lines) == 0 {
		return nil
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	skus := make([]string, 0, len(lines))
	seen := map[string]bool{}
	for _, l := range lines {
		if l.Sku != "" && !seen[l.Sku] {
			seen[l.Sku] = true
			skus = append(skus, l.Sku)
		}
	}
	if len(skus) == 0 {
		return nil
	}

	// Placeholder list rather than a pq.Array - lib/pq is only an indirect
	// dependency here (it's the driver), and the repo's lightweight-first rule
	// says don't promote it to a direct one for something a few lines of
	// plain SQL building already covers. Values stay parameterised.
	placeholders := make([]string, len(skus))
	args := make([]interface{}, len(skus))
	for i, sku := range skus {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = sku
	}
	rows, err := db.DB.Query(fmt.Sprintf(
		`SELECT COALESCE(data->>'code', ''), COALESCE(data->>'category', '')
		 FROM %s.documents WHERE doctype = 'Item' AND data->>'code' IN (%s)`,
		schema, strings.Join(placeholders, ",")), args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	byCode := map[string]string{}
	for rows.Next() {
		var code, category string
		if err := rows.Scan(&code, &category); err != nil {
			return err
		}
		byCode[code] = category
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range lines {
		lines[i].category = byCode[lines[i].Sku]
	}
	return nil
}

// loadActiveOffers reads every Active Offer document for the tenant. Read on
// each evaluation rather than cached in-process, for the same reason the
// settings registry reads per use: an offer edited in the ERP must apply to
// the very next sale, with no restart and nothing to invalidate.
func loadActiveOffers(tenantID string) ([]offerRule, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := db.DB.Query(fmt.Sprintf(
		`SELECT id, data FROM %s.documents WHERE doctype = 'Offer' AND status = 'Active' AND deleted_at IS NULL`, schema))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []offerRule
	for rows.Next() {
		var id, dataStr string
		if err := rows.Scan(&id, &dataStr); err != nil {
			return nil, err
		}
		var d map[string]interface{}
		if err := json.Unmarshal([]byte(dataStr), &d); err != nil {
			continue // a malformed offer row must never break checkout
		}
		out = append(out, offerRuleFrom(id, d))
	}
	return out, rows.Err()
}

// offerRuleFrom reads an Offer document into the form the evaluator uses.
func offerRuleFrom(id string, d map[string]interface{}) offerRule {
	r := offerRule{
		id:                id,
		name:              strField(d, "name"),
		offerType:         strField(d, "offer_type"),
		scope:             strField(d, "scope"),
		scopeValue:        strField(d, "scope_value"),
		discountPct:       numFromInterface(d["discount_pct"]),
		discountAmount:    numFromInterface(d["discount_amount"]),
		buyQty:            int(numFromInterface(d["buy_qty"])),
		getQty:            int(numFromInterface(d["get_qty"])),
		bundleQty:         int(numFromInterface(d["bundle_qty"])),
		bundlePrice:       numFromInterface(d["bundle_price"]),
		minBillAmount:     numFromInterface(d["min_bill_amount"]),
		minQty:            int(numFromInterface(d["min_qty"])),
		maxDiscountAmount: numFromInterface(d["max_discount_amount"]),
		couponCode:        strings.ToUpper(strings.TrimSpace(strField(d, "coupon_code"))),
		customerTier:      strings.TrimSpace(strField(d, "customer_tier")),
		validFrom:         strField(d, "valid_from"),
		validTo:           strField(d, "valid_to"),
		priority:          numFromInterface(d["priority"]),
		stackable:         !strings.EqualFold(strings.TrimSpace(strField(d, "stackable")), "No"),
		giftItem:          strings.TrimSpace(strField(d, "gift_item")),
		giftQty:           int(numFromInterface(d["gift_qty"])),
		bonusBasis:        strings.TrimSpace(strField(d, "bonus_basis")),
		bonusPoints:       int(numFromInterface(d["bonus_points"])),
		bonusStep:         numFromInterface(d["bonus_spend_step"]),
		stores:            strings.TrimSpace(strField(d, "stores")),
		customerTag:       strings.TrimSpace(strField(d, "customer_tag")),
	}
	parseOfferRuleExtras(&r, d) // 215.7/215.8
	return r
}

// gifts (Stage 72.7) works out the Gift With Purchase offers a
// cart qualifies for. Same eligibility as a discount offer - validity dates,
// customer tier, coupon, minimum bill, minimum quantity and scope - judged on
// the PAID lines only, so a gift already on the bill never qualifies itself.
// Independent of discount stacking: a gift does not use up a discount slot.
func (r *offerRun) gifts(codes *offerCodes, choice offerChoice, no func(rule offerRule, code, format string, args ...interface{})) []EligibleGift {
	paid := make([]OfferCartLine, 0, len(r.input.Lines))
	for _, l := range r.input.Lines {
		if l.SalePrice > 0 {
			paid = append(paid, l)
		}
	}
	var gifts []EligibleGift
	for _, rule := range r.rules {
		if rule.offerType != offerTypeGiftWithPurchase || (rule.giftItem == "" && rule.getSet == nil) {
			continue
		}
		code, voucher, open := codes.opens(rule, true)
		if !open {
			continue
		}
		if why := r.whyNot(rule, paid); why != "" {
			no(rule, code, "%s", why)
			continue
		}
		if by := choice.lost[rule.id]; by != "" { // 663.5
			no(rule, code, "is not with the offer %s, which saves more", by)
			continue
		}
		qualifying := offerQualifyingQty(rule, paid)
		if qualifying <= 0 {
			no(rule, code, "is for other items - none on this bill")
			continue
		}
		per := rule.giftQty
		if per <= 0 {
			per = 1
		}
		qty := per
		if rule.buyQty > 0 {
			qty = per * (qualifying / rule.buyQty)
		}
		if qty <= 0 {
			no(rule, code, "needs at least %d items - %d more", rule.buyQty, rule.buyQty-qualifying)
			continue
		}
		if !r.hasUses(rule) { // 663.6
			no(rule, code, "has reached its limit")
			continue
		}
		g := r.giftChoice(rule, qty) // 663.8
		g.Voucher = voucher
		gifts = append(gifts, g)
		codes.use(code)
	}
	return gifts
}

// giftOf is a gift item as the till shows it, with the price it sells at.
type giftOf struct {
	code, name string
	price      float64
}

func (r *offerRun) giftItem(sku string) giftOf {
	g, known := r.giftItems[sku]
	if !known {
		g = giftOf{code: sku, name: sku}
		if item, err := ResolveItemBySKU(r.tenantID, sku); err == nil && item != nil {
			if code := strings.TrimSpace(pimString(item.Data["code"])); code != "" {
				g.code = code
			}
			g.name = itemLabel(item.Data, g.code)
			g.price, _ = parityNumber(item.Data["sale_price"])
		}
		r.giftItems[sku] = g
	}
	return g
}
