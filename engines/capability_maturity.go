// engines: capability maturity per configuration - how ready each business process is with the
// settings in use.

package engines

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Stage 47.17.5: capability maturity, per configuration rather than per
// module. A module is a licence boundary (modules.go); a capability is one
// way of using it - the online till and the offline till are both "sales",
// and are not equally proven. Each entry says what level the capability is
// at, the evidence behind that level, the limits known at Preview, and, for
// Certified, when the external validation expires.
//
// The levels, from the tracker's own definition:
//
//	Experimental - exercised against synthetic data only (mocks, no live account)
//	Preview      - built and tested; known limits; pilot use
//	Production   - journey, control, documentation, restore and UAT evidence,
//	               including a live run on a client (app / minn) on record
//	Certified    - external validation with an expiry (none yet)
//
// Filled from what docs/micro_checklist.md, docs/qa and docs/product's dated
// reviews record as verified - Production only where a live run on app / minn is
// written down, Preview by default, Certified nowhere. TestStage47175 keeps every
// module covered and no Certified entry past its expiry; cmd/gendocs projects the registry into
// docs/product/capability-maturity.md; the Control Panel carries it as
// `capability_maturity`.
const (
	MaturityExperimental = "Experimental"
	MaturityPreview      = "Preview"
	MaturityProduction   = "Production"
	MaturityCertified    = "Certified"
)

// CapabilityMaturity is one capability's standing.
type CapabilityMaturity struct {
	Key    string `json:"key"`    // stable id, module.configuration
	Module string `json:"module"` // module_key in public.modules
	Title  string `json:"title"`  // "POS · online till"
	Level  string `json:"level"`
	// Evidence: short pointers - a journey record, a control, a test, a guide
	// section, a restore drill, a UAT sign-off. Never prose.
	Evidence []string `json:"evidence"`
	// Limits known at this level; what a pilot must know before relying on it.
	Limits string `json:"limits,omitempty"`
	// VerifiedOn is the date of the evidence the level rests on.
	VerifiedOn string `json:"verified_on,omitempty"`
	// CertifiedUntil is the external validation's expiry, Certified only.
	CertifiedUntil string `json:"certified_until,omitempty"`
	// UsedBy is each client's finished records of this capability in the last
	// capabilityUseDays; Measured says it has records of its own to count. Both
	// are filled only for the Control Panel's page (capability_use.go).
	UsedBy   []CapabilityUse `json:"used_by,omitempty"`
	Measured bool            `json:"measured,omitempty"`
}

// orgCycle is the live organisation-cycle run on app.wholeops.in (release
// 0.18.0, 2026-10-27/28, user-approved writes), the first record that put
// capabilities at Production.
const (
	orgCycle     = "docs/qa/guide-org-cycle-2026-10-27.md"
	orgCycleDate = "2026-10-28"
	userGuide    = "docs/guides/user-guide.md"
	adminGuide   = "docs/guides/admin-guide.md"
	restoreDrill = "docs/operations/restore-drill-log.md"
	// prodRead is 575.1's read of app's and minn's own records.
	prodRead     = "docs/product/maturity-review-2026-12-17.md"
	prodReadDate = "2026-12-17"
)

