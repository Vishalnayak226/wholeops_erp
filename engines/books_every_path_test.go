package engines

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
	"testing"
	"time"

	"wholeops_erp/db"
)

// 556.10: one new company buys, sells online with every kind of charge, sells
// at the till, and makes goods to a customer's order. Each bill is checked
// against what a person works out by hand, and at the end the ledger, the
// stock value and the GSTR-1 file must say the same as the bills.

type booksWorld struct {
	t              *testing.T
	tenant, schema string
	insert         func(id, doctype, status string, data map[string]interface{})
	cgst, sgst     float64 // what the bills so far add up to
	igst           float64
}

const (
	bkStore = "BK-STORE"
	bkGSTIN = "29AAACE7520K1ZI"
)

func booksSetup(t *testing.T) *booksWorld {
	tenant, schema, insert := stage135Tenant(t)
	w := &booksWorld{t: t, tenant: tenant, schema: schema, insert: insert}
	insert("LE-BK", "LegalEntity", "Active", map[string]interface{}{"code": "LE-BK", "name": "Books Co", "gstin": bkGSTIN, "state": "Karnataka", "address": "1 MG Road", "city": "Bengaluru", "pincode": "560001"})
	insert(bkStore, "Location", "Active", map[string]interface{}{"code": bkStore, "name": "Books store", "type": "Store", "sellable": "Yes", "legal_entity": "LE-BK", "state": "Karnataka", "address": "1 MG Road", "city": "Bengaluru", "pincode": "560001"})
	item := func(code, name, hsn string, gst, price float64) {
		insert(code, "Item", "Active", map[string]interface{}{"code": code, "name": name, "item_name": name, "hsn_code": hsn, "tax_treatment": "Taxable", "gst_rate": gst, "sale_price": price, "mrp": price, "uom": "PCS"})
	}
	item("BK-TEE", "Tee", "610910", 5, 525)
	item("BK-RING", "Ring", "711719", 3, 1030)
	item("BK-GOLD", "Gold wire", "710813", 3, 103)
	insert("BK-VEND", "Vendor", "Active", map[string]interface{}{"code": "BK-VEND", "name": "Books vendor", "gstin": "29BBBCF1234L1ZK", "state": "Karnataka"})
	insert("BK-AWAY", "Customer", "Active", map[string]interface{}{"code": "BK-AWAY", "name": "Bharat", "state_code": "27", "state": "Maharashtra", "address": "2 Road", "city": "Mumbai", "pincode": "400001"})
	comps, _ := json.Marshal([]map[string]interface{}{{"sku": "BK-GOLD", "qty": 2}})
	insert("BK-BOM", "BOM", "Active", map[string]interface{}{"code": "BK-BOM", "parent_item": "BK-RING", "components": string(comps), "status": "Active"})
	for i, pin := range []string{"560", "400"} {
		id := fmt.Sprintf("BK-CSA-%d", i)
		insert(id, "CourierServiceArea", "Active", map[string]interface{}{"code": id, "courier": "Road Runner", "pincode_prefix": pin, "priority": 1, "status": "Active"})
	}
	return w
}

// ledger is the balance of some accounts in rupees, debit positive.
func (w *booksWorld) ledger(accounts ...string) float64 {
	w.t.Helper()
	var paise int64
	for _, a := range accounts {
		var v int64
		if err := db.DB.QueryRow(`SELECT COALESCE(SUM(debit - credit), 0)::bigint FROM `+w.schema+`.gl_postings WHERE account_code = $1`, a).Scan(&v); err != nil {
			w.t.Fatal(err)
		}
		paise += v
	}
	return float64(paise) / 100
}

func (w *booksWorld) doc(doctype, field, value string) (string, map[string]interface{}) {
	w.t.Helper()
	var id, raw string
	if err := db.DB.QueryRow(`SELECT id, data FROM `+w.schema+`.documents WHERE doctype = $1 AND data->>'`+field+`' = $2 AND deleted_at IS NULL ORDER BY created_at DESC LIMIT 1`, doctype, value).Scan(&id, &raw); err != nil {
		w.t.Fatalf("%s with %s = %s: %v", doctype, field, value, err)
	}
	data := map[string]interface{}{}
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		w.t.Fatal(err)
	}
	return id, data
}

