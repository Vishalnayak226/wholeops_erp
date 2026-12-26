// engines: what approving a purchase order does to cash, budgets and stock, and
// how its vendor has done, for the approver to read before they decide.

package engines

import (
	"fmt"
	"math"
	"time"

	"github.com/lib/pq"

	"wholeops_erp/db"
)

// Item 647.3. The approval drawer (340.15) shows a waiting order's fields,
// files and ledger lines; these rows answer the question behind them: can we
// afford it, and do we need it. Every figure comes from the screen that owns
// it: the cash flow forecast, the open-to-buy and department budgets, the stock
// on hand, the All sales dataset and the vendor scorecard.

// impactSalesDays is the sales history the stock cover is measured on.
const impactSalesDays = 90

// impactFarthestDays stops a mistyped delivery date from forecasting for years.
const impactFarthestDays = 366

// ImpactRow is one line of the panel. Text stands alone; otherwise From and To
// are the figure before and after the order, or To is what is left of Of.
type ImpactRow struct {
	Label string   `json:"label"`
	Day   string   `json:"day,omitempty"`
	Text  string   `json:"text,omitempty"`
	Unit  string   `json:"unit,omitempty"` // "money" or "days"
	From  *float64 `json:"from,omitempty"`
	To    *float64 `json:"to,omitempty"`
	Of    *float64 `json:"of,omitempty"`
	Warn  bool     `json:"warn,omitempty"`
}

// ApprovalImpact is the rows for one purchase order, or none for any other
// record. role decides the money it may see, by the rule the finance reports
// follow; vendorToo adds the vendor's record.
func ApprovalImpact(tenantID, doctype, docID, role string, vendorToo bool) ([]ImpactRow, error) {
	out := []ImpactRow{}
	if doctype != "PurchaseOrder" {
		return out, nil
	}
	po, _, err := fetchDocData(tenantID, doctype, docID)
	if err != nil || po == nil {
		return out, err
	}
	seesMoney := !reportColumnMasked(tenantID, ReportColumn{Sensitive: true, FinanceSees: true}, role)
	company := POIsCompanyUse(po)
	if seesMoney {
		row, err := impactCash(tenantID, docID, po)
		if err != nil {
			return nil, err
		}
		out = append(out, row...)
	}
	switch {
	case company && seesMoney:
		rows, err := impactDepartmentBudget(tenantID, docID, po)
		if err != nil {
			return nil, err
		}
		out = append(out, rows...)
	case !company:
		rows, err := impactOpenToBuyAndStock(tenantID, docID, po)
		if err != nil {
			return nil, err
		}
		out = append(out, rows...)
	}
	if vendor := firstNonEmpty(strField(po, "vendor"), strField(po, "vendor_id")); vendorToo && vendor != "" {
		card, err := VendorScorecardFor(tenantID, vendor, "", "")
		if err != nil {
			return nil, err
		}
		out = append(out, impactVendor(card)...)
	}
	return out, nil
}

// impactCash is the forecast bank and cash balance on the day the order falls
// due, without and with it. The bill is taken to come with the goods.
func impactCash(tenantID, docID string, po map[string]interface{}) ([]ImpactRow, error) {
	value := round2(firstPositive(numFromInterface(po["grand_total"]), numFromInterface(po["total_amount"])))
	if value <= 0 {
		return nil, nil
	}
	today := BusinessToday()
	bill := strField(po, "expected_delivery_date")
	if len(bill) > 10 {
		bill = bill[:10]
	}
	if _, err := time.Parse("2006-01-02", bill); err != nil || bill < today {
		bill = today
	}
	due := firstNonEmpty(POPaymentDueDate(tenantID, docID, bill), bill)
	horizon := daysApart(today, due)
	if horizon < 0 || horizon > impactFarthestDays {
		return nil, nil
	}
	// The forecast reads a horizon of 0 as its 30-day default, so the day is
	// picked by its date rather than as the last row.
	days, err := GetCashFlowForecast(tenantID, today, horizon)
	if err != nil {
		return nil, err
	}
	for _, d := range days {
		if d["date"] == due {
			before := round2(numFromInterface(d["projected_balance"]))
			after := round2(before - value)
			return []ImpactRow{{Label: "Bank and cash", Day: due, Unit: "money", From: &before, To: &after, Warn: after < 0}}, nil
		}
	}
	return nil, nil
}

// impactDepartmentBudget is what is left of each budget a Company use order
// draws on, once it is approved (646.6).
func impactDepartmentBudget(tenantID, docID string, po map[string]interface{}) ([]ImpactRow, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	depts, err := loadDepartments(schema)
	if err != nil {
		return nil, err
	}
	cc := depts.costCenter(strField(po, "department"))
	if cc == "" {
		return nil, nil
	}
	budgets, err := departmentBudgets(tenantID, "", docID)
	if err != nil || len(budgets) == 0 {
		return nil, err
	}
	asks, err := companyDocAmounts(&companyLineAccounts{tenantID: tenantID, seen: map[string]string{}}, "PurchaseOrder", docID, po, true)
	if err != nil {
		return nil, err
	}
	var out []ImpactRow
	for _, b := range budgets {
		ask := round2(asks[b.Account])
		if b.CostCenter != cc || ask <= 0 {
			continue
		}
		left, planned := round2(b.left()-ask), round2(b.Planned)
		out = append(out, ImpactRow{Label: "Budget · " + firstNonEmpty(b.AccountName, b.Account), Unit: "money", To: &left, Of: &planned, Warn: left < 0})
	}
	return out, nil
}

