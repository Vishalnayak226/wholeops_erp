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
// Since 672.1 both are company items (company_item.go), a master of their own;
// an Item of either sort made before that is still accepted.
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
// by the status it is being saved with; a receipt, return or bill takes its
// PO's type (646.3).
func validateKindDocument(tenantID, doctype string, doc map[string]interface{}) error {
	if err := keepBudgetStampHonest(tenantID, doctype, doc); err != nil { // 646.8
		return err
	}
	if doctype != "PurchaseOrder" {
		inheritPOKind(tenantID, doctype, doc)
		return nil
	}
	if err := preparePODepartment(tenantID, doc); err != nil { // 646.4
		return err
	}
	return validatePOKindLines(tenantID, strField(doc, "status"), doc)
}

// Item 646.3 (ask 646, "seuqnce of po grn and to everything"): a Company use
// purchase is numbered in its own series end to end - requisition CPR, PO CPO
// (618.1), receipt CGRN and return CPRT - and its receipts, returns and bills
// carry the PO's type, so reports can keep company buying apart from trading.
// The type is read from the PO every time, never typed, so it cannot drift.

// companyUseSeries maps a purchase series to its Company use twin.
var companyUseSeries = map[string]string{"PR": "CPR", "PO": "CPO", "GRN": "CGRN", "PRT": "CPRT"}

// companyUseSeriesKey is the series a document of this type draws from.
func companyUseSeriesKey(base, kind string) string {
	if normalPOKind(kind) == poKindCompanyUse {
		if twin, ok := companyUseSeries[base]; ok {
			return twin
		}
	}
	return base
}

// poKindTakers are the documents that take their PO's type.
var poKindTakers = map[string]bool{"GRN": true, "PurchaseReturn": true, "VendorInvoice": true}

// inheritPOKind writes the PO's type on a receipt, return or bill: Company use
// is stamped, anything else clears a stale stamp. A document with no PO (goods
// before a PO, a hand-made bill) is left as it is.
func inheritPOKind(tenantID, doctype string, doc map[string]interface{}) {
	if !poKindTakers[doctype] || doc == nil {
		return
	}
	poRef := strings.TrimSpace(strField(doc, "po_id"))
	if poRef == "" {
		if grnRef := strings.TrimSpace(strField(doc, "grn_id")); grnRef != "" && doctype != "GRN" {
			poRef = strings.TrimSpace(sourceDocumentStore(tenantID, "GRN", grnRef, "po_id"))
		}
	}
	if poRef == "" {
		return
	}
	if normalPOKind(sourceDocumentStore(tenantID, "PurchaseOrder", poRef, "po_kind")) == poKindCompanyUse {
		doc["po_kind"] = poKindCompanyUse
		if dept := sourceDocumentStore(tenantID, "PurchaseOrder", poRef, "department"); dept != "" { // 646.4
			doc["department"] = dept
		}
	} else if _, stamped := doc["po_kind"]; stamped {
		delete(doc, "po_kind")
		delete(doc, "department")
	}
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
		it, errItem := ResolveItemBySKU(tenantID, sku)
		company := errItem == nil && it.Company // 672.2
		if company && strings.EqualFold(it.Status, "Inactive") {
			return &ValidationError{Code: codePOKindLine, Message: fmt.Sprintf("%s is switched off: make the company item Active to buy it", sku)}
		}
		if kind != poKindCompanyUse {
			if company {
				return &ValidationError{Code: codePOKindLine, Message: fmt.Sprintf("%s is a company item: buy it on a Company use %s", sku, what)}
			}
			if asset {
				return &ValidationError{Code: codePOKindLine, Message: fmt.Sprintf("%s is a Fixed Asset item: buy it on a Company use %s", sku, what)}
			}
			continue
		}
		if asset || company {
			continue
		}
		if policy, _, known := ItemPolicyForSKU(tenantID, sku); known && policy.Valuated() {
			return &ValidationError{Code: codePOKindLine, Message: fmt.Sprintf("%s is an item you sell: buy it on a Goods %s, or pick a company item", sku, what)}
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
