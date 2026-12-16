package engines

import (
	"encoding/json"
	"strings"
	"testing"

	"wholeops_erp/db"
)

// 556.7: one press issues the material, receives the goods and bills the
// customer; the books and the stock agree; a second press bills nothing more.

type makeBillWorld struct {
	t              *testing.T
	tenant, schema string
	insert         func(id, doctype, status string, data map[string]interface{})
}

const makeBillStore = "MB-STORE"

func makeBillSetup(t *testing.T) makeBillWorld {
	tenant, schema, insert := stage135Tenant(t)
	w := makeBillWorld{t, tenant, schema, insert}
	insert("LE-MB", "LegalEntity", "Active", map[string]interface{}{"code": "LE-MB", "name": "Maker", "gstin": "27AAACM0001A1Z5", "state": "Maharashtra"})
	insert(makeBillStore, "Location", "Active", map[string]interface{}{"code": makeBillStore, "name": "Workshop", "legal_entity": "LE-MB", "state": "Maharashtra"})
	insert("MB-RING", "Item", "Active", map[string]interface{}{"code": "MB-RING", "name": "Ring", "sale_price": 1030.0, "hsn_code": "7113", "tax_treatment": "Taxable", "gst_rate": 3.0})
	insert("MB-GOLD", "Item", "Active", map[string]interface{}{"code": "MB-GOLD", "name": "Gold", "hsn_code": "7108", "tax_treatment": "Taxable", "gst_rate": 3.0})
	comps, _ := json.Marshal([]map[string]interface{}{{"sku": "MB-GOLD", "qty": 2}})
	insert("BOM-MB", "BOM", "Active", map[string]interface{}{"code": "BOM-MB", "parent_item": "MB-RING", "components": string(comps), "status": "Active"})
	insert("CUST-HOME", "Customer", "Active", map[string]interface{}{"code": "CUST-HOME", "name": "Asha", "state_code": "27"})
	insert("CUST-AWAY", "Customer", "Active", map[string]interface{}{"code": "CUST-AWAY", "name": "Bharat", "state_code": "29"})
	if _, err := PostInventoryLedger(tenant, makeBillStore, []interface{}{map[string]interface{}{"sku": "MB-GOLD", "qty": 20.0}}, false); err != nil {
		t.Fatal(err)
	}
	if err := RecordStockReceiptCost(tenant, "MB-GOLD", 20, 5000); err != nil {
		t.Fatal(err)
	}
	return w
}

func (w makeBillWorld) order(id, customer string, qty float64) {
	w.insert(id, "ProductionOrder", "Draft", map[string]interface{}{"code": id, "bom_id": "BOM-MB", "quantity": qty, "location": makeBillStore, "status": "Draft", "customer_id": customer})
}

// ledger is an account's balance in paise for one document, debit positive.
func (w makeBillWorld) ledger(doc, account string) int64 {
	w.t.Helper()
	var v int64
	if err := db.DB.QueryRow(`SELECT COALESCE(SUM(l.debit - l.credit), 0)::bigint FROM `+w.schema+`.gl_postings l WHERE l.document_id = $1 AND l.account_code = $2`, doc, account).Scan(&v); err != nil {
		w.t.Fatal(err)
	}
	return v
}

func (w makeBillWorld) invoices(order string) int {
	w.t.Helper()
	var n int
	if err := db.DB.QueryRow(`SELECT count(*) FROM `+w.schema+`.documents WHERE doctype = 'SalesInvoice' AND data->>'production_order_id' = $1`, order).Scan(&n); err != nil {
		w.t.Fatal(err)
	}
	return n
}

func TestMakeAndBillInOnePress(t *testing.T) {
	w := makeBillSetup(t)
	w.order("PRO-1", "CUST-HOME", 3)

	plan, err := PlanMakeAndBill(w.tenant, "PRO-1", MakeBillInput{})
	if err != nil || plan.Rate != 1000 || plan.Taxable != 3000 || plan.CGST != 45 || plan.SGST != 45 || plan.IGST != 0 || plan.Total != 3090 || plan.Short != "" {
		t.Fatalf("the plan: %+v %v", plan, err)
	}
	out, err := MakeAndBill(w.tenant, "owner", "PRO-1", MakeBillInput{})
	if err != nil || out.Stopped != "" || out.InvoiceState != "Approved" || out.Status != "Completed" {
		t.Fatalf("make and bill: %+v %v", out, err)
	}
	if on, _, _ := stage135Stock(t, w.schema, "MB-GOLD", makeBillStore); on != 14 {
		t.Errorf("gold left %d, want 14", on)
	}
	if on, _, _ := stage135Stock(t, w.schema, "MB-RING", makeBillStore); on != 0 {
		t.Errorf("rings left %d, want 0: they went with the invoice", on)
	}
	stage135BookAgrees(t, w.tenant, makeBillStore)

	again, err := MakeAndBill(w.tenant, "owner", "PRO-1", MakeBillInput{Rate: 5000})
	if err != nil || again.Invoice != out.Invoice || w.invoices("PRO-1") != 1 {
		t.Errorf("pressed again: %+v %v, %d invoices", again, err, w.invoices("PRO-1"))
	}
	var debit, credit int64
	if err := db.DB.QueryRow(`SELECT COALESCE(SUM(debit), 0)::bigint, COALESCE(SUM(credit), 0)::bigint FROM `+w.schema+`.gl_postings WHERE document_id = $1`, out.Invoice).Scan(&debit, &credit); err != nil || debit != credit || debit == 0 {
		t.Errorf("the invoice's entries: debit %d, credit %d, %v", debit, credit, err)
	}
	if v := w.ledger(out.Invoice, "1300"); v != 309000 {
		t.Errorf("receivable %d paise, want 309000", v)
	}
}

