package engines

import (
	"math"
	"strings"
	"testing"
)

// 556.16: one list rate, read by a screen that sells with GST inside and by one
// that adds it on top, comes to the same money for the customer.

func TestRatesIncludeGSTIsReadTheSameEverywhere(t *testing.T) {
	f := newB2BFx(t)
	f.on()
	f.insert("ITEM-G", "Item", "Active", "system", map[string]interface{}{"code": "ITEM-G", "name": "Lamp", "sale_price": 1180.0, "mrp": 1500.0, "hsn_code": "9405", "gst_rate": 18.0, "tax_treatment": "Taxable"})
	f.insert("ITEM-NOHSN", "Item", "Active", "system", map[string]interface{}{"code": "ITEM-NOHSN", "name": "Unfinished", "sale_price": 10.0})
	list := func(code, says string) {
		f.insert("V-"+code, "PriceListVersion", "Approved", "system", map[string]interface{}{"code": "V-" + code, "price_list_code": code, "effective_from": "2026-01-01", "status": "Approved", "rates_include_gst": says,
			"items": []interface{}{map[string]interface{}{"sku": "ITEM-G", "price": 1000.0, "floor": 900.0}, map[string]interface{}{"sku": "ITEM-NOHSN", "price": 50.0}, map[string]interface{}{"sku": "ITEM-B1", "price": 200.0}}})
		f.insert("C-"+code, "Customer", "Active", "system", map[string]interface{}{"code": "C-" + code, "name": "Customer " + code, "status": "Active", "price_list_code": code})
	}
	list("YES", "Yes")
	list("NO", "No")
	list("BLANK", "")

	near := func(a, b float64) bool { return math.Abs(a-b) < 0.005 }
	for _, c := range []struct {
		list                                    string
		withGST, before, floorWith, floorBefore float64
		orderSays, invoiceSays                  string
	}{
		{"YES", 1000, 847.46, 900, 762.71, "", "less GST"},
		{"NO", 1180, 1000, 1062, 900, "plus GST", ""},
		{"BLANK", 1000, 1000, 900, 900, "", ""},
	} {
		// The till, the store app, Shopify and the marketplaces.
		if p, found, err := ResolvePriceForSKU(f.tenantID, c.list, "ITEM-G", "2026-06-01"); err != nil || !found || !near(p, c.withGST) {
			t.Errorf("%s: the till reads %v %v %v, want %v", c.list, p, found, err, c.withGST)
		}
		all, err := PriceListPrices(f.tenantID, c.list, "2026-06-01")
		if err != nil || !near(all["ITEM-G"], c.withGST) || !near(all["ITEM-B1"], 200) {
			t.Errorf("%s: a channel reads %v %v, want %v and 200 for the exempt item", c.list, all, err, c.withGST)
		}
		if p, _ := shopifyItemPrice(f.tenantID, c.list, map[string]interface{}{"mrp": 1500.0}, "ITEM-G"); !near(p, c.withGST) {
			t.Errorf("%s: Shopify sells at %v, want %v", c.list, p, c.withGST)
		}
		// An order and a quote; then the invoice page and Make and bill.
		for _, before := range []bool{false, true} {
			want, floor, says := c.withGST, c.floorWith, c.orderSays
			if before {
				want, floor, says = c.before, c.floorBefore, c.invoiceSays
			}
			got, err := ResolveCustomerLinePrice(f.tenantID, CustomerPriceQuery{CustomerID: "C-" + c.list, SKU: "ITEM-G", Qty: 1, AsOf: "2026-06-01", BeforeGST: before})
			if err != nil || !got.Found || !near(got.Rate, want) || !near(got.Floor, floor) {
				t.Errorf("%s before GST %v: %+v %v, want %v, floor %v", c.list, before, got, err, want, floor)
			}
			if says == "" && strings.Contains(got.Reason, "GST") || says != "" && !strings.Contains(got.Reason, says) {
				t.Errorf("%s before GST %v: the line says %q, want %q", c.list, before, got.Reason, says)
			}
		}
		if order := f.order("C-"+c.list, "Customer "+c.list, SalesOrderLineInput{SKU: "ITEM-G", Qty: 2}); !near(f.linePrice(order, 1), c.withGST) {
			t.Errorf("%s: the order line is %v, want %v", c.list, f.linePrice(order, 1), c.withGST)
		}
	}

	// A price that cannot be given its GST is never sold at without it.
	if all, _ := PriceListPrices(f.tenantID, "NO", "2026-06-01"); all["ITEM-NOHSN"] != 0 {
		t.Errorf("an item with no GST set up went out at %v", all["ITEM-NOHSN"])
	}
	if _, found, err := ResolvePriceForSKU(f.tenantID, "NO", "ITEM-NOHSN", "2026-06-01"); found || err == nil {
		t.Errorf("an item with no GST set up was priced: %v %v", found, err)
	}
	if p, found, err := ResolvePriceForSKU(f.tenantID, "BLANK", "ITEM-NOHSN", "2026-06-01"); err != nil || !found || p != 50 {
		t.Errorf("a list that does not say changed: %v %v %v", p, found, err)
	}

	// The invoice's floor is the list's, before GST.
	f.floorMode("reason")
	line := func(rate float64) map[string]interface{} {
		return map[string]interface{}{"customer_id": "C-YES", "invoice_date": "2026-06-01", "items": []interface{}{map[string]interface{}{"sku": "ITEM-G", "qty": 1.0, "rate": rate}}}
	}
	if err := enforceInvoiceFloor(f.tenantID, line(800)); err != nil {
		t.Errorf("800 before GST is above the 900 floor with GST: %v", err)
	}
	if err := enforceInvoiceFloor(f.tenantID, line(750)); err == nil {
		t.Error("750 before GST is below the 900 floor with GST, and passed")
	}
}

