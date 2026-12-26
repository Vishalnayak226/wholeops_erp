package engines

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"wholeops_erp/db"
)

// offerFixture seeds offers for one test in the first client and removes them,
// with whatever else carries the prefix, when it ends.
type offerFixture struct {
	t      *testing.T
	schema string
	p      string
}

func newOfferFixture(t *testing.T, prefix string) *offerFixture {
	t.Helper()
	db.InitDB(testConnStr())
	schema, err := db.GetTenantSchema("default")
	if err != nil {
		t.Fatalf("schema: %v", err)
	}
	f := &offerFixture{t: t, schema: schema, p: prefix}
	f.clear()
	t.Cleanup(f.clear)
	return f
}

func (f *offerFixture) clear() {
	db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.documents WHERE id LIKE $1`, f.schema), f.p+"%")
}

func (f *offerFixture) add(id, doctype, status string, data map[string]interface{}) {
	f.t.Helper()
	raw, _ := json.Marshal(data)
	if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, $4, 'system')`, f.schema),
		f.p+id, doctype, string(raw), status); err != nil {
		f.t.Fatalf("seed %s: %v", id, err)
	}
}

// offers replaces the fixture's offers. Each is named by its key, in order.
func (f *offerFixture) offers(list ...map[string]interface{}) {
	f.t.Helper()
	db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.documents WHERE id LIKE $1 AND doctype = 'Offer'`, f.schema), f.p+"%")
	for i, o := range list {
		o["name"] = fmt.Sprintf("O%d", i+1)
		o["priority"] = i + 1
		if o["scope"] == nil {
			o["scope"] = offerScopeBill
		}
		f.add(fmt.Sprintf("O%d", i+1), "Offer", "Active", o)
	}
}

func (f *offerFixture) price(in OfferEvaluationInput) *OfferEvaluation {
	f.t.Helper()
	in.Lines = append([]OfferCartLine(nil), in.Lines...)
	e, err := EvaluatePOSOffers("default", in)
	if err != nil {
		f.t.Fatalf("evaluate: %v", err)
	}
	return e
}

// TestOfferCombining (663.5): offers side by side, on what is left, and in a
// group where the customer gets the best one of each item.
func TestOfferCombining(t *testing.T) {
	f := newOfferFixture(t, "T663CMB-")
	pct := func(v float64, more ...string) map[string]interface{} {
		o := map[string]interface{}{"offer_type": offerTypePercentage, "discount_pct": v}
		for i := 0; i+1 < len(more); i += 2 {
			o[more[i]] = more[i+1]
		}
		return o
	}
	one := []OfferCartLine{{Sku: "A", Qty: 1, SalePrice: 1000}}
	two := []OfferCartLine{{Sku: "A", Qty: 1, SalePrice: 1000}, {Sku: "B", Qty: 2, SalePrice: 500}}
	f.add("MUG", "Item", "Active", map[string]interface{}{"code": f.p + "MUG", "name": "Mug", "sale_price": 300})
	gift := map[string]interface{}{"offer_type": offerTypeGiftWithPurchase, "gift_item": f.p + "MUG", "gift_qty": 1, "offer_group": "G"}

	for _, c := range []struct {
		name   string
		offers []map[string]interface{}
		lines  []OfferCartLine
		codes  []string
		off    float64
		shares []float64
		used   string // the offers applied, and the gifts
	}{
		{"both on the full price", []map[string]interface{}{pct(10), pct(15)}, one, nil, 250, nil, "O1 O2"},
		{"the second on what is left", []map[string]interface{}{pct(10), pct(15, "discount_on", offerOnWhatIsLeft)}, one, nil, 235, nil, "O1 O2"},
		{"one of a group: the best", []map[string]interface{}{pct(10, "offer_group", "G"), pct(15, "offer_group", "g ")}, one, nil, 150, nil, "O2"},
		{"two groups go together", []map[string]interface{}{pct(10, "offer_group", "G"), pct(15, "offer_group", "H")}, one, nil, 250, nil, "O1 O2"},
		{"the best for each item", []map[string]interface{}{pct(10, "offer_group", "G"), pct(20, "offer_group", "G", "scope", offerScopeItem, "scope_value", "B")}, two, nil, 300, []float64{100, 200}, "O1 O2"},
		{"a flat amount against a %", []map[string]interface{}{pct(10, "offer_group", "G"), {"offer_type": offerTypeFlat, "discount_amount": 350, "offer_group": "G"}}, two, nil, 350, []float64{175, 175}, "O2"},
		{"other items of the group keep their offer", []map[string]interface{}{
			{"offer_type": offerTypeFlat, "discount_amount": 300, "offer_group": "G", "scope": offerScopeItem, "scope_value": "A"},
			pct(10, "offer_group", "G")}, two, nil, 400, []float64{300, 100}, "O1 O2"},
		{"same worth: the first by priority", []map[string]interface{}{pct(10, "offer_group", "G"), pct(10, "offer_group", "G")}, one, nil, 100, nil, "O1"},
		{"a gift worth more than the %", []map[string]interface{}{pct(10, "offer_group", "G"), gift}, one, nil, 0, nil, "O2"},
		{"a % worth more than the gift", []map[string]interface{}{pct(40, "offer_group", "G"), gift}, one, nil, 400, nil, "O1"},
		{"slabs on what is left", []map[string]interface{}{pct(10), {"offer_type": offerTypeItemSlabs, "slabs": "0-500=5%; 500-1000=10%; 1000+=15%", "discount_on": offerOnWhatIsLeft}},
			[]OfferCartLine{{Sku: "D", Qty: 1, SalePrice: 1200}}, nil, 282, nil, "O1 O2"}, // 120, then 15% of 1080
		{"an offer that ends the list still ends it", []map[string]interface{}{pct(10, "offer_group", "G", "stackable", "No"), pct(5, "offer_group", "G"), pct(3)}, one, nil, 100, nil, "O1"},
		{"a typed code that loses to its group", []map[string]interface{}{pct(15, "offer_group", "G"), pct(10, "offer_group", "G", "coupon_code", "TENOFF")}, one, []string{"TENOFF"}, 150, nil, "O1"},
	} {
		f.offers(c.offers...)
		e := f.price(OfferEvaluationInput{Lines: c.lines, CouponCodes: c.codes})
		var used []string
		for _, a := range e.Applied {
			used = append(used, a.Name)
		}
		for _, g := range e.Gifts {
			used = append(used, g.Name)
		}
		if e.TotalDiscount != c.off || strings.Join(used, " ") != c.used {
			t.Errorf("%s: %.2f off with %v, want %.2f with %s", c.name, e.TotalDiscount, used, c.off, c.used)
		}
		sum := 0.0
		for i, s := range e.LineDiscounts {
			sum += s
			if c.shares != nil && s != c.shares[i] {
				t.Errorf("%s: item %d gets %.2f, want %.2f", c.name, i+1, s, c.shares[i])
			}
		}
		if round2(sum) != e.TotalDiscount {
			t.Errorf("%s: the items add up to %.2f, the bill to %.2f", c.name, sum, e.TotalDiscount)
		}
		for i := range c.offers {
			id := fmt.Sprintf("%sO%d", f.p, i+1)
			if in := strings.Contains(c.used, fmt.Sprintf("O%d", i+1)); in == (e.why[id] != "") {
				t.Errorf("%s: O%d applied %v, reason %q", c.name, i+1, in, e.why[id])
			}
		}
		if c.codes != nil && !strings.Contains(e.CouponMessages["TENOFF"], "is not with the offer O1") {
			t.Errorf("%s: the till says %q", c.name, e.CouponMessages["TENOFF"])
		}
	}
}

// TestOfferBRDExamples (663.5) is the owner's own acceptance examples: a flat
// % off every bill turned into a coupon (U07), the cheapest of three free in
// any scan order (U09) and an amount shared over the items that take it (U10).
func TestOfferBRDExamples(t *testing.T) {
	f := newOfferFixture(t, "T663BRD-")
	at := func(sku string, price float64) OfferCartLine {
		return OfferCartLine{Sku: sku, Qty: 1, SalePrice: price}
	}

	bill := []OfferCartLine{at("A", 1200), at("B", 800)}
	ten := map[string]interface{}{"offer_type": offerTypePercentage, "discount_pct": 10}
	f.offers(ten)
	if e := f.price(OfferEvaluationInput{Lines: bill}); e.TotalDiscount != 200 {
		t.Errorf("10%% off every bill, on 2000: %.2f", e.TotalDiscount)
	}
	ten["coupon_code"] = "TEN"
	f.offers(ten)
	for code, want := range map[string]float64{"": 0, "NOPE": 0, "TEN": 200, "TEN TEN": 200} {
		if e := f.price(OfferEvaluationInput{Lines: bill, CouponCodes: strings.Fields(code)}); e.TotalDiscount != want {
			t.Errorf("the same offer behind a code, with %q: %.2f, want %.2f", code, e.TotalDiscount, want)
		}
	}

	f.offers(map[string]interface{}{"offer_type": offerTypeBuyXGetY, "buy_qty": 2, "get_qty": 1})
	for _, order := range [][]OfferCartLine{{at("A", 800), at("B", 600), at("C", 400)}, {at("C", 400), at("A", 800), at("B", 600)}, {at("B", 600), at("C", 400), at("A", 800)}} {
		if e := f.price(OfferEvaluationInput{Lines: order}); e.TotalDiscount != 400 {
			t.Errorf("the cheapest of three is free, scanned from %s: %.2f", order[0].Sku, e.TotalDiscount)
		}
	}

	f.offers(map[string]interface{}{"offer_type": offerTypeFlat, "discount_amount": 150, "exclude_list": "C"})
	if e := f.price(OfferEvaluationInput{Lines: []OfferCartLine{at("A", 600), at("B", 400), at("C", 300)}}); fmt.Sprint(e.LineDiscounts) != "[90 60 0]" {
		t.Errorf("150 over 600 and 400, not the excluded item: %v", e.LineDiscounts)
	}
}
