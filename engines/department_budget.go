// engines: what each department may still spend - its budgets, what has posted
// against them, and what open company purchases have already spoken for.

package engines

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"wholeops_erp/db"

	"github.com/lib/pq"
)

// Items 646.6 and 646.8 (ask 646). A department's budget is an Approved Budget
// on its cost centre, one per account. A Budget with an item category is an
// open-to-buy budget for stock (procurement_open_to_buy.go) and is not one.
//
//   - Spent is what posted to that cost centre and account inside the budget's
//     own dates, debits less credits, so a return gives the money back.
//   - On order is what is still to come on Company use POs, and on requests
//     sent or approved that are not on a PO yet.
//   - Departments that share a cost centre share its budget, on one row.
//
// departmentBudgets is the one reading: the report, the dashboard and the check
// at submission all use it, so they cannot disagree.

// departmentBudget is one budget: a cost centre, an account and its dates.
type departmentBudget struct {
	Departments             []string // names, A to Z
	CostCenter, CostName    string
	Account, AccountName    string
	From, To                string
	Planned, Spent, OnOrder float64
}

func (b *departmentBudget) left() float64 { return round2(b.Planned - b.Spent - b.OnOrder) }

func (b *departmentBudget) usedPct() float64 {
	if b.Planned <= 0 {
		return 0
	}
	return math.Round((b.Spent+b.OnOrder)/b.Planned*1000) / 10
}

// departmentRef is a department by id, code or name, as records have held it.
type departmentRef struct{ ID, Code, Name, Status, CostCenter string }

type departmentBook struct {
	list []departmentRef
	by   map[string]*departmentRef
}

