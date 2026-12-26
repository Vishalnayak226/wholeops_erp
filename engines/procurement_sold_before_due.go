// Sold before the bill was due (647.2): how much of each receipt sold before
// its vendor bill fell due or was paid, for the report of that name.

package engines

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"wholeops_erp/db"

	"github.com/lib/pq"
)

// Item 647.2: did the goods sell before the vendor's bill fell due? One row a
// receipt: what it cost, how much of it has sold and for how much (without
// GST), and when its bill is due.
//
// A sale does not say which receipt its piece came from. An item received once
// is exact. An item received several times is shared out oldest first: the
// stock still held is taken to be from the newest receipts, and each day's
// sales go to the oldest receipt that has pieces left. The Traced column says
// which of the two a row rests on.

const (
	soldPaidFor    = "Paid for by sales"
	soldOverdue    = "Overdue, not sold"
	soldDueSoon    = "Due soon, not sold"
	soldPaidFirst  = "Paid before it sold"
	soldSelling    = "Selling"
	soldExact      = "Exact"
	soldOldest     = "Oldest first"
	soldNotBilled  = "Not billed"
	soldBillOpen   = "Open"
	soldPartPaid   = "Part paid"
	soldPaid       = "Paid"
	soldDefaultDue = 30  // "due soon" when the box is left blank
	soldLookBack   = 180 // days of receipts when From is left blank
)

func init() {
	reportQuestions["sold-before-due"] = reportQuestion{"Did the goods sell before the bill fell due?",
		"Each receipt's cost against what its goods have sold for without GST, with the bill's due date. Items received more than once are shared out oldest first."}
	RegisterReport(ReportDefinition{ID: "sold-before-due", Label: "Sold before the bill was due", Category: "Procurement",
		Params: []ReportParam{{Key: "from", Label: "Received from (blank: 180 days)", Type: "date"}, {Key: "to", Label: "Received to", Type: "date"},
			{Key: "vendor", Label: "Vendor", Type: "text"}, {Key: "location", Label: "Store", Type: "text"},
			{Key: "check", Label: "Check (optional)", Type: "select", Options: strings.Join([]string{soldOverdue, soldDueSoon, soldPaidFirst, soldSelling, soldPaidFor}, ",")},
			{Key: "days", Label: "Due soon (days)", Type: "text"}},
		Columns: []ReportColumn{{Key: "grn", Label: "Receipt", Type: "doclink"}, {Key: "date", Label: "Received"}, {Key: "vendor", Label: "Vendor"}, {Key: "store", Label: "Store"},
			{Key: "qty", Label: "Units", Total: true}, companyMoney("cost", "Cost"),
			{Key: "sold", Label: "Units sold", Total: true}, {Key: "sold_pct", Label: "Sold %"},
			companyMoney("sales", "Sales without GST"), companyMoney("to_recover", "Still to earn"),
			{Key: "bill", Label: "Bill"}, {Key: "due", Label: "Due"}, {Key: "paid", Label: "Payment"},
			{Key: "check", Label: "Check"}, {Key: "traced", Label: "Traced"}},
		StoreKey: "store", ReadTypes: []string{"GRN", "VendorInvoice", "POSCart"},
		Run: SoldBeforeDue, HasDrillDown: true, DrillDown: soldBeforeDueItems})
}

// soldLayer is one item on one receipt.
type soldLayer struct {
	grn, sku   string
	day        string // the day it came in
	at         time.Time
	qty        float64 // accepted, less what went back to the vendor
	sold, sale float64 // units sold and their value without GST
	exact      bool
}

// soldDay is an item's net sales on one day, over every store and channel.
type soldDay struct {
	day        string
	qty, value float64
}

