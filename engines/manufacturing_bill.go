// engines: makes a production order and bills its customer in one press.

package engines

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"wholeops_erp/db"
)

// Make and bill (556.7) presses the buttons that were on three screens, in
// their own order: issue the material, receive the finished goods, make the
// customer's invoice and post it. Each step is the one that button already
// does, with its own checks and its own transaction, so what is done stays
// done: when one stops (short material, a quality check still to pass, a
// customer over the limit) the answer says which, and pressing again carries
// on from there. The order is billed once.

// MakeBillInput is what the person may say; a blank uses the order's own.
type MakeBillInput struct {
	Customer string  `json:"customer"`
	Rate     float64 `json:"rate"` // one unit, before GST
	OutputPieces
}

// MakeBill is the order as it would be billed, and how far it has got.
type MakeBill struct {
	Order        string  `json:"order"`
	Status       string  `json:"status"`
	Item         string  `json:"item"`
	ItemName     string  `json:"item_name"`
	Tracking     string  `json:"tracking,omitempty"`
	Location     string  `json:"location"`
	Qty          float64 `json:"qty"`
	Customer     string  `json:"customer,omitempty"`
	CustomerName string  `json:"customer_name,omitempty"`
	Rate         float64 `json:"rate"`
	RateFrom     string  `json:"rate_from,omitempty"` // why it is this rate
	GSTRate      float64 `json:"gst_rate"`
	Taxable      float64 `json:"taxable"`
	CGST         float64 `json:"cgst"`
	SGST         float64 `json:"sgst"`
	IGST         float64 `json:"igst"`
	Total        float64 `json:"total"`
	Short        string  `json:"short,omitempty"` // the material that is not there
	Invoice      string  `json:"invoice,omitempty"`
	InvoiceNo    string  `json:"invoice_no,omitempty"`
	InvoiceState string  `json:"invoice_status,omitempty"`
	Stopped      string  `json:"stopped,omitempty"` // why it did not get to the end

	hsn, place string
	interstate bool
	terms      string
	gstin      string
}

// PlanMakeAndBill works out what would be made and billed. It changes nothing.
func PlanMakeAndBill(tenantID, orderID string, in MakeBillInput) (*MakeBill, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	order, status, err := fetchProductionOrder(tenantID, orderID)
	if err != nil {
		return nil, &ValidationError{Code: "GLOBAL-0004", Message: "this production order no longer exists"}
	}
	b := &MakeBill{Order: orderID, Status: status, Location: strField(order, "location"), Qty: numFromInterface(order["quantity"]),
		Customer: firstNonEmpty(strings.TrimSpace(in.Customer), strField(order, "customer_id")), Rate: in.Rate}
	if b.Item, _, err = fetchBOM(tenantID, strField(order, "bom_id")); err != nil {
		return nil, err
	}
	b.ItemName = b.Item
	var price float64
	if item, err := ResolveItemBySKU(tenantID, b.Item); err == nil {
		b.ItemName, b.Tracking = firstNonEmpty(strField(item.Data, "name"), b.Item), strField(item.Data, "tracking_mode")
		for _, f := range []string{"sale_price", "price", "mrp"} { // as the invoice page fills a blank rate
			if price == 0 {
				price = numFromInterface(item.Data[f])
			}
		}
	}
	if status == "Draft" {
		if _, _, _, lines, err := ProductionOrderMaterialPlan(tenantID, orderID); err == nil {
			var short []string
			for _, l := range lines {
				if l.Short > 0 {
					short = append(short, fmt.Sprintf("%s: %v more", l.Sku, l.Short))
				}
			}
			b.Short = strings.Join(short, ", ")
		}
	}
	if err := orderInvoiceOf(db.DB, schema, b); err != nil {
		return nil, err
	}
	if b.Customer == "" {
		return b, nil
	}
	customer, _, err := fetchDocData(tenantID, "Customer", b.Customer)
	if err != nil {
		return nil, &ValidationError{Code: "GLOBAL-0019", Message: "choose the customer from the list"}
	}
	b.CustomerName, b.terms, b.gstin = firstNonEmpty(strField(customer, "name"), b.Customer), strField(customer, "payment_term"), strField(customer, "gstin")
	tax, err := GetItemTaxInfo(tenantID, b.Item)
	if err != nil {
		return nil, err
	}
	b.hsn = tax.HSNCode
	if tax.Taxable() {
		b.GSTRate = tax.GSTRate
	}
	if b.Rate <= 0 {
		b.Rate, b.RateFrom = numFromInterface(order["sale_rate"]), "From the order"
	}
	if b.Rate <= 0 {
		found, err := ResolveCustomerLinePrice(tenantID, CustomerPriceQuery{CustomerID: b.Customer, SKU: b.Item, Qty: b.Qty, AsOf: BusinessToday(), BeforeGST: true})
		if err != nil {
			return nil, err
		}
		if found.Found {
			b.Rate, b.RateFrom = found.Rate, firstNonEmpty(found.Reason, "Price list")
		} else {
			// An item's sale price includes GST, and a bill's rate does not.
			b.Rate, b.RateFrom = round2(price/(1+b.GSTRate/100)), "Sale price less GST"
		}
	}
	if in.Rate > 0 || b.Rate <= 0 {
		b.RateFrom = ""
	}

	// GST as the invoice page works it out: added to the rate, split by where
	// the store is and where the customer is.
	store, _ := LocationStateCode(tenantID, b.Location)
	b.place = firstNonEmpty(StateCodeFromGSTIN(b.gstin), strField(customer, "state_code"), StateCodeFromName(strField(customer, "state")), store)
	b.interstate = store != "" && b.place != store
	b.Taxable = round2(b.Qty * b.Rate)
	gst := round2(b.Taxable * b.GSTRate / 100)
	if b.interstate {
		b.IGST = gst
	} else {
		b.CGST = round2(gst / 2)
		b.SGST = round2(gst - b.CGST)
	}
	b.Total = round2(b.Taxable + gst)
	return b, nil
}

