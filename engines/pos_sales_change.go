// engines: why till sales changed - each store's change between two periods
// split into bills, units a bill, price, items sold, discount and returns.

package engines

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"wholeops_erp/db"
)

// Item 647.1 (ask 647, smarter ERP). "Store sales vs the usual weekday" says
// that a store moved; this says why. Net sales are written as
//
//	bills x units a bill x full price a unit x (1 - discount) - returns
//
// and the change is walked one factor at a time, so the parts always add up to
// the change. The full-price step is split again: the same items at another
// price is Price, and the rest is Items sold (dearer or cheaper things sold).
// The parts are arithmetic on the bills. They say where the change sits, not
// what a customer was thinking.

const (
	salesChangePrevious = "Previous period"
	salesChangeLastYear = "Same days last year"
	salesChangeStores   = "Stores"
	salesChangeCats     = "Categories"
	salesChangeMaxDays  = 366
	salesChangeMaxItems = 200 // items in a store's detail, biggest change first
	salesChangeNoCat    = "No category"
)

func init() {
	reportQuestions["why-sales-changed"] = reportQuestion{"Why did sales go up or down?",
		"Each store's till sales against an earlier period, with the change split into bills, units a bill, price, items sold, discount and returns. The parts add up to the change."}
	money := func(key, label string) ReportColumn { return ReportColumn{Key: key, Label: label, Total: true} }
	RegisterReport(ReportDefinition{ID: "why-sales-changed", Label: "Why sales changed", Category: "Sales",
		Params: []ReportParam{{Key: "from", Label: "From (blank: last 7 days)", Type: "date"}, {Key: "to", Label: "To (blank: yesterday)", Type: "date"},
			{Key: "compare", Label: "Against", Type: "select", Options: salesChangePrevious + "," + salesChangeLastYear},
			{Key: "show", Label: "Show", Type: "select", Options: salesChangeStores + "," + salesChangeCats},
			{Key: "location", Label: "Store", Type: "text"}},
		Columns: []ReportColumn{{Key: "store", Label: "Store"}, {Key: "category", Label: "Category"},
			money("before", "Sales before"), money("now", "Sales now"), money("change", "Change"), {Key: "change_pct", Label: "Change %"},
			{Key: "main", Label: "Main reason"},
			money("bills", "Bills"), money("units", "Units a bill"), money("price", "Price"), money("mix", "Items sold"),
			money("discount", "Discount"), money("returns", "Returns"),
			money("bills_before", "Bills before"), money("bills_now", "Bills now"), money("asked", "Asked, not in stock")},
		StoreKey: "store", ReadTypes: []string{"POSCart", "ReturnRequest"},
		Run: WhySalesChanged, HasDrillDown: true, DrillDown: whySalesChangedItems})
}

// salesChangeSpan is the two periods, first and last day of each.
type salesChangeSpan struct{ from, to, pastFrom, pastTo string }

func salesChangeDates(p map[string]string) (salesChangeSpan, error) {
	var s salesChangeSpan
	if err := reportDates(p, "from", "to"); err != nil {
		return s, err
	}
	const day = "2006-01-02"
	s.from, s.to = strings.TrimSpace(p["from"]), strings.TrimSpace(p["to"])
	if s.to == "" {
		t, _ := time.Parse(day, BusinessToday())
		s.to = t.AddDate(0, 0, -1).Format(day)
	}
	to, _ := time.Parse(day, s.to)
	if s.from == "" {
		s.from = to.AddDate(0, 0, -6).Format(day)
	}
	from, _ := time.Parse(day, s.from)
	if to.Before(from) {
		return s, &ValidationError{Code: "GLOBAL-0002", SubFor: "to", Message: "the last day is before the first day"}
	}
	days := int(math.Round(to.Sub(from).Hours()/24)) + 1
	if days > salesChangeMaxDays {
		return s, &ValidationError{Code: "GLOBAL-0002", SubFor: "from", Message: fmt.Sprintf("choose at most %d days", salesChangeMaxDays)}
	}
	back := days
	switch strings.TrimSpace(p["compare"]) {
	case "", salesChangePrevious:
	case salesChangeLastYear:
		// 52 whole weeks, so a Saturday is compared with a Saturday.
		back = 364
		if days > back {
			return s, &ValidationError{Code: "GLOBAL-0002", SubFor: "from", Message: "choose at most 364 days to compare with last year"}
		}
	default:
		return s, &ValidationError{Code: "GLOBAL-0002", SubFor: "compare", Message: fmt.Sprintf("%q is not a period to compare with", p["compare"])}
	}
	s.pastFrom, s.pastTo = from.AddDate(0, 0, -back).Format(day), to.AddDate(0, 0, -back).Format(day)
	return s, nil
}

