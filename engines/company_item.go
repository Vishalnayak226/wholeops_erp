// engines: company items - what the business buys for itself (laptops, tables, stationery), kept
// in their own master apart from the items it sells.

package engines

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"wholeops_erp/db"
)

// Item 672.1 (ask 672, the owner's "Compnany PO item master is completey diff.
// Those are complerted diff master sequence table it will have appreciation &
// depriciation"). A Company use PO used to pick from the Item master, where a
// laptop needed the item type "Fixed Asset" and stationery three stock-policy
// fields. A CompanyItem is its own record with its own number series (CI),
// and says only two things about itself:
//
//   - kind: Asset (each received unit becomes a fixed asset) or Used up (its
//     cost goes to an expense account at the receipt; it never enters stock);
//   - value_change, for an asset: it loses value (depreciation, by life or by
//     a yearly %), gains value (appreciation, a yearly %) or stays the same.
//
// Everything that turns a typed code into an item goes through
// ResolveItemBySKU (item_lookup.go), so a company item is answered there too,
// seen as the item the purchase, receipt, tax and expense code already
// understands (companyItemView). Nothing is stamped on the record, so the two
// can never disagree. An Item always wins over a company item of the same
// code, and neither may take the other's code.

const (
	CompanyItemDoctype = "CompanyItem"

	companyKindAsset  = "Asset"
	companyKindUsedUp = "Used up"

	valueLoses = "Loses value"
	valueGains = "Gains value"
	valueSame  = "Stays the same"

	codeCompanyItemRule = "MASTER-1712" // a company item's own fields do not fit together
	codeCompanyItemCode = "MASTER-1713" // its code belongs to the other master
)

// companyItemResidual is the share of its cost an asset is taken to be worth
// at the end of its life when only a yearly % is given: 5%, the Companies Act
// Schedule II ceiling. It turns the % into a life.
const companyItemResidual = 0.05

// companyItemView is a company item seen as an Item: the stored fields plus the
// item policy its kind means. It is a copy; the stored record is untouched.
func companyItemView(data map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(data)+6)
	for k, v := range data {
		out[k] = v
	}
	if a := strings.TrimSpace(strField(data, "expense_account_code")); a != "" {
		out["expense_account"] = a
	}
	if strField(data, "kind") == companyKindUsedUp {
		out["stock_tracking"] = policyLabel(StockNotTracked)
		out["accounting_treatment"] = policyLabel(AccountingExpense)
		out["commercial_class"] = policyLabel(ClassConsumable)
		out["sellability"] = policyLabel(SellNot)
		return out
	}
	out["item_type"] = ItemTypeFixedAsset
	return out
}

// itemMasters are the two masters a purchase line's code can name (672.5). A
// report, print or list that names a purchase line's item reads both.
const itemMasters = "('Item', 'CompanyItem')"

// fetchItemData is fetchDocData for a purchase line's code: the Item, or else
// the company item as an item (672.5).
func fetchItemData(tenantID, code string) (map[string]interface{}, string, error) {
	data, status, err := fetchDocData(tenantID, "Item", code)
	if !errors.Is(err, sql.ErrNoRows) || strings.TrimSpace(code) == "" {
		return data, status, err
	}
	if data, status, err = fetchDocData(tenantID, CompanyItemDoctype, code); err != nil {
		return nil, "", err
	}
	return companyItemView(data), status, nil
}

// lookupCompanyItem finds a live company item by its code or id, as an Item.
// ok is false when there is none.
func lookupCompanyItem(schema, sku string) (item *ResolvedItem, ok bool, err error) {
	var id, status, raw string
	err = db.DB.QueryRow(fmt.Sprintf(`SELECT id, status, data FROM %s.documents
		WHERE doctype = $2 AND deleted_at IS NULL AND (data->>'code' = $1 OR id = $1)
		ORDER BY CASE WHEN data->>'code' = $1 THEN 0 ELSE 1 END LIMIT 1`, schema), sku, CompanyItemDoctype).Scan(&id, &status, &raw)
	if err == sql.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	data := map[string]interface{}{}
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return nil, false, fmt.Errorf("company item '%s' has unreadable data: %v", sku, err)
	}
	return &ResolvedItem{ID: id, Status: status, Data: companyItemView(data), MatchedOn: "company_item", Company: true}, true, nil
}

