// engines: the Income-tax Act depreciation book - blocks of assets at the Act's
// rates, worked out beside the Companies Act book and never posted (item 646.17).

package engines

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"wholeops_erp/db"
)

// Section 32 depreciates a block, not an asset: every asset of one class at one
// rate. A year's block is what it opened with, plus what was put to use, less
// the money received for what was sold (never its cost). An asset used for less
// than 180 days in its first year takes half the rate. When the money received
// is more than the block, the excess is a short-term gain; when the last asset
// goes and a balance is left, that balance is a short-term loss (section 50).
// Revaluation, impairment and the low-value write-off are Companies Act entries
// and are left out. GST claimed as credit is never in an asset's cost (646.15).

const (
	SettingAssetTaxRates   = "assets.tax_rates"
	SettingAssetTaxOpening = "assets.tax_opening"
	taxNoRate              = "No rate set"
)

func init() {
	RegisterSetting(SettingDefinition{Key: SettingAssetTaxRates, Module: "Assets", Label: "Income-tax rates", Type: SettingTypeString,
		Default: "", Description: "Category=rate class, for example: Computers=40, Chairs=10 Furniture, Tables=10 Furniture. Categories with one class and rate are one block. Used only in the Income-tax depreciation report."})
	RegisterSetting(SettingDefinition{Key: SettingAssetTaxOpening, Module: "Assets", Label: "Income-tax opening values", Type: SettingTypeString,
		Default: "", Description: "The 1 April the values are for, then each block, for example: 2026-04-01, Furniture 10=250000, Computers 40=90000. Blank works from the asset register alone."})
	settingChangeHooks[SettingAssetTaxRates] = func(_, _, to, _ string) error {
		if _, bad := parseTaxRates(to); bad != "" {
			return &ValidationError{Code: "GLOBAL-0002", Message: fmt.Sprintf("Income-tax rates: %q is not Category=rate, for example Computers=40, with a rate from 0 to 100.", bad)}
		}
		return nil
	}
	settingChangeHooks[SettingAssetTaxOpening] = func(_, _, to, _ string) error {
		if _, _, bad := parseTaxOpening(to); bad != "" {
			return &ValidationError{Code: "GLOBAL-0002", Message: fmt.Sprintf("Income-tax opening values: cannot use %q. Enter a 1 April first, then each block, for example 2026-04-01, Computers 40=90000.", bad)}
		}
		return nil
	}

	registerAssetReport("income-tax-depreciation", "Income-tax depreciation",
		"What depreciation does the Income-tax Act allow this year?",
		"Each block for the year to 31 March: opening, additions, money received, depreciation and closing, beside the Companies Act net block. Nothing is posted.", []string{"Asset"},
		[]ReportColumn{{Key: "block", Label: "Block"}, {Key: "year", Label: "Year"}, {Key: "rate", Label: "Rate %"},
			companyMoney("opening", "Opening"), companyMoney("added", "Added, 180 days or more"), companyMoney("added_late", "Added, under 180 days"),
			companyMoney("received", "Sold for"), companyMoney("depreciation", "Depreciation"), companyMoney("closing", "Closing"),
			companyMoney("gain", "Short-term gain"), companyMoney("loss", "Short-term loss"),
			companyMoney("book_net", "Companies Act net"), companyMoney("difference", "Books less tax")},
		[]ReportParam{{Key: "as_on", Label: "Year of", Type: "date"}}, incomeTaxDepreciation, incomeTaxBlockAssets)
}

// taxBlock is one class of assets at one rate.
type taxBlock struct {
	name string
	rate float64
}

func taxBlockName(class string, rate float64) string {
	return class + " " + strconv.FormatFloat(rate, 'f', -1, 64) + "%"
}

func settingEntries(s string) []string {
	var out []string
	for _, p := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ';' }) {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func taxRate(s string) (float64, bool) {
	r, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64)
	return r, err == nil && r >= 0 && r <= 100
}

