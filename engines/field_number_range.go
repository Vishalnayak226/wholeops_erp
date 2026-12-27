// Holds a typed percentage, price, limit or day count to a sane range on every save, so one slip
// (a GST rate of -5, an offer of 500% off) cannot reach a bill, a payslip or a due date (675.7).
package engines

import (
	"fmt"
	"strconv"
	"strings"
)

// numberRange is the lowest and highest number a field takes.
type numberRange struct{ lo, hi float64 }

var (
	percentRange = numberRange{0, 100}
	// Past ten lakh crore, a money value starts to lose its paise.
	moneyRange = numberRange{0, 1e13}
	dayRange   = numberRange{0, 36500}
	countRange = numberRange{0, 1e9}
)

// percentFields are shares of a whole wherever they appear. A percentage that may pass 100 or
// fall below 0 (markup, uplift, change) is not listed.
var percentFields = fieldSet(`gst_rate tax_rate tax_change_gst_rate rate_percent cess_percent
	pct percent pf_percent esi_percent fee_percent percent_off discount_pct order_discount_pct
	get_discount_pct under_delivery_pct sample_pct acceptance_pct fill_rate_target
	service_target clean_room_yield transfer_min_fill_pct min_fill_pct rebate_pct
	rebate_tier1_pct rebate_tier2_pct bill_price_tolerance_percent pareto_cutoff_pct
	batch_purity progress_billing_threshold`)

// workedOutPercents are results, not typed: a price above the usual one is a discount below 0.
var workedOutPercents = map[string]bool{"CompetitorPrice": true, "POSPriceOverride": true}

// typedNumberRanges is record type -> field -> range, for the numbers a person types. Figures
// that are signed by nature (stock moves, variances, temperatures) are not listed.
var typedNumberRanges = buildNumberRanges(map[string][3]string{ // money, days, counts and sizes
	"Asset":              {"cost gst_amount cwip_budget"},
	"CouponOnPurchase":   {"min_bill next_min_bill discount_value max_discount", "starts_after_days valid_days"},
	"CreditNote":         {"amount"},
	"Customer":           {"credit_limit"},
	"DebitNote":          {"amount gst_amount total_with_gst"},
	"EmployeeLoan":       {"principal_amount monthly_deduction"},
	"ExpenseCategory":    {"limit_per_claim"},
	"ExpenseClaim":       {"amount gst_amount"},
	"GateEntry":          {"", "", "parcels"},
	"GatePass":           {"", "", "package_count"},
	"Item":               {"sale_price mrp standard_cost floor_price", "shelf_life_days min_shelf_life_on_receipt_days min_shelf_life_on_pick_days", "weight volume purchase_unit_factor over_delivery_pct"},
	"Leave":              {"", "days"},
	"Offer":              {"discount_amount bundle_price min_bill_amount max_discount_amount offer_price budget_amount vendor_rate vendor_max_claim bonus_spend_step", "", "buy_qty get_qty bundle_qty min_qty gift_qty bonus_points"},
	"PaymentTerm":        {"", "net_days discount_days"},
	"PlanningPolicy":     {"", "lead_time_days review_days dead_days slow_days", "moq order_multiple display_floor holding_cost_pct"},
	"ProductFamily":      {"mrp purchase_rate"},
	"PurchaseOrder":      {"order_discount_amt freight_amount"},
	"ReorderPointConfig": {"", "lead_time_days", "order_multiple"},
	"RFQ":                {"", "", "quantity"},
	"SalaryRevision":     {"basic hra other_allowances pt_amount"},
	"SalaryStructure":    {"basic hra other_allowances pt_amount"},
	"SalesOrderLine":     {"unit_price", "", "qty bundle_component_qty bundle_quantity"},
	"TaxRegimeRule":      {"standard_deduction rebate_income_limit rebate_max"},
	"TaxSlab":            {"from_amount to_amount"},
	"TDSSection":         {"threshold_amount annual_threshold"},
	"Vendor":             {"credit_limit", "", "bill_weight_tolerance_g"},
	"VendorCreditNote":   {"amount gst_amount total_with_gst"},
	"VendorQuote":        {"quoted_price freight_amount subtotal tax_total landed_total", "lead_time_days"},
})

func fieldSet(names string) map[string]bool {
	out := map[string]bool{}
	for _, name := range strings.Fields(names) {
		out[name] = true
	}
	return out
}

func buildNumberRanges(byType map[string][3]string) map[string]map[string]numberRange {
	out := map[string]map[string]numberRange{}
	for doctype, groups := range byType {
		out[doctype] = map[string]numberRange{}
		for i, r := range []numberRange{moneyRange, dayRange, countRange} {
			for _, name := range strings.Fields(groups[i]) {
				out[doctype][name] = r
			}
		}
	}
	return out
}

// checkNumberRanges refuses a listed field's number outside its range.
func checkNumberRanges(doctype string, fields []FieldMeta, docData map[string]interface{}) error {
	for _, f := range fields {
		if f.Fieldtype != "Number" && f.Fieldtype != "Currency" {
			continue
		}
		if val, ok := docData[f.Fieldname]; ok && val != nil {
			if err := checkNumberRange(doctype, f, val); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkNumberRange(doctype string, f FieldMeta, val interface{}) error {
	r, listed := typedNumberRanges[doctype][f.Fieldname]
	if !listed {
		if !percentFields[f.Fieldname] || workedOutPercents[doctype] {
			return nil
		}
		r = percentRange
	}
	n, isFloat := val.(float64) // what a JSON body and an import row hold, so most saves
	var err error
	if !isFloat {
		n, err = strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(val)), 64)
	}
	if err != nil || (n >= r.lo && n <= r.hi) {
		return nil
	}
	message := fmt.Sprintf("%s can be at most %s", f.Label, strconv.FormatFloat(r.hi, 'f', -1, 64))
	if r == percentRange {
		message = fmt.Sprintf("%s must be from 0 to 100", f.Label)
	} else if n < r.lo {
		message = fmt.Sprintf("%s cannot be below 0", f.Label)
	}
	return &ValidationError{Code: "GLOBAL-0002", SubFor: f.Label, Message: message}
}
