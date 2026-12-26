// engines: the reports that prove the asset accounts - the fixed asset
// roll-forward, work in progress by age, goods received not billed by what they
// were bought for, and low-value assets written off on purchase (item 646.14).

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

// Every figure here is read from gl_postings, so a report's total is the
// ledger's. What no asset or receipt explains gets its own row instead of being
// left out.

const (
	assetReportOther = "Not from an asset"
	assetReportNoCat = "No category"
	grniReportOther  = "Not from a receipt"
)

func registerAssetReport(id, label, question, description string, reads []string, cols []ReportColumn, params []ReportParam, run ReportRunFunc, drill ReportDrillDownFunc) {
	reportQuestions[id] = reportQuestion{question, description}
	RegisterReport(ReportDefinition{ID: id, Label: label, Category: "Finance", Columns: cols, Params: params,
		Run: run, DrillDown: drill, HasDrillDown: drill != nil, StoreKey: "-", ReadTypes: reads})
}

func init() {
	registerAssetReport("asset-roll-forward", "Fixed asset roll-forward",
		"How did our assets get from the opening to the closing balance?",
		"By category: opening, additions, revaluation, disposals and closing, for cost and for depreciation, tied to accounts 1400 and 1410.", []string{"Asset"},
		[]ReportColumn{{Key: "category", Label: "Category"},
			companyMoney("opening", "Opening cost"), companyMoney("bought", "Bought"), companyMoney("from_cwip", "From work in progress"),
			companyMoney("revalued", "Revalued"), companyMoney("disposed", "Disposed"), companyMoney("other", "Other"), companyMoney("closing", "Closing cost"),
			companyMoney("dep_opening", "Opening depreciation"), companyMoney("dep_charge", "Charge"), companyMoney("dep_impaired", "Impaired"),
			companyMoney("dep_disposed", "Off on disposal"), companyMoney("dep_other", "Other depreciation"), companyMoney("dep_closing", "Closing depreciation"),
			companyMoney("net", "Net block"), companyMoney("register_gap", "Register less ledger")},
		[]ReportParam{companyFrom, companyTo}, assetRollForward, assetRollForwardAssets)
	registerAssetReport("cwip-ageing", "Capital work in progress by age",
		"What has not been capitalised yet, and how old is it?",
		"Each asset in progress: opening, added, capitalised and closing, with the closing cost by age, tied to account 1450.", []string{"Asset", "VendorInvoice", MaterialIssueDoctype},
		[]ReportColumn{{Key: "asset", Label: "Asset", Type: "doclink"}, {Key: "category", Label: "Category"}, {Key: "department", Label: "Department"},
			{Key: "status", Label: "Status"}, {Key: "since", Label: "Since"}, {Key: "days", Label: "Days"},
			companyMoney("opening", "Opening"), companyMoney("added", "Added"), companyMoney("capitalised", "Capitalised"), companyMoney("closing", "Closing"),
			companyMoney("under_1", "Under 1 year"), companyMoney("y1_2", "1-2 years"), companyMoney("y2_3", "2-3 years"), companyMoney("over_3", "Over 3 years"),
			companyMoney("budget", "Budget"), companyMoney("over_budget", "Over budget")},
		[]ReportParam{companyFrom, companyTo, companyDepartment}, cwipAgeing, nil)
	registerAssetReport("grni-by-type", "Goods received not billed by type",
		"What have we received, for sale or for ourselves, and not been billed for?",
		"Open receipts by what they were bought for and by age, tied to account 2120. Assets received and not capitalised are not in the ledger yet, so they show beside it.",
		[]string{"GRN", "PurchaseOrder", "Asset"},
		[]ReportColumn{{Key: "type", Label: "Type"}, {Key: "receipts", Label: "Receipts", Total: true},
			companyMoney("d30", "0-30 days"), companyMoney("d60", "31-60"), companyMoney("d90", "61-90"), companyMoney("older", "Over 90"),
			companyMoney("open", "Not billed"), {Key: "oldest", Label: "Oldest"}, companyMoney("assets", "Assets to capitalise")},
		[]ReportParam{{Key: "as_on", Label: "As on", Type: "date"}}, grniByType, grniByTypeReceipts)
	registerAssetReport("low-value-assets", "Low-value assets written off",
		"Which small assets did we expense, and who has them?",
		"Assets under the low-value limit: fully depreciated in their first month, still held and still counted.", []string{"Asset"},
		[]ReportColumn{{Key: "asset", Label: "Asset", Type: "doclink"}, {Key: "tag_no", Label: "Tag"}, {Key: "name", Label: "Item"}, {Key: "category", Label: "Category"},
			{Key: "department", Label: "Department"}, {Key: "custodian", Label: "Custodian"}, {Key: "location", Label: "Store"},
			{Key: "date", Label: "Capitalised"}, companyMoney("cost", "Cost"), companyMoney("written_off", "Written off"),
			companyMoney("to_write_off", "Still to write off"), {Key: "vendor", Label: "Vendor"}, {Key: "po", Label: "PO"}, {Key: "status", Label: "Status"}},
		[]ReportParam{companyFrom, companyTo, companyDepartment}, lowValueAssets, nil)
}

