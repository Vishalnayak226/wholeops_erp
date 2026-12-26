// 669.3: with Expenses on and HR off (minn), the Employee list opens through
// Expenses so a claim has someone to be filed for. Only the module door moves:
// a role without the Employee right is still refused on the list, one record
// and search (a list's export is the same call); a finance role gains nothing,
// since Employee stays in the HR group that role templates, the role page's
// "whole module" tick and the Finance menu read; the salary account and cost
// rate stay hidden outside payroll; and HR's own lists stay closed.

package server

import (
	"net/http"
	"strings"
	"testing"

	"wholeops_erp/db"
	"wholeops_erp/engines"
)

func TestEmployeeThroughExpensesKeepsRoleRights(t *testing.T) {
	db.InitDB(testConnStr())
	t.Setenv("AUTH_STATE_CACHE_SECONDS", "0")
	mux := contractMux()

	for _, m := range []string{"hr", "expenses"} {
		was, err := engines.IsModuleEnabled("default", m)
		if err != nil {
			t.Fatal(err)
		}
		m := m
		t.Cleanup(func() { _ = engines.SetModuleEntitlement("default", m, was, "T6693-cleanup") })
	}
	if err := engines.SetModuleEntitlement("default", "hr", false, "T6693"); err != nil {
		t.Fatal(err)
	}
	if err := engines.SetModuleEntitlement("default", "expenses", true, "T6693"); err != nil {
		t.Fatal(err)
	}

	suffix := contractUniqueID()
	empID := "AUTHZ-EMP-6693-" + suffix
	if _, err := db.DB.Exec(`INSERT INTO tenant_default.documents (id, doctype, data, status, created_by)
		VALUES ($1, 'Employee', $2, 'Active', 'system')`, empID,
		`{"code":"`+empID+`","name":"Claim Staff `+suffix+`","location":"HO","bank_account_no":"000111222333","bank_ifsc":"TEST0006693","cost_rate":450}`); err != nil {
		t.Fatalf("seed employee: %v", err)
	}
	t.Cleanup(func() { db.DB.Exec(`DELETE FROM tenant_default.documents WHERE id = $1`, empID) })

	token := func(role string) string {
		userID, cleanup := seedContractUser(t, role, "HO")
		t.Cleanup(cleanup)
		return engines.SignToken(userID, userID, role, "default", "HO", 1)
	}
	paths := []string{"/api/v1/doc/Employee", "/api/v1/doc/Employee/" + empID, "/api/v1/doc/Employee?q=" + suffix + "&limit=20"}

	// The module door is open: a role holding the right reads the list.
	manager := token(engines.RoleStoreManager)
	if ok, _ := engines.RoleMayOnDoctype("default", engines.RoleStoreManager, "Employee", "read"); !ok {
		t.Skip("Store Manager holds no Employee read on this database")
	}
	for _, p := range paths[:2] {
		rec := contractRequest(mux, http.MethodGet, p, manager)
		if rec.Code != http.StatusOK {
			t.Fatalf("Store Manager GET %s with Expenses on and HR off = %d %s", p, rec.Code, rec.Body.String())
		}
		// 3. The payroll fields stay hidden from a role outside payroll.
		for _, f := range []string{"bank_account_no", "bank_ifsc", "cost_rate", "000111222333", "TEST0006693"} {
			if strings.Contains(rec.Body.String(), f) {
				t.Errorf("Store Manager GET %s showed %s", p, f)
			}
		}
	}

	// 1 and 2. A role without the Employee right, a finance one included, is still refused.
	for _, role := range []string{engines.RoleCashier, "Accountant"} {
		if ok, _ := engines.RoleMayOnDoctype("default", role, "Employee", "read"); ok {
			t.Fatalf("%s holds Employee read on this database; the test needs a role without it", role)
		}
		tok := token(role)
		for _, p := range paths {
			if rec := contractRequest(mux, http.MethodGet, p, tok); rec.Code == http.StatusOK || strings.Contains(rec.Body.String(), empID) {
				t.Errorf("%s GET %s with Expenses on and HR off = %d: the staff record opened", role, p, rec.Code)
			}
		}
	}

	// 2. Employee stays in the HR group, so nothing filed by group hands it to Finance.
	types, err := engines.GetDocTypes("default")
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range types {
		if d["name"] == "Employee" && (d["module"] != "HR" || d["module_key"] != "expenses") {
			t.Errorf("Employee is listed as %v under %v, want expenses under HR", d["module_key"], d["module"])
		}
	}
	for _, tpl := range engines.RoleTemplates() {
		grants, err := engines.TemplateGrants("default", tpl)
		if err != nil {
			t.Fatal(err)
		}
		if _, gains := grants["Employee"]; gains && tpl.Modules["HR"] == engines.AccessNone && tpl.Doctypes["Employee"] == engines.AccessNone {
			t.Errorf("role template %s gains Employee without an HR grant", tpl.Name)
		}
	}

	// HR's own lists stay closed with HR off, even for an administrator.
	if rec := contractRequest(mux, http.MethodGet, "/api/v1/doc/Leave", token(engines.RoleSuperAdmin)); rec.Code == http.StatusOK {
		t.Error("the Leave list opened with HR off")
	}
}