func TestMakeAndBillTakesTheGSTOutOfAnInclusiveList(t *testing.T) {
	w := makeBillSetup(t)
	if err := SetSetting(w.tenant, "sales.b2b_pricing", "true", "test"); err != nil {
		t.Fatal(err)
	}
	w.insert("V-MB", "PriceListVersion", "Approved", map[string]interface{}{"code": "V-MB", "price_list_code": "MB", "effective_from": "2026-01-01", "status": "Approved", "rates_include_gst": "Yes",
		"items": []interface{}{map[string]interface{}{"sku": "MB-RING", "price": 210.0}}})
	w.insert("CUST-LIST", "Customer", "Active", map[string]interface{}{"code": "CUST-LIST", "name": "Chitra", "state_code": "27", "price_list_code": "MB"})
	w.order("PO-LIST", "CUST-LIST", 3)
	b, err := PlanMakeAndBill(w.tenant, "PO-LIST", MakeBillInput{})
	if err != nil {
		t.Fatal(err)
	}
	if want := round2(210 / (1 + b.GSTRate/100)); b.GSTRate <= 0 || b.Rate != want {
		t.Errorf("rate %v at %v%% GST, want %v", b.Rate, b.GSTRate, want)
	}
	if math.Abs(b.Total-210*b.Qty) > 0.05*b.Qty {
		t.Errorf("the customer pays %v for %v pieces listed at 210 with GST", b.Total, b.Qty)
	}
}

func TestVendorAgreementRateFollowsThePurchaseOrdersGST(t *testing.T) {
	f := newAgreementFixture(t)
	defer f.cleanup()
	const item, plain = "TEST55616-I", "TEST55616-X"
	f.item(item, "", "", 18)
	f.insert(plain, "Item", "Active", map[string]interface{}{"code": plain, "name": plain, "hsn_code": "4901", "tax_treatment": "Exempt"})
	for says, vendor := range map[string]string{"Yes": "TEST55616-VY", "No": "TEST55616-VN", "": "TEST55616-VB"} {
		f.insert(vendor, "Vendor", "Active", map[string]interface{}{"code": vendor, "name": vendor})
		f.insert("TEST55616-A"+vendor, "PriceListVersion", "Approved", map[string]interface{}{"code": "TEST55616-A" + vendor, "price_list_code": vendor, "vendor": vendor, "effective_from": "2026-01-01",
			"status": "Approved", "rates_include_gst": says, "items": itemsJSON(map[string]interface{}{"sku": item, "price": 118}, map[string]interface{}{"sku": plain, "price": 60})})
		for mode, want := range map[string]float64{GSTModeInclusive: map[string]float64{"Yes": 118, "No": 139.24, "": 118}[says], GSTModeExclusive: map[string]float64{"Yes": 100, "No": 118, "": 118}[says]} {
			po := map[string]interface{}{"vendor": vendor, "order_date": "2026-11-03", "gst_mode": mode, "items": itemsJSON(map[string]interface{}{"sku": item, "qty": 10}, map[string]interface{}{"sku": plain, "qty": 1})}
			for pass := 1; pass <= 2; pass++ { // a second save keeps the rate, it does not convert it again
				if err := StampPOPricing("default", po); err != nil {
					t.Fatal(err)
				}
				ls := poLinesOf(t, po)
				if got := numFromInterface(ls[0]["rate"]); got != want {
					t.Errorf("says %q on a %s order, save %d: rate %v, want %v", says, mode, pass, got, want)
				}
				if got := numFromInterface(ls[1]["rate"]); got != 60 {
					t.Errorf("says %q: the exempt item's rate became %v", says, got)
				}
			}
			grid := PriceDesignRows("default", map[string]interface{}{"vendor": vendor, "order_date": "2026-11-03", "gst_mode": mode, "design_rows": []interface{}{map[string]interface{}{"sku": item, "qty": 1.0}}})
			if len(grid) != 1 || grid[0].Rate != want {
				t.Errorf("says %q on a %s order: the design grid shows %+v, want %v", says, mode, grid, want)
			}
		}
	}
	if got, want := memoAgreedRatePaise("default", "TEST55616-VY", item, 1), int64(10000); got != want {
		t.Errorf("a memo bill adds GST on top: rate %d paise, want %d", got, want)
	}
}
