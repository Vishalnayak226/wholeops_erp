// engines: assets that gain value or hold it - the yearly % of a company item, posted month by
// month to the revaluation reserve.

package engines

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
	"wholeops_erp/db"
)

// Items 672.3 and 672.4 (ask 672, the owner's "it will have appreciation &
// depriciation" and "Auto posted in accounting"). A company item says what its
// assets do: lose value (depreciation, asset_depreciation.go), gain value or
// stay the same. The answer is stamped on the asset when it is capitalised
// (value_change, appreciation_rate), like the depreciation method, so a later
// change to the item never re-plans an asset already on the books.
//
//   * Appreciation for a month: Dr 1400 Fixed Assets, Cr 3500 Revaluation
//     Reserve, dated the month's last day. It is never income: a gain nobody
//     has been paid for goes to the reserve, and moves to retained earnings
//     only when the asset is sold (the same release a revaluation has).
//   * A year's gain is the % of the value the asset opened that year with,
//     spread evenly over its months, so it compounds yearly - the mirror of the
//     written-down-value plan. An impairment or revaluation restarts it from
//     its month on the new book value.
//   * The same rules as depreciation: one key per asset per month, a month in a
//     closed period is reported and posts after the period is reopened.

// assetAppreciationMark is in the key of every appreciation posting. ":ADJ:"
// keeps the control reports reading it as what it is, a change of value.
const assetAppreciationMark = ":ADJ:APR:"

func assetAppreciationKey(assetID, month string) string {
	return fmt.Sprintf("Asset:%s%s%s", assetID, assetAppreciationMark, month)
}

// assetHoldsValue reports whether an asset is not depreciated: it gains value
// or stays the same.
func assetHoldsValue(data map[string]interface{}) bool {
	v := strField(data, "value_change")
	return v == valueGains || v == valueSame
}

// stampCompanyItemValue copies what the asset's company item says about its
// value onto the asset, and returns the item's own yearly depreciation %
// (0 = none). An asset of no company item keeps what it has.
func stampCompanyItemValue(tenantID string, data map[string]interface{}) (float64, error) {
	code := strings.TrimSpace(strField(data, "item_code"))
	if code == "" {
		return 0, nil
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return 0, err
	}
	item, ok, err := lookupCompanyItem(schema, code)
	if err != nil || !ok || strField(item.Data, "kind") != companyKindAsset {
		return 0, err
	}
	change := strField(item.Data, "value_change")
	if change == "" {
		change = valueLoses
	}
	data["value_change"] = change
	delete(data, "appreciation_rate")
	switch change {
	case valueGains:
		data["appreciation_rate"] = numFromInterface(item.Data["appreciation_rate"])
		delete(data, "useful_life_years")
		return 0, nil
	case valueSame:
		delete(data, "useful_life_years")
		return 0, nil
	}
	rate := numFromInterface(item.Data["depreciation_rate"])
	if numFromInterface(data["useful_life_years"]) <= 0 {
		if life := companyItemLife(numFromInterface(item.Data["useful_life_years"]), rate); life > 0 {
			data["useful_life_years"] = life
		}
	}
	return rate, nil
}

// assetValuePlan is an asset's monthly plan whichever way its value goes: the
// depreciation plan, or for an asset that holds its value one whose months are
// appreciation (gainRate) or nothing (gainRate 0).
func assetValuePlan(data map[string]interface{}, capDate string, now time.Time) (assetDepPlan, bool) {
	if !assetHoldsValue(data) {
		return assetDepreciationPlan(data, capDate)
	}
	if capDate == "" {
		capDate = strField(data, "capitalisation_date")
	}
	plan := assetDepPlan{costPaise: assetCostPaise(data), baseCost: assetCostBaseline(data), rebases: assetRebases(data), holds: true}
	if strField(data, "value_change") == valueGains {
		plan.gainRate = numFromInterface(data["appreciation_rate"])
	}
	t, err := time.Parse("2006-01-02", capDate)
	if err != nil || plan.costPaise <= 0 {
		return plan, false
	}
	plan.start = time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	// It has no last month: plan whole years to at least a year past today, so
	// the months due and the ones shown ahead are always inside it.
	ended := (now.Year()-plan.start.Year())*12 + int(now.Month()) - int(plan.start.Month())
	plan.months = 60
	if need := (ended + 12 + 11) / 12 * 12; need > plan.months {
		plan.months = need
	}
	plan.wdv = plan.gainSchedule()
	return plan, true
}

