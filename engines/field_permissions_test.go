package engines

import (
	"fmt"
	"testing"
	"wholeops_erp/db"
)

// Item 678.3: one FieldFilter serves a whole list. It must hide from every row
// what FilterFieldsForRole hides from one record: the built-in sensitive fields,
// the client's own rules, and a grievance's content from all but its subject.
func TestOneFieldFilterServesAWholeList(t *testing.T) {
	db.InitDB(testConnStr())
	const tenantID, role = "default", RoleCashier
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		t.Fatal(err)
	}
	cleanup := func() {
		_, _ = db.DB.Exec("DELETE FROM " + schema + ".field_permissions WHERE doctype_name = 'Payslip' AND fieldname = 'test678_note'")
	}
	cleanup()
	defer cleanup()
	if _, err := db.DB.Exec("INSERT INTO "+schema+".field_permissions (role, doctype_name, fieldname, allow_read, allow_write) VALUES ($1, 'Payslip', 'test678_note', FALSE, FALSE)", role); err != nil {
		t.Fatal(err)
	}

	filter, err := NewFieldFilter(tenantID, role, "Payslip", nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 3; i++ {
		row := func() map[string]interface{} {
			return map[string]interface{}{"code": fmt.Sprintf("PS-678-%d", i), "status": "Draft", "net_pay": 42000 + i, "test678_note": "private"}
		}
		one, err := FilterFieldsForRole(tenantID, role, "Payslip", row())
		if err != nil {
			t.Fatal(err)
		}
		got := filter.Apply(row())
		if fmt.Sprint(got) != fmt.Sprint(one) {
			t.Errorf("row %d of the list reads %v, the record alone reads %v", i, got, one)
		}
		if got["net_pay"] != nil || got["test678_note"] != nil {
			t.Errorf("row %d shows a hidden field: %v", i, got)
		}
		if got["code"] == nil || got["status"] == nil {
			t.Errorf("row %d lost a field anyone may read: %v", i, got)
		}
	}

	own := []ScopeConstraint{{Dimension: ScopeSelf, Fields: []string{"employee_id"}, Value: "EMP-ME"}}
	if filter, err = NewFieldFilter(tenantID, role, "Grievance", own); err != nil {
		t.Fatal(err)
	}
	for _, employee := range []string{"EMP-OTHER", "EMP-ME", "EMP-OTHER"} { // another's row on both sides: nothing carries over
		got := filter.Apply(map[string]interface{}{"employee_id": employee, "category": "Other", "description": "what happened", "resolution_notes": "settled"})
		if mine := employee == "EMP-ME"; (got["description"] != nil) != mine || (got["resolution_notes"] != nil) != mine {
			t.Errorf("a grievance of %s read by EMP-ME gives %v", employee, got)
		}
	}
}
