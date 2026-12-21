// engines: the Company use purchase order - laptops, furniture and office items, kept apart from stock buying.

package engines

import (
	"fmt"
	"strings"
)

// Item 618.1 (ask 618, the owner's "One PO ... for core company, One for
// asset/non asset like laptop table etc"): a PO's type (po_kind) is Goods
// (blank reads as Goods), Service, or Company use. A Company use PO buys what
// the business keeps or uses itself, never what it sells:
//   - Fixed Asset items - each received unit becomes a Draft asset
//     (engines/asset_items.go), then is capitalised and depreciated;
//   - items whose stock carries no value (stationery, pantry, a cheap chair) -
//     their cost books to the item's expense account at the goods receipt.
//
// It draws its number from its own series, CPO (documentNumberSeriesByDoctype),
// and has its own list page; the Purchase Orders list leaves it out.
//
// The line rule is checked once, at ValidateDocument's shared exit
// (validateKindDocument), which every PO save passes - the form and the API,
// a CSV import, and the engines that build a PO (Combine open requests, a
// drop-ship, Purchase to Store). A Company use PO refuses a stocked, valued
// item and a Goods PO refuses a Fixed Asset item. Only a new or Draft PO is
// checked (its own status), so an approved PO raised before the rule keeps
// moving.

const (
	poKindGoods      = "Goods"
	poKindCompanyUse = "Company use"

	codePOKindLine = "PURCHA-6180" // a line does not fit the PO's type
)

// POKindOf is a PO's type in its stored spelling, blank read as Goods.
func POKindOf(po map[string]interface{}) string {
	return normalPOKind(strField(po, "po_kind"))
}

// normalPOKind spells a PO type the one way the rest of the code compares.
func normalPOKind(kind string) string {
	k := strings.TrimSpace(kind)
	for _, known := range []string{poKindGoods, poKindService, poKindCompanyUse} {
		if strings.EqualFold(k, known) {
			return known
		}
	}
	if k == "" {
		return poKindGoods
	}
	return k
}

// POIsCompanyUse reports whether a PO's data is a Company use PO.
func POIsCompanyUse(po map[string]interface{}) bool {
	return POKindOf(po) == poKindCompanyUse
}

// poSeriesKey is the number series a PO of this type draws from, for the
// engines that number a PO themselves (a combined requisition, an RFQ award).
func poSeriesKey(kind string) string {
	if normalPOKind(kind) == poKindCompanyUse {
		return "CPO"
	}
	return "PO"
}

// validateKindDocument is the ValidateDocument hook: a PurchaseOrder is checked
// by the status it is being saved with.
func validateKindDocument(tenantID, doctype string, doc map[string]interface{}) error {
	if doctype != "PurchaseOrder" {
		return nil
	}
	return validatePOKindLines(tenantID, strField(doc, "status"), doc)
}

// validatePOKindLines refuses a line that does not fit the PO's type, on a new
// or Draft PO. An item code the catalogue does not know is left to the PO's
// own validation.
func validatePOKindLines(tenantID, priorStatus string, payload map[string]interface{}) error {
	if priorStatus != "" && priorStatus != "Draft" {
		return nil
	}
	kind := POKindOf(payload)
	if kind == poKindService {
		return nil
	}
	lines, err := parsePOLineMaps(strField(payload, "items"))
	if err != nil {
		return nil
	}
	return validateKindLines(tenantID, kind, "purchase order", lines)
}

// validateKindLines is the line rule for a PO or a requisition of this type.
func validateKindLines(tenantID, kind, what string, lines []map[string]interface{}) error {
	seen := map[string]bool{}
	for _, l := range lines {
		sku := strings.TrimSpace(strField(l, "sku"))
		if sku == "" || seen[sku] {
			continue
		}
		seen[sku] = true
		asset, _ := isFixedAssetSKU(tenantID, sku)
		if kind != poKindCompanyUse {
			if asset {
				return &ValidationError{Code: codePOKindLine, Message: fmt.Sprintf("%s is a Fixed Asset item: buy it on a Company use %s", sku, what)}
			}
			continue
		}
		if asset {
			continue
		}
		if policy, _, known := ItemPolicyForSKU(tenantID, sku); known && policy.Valuated() {
			return &ValidationError{Code: codePOKindLine, Message: fmt.Sprintf("%s is a stock item: buy it on a Goods %s, not a Company use one", sku, what)}
		}
	}
	return nil
}

// Item 618.2: a PurchaseRequisition carries the same po_kind (Goods or Company
// use), its lines follow the same rule, and every way it becomes a PO - Convert,
// Combine open requests, an RFQ awarded from it - makes a PO of that type,
// numbered from that type's series. Combine never puts the two on one PO.

// requisitionPOKind is the type of the PO a requisition becomes.
func requisitionPOKind(tenantID, requisitionID string) string {
	if strings.TrimSpace(requisitionID) == "" {
		return poKindGoods
	}
	d, _, err := fetchDocData(tenantID, "PurchaseRequisition", requisitionID)
	if err != nil {
		return poKindGoods
	}
	return POKindOf(d)
}

// stampPOKind writes a Company use type on a PO an engine builds; a Goods PO is
// left with no type, as every engine-made PO was before.
func stampPOKind(po map[string]interface{}, kind string) {
	if normalPOKind(kind) == poKindCompanyUse {
		po["po_kind"] = poKindCompanyUse
	}
}
