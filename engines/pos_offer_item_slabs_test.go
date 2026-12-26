package engines

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"wholeops_erp/db"
)

const testItemSlabs = "0-500=5%; 500-1000=10%; 1000+=15%"

// 663.1, the BRD's Campaign 1 (section 8): each piece is judged by its own
// selling price, an edge belongs to the lower slab, and the rate is on the
// whole piece.
func TestItemPriceSlabsPure(t *testing.T) {
	rule := func(slabs string, more ...func(*offerRule)) offerRule {
		t.Helper()
		got, err := parseOfferItemSlabs(slabs)
		if err != nil {
			t.Fatalf("parse %q: %v", slabs, err)
		}
		r := offerRule{offerType: offerTypeItemSlabs, scope: offerScopeBill, itemSlabs: got}
		for _, f := range more {
			f(&r)
		}
		return r
	}
	off := func(r offerRule, price float64, qty int) float64 {
		d, _ := offerItemSlabDiscount(r, []OfferCartLine{{Sku: "A", Qty: qty, SalePrice: price}})
		return d
	}
	std := rule(testItemSlabs)
	for _, c := range []struct {
		price float64
		qty   int
		want  float64
	}{
		{500, 1, 25}, {750, 1, 75}, {1000, 1, 100}, {1200, 1, 180},
		{500.01, 1, 50}, {1000.01, 1, 150}, {0, 1, 0}, {1, 1, 0.05},
		{300, 2, 30}, // two of 300 are 5% each, never 10% of 600
		{499.99, 3, 75},
	} {
		if got := off(std, c.price, c.qty); got != c.want {
			t.Errorf("%d x %.2f: %.2f off, want %.2f", c.qty, c.price, got, c.want)
		}
	}
	if d, how := offerItemSlabDiscount(std, []OfferCartLine{{Sku: "A", Qty: 1, SalePrice: 500}, {Sku: "B", Qty: 1, SalePrice: 750}, {Sku: "C", Qty: 1, SalePrice: 1000}, {Sku: "D", Qty: 1, SalePrice: 1200}}); d != 380 || how != "5% on 1, 10% on 2, 15% on 1" {
		t.Errorf("the BRD bill: %.2f (%s), want 380", d, how)
	}
	line := rule(testItemSlabs, func(r *offerRule) { r.slabWholeLine = true })
	if got := off(line, 300, 2); got != 60 {
		t.Errorf("whole line: 600 is in the 10%% slab: %.2f", got)
	}
	mixed := rule("0-500 = 20; 500 - 1,000 = @499\n1000+=15% max 200")
	for _, c := range []struct{ price, want float64 }{{400, 20}, {15, 15}, {900, 401}, {1200, 180}, {5000, 200}} {
		if got := off(mixed, c.price, 1); got != c.want {
			t.Errorf("mixed slabs at %.0f: %.2f off, want %.2f", c.price, got, c.want)
		}
	}
	if got := off(rule("0-500=5%; 500-1000=10% (paused); 1000+=15%"), 750, 1); got != 0 {
		t.Errorf("a paused slab gives nothing, not the next one's rate: %.2f", got)
	}
	if got := off(rule("0-500=5%; 600+=10%"), 550, 1); got != 0 {
		t.Errorf("a price in no slab gets nothing: %.2f", got)
	}
	excluded := rule(testItemSlabs, func(r *offerRule) { r.excludeSet = map[string]bool{"B": true} })
	if shares, _ := offerItemSlabShares(excluded, []OfferCartLine{{Sku: "A", Qty: 1, SalePrice: 500}, {Sku: "B", Qty: 1, SalePrice: 500}}); !reflect.DeepEqual(shares, []int64{2500, 0}) {
		t.Errorf("an excluded item takes no share: %v", shares)
	}

	for _, c := range []struct{ slabs, basis, want string }{
		{testItemSlabs, "", ""},
		{"0-500=5%", offerSlabEachPiece, ""},
		{"", "", "needs slabs"},
		{"0-500=5%; 400-900=10%", "", "overlap"},
		{"500+=5%; 1000+=10%", "", "overlap"},
		{"0-500=5%; 0-500=10%", "", "overlap"},
		{"500-100=5%", "", "ends before"},
		{"0-500=0%", "", "above 0"},
		{"0-500=101%", "", "up to 100%"},
		{"0-500=@10%", "", "cannot be a %"},
		{"under 500 5%", "", "is not like"},
		{"0-500=@99", offerSlabWholeLine, "needs Slab by"},
		{testItemSlabs, "Per bill", "Slab by is"},
	} {
		if got := validateOfferItemSlabs(c.slabs, c.basis); (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("save check %q %q: %q, want %q", c.slabs, c.basis, got, c.want)
		}
	}
	if o := (AppliedOffer{OfferType: offerTypeItemSlabs, Scope: offerScopeBill}); discountOfferType(o) != DiscountOfferItem {
		t.Errorf("slabs over the whole shop still count as an item offer: %s", discountOfferType(o))
	}
}

