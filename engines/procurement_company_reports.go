// engines: the company buying reports - requests, orders, receipts, spend,
// budget, assets and depreciation, each by department.

package engines

import (
	"fmt"
	"strings"
	"time"
	"wholeops_erp/db"
)

// Item 646.6 (ask 646, "Even our FA etc should easily manged"). Trading has its
// own purchase reports, where the Type filter keeps company buying out (646.5);
// these seven are company buying only, and every one reads by department. A
// record with no department shows as "No department" rather than being left out,
// so the totals still tie.

const companyThisMonth = "This month"

// companyReportReads: a role that may not open purchase orders does not read
// what other departments bought either.
var companyReportReads = []string{"PurchaseOrder"}

var (
	companyFrom       = ReportParam{Key: "from", Label: "From", Type: "date"}
	companyTo         = ReportParam{Key: "to", Label: "To", Type: "date"}
	companyDepartment = ReportParam{Key: "department", Label: "Department", Type: "link", Options: "Department"}
	companyStatus     = ReportParam{Key: "status", Label: "Status (optional)", Type: "select", Options: "Draft,Pending Approval,Approved,Converted,Rejected"}
	// companyPeriod lets a dashboard hold "this month": its report widgets carry fixed values, never today's dates.
	companyPeriod = ReportParam{Key: "period", Label: "Period (optional)", Type: "select", Options: companyThisMonth}
)

func companyMoney(key, label string) ReportColumn {
	return ReportColumn{Key: key, Label: label, Sensitive: true, FinanceSees: true, Total: true}
}

func registerCompanyReport(id, label, question, description string, reads []string, cols []ReportColumn, params []ReportParam, run ReportRunFunc, drill ReportDrillDownFunc) {
	reportQuestions[id] = reportQuestion{question, description}
	RegisterReport(ReportDefinition{ID: id, Label: label, Category: "Procurement", Columns: cols, Params: params,
		Run: run, DrillDown: drill, HasDrillDown: drill != nil, StoreKey: "-", ReadTypes: reads})
}