// ResolveCatalogueItem is ResolveItemBySKU for the work that only the item
// catalogue has (a scheduled change, an assortment, a markdown, a store rule):
// a company item is refused there by name rather than quietly doing nothing.
func ResolveCatalogueItem(tenantID, sku string) (*ResolvedItem, error) {
	item, err := ResolveItemBySKU(tenantID, sku)
	if err == nil && item.Company {
		return nil, &ValidationError{Code: codeCompanyItemCode, Message: fmt.Sprintf("%s is a company item, not an item you sell.", sku)}
	}
	return item, err
}

// companyItemRefused is a company item's own-field refusal.
func companyItemRefused(field, format string, args ...interface{}) error {
	return &ValidationError{Code: codeCompanyItemRule, SubFor: field, Message: fmt.Sprintf(format, args...)}
}

// validateCompanyItemRules runs at ValidateDocument's shared exit, which the
// form, the API and a CSV import all pass.
// It also clears the fields its kind and value change do not use, so a figure
// left behind by a changed choice never drives a posting.
func validateCompanyItemRules(tenantID string, payload map[string]interface{}) error {
	code := strings.TrimSpace(strField(payload, "code"))
	if code != "" && !itemCodePattern.MatchString(code) {
		return &ValidationError{Code: "GLOBAL-0002", SubFor: "Code", Message: fmt.Sprintf(
			"Code %q may only contain letters, numbers, spaces, and . _ - /", code)}
	}
	if err := checkCodeIsNoAssetTag(tenantID, payload); err != nil {
		return err
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	if err := codeFreeOfOtherMaster(schema, "Item", code); err != nil {
		return err
	}
	if err := validateCompanyItemTax(payload); err != nil {
		return err
	}

	kind := strings.TrimSpace(strField(payload, "kind"))
	switch {
	case strings.EqualFold(kind, companyKindAsset):
		payload["kind"] = companyKindAsset
		delete(payload, "expense_account_code")
		return validateCompanyAssetValue(payload)
	case strings.EqualFold(kind, companyKindUsedUp):
		payload["kind"] = companyKindUsedUp
		for _, f := range []string{"value_change", "useful_life_years", "depreciation_rate", "appreciation_rate"} {
			delete(payload, f)
		}
		if a := strings.TrimSpace(strField(payload, "expense_account_code")); a != "" {
			accountType, err := validateGLAccountCodeInSchema(schema, a)
			if err != nil {
				return companyItemRefused("Expense account", "Account %s is not in the chart of accounts.", a)
			}
			if !strings.EqualFold(accountType, "Expense") {
				return companyItemRefused("Expense account", "Account %s is not an expense account.", a)
			}
		}
		return nil
	}
	return companyItemRefused("Kind", "Kind is Asset or Used up.")
}

// validateCompanyItemTax is the tax rule an Item follows (validateItemMasterRules):
// an HSN code always, a rate above 0 for a taxable item, none otherwise.
func validateCompanyItemTax(payload map[string]interface{}) error {
	hsn := NormalizeHSN(strField(payload, "hsn_code"))
	if hsn == "" {
		return &ValidationError{Code: "MASTER-0042", SubFor: "HSN Code", Message: "HSN Code is required on every company item: the purchase order needs it for GST."}
	}
	if !validHSN(hsn) {
		return &ValidationError{Code: "MASTER-0043", SubFor: "HSN Code", Message: fmt.Sprintf("HSN code %q must be 4, 6 or 8 digits", hsn)}
	}
	payload["hsn_code"] = hsn
	treatment, ok := NormalizeTaxTreatment(strField(payload, "tax_treatment"))
	if !ok {
		return &ValidationError{Code: "MASTER-0044", SubFor: "Tax Treatment", Message: fmt.Sprintf("Tax Treatment %q is not recognized", strField(payload, "tax_treatment"))}
	}
	rate := numFromInterface(payload["gst_rate"])
	if IsTaxableTreatment(treatment) && rate <= 0 {
		return &ValidationError{Code: "MASTER-0044", SubFor: "GST Rate (%)", Message: "GST Rate (%) must be above zero for a taxable company item. If it carries no GST, set its Tax Treatment."}
	}
	if !IsTaxableTreatment(treatment) && rate > 0 {
		return &ValidationError{Code: "MASTER-0044", SubFor: "GST Rate (%)", Message: fmt.Sprintf("A %s company item cannot carry a GST Rate (%%): set it to 0.", treatment)}
	}
	if _, text := payload["gst_rate"].(string); text {
		payload["gst_rate"] = rate // an upload may send "18"; every tax reader wants the number
	}
	return nil
}

// validateCompanyAssetValue checks how an asset's value moves: a loss needs a
// life or a yearly %, a gain needs its yearly %.
func validateCompanyAssetValue(payload map[string]interface{}) error {
	life, err := companyItemNumber(payload, "useful_life_years", "Life (years)", 100)
	if err != nil {
		return err
	}
	dep, err := companyItemNumber(payload, "depreciation_rate", "Depreciation (% a year)", 99.99)
	if err != nil {
		return err
	}
	app, err := companyItemNumber(payload, "appreciation_rate", "Appreciation (% a year)", 100)
	if err != nil {
		return err
	}
	change := strings.TrimSpace(strField(payload, "value_change"))
	switch {
	case change == "" || strings.EqualFold(change, valueLoses):
		payload["value_change"] = valueLoses
		delete(payload, "appreciation_rate")
		if life <= 0 && dep <= 0 {
			return companyItemRefused("Life (years)", "Give its life in years, or its depreciation %% a year.")
		}
	case strings.EqualFold(change, valueGains):
		payload["value_change"] = valueGains
		delete(payload, "useful_life_years")
		delete(payload, "depreciation_rate")
		if app <= 0 {
			return companyItemRefused("Appreciation (% a year)", "Give its appreciation %% a year.")
		}
	case strings.EqualFold(change, valueSame):
		payload["value_change"] = valueSame
		for _, f := range []string{"useful_life_years", "depreciation_rate", "appreciation_rate"} {
			delete(payload, f)
		}
	default:
		return companyItemRefused("Value over time", "Value over time is Loses value, Gains value or Stays the same.")
	}
	return nil
}

// companyItemNumber reads an optional figure, 0 when blank, and refuses one
// that is not a number, is negative or is above top. A blank or 0 is dropped
// from the record.
func companyItemNumber(payload map[string]interface{}, field, label string, top float64) (float64, error) {
	raw, there := payload[field]
	if !there || raw == nil || strings.TrimSpace(fmt.Sprint(raw)) == "" {
		delete(payload, field)
		return 0, nil
	}
	n, err := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(raw)), 64)
	if err != nil || math.IsNaN(n) || n < 0 || n > top {
		return 0, companyItemRefused(label, "%s must be a number from 0 to %g.", label, top)
	}
	if n == 0 {
		delete(payload, field)
	} else {
		payload[field] = n
	}
	return n, nil
}