func booksNear(a, b float64) bool { return math.Abs(a-b) < 0.015 }

// buy receives a vendor's goods and posts them, as the GRN page does.
func (w *booksWorld) buy() {
	w.t.Helper()
	lines := func(rate string) string {
		raw, _ := json.Marshal([]map[string]interface{}{
			{"sku": "BK-TEE", "qty": 60, rate: 200.0}, {"sku": "BK-RING", "qty": 20, rate: 500.0}, {"sku": "BK-GOLD", "qty": 20, rate: 100.0},
		})
		return string(raw)
	}
	// 12,000 + 5% · 10,000 + 3% · 2,000 + 3%
	w.insert("BK-PO", "PurchaseOrder", "Approved", map[string]interface{}{"code": "BK-PO", "vendor": "BK-VEND", "gst_mode": GSTModeExclusive, "total_amount": 24000, "grand_total": 24960, "items": lines("rate")})
	grn := map[string]interface{}{"flow": "steps", "po_ids": "BK-PO", "location": bkStore,
		"vendor_invoice_no": "BK-INV-1", "vendor_invoice_date": time.Now().Format("2006-01-02"), "vendor_invoice_amount": 24960, "received_items": lines("invoice_rate")}
	if err := PrepareGRNPricing(w.tenant, true, grn); err != nil {
		w.t.Fatal(err)
	}
	if err := PrepareGRNSteps(w.tenant, "buyer", true, grn); err != nil {
		w.t.Fatal(err)
	}
	if err := PrepareGRNBatchNumbers(w.tenant, true, grn); err != nil {
		w.t.Fatal(err)
	}
	grn["code"] = "BK-GRN"
	w.insert("BK-GRN", "GRN", strField(grn, "status"), grn)
	SyncGRNLineRows(w.tenant, "BK-GRN")
	if _, err := VerifyGRNStep(w.tenant, "buyer", "Super Admin", "BK-GRN", GRNVerifyInput{}); err != nil {
		w.t.Fatalf("verify: %v", err)
	}
	v, err := PriceCheckGRNStep(w.tenant, "buyer", "BK-GRN", GRNPriceCheckInput{})
	if err != nil {
		w.t.Fatalf("price check: %v", err)
	}
	for _, c := range v.Children {
		if v, err = PostGRNChildStep(w.tenant, "buyer", "", "BK-GRN", c.Key, GRNPostInput{}); err != nil {
			w.t.Fatalf("post %s: %v", c.Key, err)
		}
	}
	if v.Step != GRNStepPosted || v.VendorBillID == "" {
		w.t.Fatalf("the receipt is at %s with bill %q", v.Step, v.VendorBillID)
	}
}

type booksOrder struct {
	name, state, pin, payment string
	tees, rings               int
	teeRate, ringRate         float64
	charges                   OrderCharges
	paid                      float64
	total, tax, collect       float64
}

