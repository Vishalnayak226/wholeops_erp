// engines: control totals for the catalogue's money reports.

package engines

import (
	"database/sql"
	"fmt"
	"math"
	"strings"
	"time"
	"wholeops_erp/db"
)

// Control totals for the catalog's money reports (Stage 75.3.5, = 73.2.19
// pulled forward): the report's own rows, an independent sum of the same
// documents, and the ledger - over the same dates and store the report was
// run for.

func init() {
	RegisterReportControlTotals("cat-sales-register", catSalesRegisterControls)
	RegisterReportControlTotals("cat-stock-valuation-summary", catStockValuationControls)
	for _, id := range []string{"cat-gst-document-tax-detail", "cat-gstr-1-hsn-summary", "cat-gstr-1-b2b-b2c-summary"} {
		RegisterReportControlTotals(id, catGSTControls("cgst_amount", "sgst_amount", "igst_amount"))
	}
	RegisterReportControlTotals("cat-hsn-tax-summary", catGSTControls("gst_amount"))
	// 329.8.1: these tie for the dates asked (catWindow), so the nightly check
	// reads this month, not every sale ever made.
	for _, id := range []string{"cat-sales-register", "cat-gst-document-tax-detail", "cat-gstr-1-hsn-summary", "cat-gstr-1-b2b-b2c-summary", "cat-hsn-tax-summary"} {
		controlsTieForDates[id] = true
	}
	// AP / AR ageing: the existing subledger ties (payables open items vs 2100,
	// approved invoices vs 1300), with this report's own rows as the detail.
	RegisterReportControlTotals("cat-ap-aging", catDetailOver(payablesAgeingControlTotals, "outstanding_amount"))
	RegisterReportControlTotals("cat-ar-aging", catDetailOver(receivablesAgeingControlTotals, "outstanding_amount"))
}

func catDetailOver(fn ReportControlTotalsFunc, key string) ReportControlTotalsFunc {
	return func(tenantID string, p map[string]string, rows []map[string]interface{}) (*ReportControlTotals, error) {
		c, err := fn(tenantID, p, rows)
		if err != nil || c == nil {
			return c, err
		}
		c.DetailTotal = sumRowField(rows, key)
		return c.finish(), nil
	}
}

// catWindow is the report's date and store filter as SQL on documents d.
func catWindow(p map[string]string, storeField string, args *[]interface{}) string {
	var conds []string
	add := func(cond string, v interface{}) {
		*args = append(*args, v)
		conds = append(conds, fmt.Sprintf(cond, len(*args)))
	}
	if v := strings.TrimSpace(p["from"]); v != "" {
		add("d.created_at >= public.erp_day_start($%d::date)", v)
	}
	if v := strings.TrimSpace(p["to"]); v != "" {
		add("d.created_at < public.erp_day_start($%d::date + 1)", v)
	}
	if v := strings.TrimSpace(p["location"]); v != "" && storeField != "" {
		add("d.data->>'"+storeField+"' = ANY($%d)", pqStringArray(strings.Split(v, ",")))
	}
	if len(conds) == 0 {
		return "TRUE"
	}
	return strings.Join(conds, " AND ")
}

// catSalesSQL is which documents these reports count as sales.
const catSalesSQL = `(d.doctype = 'POSCart' AND d.status = 'Paid') OR (d.doctype = 'SalesInvoice' AND d.status NOT IN ('Draft', 'Cancelled'))`

// catSalesLedger is what the sales a report lists put in accounts, whatever
// day they were posted: args are the cut-off, then catWindow's.
func catSalesLedger(tx *sql.Tx, schema, window string, accounts []string, args []interface{}) (int64, error) {
	var paise int64
	err := tx.QueryRow(fmt.Sprintf(`SELECT COALESCE(SUM(p.credit), 0) - COALESCE(SUM(p.debit), 0) FROM %[1]s.gl_postings p
		JOIN %[1]s.documents d ON d.id = p.document_id AND d.doctype = p.document_type
		WHERE p.document_type IN ('POSCart', 'SalesInvoice') AND p.account_code = ANY($%[2]d) AND p.created_at <= $1 AND d.deleted_at IS NULL AND (%[3]s) AND %[4]s`,
		schema, len(args)+1, catSalesSQL, window), append(args[:len(args):len(args)], "{"+strings.Join(accounts, ",")+"}")...).Scan(&paise)
	return paise, err
}

