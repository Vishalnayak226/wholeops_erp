package engines

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"wholeops_erp/db"
)

// TestDepartmentRequisitions is items 646.1 and 646.2 on a scratch client:
// department staff see and file only their own department's requisitions (and
// a department they head), buying and admin see every department's, a blank
// department starts as the requester's own, and a Company use requisition
// waits for its department's head - who decides it, while a colleague in the
// same role cannot. A department with no head keeps its rules; a rule that
// names the head of a department with none goes to Admin.
func TestDepartmentRequisitions(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID, schema := uniqueLifecycleTenant(t)
	t.Cleanup(func() { dropLifecycleTenant(tenantID, schema) })
	if _, err := ProvisionTenantSchema(tenantID, schema, "0.1.0-test"); err != nil {
		t.Fatalf("ProvisionTenantSchema: %v", err)
	}
	exec := func(q string, args ...interface{}) {
		t.Helper()
		if _, err := db.DB.Exec(fmt.Sprintf(q, schema), args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	const keeper, buyer = "Store Keeper", "Buyer"
	exec(`INSERT INTO %s.role_permissions (role, doctype_name, allow_read, allow_create, allow_update, allow_delete)
		VALUES ($1, 'PurchaseRequisition', TRUE, TRUE, TRUE, FALSE), ($2, 'PurchaseRequisition', TRUE, TRUE, TRUE, FALSE),
		       ($2, 'PurchaseOrder', TRUE, TRUE, TRUE, FALSE)
		ON CONFLICT (role, doctype_name) DO UPDATE SET allow_read = EXCLUDED.allow_read`, keeper, buyer)
	dept := func(id, name, head string) {
		raw, _ := json.Marshal(map[string]interface{}{"code": id, "name": name, "status": "Active", "head_user": head})
		exec(`INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1, 'Department', $2, 'Active', 'system')`, id, raw)
	}
	dept("T646-STORES", "Stores 646", "t646_head") // headed by username
	dept("T646-ACCTS", "Accounts 646", "")
	user := func(id, role, department string) {
		exec(`INSERT INTO %s.users (id, username, password_hash, role, status, location_code, department)
			VALUES ($1, $1, 'x', $2, 'Active', 'HO', NULLIF($3, ''))`, id, role, department)
	}
	user("t646_staff", keeper, "T646-STORES")
	user("t646_head", keeper, "T646-ACCTS") // heads Stores, belongs to Accounts
	user("t646_other", keeper, "T646-ACCTS")
	user("t646_buyer", buyer, "T646-ACCTS")
	exec(`DELETE FROM %s.approval_rules WHERE doctype = 'PurchaseRequisition'`)
	exec(`INSERT INTO %s.approval_rules (doctype, min_amount, required_role) VALUES ('PurchaseRequisition', 0, 'Store Manager')`)

	req := func(id, department, kind, createdBy string) {
		data := map[string]interface{}{"code": id, "description": "Laptop", "quantity": 1, "total_amount": 60000, "department": department, "status": "Draft"}
		if kind != "" {
			data["po_kind"] = kind
		}
		raw, _ := json.Marshal(data)
		exec(`INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1, 'PurchaseRequisition', $2, 'Draft', $3)`, id, raw, createdBy)
	}
	req("T646-PR-S", "T646-STORES", poKindCompanyUse, "t646_staff")
	req("T646-PR-A", "T646-ACCTS", poKindCompanyUse, "t646_other")
	req("T646-PR-G", "T646-STORES", "", "t646_staff")
	req("T646-PR-OWN", "T646-STORES", poKindCompanyUse, "t646_head")

	session := func(userID, role string) SessionScope {
		t.Helper()
		s, err := ResolveSessionScope(tenantID, "PurchaseRequisition", SessionScope{Role: role, UserID: userID, LocationCode: "HO"})
		if err != nil {
			t.Fatalf("ResolveSessionScope %s: %v", userID, err)
		}
		return s
	}
	// listed runs the requisition list's WHERE clause, as the document list does.
	listed := func(s SessionScope) map[string]bool {
		t.Helper()
		where, args := "doctype = 'PurchaseRequisition' AND id LIKE 'T646-%'", []interface{}{}
		constraints, _ := ScopeConstraints("PurchaseRequisition", s)
		for _, c := range constraints {
			cond, a := c.ListCondition(len(args) + 1)
			where += " AND " + cond
			args = append(args, a...)
		}
		rows, err := db.DB.Query(fmt.Sprintf(`SELECT id FROM %s.documents WHERE %s`, schema, where), args...)
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		defer rows.Close()
		out := map[string]bool{}
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				t.Fatal(err)
			}
			out[id] = true
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return out
	}

	t.Run("each person sees their own department's requisitions", func(t *testing.T) {
		if got := listed(session("t646_staff", keeper)); len(got) != 3 || got["T646-PR-A"] {
			t.Errorf("Stores staff list %v, want the three Stores requests and not Accounts'", got)
		}
		if got := listed(session("t646_head", keeper)); len(got) != 4 {
			t.Errorf("the Stores head (in Accounts) lists %v, want Stores' and Accounts' - all four", got)
		}
		if got := listed(session("t646_other", keeper)); len(got) != 1 || !got["T646-PR-A"] {
			t.Errorf("Accounts staff list %v, want only Accounts' request", got)
		}
		for _, s := range []SessionScope{session("t646_buyer", buyer), session("admin", RoleSuperAdmin)} {
			if c, _ := ScopeConstraints("PurchaseRequisition", s); len(c) != 0 {
				t.Errorf("%s is limited by %v; buying and admin see every department's", s.Role, c)
			}
		}
		if dim := DocumentMatchesScope(mustConstraints(session("t646_staff", keeper)), map[string]interface{}{"department": "T646-ACCTS"}); dim != ScopeDepartment {
			t.Errorf("opening another department's request: refused on %q, want department", dim)
		}
	})

	t.Run("a requisition is filed under the requester's department", func(t *testing.T) {
		p := map[string]interface{}{}
		if err := PrepareRequisitionDepartment(tenantID, session("t646_staff", keeper), p); err != nil || p["department"] != "T646-STORES" {
			t.Errorf("blank department: %v, err %v; want the requester's own T646-STORES", p["department"], err)
		}
		p = map[string]interface{}{"department": "Stores 646"}
		if err := PrepareRequisitionDepartment(tenantID, session("t646_staff", keeper), p); err != nil || p["department"] != "T646-STORES" {
			t.Errorf("department by name: %v, err %v; want its id", p["department"], err)
		}
		err := PrepareRequisitionDepartment(tenantID, session("t646_staff", keeper), map[string]interface{}{"department": "T646-ACCTS"})
		var verr *ValidationError
		if !errors.As(err, &verr) || verr.Code != codeRequisitionDepartment {
			t.Errorf("Stores staff filing for Accounts: %v, want %s", err, codeRequisitionDepartment)
		}
		if err := PrepareRequisitionDepartment(tenantID, session("t646_head", keeper), map[string]interface{}{"department": "T646-STORES"}); err != nil {
			t.Errorf("the head filing for the department they head: %v", err)
		}
		if err := PrepareRequisitionDepartment(tenantID, session("t646_buyer", buyer), map[string]interface{}{"department": "T646-STORES"}); err != nil {
			t.Errorf("a buyer filing for any department: %v", err)
		}
		fields := []FieldMeta{{Fieldname: "department"}}
		OfferFieldDefaults(tenantID, "t646_staff", "PurchaseRequisition", fields)
		if fields[0].Default != "T646-STORES" {
			t.Errorf("new requisition form starts with %q, want T646-STORES", fields[0].Default)
		}
	})

	t.Run("a Company use requisition waits for its department head", func(t *testing.T) {
		cases := []struct {
			name string
			data map[string]interface{}
			rule string
			want string
		}{
			{"Company use, department with a head", map[string]interface{}{"department": "T646-STORES", "po_kind": poKindCompanyUse}, "Store Manager", DepartmentHeadApprover},
			{"Goods request keeps its rule", map[string]interface{}{"department": "T646-STORES"}, "Store Manager", "Store Manager"},
			{"Company use, department with no head keeps its rule", map[string]interface{}{"department": "T646-ACCTS", "po_kind": poKindCompanyUse}, "Store Manager", "Store Manager"},
			{"a rule naming the head of a department with none", map[string]interface{}{"department": "T646-ACCTS"}, DepartmentHeadApprover, RoleAdmin},
			{"a rule naming the head", map[string]interface{}{"department": "T646-STORES"}, DepartmentHeadApprover, DepartmentHeadApprover},
		}
		for _, c := range cases {
			if got := departmentApprover(tenantID, "PurchaseRequisition", c.data, c.rule); got != c.want {
				t.Errorf("%s: approver %q, want %q", c.name, got, c.want)
			}
		}
		if got, err := requiredApproverRoleFor(tenantID, "PurchaseRequisition", map[string]interface{}{"department": "T646-STORES", "po_kind": poKindCompanyUse}, 60000); err != nil || got != DepartmentHeadApprover {
			t.Errorf("requiredApproverRoleFor: %q, %v; want %q", got, err, DepartmentHeadApprover)
		}
	})

	t.Run("the head decides it, a colleague in the same role does not", func(t *testing.T) {
		if err := SubmitForApproval(tenantID, "PurchaseRequisition", "T646-PR-S", "t646_staff", keeper); err != nil {
			t.Fatalf("submit: %v", err)
		}
		inbox, err := ListTaskInbox(tenantID, TaskInboxScope{UserID: "t646_head", Username: "t646_head", Role: keeper, Location: "HO"})
		if err != nil {
			t.Fatalf("inbox: %v", err)
		}
		found := false
		for _, it := range inbox.Items {
			if it.DocID == "T646-PR-S" {
				found = true
			}
		}
		if !found {
			t.Errorf("the head's My work does not list the request waiting for them")
		}
		err = DecideApproval(tenantID, "PurchaseRequisition", "T646-PR-S", "t646_other", keeper, "HO", "Approved", "")
		if !errors.Is(err, ErrApprovalRoleMismatch) {
			t.Errorf("a colleague in the head's role decided it: %v, want a role mismatch", err)
		}
		if err := DecideApproval(tenantID, "PurchaseRequisition", "T646-PR-S", "t646_head", keeper, "HO", "Approved", ""); err != nil {
			t.Fatalf("the head's decision: %v", err)
		}
		var status string
		if err := db.DB.QueryRow(fmt.Sprintf(`SELECT status FROM %s.documents WHERE id = 'T646-PR-S'`, schema)).Scan(&status); err != nil || status != "Approved" {
			t.Errorf("after the head approved: status %q (%v), want Approved", status, err)
		}
		if err := SubmitForApproval(tenantID, "PurchaseRequisition", "T646-PR-OWN", "t646_head", keeper); err != nil {
			t.Fatalf("submit own: %v", err)
		}
		if err := DecideApproval(tenantID, "PurchaseRequisition", "T646-PR-OWN", "t646_head", keeper, "HO", "Approved", ""); err == nil {
			t.Errorf("the head approved their own request")
		}
	})
}

func mustConstraints(s SessionScope) []ScopeConstraint {
	c, _ := ScopeConstraints("PurchaseRequisition", s)
	return c
}
