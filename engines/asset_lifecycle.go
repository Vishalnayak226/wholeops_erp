// engines: one fixed asset's lifecycle - where it came from, its depreciation schedule and what
// was posted.

package engines

import (
	"fmt"
	"sort"
	"strings"
	"time"
	"wholeops_erp/db"
)

// Stage 55.16: one asset's readable lifecycle - where it came from, its
// straight-line schedule, the GL lines actually posted for it with who
// posted them, and its transfers from the audit trail.
//
// Batch D (the user's "post depreciation monthly"): the schedule is the
// monthly plan engines/asset_depreciation.go posts, grouped by year of life,
// each year showing what is posted and what is to come. Gaps name only a real
// lag - months that have ended but are not posted yet, and why - plus the
// old-style entry of an asset disposed before depreciation was posted.

type AssetScheduleLine struct {
	Year         int     `json:"year"`
	From         string  `json:"from"`
	To           string  `json:"to"`
	Opening      float64 `json:"opening"`
	Depreciation float64 `json:"depreciation"`
	Appreciation float64 `json:"appreciation,omitempty"` // 672.4: the year's gain, an asset that gains value
	Adjustment   float64 `json:"adjustment,omitempty"`   // ask 176: impairment / revaluation in the year (+ up, - down)
	Closing      float64 `json:"closing"`
	Posted       float64 `json:"posted"`
	ToCome       float64 `json:"to_come"`
	Months       int     `json:"months"`
	MonthsPosted int     `json:"months_posted"`
	Current      bool    `json:"current"`
}

// AssetDepreciationStatus is the asset's monthly plan against the books.
type AssetDepreciationStatus struct {
	Method          string                   `json:"method"`                      // Straight line, WDV, Low value (618.3, 618.4), Appreciation or Stays the same (672.4)
	WDVRate         float64                  `json:"wdv_rate,omitempty"`          // % a year, a WDV plan only
	AppreciationPct float64                  `json:"appreciation_rate,omitempty"` // % a year, an appreciating plan only
	MonthlyAmount   float64                  `json:"monthly_amount"`
	TotalMonths     int                      `json:"total_months"`
	MonthsDue       int                      `json:"months_due"`
	MonthsPosted    int                      `json:"months_posted"`
	Posted          float64                  `json:"posted"`
	Due             float64                  `json:"due"`
	MonthsNotPosted []string                 `json:"months_not_posted"`
	Postings        []map[string]interface{} `json:"postings"`
}

type AssetLifecycle struct {
	Asset        AssetRegisterEntry       `json:"asset"`
	Acquisition  map[string]interface{}   `json:"acquisition"`
	Annual       int                      `json:"annual_depreciation"`
	Schedule     []AssetScheduleLine      `json:"schedule"`
	Depreciation AssetDepreciationStatus  `json:"depreciation"`
	GL           []map[string]interface{} `json:"gl_postings"`
	Transfers    []map[string]interface{} `json:"transfers"`
	Gaps         []string                 `json:"gaps"`
}

// GetAssetLifecycle reads one asset's lifecycle.
func GetAssetLifecycle(tenantID, assetID string) (*AssetLifecycle, error) {
	return GetAssetLifecycleAt(tenantID, assetID, 0)
}