// salesChangeLine is one line of a bill or of a return. now says which period.
type salesChangeLine struct {
	now               bool
	store, bill, sku  string
	qty, full, net    float64 // full is the value before any discount
	returned          float64
	category, product string
}

// salesChangeFig is one period's figures for a store, category or item.
type salesChangeFig struct {
	bills                    map[string]bool
	qty, full, net, returned float64
	skuQty, skuFull          map[string]float64
}

func newSalesChangeFig() *salesChangeFig {
	return &salesChangeFig{bills: map[string]bool{}, skuQty: map[string]float64{}, skuFull: map[string]float64{}}
}

func (f *salesChangeFig) add(l *salesChangeLine) {
	f.returned += l.returned
	if l.bill == "" {
		return
	}
	f.bills[l.bill] = true
	f.qty += l.qty
	f.full += l.full
	f.net += l.net
	f.skuQty[l.sku] += l.qty
	f.skuFull[l.sku] += l.full
}

func (f *salesChangeFig) sales() float64 { return f.net - f.returned }

// salesChangeParts is the change in rupees, one part a factor.
type salesChangeParts struct{ bills, units, price, mix, discount, returns float64 }

// splitSalesChange walks the change from a to b one factor at a time. Every
// part is rounded to the paisa and Items sold takes what rounding leaves, so
// the parts add up to the change shown.
func splitSalesChange(a, b *salesChangeFig) salesChangeParts {
	var p salesChangeParts
	change := round2(round2(b.sales()) - round2(a.sales()))
	p.returns = round2(a.returned - b.returned)
	usable := func(f *salesChangeFig) bool { return len(f.bills) > 0 && f.qty > 0 && f.full > 0 }
	if !usable(a) || !usable(b) {
		// Nothing sold in one of the periods: there is no bill to compare, so
		// all of it is bills won or lost.
		p.bills = round2(change - p.returns)
		return p
	}
	b0, b1 := float64(len(a.bills)), float64(len(b.bills))
	u0, u1 := a.qty/b0, b.qty/b1
	f0 := a.full / a.qty
	k0, k1 := a.net/a.full, b.net/b.full // the share of the full price kept
	p.bills = round2((b1 - b0) * u0 * f0 * k0)
	p.units = round2(b1 * (u1 - u0) * f0 * k0)
	skus := make([]string, 0, len(b.skuQty))
	for sku := range b.skuQty {
		skus = append(skus, sku)
	}
	sort.Strings(skus) // the same order each run, so the paisa never flickers
	for _, sku := range skus {
		if q0, q1 := a.skuQty[sku], b.skuQty[sku]; q0 > 0 && q1 > 0 {
			p.price += q1 * (b.skuFull[sku]/q1 - a.skuFull[sku]/q0) * k0
		}
	}
	p.price = round2(p.price)
	p.discount = round2(b.full * (k1 - k0))
	p.mix = round2(change - p.bills - p.units - p.price - p.discount - p.returns)
	return p
}

// mainReason names the part that pushed hardest the way sales moved.
func (p salesChangeParts) mainReason(change float64) string {
	best, name := 0.0, ""
	for _, c := range []struct {
		v        float64
		up, down string
	}{
		{p.bills, "More bills", "Fewer bills"}, {p.units, "More units a bill", "Fewer units a bill"},
		{p.price, "Higher prices", "Lower prices"}, {p.mix, "Dearer items sold", "Cheaper items sold"},
		{p.discount, "Less discount", "More discount"}, {p.returns, "Fewer returns", "More returns"},
	} {
		if v := c.v * math.Copysign(1, change); change != 0 && v > best {
			best, name = v, c.up
			if change < 0 {
				name = c.down
			}
		}
	}
	if name == "" {
		return "No change"
	}
	return name
}