// orderInvoiceOf puts the invoice an order already has on b.
func orderInvoiceOf(q queryRower, schema string, b *MakeBill) error {
	err := q.QueryRow(fmt.Sprintf(`
		SELECT id, COALESCE(data->>'invoice_number', ''), COALESCE(status, '') FROM %s.documents
		 WHERE doctype = 'SalesInvoice' AND deleted_at IS NULL AND status <> 'Cancelled' AND data->>'production_order_id' = $1 ORDER BY created_at LIMIT 1`, schema), b.Order).
		Scan(&b.Invoice, &b.InvoiceNo, &b.InvoiceState)
	if err == sql.ErrNoRows {
		return nil
	}
	return err
}

// MakeAndBill does what is left of a production order: the material, the
// goods and, when it has a customer, the invoice.
func MakeAndBill(tenantID, userID, orderID string, in MakeBillInput) (*MakeBill, error) {
	plan, err := PlanMakeAndBill(tenantID, orderID, in)
	if err != nil {
		return nil, err
	}
	// What would stop the bill is said before anything is made.
	if plan.Customer != "" && plan.Invoice == "" {
		if plan.Rate <= 0 {
			return nil, &ValidationError{Code: "GLOBAL-0019", Message: "write the rate"}
		}
		if plan.Qty != math.Trunc(plan.Qty) {
			return nil, &ValidationError{Code: "GLOBAL-0019", Message: fmt.Sprintf("%v is not a whole quantity: make it here and bill it on the Sales Invoice page", plan.Qty)}
		}
		if err := ValidateDocument(tenantID, "SalesInvoice", plan.invoice("check")); err != nil {
			return nil, err
		}
	}
	if plan.Status == "Draft" {
		if err := IssueProductionMaterial(tenantID, orderID); err != nil {
			return nil, err
		}
		LogAuditEvent(tenantID, userID, "PRODUCTION_MATERIAL_ISSUE", "SUCCESS", "Material issued for production order "+orderID)
		plan.Status = "Material Issued"
	}
	if plan.Status != "Completed" {
		in.UserID = userID
		if err := CompleteProductionOrder(tenantID, orderID, in.OutputPieces); err != nil {
			plan.Stopped = "The material is issued, the goods are not received: " + err.Error()
			return plan, nil
		}
		LogAuditEvent(tenantID, userID, "PRODUCTION_ORDER_COMPLETE", "SUCCESS", "Production order "+orderID+" completed, finished goods received")
		plan.Status = "Completed"
	}
	if plan.Customer == "" {
		return plan, nil
	}
	if err := billProductionOrder(tenantID, userID, plan, in.OutputPieces); err != nil {
		plan.Stopped = "The goods are made, not billed: " + err.Error()
		return plan, nil
	}
	if plan.InvoiceState == "Draft" {
		if _, err := PostSalesInvoice(tenantID, plan.Invoice, userID); err != nil {
			plan.Stopped = fmt.Sprintf("Invoice %s is saved as a draft: %s", plan.InvoiceNo, err.Error())
			return plan, nil
		}
		plan.InvoiceState = "Approved"
	}
	return plan, nil
}

