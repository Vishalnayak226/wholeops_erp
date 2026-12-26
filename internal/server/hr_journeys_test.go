package server

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"wholeops_erp/db"
	"wholeops_erp/engines"
)

// Stage 55.14: the approvals inbox follows the document API's rules - another
// employee's pending grievance does not reach a role without HR's self-scope
// exemption, and its content reaches only a role that may read it.
func TestPendingApprovalsAreScopedLikeTheDocumentAPI(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID := "default"
	schema, _ := db.GetTenantSchema(tenantID)
	cleanup := func() { db.DB.Exec("DELETE FROM " + schema + ".documents WHERE id LIKE 'T5514P-%'") }
	cleanup()
	defer cleanup()
	insert := func(id, doctype, status string, data map[string]interface{}) {
		b, _ := json.Marshal(data)
		if _, err := db.DB.Exec("INSERT INTO "+schema+".documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, $4, 'system')", id, doctype, string(b), status); err != nil {
			t.Fatalf("insert %s: %v", id, err)
		}
	}
	insert("T5514P-EMP-A", "Employee", "Active", map[string]interface{}{"code": "T5514P-EMP-A", "name": "A", "user_id": "t5514p-a", "status": "Active"})
	insert("T5514P-EMP-B", "Employee", "Active", map[string]interface{}{"code": "T5514P-EMP-B", "name": "B", "user_id": "t5514p-b", "status": "Active"})
	insert("T5514P-GRV-A", "Grievance", "Pending Approval", map[string]interface{}{"employee_id": "T5514P-EMP-A", "category": "Other", "description": "secret A", "status": "Pending Approval"})

	pending := func() []map[string]interface{} {
		return []map[string]interface{}{{"id": "T5514P-GRV-A", "doctype": "Grievance", "employee_id": "T5514P-EMP-A", "category": "Other", "description": "secret A"}}
	}
	visible := func(role, user string) []map[string]interface{} {
		r := httptest.NewRequest("GET", "/api/v1/approval/pending", nil)
		r.Header.Set("Resolved-Tenant-ID", tenantID)
		r.Header.Set("Resolved-Role", role)
		r.Header.Set("Resolved-User-ID", user)
		r.Header.Set("Resolved-Location", "HO")
		out, err := scopePendingApprovals(r, pending())
		if err != nil {
			t.Fatalf("%s/%s: %v", role, user, err)
		}
		return out
	}
	if got := visible(engines.RoleCashier, "t5514p-b"); len(got) != 0 {
		t.Fatalf("another employee saw the grievance: %v", got)
	}
	if got := visible(engines.RoleCashier, "t5514p-nobody"); len(got) != 0 {
		t.Fatalf("an unlinked login saw the grievance: %v", got)
	}
	// 73.D.2 (user decision 2026-10-22): an employee reads their own back.
	own := visible("Employee Self-Service", "t5514p-a")
	if len(own) != 1 || own[0]["description"] != "secret A" {
		t.Fatalf("own grievance should show, with its content: %v", own)
	}
	manager := visible(engines.RoleStoreManager, "manager1")
	if len(manager) != 1 || manager[0]["description"] != nil {
		t.Fatalf("store manager sees the case, not its content: %v", manager)
	}
	admin := visible(engines.RoleSuperAdmin, "admin")
	if len(admin) != 1 || admin[0]["description"] != "secret A" {
		t.Fatalf("super admin reads the case: %v", admin)
	}
}

// 664.1: a pending record shows to who reads its type, who sent it and who
// decides it. Area Manager decides a bill cancel with no Read on it, so the
// Read right alone would hide that step; a role that is none of the three
// sees nothing, not even the amount.
func TestPendingApprovalsShowOnlyWhatARoleReadsSentOrDecides(t *testing.T) {
	db.InitDB(testConnStr())
	schema, _ := db.GetTenantSchema("default")
	const id = "T664-CANCEL"
	cleanup := func() { db.DB.Exec("DELETE FROM "+schema+".documents WHERE id = $1", id) }
	cleanup()
	defer cleanup()
	var sender, decider string
	if err := db.DB.QueryRow("SELECT id FROM " + schema + ".users ORDER BY id LIMIT 1").Scan(&sender); err != nil {
		t.Fatal(err)
	}
	if err := db.DB.QueryRow("SELECT required_role FROM " + schema + ".approval_rules WHERE doctype = 'POSBillCancel' LIMIT 1").Scan(&decider); err != nil {
		t.Fatal(err)
	}
	if ok, err := checkPermission("default", decider, "POSBillCancel", "read"); err != nil || ok || engines.HasFullAccess(decider) {
		t.Fatalf("%s must decide a bill cancel without reading one, or this proves nothing (read %v, %v)", decider, ok, err)
	}
	if _, err := db.DB.Exec("INSERT INTO "+schema+".documents (id, doctype, data, status, created_by) VALUES ($1, 'POSBillCancel', '{\"total_amount\": 4321}', 'Pending Approval', $2)", id, sender); err != nil {
		t.Fatal(err)
	}
	sees := func(role, user string) bool {
		r := httptest.NewRequest("GET", "/api/v1/approval/pending", nil)
		r.Header.Set("Resolved-Tenant-ID", "default")
		r.Header.Set("Resolved-Role", role)
		r.Header.Set("Resolved-User-ID", user)
		w := httptest.NewRecorder()
		handleListPendingApprovals(w, r)
		if w.Code != 200 {
			t.Fatalf("%s: %d %s", role, w.Code, w.Body.String())
		}
		return strings.Contains(w.Body.String(), id)
	}
	for _, c := range []struct {
		name, role, user string
		want             bool
	}{
		{"no read right, not sent, not their step", "T664 Nobody", "t664-other", false},
		{"who sent it", "T664 Nobody", sender, true},
		{"who decides it", decider, "t664-other", true},
		{"full access", engines.RoleSuperAdmin, "t664-other", true},
	} {
		if got := sees(c.role, c.user); got != c.want {
			t.Errorf("%s (%s): listed %v, want %v", c.name, c.role, got, c.want)
		}
	}
}
