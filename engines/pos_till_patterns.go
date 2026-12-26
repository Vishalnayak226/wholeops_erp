// engines: till patterns - each cashier's cancelled bills, returns, manual
// discounts, price changes and drawer differences against the other cashiers.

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

// Item 647.4 (ask 647, smarter ERP). The security rules (49.5.4) raise an alert
// on a burst inside minutes. This reads weeks: a cashier who cancels one bill a
// day never makes a burst, but stands out beside the others at the same store.
//
// It says which bills to look at and never why. A returns desk, a trainee or a
// store's sale week all give a high rate honestly, so the words are "Look at
// these bills", and only managers and the owner can run it (a role page tick
// can give or refuse it like any report).
//
// A pattern is marked only when all of these hold: enough bills to judge the
// cashier and the others by, at least tillPatternMin cases in two different
// weeks, twice the others' rate, and more than chance would give (three times
// the square root of the expected number above it).

// TillPatternsReportID is the report's id.
const TillPatternsReportID = "till-patterns"

const (
	tillCancelled = "Cancelled bills"
	tillReturns   = "Returns"
	tillDiscounts = "Manual discounts"
	tillPrices    = "Price changes"
	tillDrawer    = "Drawer differences"

	tillLook   = "Look at these bills"
	tillTooFew = "Too few to compare"
	tillAll    = "Everyone"

	tillPatternDays    = 56
	tillPatternMaxDays = 366
	tillPatternMin     = 5
	tillMinBills       = 50
	tillMinDrawers     = 10
)

var tillPatternKinds = []string{tillCancelled, tillReturns, tillDiscounts, tillPrices, tillDrawer}

func init() {
	reportQuestions[TillPatternsReportID] = reportQuestion{"Which till bills should a manager look at?",
		"Cancelled bills, returns, manual discounts, price changes and drawer differences for each cashier, against the other cashiers over the same weeks."}
	RegisterReport(ReportDefinition{ID: TillPatternsReportID, Label: "Till patterns", Category: "Sales",
		Params: []ReportParam{{Key: "from", Label: "From (blank: last 8 weeks)", Type: "date"}, {Key: "to", Label: "To (blank: yesterday)", Type: "date"},
			{Key: "show", Label: "Show", Type: "select", Options: tillLook + "," + tillAll},
			{Key: "check", Label: "Check (optional)", Type: "select", Options: strings.Join(tillPatternKinds, ",")},
			{Key: "location", Label: "Store", Type: "text"}},
		Columns: []ReportColumn{{Key: "pattern", Label: "Pattern"}, {Key: "store", Label: "Store"}, {Key: "cashier", Label: "Cashier"},
			{Key: "count", Label: "Count"}, {Key: "of", Label: "Out of"}, {Key: "rate", Label: "Per 100"}, {Key: "others", Label: "Others per 100"},
			{Key: "against", Label: "Compared with"}, {Key: "weeks", Label: "Weeks seen"}, {Key: "value", Label: "Value", Total: true},
			{Key: "note", Label: "Note"}},
		StoreKey: "store", ReadTypes: []string{"POSCart"},
		Run: TillPatterns, HasDrillDown: true, DrillDown: tillPatternBills})
}

// tillPatternsAllowed: managers and the owner, the roles that see every report
// column. Any other role needs the report ticked for it on the role page.
func tillPatternsAllowed(role string) bool {
	return reportFullVisibilityRoles[CanonicalRole(role)]
}

// tillCase is one cancelled bill, return, discount, price change or drawer.
type tillCase struct {
	kind, store, cashier, day string
	doctype, id, number       string
	value                     float64
	detail                    string
}

// tillWho is one cashier at one store.
type tillWho struct{ store, cashier string }

// tillBook is everything read for the period.
type tillBook struct {
	cases   []tillCase
	bills   map[tillWho]int
	drawers map[tillWho]int
}

func (b *tillBook) out(kind string) map[tillWho]int {
	if kind == tillDrawer {
		return b.drawers
	}
	return b.bills
}

func tillPatternDates(p map[string]string) (string, string, error) {
	if err := reportDates(p, "from", "to"); err != nil {
		return "", "", err
	}
	const day = "2006-01-02"
	from, to := strings.TrimSpace(p["from"]), strings.TrimSpace(p["to"])
	if to == "" {
		t, _ := time.Parse(day, BusinessToday())
		to = t.AddDate(0, 0, -1).Format(day)
	}
	last, _ := time.Parse(day, to)
	if from == "" {
		from = last.AddDate(0, 0, 1-tillPatternDays).Format(day)
	}
	first, _ := time.Parse(day, from)
	if last.Before(first) {
		return "", "", &ValidationError{Code: "GLOBAL-0002", SubFor: "to", Message: "the last day is before the first day"}
	}
	if last.Sub(first).Hours()/24 >= tillPatternMaxDays {
		return "", "", &ValidationError{Code: "GLOBAL-0002", SubFor: "from", Message: fmt.Sprintf("choose at most %d days", tillPatternMaxDays)}
	}
	return from, to, nil
}

