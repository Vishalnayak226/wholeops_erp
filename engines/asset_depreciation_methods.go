// engines: the low-value write-off and written-down-value depreciation an asset
// takes when it is capitalised (items 618.3 and 618.4).

package engines

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// 618.3: an asset that costs less than the threshold stays on the register
// (who has it, where it is) but is depreciated in full in the month it is
// capitalised. 618.4: an asset whose category is listed in the WDV rates is
// depreciated on its written-down value at that rate a year; every other asset
// stays straight line. Both are decided once, at capitalisation, and stamped
// on the asset (low_value_writeoff, depreciation_method, wdv_rate). So a later
// change to either setting never re-plans an asset already on the books, and
// an asset capitalised before these settings existed keeps its plan.

const (
	SettingAssetLowValue = "assets.low_value_writeoff"
	SettingAssetWDVRates = "assets.wdv_rates"
	assetMethodWDV       = "WDV"
)

func init() {
	zero, top := 0.0, 10000000.0
	RegisterSetting(SettingDefinition{Key: SettingAssetLowValue, Module: "Assets", Label: "Write off assets costing less than",
		Type: SettingTypeFloat, Default: "5000", Unit: "₹", Min: &zero, Max: &top,
		Description: "Such an asset stays on the register and is depreciated in full in the month it is capitalised. 0 turns this off."})
	RegisterSetting(SettingDefinition{Key: SettingAssetWDVRates, Module: "Assets", Label: "Written down value rates", Type: SettingTypeString,
		Default: "", Description: "Category=rate % a year, for example: Computers=40, Furniture=10. A listed category depreciates on its written down value; the rest straight line."})
	settingChangeHooks[SettingAssetWDVRates] = func(_, _, to, _ string) error {
		if _, bad := parseWDVRates(to); bad != "" {
			return &ValidationError{Code: "GLOBAL-0002", Message: fmt.Sprintf("Written down value rates: %q is not Category=rate, for example Computers=40, with a rate above 0 and below 100.", bad)}
		}
		return nil
	}
}

// parseWDVRates reads the setting into lower-case category -> % a year. bad is
// the first entry it cannot read ("" when all are good); the save refuses it,
// and a reader skips it.
func parseWDVRates(s string) (m map[string]float64, bad string) {
	m = map[string]float64{}
	for _, p := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ';' }) {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		name, rate, ok := strings.Cut(p, "=")
		name = strings.ToLower(strings.TrimSpace(name))
		r, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(rate), "%")), 64)
		if !ok || name == "" || err != nil || r <= 0 || r >= 100 {
			if bad == "" {
				bad = p
			}
			continue
		}
		m[name] = r
	}
	return m, bad
}

// stampAssetDepreciationMethod decides an asset's plan from this client's
// settings as it is capitalised (and for a Draft's preview). costPaise is
// what capitalisation posts to 1400. 672.4: a company item decides first - an
// asset of one that gains or holds its value has no depreciation at all, and
// its own yearly % is a written-down-value rate.
func stampAssetDepreciationMethod(tenantID string, data map[string]interface{}, costPaise int64) error {
	delete(data, "low_value_writeoff")
	delete(data, "depreciation_method")
	delete(data, "wdv_rate")
	itemRate, err := stampCompanyItemValue(tenantID, data)
	if err != nil {
		return fmt.Errorf("could not read the asset's company item: %w", err)
	}
	if assetHoldsValue(data) {
		return nil
	}
	if limit := GetSettingFloat(tenantID, SettingAssetLowValue); limit > 0 && costPaise < RupeesToPaise(limit) {
		data["low_value_writeoff"] = true
		return nil
	}
	if itemRate > 0 {
		data["depreciation_method"] = assetMethodWDV
		data["wdv_rate"] = itemRate
		return nil
	}
	rates, _ := parseWDVRates(GetSettingString(tenantID, SettingAssetWDVRates))
	if r, ok := rates[strings.ToLower(strings.TrimSpace(strField(data, "category")))]; ok {
		data["depreciation_method"] = assetMethodWDV
		data["wdv_rate"] = r
	}
	return nil
}

// method names the plan for the asset screens: "Straight line",
// "WDV", "Low value", "Appreciation" or "Stays the same" (672.4).
func (p assetDepPlan) method() string {
	switch {
	case p.gains():
		return "Appreciation"
	case p.holds:
		return valueSame
	case p.lowValue:
		return "Low value"
	case p.wdvRate > 0:
		return assetMethodWDV
	}
	return "Straight line"
}

// wdvSchedule is a WDV plan's monthly charges, month i at [i-1]. Each life
// year charges the rate on the value the asset opened that year with, spread
// evenly over its months. An impairment or revaluation restarts the spread
// from its month on the new book value. The last month of the life writes off
// what is left, so the months still add up to cost exactly.
func (p assetDepPlan) wdvSchedule() []int64 {
	out := make([]int64, p.months)
	book := p.baseCost
	if book <= 0 {
		book = p.costPaise
	}
	resetAt := map[int]int64{}
	for _, r := range p.rebases {
		resetAt[r.idx] = r.book
	}
	var per, rest int64 // this stretch's monthly charge, and what it has still to charge
	left := 0           // months left in this stretch
	for i := 1; i <= p.months; i++ {
		b, reset := resetAt[i]
		if reset {
			book = b
		}
		if reset || (i-1)%12 == 0 {
			left = 12 - (i-1)%12
			if end := p.months - i + 1; left > end {
				left = end
			}
			rest = int64(math.Round(float64(book) * p.wdvRate / 100 * float64(left) / 12))
			per = rest / int64(left)
		}
		charge := per
		if left == 1 {
			charge = rest
		}
		if i == p.months || charge > book {
			charge = book
		}
		if charge < 0 {
			charge = 0
		}
		out[i-1] = charge
		book -= charge
		rest -= charge
		left--
	}
	return out
}
