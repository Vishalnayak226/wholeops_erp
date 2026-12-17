// engines: a price list says whether its rates include GST, and every reader converts them the same way.

package engines

import (
	"fmt"
	"strings"
	"wholeops_erp/db"

	"github.com/lib/pq"
)

// 556.16: the till, the store app, Shopify, the marketplaces, an order and a
// quote sell at a rate with GST inside; a Sales Invoice, Make and bill and a
// memo bill add GST on top of theirs; a purchase order says which it does. A
// Price List Version's "Rates include GST" (rates_include_gst) says what its
// own rates are, and the reader that works the other way converts. Blank: the
// rate is used as it stands, as it always was.

// gstDiffers is whether a list that says this must be converted for a reader
// that works with GST inside (withGST) or on top.
func gstDiffers(says string, withGST bool) bool {
	says = strings.ToLower(strings.TrimSpace(says))
	return says == "no" && withGST || says == "yes" && !withGST
}

func priceAtGST(price, gstRate float64, withGST bool) float64 {
	if withGST {
		return round2(price * (1 + gstRate/100))
	}
	return round2(price / (1 + gstRate/100))
}

// priceWithGSTAs is a listed price with GST inside (withGST) or before it. An
// item with no HSN or GST rate cannot be converted, and the error says so.
func priceWithGSTAs(tenantID, sku, says string, price float64, withGST bool) (float64, error) {
	if price <= 0 || !gstDiffers(says, withGST) {
		return price, nil
	}
	tax, err := GetItemTaxInfo(tenantID, sku)
	if err != nil {
		return 0, err
	}
	return priceAtGST(price, tax.GSTRate, withGST), nil
}

// purchasePriceAs is priceWithGSTAs for a vendor's price: the GST rate is the
// one the purchase line will carry, which may go by its price (148.42).
func purchasePriceAs(tenantID, sku, says string, price float64, withGST bool) (float64, error) {
	if price <= 0 || !gstDiffers(says, withGST) {
		return price, nil
	}
	tax, err := GetItemTaxInfo(tenantID, sku)
	if err != nil {
		return 0, err
	}
	if !tax.Taxable() {
		return price, nil
	}
	first := priceAtGST(price, bandedGSTRate(tenantID, tax.HSNCode, price, tax.GSTRate), withGST)
	return priceAtGST(price, bandedGSTRate(tenantID, tax.HSNCode, first, tax.GSTRate), withGST), nil
}

// pricesWithGST adds each item's GST to a whole list, reading the items once.
// An item whose GST is not set up is left out, as if the list did not price
// it: a price without its GST must never be sold at.
func pricesWithGST(tenantID string, prices map[string]float64) (map[string]float64, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	skus := make([]string, 0, len(prices))
	for sku := range prices {
		skus = append(skus, sku)
	}
	out, byID := make(map[string]float64, len(prices)), map[string]float64{}
	err = scanRows(db.DB, fmt.Sprintf(`
		SELECT id, COALESCE(data->>'code', ''), data FROM %s.documents
		 WHERE doctype = 'Item' AND deleted_at IS NULL AND (data->>'code' = ANY($1) OR id = ANY($1))`, schema),
		func(scan func(...interface{}) error) error {
			var id, code string
			var raw []byte
			if err := scan(&id, &code, &raw); err != nil {
				return err
			}
			tax, err := itemTaxOf(code, couponJSONMap(raw))
			if err != nil {
				return nil
			}
			if p, listed := prices[code]; listed {
				out[code] = priceAtGST(p, tax.GSTRate, true)
			}
			if p, listed := prices[id]; listed {
				byID[id] = priceAtGST(p, tax.GSTRate, true)
			}
			return nil
		}, pq.Array(skus))
	for id, p := range byID { // the code wins over another item's id
		if _, seen := out[id]; !seen {
			out[id] = p
		}
	}
	return out, err
}