// impactOpenToBuyAndStock is a trading order's buying budgets, the days of stock
// its items hold before and after it, and how many of them are not selling.
func impactOpenToBuyAndStock(tenantID, docID string, po map[string]interface{}) ([]ImpactRow, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	lines, err := reqLinesOf(po["items"])
	if err != nil {
		return nil, err
	}
	ordered := map[string]float64{}
	for _, l := range lines {
		if sku := strField(l, "sku"); sku != "" {
			ordered[sku] += math.Max(poLineDueQty(l)-numFromInterface(l["closed_qty"]), 0)
		}
	}
	if len(ordered) == 0 {
		return nil, nil
	}
	skus := sortedStringKeys(ordered)
	var out []ImpactRow

	// The book already counts this order, as it counts every order not cancelled.
	book, err := loadOTBBook(schema, skus)
	if err != nil {
		return nil, err
	}
	var day string
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT public.erp_local_date(created_at)::text FROM %s.documents WHERE id = $1`, schema), docID).Scan(&day); err != nil {
		return nil, err
	}
	loc := firstNonEmpty(strField(po, "target_warehouse"), strField(po, "location"))
	shown := map[*otbBudget]bool{}
	for _, sku := range skus {
		b := book.budgetFor(loc, sku, day)
		if b == nil || shown[b] {
			continue
		}
		shown[b] = true
		left, amount := round2(b.Amount-b.Committed), round2(b.Amount)
		out = append(out, ImpactRow{Label: "Open to buy · " + b.Category, Unit: "money", To: &left, Of: &amount, Warn: left < 0})
	}

	held, sold, err := impactStockAndSales(schema, skus)
	if err != nil {
		return nil, err
	}
	return append(out, impactStock(ordered, held, sold)...), nil
}

// impactStockAndSales reads what the company holds of each item, goods between
// stores included, and what it sold net of returns in the last 90 days.
func impactStockAndSales(schema string, skus []string) (held, sold map[string]float64, err error) {
	read := func(q string) (map[string]float64, error) {
		rows, err := db.DB.Query(fmt.Sprintf(q, schema), pq.Array(skus))
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		m := map[string]float64{}
		for rows.Next() {
			var sku string
			var n float64
			if err := rows.Scan(&sku, &n); err != nil {
				return nil, err
			}
			m[sku] = n
		}
		return m, rows.Err()
	}
	if held, err = read(`SELECT sku, SUM(on_hand + in_transit)::float8 FROM %[1]s.inventory_availability WHERE sku = ANY($1) GROUP BY sku`); err != nil {
		return nil, nil, err
	}
	sold, err = read(`SELECT s.sku, SUM(s.qty)::float8 FROM ` + allSalesSQL() + ` s WHERE s.sku = ANY($1)
		AND public.erp_local_date(s.sold_at) > public.erp_today() - ` + fmt.Sprint(impactSalesDays) + ` GROUP BY s.sku`)
	return held, sold, err
}

// impactStock is the cover and the not-selling rows from the counted units.
func impactStock(ordered, held, sold map[string]float64) []ImpactRow {
	var have, coming, went float64
	stuck := 0
	for sku, qty := range ordered {
		stock := math.Max(held[sku], 0)
		have += stock
		coming += qty
		went += math.Max(sold[sku], 0)
		if stock > 0 && sold[sku] <= 0 {
			stuck++
		}
	}
	var out []ImpactRow
	if went > 0 {
		perDay := went / impactSalesDays
		from, to := math.Round(have/perDay), math.Round((have+coming)/perDay)
		out = append(out, ImpactRow{Label: "Stock cover", Unit: "days", From: &from, To: &to})
	} else {
		out = append(out, ImpactRow{Label: "Stock cover", Text: fmt.Sprintf("No sales in %d days", impactSalesDays), Warn: have > 0})
	}
	if stuck > 0 {
		out = append(out, ImpactRow{Label: "In stock, not selling", Text: fmt.Sprintf("%d of %d items", stuck, len(ordered)), Warn: true})
	}
	return out
}

// impactVendor is the vendor's record in the scorecard's own words, only the
// parts there is a figure for.
func impactVendor(c VendorScorecard) []ImpactRow {
	if c.Receipts == 0 && c.OnTimePct == nil && c.FillPct == nil {
		return []ImpactRow{{Label: "Vendor", Text: "No deliveries yet"}}
	}
	var out []ImpactRow
	add := func(label string, pct *float64) {
		if pct != nil {
			out = append(out, ImpactRow{Label: "Vendor · " + label, Text: scText(pct)})
		}
	}
	add("on time", c.OnTimePct)
	add("quantity sent", c.FillPct)
	add("QC reject", c.QCRejectPct)
	add("billed over order", c.PriceVariancePct)
	if c.BillMismatches > 0 {
		out = append(out, ImpactRow{Label: "Vendor · bills on hold", Text: fmt.Sprint(c.BillMismatches), Warn: true})
	}
	return out
}