func init() {
	registerCompanyReport("company-requisitions", "Company requisitions by department",
		"What has each department asked for?",
		"Company use requisitions by department and status: how many, how much, and how long the oldest has waited.", []string{"PurchaseRequisition", "PurchaseOrder"},
		[]ReportColumn{{Key: "department", Label: "Department"}, {Key: "status", Label: "Status"}, {Key: "count", Label: "Requests", Total: true},
			companyMoney("amount", "Amount"), {Key: "oldest", Label: "Oldest"}, {Key: "days", Label: "Days"}},
		[]ReportParam{companyFrom, companyTo, companyDepartment, companyStatus}, companyRequisitions, companyRequisitionLines)
	registerCompanyReport("company-po-register", "Company use PO register",
		"What has the company ordered for its own use?",
		"Every Company use purchase order with its department, vendor, value and what is still to come.", companyReportReads,
		[]ReportColumn{{Key: "po", Label: "PO", Type: "doclink"}, {Key: "date", Label: "Date"}, {Key: "department", Label: "Department"},
			{Key: "vendor", Label: "Vendor"}, {Key: "store", Label: "Store"}, {Key: "status", Label: "Status"},
			{Key: "qty", Label: "Qty", Total: true}, {Key: "received", Label: "Received", Total: true}, {Key: "open", Label: "To come", Total: true},
			companyMoney("amount", "Amount"), companyMoney("open_amount", "Still to come")},
		[]ReportParam{companyFrom, companyTo, companyDepartment}, companyPORegister, nil)
	registerCompanyReport("company-receipts", "Company receipts",
		"What came in for the company's own use?",
		"Every receipt on a Company use purchase order, with the department it was bought for and its value.", []string{"GRN", "PurchaseOrder"},
		[]ReportColumn{{Key: "grn", Label: "Receipt", Type: "doclink"}, {Key: "date", Label: "Date"}, {Key: "po", Label: "PO"},
			{Key: "department", Label: "Department"}, {Key: "vendor", Label: "Vendor"}, {Key: "store", Label: "Store"}, {Key: "status", Label: "Status"},
			{Key: "qty", Label: "Accepted", Total: true}, companyMoney("amount", "Value")},
		[]ReportParam{companyFrom, companyTo, companyDepartment}, companyReceipts, nil)
	registerCompanyReport("company-spend", "Company spend by department and account",
		"Where did each department's money go?",
		"What company buying posted to expense accounts, and assets capitalised, by department and account.", companyReportReads,
		[]ReportColumn{{Key: "department", Label: "Department"}, {Key: "account", Label: "Account"}, {Key: "account_name", Label: "Account name"},
			{Key: "documents", Label: "Documents"}, companyMoney("amount", "Spent")},
		[]ReportParam{companyPeriod, companyFrom, companyTo, companyDepartment}, companySpend, companySpendPostings)
	registerCompanyReport("company-budget", "Department budget against actual",
		"How much of its budget has each department used?",
		"Each department's approved budget by account, less what was spent and what is still on order.", companyReportReads,
		[]ReportColumn{{Key: "department", Label: "Department"}, {Key: "cost_center", Label: "Cost centre"}, {Key: "account", Label: "Account"},
			{Key: "account_name", Label: "Account name"}, {Key: "period", Label: "Period"}, companyMoney("budget", "Budget"),
			companyMoney("spent", "Spent"), companyMoney("on_order", "On order"), companyMoney("left", "Left"), {Key: "used_pct", Label: "Used %"}},
		[]ReportParam{{Key: "as_on", Label: "As on", Type: "date"}, companyDepartment}, companyBudget, nil)
	registerCompanyReport("company-assets", "Assets by department and custodian",
		"Who holds which assets?",
		"Assets on the books by department and custodian, with cost, depreciation and net block.", []string{"Asset", "PurchaseOrder"},
		[]ReportColumn{{Key: "department", Label: "Department"}, {Key: "custodian", Label: "Custodian"}, {Key: "count", Label: "Assets", Total: true},
			companyMoney("cost", "Cost"), companyMoney("depreciation", "Depreciation"), companyMoney("net", "Net block")},
		[]ReportParam{companyDepartment}, companyAssets, companyAssetLines)
	registerCompanyReport("company-depreciation", "Depreciation by department",
		"What does depreciation cost each department?",
		"Depreciation posted to the ledger each month, by the asset's department.", []string{"Asset", "PurchaseOrder"},
		[]ReportColumn{{Key: "department", Label: "Department"}, {Key: "month", Label: "Month"}, {Key: "assets", Label: "Assets"},
			companyMoney("amount", "Depreciation")},
		[]ReportParam{companyFrom, companyTo, companyDepartment}, companyDepreciation, nil)
}

// companyBook is what every one of these reports starts with.
func companyBook(tenantID string) (string, *departmentBook, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return "", nil, err
	}
	depts, err := loadDepartments(schema)
	return schema, depts, err
}

// wanted reports whether a row's department passes the Department filter, which
// may name it by id, code or name.
func (b *departmentBook) wanted(p map[string]string, ref string) bool {
	f := strings.TrimSpace(p["department"])
	return f == "" || b.name(f) == b.name(ref)
}

// companyDocs are the Company use records of one type in the dates asked for.
func companyDocs(tenantID, doctype string, p map[string]string, depts *departmentBook) ([]reportDoc, error) {
	docs, err := docsBetween(tenantID, doctype, p)
	if err != nil {
		return nil, err
	}
	out := docs[:0]
	for _, d := range docs {
		if status := strings.TrimSpace(p["status"]); status != "" && d.status != status {
			continue
		}
		if POIsCompanyUse(d.data) && depts.wanted(p, strField(d.data, "department")) {
			out = append(out, d)
		}
	}
	return out, nil
}

// companyDates is p with This month turned into its first day, unless From is given.
func companyDates(p map[string]string) map[string]string {
	if strings.TrimSpace(p["period"]) != companyThisMonth || strings.TrimSpace(p["from"]) != "" {
		return p
	}
	out := make(map[string]string, len(p)+1)
	for k, v := range p {
		out[k] = v
	}
	out["from"] = BusinessToday()[:8] + "01"
	return out
}

func companyDay(t time.Time) string { return t.Format("2006-01-02") }

