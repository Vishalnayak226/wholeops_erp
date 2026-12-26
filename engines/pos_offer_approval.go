// offers: with "Offers need approval" on, a new offer or new terms on a live one wait for an approver.
package engines

import (
	"fmt"
	"strconv"
	"strings"
)

// SettingOfferApproval (663.6) is maker and checker for offers. The steps are
// the ones a coupon follows (termsApproval in voucher_rules.go): the till
// reads only Active offers, so one waiting as Draft or Pending Approval gives
// nothing.
const SettingOfferApproval = "crm.offer_approval"

var offerApproval = termsApproval{doctype: "Offer", word: "offer", on: OfferApprovalOn, change: offerTermsChange,
	fail: func(field, format string, args ...interface{}) error {
		return &ValidationError{Code: "POSOFF-0882", SubFor: field, Message: fmt.Sprintf(format, args...)}
	}}

func init() {
	RegisterSetting(SettingDefinition{Module: "CRM", Key: SettingOfferApproval, Label: "Offers need approval", Type: SettingTypeBool, Default: "false",
		Description: "On: a new offer, or a change to an offer's discount, items, limits or dates, waits as Draft for the Offer approval rule's approver (Settings > Approval Rules - set one first). Until then the till does not give it."})
	RegisterApprovalDecisionHook(offerApproval.doctype, false, offerApproval.decided)
}

// OfferApprovalOn reports the setting.
func OfferApprovalOn(tenantID string) bool { return GetSettingBool(tenantID, SettingOfferApproval) }

// offerTermFields are every field of an offer but its name and status, with
// the label an approver reads. A test holds the list to the form's fields.
var offerTermFields = []struct{ key, label string }{
	{"offer_type", "Type"}, {"scope", "Applies to"}, {"scope_value", "Items"}, {"discount_pct", "Discount %"},
	{"discount_amount", "Discount Rs"}, {"buy_qty", "Buy"}, {"get_qty", "Get"}, {"bundle_qty", "Bundle qty"},
	{"bundle_price", "Bundle price"}, {"min_bill_amount", "Min bill Rs"}, {"min_qty", "Min qty"},
	{"max_discount_amount", "Max discount Rs"}, {"coupon_code", "Coupon code"}, {"customer_tier", "Tier"},
	{"valid_from", "From"}, {"valid_to", "To"}, {"priority", "Priority"}, {"stackable", "With other offers"},
	{"gift_item", "Gift"}, {"gift_qty", "Gift qty"}, {"bonus_basis", "Bonus per"}, {"bonus_points", "Bonus points"},
	{"bonus_spend_step", "Per Rs spent"}, {"stores", "Stores"}, {"customer_tag", "Customer tag"},
	{"get_discount_pct", "Get % off"}, {"get_list", "Get items"}, {"slabs", "Slabs"}, {"offer_price", "Offer price"},
	{"combo_lists", "Combo lists"}, {"days", "Days"}, {"hour_from", "From time"}, {"hour_to", "To time"},
	{"exclude_list", "Exclude"}, {"max_uses", "Uses in total"}, {"max_uses_per_customer", "Uses per customer"},
	{"slab_basis", "Slab by"}, {"coupon_only", "Only with a coupon"}, {"offer_group", "Group"},
	{"discount_on", "% taken on"}, {"budget_amount", "Budget Rs"}, {"keep_margin_pct", "Keep margin %"},
	{"pay_modes", "Paid by"}, {"vendor", "Vendor"}, {"vendor_pays", "Vendor pays"}, {"vendor_rate", "Vendor's % or Rs"},
	{"vendor_max_claim", "Most the vendor pays Rs"},
}

// offerTermText is a term as it compares and as an approver reads it: 10 and
// "10.0" typed as numbers are one value, a blank is not a 0.
func offerTermText(v interface{}) string {
	switch n := v.(type) {
	case nil:
		return ""
	case float64:
		return strconv.FormatFloat(n, 'f', -1, 64)
	}
	return strings.TrimSpace(fmt.Sprint(v))
}

func offerTermSame(a, b interface{}) bool {
	x, y := offerTermText(a), offerTermText(b)
	if x == y {
		return true
	}
	_, numA := a.(float64)
	_, numB := b.(float64)
	if !numA && !numB { // two texts: a coupon code 010 is not 10
		return false
	}
	m, errA := strconv.ParseFloat(x, 64)
	n, errB := strconv.ParseFloat(y, 64)
	return errA == nil && errB == nil && m == n
}

// offerTermsChange is "Discount % 10 → 20 · Max discount Rs - → 1500", blank
// when no term changed.
func offerTermsChange(prior, payload map[string]interface{}) string {
	show := func(v interface{}) string {
		s := []rune(offerTermText(v))
		switch {
		case len(s) == 0:
			return "-"
		case len(s) > 60:
			return string(s[:60]) + "…"
		}
		return string(s)
	}
	var parts []string
	for _, f := range offerTermFields {
		if !offerTermSame(prior[f.key], payload[f.key]) {
			parts = append(parts, fmt.Sprintf("%s %s → %s", f.label, show(prior[f.key]), show(payload[f.key])))
		}
	}
	return strings.Join(parts, " · ")
}