// loadTillBook reads the period's bills, returns, price changes and drawers.
// Every store is read, so a store can be compared with the others.
func loadTillBook(tenantID, from, to string) (*tillBook, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	b := &tillBook{bills: map[tillWho]int{}, drawers: map[tillWho]int{}}
	each := func(query string, args []interface{}, add func(c tillCase, raw map[string]interface{})) error {
		rows, err := db.DB.Query(query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var c tillCase
			var raw []byte
			if err := rows.Scan(&c.id, &c.number, &c.store, &c.cashier, &c.day, &raw); err != nil {
				return err
			}
			data := map[string]interface{}{}
			if err := json.Unmarshal(raw, &data); err != nil {
				return err
			}
			add(c, data)
		}
		return rows.Err()
	}
	in := func(col string) string {
		return fmt.Sprintf("%[1]s >= public.erp_day_start($1::date) AND %[1]s < public.erp_day_start($2::date + 1)", col)
	}
	period := []interface{}{from, to}

	// A bill cancelled after payment keeps status Paid with a mark (346.1); a
	// cart dropped before it became a bill has no number and is left out.
	if err := each(fmt.Sprintf(`
		SELECT d.id, COALESCE(NULLIF(d.data->>'bill_number', ''), d.id), COALESCE(d.data->>'location', ''), COALESCE(d.created_by, ''),
		       public.erp_local_date(d.created_at)::text,
		       jsonb_strip_nulls(jsonb_build_object('bill_cancelled', d.data->'bill_cancelled', 'status', d.status, 'amount_paid', d.data->'amount_paid',
		           'cancel_reason', d.data->'cancel_reason', 'cancelled_by', d.data->'cancelled_by', 'discount_types', d.data->'discount_types',
		           'applied_offers', d.data->'applied_offers', 'item_discount', d.data->'item_discount', 'gift_card_tenders', d.data->'gift_card_tenders',
		           'allocation', CASE WHEN d.data ? 'discount_types' THEN NULL ELSE d.data->'allocation' END))
		  FROM %s.documents d
		 WHERE d.doctype = 'POSCart' AND d.deleted_at IS NULL AND %s
		   AND (d.status IN ('Paid', 'Settled') OR (d.status IN ('Cancelled', 'Void', 'Voided') AND COALESCE(d.data->>'bill_number', '') <> ''))`,
		schema, in("d.created_at")), period, func(c tillCase, data map[string]interface{}) {
		c.doctype = "POSCart"
		b.bills[tillWho{c.store, c.cashier}]++
		mark := strField(data, "bill_cancelled")
		cancelled, _ := data["bill_cancelled"].(bool)
		if status := strField(data, "status"); cancelled || mark == "true" || mark == "Yes" || (status != "Paid" && status != "Settled") {
			c.kind, c.value, c.detail = tillCancelled, round2(numFromInterface(data["amount_paid"])), strField(data, "cancel_reason")
			if by := strField(data, "cancelled_by"); by != "" && by != c.cashier {
				c.detail = strings.TrimPrefix(c.detail+" · cancelled by "+by, " · ")
			}
			b.cases = append(b.cases, c)
			return // its discount went back with it
		}
		types := BillDiscountTypes(data)
		if v := round2(types[DiscountManualBill] + types[DiscountManualItem]); v > 0 {
			c.kind, c.value = tillDiscounts, v
			b.cases = append(b.cases, c)
		}
	}); err != nil {
		return nil, err
	}

	// The return a cancelled bill makes is the cancel, already counted.
	if err := each(fmt.Sprintf(`
		SELECT r.id, COALESCE(NULLIF(d.data->>'bill_number', ''), d.id), COALESCE(NULLIF(r.data->>'return_location', ''), d.data->>'location', ''),
		       COALESCE(NULLIF(r.data->>'requested_by', ''), r.created_by, ''), public.erp_local_date(r.created_at)::text,
		       jsonb_build_object('items', r.data->'items', 'reason', r.data->'reason')
		  FROM %[1]s.documents r
		  JOIN %[1]s.documents d ON d.id = r.data->>'original_order_id' AND %[2]s
		 WHERE r.doctype = 'ReturnRequest' AND r.deleted_at IS NULL AND COALESCE(r.status, '') NOT IN ('Rejected', 'Cancelled') AND %[3]s`,
		schema, posPaidBill, in("r.created_at")), period, func(c tillCase, data map[string]interface{}) {
		c.kind, c.doctype, c.detail = tillReturns, "ReturnRequest", strField(data, "reason")
		for _, l := range catLineList(data["items"]) {
			c.value += returnLineValue(&catRow{L: l})
		}
		c.value = round2(c.value)
		b.cases = append(b.cases, c)
	}); err != nil {
		return nil, err
	}

	// One case a bill, however many of its prices were changed; only a change
	// the sale used.
	if err := each(fmt.Sprintf(`
		SELECT d.id, COALESCE(NULLIF(d.data->>'bill_number', ''), d.id), COALESCE(d.data->>'location', ''), COALESCE(d.created_by, ''),
		       public.erp_local_date(d.created_at)::text,
		       jsonb_build_object('changes', jsonb_agg(jsonb_build_object('sku', o.data->'sku', 'was', o.data->'reference_price',
		           'now', o.data->'override_price', 'reason', o.data->'reason') ORDER BY o.id), 'items', d.data->'items')
		  FROM %[1]s.documents o
		  JOIN %[1]s.documents d ON d.id = o.data->>'cart_number' AND %[2]s
		 WHERE o.doctype = 'POSPriceOverride' AND o.deleted_at IS NULL AND o.status IN ('Approved', 'Consumed') AND %[3]s
		 GROUP BY d.id`, schema, posPaidBill, in("d.created_at")), period, func(c tillCase, data map[string]interface{}) {
		c.kind, c.doctype = tillPrices, "POSCart"
		qty := map[string]float64{}
		for _, l := range catLineList(data["items"]) {
			qty[catStr(l["sku"])] += catNum(l["qty"])
		}
		var said []string
		for _, l := range catLineList(data["changes"]) {
			sku, was, now := catStr(l["sku"]), catNum(l["was"]), catNum(l["now"])
			c.value += (was - now) * qty[sku]
			said = append(said, strings.TrimSuffix(fmt.Sprintf("%s %s → %s · %s", sku, money(was), money(now), catStr(l["reason"])), " · "))
		}
		c.value, c.detail = round2(c.value), strings.Join(said, "; ")
		b.cases = append(b.cases, c)
	}); err != nil {
		return nil, err
	}

	allowed := math.Max(posDrawerVarianceToleranceFor(tenantID), 0)
	err = each(fmt.Sprintf(`
		SELECT d.id, d.id, COALESCE(d.data->>'location', ''), COALESCE(NULLIF(d.data->>'cashier', ''), d.created_by, ''),
		       public.erp_local_date(d.created_at)::text, jsonb_build_object('variance', d.data->'variance', 'reason', d.data->'variance_reason')
		  FROM %s.documents d
		 WHERE d.doctype = 'POSSession' AND d.deleted_at IS NULL AND d.data ? 'closing_counted_cash' AND %s`, schema, in("d.created_at")),
		period, func(c tillCase, data map[string]interface{}) {
			b.drawers[tillWho{c.store, c.cashier}]++
			v := round2(numFromInterface(data["variance"]))
			if math.Abs(v) <= allowed {
				return
			}
			c.kind, c.doctype, c.value = tillDrawer, "POSSession", math.Abs(v)
			c.detail = "Over"
			if v < 0 {
				c.detail = "Short"
			}
			if why := strField(data, "reason"); why != "" {
				c.detail += " · " + why
			}
			b.cases = append(b.cases, c)
		})
	return b, err
}

