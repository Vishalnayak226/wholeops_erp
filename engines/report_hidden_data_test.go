// engines: tests for ask 593 - hidden vendor / cost / customer columns per role,
// ready-made dashboards shown to named users, and a user's own Stores setting
// cutting a company-wide role's reports.

package engines

import (
	"encoding/json"
	"strings"
	"testing"

	"wholeops_erp/db"
)

// The sorting of columns into kinds, and what a cut takes out of a report.
func TestReportHideSortsColumns(t *testing.T) {
	cols := []ReportColumn{
		{Key: "item", Label: "Item"},
		{Key: "vendor", Label: "Vendor", Type: "doclink"},
		{Key: "vendor_invoice_no", Label: "Vendor invoice"},
		{Key: "phone", Label: "Phone"},
		{Key: "cost", Label: "Cost"},
		{Key: "value", Label: "Value at cost"},
		{Key: "cost_center", Label: "Cost centre"},
		{Key: "cpc", Label: "Cost per click"},
		{Key: "costed", Label: "Costed"},
		{Key: "customer_count", Label: "Customers"},
		{Key: "qty", Label: "Qty"},
	}
	keys := func(cs []ReportColumn) map[string]bool {
		m := map[string]bool{}
		for _, c := range cs {
			m[c.Key] = true
		}
		return m
	}

	vendorOnly := newReportHide(HiddenData{Vendor: true}, cols)
	got := keys(vendorOnly.columns(cols))
	if got["vendor"] || got["phone"] {
		t.Errorf("vendor hidden: the vendor and, on a vendor report, its phone go: %v", got)
	}
	if !got["vendor_invoice_no"] || !got["cost"] || !got["item"] {
		t.Errorf("vendor hidden: the vendor's invoice number, cost and item stay: %v", got)
	}

	costOnly := newReportHide(HiddenData{Cost: true}, cols)
	got = keys(costOnly.columns(cols))
	if got["cost"] || got["value"] {
		t.Errorf("cost hidden: Cost and Value at cost go: %v", got)
	}
	for _, k := range []string{"cost_center", "cpc", "costed", "vendor", "phone", "qty"} {
		if !got[k] {
			t.Errorf("cost hidden: %s is not cost price and stays", k)
		}
	}

	// On a customer report the phone is a customer detail, not a vendor one.
	custCols := []ReportColumn{{Key: "customer_name", Label: "Customer"}, {Key: "phone", Label: "Phone"}, {Key: "customer_count", Label: "Customers"}}
	if got := keys(newReportHide(HiddenData{Vendor: true}, custCols).columns(custCols)); !got["phone"] || !got["customer_name"] {
		t.Errorf("vendor hidden on a customer report: nothing goes: %v", got)
	}
	if got := keys(newReportHide(HiddenData{Customer: true}, custCols).columns(custCols)); got["phone"] || got["customer_name"] || !got["customer_count"] {
		t.Errorf("customer hidden: the name and phone go, the count stays: %v", got)
	}

	// Rows lose the hidden columns, the doclink's own keys and any other key of
	// the hidden kind the run carried along.
	rows := vendorOnly.rows([]map[string]interface{}{{"item": "A", "vendor": "V1", "vendor_doctype": "Vendor", "vendor_id": "V1", "supplier_name": "S", "phone": "98", "qty": 2}})
	for _, k := range []string{"vendor", "vendor_doctype", "vendor_id", "supplier_name", "phone"} {
		if _, ok := rows[0][k]; ok {
			t.Errorf("vendor hidden: row still carries %s: %v", k, rows[0])
		}
	}
	if rows[0]["item"] != "A" || rows[0]["qty"] != 2 {
		t.Errorf("vendor hidden: the rest of the row stays: %v", rows[0])
	}

	// A filter on a hidden kind is neither offered nor applied.
	ps := vendorOnly.params([]ReportParam{{Key: "vendor", Label: "Vendor"}, {Key: "from_date", Label: "From"}})
	if len(ps) != 1 || ps[0].Key != "from_date" {
		t.Errorf("vendor hidden: only the date filter is offered: %+v", ps)
	}
	if p := vendorOnly.dropParams(map[string]string{"vendor": "V1", "from_date": "2026-12-01"}); p["vendor"] != "" || p["from_date"] == "" {
		t.Errorf("vendor hidden: the vendor filter is dropped from a run: %v", p)
	}
	totals := map[string]float64{"cost": 10, "qty": 2}
	costOnly.totals(totals)
	if _, ok := totals["cost"]; ok || totals["qty"] != 2 {
		t.Errorf("cost hidden: the Total row loses cost only: %v", totals)
	}

	// Nothing hidden: a nil cut changes nothing.
	var none *reportHide
	if len(none.columns(cols)) != len(cols) || len(none.rows(rows)) != 1 {
		t.Errorf("a nil cut is a no-op")
	}

	// Dashboard fields go the same way.
	if !datasetFieldHidden(DatasetField{Key: "vendor", Label: "Vendor"}, HiddenData{Vendor: true}) ||
		!datasetFieldHidden(DatasetField{Key: "value", Label: "Stock value (cost)"}, HiddenData{Cost: true}) ||
		datasetFieldHidden(DatasetField{Key: "value", Label: "Sales value"}, HiddenData{Cost: true}) ||
		datasetFieldHidden(DatasetField{Key: "customer_type", Label: "New or repeat"}, HiddenData{Customer: true}) {
		t.Errorf("dataset fields sort like report columns")
	}
}