func TestBooksAgreeOnEveryPath(t *testing.T) {
	w := booksSetup(t)
	w.buy()
	// The goods stand against the vendor until the bill is paid; paying it
	// clears them and takes the input GST.
	if got := -w.ledger("2100"); !booksNear(got, 24000) {
		t.Errorf("goods received and not paid %.2f, want 24,000.00", got)
	}
	if _, err := PayGRNStep(w.tenant, "buyer", "BK-GRN", GRNPayInput{Mode: "Bank", Reference: "BK-UTR"}); err != nil {
		t.Fatalf("pay the vendor: %v", err)
	}
	if owed, gst, bank := w.ledger("2100"), w.ledger("1500"), -w.ledger("1100"); !booksNear(owed, 0) || !booksNear(gst, 960) || !booksNear(bank, 24960) {
		t.Errorf("after paying the vendor: owed %.2f, input GST %.2f, paid %.2f, want 0, 960.00 and 24,960.00", owed, gst, bank)
	}

	// Every price here includes GST. The discount is spread by value, the
	// charges take the highest rate in the parcel.
	orders := []booksOrder{
		{name: "plain, paid", state: "Karnataka", pin: "560001", payment: "Confirmed", tees: 2, teeRate: 525, total: 1050, tax: 50},
		// goods 1,050 @5% and 1,030 @3%, 5% off (597.1) is 104: 997.50 and 978.50; charges 100 @5%
		{name: "COD, every charge, money off", state: "Karnataka", pin: "560034", payment: "COD", tees: 2, rings: 1, teeRate: 525, ringRate: 1030,
			charges: OrderCharges{DiscountPct: 5, Shipping: 50, Packing: 20, COD: 30}, total: 2076, tax: 47.50 + 28.50 + 4.76, collect: 2076},
		{name: "another state, part paid", state: "Maharashtra", pin: "400001", payment: "COD", rings: 2, ringRate: 1030,
			charges: OrderCharges{Shipping: 103}, paid: 500, total: 2163, tax: 63, collect: 1663},
		{name: "another state, odd prices", state: "Maharashtra", pin: "400050", payment: "Confirmed", tees: 3, teeRate: 333.33,
			charges: OrderCharges{Discount: 99.99, Packing: 15.5}, total: 915.5, tax: 43.60},
	}
	ids := make([]string, len(orders))
	for i, o := range orders {
		in := SalesOrderInput{Channel: "Manual", CustomerName: "Buyer " + o.name, ShippingAddress: "12 Test Road", ShippingCity: "City", ShippingState: o.state, ShippingPincode: o.pin,
			CustomerPhone: "9876543210", PaymentStatus: o.payment, PreferredLocation: bkStore, Charges: o.charges}
		if o.tees > 0 {
			in.Lines = append(in.Lines, SalesOrderLineInput{SKU: "BK-TEE", Qty: o.tees, UnitPrice: o.teeRate})
		}
		if o.rings > 0 {
			in.Lines = append(in.Lines, SalesOrderLineInput{SKU: "BK-RING", Qty: o.rings, UnitPrice: o.ringRate})
		}
		id, err := CreateSalesOrder(w.tenant, in)
		if err != nil {
			t.Fatalf("%s: %v", o.name, err)
		}
		if o.charges.DiscountPct > 0 { // 597.1: the order keeps the % and the amount it came to
			var amount, pct float64
			if err := db.DB.QueryRow(`SELECT (data->>'order_discount')::numeric, (data->>'order_discount_pct')::numeric FROM `+w.schema+`.documents WHERE id = $1`, id).Scan(&amount, &pct); err != nil || amount != 104 || pct != 5 {
				t.Errorf("%s: the order keeps %.2f off at %.2f%% (%v), want 104.00 at 5%%", o.name, amount, pct, err)
			}
		}
		if o.paid > 0 {
			if _, err := db.DB.Exec(`UPDATE `+w.schema+`.documents SET data = data || jsonb_build_object('captured_amount', $2::numeric) WHERE id = $1`, id, o.paid); err != nil {
				t.Fatal(err)
			}
		}
		ids[i] = id
	}

	parcels, left := ProcessOrders(context.Background(), w.tenant, "packer", StoreAccess{All: true}, ids, nil)
	if len(left) != 0 || len(parcels) != len(orders) {
		t.Fatalf("%d parcels, left %v", len(parcels), left)
	}
	bookings := []string{}
	for i, p := range parcels {
		if p.BookingID == "" {
			t.Fatalf("%s was not booked: %s", p.OrderID, p.Note)
		}
		// The courier is told the same address and amount as the label.
		_, booking, _, err := fetchLogisticsBooking(w.tenant, p.BookingID)
		if err != nil {
			t.Fatal(err)
		}
		req, _, lines, err := courierRequestFor(w.tenant, w.schema, booking)
		if err != nil {
			t.Fatalf("%s: the courier's request: %v", orders[i].name, err)
		}
		if req.OrderID != ids[i] || float64(req.CODAmount) != math.Round(orders[i].collect) || !strings.Contains(req.RecipientAddress, "12 Test Road") || len(lines) == 0 || lines[0].Price <= 0 {
			t.Errorf("%s: the courier is told %+v %+v", orders[i].name, req, lines)
		}
		bookings = append(bookings, p.BookingID)
	}
	pdf, _, failed := GenerateShippingLabelsPDF(w.tenant, bookings)
	if len(failed) != 0 {
		t.Fatalf("labels: %v", failed)
	}
	made, waiting, err := MakeAllManifests(w.tenant, StoreAccess{All: true})
	if err != nil || waiting != 0 || len(made) != 1 || made[0].Parcels != len(orders) {
		t.Fatalf("manifests %+v, %d waiting, %v", made, waiting, err)
	}
	if err := HandoverManifest(w.tenant, made[0].ManifestID, "packer"); err != nil {
		t.Fatalf("handover: %v", err)
	}

	for i, o := range orders {
		_, oms := w.doc("OMSBill", "sales_order_id", ids[i])
		_, bill := w.doc("SalesInvoice", "sales_order_id", ids[i])
		n := func(d map[string]interface{}, k string) float64 { return numFromInterface(d[k]) }
		if !booksNear(n(bill, "total_amount"), o.total) || !booksNear(n(bill, "total_tax"), o.tax) {
			t.Errorf("%s: billed %.2f with GST %.2f, want %.2f with %.2f", o.name, n(bill, "total_amount"), n(bill, "total_tax"), o.total, o.tax)
		}
		if !booksNear(n(bill, "taxable_amount")+n(bill, "total_tax"), n(bill, "total_amount")) {
			t.Errorf("%s: taxable %.2f and GST %.2f do not make %.2f", o.name, n(bill, "taxable_amount"), n(bill, "total_tax"), n(bill, "total_amount"))
		}
		if away := o.state != "Karnataka"; away != (n(bill, "igst") > 0) || away == (n(bill, "cgst") > 0) || !booksNear(n(bill, "cgst"), n(bill, "sgst")) {
			t.Errorf("%s: CGST %.2f, SGST %.2f, IGST %.2f", o.name, n(bill, "cgst"), n(bill, "sgst"), n(bill, "igst"))
		}
		for _, k := range []string{"total_amount", "taxable_amount", "cgst", "sgst", "igst", "total_tax", "shipping_charge"} {
			if n(oms, k) != n(bill, k) {
				t.Errorf("%s: %s is %.2f on the OMS bill and %.2f on the ERP bill", o.name, k, n(oms, k), n(bill, k))
			}
		}
		// The printed and e-invoice lines add up to the bill.
		var sum int64
		for _, l := range chargeLines(bill) {
			sum += l.Gross
		}
		if want := o.charges.sum(); !booksNear(float64(sum)/100, want) {
			t.Errorf("%s: charge lines %.2f, want %.2f", o.name, float64(sum)/100, want)
		}
		if o.collect > 0 && !strings.Contains(string(pdf), fmt.Sprintf("COD - collect Rs %.2f", o.collect)) {
			t.Errorf("%s: no label asks for Rs %.2f: %q", o.name, o.collect, regexp.MustCompile(`(COD - |PREPAID)[^)]*`).FindAllString(string(pdf), -1))
		}
		w.cgst += n(bill, "cgst")
		w.sgst += n(bill, "sgst")
		w.igst += n(bill, "igst")
	}

	// The till: two tees, cash.
	q, err := ResolvePOSQuote(w.tenant, QuoteRequest{Location: bkStore, Lines: []QuoteLineRequest{{Sku: "BK-TEE", Qty: 2}}})
	if err != nil {
		t.Fatal(err)
	}
	w.insert("BK-CART", "POSCart", "Processing", map[string]interface{}{"code": "BK-CART", "cart_number": "BK-CART", "location": bkStore, "payment_mode": "Cash", "items": POSCartItemsFromQuote(q), "gst_breakdown": q.GSTBreakdown})
	total, _, err := FinalizePOSCheckout(w.tenant, "BK-CART", "")
	if err != nil || !booksNear(total, 1050) {
		t.Fatalf("till sale: %.2f %v, want 1,050.00", total, err)
	}
	w.cgst += 25
	w.sgst += 25

	// Make and bill: three rings at 1,000 + 3% to another state.
	w.insert("BK-PRO", "ProductionOrder", "Draft", map[string]interface{}{"code": "BK-PRO", "bom_id": "BK-BOM", "quantity": 3, "location": bkStore, "status": "Draft", "customer_id": "BK-AWAY"})
	job, err := MakeAndBill(w.tenant, "maker", "BK-PRO", MakeBillInput{Rate: 1000})
	if err != nil || job.Stopped != "" || !booksNear(job.Total, 3090) || !booksNear(job.IGST, 90) {
		t.Fatalf("make and bill: %+v %v", job, err)
	}
	w.igst += 90

	// The ledger.
	var debit, credit int64
	if err := db.DB.QueryRow(`SELECT COALESCE(SUM(debit), 0)::bigint, COALESCE(SUM(credit), 0)::bigint FROM `+w.schema+`.gl_postings`).Scan(&debit, &credit); err != nil || debit != credit || debit == 0 {
		t.Errorf("all postings: debit %d, credit %d, %v", debit, credit, err)
	}
	for account, want := range map[string]float64{"2200": w.cgst, "2201": w.sgst, "2202": w.igst} {
		if got := -w.ledger(account); !booksNear(got, want) {
			t.Errorf("GST account %s holds %.2f, the bills say %.2f", account, got, want)
		}
	}
	// The stock: what was bought, less what went, at cost.
	stage135BookAgrees(t, w.tenant, bkStore)
	for sku, want := range map[string]int{"BK-TEE": 60 - 2 - 2 - 3 - 2, "BK-RING": 20 - 1 - 2, "BK-GOLD": 20 - 6} {
		if on, _, held := stage135Stock(t, w.schema, sku, bkStore); on != want || held != 0 {
			t.Errorf("%s: %d on hand, %d reserved, want %d and 0", sku, on, held, want)
		}
	}
	rows, err := GetInventoryValuation(w.tenant)
	if err != nil {
		t.Fatal(err)
	}
	var value float64
	for _, r := range rows {
		value += numFromInterface(r["total_value"])
	}
	if got := w.ledger("1200"); !booksNear(got, value) {
		t.Errorf("the stock account holds %.2f, the stock is worth %.2f", got, value)
	}
	// The GST return.
	r, err := BuildGSTR1(w.tenant, bkGSTIN, time.Now().Format("2006-01"))
	if err != nil {
		t.Fatal(err)
	}
	rec := r.Reconciliation
	if !rec.Matches || !booksNear(rec.FileCGST, w.cgst) || !booksNear(rec.FileSGST, w.sgst) || !booksNear(rec.FileIGST, w.igst) {
		t.Errorf("GSTR-1 says CGST %.2f SGST %.2f IGST %.2f, the bills %.2f %.2f %.2f; %+v %v", rec.FileCGST, rec.FileSGST, rec.FileIGST, w.cgst, w.sgst, w.igst, rec, r.Warnings)
	}
}