// tillPattern is one cashier's figures for one kind.
type tillPattern struct {
	kind         string
	who          tillWho
	count, of    int
	rate, others float64
	against      string
	weeks        int
	value        float64
	note         string
}

func (p tillPattern) key() string { return p.who.cashier + " · " + p.kind + " · " + p.who.store }

// tillPatterns rates every cashier against the other cashiers of the store, or
// of every store when this one has too few others.
func tillPatterns(b *tillBook) []tillPattern {
	type tally struct {
		count int
		value float64
		weeks map[int]bool
	}
	counts := map[string]map[tillWho]*tally{}
	for _, k := range tillPatternKinds {
		counts[k] = map[tillWho]*tally{}
	}
	for _, c := range b.cases {
		who := tillWho{c.store, c.cashier}
		t := counts[c.kind][who]
		if t == nil {
			t = &tally{weeks: map[int]bool{}}
			counts[c.kind][who] = t
		}
		t.count++
		t.value += c.value
		if day, err := time.Parse("2006-01-02", c.day); err == nil {
			year, week := day.ISOWeek()
			t.weeks[year*100+week] = true
		}
	}
	var out []tillPattern
	for _, kind := range tillPatternKinds {
		of, enough := b.out(kind), tillMinBills
		if kind == tillDrawer {
			enough = tillMinDrawers
		}
		for who, t := range counts[kind] {
			p := tillPattern{kind: kind, who: who, count: t.count, of: of[who], weeks: len(t.weeks), value: round2(t.value), note: tillTooFew}
			others := func(sameStore bool) (cases, base int) {
				for o, n := range of {
					if o.cashier == who.cashier || (sameStore && o.store != who.store) {
						continue
					}
					base += n
					if ot := counts[kind][o]; ot != nil {
						cases += ot.count
					}
				}
				return
			}
			p.against = "This store"
			cases, base := others(true)
			if base < enough {
				p.against = "All stores"
				cases, base = others(false)
			}
			if base < enough {
				p.against = ""
			} else {
				p.others = float64(cases) / float64(base)
			}
			if p.of > 0 {
				p.rate = float64(p.count) / float64(p.of)
			}
			if p.of >= enough && base >= enough {
				p.note = ""
				expected := p.others * float64(p.of)
				if p.count >= tillPatternMin && p.weeks >= 2 && p.rate >= 2*p.others && float64(p.count) >= expected+3*math.Sqrt(expected) {
					p.note = tillLook
				}
			}
			out = append(out, p)
		}
	}
	rank := func(p tillPattern) int {
		switch p.note {
		case tillLook:
			return 0
		case "":
			return 1
		}
		return 2
	}
	// The furthest above the others first.
	above := func(p tillPattern) float64 { return float64(p.count) - p.others*float64(p.of) }
	sort.Slice(out, func(i, j int) bool {
		if a, c := rank(out[i]), rank(out[j]); a != c {
			return a < c
		}
		if a, c := above(out[i]), above(out[j]); a != c {
			return a > c
		}
		return out[i].key() < out[j].key()
	})
	return out
}