// The setting decides, per role; an admin always sees everything; a dataset
// query naming a hidden field is refused.
func TestRoleHiddenDataSettings(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID := "default"
	key := SettingHideDataPrefix + HiddenDataVendor
	before := GetSettingString(tenantID, key)
	t.Cleanup(func() { SetSetting(tenantID, key, before, "test") })

	if err := SetSetting(tenantID, key, "", "test"); err != nil {
		t.Fatal(err)
	}
	if RoleHiddenData(tenantID, "Cashier").any() {
		t.Errorf("blank: a cashier sees everything")
	}
	if err := SetSetting(tenantID, key, "Cashier, Store Manager", "test"); err != nil {
		t.Fatal(err)
	}
	if h := RoleHiddenData(tenantID, "cashier"); !h.Vendor || h.Cost || h.Customer {
		t.Errorf("vendor hidden from Cashier: got %+v", h)
	}
	if RoleHiddenData(tenantID, RoleAdmin).any() || RoleHiddenData(tenantID, RoleSuperAdmin).any() {
		t.Errorf("an admin always sees everything")
	}
	for _, d := range ListDashboardDatasets(tenantID, "Store Manager", func(string) bool { return true }) {
		for _, fl := range d.Fields {
			if fl.Key == "vendor" {
				t.Errorf("%s offers Vendor to a role it is hidden from", d.Key)
			}
		}
	}
	refused := false
	for _, d := range dashboardDatasets {
		if _, ok := d.field("vendor"); !ok {
			continue
		}
		_, err := RunDatasetQuery(tenantID, DatasetViewer{Role: "Store Manager"}, DatasetQuery{Dataset: d.Key, GroupBy: []string{"vendor"}})
		if err != nil && strings.Contains(err.Error(), "not shown to your role") {
			refused = true
			break
		}
	}
	if !refused {
		t.Errorf("grouping by Vendor is refused to a role it is hidden from")
	}
	// The catalog drops the column for that role and keeps it for an admin.
	for _, def := range ListReportDefinitions() {
		if reportHideFor(tenantID, RoleAdmin, def) != nil {
			t.Fatalf("an admin's cut is nil")
		}
		has := func(d ReportDefinition) bool {
			for _, c := range d.Columns {
				if c.Key == "vendor" {
					return true
				}
			}
			return false
		}
		if has(def) {
			if has(HideReportDataInCatalog(tenantID, "Cashier", def)) {
				t.Errorf("%s: the catalog still shows Vendor to a cashier", def.ID)
			}
			if !has(HideReportDataInCatalog(tenantID, RoleAdmin, def)) {
				t.Errorf("%s: the catalog hides Vendor from an admin", def.ID)
			}
			break
		}
	}
}

