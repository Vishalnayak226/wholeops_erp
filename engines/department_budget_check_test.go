package engines

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"wholeops_erp/db"
)

// TestDepartmentBudgetCheck is item 646.8: a company purchase over its
// department's budget is warned about and routed to the named approver, or
// refused where the setting says so; one within budget, a Goods PO and a typed
// stamp change nothing.
func TestDepartmentBudgetCheck(t *testing.T) {
	db.InitDB(testConnStr())
	const tenantID, p = "default", "TEST6468-"
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		t.Fatalf("schema: %v", err)
	}
	before := GetSettingString(tenantID, SettingDepartmentBudgetCheck)
	beforeRole := GetSettingString(tenantID, SettingOverBudgetApprover)
	set := func(key, value string) {
		t.Helper()
		if err := SetSetting(tenantID, key, value, "admin"); err != nil {
			t.Fatalf("set %s: %v", key, err)
		}
	}
	cleanup := func() { db.DB.Exec("DELETE FROM "+schema+".documents WHERE id LIKE $1", p+"%") }
	cleanup()
	defer func() {
		cleanup()
		set(SettingDepartmentBudgetCheck, before)
		set(SettingOverBudgetApprover, beforeRole)
	}()
	insert := func(doctype, id, status string, data map[string]interface{}) {
		t.Helper()
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec("INSERT INTO "+schema+".documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, $4, 'system')", p+id, doctype, raw, status); err != nil {
			t.Fatalf("insert %s: %v", id, err)
		}
	}
	insert("CostCenter", "CC", "Active", map[string]interface{}{"code": p + "CC", "name": "cc"})
	insert("Department", "IT", "Active", map[string]interface{}{"code": p + "IT", "name": p + "IT dept", "cost_center": p + "CC"})
	insert("Budget", "BUD", "Approved", map[string]interface{}{"cost_center": p + "CC", "account_code": AccountConsumablesExpense, "planned_amount": 1000,
		"period_start": "2020-01-01", "period_end": "2099-12-31"})
	insert("PurchaseRequisition", "WAIT", "Pending Approval", map[string]interface{}{"po_kind": poKindCompanyUse, "department": p + "IT", "total_amount": 600})
	set(SettingDepartmentBudgetCheck, budgetCheckWarn)
	set(SettingOverBudgetApprover, "")
	po := func(rate int) map[string]interface{} {
		return map[string]interface{}{"po_kind": poKindCompanyUse, "department": p + "IT",
			"items": []interface{}{map[string]interface{}{"sku": p + "PEN", "qty": 1, "rate": rate}}}
	}

	within := po(400)
	if err := checkDepartmentBudget(tenantID, "PurchaseOrder", p+"NEW", within); err != nil || within[budgetNoteField] != nil {
		t.Errorf("400 of the 400 left: note %v err %v, want neither", within[budgetNoteField], err)
	}
	over := po(401)
	if err := checkDepartmentBudget(tenantID, "PurchaseOrder", p+"NEW", over); err != nil {
		t.Fatalf("warn must not refuse: %v", err)
	}
	if n := strField(over, budgetNoteField); !strings.Contains(n, "used 600.00, left 400.00, this is 401.00") {
		t.Errorf("note = %q, want what is used and left", n)
	}
	if role, err := requiredApproverRoleFor(tenantID, "PurchaseOrder", over, 401); err != nil || role != RoleAdmin {
		t.Errorf("over budget goes to %q (%v), want %s", role, err, RoleAdmin)
	}
	set(SettingOverBudgetApprover, RoleStoreManager)
	if role, _ := requiredApproverRoleFor(tenantID, "PurchaseOrder", over, 401); role != RoleStoreManager {
		t.Errorf("over budget goes to %q, want the role in the setting", role)
	}

	// The same request does not count against itself.
	self := map[string]interface{}{"po_kind": poKindCompanyUse, "department": p + "IT", "total_amount": 600}
	if err := checkDepartmentBudget(tenantID, "PurchaseRequisition", p+"WAIT", self); err != nil || self[budgetNoteField] != nil {
		t.Errorf("a request counted against itself: %v %v", self[budgetNoteField], err)
	}

	goods := po(9000)
	goods["po_kind"] = "Goods"
	goods[budgetOverField] = "Yes"
	if err := checkDepartmentBudget(tenantID, "PurchaseOrder", p+"NEW", goods); err != nil || goods[budgetOverField] != nil {
		t.Errorf("a Goods PO was checked: %v %v", goods[budgetOverField], err)
	}

	set(SettingDepartmentBudgetCheck, budgetCheckBlock)
	var ve *ValidationError
	if err := checkDepartmentBudget(tenantID, "PurchaseOrder", p+"NEW", po(401)); !errors.As(err, &ve) || ve.Code != codeOverDepartmentBudget {
		t.Errorf("block: %v, want %s", err, codeOverDepartmentBudget)
	}
	set(SettingDepartmentBudgetCheck, budgetCheckOff)
	if off := po(401); checkDepartmentBudget(tenantID, "PurchaseOrder", p+"NEW", off) != nil || off[budgetNoteField] != nil {
		t.Error("switched off, it still checked")
	}

	// A save cannot set the stamp, or clear it on one already sent.
	set(SettingDepartmentBudgetCheck, budgetCheckBlock)
	typed := map[string]interface{}{"status": "Draft", budgetOverField: "Yes", budgetNoteField: "typed"}
	if err := keepBudgetStampHonest(tenantID, "PurchaseOrder", typed); err != nil || typed[budgetOverField] != nil || typed[budgetNoteField] != nil {
		t.Errorf("a typed stamp stayed on a draft: %v %v", typed, err)
	}
	sent := po(401)
	sent["status"], sent["id"], sent[budgetNoteField] = "Pending Approval", p+"NEW", ""
	if err := keepBudgetStampHonest(tenantID, "PurchaseOrder", sent); err != nil || sent[budgetOverField] != "Yes" {
		t.Errorf("a save cleared the stamp of one already sent: %v %v", sent[budgetOverField], err)
	}
}
