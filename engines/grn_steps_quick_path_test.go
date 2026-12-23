// Checks 573.9: Post all is offered on a first purchase that matches its PO
// and whose item already has its MRP, and still not on one without an MRP or
// at a price the PO does not have. Reads no database.
package engines

import (
	"strings"
	"testing"
)

func TestPostAllOffersAFirstPurchaseThatMatches(t *testing.T) {
	f := func(x float64) *float64 { return &x }
	line := func(mut func(*GRNStepLineView)) *GRNStepView {
		l := GRNStepLineView{LineNo: 1, SKU: "D00211", POOpenQty: f(2), PORate: f(52), ReceivedQty: 2, InvoiceQty: 2, InvoicePrice: 52, GRNPrice: 52, NeedsMRP: true, CurrentMRP: 119}
		mut(&l)
		return &GRNStepView{Step: GRNStepReceived, Lines: []GRNStepLineView{l}}
	}
	for _, c := range []struct {
		name string
		mut  func(*GRNStepLineView)
		ok   bool
		says string
	}{
		{"a first purchase with its MRP", func(*GRNStepLineView) {}, true, ""},
		{"bought before at the same price", func(l *GRNStepLineView) { l.PrevPrice = f(52) }, true, ""},
		{"bought before at another price", func(l *GRNStepLineView) { l.PrevPrice = f(50) }, false, "differs from the last purchase"},
		{"a first purchase with no MRP yet", func(l *GRNStepLineView) { l.CurrentMRP = 0 }, false, "has no MRP yet"},
		{"a first purchase of an item that needs no MRP and has none", func(l *GRNStepLineView) { l.CurrentMRP, l.NeedsMRP = 0, false }, false, "first time and has no MRP"},
		{"a first purchase off the PO's price", func(l *GRNStepLineView) { l.InvoicePrice = 55 }, false, "not the PO price"},
	} {
		ok, why := grnQuickPathCheck(line(c.mut), 0.004)
		if ok != c.ok || (c.says != "" && !strings.Contains(strings.Join(why, "; "), c.says)) {
			t.Errorf("%s: quick path %v (%v), want %v saying %q", c.name, ok, why, c.ok, c.says)
		}
	}
}