var capabilityMaturity = []CapabilityMaturity{
	// A limit that waits on a tracker item names its id; the item's closing fails
	// TestMaturityLimitsNameOpenItems until the limit goes (575.6).

	// --- Production: live run on app or minn on record ---------------------------
	{Key: "core.masters", Module: "core", Title: "Core · stores, users, roles, masters", Level: MaturityProduction,
		Evidence:   []string{orgCycle + " §2 (BA setup on app)", "engines/role_templates.go", adminGuide + " §A", restoreDrill},
		VerifiedOn: orgCycleDate},
	{Key: "sales.online_till", Module: "sales", Title: "POS · online till (cash, UPI, advance)", Level: MaturityProduction,
		Evidence:   []string{prodRead + " (first bills on minn 2026-12-10)", orgCycle + " §3 (bills on app, 61-184 ms)", "till close variance → approval (engines/pos_session.go)", userGuide + " POS", restoreDrill, "user approved the run 2026-10-28"},
		VerifiedOn: orgCycleDate},
	{Key: "oms.order_to_doorstep", Module: "oms", Title: "OMS · website order to doorstep (internal courier)", Level: MaturityProduction,
		Evidence:   []string{orgCycle + " §4 (accept, allocate, pick, pack, bill, manifest, handover on app)", "handover posts the sales invoice (engines/oms_bill.go)", userGuide + " OMS"},
		VerifiedOn: orgCycleDate},
	{Key: "oms.sales_return", Module: "oms", Title: "OMS · sales return (approve, receive, QC, refund)", Level: MaturityProduction,
		Evidence:   []string{orgCycle + " §4 (RR on app, refund processed, on hand back)", "engines/returns_atomic.go (one transaction, idempotent)", userGuide + " Returns"},
		VerifiedOn: orgCycleDate},
	{Key: "wms.rack_pick_pack", Module: "wms", Title: "WMS · rack allocation, pick by bin, pack, put-away", Level: MaturityProduction,
		Evidence:   []string{orgCycle + " §4, §8 (put-away, bin move, over-put-away refused on app)", "engines/wms_inbound_work.go", userGuide + " WMS"},
		VerifiedOn: orgCycleDate},
	{Key: "finance.reconciling_reports", Module: "finance", Title: "Finance · invoices, receipts, credit notes, GST and ageing reports", Level: MaturityProduction,
		Evidence:   []string{orgCycle + " §7 (sales register, AR ageing, GSTR-1, trial balance tie on app)", "report control totals (engines/control_totals.go)", userGuide + " Finance"},
		VerifiedOn: orgCycleDate},
	{Key: "reports.catalog", Module: "reports", Title: "Reports · the catalog", Level: MaturityProduction,
		Evidence:   []string{orgCycle + " §7 (all 421 reports ran on app, slowest 330 ms)", "docs/product/report-catalog-coverage.md", "TestReportColumnsMatchCatalogSpec"},
		VerifiedOn: orgCycleDate},
	{Key: "crm_loyalty.segments_reports", Module: "crm_loyalty", Title: "CRM · customer reports, segments, templates", Level: MaturityProduction,
		Evidence:   []string{orgCycle + " §6 (ten CRM reports, segment, explain view on app)", userGuide + " CRM"},
		VerifiedOn: orgCycleDate},
	{Key: "pim.attributes_templates", Module: "pim", Title: "PIM · attributes, channel export templates", Level: MaturityProduction,
		Evidence:   []string{orgCycle + " §5 (Shopify, Amazon, Myntra feeds checked header by header on app)", userGuide + " PIM"},
		VerifiedOn: orgCycleDate},
	{Key: "hr.payroll", Module: "hr", Title: "HR · attendance, leave, loan, payroll", Level: MaturityProduction,
		Evidence:   []string{orgCycle + " §8 (payslips posted on app, PF, PT, TDS, ESI to the paise, GL balances)", "engines/sensitive_fields.go (payroll read policy)", userGuide + " HR"},
		VerifiedOn: orgCycleDate},
	{Key: "procurement.po_to_pay", Module: "procurement", Title: "Procurement · PO, GRN, purchase return, bill match and pay", Level: MaturityProduction,
		Evidence:   []string{prodRead + " (42 receipts, 11 bills paid on minn)", orgCycle + " §8 (PO, GRN, return with debit note, bill matched and paid, duplicate held on app)", "engines/grn_steps_post.go", userGuide + " Procurement"},
		VerifiedOn: prodReadDate},
	{Key: "quality.inspection_ncr", Module: "quality", Title: "Quality · incoming inspection, hold, NCR", Level: MaturityProduction,
		Evidence:   []string{orgCycle + " §8 (failed inspection → held stock → NCR closed on app)", userGuide + " Quality"},
		VerifiedOn: orgCycleDate},
	{Key: "service.tickets", Module: "service", Title: "Service · tickets", Level: MaturityProduction,
		Evidence:   []string{orgCycle + " §8 (ticket assigned → resolved → closed on app; resolving a draft refused)", userGuide + " Service"},
		VerifiedOn: orgCycleDate},
	{Key: "sales.bill_return_exchange", Module: "sales", Title: "POS · bill return, exchange, cancel", Level: MaturityProduction,
		Evidence:   []string{prodRead + " (7 refunds processed on app)", "internal/server/handlers_pos_held.go", "till_reversal_burst detection", orgCycle + " §3"},
		VerifiedOn: prodReadDate},
	{Key: "master_data.setup_workbook", Module: "master_data", Title: "Master data · setup workbook (preview, apply, re-apply)", Level: MaturityProduction,
		Evidence:   []string{prodRead + " (minn buys and transfers on what it set up)", "engines/setup_path.go", "Stage 128 (one Excel per client)", adminGuide + " Setup"},
		VerifiedOn: prodReadDate},
	{Key: "inventory.transfers_adjustments", Module: "inventory", Title: "Inventory · transfers, adjustments, counts", Level: MaturityProduction,
		Evidence:   []string{prodRead + " (18 transfers received on minn; its stock ledger check ties every night)", "engines/inventory.go", "inventory.adjustment.post on the idempotency spine (engines/command_spine.go)", "stock_adjustment_burst detection"},
		Limits:     "stock counts have no live run yet",
		VerifiedOn: prodReadDate},
	{Key: "manufacturing.production", Module: "manufacturing", Title: "Manufacturing · BOM, production order, completion", Level: MaturityProduction,
		Evidence:   []string{prodRead + " (4 orders completed on app, costed)", orgCycle + " §8 (local copy)", "engines/job_work.go"},
		Limits:     "job work and MRP have no live run yet",
		VerifiedOn: prodReadDate},

	// --- Preview: built and tested, no live run on record, limits known ---
	{Key: "sales.offline_till", Module: "sales", Title: "POS · offline till", Level: MaturityPreview,
		Evidence:   []string{"release 0.19.0 (offline sales on the till's day, held offline cash in the drawer)", "internal/server/handlers_pos_offline_sales.go", "offline_sale_burst detection (49.5.4)"},
		Limits:     "no client has sold offline yet; the server checks an offline sale from the till's own record",
		VerifiedOn: prodReadDate},
	{Key: "memo_stock.consignment", Module: "memo_stock", Title: "Memo stock · vendor-owned stock, the sale raises the bill", Level: MaturityPreview,
		Evidence: []string{"engines/memo_stock.go", userGuide + " Memo stock"},
		Limits:   "no client uses it yet; serial and batch items cannot be memo stock; units lost or written off are settled with the vendor by hand"},
	{Key: "ai_access.assistant", Module: "ai_access", Title: "AI access · an assistant reads stock, orders, reports and makes drafts", Level: MaturityPreview,
		Evidence: []string{"engines/ai_access_stage148_37.go", adminGuide + " AI assistant access"},
		Limits:   "no client uses it yet; drafts only, a person submits each one; a full-access user cannot be its user"},
	{Key: "custom_orders.configurator", Module: "custom_orders", Title: "Custom orders · priced from the metal rate, saved as an order", Level: MaturityPreview,
		Evidence: []string{"engines/custom_orders_stage148_36.go", userGuide + " Custom jewellery order"},
		Limits:   "no client uses it yet; needs a metal rate for the day"},
	{Key: "sales_incentives.earnings", Module: "sales_incentives", Title: "Sales incentives · slabs, accrual, clawback, store app earnings", Level: MaturityPreview,
		Evidence: []string{"engines/sales_incentives.go", userGuide + " Sales incentives"},
		Limits:   "no client uses it yet; a split between salesmen at POS is API only; a failed POS accrual is only logged"},
	{Key: "wholesale.summary_dropship", Module: "wholesale", Title: "Wholesale · summary invoice and drop ship", Level: MaturityPreview,
		Evidence: []string{"engines/wholesale_stage148_31_32.go", "engines/summary_invoice_stage148_31.go", "engines/dropship_stage148_32.go", userGuide + " Wholesale"},
		Limits:   "no client uses it yet; an order mixing drop-ship and stock lines is refused"},
	{Key: "core.legal_entities", Module: "core", Title: "Core · several legal entities and GSTINs", Level: MaturityPreview,
		Evidence:   []string{"TestStage372MultiEntityIntercompany (engines/intercompany_test.go)", adminGuide + " B.3.0.3b"},
		Limits:     "no client has two legal entities yet",
		VerifiedOn: "2026-11-06"},
	{Key: "inventory.batch_serial", Module: "inventory", Title: "Inventory · batch and serial tracking", Level: MaturityPreview,
		Evidence:   []string{prodRead + " (1,488 batches on minn)", "engines/serial_tracking.go", "TestStage1481SerialPieceSellsAndReturnsAtItsOwnCost (engines/moving_cost_pieces_test.go)"},
		Limits:     "batches run on minn every day; serial numbers have no live use yet",
		VerifiedOn: prodReadDate},
	{Key: "wms.wave_picking", Module: "wms", Title: "WMS · wave picking", Level: MaturityPreview,
		Evidence:   []string{"engines/wms.go", orgCycle + " §4 (local only)"},
		Limits:     "the one live wave was never finished",
		VerifiedOn: prodReadDate},
	{Key: "finance.bank_reconciliation", Module: "finance", Title: "Finance · bank reconciliation", Level: MaturityPreview,
		Evidence:   []string{"engines/bank_reconciliation.go", orgCycle + " §8 (local copy, same day)"},
		Limits:     "no client has loaded a bank statement yet",
		VerifiedOn: prodReadDate},
	{Key: "finance.periods_close", Module: "finance", Title: "Finance · accounting periods, close, reopen", Level: MaturityPreview,
		Evidence:   []string{"engines/accounting_periods.go", "period_reopened detection", "bld020_period_boundary_test.go"},
		Limits:     "no client has closed a month yet",
		VerifiedOn: prodReadDate},
	{Key: "assets.lifecycle", Module: "assets", Title: "Assets · register, depreciation, disposal", Level: MaturityPreview,
		Evidence:   []string{"engines/asset_lifecycle.go", "engines/asset_depreciation.go", orgCycle + " §8 (local copy, same day)"},
		Limits:     "no client has an asset on the register yet",
		VerifiedOn: orgCycleDate},
	{Key: "expenses.claims", Module: "expenses", Title: "Expenses · claims and approval", Level: MaturityPreview,
		Evidence: []string{"engines/approval.go (maker-checker)", userGuide + " Expenses"},
		Limits:   "no client has made a claim yet"},
	{Key: "rfq.quotes", Module: "rfq", Title: "RFQ · request, vendor quotes, selection", Level: MaturityPreview,
		Evidence: []string{"POST /api/v1/rfq/{id}/quote, /rfq/select-quote (route_capabilities.go)", userGuide + " RFQ"},
		Limits:   "no client has raised one yet"},
	{Key: "stickers.labels", Module: "stickers", Title: "Stickers · barcode and label printing", Level: MaturityPreview,
		Evidence:   []string{prodRead + " (961 stickers asked for on minn)", "engines/print_documents.go", "PrintBridge (docs/guides/admin-guide.md Printing)"},
		Limits:     "on minn its DP27 refused 31 of 79 sticker runs on 2026-12-18 and 19 under PrintBridge 0.3.5; on 0.3.6, live since 2026-12-21, all 12 runs to 2026-12-25 went through first time; one client and one label printer so far",
		VerifiedOn: prodReadDate},
	{Key: "crm_loyalty.campaign_send", Module: "crm_loyalty", Title: "CRM · WhatsApp / SMS campaign send", Level: MaturityPreview,
		Evidence:   []string{orgCycle + " §6 (sent locally with a test sender: matched 1, sent 1, delivered 1)"},
		Limits:     "no client has a WhatsApp, SMS or email sender; WhatsApp needs a template name Meta approved",
		VerifiedOn: orgCycleDate},
	{Key: "pim.channel_publish", Module: "pim", Title: "PIM · publish to Shopify", Level: MaturityPreview,
		Evidence: []string{"release 0.19.0 (PIM publishes to Shopify linked)", "engines/marketplace.go"},
		Limits:   "published to a Shopify test shop only; no client's shop is connected"},
	{Key: "integrations.shopify", Module: "integrations", Title: "Integrations · Shopify orders and inventory", Level: MaturityPreview,
		Evidence: []string{"engines/channel_credentials.go", "POST /api/v1/shopify/{channel}/credentials", "integration tests against recorded responses"},
		Limits:   "a Shopify test shop only; orders wait for Shopify's customer data approval (537.1)"},
	{Key: "integrations.pinelabs", Module: "integrations", Title: "Payments · Pine Labs terminal", Level: MaturityPreview,
		Evidence:   []string{"POST /api/v1/pinelabs/credentials", "engines/partial_settlement.go"},
		Limits:     "no client has a terminal connected",
		VerifiedOn: prodReadDate},

	// --- Experimental: synthetic data only, no live account ---------------
	{Key: "integrations.courier_api", Module: "integrations", Title: "Courier · Delhivery, Shiprocket (API)", Level: MaturityExperimental,
		Evidence: []string{"engines/marketplace.go (provider contract)", "bld031_provider_extension_contract_test.go (mocks)"},
		Limits:   "no courier account; the live run used the internal courier only (" + orgCycle + " §2)"},
	{Key: "integrations.einvoice_irp", Module: "integrations", Title: "E-invoice · IRP (IRN)", Level: MaturityExperimental,
		Evidence: []string{"docs/product/einvoice-iris-irp-plan-2026-10-17.md", "engines validateEInvoiceLock (75.2.7)"},
		Limits:   "no IRP sandbox or GSP account connected; IRN fields are locked once present, never issued live"},
}