// catPostedWindow is the postings g of accounts $2 up to the cut-off $1, on the
// report's dates.
func catPostedWindow(p map[string]string, args *[]interface{}) string {
	where := "g.account_code = ANY($2) AND g.created_at <= $1"
	if v := strings.TrimSpace(p["from"]); v != "" {
		*args = append(*args, v)
		where += fmt.Sprintf(" AND g.created_at >= public.erp_day_start($%d::date)", len(*args))
	}
	if v := strings.TrimSpace(p["to"]); v != "" {
		*args = append(*args, v)
		where += fmt.Sprintf(" AND g.created_at < public.erp_day_start($%d::date + 1)", len(*args))
	}
	return where
}

// catUnsplitCredits (578.8) is the credit notes that took no GST off: one that
// names no invoice, or whose invoice booked none. Their amount is named, not
// guessed at - whether tax was in it is for a person to say.
func catUnsplitCredits(tx *sql.Tx, schema string, cut time.Time, p map[string]string) ([]ControlLine, error) {
	args := []interface{}{cut, "{4150}"}
	where := catPostedWindow(p, &args)
	if v := strings.TrimSpace(p["location"]); v != "" {
		args = append(args, pqStringArray(strings.Split(v, ",")))
		where += fmt.Sprintf(" AND COALESCE(NULLIF(g.location, ''), NULLIF(d.data->>'location', ''), NULLIF(si.data->>'location', '')) = ANY($%d)", len(args))
	}
	var notes int
	var paise int64
	if err := tx.QueryRow(fmt.Sprintf(`SELECT COUNT(DISTINCT d.id), COALESCE(SUM(g.debit - g.credit), 0) FROM %[1]s.gl_postings g
		JOIN %[1]s.documents d ON d.doctype = 'CreditNote' AND d.id = g.document_id
		LEFT JOIN %[1]s.documents si ON si.doctype = 'SalesInvoice' AND si.id = d.data->>'sales_invoice_id'
		WHERE g.document_type = 'CreditNote' AND %[2]s AND NOT EXISTS (SELECT 1 FROM %[1]s.gl_postings t
			WHERE t.document_type = 'CreditNote' AND t.document_id = d.id AND t.account_code IN ('2200', '2201', '2202'))`, schema, where), args...).Scan(&notes, &paise); err != nil || notes == 0 {
		return nil, err
	}
	return []ControlLine{{Label: fmt.Sprintf("Credit notes with no tax split (%d), not counted", notes), Amount: PaiseToRupees(paise), View: "credit-notes"}}, nil
}

