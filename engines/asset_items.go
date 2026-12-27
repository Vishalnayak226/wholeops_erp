// engines: non-sellable asset records kept in Fixed Assets for custody and depreciation, not in
// the product catalogue.

package engines

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"wholeops_erp/db"
)

// Stage 57.8 (user decision 2026-10-06): non-sellable asset records belong
// in the Fixed Assets module (custody, depreciation) and must never appear in
// POS, sales, OMS or sellable stock.
//
// An Item whose item_type is "Fixed Asset" can be bought on a PO like any
// other Item. When its GRN posts, the accepted units do not enter stock or
// 1200 Inventory: each unit becomes a Draft Asset (PostGRNReceiptWithQC ->
// createAssetsFromReceipt), which is capitalised, depreciated, transferred
// and disposed in the existing Fixed Assets module. Capitalisation books
// Dr 1400 / Cr 2100, exactly as a hand-entered asset always has.
//
// "Never sellable" is enforced once, by RejectNonSellableItem, at the sale-
// side choke points: ComputeGSTForLines (every sale-side tax computation -
// POS quote/checkout, order and pack invoices, customer returns) and
// validateOrderChain (every OMS order, create and hold release). Picking needs
// an order line and stock, and a Fixed Asset item has neither.

// ItemTypeFixedAsset is the Item.item_type value for a non-sellable asset.
const ItemTypeFixedAsset = "Fixed Asset"

// IsFixedAssetItem reports whether an Item's type is a fixed-asset type. Since
// Stage 60.3 that is the ItemType record's "Fixed Asset" flag, so a tenant may
// define its own asset types; "Fixed Asset" itself keeps its meaning even with
// no ItemType record (builtInItemTypeRules).
func IsFixedAssetItem(tenantID string, data map[string]interface{}) bool {
	return ItemTypeRulesFor(tenantID, ItemTypeName(data)).FixedAsset
}

// RejectNonSellableItem refuses a sale-side line for a Fixed Asset item, a
// company item (672.1) or an asset's own tag. An unknown SKU is left to the
// caller's own not-found handling.
func RejectNonSellableItem(tenantID, sku string) error {
	item, err := ResolveItemBySKU(tenantID, sku)
	if errors.Is(err, ErrItemNotFound) {
		return AssetTagRefusal(err) // 646.12: an asset's tag is refused, not unknown
	}
	if err != nil {
		return err
	}
	if IsFixedAssetItem(tenantID, item.Data) {
		return &ValidationError{Code: "ASSET-0273", Message: fmt.Sprintf(
			"item %s is a fixed asset, not stock for sale - it cannot be sold, ordered or invoiced", sku)}
	}
	if item.Company { // 672.1: stationery is no more for sale than a laptop
		return &ValidationError{Code: "ASSET-0273", Message: fmt.Sprintf(
			"item %s is a company item, not stock for sale - it cannot be sold, ordered or invoiced", sku)}
	}
	return nil
}

// isFixedAssetSKU is RejectNonSellableItem's read for the receiving path,
// which needs a yes/no rather than a refusal.
func isFixedAssetSKU(tenantID, sku string) (bool, error) {
	item, err := ResolveItemBySKU(tenantID, sku)
	if errors.Is(err, ErrItemNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return IsFixedAssetItem(tenantID, item.Data), nil
}

// assetReceiptLine is one GRN line of a Fixed Asset item.
type assetReceiptLine struct {
	SKU      string
	Accepted int
	Serials  []string
}

// createAssetsFromReceipt raises one Draft Asset per accepted unit, costed at
// the GRN's PO ex-GST rate (the figure the GRN would have put into 1200 for a
// stock item). Useful life is left for the Fixed Assets screen to ask for at
// Capitalise. 672.3: a company item already says how its assets lose or gain
// value, so its asset is capitalised here, with no one's help; one that cannot
// post (a closed month, no cost) stays Draft and the monthly run tries again.
// Returns the asset ids raised.
func createAssetsFromReceipt(tenantID, schema, grnID, locationCode, userID string, lines []assetReceiptLine) ([]string, error) {
	poID := grnPurchaseOrderID(schema, grnID)
	vendor := grnVendor(schema, grnID)
	department := "" // 646.4: the asset belongs to the department the PO bought it for
	if poID != "" {
		if po, _, err := fetchDocData(tenantID, "PurchaseOrder", poID); err == nil {
			vendor = firstNonEmpty(vendor, strField(po, "vendor"))
			department = strField(po, "department")
		}
	}
	today := BusinessToday()
	var ids, company []string
	for _, l := range lines {
		cost := 0.0
		if paise, ok := resolvePOBaseUnitCostPaise(tenantID, poID, l.SKU); ok {
			cost = PaiseToRupees(paise)
		}
		gst, gstRate, itc := assetGSTAtReceipt(tenantID, poID, l.SKU) // 646.15
		category, isCompanyItem := "", false
		if item, err := ResolveItemBySKU(tenantID, l.SKU); err == nil {
			isCompanyItem = item.Company
			category = strField(item.Data, "category")
			if category == "" {
				category = strField(item.Data, "name")
			}
		}
		for i := 0; i < l.Accepted; i++ {
			id, err := GenerateSequence(tenantID, "AST", locationCode, documentFinancialYear(time.Now()))
			if err != nil {
				return ids, fmt.Errorf("could not number the asset for %s: %w", l.SKU, err)
			}
			data := map[string]interface{}{
				"code": id, "category": category, "vendor": vendor, "acquisition_date": today,
				"cost": math.Round(cost*100) / 100, "location": locationCode,
				"item_code": l.SKU, "source_grn": grnID, "source_po": poID,
			}
			if department != "" {
				data["department"] = department
			}
			if gst > 0 {
				data["gst_amount"], data["gst_rate"], data["itc"], data["gst_in_bill"] = gst, gstRate, itc, itc
			}
			if i < len(l.Serials) {
				data["serial_number"] = l.Serials[i]
			}
			if isCompanyItem { // a Draft shows its plan until it posts
				if _, err := stampCompanyItemValue(tenantID, data); err != nil {
					return ids, fmt.Errorf("could not read company item %s: %w", l.SKU, err)
				}
			}
			raw, err := json.Marshal(data)
			if err != nil {
				return ids, err
			}
			if _, err := db.DB.Exec(fmt.Sprintf(
				`INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1, 'Asset', $2, 'Draft', $3)`, schema),
				id, raw, userID); err != nil {
				return ids, fmt.Errorf("could not raise the asset for %s: %v", l.SKU, err)
			}
			ids = append(ids, id)
			if isCompanyItem {
				company = append(company, id)
			}
		}
	}
	if len(ids) > 0 {
		LogAuditEvent(tenantID, userID, "ASSET_FROM_GRN", "SUCCESS", fmt.Sprintf("GRN %s raised %d asset(s): %s", grnID, len(ids), strings.Join(ids, ", ")))
	}
	for _, id := range company {
		if err := CapitalizeAssetWithGST(tenantID, id, 0, AssetGSTInput{Actor: userID}); err != nil {
			LogSystemError(tenantID, "", "WARN", "createAssetsFromReceipt", fmt.Sprintf("asset %s of GRN %s is not on the books yet: %v", id, grnID, err), "")
		}
	}
	return ids, nil
}