// codeFreeOfOtherMaster keeps a code (or, for an Item, a barcode) out of the
// two masters at once: one typed code must never mean two things.
func codeFreeOfOtherMaster(schema, other, code string) error {
	if code == "" {
		return nil
	}
	match := `(data->>'code' = $2 OR id = $2)`
	if other == "Item" {
		match = `(data->>'code' = $2 OR data->>'barcode' = $2 OR id = $2)`
	}
	var id, name string
	err := db.DB.QueryRow(fmt.Sprintf(`SELECT id, COALESCE(data->>'name', '') FROM %s.documents
		WHERE doctype = $1 AND deleted_at IS NULL AND `+match+` LIMIT 1`, schema), other, code).Scan(&id, &name)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	what := "item"
	if other == CompanyItemDoctype {
		what = "company item"
	}
	return &ValidationError{Code: codeCompanyItemCode, SubFor: "Code", Message: fmt.Sprintf("%s is already the %s %q. Use another code.", code, what, firstNonEmpty(name, id))}
}

// companyItemCodeFree refuses a company item code an Item uses.
func companyItemCodeFree(tenantID, code string) error {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	return codeFreeOfOtherMaster(schema, "Item", strings.TrimSpace(code))
}

// itemCodeFreeOfCompanyItems refuses an Item's code or barcode that a company
// item uses.
func itemCodeFreeOfCompanyItems(tenantID string, item map[string]interface{}) error {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	for _, f := range []string{"code", "barcode"} {
		if err := codeFreeOfOtherMaster(schema, CompanyItemDoctype, strings.TrimSpace(strField(item, f))); err != nil {
			return err
		}
	}
	return nil
}

// companyItemLife is the life, in years, an asset of this company item is
// written off over: its own, or the years its yearly % takes to bring it down
// to 5% of its cost, 100 at most like a life that is typed.
func companyItemLife(life, ratePercent float64) float64 {
	if life > 0 || ratePercent <= 0 || ratePercent >= 100 {
		return life
	}
	return math.Min(100, math.Ceil(math.Log(companyItemResidual)/math.Log(1-ratePercent/100)))
}