// shareSales gives one item's sales to its receipts, oldest first. held is the
// stock there is now, which is taken to be from the newest receipts.
func shareSales(layers []*soldLayer, days []soldDay, held float64) {
	sort.SliceStable(layers, func(i, j int) bool { return layers[i].at.Before(layers[j].at) })
	sort.SliceStable(days, func(i, j int) bool { return days[i].day < days[j].day })
	// A day with more returned than sold takes back the days before it.
	left := []soldDay{}
	received, netSold := 0.0, 0.0
	for _, l := range layers {
		received += l.qty
	}
	for _, d := range days {
		netSold += d.qty
		for d.qty < 0 && len(left) > 0 {
			last := &left[len(left)-1]
			if last.qty > -d.qty {
				last.value += last.value / last.qty * d.qty
				last.qty += d.qty
				d.qty = 0
				break
			}
			d.qty += last.qty
			left = left[:len(left)-1]
		}
		if d.qty > 0 {
			left = append(left, d)
		}
	}
	// One receipt, and no other stock behind the sales or on the shelf.
	exact := len(layers) == 1 && netSold+held <= received+0.0001
	gone := make([]float64, len(layers))
	for i := len(layers) - 1; i >= 0; i-- {
		still := math.Min(layers[i].qty, math.Max(held, 0))
		held -= still
		gone[i] = layers[i].qty - still
	}
	for i, l := range layers {
		l.exact = exact
		for j := range left {
			d := &left[j]
			if gone[i] <= 0 {
				break
			}
			if d.qty <= 0 || d.day < l.day {
				continue
			}
			n := math.Min(gone[i], d.qty)
			v := d.value * n / d.qty
			l.sold, l.sale, gone[i] = l.sold+n, l.sale+v, gone[i]-n
			d.qty, d.value = d.qty-n, d.value-v
		}
	}
}