// CapabilityMaturityRegistry returns the registry, sorted by module then key.
func CapabilityMaturityRegistry() []CapabilityMaturity {
	out := make([]CapabilityMaturity, len(capabilityMaturity))
	copy(out, capabilityMaturity)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Module != out[j].Module {
			return out[i].Module < out[j].Module
		}
		return out[i].Key < out[j].Key
	})
	return out
}

// MaturityLevels is the ladder, lowest first.
var MaturityLevels = []string{MaturityExperimental, MaturityPreview, MaturityProduction, MaturityCertified}

// CapabilityMaturityProblems is what the registry test refuses: a module
// with no entry, an entry on an unknown module, an unknown level, a
// Production entry with no evidence, a Certified entry with no expiry or
// past it. modules is the catalog (ListModules); nil skips the module checks.
func CapabilityMaturityProblems(entries []CapabilityMaturity, modules []string, now time.Time) []string {
	var problems []string
	covered := map[string]bool{}
	seen := map[string]bool{}
	known := map[string]bool{}
	for _, m := range modules {
		known[m] = true
	}
	levels := map[string]bool{}
	for _, l := range MaturityLevels {
		levels[l] = true
	}
	for _, e := range entries {
		if seen[e.Key] {
			problems = append(problems, e.Key+": duplicate key")
		}
		seen[e.Key] = true
		covered[e.Module] = true
		if modules != nil && !known[e.Module] {
			problems = append(problems, e.Key+": module "+e.Module+" is not in the module catalog")
		}
		if !levels[e.Level] {
			problems = append(problems, e.Key+": unknown level "+e.Level)
		}
		if e.Level == MaturityProduction || e.Level == MaturityCertified {
			if len(e.Evidence) == 0 || e.VerifiedOn == "" {
				problems = append(problems, e.Key+": "+e.Level+" needs evidence and a verified_on date")
			}
		}
		if e.Level == MaturityCertified {
			until, err := time.Parse("2006-01-02", e.CertifiedUntil)
			switch {
			case err != nil:
				problems = append(problems, e.Key+": Certified needs certified_until (YYYY-MM-DD)")
			case !until.After(now):
				problems = append(problems, fmt.Sprintf("%s: certification expired %s", e.Key, e.CertifiedUntil))
			}
		} else if e.CertifiedUntil != "" {
			problems = append(problems, e.Key+": certified_until on a "+e.Level+" entry")
		}
		if strings.TrimSpace(e.Title) == "" || strings.TrimSpace(e.Key) == "" {
			problems = append(problems, e.Key+": blank key or title")
		}
	}
	for _, m := range modules {
		if !covered[m] {
			problems = append(problems, "module "+m+" has no capability maturity entry")
		}
	}
	return problems
}

