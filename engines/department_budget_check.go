// engines: checks a department's budget when its requisition or Company use PO
// is sent for approval, and sends one over budget to a named approver.

package engines

import (
	"fmt"
	"strings"
	"wholeops_erp/db"
)

// Item 646.8 (ask 646). The document carries the answer: budget_over routes it
// (requiredApproverRoleFor) and budget_note tells the approver what is used and
// left. Both are worked out here and never typed: a Draft holds neither, and an
// edit to one already sent works them out again. A department with no budget
// for the account is not checked. An approved one that is edited is only ever
// warned about: blocking it would strand an order the vendor already has.

const (
	SettingDepartmentBudgetCheck = "procurement.department_budget_check"
	SettingOverBudgetApprover    = "procurement.over_budget_approver"
	budgetCheckOff               = "off"
	budgetCheckWarn              = "warn"
	budgetCheckBlock             = "block"

	codeOverDepartmentBudget = "PURCHA-6181"
	budgetOverField          = "budget_over"
	budgetNoteField          = "budget_note"
)

func init() {
	RegisterSetting(SettingDefinition{Key: SettingDepartmentBudgetCheck, Module: "Procurement", Label: "Over a department's budget",
		Type: SettingTypeSelect, Default: budgetCheckWarn,
		Options:     []SettingOption{{Value: budgetCheckOff, Label: "Not checked"}, {Value: budgetCheckWarn, Label: "Warn and send to the approver below"}, {Value: budgetCheckBlock, Label: "Refuse"}},
		Description: "Requisitions and POs for company use, checked when sent for approval."})
	RegisterSetting(SettingDefinition{Key: SettingOverBudgetApprover, Module: "Procurement", Label: "Approver over a department's budget",
		Type: SettingTypeString, Default: "", Description: "The role that approves one over budget. Blank: Admin."})
	settingChangeHooks[SettingOverBudgetApprover] = func(tenantID, from, to, by string) error {
		if to = strings.TrimSpace(to); to == "" || roleKnownIn(TenantRoleNames(tenantID), to) {
			return nil
		}
		return &ValidationError{Code: approvalEscalateRoleCode, Message: fmt.Sprintf("%q is not a role here. Use a role from Settings > Roles.", to)}
	}
	for _, doctype := range []string{"PurchaseOrder", "PurchaseRequisition"} {
		doctype := doctype
		RegisterApprovalSubmitCheck(doctype, func(tenantID, docID string, data map[string]interface{}) error {
			return checkDepartmentBudget(tenantID, doctype, docID, data)
		})
	}
	RegisterApprovalSubmitLock("PurchaseRequisition", func(tenantID, docID string, data map[string]interface{}) string {
		return departmentBudgetLock(data)
	})
}

// departmentBudgetLock makes company purchases go for approval one at a time,
// so two sent together each see what the other asks for.
func departmentBudgetLock(data map[string]interface{}) string {
	if POIsCompanyUse(data) {
		return "department-budget"
	}
	return ""
}

func checkDepartmentBudget(tenantID, doctype, docID string, data map[string]interface{}) error {
	if err := stampDepartmentBudget(tenantID, doctype, docID, data); err != nil {
		return err
	}
	if note := strField(data, budgetNoteField); note != "" && GetSettingString(tenantID, SettingDepartmentBudgetCheck) == budgetCheckBlock {
		return &ValidationError{Code: codeOverDepartmentBudget, Message: note}
	}
	return nil
}

// stampDepartmentBudget writes or clears the two budget fields.
func stampDepartmentBudget(tenantID, doctype, docID string, data map[string]interface{}) error {
	delete(data, budgetOverField)
	delete(data, budgetNoteField)
	if !POIsCompanyUse(data) || strField(data, "department") == "" || GetSettingString(tenantID, SettingDepartmentBudgetCheck) == budgetCheckOff {
		return nil
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	depts, err := loadDepartments(schema)
	if err != nil {
		return err
	}
	department := strField(data, "department")
	cc := depts.costCenter(department)
	if cc == "" {
		return nil
	}
	budgets, err := departmentBudgets(tenantID, "", docID)
	if err != nil || len(budgets) == 0 {
		return err
	}
	asks, err := companyDocAmounts(&companyLineAccounts{tenantID: tenantID, seen: map[string]string{}}, doctype, docID, data, true)
	if err != nil {
		return err
	}
	var over []string
	for _, b := range budgets {
		ask := round2(asks[b.Account])
		if b.CostCenter != cc || ask <= 0 || ask <= b.left() {
			continue
		}
		over = append(over, fmt.Sprintf("%s: budget %s, used %s, left %s, this is %s", firstNonEmpty(b.AccountName, b.Account),
			money(b.Planned), money(round2(b.Spent+b.OnOrder)), money(b.left()), money(ask)))
	}
	if len(over) > 0 {
		data[budgetOverField] = "Yes"
		data[budgetNoteField] = depts.name(department) + " is over budget. " + strings.Join(over, "; ")
	}
	return nil
}

// keepBudgetStampHonest is the save's side: whatever budget fields a save sends
// are dropped, and a document already sent for approval gets them worked out.
func keepBudgetStampHonest(tenantID, doctype string, doc map[string]interface{}) error {
	if doctype != "PurchaseOrder" && doctype != "PurchaseRequisition" {
		return nil
	}
	switch strField(doc, "status") {
	case "Pending Approval", "Approved":
		return stampDepartmentBudget(tenantID, doctype, firstNonEmpty(strField(doc, "id"), strField(doc, "po_number"), strField(doc, "code")), doc)
	}
	delete(doc, budgetOverField)
	delete(doc, budgetNoteField)
	return nil
}

// overBudgetApprover is who decides a document over its department's budget, or
// "" when it is within it.
func overBudgetApprover(tenantID string, data map[string]interface{}) string {
	if strField(data, budgetOverField) != "Yes" || !POIsCompanyUse(data) {
		return ""
	}
	return firstNonEmpty(strings.TrimSpace(GetSettingString(tenantID, SettingOverBudgetApprover)), RoleAdmin)
}

// SubmittedBudgetNote is what a person who has just sent a document for
// approval is told, or "".
func SubmittedBudgetNote(tenantID, doctype, docID string) string {
	if doctype != "PurchaseOrder" && doctype != "PurchaseRequisition" {
		return ""
	}
	data, _, err := fetchDocData(tenantID, doctype, docID)
	if err != nil {
		return ""
	}
	return strField(data, budgetNoteField)
}