// reportDates reads and checks a report's dates: a typed wrong one is refused
// here in words, not by the database.
func reportDates(p map[string]string, keys ...string) error {
	for _, k := range keys {
		if v := strings.TrimSpace(p[k]); v != "" {
			if _, err := time.Parse("2006-01-02", v); err != nil {
				return &ValidationError{Code: "GLOBAL-0002", SubFor: k, Message: fmt.Sprintf("%q is not a date like 2026-12-25", v)}
			}
		}
	}
	return nil
}

// --- roll-forward ----------------------------------------------------------

// assetMovement is one asset's (or category's) figures in paise.
type assetMovement struct {
	id, code, category, status string
	live                       bool // on the register at cost
	registerCost, ledgerCost   int64
	opening, bought, cwip      int64
	revalued, disposed, other  int64
	depOpening, depCharge      int64
	depImpaired, depDisposed   int64
	depOther                   int64
	moved                      bool
}

func (m *assetMovement) closing() int64 {
	return m.opening + m.bought + m.cwip + m.revalued + m.disposed + m.other
}

func (m *assetMovement) depClosing() int64 {
	return m.depOpening + m.depCharge + m.depImpaired + m.depDisposed + m.depOther
}

func (m *assetMovement) add(o *assetMovement) {
	m.registerCost += o.registerCost
	m.ledgerCost += o.ledgerCost
	m.opening += o.opening
	m.bought += o.bought
	m.cwip += o.cwip
	m.revalued += o.revalued
	m.disposed += o.disposed
	m.other += o.other
	m.depOpening += o.depOpening
	m.depCharge += o.depCharge
	m.depImpaired += o.depImpaired
	m.depDisposed += o.depDisposed
	m.depOther += o.depOther
	m.moved = m.moved || o.moved
}

func (m *assetMovement) row() map[string]interface{} {
	r := PaiseToRupees
	return map[string]interface{}{"opening": r(m.opening), "bought": r(m.bought), "from_cwip": r(m.cwip), "revalued": r(m.revalued),
		"disposed": r(m.disposed), "other": r(m.other), "closing": r(m.closing()), "dep_opening": r(m.depOpening), "dep_charge": r(m.depCharge),
		"dep_impaired": r(m.depImpaired), "dep_disposed": r(m.depDisposed), "dep_other": r(m.depOther), "dep_closing": r(m.depClosing()),
		"net": r(m.closing() - m.depClosing()), "register_gap": r(m.registerCost - m.ledgerCost)}
}