// catSalesBridge (578.8) goes from the report's own total to the net the
// ledger holds for the same dates and stores: returns, credit notes, what was
// posted for sales the report leaves out, and anything else, each named. A
// posting's store is its own, its document's, or - a credit note - its
// invoice's; with stores chosen, one that carries none is a line of its own.
func catSalesBridge(tx *sql.Tx, schema string, cut time.Time, p map[string]string, accounts []string, reportPaise, listedPaise int64) ([]ControlLine, error) {
	args := []interface{}{cut, "{" + strings.Join(accounts, ",") + "}"}
	where := catPostedWindow(p, &args)
	here, noStore := "TRUE", "FALSE"
	if v := strings.TrimSpace(p["location"]); v != "" {
		args = append(args, pqStringArray(strings.Split(v, ",")))
		here, noStore = fmt.Sprintf("store = ANY($%d)", len(args)), "store IS NULL"
	}
	var sales, returns, credits, assets, other, unplaced int64
	if err := tx.QueryRow(fmt.Sprintf(`
		WITH moved AS (
			SELECT g.document_type AS t, g.credit - g.debit AS v,
			       COALESCE(NULLIF(g.location, ''), NULLIF(d.data->>'location', ''), NULLIF(d.data->>'return_location', ''), NULLIF(si.data->>'location', ''), NULLIF(a.data->>'location', '')) AS store
			  FROM %[1]s.gl_postings g
			  LEFT JOIN %[1]s.documents d ON d.id = g.document_id AND d.doctype = g.document_type
			  LEFT JOIN %[1]s.documents si ON si.doctype = 'SalesInvoice' AND si.id = d.data->>'sales_invoice_id'
			  LEFT JOIN %[1]s.documents a ON g.document_type = 'Asset-Disposal' AND a.doctype = 'Asset' AND a.id = g.document_id
			 WHERE %[2]s)
		SELECT COALESCE(SUM(v) FILTER (WHERE %[3]s AND t IN ('POSCart', 'SalesInvoice')), 0),
		       COALESCE(SUM(v) FILTER (WHERE %[3]s AND t = 'ReturnRequest'), 0),
		       COALESCE(SUM(v) FILTER (WHERE %[3]s AND t = 'CreditNote'), 0),
		       COALESCE(SUM(v) FILTER (WHERE %[3]s AND t = 'Asset-Disposal'), 0),
		       COALESCE(SUM(v) FILTER (WHERE %[3]s AND t NOT IN ('POSCart', 'SalesInvoice', 'ReturnRequest', 'CreditNote', 'Asset-Disposal')), 0),
		       COALESCE(SUM(v) FILTER (WHERE %[4]s), 0)
		  FROM moved`, schema, where, here, noStore), args...).Scan(&sales, &returns, &credits, &assets, &other, &unplaced); err != nil {
		return nil, err
	}
	lines := []ControlLine{{Label: "Sales in this report", Amount: PaiseToRupees(reportPaise)}}
	for _, l := range []struct {
		label, view string
		paise       int64
	}{
		{"Not posted, or posted at another amount", "", listedPaise - reportPaise},
		{"Returns", "returns?show=all", returns},
		{"Credit notes", "credit-notes", credits},
		{"Sales posted on other dates, or cancelled", "", sales - listedPaise},
		{"GST on assets sold", "assets", assets},
		{"Other postings", "", other},
	} {
		if l.paise != 0 {
			lines = append(lines, ControlLine{Label: l.label, Amount: PaiseToRupees(l.paise), View: l.view})
		}
	}
	lines = append(lines, ControlLine{Label: "Net in the ledger", Amount: PaiseToRupees(sales + returns + credits + assets + other)})
	if unplaced != 0 {
		lines = append(lines, ControlLine{Label: "With no store, not counted", Amount: PaiseToRupees(unplaced)})
	}
	return lines, nil
}