// TillPatterns is the report's rows.
func TillPatterns(tenantID string, params map[string]string) ([]map[string]interface{}, error) {
	from, to, err := tillPatternDates(params)
	if err != nil {
		return nil, err
	}
	show, check, store := strings.TrimSpace(params["show"]), strings.TrimSpace(params["check"]), strings.TrimSpace(params["location"])
	if show != "" && show != tillLook && show != tillAll {
		return nil, &ValidationError{Code: "GLOBAL-0002", SubFor: "show", Message: fmt.Sprintf("%q is not a choice", show)}
	}
	known := check == ""
	for _, k := range tillPatternKinds {
		known = known || k == check
	}
	if !known {
		return nil, &ValidationError{Code: "GLOBAL-0002", SubFor: "check", Message: fmt.Sprintf("%q is not a check", check)}
	}
	book, err := loadTillBook(tenantID, from, to)
	if err != nil {
		return nil, err
	}
	out := []map[string]interface{}{}
	for _, p := range tillPatterns(book) {
		if (show != tillAll && p.note != tillLook) || (check != "" && p.kind != check) || (store != "" && p.who.store != store) {
			continue
		}
		row := map[string]interface{}{"pattern": p.key(), "store": p.who.store, "cashier": p.who.cashier, "count": p.count, "of": p.of,
			"rate": "", "others": "", "against": p.against, "weeks": p.weeks, "value": p.value, "note": p.note}
		if p.of > 0 {
			row["rate"] = fmt.Sprintf("%.1f", p.rate*100)
		}
		if p.against != "" {
			row["others"] = fmt.Sprintf("%.1f", p.others*100)
		}
		out = append(out, row)
	}
	return out, nil
}

// tillPatternBills is the bills (or drawers) behind one row, newest first.
func tillPatternBills(tenantID, rowKey string, params map[string]string) ([]map[string]interface{}, error) {
	from, to, err := tillPatternDates(params)
	if err != nil {
		return nil, err
	}
	book, err := loadTillBook(tenantID, from, to)
	if err != nil {
		return nil, err
	}
	cases := []tillCase{}
	for _, c := range book.cases {
		if (tillPattern{kind: c.kind, who: tillWho{c.store, c.cashier}}).key() == rowKey {
			cases = append(cases, c)
		}
	}
	sort.Slice(cases, func(i, j int) bool {
		if cases[i].day != cases[j].day {
			return cases[i].day > cases[j].day
		}
		return cases[i].id < cases[j].id
	})
	out := []map[string]interface{}{}
	for _, c := range cases {
		out = append(out, map[string]interface{}{"date": c.day, "record": c.number, "record_doctype": c.doctype, "record_id": c.id,
			"store": c.store, "cashier": c.cashier, "value": c.value, "detail": c.detail})
	}
	return out, nil
}