func requisitionAmount(d map[string]interface{}) float64 {
	lines, _ := reqLinesOf(d["items"])
	if len(lines) == 0 {
		return numFromInterface(d["total_amount"])
	}
	v := 0.0
	for _, l := range lines {
		v += numFromInterface(l["est_rate"]) * numFromInterface(l["qty"])
	}
	return v
}

func companyRequisitions(tenantID string, p map[string]string) ([]map[string]interface{}, error) {
	_, depts, err := companyBook(tenantID)
	if err != nil {
		return nil, err
	}
	docs, err := companyDocs(tenantID, "PurchaseRequisition", p, depts)
	if err != nil {
		return nil, err
	}
	type sum struct {
		department, status, oldest string
		count                      int
		amount                     float64
	}
	sums := map[string]*sum{}
	for _, d := range docs {
		name := depts.name(strField(d.data, "department"))
		s := sums[name+"|"+d.status]
		if s == nil {
			s = &sum{department: name, status: d.status}
			sums[name+"|"+d.status] = s
		}
		s.count++
		s.amount += requisitionAmount(d.data)
		if day := companyDay(d.at); s.oldest == "" || day < s.oldest {
			s.oldest = day
		}
	}
	out := make([]map[string]interface{}, 0, len(sums))
	for _, k := range sortedStringKeys(sums) {
		s := sums[k]
		row := map[string]interface{}{"department": s.department, "status": s.status, "count": s.count, "amount": round2(s.amount), "oldest": s.oldest, "days": ""}
		if s.status == "Draft" || s.status == "Pending Approval" || s.status == "Approved" { // still waiting for something
			row["days"] = daysSinceDay(s.oldest)
		}
		out = append(out, row)
	}
	return out, nil
}

// daysSinceDay is whole days from a yyyy-mm-dd day to today.
func daysSinceDay(day string) int {
	a, err1 := time.Parse("2006-01-02", day)
	b, err2 := time.Parse("2006-01-02", BusinessToday())
	if err1 != nil || err2 != nil {
		return 0
	}
	return int(b.Sub(a).Hours() / 24)
}

func companyRequisitionLines(tenantID, rowKey string, p map[string]string) ([]map[string]interface{}, error) {
	_, depts, err := companyBook(tenantID)
	if err != nil {
		return nil, err
	}
	docs, err := companyDocs(tenantID, "PurchaseRequisition", p, depts)
	if err != nil {
		return nil, err
	}
	out := []map[string]interface{}{}
	for _, d := range docs {
		if depts.name(strField(d.data, "department")) == rowKey {
			out = append(out, map[string]interface{}{"requisition": d.id, "date": companyDay(d.at), "status": d.status,
				"description": strField(d.data, "description"), "amount": round2(requisitionAmount(d.data)), "po": strField(d.data, "po_ids")})
		}
	}
	return out, nil
}

func companyPORegister(tenantID string, p map[string]string) ([]map[string]interface{}, error) {
	schema, depts, err := companyBook(tenantID)
	if err != nil {
		return nil, err
	}
	docs, err := companyDocs(tenantID, "PurchaseOrder", p, depts)
	if err != nil {
		return nil, err
	}
	vendors, err := documentNames(schema, "Vendor")
	if err != nil {
		return nil, err
	}
	out := make([]map[string]interface{}, 0, len(docs))
	for _, d := range docs {
		lines, _ := reqLinesOf(d.data["items"])
		open, taken, err := poLineOpenQty(tenantID, d.id, lines)
		if err != nil {
			return nil, err
		}
		var qty, got, toCome, amount, toComeAmount float64
		live := d.status != "Cancelled" && d.status != "Rejected" && d.status != "Closed"
		for i, l := range lines {
			due := poLineDueQty(l)
			qty += due
			got += taken[i]
			amount += poLineNetValue(l)
			if live && due > 0 {
				toCome += open[i]
				toComeAmount += poLineNetValue(l) * open[i] / due
			}
		}
		vendor := firstNonEmpty(strField(d.data, "vendor"), strField(d.data, "vendor_id"))
		out = append(out, map[string]interface{}{"po": d.id, "po_doctype": "PurchaseOrder", "po_id": d.id, "date": companyDay(d.at),
			"department": depts.name(strField(d.data, "department")), "vendor": firstNonEmpty(vendors[vendor], vendor),
			"store": firstNonEmpty(strField(d.data, "target_warehouse"), strField(d.data, "location")), "status": d.status,
			"qty": qty, "received": got, "open": toCome, "amount": round2(amount), "open_amount": round2(toComeAmount)})
	}
	return out, nil
}

