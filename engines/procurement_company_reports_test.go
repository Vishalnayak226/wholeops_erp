package engines

import (
	"encoding/json"
	"fmt"
	"testing"
	"wholeops_erp/db"
)

// TestCompanyBuyingReports is item 646.6: the seven company buying reports read
// Company use records only, put every row under its department, and the budget
// row takes both what posted and what is still on order.
func TestCompanyBuyingReports(t *testing.T) {
	db.InitDB(testConnStr())
	const tenantID, p = "default", "TEST6466-"
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		t.Fatalf("schema: %v", err)
	}
	cleanup := func() {
		db.DB.Exec("DELETE FROM "+schema+".gl_postings WHERE document_id LIKE $1", p+"%")
		db.DB.Exec("DELETE FROM "+schema+".documents WHERE id LIKE $1", p+"%")
	}
	cleanup()
	defer cleanup()
	insert := func(doctype, id, status string, data map[string]interface{}) {
		t.Helper()
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec("INSERT INTO "+schema+".documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, $4, 'system')", p+id, doctype, raw, status); err != nil {
			t.Fatalf("insert %s: %v", id, err)
		}
	}
	post := func(doctype, id, account, key, department, costCenter string, rupees int64) {
		t.Helper()
		if _, err := db.DB.Exec("INSERT INTO "+schema+`.gl_postings (account_code, debit, credit, document_type, document_id, idempotency_key, department, cost_center)
			VALUES ($1, $2, 0, $3, $4, $5, $6, $7)`, account, rupees*100, doctype, p+id, p+key, department, costCenter); err != nil {
			t.Fatalf("post %s: %v", key, err)
		}
	}
	items := `[{"sku":"` + p + `PEN","qty":10,"rate":100}]`
	insert("CostCenter", "CC", "Active", map[string]interface{}{"code": p + "CC", "name": p + "IT cc"})
	insert("Department", "IT", "Active", map[string]interface{}{"code": p + "IT", "name": p + "IT dept", "cost_center": p + "CC"})
	insert("PurchaseRequisition", "PR", "Pending Approval", map[string]interface{}{"code": p + "PR", "po_kind": poKindCompanyUse, "department": p + "IT", "total_amount": 500})
	insert("PurchaseRequisition", "PRG", "Pending Approval", map[string]interface{}{"code": p + "PRG", "department": p + "IT", "total_amount": 900})
	insert("PurchaseOrder", "PO", "Approved", map[string]interface{}{"code": p + "PO", "po_kind": poKindCompanyUse, "department": p + "IT", "vendor": "V", "items": items})
	insert("PurchaseOrder", "POG", "Approved", map[string]interface{}{"code": p + "POG", "department": p + "IT", "vendor": "V", "items": items})
	insert("GRN", "GRN", "Submitted", map[string]interface{}{"code": p + "GRN", "po_kind": poKindCompanyUse, "department": p + "IT", "po_id": p + "PO",
		"received_items": `[{"sku":"` + p + `PEN","accepted_qty":4}]`})
	insert("GRN", "GRNG", "Submitted", map[string]interface{}{"code": p + "GRNG", "department": p + "IT", "po_id": p + "POG", "received_items": `[{"sku":"` + p + `PEN","accepted_qty":4}]`})
	insert("Asset", "AST", "Active", map[string]interface{}{"code": p + "AST", "category": "IT", "department": p + "IT", "custodian": "Asha", "cost": 3000, "useful_life_years": 3})
	insert("Budget", "BUD", "Approved", map[string]interface{}{"cost_center": p + "CC", "account_code": AccountConsumablesExpense, "planned_amount": 5000,
		"period_start": "2020-01-01", "period_end": "2099-12-31"})
	post("GRN", "GRN", AccountConsumablesExpense, "G1", p+"IT", p+"CC", 400)
	post("GRN", "GRNG", AccountConsumablesExpense, "G2", p+"IT", "", 777) // a trading receipt is not company spend
	post("Asset", "AST", assetAccFixed, "AST:CAPITALIZE", "", "", 3000)
	post("Asset", "AST", assetAccDepExpense, "AST:DEP", "", "", 50)

	run := func(id string) []map[string]interface{} {
		t.Helper()
		def, ok := GetReportDefinition(id)
		if !ok {
			t.Fatalf("%s is not registered", id)
		}
		rows, err := def.Run(tenantID, map[string]string{"department": p + "IT"})
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		for _, r := range rows {
			if r["department"] != p+"IT dept" {
				t.Errorf("%s: a row under %v, want only %s", id, r["department"], p+"IT dept")
			}
			for _, c := range def.Columns {
				if _, ok := r[c.Key]; !ok {
					t.Errorf("%s: column %s has no value", id, c.Key)
				}
			}
		}
		return rows
	}
	want := func(id string, rows []map[string]interface{}, n int, fields map[string]interface{}) {
		t.Helper()
		if len(rows) != n {
			t.Fatalf("%s: %d rows, want %d: %v", id, len(rows), n, rows)
		}
		for k, v := range fields {
			if fmt.Sprint(rows[0][k]) != fmt.Sprint(v) {
				t.Errorf("%s: %s = %v, want %v", id, k, rows[0][k], v)
			}
		}
	}
	want("requisitions", run("company-requisitions"), 1, map[string]interface{}{"count": 1, "amount": 500, "days": 0})
	want("register", run("company-po-register"), 1, map[string]interface{}{"po": p + "PO", "qty": 10, "amount": 1000})
	want("receipts", run("company-receipts"), 1, map[string]interface{}{"grn": p + "GRN", "qty": 4, "amount": 400})
	want("assets", run("company-assets"), 1, map[string]interface{}{"custodian": "Asha", "count": 1, "cost": 3000})
	want("depreciation", run("company-depreciation"), 1, map[string]interface{}{"assets": 1, "amount": 50})
	spend := run("company-spend")
	want("spend", spend, 2, map[string]interface{}{"account": assetAccFixed, "amount": 3000})
	if fmt.Sprint(spend[1]["amount"]) != "400" {
		t.Errorf("consumables spend = %v, want 400", spend[1]["amount"])
	}
	// 10 ordered less 4 received leaves 600, and the request waiting is 500 more.
	want("budget", run("company-budget"), 1, map[string]interface{}{"budget": 5000, "spent": 400, "on_order": 1100, "left": 3500, "used_pct": 30})

	// 646.7: the dashboard asks for one status and for this month.
	for _, c := range []struct {
		id, key, value string
		n              int
	}{
		{"company-requisitions", "status", "Pending Approval", 1},
		{"company-requisitions", "status", "Draft", 0},
		{"company-spend", "period", companyThisMonth, 2},
	} {
		def, _ := GetReportDefinition(c.id)
		if rows, err := def.Run(tenantID, map[string]string{"department": p + "IT", c.key: c.value}); err != nil || len(rows) != c.n {
			t.Errorf("%s with %s %s: %d rows, want %d, %v", c.id, c.key, c.value, len(rows), c.n, err)
		}
	}

	for _, id := range []string{"company-requisitions", "company-spend", "company-assets"} {
		def, _ := GetReportDefinition(id)
		if rows, err := def.DrillDown(tenantID, p+"IT dept", nil); err != nil || len(rows) == 0 {
			t.Errorf("%s: opening the department gave %d rows, %v", id, len(rows), err)
		}
	}
}