func catSalesRegisterControls(tenantID string, p map[string]string, rows []map[string]interface{}) (*ReportControlTotals, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	tx, cut, err := controlSnapshot(schema)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	args := []interface{}{cut}
	window := catWindow(p, "location", &args)
	var summary float64
	if err := tx.QueryRow(fmt.Sprintf(`SELECT COALESCE(SUM(CASE WHEN d.doctype = 'POSCart' THEN COALESCE(NULLIF(d.data->>'amount_paid', '')::numeric, 0)
		ELSE COALESCE(NULLIF(d.data->>'total_amount', '')::numeric, 0) END), 0)::float8
		FROM %s.documents d WHERE d.deleted_at IS NULL AND d.created_at <= $1 AND (%s) AND %s`, schema, catSalesSQL, window), args...).Scan(&summary); err != nil {
		return nil, err
	}
	// 575.2: the amount paid and an invoice's total are to the whole rupee, so
	// the round-off in the same voucher belongs to the sum; so does the part of an
	// invoice still held as deferred revenue (2600).
	accounts := salesControlAccounts(tx, schema, accountRoundOff, "2600")
	ledgerPaise, err := catSalesLedger(tx, schema, window, accounts, args)
	if err != nil {
		return nil, err
	}
	ledger := PaiseToRupees(ledgerPaise)
	c := &ReportControlTotals{CutOff: cutOffLabel(cut), Basis: "Paid till bills (amount paid) and issued sales invoices (invoice total), for the dates and stores asked",
		DetailTotal: sumRowField(rows, "bill_net_amount"), SummaryTotal: summary,
		LedgerTotal: &ledger, LedgerAccounts: salesControlLabels(accounts, "5280 Round off", "2600 Deferred revenue")}
	if c.Bridge, err = catSalesBridge(tx, schema, cut, p, accounts, RupeesToPaise(c.SummaryTotal), ledgerPaise); err != nil {
		return nil, err
	}
	c.Notes = append(c.Notes, "Ledger is the revenue, output GST and round-off posted for these same bills and invoices. A difference is a sale whose posting failed or an invoice not yet posted - check POS Sale Reconciliation.")
	return c.finish(), nil
}

func catStockValuationControls(tenantID string, p map[string]string, rows []map[string]interface{}) (*ReportControlTotals, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	tx, cut, err := controlSnapshot(schema)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	args := []interface{}{}
	storeCond := "TRUE"
	if v := strings.TrimSpace(p["location"]); v != "" {
		args = append(args, pqStringArray(strings.Split(v, ",")))
		storeCond = "ia.location_code = ANY($1)"
	}
	var summaryPaise float64
	if err := tx.QueryRow(fmt.Sprintf(`SELECT COALESCE(SUM(ia.on_hand * COALESCE(NULLIF(ic.avg_unit_cost_paise, 0)::numeric,
			COALESCE(NULLIF(i.data->>'standard_cost', '')::numeric, 0) * 100)), 0)::float8
		FROM %[1]s.inventory_availability ia LEFT JOIN %[1]s.item_cost ic ON ic.item_code = ia.sku
		LEFT JOIN %[1]s.documents i ON i.doctype = 'Item' AND i.id = ia.sku
		WHERE (ia.on_hand <> 0 OR ia.available <> 0 OR ia.in_transit <> 0) AND %[2]s`, schema, storeCond), args...).Scan(&summaryPaise); err != nil {
		return nil, err
	}
	// 370.26: less the units a vendor owns (memo units, units a GRN
	// rejected), store by store as the rows take them off.
	locRows, err := tx.Query(fmt.Sprintf(`SELECT DISTINCT ia.location_code FROM %s.inventory_availability ia WHERE ia.on_hand > 0 AND %s`, schema, storeCond), args...)
	if err != nil {
		return nil, err
	}
	var locs []string
	for locRows.Next() {
		var loc string
		if locRows.Scan(&loc) == nil {
			locs = append(locs, loc)
		}
	}
	if err := locRows.Err(); err != nil {
		return nil, err
	}
	locRows.Close()
	for _, loc := range locs {
		for sku, n := range vendorHeldBySKU(tx, schema, loc) {
			var rate, onHand float64
			_ = tx.QueryRow(fmt.Sprintf(`SELECT COALESCE(NULLIF(ic.avg_unit_cost_paise, 0)::numeric,
					COALESCE(NULLIF(i.data->>'standard_cost', '')::numeric, 0) * 100)::float8, ia.on_hand::float8
				FROM %[1]s.inventory_availability ia LEFT JOIN %[1]s.item_cost ic ON ic.item_code = ia.sku
				LEFT JOIN %[1]s.documents i ON i.doctype = 'Item' AND i.id = ia.sku
				WHERE ia.sku = $1 AND ia.location_code = $2`, schema), sku, loc).Scan(&rate, &onHand)
			if onHand > 0 {
				summaryPaise -= rate * math.Min(n, onHand)
			}
		}
	}
	c := &ReportControlTotals{CutOff: cutOffLabel(cut), Basis: "On-hand quantity x moving average cost (standard cost where the item was never received), less memo units and units a GRN rejected",
		DetailTotal: sumRowField(rows, "stock_value_at_purchase_price"), SummaryTotal: summaryPaise / 100}
	if len(args) == 0 {
		ledger, err := glDebitBalanceAt(tx, schema, []string{"1200"}, cut)
		if err != nil {
			return nil, err
		}
		rounding, err := keptCostRoundingPaise(tx, schema, false) // 575.3
		if err != nil {
			return nil, err
		}
		ledger -= rounding / 100
		c.LedgerTotal, c.LedgerAccounts = &ledger, []string{"1200 Inventory Control"}
		c.Notes = append(c.Notes, costRoundingNote(rounding)...)
		c.Notes = append(c.Notes, "Ledger is the inventory control account. A difference is stock valued at standard cost (never received, so never posted) or a movement whose posting failed - check Stock Book vs Ledger.")
	} else {
		c.Notes = append(c.Notes, "Run for selected stores: the ledger holds inventory for the whole company, so it is compared only when no store is chosen.")
	}
	return c.finish(), nil
}