// parseTaxRates reads the setting into lower-case category -> block. bad is the
// first entry it cannot read.
func parseTaxRates(s string) (map[string]taxBlock, string) {
	out, bad := map[string]taxBlock{}, ""
	for _, p := range settingEntries(s) {
		category, value, ok := strings.Cut(p, "=")
		category = strings.TrimSpace(category)
		words := strings.Fields(value)
		if !ok || category == "" || len(words) == 0 {
			bad = firstNonEmpty(bad, p)
			continue
		}
		rate, ok := taxRate(words[0])
		if !ok {
			bad = firstNonEmpty(bad, p)
			continue
		}
		class := firstNonEmpty(strings.Join(words[1:], " "), category)
		out[strings.ToLower(category)] = taxBlock{taxBlockName(class, rate), rate}
	}
	return out, bad
}

// taxOpening is a block's written-down value on the opening day.
type taxOpening struct {
	taxBlock
	paise int64
}

// parseTaxOpening reads the opening day ("" when none is set) and each block's
// value, keyed by its lower-case name.
func parseTaxOpening(s string) (string, map[string]taxOpening, string) {
	entries := settingEntries(s)
	if len(entries) == 0 {
		return "", nil, ""
	}
	day := entries[0]
	if _, err := time.Parse("2006-01-02", day); err != nil || !strings.HasSuffix(day, "-04-01") {
		return "", nil, day
	}
	out, bad := map[string]taxOpening{}, ""
	for _, p := range entries[1:] {
		block, value, ok := strings.Cut(p, "=")
		words := strings.Fields(block)
		amount, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if !ok || len(words) < 2 || err != nil || amount < 0 || amount > 1e12 {
			bad = firstNonEmpty(bad, p)
			continue
		}
		rate, ok := taxRate(words[len(words)-1])
		if !ok {
			bad = firstNonEmpty(bad, p)
			continue
		}
		name := taxBlockName(strings.Join(words[:len(words)-1], " "), rate)
		out[strings.ToLower(name)] = taxOpening{taxBlock{name, rate}, RupeesToPaise(amount)}
	}
	return day, out, bad
}

// taxYearOf is the year, by its first calendar year, a day falls in. The tax
// year is April to March whatever the client's own financial year is.
func taxYearOf(day string) int {
	d, err := time.Parse("2006-01-02", day)
	if err != nil {
		return 0
	}
	if d.Month() < time.April {
		return d.Year() - 1
	}
	return d.Year()
}

func taxYearLabel(y int) string { return fmt.Sprintf("%d-%02d", y, (y+1)%100) }
func taxYearEnd(y int) string   { return fmt.Sprintf("%d-03-31", y+1) }

// taxAsset is one asset as the tax book sees it.
type taxAsset struct {
	id, code, category string
	used, sold         string // days; sold is "" while it is held
	cost, received     int64
	block              taxBlock
}

// daysUsed counts the first year's days, the day it was put to use included.
func (a taxAsset) daysUsed() int { return daysApart(a.used, taxYearEnd(taxYearOf(a.used))) + 1 }

// taxYear is one block's year in paise.
type taxYear struct {
	block                                       taxBlock
	opening, added, late, received              int64
	depreciation, closing, gain, loss, bookNett int64
}

// close works out the year. empty says no asset is left in the block.
func (y *taxYear) close(empty bool) {
	base := y.opening + y.added + y.late - y.received
	switch {
	case base < 0:
		y.gain = -base
	case empty:
		y.loss = base
	default:
		late := y.late
		if late > base { // sales eat into the late additions last
			late = base
		}
		y.depreciation = int64(math.Round(float64(base-late)*y.block.rate/100 + float64(late)*y.block.rate/200))
		y.closing = base - y.depreciation
	}
}

