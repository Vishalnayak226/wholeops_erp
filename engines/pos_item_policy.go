// engines: the till's item-policy checks on each line.

package engines

import (
	"fmt"
	"sort"
	"strings"
)

// Stage 72.2 / 72.7: the till's item-policy checks, run from ResolvePOSQuote -
// the one place the cashier's screen, checkout and the price-override command
// all price a cart - so no path can bill around them.

// posSellabilityGate refuses an item that may not be billed as merchandise
// (blueprint 14.1, ITM-003): a Not sellable item (packaging, consumables, a
// fixed asset) or a stored-value item, which is issued only through Gift
// Card -> Issue. Each refused attempt is logged once per cart (UAT-28).
func posSellabilityGate(tenantID, cartNumber, location, sku string, item map[string]interface{}, policy ItemPolicy) error {
	// Stage 130.9 (72.D a): an item waiting for its release approval.
	if err := itemReleaseGate(item, sku); err != nil {
		return err
	}
	// Stage 130.9 (72.D d): an item this store does not sell.
	if err := storeSellGate(tenantID, location, sku, item); err != nil {
		logPOSPolicyAttempt(tenantID, cartNumber, location, sku, ItemExceptionNotSellable, "POSOFF-1304", err.Error())
		return err
	}
	if err := assortmentSaleGate(tenantID, cartNumber, location, sku, item); err != nil {
		return err
	}
	var code, msg string
	name := posLineLabel(item, sku)
	switch policy.Sellability {
	case SellNot:
		// A fixed asset keeps its own, more specific refusal (ASSET-0273, Stage 57.8).
		if policy.Class == ClassFixedAsset || policy.Accounting == AccountingFixedAsset {
			if err := RejectNonSellableItem(tenantID, sku); err != nil {
				return err
			}
		}
		code = "POSOFF-0411"
		msg = fmt.Sprintf("%s is not sold at the till (%s, Sellability: Not sellable)", name, policyLabel(policy.Class))
		if policy.Consumption == ConsumeAutoBackflush {
			msg += " - it is taken out of stock automatically with the sale; use Packaging to change it"
		}
	case SellStoredValueOnly:
		code = "POSOFF-0413"
		msg = fmt.Sprintf("%s is a stored-value item - issue it with Gift Card -> Issue, not as a bill line", name)
	default:
		return nil
	}
	logPOSPolicyAttempt(tenantID, cartNumber, location, sku, ItemExceptionNotSellable, code, msg)
	return &ValidationError{Code: code, SubFor: sku, Message: msg}
}

func logPOSPolicyAttempt(tenantID, cartNumber, location, sku, processType, code, msg string) {
	RecordItemException(tenantID, ItemExceptionInput{
		ProcessType: processType, SourceDoctype: "POSCart", SourceID: cartNumber,
		SKU: sku, Location: location, Code: code, Message: msg, Qty: 1,
		Status:   ItemExceptionStatusLogged,
		DedupKey: "pos-attempt|" + cartNumber + "|" + strings.ToLower(sku) + "|" + code,
	})
}

// saleIssue is what one sold line takes out of stock and what it costs.
type saleIssue struct {
	stock        []interface{} // ledger lines, negative qty
	handled      bool          // false: an ordinary line, costed by the caller as before
	costPaise    int64         // whole line, not per unit
	costResolved bool
	giftAccount  string // set: the cost is a promotional expense, not COGS
	// costLine is a handled line's record in sale_costs (Stage 148.1): what the sale
	// booked for it, so its return comes back at that and not today's rate.
	costLine saleCostLine
}

// saleStockIssue applies the item's policy to a sold line (Stage 72.9-72.11):
//
//   - a Virtual Product Bundle issues its components, costed at theirs;
//   - a not-tracked item (service, non-stock) issues nothing and costs nothing;
//   - a non-valuated item issues its quantity at no cost - it was expensed when
//     received;
//   - a promo-only gift issues normally, and its cost is booked to the gift
//     profile's expense account (5170 by default) instead of COGS;
//   - everything else is the ordinary line the caller always costed.
func saleStockIssue(tenantID, sku string, qty int) saleIssue {
	if bundle, found, err := loadActiveProductBundle(tenantID, sku); err == nil && found && bundle.FulfillmentMode == "Virtual" && len(bundle.Components) > 0 {
		out := saleIssue{handled: true, costResolved: true, costLine: saleCostLine{SKU: sku, Qty: qty, Source: costSourceNone}}
		for _, c := range bundle.Components {
			childQty := c.Quantity * qty
			if childQty <= 0 {
				continue
			}
			policy, _, known := ItemPolicyForSKU(tenantID, c.SKU)
			if known && !policy.Tracked() {
				continue
			}
			out.stock = append(out.stock, map[string]interface{}{"sku": c.SKU, "qty": -childQty})
			if known && !policy.Valuated() {
				out.costLine.addPart(saleCostLine{SKU: c.SKU, Qty: childQty, Source: costSourceNone})
				continue
			}
			unit, ok := ResolveQuoteUnitCostPaise(tenantID, c.SKU)
			if !ok {
				out.costResolved = false
			}
			out.costPaise += unit * int64(childQty)
			out.costLine.addPart(newSaleCostLine(tenantID, c.SKU, childQty, unit, nil, ""))
		}
		return out
	}
	policy, _, known := ItemPolicyForSKU(tenantID, sku)
	line := []interface{}{map[string]interface{}{"sku": sku, "qty": -qty}}
	if !known {
		return saleIssue{stock: line}
	}
	nothing := saleCostLine{SKU: sku, Qty: qty, Source: costSourceNone}
	switch {
	case !policy.Tracked():
		return saleIssue{handled: true, costResolved: true, costLine: nothing}
	case !policy.Valuated():
		return saleIssue{stock: line, handled: true, costResolved: true, costLine: nothing}
	case policy.Sellability == SellPromoOnly:
		unit, ok := ResolveQuoteUnitCostPaise(tenantID, sku)
		return saleIssue{stock: line, handled: true, costPaise: unit * int64(qty), costResolved: ok, giftAccount: policy.ExpenseAccount,
			costLine: newSaleCostLine(tenantID, sku, qty, unit, nil, "")}
	}
	return saleIssue{stock: line}
}

func sortedPaiseKeys(m map[string]int64) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// posLineLabel names a line as "Name (SKU)" - the till finds the line a
// refusal is about by the SKU in brackets.
func posLineLabel(item map[string]interface{}, sku string) string {
	name := itemLabel(item, sku)
	if strings.EqualFold(name, sku) {
		return "(" + sku + ")"
	}
	return name + " (" + sku + ")"
}
