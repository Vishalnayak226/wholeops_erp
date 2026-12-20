// engines: which report and dashboard columns a role does not see - vendor names, cost price, customer details.

package engines

import (
	"regexp"
	"strings"
)

// 593.4 (owner, 2026-12-19: "Want to protet sensitive data as well like
// vendor name cost price & customer detail. If i disable that all report that
// user can't see ... use & admin report colum & dashboard look auto diff").
// Decided with the owner the same day: set per role only; a hidden kind's
// columns are removed, not shown as •••; everything starts shown.
//
// Each kind is a setting naming the roles it is hidden from
// (reports.hide_data.<kind>, comma-separated; blank, the default, hides it
// from nobody). Full-access roles always see everything. The cut runs where
// every report and dashboard figure already passes:
//
//	report run (screen, exports, scheduled, tiles, digests, Ask): RunReportContext
//	report with control totals (it runs as Super Admin):         RunReportWithControlTotals
//	drill-down:                                                  RunReportDrillDownContext
//	report catalog (columns and filters the screen offers):      HideReportDataInCatalog
//	dashboard datasets (fields offered, and every query):        ListDashboardDatasets, RunDatasetQuery
//
// A column is sorted into a kind by its key and its label; a contact column
// (phone, email, address, GSTIN) goes with the report's party, so a vendor
// list's phone is a vendor detail and a customer list's a customer detail.
// The fixed Sensitive masking (20.39) and contact masking (101.1.4) still run
// as before; this only takes away more.

// The kinds of data a role can be kept from.
const (
	HiddenDataVendor   = "vendor"
	HiddenDataCost     = "cost"
	HiddenDataCustomer = "customer"
)

// SettingHideDataPrefix + a kind is the roles that kind is hidden from.
const SettingHideDataPrefix = "reports.hide_data."

// HiddenDataKinds is the kinds in the order the Roles screen shows them.
var HiddenDataKinds = []struct{ Kind, Label string }{
	{HiddenDataVendor, "Vendor names"},
	{HiddenDataCost, "Cost price"},
	{HiddenDataCustomer, "Customer details"},
}

// HiddenData is what one role may not see.
type HiddenData struct{ Vendor, Cost, Customer bool }

func (h HiddenData) any() bool { return h.Vendor || h.Cost || h.Customer }

// RoleHiddenData reads the three settings for role.
func RoleHiddenData(tenantID, role string) HiddenData {
	if strings.TrimSpace(role) == "" || HasFullAccess(role) {
		return HiddenData{}
	}
	in := func(kind string) bool {
		roles := settingList(tenantID, SettingHideDataPrefix+kind)
		return containsFold(roles, role) || containsFold(roles, CanonicalRole(role))
	}
	return HiddenData{Vendor: in(HiddenDataVendor), Cost: in(HiddenDataCost), Customer: in(HiddenDataCustomer)}
}

func keySet(keys ...string) map[string]bool {
	m := make(map[string]bool, len(keys))
	for _, k := range keys {
		m[k] = true
	}
	return m
}

var (
	hiddenVendorKeys = keySet("vendor", "vendor_id", "vendor_code", "vendor_name", "vendor_gstin", "vendor_phone", "vendor_email",
		"supplier", "supplier_id", "supplier_code", "supplier_name", "supplier_gstin", "prev_vendor", "preferred_vendor", "default_vendor")
	hiddenCustomerKeys = keySet("customer", "customer_id", "customer_code", "customer_name", "customer_phone", "customer_mobile",
		"customer_email", "customer_gstin", "customer_address", "shipping_address", "billing_address", "buyer_name")
	hiddenContactKeys = keySet("phone", "mobile", "email", "address", "gstin", "whatsapp", "contact", "contact_name", "contact_person")
	hiddenCostKeys    = keySet("cost", "unit_cost", "cost_price", "avg_cost", "average_cost", "standard_cost", "standard_cost_total",
		"actual_cost", "landed_cost", "valuation", "valuation_rate", "po_rate", "purchase_price", "purchase_rate", "purchase_value",
		"cogs", "cogs_posted", "margin", "margin_pct", "gross_margin", "gross_margin_pct", "gross_profit", "markup", "markup_pct",
		"labor_cost", "labour_cost", "material_value", "short_cost", "over_cost", "cost_per_piece", "cost_per_output", "cost_value")
	hiddenVendorLabels   = keySet("vendor", "supplier", "vendor name", "supplier name")
	hiddenCustomerLabels = keySet("customer", "customer name")
	// A label naming cost, margin or profit is a cost column; a cost centre,
	// a cost type and advertising's cost per click are not cost price.
	hiddenCostWord    = regexp.MustCompile(`(?i)\b(cost|costs|margin|cogs|gross profit|markup|buying price|purchase price)\b`)
	hiddenNotCostWord = regexp.MustCompile(`(?i)cost cent|cost type|cost per (click|lead|1,000|buying customer)`)
)

func isVendorField(key, label string) bool {
	return hiddenVendorKeys[key] || hiddenVendorLabels[strings.ToLower(strings.TrimSpace(label))]
}

func isCustomerField(key, label string) bool {
	return hiddenCustomerKeys[key] || hiddenCustomerLabels[strings.ToLower(strings.TrimSpace(label))]
}