// loadSalesChange reads both periods' bill lines and returns against those
// bills, and what was asked for and not in stock in the later period.
func loadSalesChange(schema string, s salesChangeSpan, store string) ([]salesChangeLine, []salesChangeLine, error) {
	var lines []salesChangeLine
	between := func(col string) string {
		return fmt.Sprintf(`((%[1]s >= public.erp_day_start($1::date) AND %[1]s < public.erp_day_start($2::date + 1))
			OR (%[1]s >= public.erp_day_start($3::date) AND %[1]s < public.erp_day_start($4::date + 1)))`, col)
	}
	read := func(query string, add func(id, at string, now bool, items []map[string]interface{})) error {
		rows, err := db.DB.Query(query, s.from, s.to, s.pastFrom, s.pastTo, store)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, at string
			var now bool
			var raw []byte
			if err := rows.Scan(&id, &at, &now, &raw); err != nil {
				return err
			}
			var items interface{}
			if len(raw) > 0 {
				if err := json.Unmarshal(raw, &items); err != nil {
					return err
				}
			}
			add(id, at, now, catLineList(items))
		}
		return rows.Err()
	}
	type noFull struct {
		line int
		unit float64
	}
	var fill []noFull
	if err := read(fmt.Sprintf(`
		SELECT d.id, COALESCE(d.data->>'location', ''), d.created_at >= public.erp_day_start($1::date), d.data->'items'
		  FROM %s.documents d
		 WHERE %s AND %s AND ($5 = '' OR d.data->>'location' = $5)`, schema, posPaidBill, between("d.created_at")),
		func(id, at string, now bool, items []map[string]interface{}) {
			for _, l := range items {
				qty, unit := catNum(l["qty"]), catNum(l["sale_price"])
				line := salesChangeLine{now: now, store: at, bill: id, sku: catStr(l["sku"]), qty: qty, net: posLineNet(l)}
				if ref := catNum(l["reference_price"]); ref > 0 {
					line.full = ref * qty
				} else {
					fill = append(fill, noFull{len(lines), unit})
				}
				lines = append(lines, line)
			}
		}); err != nil {
		return nil, nil, err
	}
	// Returns count on the day they were taken, at the store that took them. A
	// cancelled bill is out of the sales, so its own return is out as well.
	if err := read(fmt.Sprintf(`
		SELECT r.id, COALESCE(NULLIF(r.data->>'return_location', ''), d.data->>'location', ''), r.created_at >= public.erp_day_start($1::date), r.data->'items'
		  FROM %[1]s.documents r
		  JOIN %[1]s.documents d ON d.id = r.data->>'original_order_id' AND %[2]s
		 WHERE r.doctype = 'ReturnRequest' AND r.deleted_at IS NULL AND COALESCE(r.status, '') NOT IN ('Rejected', 'Cancelled')
		   AND %[3]s AND ($5 = '' OR COALESCE(NULLIF(r.data->>'return_location', ''), d.data->>'location') = $5)`,
		schema, posPaidBill, between("r.created_at")),
		func(_, at string, now bool, items []map[string]interface{}) {
			for _, l := range items {
				lines = append(lines, salesChangeLine{now: now, store: at, sku: catStr(l["sku"]), returned: returnLineValue(&catRow{L: l})})
			}
		}); err != nil {
		return nil, nil, err
	}
	var asked []salesChangeLine
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT location_code, sku, SUM(qty)::float8 FROM %s.pos_lost_sales
		 WHERE created_at >= public.erp_day_start($1::date) AND created_at < public.erp_day_start($2::date + 1) AND ($3 = '' OR location_code = $3)
		 GROUP BY 1, 2`, schema), s.from, s.to, store)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var l salesChangeLine
		if err := rows.Scan(&l.store, &l.sku, &l.qty); err != nil {
			return nil, nil, err
		}
		asked = append(asked, l)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	items, err := salesChangeItems(schema, lines, asked)
	if err != nil {
		return nil, nil, err
	}
	for i := range lines {
		it := items[lines[i].sku]
		lines[i].category, lines[i].product = firstNonEmpty(it.category, salesChangeNoCat), it.name
	}
	for i := range asked {
		it := items[asked[i].sku]
		asked[i].category, asked[i].product = firstNonEmpty(it.category, salesChangeNoCat), it.name
	}
	for _, f := range fill {
		l := &lines[f.line]
		l.full = firstPositive(items[l.sku].mrp, f.unit) * l.qty
	}
	return lines, asked, nil
}

type salesChangeItem struct {
	name, category string
	mrp            float64
}

// salesChangeItems reads the name, category and MRP of the items sold.
func salesChangeItems(schema string, sets ...[]salesChangeLine) (map[string]salesChangeItem, error) {
	seen := map[string]bool{}
	ids := []string{}
	for _, set := range sets {
		for _, l := range set {
			if l.sku != "" && !seen[l.sku] {
				seen[l.sku] = true
				ids = append(ids, l.sku)
			}
		}
	}
	out := make(map[string]salesChangeItem, len(ids))
	list, _ := json.Marshal(ids)
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT i.id, COALESCE(i.data->>'item_name', i.data->>'name', ''), COALESCE(i.data->>'category', ''), COALESCE(i.data->>'mrp', '')
		  FROM %s.documents i
		 WHERE i.doctype = 'Item' AND i.id IN (SELECT jsonb_array_elements_text($1::jsonb))`, schema), string(list))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, mrp string
		var it salesChangeItem
		if err := rows.Scan(&id, &it.name, &it.category, &mrp); err != nil {
			return nil, err
		}
		it.mrp = catNum(mrp)
		out[id] = it
	}
	return out, rows.Err()
}

