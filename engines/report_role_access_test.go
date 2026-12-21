// Tests for 617.1: a report follows the record types the role can read, on
// the list, a run and Guide's AI report list, and no report is left that only
// a full-access role could ever see.

package engines

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"wholeops_erp/db"
)

func reportAccessGrant(t *testing.T, schema, role string, doctypes ...string) {
	t.Helper()
	if _, err := db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.role_permissions WHERE role = $1`, schema), role); err != nil {
		t.Fatalf("clear grants: %v", err)
	}
	for _, d := range doctypes {
		if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.role_permissions (role, doctype_name, allow_read, allow_create, allow_update, allow_delete)
			VALUES ($1, $2, TRUE, FALSE, FALSE, FALSE)`, schema), role, d); err != nil {
			t.Fatalf("grant %s: %v", d, err)
		}
	}
}

func reportAccessOf(t *testing.T, tenant, role string) ReportAccess {
	t.Helper()
	a, err := ReportAccessFor(tenant, role)
	if err != nil {
		t.Fatalf("ReportAccessFor: %v", err)
	}
	return a
}

// TestReportFollowsTheRoleReads: the owner's example (ask 617) - a role with
// Procurement unticked no longer runs purchase reports, and Guide's AI report
// list follows the same ticks.
func TestReportFollowsTheRoleReads(t *testing.T) {
	tenant, schema := healTestTenant(t)
	const role = "Report Reader 617"

	var po, wms ReportDefinition
	for _, def := range ListReportDefinitions() {
		if po.ID == "" && strings.Join(ReportReadTypes(def), ",") == "PurchaseOrder" {
			po = def
		}
		if wms.ID == "" && def.ModuleKey == "wms" && len(ReportReadTypes(def)) == 0 {
			wms = def
		}
	}
	stock, ok := reportRegistry["current-stock"]
	if po.ID == "" || wms.ID == "" || !ok || len(ReportReadTypes(stock)) > 0 || stock.ModuleKey != "inventory" {
		t.Fatalf("fixtures: purchase %q, WMS %q, current-stock found %v (read types %v, module %q)", po.ID, wms.ID, ok, ReportReadTypes(stock), stock.ModuleKey)
	}

	reportAccessGrant(t, schema, role)
	if reportAccessOf(t, tenant, role).Allows(po) {
		t.Fatalf("a role with no ticks may run %s", po.Label)
	}
	reportAccessGrant(t, schema, role, "PurchaseOrder")
	if !reportAccessOf(t, tenant, role).Allows(po) {
		t.Fatalf("a role reading Purchase Order may not run %s", po.Label)
	}

	// A master list alone (the Item tick a till uses) opens no Inventory report.
	reportAccessGrant(t, schema, role, "Item")
	if reportAccessOf(t, tenant, role).Allows(stock) {
		t.Fatal("an Item tick alone opened Current Stock")
	}
	reportAccessGrant(t, schema, role, "Item", "StockLedgerEntry")
	a := reportAccessOf(t, tenant, role)
	if !a.Allows(stock) {
		t.Fatal("a role reading the stock ledger may not run Current Stock")
	}
	// WMS reports follow the warehouse floor's record types, not any stock tick.
	if a.Allows(wms) {
		t.Fatalf("a stock tick opened the WMS report %s", wms.Label)
	}
	reportAccessGrant(t, schema, role, "Bin")
	if !reportAccessOf(t, tenant, role).Allows(wms) {
		t.Fatalf("a role reading Bin may not run the WMS report %s", wms.Label)
	}

	// The run refuses too, with the permission code, whatever path called it,
	// and Guide's AI report list leaves it out - with the modules on, so the
	// refusal is the role's and not the client's plan.
	for _, key := range []string{"reports", po.ModuleKey} {
		if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.module_entitlements (module_key, enabled) VALUES ($1, TRUE)
			ON CONFLICT (module_key) DO UPDATE SET enabled = TRUE`, schema), key); err != nil {
			t.Fatalf("module %s on: %v", key, err)
		}
	}
	if err := RequireModules(tenant, "reports", po.ModuleKey); err != nil {
		t.Fatalf("modules still off: %v", err)
	}
	listed := func() bool {
		for _, r := range AIReportList(&AIActor{TenantID: tenant, State: LiveUserState{Role: role}}) {
			if r["id"] == po.ID {
				return true
			}
		}
		return false
	}
	reportAccessGrant(t, schema, role)
	_, _, _, err := RunReportContext(context.Background(), tenant, po.ID, role, "", nil)
	var ve *ValidationError
	if !errors.As(err, &ve) || ve.Code != "GLOBAL-0011" {
		t.Fatalf("a role with no ticks ran %s: %v", po.Label, err)
	}
	if listed() {
		t.Fatalf("Guide's AI report list offers %s to a role with no ticks", po.Label)
	}
	reportAccessGrant(t, schema, role, "PurchaseOrder")
	if !listed() {
		t.Fatalf("Guide's AI report list leaves %s out for a role reading Purchase Order", po.Label)
	}
	t.Logf("checked on %s (%s)", po.Label, po.ID)

	// A full-access role sees it, and a report's own right still applies.
	if !reportAccessOf(t, tenant, RoleAdmin).Allows(po) {
		t.Fatalf("Admin may not run %s", po.Label)
	}
	finance := ReportDefinition{ID: "x", ModuleKey: "finance", ReadTypes: []string{"JournalVoucher"}}
	reportAccessGrant(t, schema, role, "JournalVoucher")
	if reportAccessOf(t, tenant, role).Allows(finance) {
		t.Fatal("a role without finance.statements ran a finance report")
	}
	// The right is the access, as on the finance screens: an Accountant with
	// no Journal Voucher tick (as on minn) still runs it.
	reportAccessGrant(t, schema, "Accountant")
	if !reportAccessOf(t, tenant, "Accountant").Allows(finance) {
		t.Fatal("an Accountant lost a finance report for want of a record-type tick")
	}

	// The till's bills follow a sales document (minn's Store Manager reads
	// Sales Invoice, not POSCart); a customer list alone does not open them.
	bills := ReportDefinition{ID: "y", ModuleKey: "sales", ReadTypes: []string{"POSCart"}}
	reportAccessGrant(t, schema, role, "Customer")
	if reportAccessOf(t, tenant, role).Allows(bills) {
		t.Fatal("a Customer tick alone opened the till's bills")
	}
	reportAccessGrant(t, schema, role, "SalesInvoice")
	if !reportAccessOf(t, tenant, role).Allows(bills) {
		t.Fatal("a role reading Sales Invoice may not see the till's bills")
	}
}

// TestEveryReportCanBeGranted: each record type a report names exists, and a
// report its module decides has a document in that module to tick - or it
// could only ever be seen by a full-access role.
func TestEveryReportCanBeGranted(t *testing.T) {
	_, schema := healTestTenant(t)
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT name, COALESCE(module_key, ''), COALESCE(document_type, '') FROM %s.doctype_meta`, schema))
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	known, documents := map[string]bool{}, map[string]bool{}
	for rows.Next() {
		var name, module, kind string
		if err := rows.Scan(&name, &module, &kind); err != nil {
			t.Fatal(err)
		}
		known[name] = true
		if kind != "Master" {
			documents[module] = true
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	var bad []string
	for _, def := range ListReportDefinitions() {
		if types := ReportReadTypes(def); len(types) > 0 {
			for _, typ := range types {
				if !known[typ] {
					bad = append(bad, fmt.Sprintf("%s reads %s, which is no record type", def.ID, typ))
				}
			}
			continue
		}
		switch def.ModuleKey {
		case "", "reports", "wms":
			continue
		}
		if !documents[def.ModuleKey] {
			bad = append(bad, fmt.Sprintf("%s (module %s): no document in that module to tick - name its record types in reportReadTypes", def.ID, def.ModuleKey))
		}
	}
	for id := range reportReadTypes {
		if _, ok := reportRegistry[id]; !ok {
			bad = append(bad, "reportReadTypes names "+id+", which is no report")
		}
	}
	sort.Strings(bad)
	if len(bad) > 0 {
		t.Fatalf("%d report(s) no role could be given:\n%s", len(bad), strings.Join(bad, "\n"))
	}
}

// TestReportWMSFloorMatchesTheMenu: the WMS reports and the WMS menu (609.2)
// open on the same record types.
func TestReportWMSFloorMatchesTheMenu(t *testing.T) {
	src, err := os.ReadFile("../public/app.js")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?s)const WMS_FLOOR = \[(.*?)\]`).FindSubmatch(src)
	if m == nil {
		// The menu's list came with 609.2; a tree without it has nothing to drift from.
		t.Skip("public/app.js has no WMS_FLOOR (609.2 not in this tree)")
	}
	var menu []string
	for _, q := range regexp.MustCompile(`'([A-Za-z]+)'`).FindAllSubmatch(m[1], -1) {
		menu = append(menu, string(q[1]))
	}
	ours := append([]string(nil), reportWMSFloor...)
	sort.Strings(menu)
	sort.Strings(ours)
	if strings.Join(menu, ",") != strings.Join(ours, ",") {
		t.Fatalf("WMS_FLOOR in app.js %v, reportWMSFloor %v", menu, ours)
	}
}