// GetAssetLifecycleAt plans a Draft asset at draftCost when it is given: the
// cost with blocked GST in it, before it is capitalised (646.15).
func GetAssetLifecycleAt(tenantID, assetID string, draftCost float64) (*AssetLifecycle, error) {
	register, err := GetAssetRegister(tenantID)
	if err != nil {
		return nil, err
	}
	var entry *AssetRegisterEntry
	for i := range register {
		if register[i].ID == assetID {
			entry = &register[i]
			break
		}
	}
	if entry == nil {
		return nil, fmt.Errorf("asset not found")
	}
	data, _, err := fetchAssetData(tenantID, assetID)
	if err != nil {
		return nil, err
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	lc := &AssetLifecycle{Asset: *entry, Acquisition: map[string]interface{}{
		"acquisition_date": data["acquisition_date"], "source_grn": entry.SourceGRN, "source_issue": entry.SourceIssue, "item_code": entry.ItemCode,
		"source":        assetSourceText(entry),
		"disposal_type": data["disposal_type"], "disposal_date": data["disposal_date"],
		"disposal_proceeds": data["disposal_proceeds"], "disposal_received_into": data["disposal_received_into"],
		"disposal_book_value": data["disposal_book_value"], "disposal_gain_loss": data["disposal_gain_loss"],
		"disposal_reserve_released": data["disposal_reserve_released"],
		"itc":                       entry.ITC, "gst_amount": entry.GSTAmount, "gst_rate": entry.GSTRate,
		"disposal_gst":        round2(numFromInterface(data["disposal_cgst"]) + numFromInterface(data["disposal_sgst"]) + numFromInterface(data["disposal_igst"])),
		"disposal_invoice_no": strField(data, "disposal_invoice_no"),
	}}

	if entry.UsefulLifeYears > 0 && entry.Cost > 0 {
		lc.Annual = int(entry.Cost) / entry.UsefulLifeYears
	}
	capDate := entry.CapitalisationDate
	if capDate == "" {
		capDate = BusinessToday() // a Draft: the preview capitalising today would give
	}
	st := &lc.Depreciation
	st.MonthsNotPosted, st.Postings = []string{}, []map[string]interface{}{}
	planData := data
	if entry.Status == "Draft" { // 618.3, 618.4: preview the plan capitalising would stamp
		planData = make(map[string]interface{}, len(data))
		for k, v := range data {
			planData[k] = v
		}
		if draftCost > 0 {
			planData["cost"] = draftCost
		}
		if err := stampAssetDepreciationMethod(tenantID, planData, assetCostPaise(planData)); err != nil {
			return nil, err
		}
		lc.Asset.ValueChange, lc.Asset.AppreciationRate = strField(planData, "value_change"), numFromInterface(planData["appreciation_rate"])
		if life := numFromInterface(planData["useful_life_years"]); life > 0 {
			lc.Asset.UsefulLifeYears = int(life)
		}
	}
	plan, planned := assetValuePlan(planData, capDate, time.Now())
	st.Method, st.WDVRate, st.AppreciationPct = plan.method(), plan.wdvRate, plan.gainRate // known before a useful life is
	posted := map[string]assetDepPosting{}
	if entry.Status != "Draft" {
		load := loadAssetDepreciationPostings
		if plan.gains() {
			load = loadAssetAppreciationPostings
		}
		if posted, err = load(db.DB, schema, assetID); err != nil {
			return nil, err
		}
	}
	if planned && plan.moves() {
		today := BusinessToday()
		if entry.Status == "Capitalised" {
			st.MonthsDue = plan.monthsDue(time.Now())
		}
		st.MonthlyAmount, st.TotalMonths = PaiseToRupees(plan.amount(1)), plan.months
		sign := int64(-1) // a month takes from the book value; a gain adds to it
		if plan.gains() {
			sign = 1
			st.MonthlyAmount, st.TotalMonths = PaiseToRupees(plan.amount(st.MonthsDue+1)), 0 // it has no last month
		}
		if plan.lowValue || plan.wdvRate > 0 || plan.gains() {
			var first int64
			for i := 1; i <= plan.months && i <= 12; i++ {
				first += plan.amount(i)
			}
			lc.Annual = int(first / 100)
		}
		// Ask 176: the table starts from the cost before any revaluation and
		// carries each impairment or revaluation in the year it took effect,
		// so a year's closing is the book value the GL shows for it.
		opening := plan.baseCost
		if opening <= 0 {
			opening = plan.costPaise
		}
		history, _ := data["asset_adjustments"].([]interface{})
		for y := 1; (y-1)*12 < plan.months; y++ {
			first, last := (y-1)*12+1, y*12
			if last > plan.months {
				last = plan.months
			}
			var dep, done int64
			monthsPosted := 0
			for i := first; i <= last; i++ {
				dep += plan.amount(i)
				if p, ok := posted[plan.monthKey(i)]; ok {
					done += p.amount
					monthsPosted++
				}
			}
			var adj int64
			for _, h := range history {
				if m, ok := h.(map[string]interface{}); ok {
					if at := int(numFromInterface(m["from_month_index"])); at >= first && at <= last {
						adj += RupeesToPaise(numFromInterface(m["carrying_after"])) - RupeesToPaise(numFromInterface(m["carrying_before"]))
					}
				}
			}
			toCome := dep - done
			if entry.Status == "Disposed" {
				toCome = 0 // nothing more posts once the asset is gone
			}
			from, to := plan.monthStart(first).Format("2006-01-02"), plan.monthEnd(last).Format("2006-01-02")
			line := AssetScheduleLine{
				Year: y, From: from, To: to, Opening: PaiseToRupees(opening), Depreciation: PaiseToRupees(dep),
				Adjustment: PaiseToRupees(adj), Closing: PaiseToRupees(opening + adj + sign*dep), Posted: PaiseToRupees(done), ToCome: PaiseToRupees(toCome),
				Months: last - first + 1, MonthsPosted: monthsPosted,
				Current: entry.Status == "Capitalised" && from <= today && today <= to,
			}
			if plan.gains() {
				line.Depreciation, line.Appreciation = 0, line.Depreciation
			}
			lc.Schedule = append(lc.Schedule, line)
			opening += adj + sign*dep
		}
		var duePaise int64
		for i := 1; i <= st.MonthsDue; i++ {
			duePaise += plan.amount(i)
			if _, ok := posted[plan.monthKey(i)]; !ok && !(plan.gains() && plan.amount(i) <= 0) {
				st.MonthsNotPosted = append(st.MonthsNotPosted, plan.monthKey(i))
			}
		}
		st.Due = PaiseToRupees(duePaise)
	}
	months := make([]string, 0, len(posted))
	for month := range posted {
		months = append(months, month)
	}
	sort.Strings(months)
	var postedPaise int64
	for _, month := range months {
		p := posted[month]
		postedPaise += p.amount
		by := p.postedBy
		if by == "" {
			by = glBeforeAttribution
		}
		st.Postings = append(st.Postings, map[string]interface{}{"month": month, "amount": PaiseToRupees(p.amount), "dated": p.postedAt, "posted_by": by})
	}
	st.MonthsPosted, st.Posted = len(months), PaiseToRupees(postedPaise)

	// Depreciation (and appreciation) months are listed under Depreciation, one
	// row a month; the GL table keeps capitalisation and disposal.
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT to_char(created_at, 'YYYY-MM-DD HH24:MI'), document_type, account_code, debit, credit, COALESCE(posted_by, '')
		FROM %s.gl_postings WHERE document_id = $1 AND document_type IN ('Asset', 'Asset-Disposal')
		  AND COALESCE(idempotency_key, '') NOT LIKE '%%:DEP:%%' AND COALESCE(idempotency_key, '') NOT LIKE '%%:ADJ:APR:%%'
		ORDER BY created_at, posting_id`, schema), assetID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var at, docType, account, by string
		var debit, credit int64
		if err := rows.Scan(&at, &docType, &account, &debit, &credit, &by); err != nil {
			rows.Close()
			return nil, err
		}
		if by == "" {
			by = glBeforeAttribution
		}
		lc.GL = append(lc.GL, map[string]interface{}{
			"posted_at": at, "event": map[string]string{"Asset": "Capitalised", "Asset-Disposal": "Disposed"}[docType],
			"account_code": account, "debit": PaiseToRupees(debit), "credit": PaiseToRupees(credit), "posted_by": by,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	tr, err := db.DB.Query(fmt.Sprintf(`
		SELECT to_char(created_at, 'YYYY-MM-DD HH24:MI'), COALESCE(user_id, ''), COALESCE(details, '')
		FROM %s.audit_logs WHERE action = 'ASSET_TRANSFER' AND details LIKE $1 ORDER BY created_at`, schema), "Asset "+assetID+" transferred%")
	if err == nil {
		for tr.Next() {
			var at, by, details string
			if tr.Scan(&at, &by, &details) == nil {
				lc.Transfers = append(lc.Transfers, map[string]interface{}{"at": at, "by": by, "detail": details})
			}
		}
		if err := tr.Err(); err != nil {
			return nil, err
		}
		tr.Close()
	}

	word := "Depreciation"
	if plan.gains() {
		word = "Appreciation"
	}
	if entry.Status == "Capitalised" && !planned && plan.moves() {
		lc.Gaps = append(lc.Gaps, "No useful life or capitalisation date is recorded, so no depreciation is worked out or posted for this asset.")
	}
	if entry.Status == "Capitalised" && len(st.MonthsNotPosted) > 0 {
		closed, err := closedDepreciationMonths(schema, assetID, st.MonthsNotPosted)
		if err != nil {
			return nil, err
		}
		var pending []string
		var pendingPaise int64
		for i := 1; i <= st.MonthsDue; i++ {
			month := plan.monthKey(i)
			if _, done := posted[month]; done || (plan.gains() && plan.amount(i) <= 0) {
				continue
			}
			if reason, isClosed := closed[month]; isClosed {
				lc.Gaps = append(lc.Gaps, fmt.Sprintf("%s for %s is not posted: %s.", word, month, reason))
				continue
			}
			pending = append(pending, month)
			pendingPaise += plan.amount(i)
		}
		if len(pending) > 0 {
			span := pending[0]
			if len(pending) > 1 {
				span = pending[0] + " to " + pending[len(pending)-1]
			}
			lc.Gaps = append(lc.Gaps, fmt.Sprintf("%d month(s) of %s (%.2f, %s) have ended but are not posted yet - the monthly run posts them, or an Accountant can choose Run depreciation.",
				len(pending), strings.ToLower(word), PaiseToRupees(pendingPaise), span))
		}
	}
	if entry.Status == "Disposed" && data["disposal_proceeds"] == nil {
		// Disposed before Batch D: that entry stands as it was posted.
		lc.Gaps = append(lc.Gaps, "Disposed before depreciation was posted: the disposal wrote off only the remaining net block, the depreciated part stayed in 1400, and no sale proceeds are recorded.")
	}
	if lc.Schedule == nil {
		lc.Schedule = []AssetScheduleLine{}
	}
	if lc.GL == nil {
		lc.GL = []map[string]interface{}{}
	}
	if lc.Transfers == nil {
		lc.Transfers = []map[string]interface{}{}
	}
	if lc.Gaps == nil {
		lc.Gaps = []string{}
	}
	return lc, nil
}

// assetSourceText says where an asset came from.
func assetSourceText(a *AssetRegisterEntry) string {
	switch {
	case a.SourceGRN != "":
		return "Goods receipt " + a.SourceGRN
	case a.SourceIssue != "":
		return "Stock issue " + a.SourceIssue
	}
	return "Entered by hand"
}