func salesChangePct(before, change float64) string {
	if before <= 0 {
		return ""
	}
	return fmt.Sprintf("%+.0f%%", math.Round(change/before*100))
}

// WhySalesChanged is the report: a row a store, or a store and category.
func WhySalesChanged(tenantID string, params map[string]string) ([]map[string]interface{}, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	span, err := salesChangeDates(params)
	if err != nil {
		return nil, err
	}
	byCategory := false
	switch strings.TrimSpace(params["show"]) {
	case "", salesChangeStores:
	case salesChangeCats:
		byCategory = true
	default:
		return nil, &ValidationError{Code: "GLOBAL-0002", SubFor: "show", Message: fmt.Sprintf("%q is not Stores or Categories", params["show"])}
	}
	lines, asked, err := loadSalesChange(schema, span, strings.TrimSpace(params["location"]))
	if err != nil {
		return nil, err
	}
	type group struct {
		store, category string
		before, now     *salesChangeFig
		asked           float64
	}
	groups := map[string]*group{}
	of := func(l *salesChangeLine) *group {
		cat := "All"
		if byCategory {
			cat = l.category
		}
		key := l.store + "\x00" + cat
		if groups[key] == nil {
			groups[key] = &group{store: l.store, category: cat, before: newSalesChangeFig(), now: newSalesChangeFig()}
		}
		return groups[key]
	}
	for i := range lines {
		g := of(&lines[i])
		if lines[i].now {
			g.now.add(&lines[i])
		} else {
			g.before.add(&lines[i])
		}
	}
	for i := range asked {
		of(&asked[i]).asked += asked[i].qty
	}
	keys := make([]string, 0, len(groups))
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]map[string]interface{}, 0, len(keys))
	for _, k := range keys {
		g := groups[k]
		before, now := round2(g.before.sales()), round2(g.now.sales())
		change := round2(now - before)
		p := splitSalesChange(g.before, g.now)
		out = append(out, map[string]interface{}{"store": firstNonEmpty(g.store, "No store"), "category": g.category,
			"before": before, "now": now, "change": change, "change_pct": salesChangePct(before, change), "main": p.mainReason(change),
			"bills": p.bills, "units": p.units, "price": p.price, "mix": p.mix, "discount": p.discount, "returns": p.returns,
			"bills_before": len(g.before.bills), "bills_now": len(g.now.bills), "asked": round2(g.asked)})
	}
	// The biggest move first, up or down.
	sort.SliceStable(out, func(i, j int) bool {
		return math.Abs(out[i]["change"].(float64)) > math.Abs(out[j]["change"].(float64))
	})
	return out, nil
}

// whySalesChangedItems is one store's items, biggest change first.
func whySalesChangedItems(tenantID, rowKey string, params map[string]string) ([]map[string]interface{}, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	span, err := salesChangeDates(params)
	if err != nil {
		return nil, err
	}
	store := rowKey
	if rowKey == "No store" {
		store = "" // read with the rest and picked out below
	}
	lines, asked, err := loadSalesChange(schema, span, store)
	if err != nil {
		return nil, err
	}
	type item struct {
		line        salesChangeLine
		before, now *salesChangeFig
		asked       float64
	}
	items := map[string]*item{}
	of := func(l *salesChangeLine) *item {
		if items[l.sku] == nil {
			items[l.sku] = &item{line: *l, before: newSalesChangeFig(), now: newSalesChangeFig()}
		}
		return items[l.sku]
	}
	for i := range lines {
		if lines[i].store != store {
			continue
		}
		it := of(&lines[i])
		if lines[i].now {
			it.now.add(&lines[i])
		} else {
			it.before.add(&lines[i])
		}
	}
	for i := range asked {
		if asked[i].store == store {
			of(&asked[i]).asked += asked[i].qty
		}
	}
	each := func(f *salesChangeFig) float64 {
		if f.qty == 0 {
			return 0
		}
		return round2(f.net / f.qty)
	}
	out := make([]map[string]interface{}, 0, len(items))
	for sku, it := range items {
		before, now := round2(it.before.sales()), round2(it.now.sales())
		out = append(out, map[string]interface{}{"store": rowKey, "sku": sku, "item": firstNonEmpty(it.line.product, sku), "category": it.line.category,
			"before": before, "now": now, "change": round2(now - before),
			"units_before": round2(it.before.qty), "units_now": round2(it.now.qty),
			"price_before": each(it.before), "price_now": each(it.now), "asked": round2(it.asked)})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := math.Abs(out[i]["change"].(float64)), math.Abs(out[j]["change"].(float64))
		if a != b {
			return a > b
		}
		return out[i]["sku"].(string) < out[j]["sku"].(string)
	})
	if len(out) > salesChangeMaxItems {
		out = out[:salesChangeMaxItems]
	}
	return out, nil
}