func TestMakeAndBillAcrossStatesAndTypedRate(t *testing.T) {
	w := makeBillSetup(t)
	w.order("PRO-2", "", 2)
	out, err := MakeAndBill(w.tenant, "owner", "PRO-2", MakeBillInput{Customer: "CUST-AWAY", Rate: 1200.50})
	if err != nil || out.Stopped != "" {
		t.Fatalf("%+v %v", out, err)
	}
	if out.IGST != 72.03 || out.CGST != 0 || out.Total != 2473.03 {
		t.Errorf("tax across states: %+v", out)
	}
	order, _, _ := fetchProductionOrder(w.tenant, "PRO-2")
	if strField(order, "customer_id") != "CUST-AWAY" || strField(order, "sales_invoice") != out.Invoice {
		t.Errorf("the order does not name its customer and invoice: %v", order)
	}
}

func TestMakeAndBillWithoutACustomerOnlyMakes(t *testing.T) {
	w := makeBillSetup(t)
	w.order("PRO-3", "", 1)
	out, err := MakeAndBill(w.tenant, "owner", "PRO-3", MakeBillInput{})
	if err != nil || out.Status != "Completed" || out.Invoice != "" || w.invoices("PRO-3") != 0 {
		t.Fatalf("%+v %v", out, err)
	}
	// The customer turns up later: the goods are billed, not made again.
	out, err = MakeAndBill(w.tenant, "owner", "PRO-3", MakeBillInput{Customer: "CUST-HOME"})
	if err != nil || out.Stopped != "" || out.InvoiceState != "Approved" {
		t.Fatalf("%+v %v", out, err)
	}
	if on, _, _ := stage135Stock(t, w.schema, "MB-GOLD", makeBillStore); on != 18 {
		t.Errorf("gold left %d, want 18: made once", on)
	}
}

func TestMakeAndBillStopsBeforeAnythingMoves(t *testing.T) {
	w := makeBillSetup(t)
	w.order("PRO-BIG", "CUST-HOME", 11) // 22 of gold, 20 there
	if _, err := MakeAndBill(w.tenant, "owner", "PRO-BIG", MakeBillInput{}); err == nil || !strings.Contains(err.Error(), "insufficient") {
		t.Errorf("short material: %v", err)
	}
	plan, err := PlanMakeAndBill(w.tenant, "PRO-BIG", MakeBillInput{})
	if err != nil || !strings.Contains(plan.Short, "MB-GOLD: 2 more") {
		t.Errorf("the plan says what is short: %+v %v", plan, err)
	}
	w.order("PRO-WHO", "NO-SUCH", 1)
	if _, err := MakeAndBill(w.tenant, "owner", "PRO-WHO", MakeBillInput{}); err == nil {
		t.Error("a customer who does not exist was billed")
	}
	w.insert("MB-NOPRICE", "Item", "Active", map[string]interface{}{"code": "MB-NOPRICE", "name": "Pin", "hsn_code": "7113", "tax_treatment": "Taxable", "gst_rate": 3.0})
	comps, _ := json.Marshal([]map[string]interface{}{{"sku": "MB-GOLD", "qty": 1}})
	w.insert("BOM-NP", "BOM", "Active", map[string]interface{}{"code": "BOM-NP", "parent_item": "MB-NOPRICE", "components": string(comps), "status": "Active"})
	w.insert("PRO-NP", "ProductionOrder", "Draft", map[string]interface{}{"code": "PRO-NP", "bom_id": "BOM-NP", "quantity": 1, "location": makeBillStore, "status": "Draft", "customer_id": "CUST-HOME"})
	if _, err := MakeAndBill(w.tenant, "owner", "PRO-NP", MakeBillInput{}); err == nil || !strings.Contains(err.Error(), "rate") {
		t.Errorf("no rate: %v", err)
	}
	if on, _, _ := stage135Stock(t, w.schema, "MB-GOLD", makeBillStore); on != 20 {
		t.Errorf("gold left %d, want 20: nothing moved", on)
	}
}