// gainSchedule is an appreciating plan's monthly gains, month i at [i-1].
func (p assetDepPlan) gainSchedule() []int64 {
	out := make([]int64, p.months)
	if p.gainRate <= 0 {
		return out
	}
	resetAt := map[int]int64{}
	for _, r := range p.rebases {
		resetAt[r.idx] = r.book
	}
	book := p.baseCost
	var per, rest int64
	left := 0
	for i := 1; i <= p.months; i++ {
		b, reset := resetAt[i]
		if reset {
			book = b
		}
		if reset || (i-1)%12 == 0 {
			left = 12 - (i-1)%12
			rest = int64(math.Round(float64(book) * p.gainRate / 100 * float64(left) / 12))
			per = rest / int64(left)
		}
		gain := per
		if left == 1 {
			gain = rest
		}
		out[i-1] = gain
		book += gain
		rest -= gain
		left--
	}
	return out
}

// loadAssetAppreciationPostings returns the asset's posted months of
// appreciation (YYYY-MM -> its 3500 credit).
func loadAssetAppreciationPostings(q assetRowsQuerier, schema, assetID string) (map[string]assetDepPosting, error) {
	return loadAssetMonthPostings(q, schema, assetID, assetAccRevalReserve, assetAppreciationMark)
}

// postAssetAppreciationMonth posts one month of an asset's gain and carries
// its cost and reserve up with it, in one transaction under the asset's row
// lock (postAssetDepreciationMonth's rules). It reports false when the month
// is posted already, has no gain, or the asset is no longer Capitalised.
func postAssetAppreciationMonth(tenantID, schema, assetID string, plan assetDepPlan, i int) (bool, error) {
	amount := plan.amount(i)
	if amount <= 0 {
		return false, nil
	}
	tx, err := db.DB.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	if err := SetAuditActorTx(tx, "system"); err != nil {
		return false, err
	}
	data, status, err := lockDocTx(tx, schema, "Asset", assetID)
	if err != nil {
		return false, err
	}
	if status != "Capitalised" {
		return false, nil
	}
	key := assetAppreciationKey(assetID, plan.monthKey(i))
	var exists bool
	if err := tx.QueryRow(fmt.Sprintf(`SELECT EXISTS(SELECT 1 FROM %s.gl_postings WHERE idempotency_key = $1)`, schema), key).Scan(&exists); err != nil {
		return false, err
	}
	if exists {
		return false, nil
	}
	monthEnd := plan.monthEnd(i).Format("2006-01-02")
	if err := PostDoubleEntryTx(tx, tenantID, schema, "Asset", assetID,
		map[string]int64{assetAccFixed: amount}, map[string]int64{assetAccRevalReserve: amount}, monthEnd, key,
		PostingOptions{PostedAt: monthEnd + " 23:59:59"}); err != nil {
		return false, err
	}
	data["original_cost_paise"] = float64(assetCostBaseline(data))
	data["capitalised_paise"] = float64(assetCostPaise(data) + amount)
	data["revaluation_reserve_paise"] = numFromInterface(data["revaluation_reserve_paise"]) + float64(amount)
	raw, err := json.Marshal(data)
	if err != nil {
		return false, err
	}
	if _, err := tx.Exec(fmt.Sprintf(`UPDATE %s.documents SET data = $1, updated_at = CURRENT_TIMESTAMP WHERE doctype = 'Asset' AND id = $2`, schema), raw, assetID); err != nil {
		return false, err
	}
	return true, tx.Commit()
}

// capitaliseReceivedCompanyAssets puts on the books every received company
// asset still in Draft: its receipt could not post it (a closed month, say).
// What still cannot post is returned with its reason, asset by asset.
func capitaliseReceivedCompanyAssets(tenantID, schema string) ([]AssetDepreciationOutcome, error) {
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT a.id, COALESCE(a.data->>'code', a.id) FROM %[1]s.documents a
		WHERE a.doctype = 'Asset' AND a.status = 'Draft' AND a.deleted_at IS NULL AND COALESCE(a.data->>'source_grn', '') <> ''
		  AND EXISTS (SELECT 1 FROM %[1]s.documents c WHERE c.doctype = $1 AND c.deleted_at IS NULL
		              AND (c.data->>'code' = a.data->>'item_code' OR c.id = a.data->>'item_code'))
		ORDER BY a.id`, schema), CompanyItemDoctype)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type draft struct{ id, code string }
	var drafts []draft
	for rows.Next() {
		var d draft
		if err := rows.Scan(&d.id, &d.code); err != nil {
			return nil, err
		}
		drafts = append(drafts, d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	var waiting []AssetDepreciationOutcome
	for _, d := range drafts {
		if err := CapitalizeAssetWithGST(tenantID, d.id, 0, AssetGSTInput{Actor: "system"}); err != nil {
			waiting = append(waiting, AssetDepreciationOutcome{AssetID: d.id, Code: d.code, MonthsPosted: []string{},
				Skipped: []AssetDepreciationSkip{}, Note: "not on the books yet: " + err.Error()})
		}
	}
	return waiting, nil
}
