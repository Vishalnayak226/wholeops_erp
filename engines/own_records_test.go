// Tests for 686.4 and 686.5: whoever sees only their own records of a type
// writes only their own, never decides them, and gets no report, dashboard or
// workflow that would show everyone's.

package engines

import (
	"fmt"
	"strings"
	"testing"

	"wholeops_erp/db"
)

// The scratch client's Accountant "own-acc" is employee OWN-ME, with a
// colleague OWN-OTHER and, on team scope, a report OWN-REPORT.
func TestOwnRecordsAreTheirsAndUndecided(t *testing.T) {
	tenant, schema := healTestTenant(t)
	healSeed(t, schema, "Employee", "OWN-ME", map[string]interface{}{"code": "OWN-ME", "name": "Me", "user_id": "own-acc", "location": "HO"})
	healSeed(t, schema, "Employee", "OWN-OTHER", map[string]interface{}{"code": "OWN-OTHER", "name": "Colleague", "location": "HO"})
	healSeed(t, schema, "Employee", "OWN-REPORT", map[string]interface{}{"code": "OWN-REPORT", "name": "Report", "manager": "OWN-ME", "location": "HO"})
	for _, doctype := range []string{"Leave", "ExpenseClaim"} { // a new client is not seeded with an HR Manager
		if _, err := db.DB.Exec(`INSERT INTO `+schema+`.role_permissions (role, doctype_name, allow_read, allow_create, allow_update, allow_delete)
			VALUES ('HR Manager', $1, TRUE, TRUE, TRUE, FALSE)`, doctype); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("import", func(t *testing.T) { ownRecordsImport(t, tenant, schema) })
	t.Run("reports", func(t *testing.T) { ownRecordsReports(t, tenant) })
	t.Run("decide", func(t *testing.T) { ownRecordsDecide(t, tenant) }) // last: it turns team scope on
}

func ownRecordsImport(t *testing.T, tenant, schema string) {
	const columns = "code,days,employee_id,leave_type,from_date,to_date,status\n"
	rows := 0
	run := func(role, user, row string) *ImportResult {
		t.Helper()
		rows++
		res, err := BulkImportCSV(tenant, "Leave", strings.NewReader(fmt.Sprintf("%sOWN-L%d,1,%s\n", columns, rows, row)), user, role, false)
		if err != nil {
			t.Fatalf("import %q as %s: %v", row, role, err)
		}
		return res
	}
	refused := func(what, row, why string) {
		t.Helper()
		res := run("Accountant", "own-acc", row)
		if res.SuccessRows != 0 || len(res.Errors) == 0 || !strings.Contains(res.Errors[0].Message, why) {
			t.Errorf("%s: %d saved, %+v", what, res.SuccessRows, res.Errors)
		}
	}
	refused("a colleague's leave", "OWN-OTHER,Casual,2031-03-03,2031-03-03,Applied", "only your own Leave")
	refused("their own leave as approved", "OWN-ME,Casual,2031-03-04,2031-03-04,Approved", "set by your manager or HR")
	if res := run("Accountant", "own-acc", ",Casual,2031-03-05,2031-03-05,Applied"); res.SuccessRows != 1 {
		t.Errorf("their own leave, name left out: %+v", res.Errors)
	}
	// HR decides everyone's, as before.
	if res := run("HR Manager", "own-hr", "OWN-OTHER,Casual,2031-03-06,2031-03-06,Approved"); res.SuccessRows != 1 {
		t.Errorf("HR importing decided leave: %+v", res.Errors)
	}
	var owners string
	if err := db.DB.QueryRow(`SELECT COALESCE(string_agg(data->>'employee_id' || ' ' || (data->>'status'), ', ' ORDER BY data->>'from_date'), '')
		FROM ` + schema + `.documents WHERE doctype = 'Leave'`).Scan(&owners); err != nil {
		t.Fatal(err)
	}
	if owners != "OWN-ME Applied, OWN-OTHER Approved" {
		t.Errorf("leave stored: %s", owners)
	}
}

func ownRecordsDecide(t *testing.T, tenant string) {
	decides := func(role, employee string) bool {
		t.Helper()
		session, err := ResolveSessionScope(tenant, "Leave", SessionScope{Role: role, UserID: "own-acc"})
		if err != nil {
			t.Fatal(err)
		}
		data := map[string]interface{}{"employee_id": employee}
		stored := employee
		return HoldToOwnRecord("Leave", session, &stored, data) == OwnRecordOK && !DecidesOwnRecord("Leave", session, data)
	}
	check := func(when, role string, want map[string]bool) {
		t.Helper()
		for employee, may := range want {
			if got := decides(role, employee); got != may {
				t.Errorf("%s, %s decides %s's leave: %v, want %v", when, role, employee, got, may)
			}
		}
	}
	nobody := map[string]bool{"OWN-ME": false, "OWN-REPORT": false, "OWN-OTHER": false}
	everyone := map[string]bool{"OWN-ME": true, "OWN-REPORT": true, "OWN-OTHER": true}
	reach := func(want string) {
		t.Helper()
		got := ""
		for _, role := range []string{RoleStoreManager, "Accountant", "HR Manager"} {
			got += OwnRecordsReach(tenant, role, "Leave") + "|"
		}
		if got != want {
			t.Errorf("how far a Store Manager, an Accountant and HR see into leave: %q, want %q", got, want)
		}
	}
	reach("|own||")
	check("team scope off", "Accountant", nobody)
	check("team scope off", RoleStoreManager, everyone)
	if err := SetSetting(tenant, SettingManagerTeamScope, "true", "test"); err != nil {
		t.Fatal(err)
	}
	check("team scope on", RoleStoreManager, map[string]bool{"OWN-ME": false, "OWN-REPORT": true, "OWN-OTHER": false})
	check("team scope on", "HR Manager", everyone)
	reach("team|team||")
}

func ownRecordsReports(t *testing.T, tenant string) {
	var leave, claims ReportDefinition
	for _, def := range ListReportDefinitions() {
		switch strings.Join(ReportReadTypes(def), ",") {
		case "Leave":
			leave = def
		case "ExpenseClaim":
			claims = def
		}
	}
	if leave.ID == "" && claims.ID == "" {
		t.Fatal("no report reads only leave or only claims")
	}
	for _, def := range []ReportDefinition{leave, claims} {
		if def.ID == "" {
			continue
		}
		for role, want := range map[string]bool{"Accountant": false, RoleCashier: false, "HR Manager": true} {
			if got := reportAccessOf(t, tenant, role).Allows(def); got != want {
				t.Errorf("%s runs %s: %v, want %v", role, def.ID, got, want)
			}
		}
	}

	q := DatasetQuery{Dataset: "expenses", Measures: []DatasetMeasure{{Agg: "count"}}}
	if _, err := RunDatasetQuery(tenant, DatasetViewer{Role: "Accountant", UserID: "own-acc"}, q); err == nil || !strings.Contains(err.Error(), "may not read") {
		t.Errorf("an accountant's dashboard of everyone's claims: %v", err)
	}
	if _, err := RunDatasetQuery(tenant, DatasetViewer{Role: "HR Manager", UserID: "own-hr"}, q); err != nil {
		t.Errorf("HR's dashboard of claims: %v", err)
	}

	flow := Workflow{Name: "Claims", Doctype: "ExpenseClaim", When: WhenReaches, Field: "status", Value: "Approved", Do: DoTask, Each: true, Role: "Accountant",
		Subject: "Claim {id}", Message: "{claimed_amount}", Status: "Active"}
	if _, err := SaveWorkflow(tenant, "own-acc", "Accountant", flow); err == nil || !strings.Contains(err.Error(), "may not see these records") {
		t.Errorf("an accountant's workflow on everyone's claims: %v", err)
	}
}