// documentNames is every live record of a type, id to name.
func documentNames(schema, doctype string) (map[string]string, error) {
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT id, COALESCE(NULLIF(data->>'name', ''), data->>'code', id) FROM %s.documents
		WHERE doctype = $1 AND deleted_at IS NULL`, schema), doctype)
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

func companyReceipts(tenantID string, p map[string]string) ([]map[string]interface{}, error) {
	schema, depts, err := companyBook(tenantID)
	if err != nil {
		return nil, err
	}
	docs, err := docsBetween(tenantID, "GRN", p)
	if err != nil {
		return nil, err
	}
	vendors, err := documentNames(schema, "Vendor")
	if err != nil {
		return nil, err
	}
	type poFacts struct {
		department string
		rates      map[string]float64
	}
	pos := map[string]*poFacts{}
	readPO := func(id string) *poFacts {
		if f, ok := pos[id]; ok {
			return f
		}
		f := &poFacts{rates: map[string]float64{}}
		if po, _, err := fetchDocData(tenantID, "PurchaseOrder", id); err == nil {
			f.department = strField(po, "department")
			lines, _ := reqLinesOf(po["items"])
			for _, l := range lines {
				if due := poLineDueQty(l); due > 0 {
					f.rates[strField(l, "sku")] = poLineNetValue(l) / due
				}
			}
		}
		pos[id] = f
		return f
	}
	out := []map[string]interface{}{}
	for _, d := range docs {
		if !POIsCompanyUse(d.data) {
			continue
		}
		poID := strField(d.data, "po_id")
		po := readPO(poID)
		department := firstNonEmpty(strField(d.data, "department"), po.department)
		if !depts.wanted(p, department) {
			continue
		}
		var qty, value float64
		lines, _ := reqLinesOf(d.data["received_items"])
		for _, l := range lines {
			n := numFromInterface(l["accepted_qty"])
			from := po
			if id := strField(l, "po_id"); id != "" {
				from = readPO(id)
			}
			qty += n
			rate := numFromInterface(l["grn_price"])
			if rate <= 0 {
				rate = from.rates[strField(l, "sku")]
			}
			value += n * rate
		}
		vendor := firstNonEmpty(strField(d.data, "vendor"), strField(d.data, "vendor_id"))
		out = append(out, map[string]interface{}{"grn": d.id, "grn_doctype": "GRN", "grn_id": d.id, "date": companyDay(d.at),
			"po": firstNonEmpty(strField(d.data, "po_ids"), poID), "department": depts.name(department),
			"vendor": firstNonEmpty(vendors[vendor], vendor), "store": firstNonEmpty(strField(d.data, "location"), strField(d.data, "target_warehouse")),
			"status": d.status, "qty": qty, "amount": round2(value)})
	}
	return out, nil
}

// companySpendSQL is what company buying put on the books, one row a posting:
//   - expense from a Company use receipt, return or bill;
//   - expense from material issued to or returned by a department (company
//     stock is bought into stores and spent when it is issued);
//   - an asset's cost when it was capitalised, never its later revaluation.
//
// Goods sold, tax and what is owed are left out: they are not spend. It reads
// $1 from, $2 to, $3 and $4 the issue and return record types, $5 the asset account.
func companySpendSQL(schema string) string {
	return fmt.Sprintf(`
		SELECT COALESCE(NULLIF(p.department, ''), d.data->>'department', '') AS department, p.account_code, COALESCE(a.account_name, '') AS account_name,
		       p.document_type, p.document_id, p.created_at, p.debit - p.credit AS amount
		  FROM %[1]s.gl_postings p
		  JOIN %[1]s.documents d ON d.id = p.document_id
		  LEFT JOIN %[1]s.gl_accounts a ON a.account_code = p.account_code
		 WHERE ($1 = '' OR p.created_at >= public.erp_day_start($1::date)) AND ($2 = '' OR p.created_at < public.erp_day_start($2::date + 1))
		   AND ((LOWER(a.account_type) = 'expense' AND (d.doctype IN ($3, $4)
		          OR (d.doctype IN ('GRN', 'PurchaseReturn', 'VendorInvoice') AND %[2]s)))
		     OR (p.account_code = $5 AND d.doctype = 'Asset' AND p.idempotency_key LIKE '%%CAPITALIZE%%'))`,
		schema, companyUseSQL("d.data"))
}

type companySpendRow struct {
	department, account, accountName, doctype, docID, day string
	paise                                                 int64
}

func readCompanySpend(schema string, p map[string]string) ([]companySpendRow, error) {
	p = companyDates(p)
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT department, account_code, MAX(account_name), document_type, document_id,
		MIN(public.erp_local_date(created_at))::text, SUM(amount)::bigint FROM (%s) s
		GROUP BY department, account_code, document_type, document_id HAVING SUM(amount) <> 0 ORDER BY 1, 2, 6 DESC, 5`,
		companySpendSQL(schema)), strings.TrimSpace(p["from"]), strings.TrimSpace(p["to"]), MaterialIssueDoctype, MaterialReturnDoctype, assetAccFixed)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []companySpendRow
	for rows.Next() {
		var r companySpendRow
		if err := rows.Scan(&r.department, &r.account, &r.accountName, &r.doctype, &r.docID, &r.day, &r.paise); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func companySpend(tenantID string, p map[string]string) ([]map[string]interface{}, error) {
	schema, depts, err := companyBook(tenantID)
	if err != nil {
		return nil, err
	}
	spend, err := readCompanySpend(schema, p)
	if err != nil {
		return nil, err
	}
	type sum struct {
		department, account, accountName string
		docs                             map[string]bool
		paise                            int64
	}
	sums := map[string]*sum{}
	for _, r := range spend {
		if !depts.wanted(p, r.department) {
			continue
		}
		name := depts.name(r.department)
		s := sums[name+"|"+r.account]
		if s == nil {
			s = &sum{department: name, account: r.account, accountName: r.accountName, docs: map[string]bool{}}
			sums[name+"|"+r.account] = s
		}
		s.docs[r.docID] = true
		s.paise += r.paise
	}
	out := make([]map[string]interface{}, 0, len(sums))
	for _, k := range sortedStringKeys(sums) {
		s := sums[k]
		out = append(out, map[string]interface{}{"department": s.department, "account": s.account, "account_name": s.accountName,
			"documents": len(s.docs), "amount": PaiseToRupees(s.paise)})
	}
	return out, nil
}

func companySpendPostings(tenantID, rowKey string, p map[string]string) ([]map[string]interface{}, error) {
	schema, depts, err := companyBook(tenantID)
	if err != nil {
		return nil, err
	}
	spend, err := readCompanySpend(schema, p)
	if err != nil {
		return nil, err
	}
	out := []map[string]interface{}{}
	for _, r := range spend {
		if depts.name(r.department) == rowKey {
			out = append(out, map[string]interface{}{"date": r.day, "account": r.account, "document_type": r.doctype, "document": r.docID, "amount": PaiseToRupees(r.paise)})
		}
	}
	return out, nil
}

func companyBudget(tenantID string, p map[string]string) ([]map[string]interface{}, error) {
	_, depts, err := companyBook(tenantID)
	if err != nil {
		return nil, err
	}
	budgets, err := departmentBudgets(tenantID, p["as_on"], "")
	if err != nil {
		return nil, err
	}
	want := ""
	if f := strings.TrimSpace(p["department"]); f != "" {
		want = depts.name(f)
	}
	out := []map[string]interface{}{}
	for _, b := range budgets {
		if want != "" && !containsString(b.Departments, want) {
			continue
		}
		out = append(out, map[string]interface{}{"department": strings.Join(b.Departments, ", "), "cost_center": b.CostName, "account": b.Account,
			"account_name": b.AccountName, "period": b.From + " to " + b.To, "budget": b.Planned, "spent": b.Spent, "on_order": b.OnOrder,
			"left": b.left(), "used_pct": b.usedPct()})
	}
	return out, nil
}

// companyHeldAssets are the assets on the books: not a Draft, not disposed of.
func companyHeldAssets(tenantID string, p map[string]string, depts *departmentBook) ([]AssetRegisterEntry, error) {
	all, err := GetAssetRegister(tenantID)
	if err != nil {
		return nil, err
	}
	out := all[:0]
	for _, a := range all {
		if a.Status != "Draft" && a.Status != "Disposed" && a.Status != "Cancelled" && depts.wanted(p, a.Department) {
			out = append(out, a)
		}
	}
	return out, nil
}

func companyAssets(tenantID string, p map[string]string) ([]map[string]interface{}, error) {
	_, depts, err := companyBook(tenantID)
	if err != nil {
		return nil, err
	}
	assets, err := companyHeldAssets(tenantID, p, depts)
	if err != nil {
		return nil, err
	}
	type sum struct {
		department, custodian string
		count                 int
		cost, dep, net        float64
	}
	sums := map[string]*sum{}
	for _, a := range assets {
		name, holder := depts.name(a.Department), firstNonEmpty(strings.TrimSpace(a.Custodian), "No custodian")
		s := sums[name+"|"+holder]
		if s == nil {
			s = &sum{department: name, custodian: holder}
			sums[name+"|"+holder] = s
		}
		s.count++
		s.cost += a.Cost
		s.dep += a.AccumulatedDepreciation
		s.net += a.NetBlock
	}
	out := make([]map[string]interface{}, 0, len(sums))
	for _, k := range sortedStringKeys(sums) {
		s := sums[k]
		out = append(out, map[string]interface{}{"department": s.department, "custodian": s.custodian, "count": s.count,
			"cost": round2(s.cost), "depreciation": round2(s.dep), "net": round2(s.net)})
	}
	return out, nil
}

func companyAssetLines(tenantID, rowKey string, p map[string]string) ([]map[string]interface{}, error) {
	_, depts, err := companyBook(tenantID)
	if err != nil {
		return nil, err
	}
	assets, err := companyHeldAssets(tenantID, p, depts)
	if err != nil {
		return nil, err
	}
	out := []map[string]interface{}{}
	for _, a := range assets {
		if depts.name(a.Department) == rowKey {
			out = append(out, map[string]interface{}{"asset": a.Code, "category": a.Category, "custodian": a.Custodian, "location": a.Location,
				"status": a.Status, "cost": a.Cost, "net": a.NetBlock})
		}
	}
	return out, nil
}

func companyDepreciation(tenantID string, p map[string]string) ([]map[string]interface{}, error) {
	schema, depts, err := companyBook(tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT COALESCE(NULLIF(p.department, ''), d.data, ''), to_char(public.erp_local_date(p.created_at), 'YYYY-MM'),
		       COUNT(DISTINCT p.document_id), SUM(p.debit - p.credit)::bigint
		  FROM %[1]s.gl_postings p
		  LEFT JOIN LATERAL (SELECT a.data->>'department' AS data FROM %[1]s.documents a WHERE a.id = p.document_id AND a.doctype = 'Asset') d ON true
		 WHERE p.account_code = $3 AND p.document_type = 'Asset'
		   AND ($1 = '' OR p.created_at >= public.erp_day_start($1::date)) AND ($2 = '' OR p.created_at < public.erp_day_start($2::date + 1))
		 GROUP BY 1, 2`, schema), strings.TrimSpace(p["from"]), strings.TrimSpace(p["to"]), assetAccDepExpense)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type sum struct {
		department, month string
		assets            int
		paise             int64
	}
	sums := map[string]*sum{}
	for rows.Next() {
		var ref, month string
		var n int
		var paise int64
		if err := rows.Scan(&ref, &month, &n, &paise); err != nil {
			return nil, err
		}
		if !depts.wanted(p, ref) {
			continue
		}
		name := depts.name(ref)
		s := sums[name+"|"+month]
		if s == nil {
			s = &sum{department: name, month: month}
			sums[name+"|"+month] = s
		}
		s.assets += n
		s.paise += paise
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]map[string]interface{}, 0, len(sums))
	for _, k := range sortedStringKeys(sums) {
		s := sums[k]
		out = append(out, map[string]interface{}{"department": s.department, "month": s.month, "assets": s.assets, "amount": PaiseToRupees(s.paise)})
	}
	return out, nil
}