// taxAssets reads every asset put to use, at the cost capitalisation posted.
func taxAssets(tenantID, schema string) ([]taxAsset, error) {
	rates, _ := parseTaxRates(GetSettingString(tenantID, SettingAssetTaxRates))
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT d.id, d.data, d.status, COALESCE(g.paise, 0)::bigint,
		       COALESCE(g.day, public.erp_local_date(d.created_at))::text
		  FROM %[1]s.documents d
		  LEFT JOIN (SELECT document_id, SUM(debit - credit) AS paise, MIN(public.erp_local_date(created_at)) AS day
		               FROM %[1]s.gl_postings
		              WHERE document_type = 'Asset' AND account_code = $1 AND idempotency_key LIKE '%%CAPITALIZE%%'
		              GROUP BY document_id) g ON g.document_id = d.id
		 WHERE d.doctype = 'Asset' AND d.deleted_at IS NULL AND d.status IN ('Capitalised', 'Disposed')
		 ORDER BY d.id`, schema), assetAccFixed)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []taxAsset
	for rows.Next() {
		var id, raw, status, day string
		var cost int64
		if err := rows.Scan(&id, &raw, &status, &cost, &day); err != nil {
			return nil, err
		}
		data := map[string]interface{}{}
		if err := json.Unmarshal([]byte(raw), &data); err != nil {
			return nil, fmt.Errorf("asset %s: %v", id, err)
		}
		a := taxAsset{id: id, code: firstNonEmpty(strField(data, "code"), id), category: strField(data, "category"), used: day, cost: cost}
		if d := strField(data, "capitalisation_date"); taxYearOf(d) > 0 {
			a.used = d
		}
		if a.cost == 0 { // it came in without a posting
			a.cost = assetCostPaise(data)
		}
		if status == "Disposed" {
			a.sold = firstNonEmpty(strField(data, "disposal_date"), a.used)
			tax := numFromInterface(data["disposal_cgst"]) + numFromInterface(data["disposal_sgst"]) + numFromInterface(data["disposal_igst"])
			a.received = RupeesToPaise(numFromInterface(data["disposal_proceeds"])) - RupeesToPaise(tax)
		}
		var ok bool
		if a.block, ok = rates[strings.ToLower(strings.TrimSpace(a.category))]; !ok {
			a.block = taxBlock{name: taxNoRate}
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// taxBookYear works every block forward to the wanted year.
func taxBookYear(assets []taxAsset, openDay string, openings map[string]taxOpening, year int) map[string]*taxYear {
	type state struct {
		block   taxBlock
		closing int64
	}
	blocks := map[string]*state{}
	first := year
	for _, a := range assets {
		blocks[strings.ToLower(a.block.name)] = &state{block: a.block}
		if y := taxYearOf(a.used); y < first {
			first = y
		}
	}
	if openDay != "" {
		first = taxYearOf(openDay)
		for k, o := range openings {
			blocks[k] = &state{o.taxBlock, o.paise}
		}
	}
	out := map[string]*taxYear{}
	for y := first; y <= year; y++ {
		end := taxYearEnd(y)
		for k, b := range blocks {
			t := &taxYear{block: b.block, opening: b.closing}
			held, any := 0, false
			for _, a := range assets {
				if strings.ToLower(a.block.name) != k || a.used > end {
					continue
				}
				if openDay != "" && a.sold != "" && a.sold < openDay {
					continue // gone before the opening values
				}
				any = true
				if a.sold == "" || a.sold > end {
					held++
				}
				if taxYearOf(a.used) == y && (openDay == "" || a.used >= openDay) {
					if a.daysUsed() < 180 {
						t.late += a.cost
					} else {
						t.added += a.cost
					}
				}
				if a.sold != "" && taxYearOf(a.sold) == y {
					t.received += a.received
				}
			}
			t.close(any && held == 0)
			b.closing = t.closing
			if y == year {
				out[k] = t
			}
		}
	}
	return out
}

// taxBook is what both the report and its details read.
func taxBook(tenantID string, p map[string]string) (int, []taxAsset, map[string]*taxYear, map[string]int64, error) {
	if err := reportDates(p, "as_on"); err != nil {
		return 0, nil, nil, nil, err
	}
	year := taxYearOf(firstNonEmpty(strings.TrimSpace(p["as_on"]), BusinessToday()))
	if last := taxYearOf(BusinessToday()); year > last {
		return 0, nil, nil, nil, &ValidationError{Code: "GLOBAL-0002", SubFor: "as_on", Message: fmt.Sprintf("%s has not started. Choose %s or earlier.", taxYearLabel(year), taxYearLabel(last))}
	}
	openDay, openings, _ := parseTaxOpening(GetSettingString(tenantID, SettingAssetTaxOpening))
	if openDay != "" && year < taxYearOf(openDay) {
		return 0, nil, nil, nil, &ValidationError{Code: "GLOBAL-0002", SubFor: "as_on", Message: "The opening values start on " + openDay + ". Choose a later year."}
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return 0, nil, nil, nil, err
	}
	assets, err := taxAssets(tenantID, schema)
	if err != nil {
		return 0, nil, nil, nil, err
	}
	moves, err := assetMovements(tenantID, map[string]string{"to": taxYearEnd(year)})
	if err != nil {
		return 0, nil, nil, nil, err
	}
	net := map[string]int64{}
	for _, m := range moves {
		net[m.id] = m.closing() - m.depClosing()
	}
	blocks := taxBookYear(assets, openDay, openings, year)
	for _, a := range assets {
		if b := blocks[strings.ToLower(a.block.name)]; b != nil {
			b.bookNett += net[a.id]
		}
	}
	return year, assets, blocks, net, nil
}

func incomeTaxDepreciation(tenantID string, p map[string]string) ([]map[string]interface{}, error) {
	year, _, blocks, _, err := taxBook(tenantID, p)
	if err != nil {
		return nil, err
	}
	keys := sortedStringKeys(blocks)
	sort.SliceStable(keys, func(i, j int) bool { // what needs a rate goes last
		return blocks[keys[i]].block.name != taxNoRate && blocks[keys[j]].block.name == taxNoRate
	})
	r := PaiseToRupees
	out := []map[string]interface{}{}
	for _, k := range keys {
		b := blocks[k]
		if b.opening == 0 && b.added == 0 && b.late == 0 && b.received == 0 && b.bookNett == 0 {
			continue
		}
		out = append(out, map[string]interface{}{"block": b.block.name, "year": taxYearLabel(year), "rate": b.block.rate,
			"opening": r(b.opening), "added": r(b.added), "added_late": r(b.late), "received": r(b.received),
			"depreciation": r(b.depreciation), "closing": r(b.closing), "gain": r(b.gain), "loss": r(b.loss),
			"book_net": r(b.bookNett), "difference": r(b.bookNett - b.closing)})
	}
	return out, nil
}

func incomeTaxBlockAssets(tenantID, rowKey string, p map[string]string) ([]map[string]interface{}, error) {
	year, assets, _, net, err := taxBook(tenantID, p)
	if err != nil {
		return nil, err
	}
	out := []map[string]interface{}{}
	for _, a := range assets {
		if a.block.name != rowKey || a.used > taxYearEnd(year) || (a.sold != "" && taxYearOf(a.sold) < year) {
			continue
		}
		row := map[string]interface{}{"asset": a.code, "category": a.category, "put_to_use": a.used, "days_first_year": a.daysUsed(),
			"cost": PaiseToRupees(a.cost), "sold_on": "", "sold_for": 0.0, "book_net": PaiseToRupees(net[a.id])}
		if a.sold != "" && taxYearOf(a.sold) == year {
			row["sold_on"], row["sold_for"] = a.sold, PaiseToRupees(a.received)
		}
		out = append(out, row)
	}
	return out, nil
}