// 593.2: a ready-made dashboard limited by role can also be shown to a user
// by name.
func TestReadyMadeShownToNamedUsers(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID := "default"
	rk, uk := SettingReadyDashboardRolesPrefix+"b2b_sales", SettingReadyDashboardUsersPrefix+"b2b_sales"
	rb, ub := GetSettingString(tenantID, rk), GetSettingString(tenantID, uk)
	t.Cleanup(func() { SetSetting(tenantID, rk, rb, "test"); SetSetting(tenantID, uk, ub, "test") })

	if err := SetSetting(tenantID, rk, "", "test"); err != nil {
		t.Fatal(err)
	}
	if err := SetSetting(tenantID, uk, "asha", "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := GetCustomDashboardFor(tenantID, "u1", "Asha", "Cashier", "ready:b2b_sales"); err != nil {
		t.Errorf("named: asha opens it: %v", err)
	}
	if _, err := GetCustomDashboardFor(tenantID, "u2", "ravi", "Cashier", "ready:b2b_sales"); err == nil {
		t.Errorf("a user list alone limits it: ravi may not open it")
	}
	if err := SetSetting(tenantID, rk, "Accountant", "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := GetCustomDashboardFor(tenantID, "u3", "meena", "Accountant", "ready:b2b_sales"); err != nil {
		t.Errorf("role or name: an accountant opens it: %v", err)
	}
	if _, err := GetCustomDashboardFor(tenantID, "u1", "asha", "Cashier", "ready:b2b_sales"); err != nil {
		t.Errorf("role or name: asha still opens it: %v", err)
	}
	if _, err := GetCustomDashboardFor(tenantID, "u4", "boss", RoleAdmin, "ready:b2b_sales"); err != nil {
		t.Errorf("an admin always opens it: %v", err)
	}
	list, err := ListCustomDashboards(tenantID, "u2", "ravi", "Cashier")
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range list {
		if d.ID == "ready:b2b_sales" {
			t.Errorf("ravi's list does not show B2B sales")
		}
	}
}

// 593.3: a company-wide role keeps every store unless the user's own Stores
// setting narrows them.
func TestCompanyWideRoleFollowsUserStores(t *testing.T) {
	if a := combineStoreAccess("Accountant", "HO", StoreAccessSelected, []string{"JAY"}, StoreAccessHome, nil); !a.UserSet {
		t.Errorf("Selected on the user is the user's own setting")
	}
	if a := combineStoreAccess("Accountant", "HO", StoreAccessHome, nil, StoreAccessAll, nil); !a.UserSet {
		t.Errorf("Home on the user is the user's own setting")
	}
	if a := combineStoreAccess("Accountant", "HO", "Inherit", []string{"JAY"}, StoreAccessHome, nil); a.UserSet {
		t.Errorf("Same as role is not")
	}

	db.InitDB(testConnStr())
	tenantID := "default"
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		t.Fatal(err)
	}
	const user, home, other = "s593-accountant", "S593-HOME", "S593-OTHER"
	cleanup := func() {
		db.DB.Exec("DELETE FROM " + schema + ".documents WHERE id LIKE 'S593-%'")
		db.DB.Exec("DELETE FROM "+schema+".users WHERE id = $1", user)
		ResetLiveUserStateCache()
	}
	cleanup()
	defer cleanup()
	for _, id := range []string{home, other} {
		raw, _ := json.Marshal(map[string]interface{}{"code": id, "name": id, "type": "Store", "status": "Active"})
		if _, err := db.DB.Exec("INSERT INTO "+schema+".documents (id, doctype, data, status, created_by) VALUES ($1, 'Location', $2, 'Active', 'system')", id, raw); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.DB.Exec("INSERT INTO "+schema+".users (id, username, password_hash, role, status, location_code) VALUES ($1, $1, 'x', 'Accountant', 'Active', $2)", user, home); err != nil {
		t.Fatal(err)
	}
	if _, cut := reportStoreScope(tenantID, "Accountant", user); cut {
		t.Errorf("Same as role: an accountant's reports show every store")
	}
	if err := SetUserStoreAccess(tenantID, user, "Selected", []string{other}, "test"); err != nil {
		t.Fatal(err)
	}
	InvalidateLiveUserState(tenantID, user)
	a, cut := reportStoreScope(tenantID, "Accountant", user)
	if !cut || !a.Allows(other) || !a.Allows(home) {
		t.Errorf("Selected on the user: the accountant's reports are cut to home + OTHER, got cut=%v %+v", cut, a)
	}
	if _, cut := reportStoreScope(tenantID, "Accountant", "s593-nobody"); cut {
		t.Errorf("a caller that cannot be looked up keeps the company-wide view, as before")
	}
}
