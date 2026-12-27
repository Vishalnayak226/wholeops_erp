// engines: a report follows the record types the role can read (617.1).
//
// The owner (ask 617, 2026-12-20): "If I give access a person what ever access
// in role it will have that much access ... everywhere", "Report, If ask or
// Guide also given that access releated restiction should have". Before this
// only finance reports and the Audit trail checked the role; every other report
// ran for any role that could open Reports, so a Store Keeper with Procurement
// unticked still ran purchase reports, and Guide answered from them.
//
// ReportAccess is worked out once per request (one query) and every report path
// asks it: the Reports list, a run, a drill-down, control totals, Guide's
// report answers and the AI report tools. A run from a dashboard tile, an
// export, a schedule or the public API passes through RunReportContext, so it
// is checked there too.
//
//   - A report that carries a right of its own (finance reports and
//     finance.statements, the Audit trail and audit.logs) follows that right
//     alone, as the finance screens do: an Accountant reads its figures
//     through the right, not through record-type ticks.
//   - A report that names the record types it reads (every catalog report whose
//     sources are documents, and the hand-written ones in reportReadTypes) runs
//     only when the role reads every one of them. The two ledgers no role is
//     ticked for in practice (reportLedgerTypes: the till's bills, the stock
//     ledger) count as read once the role reads a document of their module -
//     on minn the Store Manager reads 297 record types but neither ledger.
//   - 686.5: a record type the role sees only its own records of (its own leave,
//     payslip or expense claim) is not a read here: a report lists everyone's.
//   - Any other report needs a read on one of its module's documents. A master
//     list alone does not count: the Item tick a till uses must not open every
//     Inventory report (the same trap 609.2 found in the sidebar).
//   - 617.3: a report ticked, or refused, for the role by itself on the role page
//     follows that tick before any of these. What a ticked screen lends the role
//     does not count here: one screen gives one screen.
//   - A cross-module report (the Reports area: MIS, exceptions, admin) that
//     names no record type stays open to every role, as the Reports menu is.

package engines

import (
	"fmt"

	"wholeops_erp/db"
)

// ReportAccess is what one role may run on one client.
type ReportAccess struct {
	tenantID, role string
	full           bool
	// ticks: the role's own tick per report (617.3).
	ticks *roleTicks
	// reads: record type -> the role reads it.
	reads map[string]bool
	// documents: module key -> the role reads one of its documents (a
	// record type that is not a master list).
	documents map[string]bool
	// moduleOf: record type -> its module key, for the ledgers.
	moduleOf map[string]string
}

// reportLedgerTypes are read through their module's screens (POS, sales
// history, stock) rather than a tick of their own.
var reportLedgerTypes = map[string]bool{"POSCart": true, "StockLedgerEntry": true}

// reportWMSFloor is the warehouse floor's record types: WMS_FLOOR in
// public/app.js (609.2), which opens the WMS menu. Most of them sit under the
// inventory module key, so the module alone would open WMS reports for any
// stock tick. TestReportWMSFloorMatchesTheMenu keeps the two lists the same.
var reportWMSFloor = []string{"Bin", "HomeBin", "Zone", "LPN", "CartonType", "Wave", "WaveTemplate", "WarehouseTask",
	"BinReplenishmentRule", "PutawayRule", "CycleClass", "CycleCountLine", "Hold", "PackStation", "SortStation",
	"LoadingTask", "FulfillmentTask"}

// reportReadTypes names the record types a hand-written report reads, where its
// module says too little: it sits in the cross-module Reports area, reads only
// master lists, or belongs to a module key no record type carries.
var reportReadTypes = map[string][]string{
	"item-master-completeness":      {"Item"},
	"item-exceptions":               {"Item"},
	"duplicate-items":               {"Item"},
	"inactive-items-with-stock":     {"Item", "StockLedgerEntry"},
	"exception-negative-stock":      {"StockLedgerEntry"},
	"duplicate-suppliers":           {"Vendor"},
	"print-template-coverage":       {"PrintTemplate"},
	"print-failures":                {"PrintTemplate"},
	"missing-regulatory-print-data": {"PrintTemplate"},
	"print-reprint-audit":           {"PrintTemplate"},
	"memo-stock":                    {"GRN"},
	"sales-incentives":              {"SalesInvoice"},
	"summary-invoice-groups":        {"SalesInvoice"},
	"dropship-open-lines":           {"SalesOrder", "PurchaseOrder"},
}