// assetMovements reads every asset's postings on 1400 and 1410, by what each
// one did. A posting no asset made comes back under id "". register_gap
// compares the register's cost now with the ledger's now, whatever the dates.
func assetMovements(tenantID string, p map[string]string) ([]*assetMovement, error) {
	if err := reportDates(p, "from", "to"); err != nil {
		return nil, err
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	by := map[string]*assetMovement{}
	arows, err := db.DB.Query(fmt.Sprintf(`SELECT id, data, status FROM %s.documents WHERE doctype = 'Asset' AND deleted_at IS NULL`, schema))
	if err != nil {
		return nil, err
	}
	defer arows.Close()
	for arows.Next() {
		var id, raw, status string
		if err := arows.Scan(&id, &raw, &status); err != nil {
			return nil, err
		}
		data := map[string]interface{}{}
		if err := json.Unmarshal([]byte(raw), &data); err != nil {
			return nil, fmt.Errorf("asset %s: %v", id, err)
		}
		data["status"] = status
		m := &assetMovement{id: id, code: firstNonEmpty(strField(data, "code"), id), category: firstNonEmpty(strField(data, "category"), assetReportNoCat), status: status}
		if m.live = status == "Capitalised"; m.live {
			m.registerCost = assetCostPaise(data)
		}
		by[id] = m
	}
	if err := arows.Err(); err != nil {
		return nil, err
	}
	other := &assetMovement{code: assetReportOther, category: assetReportOther}

	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT CASE WHEN p.document_type IN ('Asset', 'Asset-Disposal') THEN p.document_id ELSE '' END, p.account_code,
		       CASE WHEN $1 <> '' AND p.created_at < public.erp_day_start($1::date) THEN 'opening'
		            WHEN $2 <> '' AND p.created_at >= public.erp_day_start($2::date + 1) THEN 'later'
		            WHEN p.document_type = 'Asset-Disposal' THEN 'disposed'
		            WHEN p.document_type <> 'Asset' THEN 'other'
		            WHEN p.idempotency_key LIKE '%%:CWIP-CAPITALIZE%%' THEN 'cwip'
		            WHEN p.idempotency_key LIKE '%%:CAPITALIZE%%' THEN 'bought'
		            WHEN p.idempotency_key LIKE '%%:ADJ:%%' THEN 'adjusted'
		            WHEN p.idempotency_key LIKE '%%:DEP:%%' THEN 'depreciation'
		            ELSE 'other' END,
		       SUM(p.debit - p.credit)::bigint
		  FROM %s.gl_postings p WHERE p.account_code IN ($3, $4) GROUP BY 1, 2, 3`, schema),
		strings.TrimSpace(p["from"]), strings.TrimSpace(p["to"]), assetAccFixed, assetAccAccumulated)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	stock, err := assetsFromStock(schema)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id, account, kind string
		var n int64
		if err := rows.Scan(&id, &account, &kind, &n); err != nil {
			return nil, err
		}
		m := by[id]
		if m == nil {
			m = other
		}
		if account == assetAccFixed {
			m.ledgerCost += n
		}
		if kind == "later" {
			continue
		}
		m.moved = true
		if account == assetAccAccumulated {
			n = -n // a credit balance, shown as depreciation
			switch kind {
			case "opening":
				m.depOpening += n
			case "depreciation":
				m.depCharge += n
			case "adjusted":
				m.depImpaired += n
			case "disposed":
				m.depDisposed += n
			default:
				m.depOther += n
			}
			continue
		}
		switch kind {
		case "opening":
			m.opening += n
		case "bought":
			if stock[id] { // 646.11: its cost waited in 1450
				m.cwip += n
			} else {
				m.bought += n
			}
		case "cwip":
			m.cwip += n
		case "adjusted":
			m.revalued += n
		case "disposed":
			m.disposed += n
		default:
			m.other += n
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]*assetMovement, 0, len(by)+1)
	for _, m := range by {
		if m.moved || m.registerCost != m.ledgerCost {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].code < out[j].code })
	if other.moved || other.ledgerCost != 0 {
		out = append(out, other)
	}
	return out, nil
}

// assetsFromStock are the assets a material issue raised.
func assetsFromStock(schema string) (map[string]bool, error) {
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT id FROM %s.documents WHERE doctype = 'Asset' AND COALESCE(data->>'source_issue', '') <> ''`, schema))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