// catGSTControls: the report's tax columns, the bills' and invoices' own
// stored tax, and the output GST those same sales posted - for a store as for
// the company, and whatever day an invoice was posted on (578.8). The bridge
// goes on to the accounts' net.
func catGSTControls(keys ...string) ReportControlTotalsFunc {
	return func(tenantID string, p map[string]string, rows []map[string]interface{}) (*ReportControlTotals, error) {
		schema, err := db.GetTenantSchema(tenantID)
		if err != nil {
			return nil, err
		}
		tx, cut, err := controlSnapshot(schema)
		if err != nil {
			return nil, err
		}
		defer tx.Rollback()
		detail := 0.0
		for _, k := range keys {
			detail += sumRowField(rows, k)
		}
		args := []interface{}{cut}
		window := catWindow(p, "location", &args)
		var summary float64
		if err := tx.QueryRow(fmt.Sprintf(`SELECT COALESCE(SUM(CASE WHEN d.doctype = 'POSCart' THEN COALESCE(NULLIF(d.data->'gst_breakdown'->>'total_tax', '')::numeric, 0)
			ELSE COALESCE(NULLIF(d.data->>'total_tax', '')::numeric, 0) END), 0)::float8
			FROM %s.documents d WHERE d.deleted_at IS NULL AND d.created_at <= $1
			AND (%s) AND %s`,
			schema, catSalesSQL, window), args...).Scan(&summary); err != nil {
			return nil, err
		}
		c := &ReportControlTotals{CutOff: cutOffLabel(cut), Basis: "Output GST of paid till bills and issued sales invoices, for the dates and stores asked",
			DetailTotal: detail, SummaryTotal: summary}
		outputGST := []string{"2200", "2201", "2202"}
		ledgerPaise, err := catSalesLedger(tx, schema, window, outputGST, args)
		if err != nil {
			return nil, err
		}
		ledger := PaiseToRupees(ledgerPaise)
		c.LedgerTotal, c.LedgerAccounts = &ledger, []string{"2200-2202 Output GST of these sales"}
		if c.Bridge, err = catSalesBridge(tx, schema, cut, p, outputGST, RupeesToPaise(c.SummaryTotal), ledgerPaise); err != nil {
			return nil, err
		}
		unsplit, err := catUnsplitCredits(tx, schema, cut, p)
		if err != nil {
			return nil, err
		}
		c.Bridge = append(c.Bridge, unsplit...)
		c.Notes = append(c.Notes, "Returns and credit notes are not rows of this report; what they took off is shown below.")
		return c.finish(), nil
	}
}