func loadDepartments(schema string) (*departmentBook, error) {
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT id, COALESCE(data->>'code', ''), COALESCE(NULLIF(data->>'name', ''), data->>'code', id),
		status, COALESCE(data->>'cost_center', '') FROM %s.documents WHERE doctype = 'Department' AND deleted_at IS NULL
		ORDER BY (status = 'Active') DESC, id`, schema))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	b := &departmentBook{by: map[string]*departmentRef{}}
	for rows.Next() {
		var d departmentRef
		if err := rows.Scan(&d.ID, &d.Code, &d.Name, &d.Status, &d.CostCenter); err != nil {
			return nil, err
		}
		b.list = append(b.list, d)
	}
	for i := range b.list { // ids first: a name never hides another department's id
		b.by[strings.ToLower(b.list[i].ID)] = &b.list[i]
	}
	for i := range b.list {
		for _, k := range []string{b.list[i].Code, b.list[i].Name} {
			if k = strings.ToLower(strings.TrimSpace(k)); k != "" && b.by[k] == nil {
				b.by[k] = &b.list[i]
			}
		}
	}
	return b, rows.Err()
}

func (b *departmentBook) get(ref string) *departmentRef {
	return b.by[strings.ToLower(strings.TrimSpace(ref))]
}

const noDepartment = "No department"

// name is what a report shows: the department's name, what an old record held
// as text, or "No department".
func (b *departmentBook) name(ref string) string {
	if d := b.get(ref); d != nil {
		return d.Name
	}
	if ref = strings.TrimSpace(ref); ref != "" {
		return ref
	}
	return noDepartment
}

func (b *departmentBook) costCenter(ref string) string {
	if d := b.get(ref); d != nil {
		return d.CostCenter
	}
	return ""
}

// companyLineAccounts finds the account a company purchase line is charged to:
// fixed assets for an asset item, else the item's expense account.
type companyLineAccounts struct {
	tenantID string
	seen     map[string]string
}

func (c *companyLineAccounts) of(sku string) string {
	if sku = strings.TrimSpace(sku); sku == "" {
		return AccountConsumablesExpense
	}
	if a, ok := c.seen[sku]; ok {
		return a
	}
	a := AccountConsumablesExpense
	if policy, item, ok := ItemPolicyForSKU(c.tenantID, sku); ok {
		if IsFixedAssetItem(c.tenantID, item) {
			a = assetAccFixed
		} else if policy.ExpenseAccount != "" {
			a = policy.ExpenseAccount
		}
	}
	c.seen[sku] = a
	return a
}

// companyDocAmounts is what a requisition or Company use PO asks for, by
// account, before tax. openOnly leaves out what a PO has received or closed and
// what a requisition has already put on a PO.
func companyDocAmounts(acc *companyLineAccounts, doctype, docID string, data map[string]interface{}, openOnly bool) (map[string]float64, error) {
	out := map[string]float64{}
	if doctype == "PurchaseOrder" {
		lines, err := reqLinesOf(data["items"])
		if err != nil || len(lines) == 0 {
			return out, nil // an unreadable old PO has no lines to count
		}
		var open []float64
		if openOnly {
			if open, _, err = poLineOpenQty(acc.tenantID, docID, lines); err != nil {
				return nil, err
			}
		}
		for i, l := range lines {
			v := poLineNetValue(l)
			if due := poLineDueQty(l); openOnly && due > 0 {
				v *= open[i] / due
			}
			out[acc.of(strField(l, "sku"))] += v
		}
		return out, nil
	}
	lines, _ := reqLinesOf(data["items"])
	if len(lines) == 0 {
		out[AccountConsumablesExpense] = numFromInterface(data["total_amount"])
		return out, nil
	}
	for _, l := range lines {
		if openOnly && strField(l, "po_id") != "" {
			continue
		}
		out[acc.of(strField(l, "sku"))] += numFromInterface(l["est_rate"]) * numFromInterface(l["qty"])
	}
	return out, nil
}

// addOpenCompanyOrders puts what open company purchases will still cost on the
// budgets. A Draft counts only when it came from a requisition, whose approval
// already spoke for the money. exceptID is a document being checked now.
func addOpenCompanyOrders(tenantID, schema string, depts *departmentBook, budgets map[string][]*departmentBudget, exceptID string) error {
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT id, doctype, data FROM %[1]s.documents
		WHERE deleted_at IS NULL AND id <> $1 AND %[2]s AND COALESCE(data->>'department', '') <> ''
		  AND ((doctype = 'PurchaseOrder' AND (status NOT IN ('Draft', 'Cancelled', 'Rejected', 'Closed')
		         OR (status = 'Draft' AND COALESCE(NULLIF(data->>'source_requisition_id', ''), data->>'source_requisition_ids', '') <> '')))
		    OR (doctype = 'PurchaseRequisition' AND status IN ('Pending Approval', 'Approved')))`, schema, companyUseSQL("data")), exceptID)
	if err != nil {
		return err
	}
	type doc struct{ id, doctype, raw string }
	var docs []doc
	for rows.Next() {
		var d doc
		if err := rows.Scan(&d.id, &d.doctype, &d.raw); err != nil {
			rows.Close()
			return err
		}
		docs = append(docs, d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	acc := &companyLineAccounts{tenantID: tenantID, seen: map[string]string{}}
	for _, d := range docs {
		var data map[string]interface{}
		if json.Unmarshal([]byte(d.raw), &data) != nil {
			continue
		}
		cc := depts.costCenter(strField(data, "department"))
		if cc == "" {
			continue
		}
		amounts, err := companyDocAmounts(acc, d.doctype, d.id, data, true)
		if err != nil {
			return err
		}
		for account, v := range amounts {
			for _, b := range budgets[cc+"|"+account] {
				b.OnOrder += v
			}
		}
	}
	return nil
}

// departmentBudgets reads every department budget in force on a day (blank =
// today). exceptID leaves one document out of what is on order.
func departmentBudgets(tenantID, asOn, exceptID string) ([]*departmentBudget, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	if asOn = strings.TrimSpace(asOn); asOn == "" {
		asOn = BusinessToday()
	}
	if _, err := time.Parse("2006-01-02", asOn); err != nil {
		return nil, &ValidationError{Code: "GLOBAL-0002", SubFor: "As on", Message: "the date is not readable"}
	}
	depts, err := loadDepartments(schema)
	if err != nil {
		return nil, err
	}
	names := map[string][]string{}
	for _, d := range depts.list {
		if d.Status == "Active" && d.CostCenter != "" {
			names[d.CostCenter] = append(names[d.CostCenter], d.Name)
		}
	}
	if len(names) == 0 {
		return nil, nil
	}
	centers := sortedStringKeys(names)
	rows, err := db.DB.Query(fmt.Sprintf(`
		WITH b AS (
		  SELECT data->>'cost_center' AS cc, TRIM(data->>'account_code') AS account,
		         left(data->>'period_start', 10) AS from_day, left(data->>'period_end', 10) AS to_day,
		         SUM(COALESCE(NULLIF(data->>'planned_amount', '')::numeric, 0)) AS planned
		    FROM %[1]s.documents
		   WHERE doctype = 'Budget' AND status = 'Approved' AND deleted_at IS NULL
		     AND COALESCE(TRIM(data->>'item_category'), '') = '' AND data->>'cost_center' = ANY($1)
		     AND left(data->>'period_start', 10) <= $2 AND left(data->>'period_end', 10) >= $2
		   GROUP BY 1, 2, 3, 4)
		SELECT b.cc, COALESCE((SELECT NULLIF(c.data->>'name', '') FROM %[1]s.documents c WHERE c.id = b.cc AND c.doctype = 'CostCenter'), b.cc),
		       b.account, COALESCE(a.account_name, ''), b.from_day, b.to_day, b.planned::float8,
		       COALESCE((SELECT SUM(p.debit - p.credit) FROM %[1]s.gl_postings p WHERE p.cost_center = b.cc AND p.account_code = b.account
		          AND p.created_at >= public.erp_day_start(b.from_day::date) AND p.created_at < public.erp_day_start(b.to_day::date + 1)), 0)::bigint
		  FROM b LEFT JOIN %[1]s.gl_accounts a ON a.account_code = b.account`, schema), pq.Array(centers), asOn)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*departmentBudget
	byKey := map[string][]*departmentBudget{}
	for rows.Next() {
		b := &departmentBudget{}
		var paise int64
		if err := rows.Scan(&b.CostCenter, &b.CostName, &b.Account, &b.AccountName, &b.From, &b.To, &b.Planned, &paise); err != nil {
			return nil, err
		}
		b.Spent = PaiseToRupees(paise)
		b.Departments = names[b.CostCenter]
		sort.Strings(b.Departments)
		out = append(out, b)
		byKey[b.CostCenter+"|"+b.Account] = append(byKey[b.CostCenter+"|"+b.Account], b)
	}
	if err := rows.Err(); err != nil || len(out) == 0 {
		return out, err
	}
	if err := addOpenCompanyOrders(tenantID, schema, depts, byKey, exceptID); err != nil {
		return nil, err
	}
	for _, b := range out {
		b.OnOrder = round2(b.OnOrder)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := strings.Join(out[i].Departments, ", "), strings.Join(out[j].Departments, ", ")
		if a != b {
			return a < b
		}
		if out[i].Account != out[j].Account {
			return out[i].Account < out[j].Account
		}
		return out[i].From < out[j].From
	})
	return out, nil
}
