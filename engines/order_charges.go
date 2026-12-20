// engines: an order's own charges and discount - shipping, packing, COD, and money off the whole order.

package engines

import (
	"fmt"
	"strings"

	"wholeops_erp/db"
)

// Order charges (556.14). An order can carry money beside its goods: shipping,
// packing and the courier's COD charge. GST law treats them as part of the
// supply, so they are billed with the goods and take the goods' rate (the
// highest one, when the lines differ).
//
// A document keeps their sum in shipping_charge, the field every bill path
// already reads, bills once and taxes (order_invoice.go, pack_invoice.go,
// summary invoices, e-invoice, print). charge_split says what the sum is made
// of, and only names the lines: a bill with packing or COD prints each on a
// line of its own, and one without prints Shipping charge as before.
//
// Money off the whole order is spread over its lines before tax, by value, so
// the taxable value falls with it, and is kept on the lines as a manual bill
// discount - the type a till's bill discount has in the reports.
//
// The discount can be typed as a % instead (597.1). The amount is then worked
// out here, on the goods as this order prices them, so a rate the price list
// fills in is discounted too.

// OrderCharges is what a person typed under the items of a new order, in
// rupees, GST included. DiscountPct is the discount as a % of the goods.
type OrderCharges struct {
	Discount    float64 `json:"discount"`
	DiscountPct float64 `json:"discount_pct"`
	Shipping    float64 `json:"shipping"`
	Packing     float64 `json:"packing"`
	COD         float64 `json:"cod"`
}

func (c OrderCharges) sum() float64 { return round2(c.Shipping + c.Packing + c.COD) }

// discountOn is the money off the goods: the amount typed, or its % of them.
func (c OrderCharges) discountOn(goods float64) float64 {
	if c.DiscountPct > 0 {
		return round2(goods * c.DiscountPct / 100)
	}
	return round2(c.Discount)
}

var orderChargeNames = []struct{ key, label string }{
	{"shipping", "Shipping charge"}, {"packing", "Packing charge"}, {"cod", "COD charge"},
}

// check refuses charges that cannot be right.
func (c OrderCharges) check(paymentStatus string, goods float64) error {
	refuse := func(format string, args ...interface{}) error {
		return &ValidationError{Code: "GLOBAL-0019", SubFor: "SalesOrder", Message: fmt.Sprintf(format, args...)}
	}
	for label, v := range map[string]float64{"Discount": c.Discount, "Discount %": c.DiscountPct, "Shipping": c.Shipping, "Packing": c.Packing, "COD charge": c.COD} {
		if v < 0 {
			return refuse("%s cannot be less than 0", label)
		}
	}
	if c.DiscountPct > 0 && c.Discount > 0 {
		return refuse("give the discount as a %% or an amount, not both")
	}
	if c.DiscountPct >= 100 {
		return refuse("the discount must be less than 100%%")
	}
	if d := c.discountOn(goods); d > 0 && d >= round2(goods) {
		return refuse("the discount must be less than the goods, %.2f", goods)
	}
	if c.COD > 0 && !strings.EqualFold(paymentStatus, "COD") {
		return refuse("a COD charge needs the payment to be Cash on delivery")
	}
	return nil
}

// stamp puts the charges on an order.
func (c OrderCharges) stamp(order map[string]interface{}) {
	if c.sum() > 0 {
		order["shipping_charge"] = c.sum()
	}
	if c.Packing > 0 || c.COD > 0 {
		order["charge_split"] = map[string]interface{}{"shipping": round2(c.Shipping), "packing": round2(c.Packing), "cod": round2(c.COD)}
	}
	if c.Discount > 0 {
		order["order_discount"] = round2(c.Discount)
		if c.DiscountPct > 0 {
			order["order_discount_pct"] = c.DiscountPct
		}
	}
}

// addCharges adds a bill's charges to its GST and returns their rate: the
// highest among the goods, a rate the GST portal has. The blend of two rates
// (3.99%) is not one, and an e-invoice with it is refused. Charges beside goods
// that carry no GST carry none.
func (b *GSTBreakdown) addCharges(amount float64) (rate float64) {
	if b.TaxableAmount <= 0 || b.TopRate <= 0 {
		b.ExemptAmount = round2(b.ExemptAmount + amount)
		return 0
	}
	b.TotalTax = round2(b.TotalTax + amount - amount/(1+b.TopRate/100))
	return b.TopRate
}

// chargeLines are a bill's charges as lines. A split that does not add up to
// the charge billed (a summary invoice of old and new orders) is one line.
func chargeLines(data map[string]interface{}) []einvoiceLineSource {
	total, rate := RupeesToPaise(numFromInterface(data["shipping_charge"])), numFromInterface(data["shipping_gst_rate"])
	if total <= 0 {
		return nil
	}
	split, _ := data["charge_split"].(map[string]interface{})
	var out []einvoiceLineSource
	var sum int64
	for _, n := range orderChargeNames {
		if v := RupeesToPaise(numFromInterface(split[n.key])); v > 0 {
			sum += v
			out = append(out, einvoiceLineSource{Charge: n.label, Qty: 1, Gross: v, Rate: rate})
		}
	}
	if sum != total {
		return []einvoiceLineSource{{Charge: "Shipping charge", Qty: 1, Gross: total, Rate: rate}}
	}
	return out
}

// copyChargeSplit keeps the split beside the charge it explains.
func copyChargeSplit(from, to map[string]interface{}) {
	if split, ok := from["charge_split"].(map[string]interface{}); ok && len(split) > 0 {
		to["charge_split"] = split
	}
}

// codToCollect is what the courier takes at the door for a bill: the bill,
// less what the customer already paid. An order sent in two boxes has two
// bills, and the first uses up the money paid before the second does.
func codToCollect(schema, orderID, billID string, order map[string]interface{}, bill float64) (float64, error) {
	paid := numFromInterface(order["captured_amount"])
	if paid > 0 && billID != "" {
		var before float64
		err := db.DB.QueryRow(fmt.Sprintf(`
			SELECT COALESCE(sum((b.data->>'total_amount')::numeric), 0) FROM %s.documents b
			 WHERE b.doctype = 'OMSBill' AND b.deleted_at IS NULL AND b.status <> 'Cancelled' AND b.data->>'sales_order_id' = $1
			   AND (b.created_at, b.id) < (SELECT created_at, id FROM %s.documents WHERE id = $2)`, schema, schema), orderID, billID).Scan(&before)
		if err != nil {
			return 0, err
		}
		paid = max(paid-before, 0)
	}
	return max(round2(bill-paid), 0), nil
}

// parcelCOD is what the courier takes at the door for one parcel: what its bill
// leaves to pay, and nothing on a paid order. The label and the booking sent to
// the courier both ask here, so they never say different amounts.
func parcelCOD(schema string, order, booking map[string]interface{}) (float64, error) {
	if !strings.EqualFold(strField(order, "payment_status"), "COD") {
		return 0, nil
	}
	total, billID := round2(numFromInterface(order["total_amount"])+numFromInterface(order["shipping_charge"])), ""
	if id := courierDataString(booking, "shipping_package_id"); id != "" {
		p, err := loadShippingPackage(schema, id)
		if err != nil {
			return 0, err
		}
		if billID = p.OMSBillID; billID != "" {
			if total, err = omsBillTotal(schema, billID); err != nil {
				return 0, err
			}
		}
	}
	return codToCollect(schema, courierDataString(booking, "order_id"), billID, order, total)
}