func assetRollForward(tenantID string, p map[string]string) ([]map[string]interface{}, error) {
	list, err := assetMovements(tenantID, p)
	if err != nil {
		return nil, err
	}
	sums := map[string]*assetMovement{}
	for _, m := range list {
		if sums[m.category] == nil {
			sums[m.category] = &assetMovement{}
		}
		sums[m.category].add(m)
	}
	out := make([]map[string]interface{}, 0, len(sums))
	last := map[string]interface{}(nil)
	for _, k := range sortedStringKeys(sums) {
		row := sums[k].row()
		row["category"] = k
		if k == assetReportOther {
			last = row
			continue
		}
		out = append(out, row)
	}
	if last != nil {
		out = append(out, last)
	}
	return out, nil
}

func assetRollForwardAssets(tenantID, rowKey string, p map[string]string) ([]map[string]interface{}, error) {
	list, err := assetMovements(tenantID, p)
	if err != nil {
		return nil, err
	}
	out := []map[string]interface{}{}
	for _, m := range list {
		if m.category != rowKey {
			continue
		}
		r := m.row()
		out = append(out, map[string]interface{}{"asset": m.code, "status": m.status, "opening": r["opening"], "closing": r["closing"],
			"dep_closing": r["dep_closing"], "net": r["net"], "register_gap": r["register_gap"]})
	}
	return out, nil
}

// --- work in progress --------------------------------------------------------

// cwipMove is one amount into (or, negative, out of) 1450 for an asset.
type cwipMove struct {
	asset, day string
	paise      int64
}