// invoice is the customer's invoice, in the shape the invoice page saves.
func (b *MakeBill) invoice(number string, pieces ...OutputPieces) map[string]interface{} {
	named := firstOutput(pieces)
	gst := round2(b.CGST + b.SGST + b.IGST)
	line := map[string]interface{}{"sku": b.Item, "item_name": b.ItemName, "hsn_code": b.hsn, "qty": b.Qty, "rate": b.Rate, "discount": 0, "gst_rate": b.GSTRate,
		"taxable": b.Taxable, "tax": gst, "amount": b.Total, "serial_nos": strings.Join(named.SerialNos, ","), "batch_no": named.BatchNo}
	lines, _ := json.Marshal([]interface{}{line})
	return map[string]interface{}{"code": number, "invoice_number": number, "production_order_id": b.Order, "customer": b.CustomerName, "customer_id": b.Customer, "customer_gstin": b.gstin,
		"location": b.Location, "invoice_date": BusinessToday(), "place_of_supply": b.place, "interstate": b.interstate, "payment_term": b.terms,
		"items": string(lines), "taxable_amount": b.Taxable, "cgst": b.CGST, "sgst": b.SGST, "igst": b.IGST, "total_tax": gst, "total_amount": b.Total, "status": "Draft"}
}

// billProductionOrder makes the draft invoice, once: the order's own row is
// locked while it looks for one.
func billProductionOrder(tenantID, userID string, b *MakeBill, pieces OutputPieces) error {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	tx, err := db.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := SetAuditActorTx(tx, userID); err != nil {
		return err
	}
	order, status, err := lockProductionOrderTx(tx, schema, b.Order)
	if err != nil {
		return err
	}
	if err := orderInvoiceOf(tx, schema, b); err != nil || b.Invoice != "" {
		return err
	}
	var cancelled int // an invoice that was cancelled keeps its number
	if err := tx.QueryRow(fmt.Sprintf(`SELECT count(*) FROM %s.documents WHERE doctype = 'SalesInvoice' AND data->>'production_order_id' = $1`, schema), b.Order).Scan(&cancelled); err != nil {
		return err
	}
	id := "INV-" + b.Order
	if cancelled > 0 {
		id = fmt.Sprintf("%s-%d", id, cancelled+1)
	}
	number := IssueDocumentNumber(tenantID, "SalesInvoice", id, "", b.Location)
	invoice := b.invoice(number, pieces)
	if due := paymentTermDueDate(tenantID, b.terms, BusinessToday()); b.terms != "" && due != "" {
		invoice["due_date"] = due
	}
	body, err := json.Marshal(invoice)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1, 'SalesInvoice', $2, 'Draft', $3)`, schema), id, string(body), userID); err != nil {
		return err
	}
	order["customer_id"], order["sale_rate"], order["sales_invoice"] = b.Customer, b.Rate, id
	if err := saveProductionOrderStatusTx(tx, schema, b.Order, status, order); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	LogAuditEvent(tenantID, userID, "CREATE_SALES_INVOICE", "SUCCESS", fmt.Sprintf("Invoice %s for production order %s", number, b.Order))
	b.Invoice, b.InvoiceNo, b.InvoiceState = id, number, "Draft"
	return nil
}