// An order refuses charges that cannot be right, before it is kept.
func TestOrderChargesThatCannotBeRight(t *testing.T) {
	for name, c := range map[string]struct {
		charges OrderCharges
		payment string
	}{
		"a discount of the whole order":   {OrderCharges{Discount: 500}, "Confirmed"},
		"a charge below 0":                {OrderCharges{Shipping: -1}, "Confirmed"},
		"a COD charge on a prepaid order": {OrderCharges{COD: 40}, "Confirmed"},
		// 597.1: a discount typed as a %.
		"100% off":               {OrderCharges{DiscountPct: 100}, "Confirmed"},
		"a % below 0":            {OrderCharges{DiscountPct: -5}, "Confirmed"},
		"a % and an amount both": {OrderCharges{DiscountPct: 10, Discount: 50}, "Confirmed"},
	} {
		if err := c.charges.check(c.payment, 500); err == nil {
			t.Errorf("%s was taken", name)
		}
	}
	if err := (OrderCharges{Discount: 499.99, Shipping: 40, Packing: 10, COD: 30}).check("COD", 500); err != nil {
		t.Errorf("good charges were refused: %v", err)
	}
	if err := (OrderCharges{DiscountPct: 99.99}).check("Confirmed", 500); err != nil {
		t.Errorf("99.99%% off was refused: %v", err)
	}
	// The % is of the goods, to the paisa; an amount is taken as typed.
	for _, c := range []struct {
		charges     OrderCharges
		goods, want float64
	}{{OrderCharges{DiscountPct: 10}, 999, 99.90}, {OrderCharges{DiscountPct: 12.5}, 333.33, 41.67}, {OrderCharges{Discount: 10}, 999, 10}, {OrderCharges{}, 999, 0}} {
		if got := c.charges.discountOn(c.goods); got != c.want {
			t.Errorf("%+v on %.2f takes %.2f off, want %.2f", c.charges, c.goods, got, c.want)
		}
	}
}