func cwipMoves(schema string) ([]cwipMove, error) {
	rows, err := db.DB.Query(fmt.Sprintf(`
		WITH posted AS (SELECT document_type, document_id, MIN(public.erp_local_date(created_at)) AS day FROM %[1]s.gl_postings
			WHERE account_code = $1 AND debit > 0 AND document_type IN ('VendorInvoice', $2) GROUP BY 1, 2)
		SELECT l->>'cwip_asset', COALESCE(t.day, public.erp_local_date(d.created_at))::text,
		       (l->>'net_paise')::bigint + CASE WHEN COALESCE((l->>'blocked')::boolean, false) THEN COALESCE((l->>'tax_paise')::bigint, 0) ELSE 0 END
		  FROM %[1]s.documents d
		  CROSS JOIN LATERAL jsonb_array_elements(CASE WHEN jsonb_typeof(d.data->'expense_lines') = 'array' THEN d.data->'expense_lines' ELSE '[]'::jsonb END) l
		  LEFT JOIN posted t ON t.document_type = 'VendorInvoice' AND t.document_id = d.id
		 WHERE d.doctype = 'VendorInvoice' AND d.deleted_at IS NULL AND d.status <> 'Cancelled' AND d.data->>'expense_posted' = 'Yes' AND COALESCE(l->>'cwip_asset', '') <> ''
		UNION ALL
		SELECT a.id, COALESCE(t.day, public.erp_local_date(a.created_at))::text, (a.data->>'source_cost_paise')::numeric::bigint
		  FROM %[1]s.documents a LEFT JOIN posted t ON t.document_type = $2 AND t.document_id = a.data->>'source_issue'
		 WHERE a.doctype = 'Asset' AND a.deleted_at IS NULL AND a.status <> 'Cancelled' AND COALESCE(a.data->>'source_issue', '') <> '' AND COALESCE(a.data->>'source_cost_paise', '') <> ''
		UNION ALL
		SELECT p.document_id, public.erp_local_date(p.created_at)::text, SUM(p.debit - p.credit)::bigint
		  FROM %[1]s.gl_postings p WHERE p.account_code = $1 AND p.document_type = 'Asset' GROUP BY p.document_id, public.erp_local_date(p.created_at)`,
		schema), cwipAccount, MaterialIssueDoctype)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []cwipMove
	for rows.Next() {
		var m cwipMove
		if err := rows.Scan(&m.asset, &m.day, &m.paise); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func cwipAgeing(tenantID string, p map[string]string) ([]map[string]interface{}, error) {
	if err := reportDates(p, "from", "to"); err != nil {
		return nil, err
	}
	schema, depts, err := companyBook(tenantID)
	if err != nil {
		return nil, err
	}
	from, to := strings.TrimSpace(p["from"]), strings.TrimSpace(p["to"])
	at := firstNonEmpty(to, BusinessToday())
	moves, err := cwipMoves(schema)
	if err != nil {
		return nil, err
	}
	type line struct {
		opening, in, out int64
		since            string
		parts            []cwipMove
	}
	by := map[string]*line{}
	var known, knownOpening int64
	for _, m := range moves {
		if to != "" && m.day > to {
			continue
		}
		l := by[m.asset]
		if l == nil {
			l = &line{}
			by[m.asset] = l
		}
		known += m.paise
		switch {
		case from != "" && m.day < from:
			l.opening += m.paise
			knownOpening += m.paise
		case m.paise < 0:
			l.out += m.paise
		default:
			l.in += m.paise
		}
		if m.paise > 0 {
			l.parts = append(l.parts, m)
			if l.since == "" || m.day < l.since {
				l.since = m.day
			}
		}
	}
	var ledger, ledgerOpening int64
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT COALESCE(SUM(debit - credit), 0)::bigint,
			COALESCE(SUM(debit - credit) FILTER (WHERE $1 <> '' AND created_at < public.erp_day_start(NULLIF($1, '')::date)), 0)::bigint
		FROM %s.gl_postings WHERE account_code = $3 AND ($2 = '' OR created_at < public.erp_day_start(NULLIF($2, '')::date + 1))`, schema),
		from, to, cwipAccount).Scan(&ledger, &ledgerOpening); err != nil {
		return nil, err
	}
	r := PaiseToRupees
	out := []map[string]interface{}{}
	for _, id := range sortedStringKeys(by) {
		l := by[id]
		closing := l.opening + l.in + l.out
		if closing == 0 && l.in == 0 && l.out == 0 {
			continue // settled before the dates asked for
		}
		data, status, err := fetchDocData(tenantID, "Asset", id)
		if err != nil {
			data = map[string]interface{}{}
		}
		if !depts.wanted(p, strField(data, "department")) {
			continue
		}
		row := map[string]interface{}{"asset": firstNonEmpty(strField(data, "code"), id), "asset_doctype": "Asset", "asset_id": id,
			"category": strField(data, "category"), "department": depts.name(strField(data, "department")), "status": status,
			"opening": r(l.opening), "added": r(l.in), "capitalised": r(l.out), "closing": r(closing), "since": "", "days": "",
			"under_1": 0.0, "y1_2": 0.0, "y2_3": 0.0, "over_3": 0.0, "budget": 0.0, "over_budget": 0.0}
		if closing != 0 {
			row["since"], row["days"] = l.since, daysApart(l.since, at)
			// An asset is capitalised whole, so what is left is every part of it.
			var ages [4]int64
			for _, m := range l.parts {
				ages[cwipAge(m.day, at)] += m.paise
			}
			row["under_1"], row["y1_2"], row["y2_3"], row["over_3"] = r(ages[0]), r(ages[1]), r(ages[2]), r(ages[3])
			if budget := numFromInterface(data["cwip_budget"]); budget > 0 {
				row["budget"] = budget
				row["over_budget"] = math.Max(0, round2(r(closing)-budget))
			}
		}
		out = append(out, row)
	}
	if rest := ledger - known; strings.TrimSpace(p["department"]) == "" && (rest != 0 || ledgerOpening != knownOpening) {
		open := ledgerOpening - knownOpening
		out = append(out, map[string]interface{}{"asset": assetReportOther, "category": "", "department": "", "status": "", "since": "", "days": "",
			"opening": r(open), "added": r(rest - open), "capitalised": 0.0, "closing": r(rest), "under_1": 0.0, "y1_2": 0.0, "y2_3": 0.0, "over_3": 0.0,
			"budget": 0.0, "over_budget": 0.0})
	}
	return out, nil
}

// cwipAge is the Schedule III age band a day falls in at another day.
func cwipAge(day, at string) int {
	d, err1 := time.Parse("2006-01-02", day)
	t, err2 := time.Parse("2006-01-02", at)
	if err1 != nil || err2 != nil {
		return 0
	}
	for years := 3; years > 0; years-- {
		if !d.AddDate(years, 0, 0).After(t) {
			return years
		}
	}
	return 0
}

func daysApart(day, at string) int {
	d, err1 := time.Parse("2006-01-02", day)
	t, err2 := time.Parse("2006-01-02", at)
	if err1 != nil || err2 != nil {
		return 0
	}
	return int(t.Sub(d).Hours() / 24)
}

// --- goods received not billed ------------------------------------------------

type openReceipt struct {
	id, code, kind, vendor, store, day string
	paise                              int64
}

// openReceipts are the receipts still holding a balance on 2120, with what the
// ledger holds there that no receipt explains last (id "").
func openReceipts(schema string, p map[string]string) ([]openReceipt, error) {
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT COALESCE(d.id, ''), COALESCE(MAX(COALESCE(NULLIF(d.data->>'code', ''), d.id)), ''), COALESCE(bool_or(%[2]s), false),
		       COALESCE(MAX(COALESCE(NULLIF(d.data->>'vendor', ''), d.data->>'vendor_id')), ''), COALESCE(MAX(d.data->>'location'), ''),
		       MIN(public.erp_local_date(p.created_at))::text, SUM(p.credit - p.debit)::bigint
		  FROM %[1]s.gl_postings p LEFT JOIN %[1]s.documents d ON p.document_type = 'GRN' AND d.doctype = 'GRN' AND d.id = p.document_id
		 WHERE p.account_code = $2 AND ($1 = '' OR p.created_at < public.erp_day_start(NULLIF($1, '')::date + 1))
		 GROUP BY COALESCE(d.id, '') HAVING SUM(p.credit - p.debit) <> 0 ORDER BY 1 DESC`, schema, companyUseSQL("d.data")), strings.TrimSpace(p["as_on"]), AccountGRNI)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []openReceipt
	for rows.Next() {
		var r openReceipt
		var company bool
		if err := rows.Scan(&r.id, &r.code, &company, &r.vendor, &r.store, &r.day, &r.paise); err != nil {
			return nil, err
		}
		r.kind = buyingTypeTrading
		if company {
			r.kind = poKindCompanyUse
		}
		if r.id == "" {
			r.kind = grniReportOther
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func grniByType(tenantID string, p map[string]string) ([]map[string]interface{}, error) {
	if err := reportDates(p, "as_on"); err != nil {
		return nil, err
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	list, err := openReceipts(schema, p)
	if err != nil {
		return nil, err
	}
	at := firstNonEmpty(strings.TrimSpace(p["as_on"]), BusinessToday())
	type sum struct {
		n             int
		ages          [4]int64
		total, assets int64
		oldest        string
	}
	sums := map[string]*sum{buyingTypeTrading: {}, poKindCompanyUse: {}}
	for _, r := range list {
		s := sums[r.kind]
		if s == nil {
			s = &sum{}
			sums[r.kind] = s
		}
		if r.id != "" {
			s.n++
		}
		age := 0
		if d := daysApart(r.day, at); d > 90 {
			age = 3
		} else if d > 60 {
			age = 2
		} else if d > 30 {
			age = 1
		}
		s.ages[age] += r.paise
		s.total += r.paise
		if s.oldest == "" || r.day < s.oldest {
			s.oldest = r.day
		}
	}
	if at >= BusinessToday() { // what waits today; a past day's drafts are not kept
		rows, err := db.DB.Query(fmt.Sprintf(`SELECT COALESCE(%[2]s, false), a.data->>'cost'
			FROM %[1]s.documents a LEFT JOIN %[1]s.documents g ON g.doctype = 'GRN' AND g.id = a.data->>'source_grn'
			WHERE a.doctype = 'Asset' AND a.deleted_at IS NULL AND a.status = 'Draft' AND COALESCE(a.data->>'source_grn', '') <> ''`, schema, companyUseSQL("g.data")))
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var company bool
			var cost *string
			if err := rows.Scan(&company, &cost); err != nil {
				return nil, err
			}
			kind := buyingTypeTrading
			if company {
				kind = poKindCompanyUse
			}
			if cost != nil {
				sums[kind].assets += RupeesToPaise(numFromInterface(*cost))
			}
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	r := PaiseToRupees
	out := []map[string]interface{}{}
	for _, k := range []string{buyingTypeTrading, poKindCompanyUse, grniReportOther} {
		s := sums[k]
		if s == nil {
			continue
		}
		out = append(out, map[string]interface{}{"type": k, "receipts": s.n, "d30": r(s.ages[0]), "d60": r(s.ages[1]), "d90": r(s.ages[2]), "older": r(s.ages[3]),
			"open": r(s.total), "oldest": s.oldest, "assets": r(s.assets)})
	}
	return out, nil
}

func grniByTypeReceipts(tenantID, rowKey string, p map[string]string) ([]map[string]interface{}, error) {
	if err := reportDates(p, "as_on"); err != nil {
		return nil, err
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	list, err := openReceipts(schema, p)
	if err != nil {
		return nil, err
	}
	vendors, err := documentNames(schema, "Vendor")
	if err != nil {
		return nil, err
	}
	out := []map[string]interface{}{}
	for _, r := range list {
		if r.kind == rowKey && r.id != "" {
			out = append(out, map[string]interface{}{"receipt": r.code, "date": r.day, "vendor": firstNonEmpty(vendors[r.vendor], r.vendor), "store": r.store, "not_billed": PaiseToRupees(r.paise)})
		}
	}
	return out, nil
}

// --- low-value assets -----------------------------------------------------------

func lowValueAssets(tenantID string, p map[string]string) ([]map[string]interface{}, error) {
	if err := reportDates(p, "from", "to"); err != nil {
		return nil, err
	}
	schema, depts, err := companyBook(tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT d.id, d.data, d.status, COALESCE((SELECT SUM(p.debit - p.credit) FROM %[1]s.gl_postings p
			WHERE p.document_type = 'Asset' AND p.document_id = d.id AND p.account_code = $3), 0)::bigint
		  FROM %[1]s.documents d
		 WHERE d.doctype = 'Asset' AND d.deleted_at IS NULL AND d.data->>'low_value_writeoff' = 'true' AND d.status IN ('Capitalised', 'Disposed')
		   AND ($1 = '' OR d.data->>'capitalisation_date' >= $1) AND ($2 = '' OR d.data->>'capitalisation_date' <= $2)
		 ORDER BY d.data->>'capitalisation_date' DESC, d.id`, schema), strings.TrimSpace(p["from"]), strings.TrimSpace(p["to"]), assetAccDepExpense)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	vendors, err := documentNames(schema, "Vendor")
	if err != nil {
		return nil, err
	}
	out := []map[string]interface{}{}
	for rows.Next() {
		var id, raw, status string
		var off int64
		if err := rows.Scan(&id, &raw, &status, &off); err != nil {
			return nil, err
		}
		data := map[string]interface{}{}
		if err := json.Unmarshal([]byte(raw), &data); err != nil {
			return nil, fmt.Errorf("asset %s: %v", id, err)
		}
		if !depts.wanted(p, strField(data, "department")) {
			continue
		}
		data["status"] = status
		cost := assetCostPaise(data)
		left := cost - off
		if status == "Disposed" || left < 0 {
			left = 0
		}
		name := strField(data, "category")
		if sku := strField(data, "item_code"); sku != "" {
			if item, err := ResolveItemBySKU(tenantID, sku); err == nil {
				name = firstNonEmpty(strField(item.Data, "name"), name)
			}
		}
		vendor := strField(data, "vendor")
		out = append(out, map[string]interface{}{"asset": firstNonEmpty(strField(data, "code"), id), "asset_doctype": "Asset", "asset_id": id,
			"tag_no": strField(data, "tag_no"), "name": name, "category": strField(data, "category"), "department": depts.name(strField(data, "department")),
			"custodian": strField(data, "custodian"), "location": strField(data, "location"), "date": strField(data, "capitalisation_date"),
			"cost": PaiseToRupees(cost), "written_off": PaiseToRupees(off), "to_write_off": PaiseToRupees(left),
			"vendor": firstNonEmpty(vendors[vendor], vendor), "po": strField(data, "source_po"), "status": status})
	}
	return out, rows.Err()
}