// capabilityMenus are the sidebar entries (menu-<id> in index.html) that stand
// behind one capability. Below Production they carry that level as a label
// (Stage 47.14.5), so a screen whose combination is not finished is never
// shown as finished.
var capabilityMenus = map[string][]string{
	"sales.offline_till":          {"menu-pos-offline-sync", "menu-pos-offline-gaps", "menu-pos-offline-sales"},
	"finance.bank_reconciliation": {"menu-bank-reconciliation"},
	"integrations.einvoice_irp":   {"menu-einvoice", "menu-einvoice-settings"},
	"crm_loyalty.campaign_send":   {"menu-campaigns"},
	"wms.wave_picking":            {"menu-waves", "menu-wave-picking"},
}

func maturityRank(level string) int {
	for i, l := range MaturityLevels {
		if l == level {
			return i
		}
	}
	return 0
}

// NavMaturity is what the sidebar labels, only for levels below Production:
// modules maps a module key to its best capability level (a module with a
// live-run capability is not labelled as a whole), menus maps a menu id to
// the lowest level of the capabilities behind it.
func NavMaturity() (modules, menus map[string]string) {
	prod := maturityRank(MaturityProduction)
	best := map[string]int{}
	low := map[string]int{}
	for _, c := range capabilityMaturity {
		r := maturityRank(c.Level)
		if b, ok := best[c.Module]; !ok || r > b {
			best[c.Module] = r
		}
		for _, id := range capabilityMenus[c.Key] {
			if l, ok := low[id]; !ok || r < l {
				low[id] = r
			}
		}
	}
	modules, menus = map[string]string{}, map[string]string{}
	for m, r := range best {
		if r < prod {
			modules[m] = MaturityLevels[r]
		}
	}
	for id, r := range low {
		if r < prod {
			menus[id] = MaturityLevels[r]
		}
	}
	return modules, menus
}