// 663.1 on a real client: the offer applies by itself, each line keeps its
// own slab's discount, a flat bill offer stacks on what is left, and pausing
// the offer ends it.
func TestItemPriceSlabsTenant(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID, schemaName := uniqueLifecycleTenant(t)
	defer dropLifecycleTenant(tenantID, schemaName)
	if _, err := ProvisionTenantSchema(tenantID, schemaName, "0.1.0-test"); err != nil {
		t.Fatalf("ProvisionTenantSchema: %v", err)
	}
	var types, basis string
	_ = db.DB.QueryRow(`SELECT options FROM ` + schemaName + `.doctype_fields WHERE doctype_name = 'Offer' AND fieldname = 'offer_type'`).Scan(&types)
	_ = db.DB.QueryRow(`SELECT options FROM ` + schemaName + `.doctype_fields WHERE doctype_name = 'Offer' AND fieldname = 'slab_basis'`).Scan(&basis)
	if !strings.Contains(types, offerTypeItemSlabs) || basis != offerSlabEachPiece+","+offerSlabWholeLine {
		t.Fatalf("a new client's Offer form: types %q, slab by %q", types, basis)
	}
	put := func(id, status string, data map[string]interface{}) {
		t.Helper()
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1, 'Offer', $2, $3, 'system')
			ON CONFLICT (id) DO UPDATE SET data = EXCLUDED.data, status = EXCLUDED.status`, schemaName), id, string(raw), status); err != nil {
			t.Fatalf("offer %s: %v", id, err)
		}
	}
	lines := func() []OfferCartLine {
		return []OfferCartLine{{Sku: "A", Qty: 1, SalePrice: 500}, {Sku: "B", Qty: 1, SalePrice: 750}, {Sku: "C", Qty: 1, SalePrice: 1000}, {Sku: "D", Qty: 1, SalePrice: 1200}}
	}
	eval := func() *OfferEvaluation {
		t.Helper()
		e, err := EvaluatePOSOffers(tenantID, OfferEvaluationInput{Lines: lines()})
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	slab := func(more map[string]interface{}) map[string]interface{} {
		d := map[string]interface{}{"name": "By price", "offer_type": offerTypeItemSlabs, "scope": "Bill", "slabs": testItemSlabs, "stackable": "No", "priority": 1}
		for k, v := range more {
			d[k] = v
		}
		return d
	}
	put("T663-SLAB", "Active", slab(nil))
	if e := eval(); e.TotalDiscount != 380 || e.NetAmount != 3070 || !reflect.DeepEqual(e.LineDiscounts, []float64{25, 75, 100, 180}) {
		t.Fatalf("the BRD bill: %.2f off, net %.2f, lines %v", e.TotalDiscount, e.NetAmount, e.LineDiscounts)
	}
	// The offer's own cap is shared by what each line earned.
	put("T663-SLAB", "Active", slab(map[string]interface{}{"max_discount_amount": 190}))
	if e := eval(); e.TotalDiscount != 190 || !reflect.DeepEqual(e.LineDiscounts, []float64{12.5, 37.5, 50, 90}) {
		t.Fatalf("capped at 190: %.2f, lines %v", e.TotalDiscount, e.LineDiscounts)
	}
	// Stacked with a flat amount off the bill.
	put("T663-SLAB", "Active", slab(map[string]interface{}{"stackable": "Yes"}))
	put("T663-FLAT", "Active", map[string]interface{}{"name": "Flat 100", "offer_type": "Flat Off", "scope": "Bill", "discount_amount": 100, "min_bill_amount": 3000, "stackable": "No", "priority": 2})
	if e := eval(); e.TotalDiscount != 480 || len(e.Applied) != 2 {
		t.Fatalf("slabs and a flat bill offer: %.2f from %d offers", e.TotalDiscount, len(e.Applied))
	}
	put("T663-SLAB", "Inactive", slab(nil))
	if e := eval(); e.TotalDiscount != 100 {
		t.Fatalf("an offer that is off gives nothing: %.2f", e.TotalDiscount)
	}
	if err := ValidateDocument(tenantID, "Offer", slab(map[string]interface{}{"code": "T663-BAD", "status": "Active", "slabs": "0-500=5%; 400+=10%"})); err == nil || !strings.Contains(err.Error(), "overlap") {
		t.Fatalf("overlapping slabs are refused at save: %v", err)
	}
	if err := ValidateDocument(tenantID, "Offer", slab(map[string]interface{}{"code": "T663-OK", "status": "Active"})); err != nil {
		t.Fatalf("the BRD slabs save: %v", err)
	}
}
