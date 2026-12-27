// Stops one badly saved value from breaking a report for everyone (660.2).
//
// Reports read a record's JSON with SQL casts, such as
// (data->>'amount')::numeric. One stored value that is not a number fails the
// whole query, for every user. A declared Number or Date field is checked when
// it is saved; a key the form does not declare was not checked at all. This
// file checks those keys at the same shared point (validateDocumentWith), so
// the form, the API and a CSV import agree. TestEveryCastFieldIsGuarded reads
// the SQL and fails when a new cast names a field missing from castFields.
package engines

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// castFields names every record field a query casts, by what it casts to.
var castFields = buildCastFields(map[string]string{
	"number": `accepted_value ai_cost_usd ai_tokens ai_tokens_in ai_tokens_out amount amount_paid approved_qty
		capacity charge_gst charge_net close_round commit_created commit_updated competitor_price completeness_score
		cost counted_qty days duration_ms expected_amount facility_code factor failed failed_qty failed_rows
		grand_total gross_amount gross_pay gst_amount gst_rate handling_rate_per_task held_qty igst invoice_amount
		invoice_amount_difference itc_blocked_amount item_discount lead_time_days manual_discount_pct max_amount
		max_concurrent_appointments max_stock_qty max_uses max_volume max_weight min_margin_pct min_order_qty mrp
		net_amount net_pay num_slots occurrences offer_discount order_multiple outstanding_amount parcels passed_qty
		pct pick_sequence planned_amount points points_value priority processed progress_done progress_total
		putaway_sequence qty quantity quoted_price rate reading receipt_cost_paise received_qty recognized_months
		resulting_available round row_count safety_stock_qty sale_price sample_size scanned_carton_count sequence
		settled_amount shipping_charge shortfall_qty slot_no sort_order source_cost_paise spread_paise standard_cost
		storage_rate_per_unit_per_day success_rows suggested_qty system_qty tax_rate tds_deduction term_months
		total_amount total_refund_eligible total_sale_price total_tax unit_price used_count variance variance_amount
		version_no volume weight weight_kg`,
	"date": `business_date date_of_anniversary date_of_birth due_date end_date expense_date expiry_date sla_due_date
		start_date txn_date valid_from valid_to`,
	"time": `accepted_at applied_at commit_lease_until decided_at dispatched_at due_at last_run_at received_at reviewed_at`,
	"bool": `applied each`,
})

// castDataFields are declared as plain text on their form but still cast.
var castDataFields = map[string]bool{
	"ProductMedia.expiry_date":    true,
	"ProductContent.sla_due_date": true,
	"AccountingException.due_at":  true,
}

func buildCastFields(byKind map[string]string) map[string]string {
	out := map[string]string{}
	for kind, names := range byKind {
		for _, name := range strings.Fields(names) {
			out[name] = kind
		}
	}
	return out
}

var castTimePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}([T ]\d{2}:\d{2}(:\d{2}(\.\d+)?)?\s*(Z|[+-]\d{2}(:?\d{2})?)?)?$`)

// castable reports whether PostgreSQL can read the text as that kind.
func castable(kind, s string) bool {
	switch kind {
	case "number":
		return isPlainNumber(s)
	case "bool":
		switch strings.ToLower(s) {
		case "true", "false", "t", "f", "yes", "no", "y", "n", "on", "off", "1", "0":
			return true
		}
		return false
	case "date", "time":
		if !castTimePattern.MatchString(s) {
			return false
		}
		if _, err := time.Parse("2006-01-02", s[:10]); err != nil {
			return false
		}
		if len(s) < 16 {
			return true
		}
		_, err := time.Parse("15:04", s[11:16])
		return err == nil
	}
	return true
}

// guardStoredShapes checks and tidies what a later cast or join will read:
//   - a blank number is stored as no value, as the form sends it;
//   - an undeclared key some query casts must hold that kind of value;
//   - an identifier or a link is text: 8901234567890 sent as a JSON number
//     keeps its digits, and a list or an object is refused;
//   - no text field holds an object (675.7); it showed as "[object Object]".
func guardStoredShapes(doctype string, fields []FieldMeta, docData map[string]interface{}) error {
	declared := make(map[string]bool, len(fields))
	for _, f := range fields {
		if !castDataFields[doctype+"."+f.Fieldname] {
			declared[f.Fieldname] = true
		}
		val, ok := docData[f.Fieldname]
		if !ok || val == nil {
			continue
		}
		switch f.Fieldtype {
		case "Number", "Currency":
			if s, isText := val.(string); isText && strings.TrimSpace(s) == "" {
				docData[f.Fieldname] = nil
			}
		case "Link", "Data", "Text":
			if _, isText := val.(string); isText {
				continue // already text; skips the name check on every import cell
			}
			if _, isObject := val.(map[string]interface{}); !isObject && f.Fieldtype != "Link" && !IsIdentifierField(f.Fieldname) {
				continue
			}
			switch val.(type) {
			case map[string]interface{}, []interface{}:
				return &ValidationError{Code: "GLOBAL-0002", SubFor: f.Label, Message: fmt.Sprintf("Field %q must be a single value", f.Label)}
			}
			docData[f.Fieldname] = plainIdentifier(val)
		}
	}
	for name, val := range docData {
		kind := castFields[name]
		if kind == "" || declared[name] || val == nil {
			continue
		}
		s := strings.TrimSpace(fmt.Sprintf("%v", val))
		if s == "" {
			docData[name] = nil
			continue
		}
		if f, isNum := val.(float64); isNum && kind == "number" && !math.IsNaN(f) && !math.IsInf(f, 0) {
			continue
		}
		if !castable(kind, s) {
			return &ValidationError{Code: "GLOBAL-0002", SubFor: name, Message: fmt.Sprintf("%s must be a valid %s", name, map[string]string{"number": "number", "date": "date", "time": "date and time", "bool": "true or false"}[kind])}
		}
	}
	return nil
}

// plainIdentifier turns a code sent as a JSON number into its digits; %v would
// print 8901234567890 as 8.90123456789e+12.
func plainIdentifier(v interface{}) interface{} {
	if f, ok := v.(float64); ok {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	return v
}
