package engines

import (
	"fmt"
	"testing"

	"wholeops_erp/db"
)

// 686.2: a client made before the change has staff roles with no Leave and no
// Expense Claim, so My Requests hides both buttons. The heal lists each such
// role, gives what the Cashier has through ChangeRoleGrants (one evidence row
// a role) and is Done after. A right the client set itself, even to nothing,
// and a role that is the client's own are left alone.
func TestDataHealStaffAskForLeaveAndClaims(t *testing.T) {
	tenant, schema := healTestTenant(t)
	exec := func(q string, args ...interface{}) {
		t.Helper()
		if _, err := db.DB.Exec(fmt.Sprintf(q, schema), args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	rights := func(role, doctype string) string {
		t.Helper()
		var r string
		if err := db.DB.QueryRow(fmt.Sprintf(`SELECT COALESCE(MAX(allow_read::int::text || allow_create::int::text || allow_update::int::text || allow_delete::int::text), 'none')
			FROM %s.role_permissions WHERE role = $1 AND doctype_name = $2`, schema), role, doctype).Scan(&r); err != nil {
			t.Fatalf("rights: %v", err)
		}
		return r
	}
	state := func() HealState {
		t.Helper()
		list, err := ListHeals(tenant)
		if err != nil {
			t.Fatal(err)
		}
		for _, h := range list {
			if h.ID == healStaffRequests {
				return h
			}
		}
		t.Fatal("the heal is not listed")
		return HealState{}
	}

	// A new client has nothing to heal: its roles come with both rights.
	if gaps, err := staffRequestGaps(db.DB, schema); err != nil || len(gaps) != 0 {
		t.Fatalf("a new client's roles: %+v %v", gaps, err)
	}

	// As shipped before 686.1.
	exec(`DELETE FROM %s.role_permissions WHERE role = 'Accountant' AND doctype_name IN ('Leave', 'ExpenseClaim')`)
	for _, role := range []string{"Picker", "Merchandiser", "Buyer", "Store Keeper", "Auditor", "Privacy Approver", "Supplier", "Setup Operator"} {
		exec(`INSERT INTO %s.role_permissions (role, doctype_name, allow_read, allow_create, allow_update, allow_delete)
			VALUES ($1, 'Item', TRUE, FALSE, FALSE, FALSE) ON CONFLICT (role, doctype_name) DO NOTHING`, role)
	}
	// The client unticked a Merchandiser's leave: only the claim is missing.
	exec(`INSERT INTO %s.role_permissions (role, doctype_name, allow_read, allow_create, allow_update, allow_delete) VALUES ('Merchandiser', 'Leave', FALSE, FALSE, FALSE, FALSE)`)

	if st := state(); st.Status != HealStatusWaiting || st.Count != 3 || st.Item != "686.2" {
		t.Fatalf("waiting on three roles: %+v", st)
	}
	_, recs, err := HealRecords(tenant, healStaffRequests)
	if err != nil || len(recs) != 3 {
		t.Fatalf("records: %+v %v", recs, err)
	}
	for i, want := range []string{"Accountant · Leave, Expense Claim", "Merchandiser · Expense Claim", "Picker · Leave, Expense Claim"} {
		if recs[i].Label != want || recs[i].Current != "None" || recs[i].Proposed != "See and add" {
			t.Errorf("record %d: %+v, want %s", i, recs[i], want)
		}
	}

	res, err := RunHeal(tenant, healStaffRequests, "tester", nil)
	if err != nil || res.Fixed != 3 {
		t.Fatalf("run: %+v %v", res, err)
	}
	for _, want := range [][3]string{
		{"Accountant", "Leave", "1100"}, {"Accountant", "ExpenseClaim", "1110"},
		{"Picker", "Leave", "1100"}, {"Picker", "ExpenseClaim", "1110"},
		{"Merchandiser", "Leave", "0000"}, {"Merchandiser", "ExpenseClaim", "1110"},
		{"Buyer", "Leave", "none"}, {"Store Keeper", "Leave", "none"}, {"Auditor", "Leave", "none"},
		{"Privacy Approver", "Leave", "none"}, {"Supplier", "ExpenseClaim", "none"}, {"Setup Operator", "Leave", "none"},
	} {
		if got := rights(want[0], want[1]); got != want[2] {
			t.Errorf("%s on %s after the heal: %s, want %s", want[0], want[1], got, want[2])
		}
	}
	var evidence int
	_ = db.DB.QueryRow(fmt.Sprintf(`SELECT COUNT(*) FROM %s.role_grant_changes WHERE changed_by = 'data_healer'`, schema)).Scan(&evidence)
	if evidence != 3 {
		t.Errorf("one evidence row a role: %d, want 3", evidence)
	}
	if st := state(); st.Status != HealStatusDone {
		t.Errorf("the heal is Done after its run: %+v", st)
	}
}

// 686.1: every role we ship for staff may ask for leave and claim an expense;
// the roles that are not staff on the floor or in the office may not.
func TestEveryStaffTemplateAsksForLeaveAndClaims(t *testing.T) {
	db.InitDB(testConnStr())
	notStaff := map[string]bool{"Auditor": true, "Privacy Approver": true, "Supplier": true, "Setup Operator": true}
	for _, template := range RoleTemplates() {
		if HasFullAccess(template.Name) {
			continue
		}
		grants, err := TemplateGrants("default", template)
		if err != nil {
			t.Fatal(err)
		}
		for _, doctype := range []string{"Leave", "ExpenseClaim"} {
			if _, create, _, _ := grants[doctype].Permissions(); create == notStaff[template.Name] {
				t.Errorf("%s may add %s: %v", template.Name, doctype, create)
			}
		}
	}
}