// ReportAccessFor reads the role's record-type grants once. A full-access role
// (Administrator, Admin) needs no query; it still meets the report's own right
// (finance.statements, audit.logs) through reportRightAllows.
func ReportAccessFor(tenantID, role string) (ReportAccess, error) {
	a := ReportAccess{tenantID: tenantID, role: role, ticks: noTicks, full: HasFullAccess(role), reads: map[string]bool{}, documents: map[string]bool{}, moduleOf: map[string]string{}}
	if a.full {
		return a, nil
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return a, err
	}
	if a.ticks, err = roleTicksFor(tenantID, role); err != nil {
		return a, err
	}
	// The same rows RoleMayOnDoctype reads, for every record type at once.
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT m.name, COALESCE(m.module_key, ''), COALESCE(m.document_type, ''), COALESCE(p.allow_read, false)
		FROM %s.doctype_meta m LEFT JOIN %s.role_permissions p ON p.doctype_name = m.name AND p.role = $1`, schema, schema), role)
	if err != nil {
		return a, err
	}
	defer rows.Close()
	kinds := map[string]string{}
	for rows.Next() {
		var name, module, kind string
		var read bool
		if err := rows.Scan(&name, &module, &kind, &read); err != nil {
			return a, err
		}
		a.moduleOf[name] = module
		if read {
			kinds[name] = kind
		}
	}
	if err := rows.Err(); err != nil {
		return a, err
	}
	for name, kind := range kinds {
		// 686.5: a type the role sees only its own records of (a cashier's own
		// leave) does not open a report, which lists everyone's.
		if OwnRecordsReach(tenantID, role, name) != "" {
			continue
		}
		a.reads[name] = true
		if kind != "Master" {
			a.documents[a.moduleOf[name]] = true
		}
	}
	return a, nil
}

// ReportReadTypes is the record types a report is checked against, or nil when
// its module decides.
func ReportReadTypes(def ReportDefinition) []string {
	if len(def.ReadTypes) > 0 {
		return def.ReadTypes
	}
	return reportReadTypes[def.ID]
}

// Allows says whether the role may see and run the report.
func (a ReportAccess) Allows(def ReportDefinition) bool {
	if on, set := a.ticks.reports[def.ID]; set {
		return on
	}
	if a.ticks.drawn[def.ID] {
		return true // the screen the role was given draws it
	}
	if on, set := a.ticks.screens["menu-reports"]; set && !on {
		return false // Reports refused to the role: only a report ticked for it is left
	}
	return a.follows(def)
}

// follows is Allows without the report's own tick: what the role's record
// types and rights give.
func (a ReportAccess) follows(def ReportDefinition) bool {
	if !reportRightAllows(a.tenantID, def, a.role) {
		return false
	}
	if a.full || reportCarriesRight(def) {
		return true
	}
	if types := ReportReadTypes(def); len(types) > 0 {
		for _, t := range types {
			if !a.readsType(t) {
				return false
			}
		}
		return true
	}
	switch def.ModuleKey {
	case "", "reports":
		return true
	case "wms":
		for _, t := range reportWMSFloor {
			if a.reads[t] {
				return true
			}
		}
	}
	return a.documents[def.ModuleKey]
}

// readsType: the role's tick, or for a ledger a document of its module.
func (a ReportAccess) readsType(t string) bool {
	return a.reads[t] || (reportLedgerTypes[t] && a.documents[a.moduleOf[t]])
}

// filterReportRowsByType (676.1) keeps the rows of a report that lists many
// record types (RowTypeKey) whose type the role reads - the rule the Approvals
// list follows (664.1). A full-access role, and a holder of the audit log
// right who reads the Audit trail of every record, see every row.
func filterReportRowsByType(tenantID, role, key string, rows []map[string]interface{}) ([]map[string]interface{}, error) {
	if HasFullAccess(role) || RoleOwnsRight(tenantID, role, "audit.logs") {
		return rows, nil
	}
	access, err := ReportAccessFor(tenantID, role)
	if err != nil {
		return nil, err
	}
	kept := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		if t, _ := row[key].(string); t != "" && access.readsType(t) {
			kept = append(kept, row)
		}
	}
	return kept, nil
}

// reportCarriesRight: the reports reportRightAllows gates by a right.
func reportCarriesRight(def ReportDefinition) bool {
	return reportNeedsAuditRight(def) || def.ModuleKey == "finance"
}

// reportAllowed is ReportAccessFor and Allows for a path that checks one report.
func reportAllowed(tenantID, role string, def ReportDefinition) (bool, error) {
	access, err := ReportAccessFor(tenantID, role)
	if err != nil {
		return false, err
	}
	return access.Allows(def), nil
}