// loadSoldLayers shares the sales of every item in skus between its receipts,
// and gives each receipt's items by sku.
func loadSoldLayers(schema string, skus []string) (map[string]map[string]*soldLayer, error) {
	out := map[string]map[string]*soldLayer{}
	if len(skus) == 0 {
		return out, nil
	}
	lines := func(alias, field string) string {
		return strings.NewReplacer("d.data", alias+".data", "items", field).Replace(dsPOSItems)
	}
	// Every posted receipt of these items, Company use ones too: their pieces
	// stand on the same shelf. What went back to the vendor is taken off.
	rows, err := db.DB.Query(fmt.Sprintf(`
		WITH back AS (
			SELECT r.data->>'grn_id' AS grn, l.v->>'sku' AS sku, SUM(`+dsNum(`l.v->>'qty'`)+`) AS qty
			FROM %[1]s.documents r CROSS JOIN LATERAL jsonb_array_elements(`+lines("r", "return_items")+`) l(v)
			WHERE r.doctype = 'PurchaseReturn' AND r.status = 'Posted' AND r.deleted_at IS NULL AND l.v->>'sku' = ANY($1)
			GROUP BY 1, 2)
		SELECT g.id, l.v->>'sku', to_char(public.erp_local_date(g.created_at), 'YYYY-MM-DD'), g.created_at,
			GREATEST(SUM(`+dsNum(`l.v->>'accepted_qty'`)+`) - COALESCE(MAX(back.qty), 0), 0)::float8
		FROM %[1]s.documents g CROSS JOIN LATERAL jsonb_array_elements(`+lines("g", "received_items")+`) l(v)
		LEFT JOIN back ON back.grn = g.id AND back.sku = l.v->>'sku'
		WHERE g.doctype = 'GRN' AND g.deleted_at IS NULL AND g.status IN (`+grnPostedStatusSQL+`) AND l.v->>'sku' = ANY($1)
		GROUP BY g.id, g.created_at, l.v->>'sku'`, schema), pq.Array(skus))
	if err != nil {
		return nil, err
	}
	bySKU := map[string][]*soldLayer{}
	for rows.Next() {
		l := &soldLayer{}
		if err := rows.Scan(&l.grn, &l.sku, &l.day, &l.at, &l.qty); err != nil {
			rows.Close()
			return nil, err
		}
		bySKU[l.sku] = append(bySKU[l.sku], l)
		if out[l.grn] == nil {
			out[l.grn] = map[string]*soldLayer{}
		}
		out[l.grn][l.sku] = l
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	held := map[string]float64{}
	rows, err = db.DB.Query(fmt.Sprintf(`SELECT sku, SUM(on_hand + in_transit)::float8 FROM %s.inventory_availability WHERE sku = ANY($1) GROUP BY sku`, schema), pq.Array(skus))
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var sku string
		var n float64
		if err := rows.Scan(&sku, &n); err != nil {
			rows.Close()
			return nil, err
		}
		held[sku] = n
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// The same sales the All sales dataset charts, so the two agree.
	rows, err = db.DB.Query(fmt.Sprintf(`
		SELECT s.sku, to_char(public.erp_local_date(s.sold_at), 'YYYY-MM-DD'), SUM(s.qty)::float8, SUM(s.value / (1 + `+salesGSTRate+` / 100))::float8
		FROM `+allSalesSQL()+` s LEFT JOIN %[1]s.documents it ON it.doctype = 'Item' AND it.id = s.sku
		WHERE s.sku = ANY($1) GROUP BY 1, 2`, schema), pq.Array(skus))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	days := map[string][]soldDay{}
	for rows.Next() {
		var sku string
		var d soldDay
		if err := rows.Scan(&sku, &d.day, &d.qty, &d.value); err != nil {
			return nil, err
		}
		days[sku] = append(days[sku], d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for sku, layers := range bySKU {
		shareSales(layers, days[sku], held[sku])
	}
	return out, nil
}

// allSalesSQL is every channel's sales and returns, one row a line, as the All
// sales dataset reads them (salesPartColumns). It names the schema as %[1]s.
func allSalesSQL() string {
	all, _ := DashboardDatasetByKey("all_sales")
	parts := make([]string, len(all.parts))
	for i, p := range all.parts {
		parts[i] = p.sql
	}
	return "(" + strings.Join(parts, " UNION ALL ") + ")"
}

// soldReceipt is one receipt with its items' share of the sales.
type soldReceipt struct {
	doc                reportDoc
	vendor, store      string
	skus               []string
	cost               map[string]float64 // by item, less what went back
	qty, sold, sale    float64
	totalCost          float64
	exact              bool
	bill, due, payment string
	layers             map[string]*soldLayer
}

func loadSoldReceipts(tenantID string, docs []reportDoc) ([]*soldReceipt, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	rates := map[string]map[string]float64{}
	rateOf := func(po, sku string) float64 {
		if po == "" {
			return 0
		}
		if rates[po] == nil {
			rates[po] = map[string]float64{}
			if data, _, err := fetchDocData(tenantID, "PurchaseOrder", po); err == nil {
				lines, _ := reqLinesOf(data["items"])
				for _, l := range lines {
					if due := poLineDueQty(l); due > 0 {
						rates[po][strField(l, "sku")] = poLineNetValue(l) / due
					}
				}
			}
		}
		return rates[po][sku]
	}
	var out []*soldReceipt
	seen, skus := map[string]bool{}, []string{}
	type part struct{ qty, value float64 }
	received := map[string]map[string]*part{}
	for _, d := range docs {
		if !inList(grnPostedStatuses, d.status) || POIsCompanyUse(d.data) {
			continue
		}
		r := &soldReceipt{doc: d, cost: map[string]float64{}, exact: true,
			vendor: firstNonEmpty(strField(d.data, "vendor"), strField(d.data, "vendor_id")),
			store:  firstNonEmpty(strField(d.data, "location"), strField(d.data, "target_warehouse"))}
		got := map[string]*part{}
		lines, _ := reqLinesOf(d.data["received_items"])
		for _, l := range lines {
			sku, n := strField(l, "sku"), numFromInterface(l["accepted_qty"])
			if sku == "" || n <= 0 {
				continue
			}
			if got[sku] == nil {
				got[sku] = &part{}
				r.skus = append(r.skus, sku)
				if !seen[sku] {
					seen[sku] = true
					skus = append(skus, sku)
				}
			}
			rate := numFromInterface(l["grn_price"])
			if rate <= 0 {
				rate = rateOf(firstNonEmpty(strField(l, "po_id"), strField(d.data, "po_id")), sku)
			}
			got[sku].qty += n
			got[sku].value += n * rate
		}
		if len(r.skus) == 0 {
			continue
		}
		received[d.id] = got
		out = append(out, r)
	}
	layers, err := loadSoldLayers(schema, skus)
	if err != nil || len(out) == 0 {
		return nil, err
	}
	items, err := payablesItems(db.DB, schema, time.Time{}, true)
	if err != nil {
		return nil, err
	}
	payment := map[string]string{}
	for _, it := range items {
		switch {
		case it.GRNID == "" || it.Received <= 0:
		case it.Cleared >= it.Received:
			payment[it.GRNID] = soldPaid
		case it.Cleared > 0:
			payment[it.GRNID] = soldPartPaid
		}
	}
	ids := make([]string, len(out))
	for i, r := range out {
		ids[i] = r.doc.id
	}
	type bill struct{ numbers, due string }
	bills := map[string]*bill{}
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT data->>'grn_id', COALESCE(NULLIF(data->>'invoice_number', ''), id), COALESCE(data->>'due_date', '')
		FROM %s.documents WHERE doctype = 'VendorInvoice' AND deleted_at IS NULL AND status NOT IN ('Cancelled', 'Rejected', 'Draft') AND data->>'grn_id' = ANY($1)
		ORDER BY id`, schema), pq.Array(ids))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var grn, number, due string
		if err := rows.Scan(&grn, &number, &due); err != nil {
			return nil, err
		}
		b := bills[grn]
		if b == nil {
			b = &bill{}
			bills[grn] = b
		}
		if b.numbers != "" {
			b.numbers += ", "
		}
		b.numbers += number
		if due != "" && (b.due == "" || due < b.due) {
			b.due = due
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, r := range out {
		r.layers = layers[r.doc.id]
		for _, sku := range r.skus {
			l, got := r.layers[sku], received[r.doc.id][sku]
			if l == nil {
				continue
			}
			r.cost[sku] = got.value * l.qty / got.qty
			r.qty, r.sold, r.sale, r.totalCost = r.qty+l.qty, r.sold+l.sold, r.sale+l.sale, r.totalCost+r.cost[sku]
			r.exact = r.exact && l.exact
		}
		b := bills[r.doc.id]
		r.payment = payment[r.doc.id]
		if b != nil {
			r.bill, r.due = b.numbers, b.due
			if r.payment == "" {
				r.payment = soldBillOpen
			}
		} else {
			r.payment = soldNotBilled
		}
		if r.due == "" { // no bill yet, or one with no date: the order's own terms, from the day it came in
			r.due = POPaymentDueDate(tenantID, strField(r.doc.data, "po_id"), companyDay(r.doc.at))
		}
	}
	return out, nil
}

// check is where the receipt stands on today's date.
func (r *soldReceipt) check(today string, soon int) string {
	switch {
	case r.totalCost > 0 && round2(r.sale) >= round2(r.totalCost):
		return soldPaidFor
	case r.payment == soldPaid:
		return soldPaidFirst
	case r.due != "" && r.due < today:
		return soldOverdue
	}
	if t, err := time.Parse("2006-01-02", today); err == nil && r.due != "" && r.due <= t.AddDate(0, 0, soon).Format("2006-01-02") {
		return soldDueSoon
	}
	return soldSelling
}

// SoldBeforeDue is the report: the receipts, the most pressing first.
func SoldBeforeDue(tenantID string, p map[string]string) ([]map[string]interface{}, error) {
	if err := reportDates(p, "from", "to"); err != nil {
		return nil, err
	}
	soon := soldDefaultDue
	if v := strings.TrimSpace(p["days"]); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > 365 {
			return nil, &ValidationError{Code: "GLOBAL-0002", SubFor: "days", Message: "Due soon is a whole number of days, 0 to 365"}
		}
		soon = n
	}
	today := BusinessToday()
	from := strings.TrimSpace(p["from"])
	if from == "" {
		end := firstNonEmpty(strings.TrimSpace(p["to"]), today)
		t, _ := time.Parse("2006-01-02", end)
		from = t.AddDate(0, 0, -soldLookBack).Format("2006-01-02")
	}
	docs, err := docsBetween(tenantID, "GRN", map[string]string{"from": from, "to": p["to"]})
	if err != nil {
		return nil, err
	}
	receipts, err := loadSoldReceipts(tenantID, docs)
	if err != nil {
		return nil, err
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	vendors, err := documentNames(schema, "Vendor")
	if err != nil {
		return nil, err
	}
	vendor, store, wanted := strings.TrimSpace(p["vendor"]), strings.TrimSpace(p["location"]), strings.TrimSpace(p["check"])
	out := []map[string]interface{}{}
	for _, r := range receipts {
		name := firstNonEmpty(vendors[r.vendor], r.vendor)
		if (vendor != "" && !strings.EqualFold(vendor, r.vendor) && !strings.Contains(strings.ToLower(name), strings.ToLower(vendor))) ||
			(store != "" && !strings.EqualFold(store, r.store)) {
			continue
		}
		check := r.check(today, soon)
		if wanted != "" && wanted != check {
			continue
		}
		pct := ""
		if r.qty > 0 {
			pct = fmt.Sprintf("%.0f%%", r.sold/r.qty*100)
		}
		traced := soldExact
		if !r.exact {
			traced = soldOldest
		}
		out = append(out, map[string]interface{}{"grn": r.doc.id, "grn_doctype": "GRN", "grn_id": r.doc.id, "date": companyDay(r.doc.at),
			"vendor": name, "store": r.store, "qty": r.qty, "cost": round2(r.totalCost), "sold": r.sold, "sold_pct": pct,
			"sales": round2(r.sale), "to_recover": round2(math.Max(r.totalCost-r.sale, 0)), "bill": r.bill, "due": r.due, "paid": r.payment,
			"check": check, "traced": traced})
	}
	rank := map[string]int{soldOverdue: 0, soldDueSoon: 1, soldPaidFirst: 2, soldSelling: 3, soldPaidFor: 4}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := rank[out[i]["check"].(string)], rank[out[j]["check"].(string)]
		if a != b {
			return a < b
		}
		return out[i]["due"].(string) < out[j]["due"].(string)
	})
	return out, nil
}

// soldBeforeDueItems is one receipt's items, the least sold first.
func soldBeforeDueItems(tenantID, grn string, _ map[string]string) ([]map[string]interface{}, error) {
	data, status, err := fetchDocData(tenantID, "GRN", grn)
	if err != nil {
		return nil, err
	}
	receipts, err := loadSoldReceipts(tenantID, []reportDoc{{id: grn, data: data, status: status}})
	if err != nil {
		return nil, err
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	out := []map[string]interface{}{}
	for _, r := range receipts {
		names, err := soldItemNames(schema, r.skus)
		if err != nil {
			return nil, err
		}
		for _, sku := range r.skus {
			l := r.layers[sku]
			if l == nil {
				continue
			}
			traced := soldExact
			if !l.exact {
				traced = soldOldest
			}
			out = append(out, map[string]interface{}{"sku": sku, "item": firstNonEmpty(names[sku], sku), "store": r.store, "qty": l.qty, "cost": round2(r.cost[sku]),
				"sold": l.sold, "sales": round2(l.sale), "to_recover": round2(math.Max(r.cost[sku]-l.sale, 0)), "traced": traced})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i]["to_recover"].(float64) > out[j]["to_recover"].(float64) })
	return out, nil
}

func soldItemNames(schema string, skus []string) (map[string]string, error) {
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT id, COALESCE(NULLIF(data->>'name', ''), NULLIF(data->>'item_name', ''), id) FROM %s.documents WHERE doctype = 'Item' AND id = ANY($1)`, schema), pq.Array(skus))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out[id] = name
	}
	return out, rows.Err()
}