func isCostField(key, label string) bool {
	if hiddenCostKeys[key] {
		return true
	}
	return label != "" && hiddenCostWord.MatchString(label) && !hiddenNotCostWord.MatchString(label) && !strings.Contains(key, "cost_center")
}

// reportHide is one role's cut of one report: nil when nothing is hidden.
type reportHide struct {
	h                          HiddenData
	vendorParty, customerParty bool
	cols                       map[string]bool // the report's own columns taken away
}

// reportHideFor works out the cut for role over d's columns.
func reportHideFor(tenantID, role string, d ReportDefinition) *reportHide {
	h := RoleHiddenData(tenantID, role)
	if !h.any() {
		return nil
	}
	return newReportHide(h, d.Columns)
}

func newReportHide(h HiddenData, columns []ReportColumn) *reportHide {
	x := &reportHide{h: h, cols: map[string]bool{}}
	for _, c := range columns {
		x.vendorParty = x.vendorParty || isVendorField(c.Key, c.Label)
		x.customerParty = x.customerParty || isCustomerField(c.Key, c.Label)
	}
	for _, c := range columns {
		if x.hides(c.Key, c.Label, x.vendorParty, x.customerParty) {
			x.cols[c.Key] = true
			if c.Type == "doclink" { // 148.34: the link's own keys go with it
				x.cols[c.Key+"_doctype"], x.cols[c.Key+"_id"] = true, true
			}
		}
	}
	return x
}

func (x *reportHide) hides(key, label string, vendorParty, customerParty bool) bool {
	switch {
	case x.h.Vendor && (isVendorField(key, label) || (vendorParty && hiddenContactKeys[key])):
		return true
	case x.h.Customer && (isCustomerField(key, label) || (customerParty && hiddenContactKeys[key])):
		return true
	case x.h.Cost && isCostField(key, label):
		return true
	}
	return false
}

// columns is cols without the hidden ones.
func (x *reportHide) columns(cols []ReportColumn) []ReportColumn {
	if x == nil {
		return cols
	}
	out := make([]ReportColumn, 0, len(cols))
	for _, c := range cols {
		if !x.cols[c.Key] {
			out = append(out, c)
		}
	}
	return out
}

// params is a report's filters without the ones naming a hidden kind: a user
// who may not see vendors does not pick one either.
func (x *reportHide) params(ps []ReportParam) []ReportParam {
	if x == nil {
		return ps
	}
	out := make([]ReportParam, 0, len(ps))
	for _, p := range ps {
		if !x.hides(p.Key, p.Label, false, false) {
			out = append(out, p)
		}
	}
	return out
}

// dropParams takes hidden filters out of a run's parameters (a copy).
func (x *reportHide) dropParams(params map[string]string) map[string]string {
	if x == nil {
		return params
	}
	out := make(map[string]string, len(params))
	for k, v := range params {
		if !x.hides(k, "", false, false) {
			out[k] = v
		}
	}
	return out
}

// rows takes every hidden value out of each row: the report's hidden columns
// and any other key of a hidden kind the run carried along (a vendor_id
// beside the item), so nothing hidden leaves the server in the JSON either.
func (x *reportHide) rows(rows []map[string]interface{}) []map[string]interface{} {
	if x == nil {
		return rows
	}
	for _, r := range rows {
		vp, cp := x.vendorParty, x.customerParty
		for k := range r {
			vp = vp || hiddenVendorKeys[k]
			cp = cp || hiddenCustomerKeys[k]
		}
		for k := range r {
			if x.cols[k] || x.hides(k, "", vp, cp) {
				delete(r, k)
			}
		}
	}
	return rows
}

// totals takes hidden columns out of a page's Total row.
func (x *reportHide) totals(t map[string]float64) {
	if x == nil {
		return
	}
	for k := range t {
		if x.cols[k] || x.hides(k, "", x.vendorParty, x.customerParty) {
			delete(t, k)
		}
	}
}

// HideReportDataInCatalog is d as the catalog shows it to role: without the
// columns and filters of a kind hidden from that role.
func HideReportDataInCatalog(tenantID, role string, d ReportDefinition) ReportDefinition {
	x := reportHideFor(tenantID, role, d)
	if x == nil {
		return d
	}
	d.Columns = x.columns(d.Columns)
	d.Params = x.params(d.Params)
	return d
}

// datasetFieldHidden: is a dashboard dataset field of a kind h hides?
func datasetFieldHidden(fl DatasetField, h HiddenData) bool {
	return (h.Vendor && isVendorField(fl.Key, fl.Label)) ||
		(h.Customer && isCustomerField(fl.Key, fl.Label)) ||
		(h.Cost && isCostField(fl.Key, fl.Label))
}

func init() {
	for _, k := range HiddenDataKinds {
		RegisterSetting(SettingDefinition{
			Key: SettingHideDataPrefix + k.Kind, Module: "Reports",
			Label: "Roles that do not see " + strings.ToLower(k.Label), Type: SettingTypeString, Default: "",
			Description: "Roles (comma-separated) whose reports and dashboards leave out " + strings.ToLower(k.Label) +
				" - the columns, the filters and the dashboard fields. Blank: every role sees them. Admins always do. Set it per role on Settings → Roles (Hidden data).",
		})
	}
}
