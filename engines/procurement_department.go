// engines: departments raise requisitions - the department's head, who sees which request, and
// the head as an approver.

package engines

import (
	"database/sql"
	"fmt"
	"strings"
	"wholeops_erp/db"
)

// Ask 646 (items 646.1, 646.2), the owner: "Diif dept will raise. Make it easy
// and better and wholistic as per std practices", and "all recommended":
//
//   - A Department carries its Head (a user) and Cost centre. A requisition's
//     Department is picked from the Department list and starts as the
//     requester's own (PrepareRequisitionDepartment).
//   - Department staff see their own department's requisitions and those of a
//     department they head; buying and finance (a role that may read purchase
//     orders) and a full-access role see every department's. The scope engine
//     applies it everywhere a list or a record is read (ScopeDepartment,
//     resolveDepartmentScope).
//   - A Company use requisition is approved by its department's head; the PO
//     it becomes follows the PO rules as before, so the need and the spend are
//     approved by different people. Any approval rule may also name
//     DepartmentHeadApprover in place of a role. A department with no head
//     keeps the rules it had (departmentApprover).

// DepartmentHeadApprover is what an approval rule names, in place of a role,
// for the head of the document's own department (646.2).
const DepartmentHeadApprover = "Department head"

// codeRequisitionDepartment: a department-limited session filing a request
// for a department that is not its own.
const codeRequisitionDepartment = "PURCHA-6461"

// resolveDepartmentScope fills the session's department facts for a
// department-scoped doctype (646.1). A role that may read purchase orders works
// on every department's requests as its job, so it sees them all; anyone else
// sees their own department's and those of a department they head.
func resolveDepartmentScope(tenantID string, s SessionScope) (SessionScope, error) {
	if HasFullAccess(s.Role) {
		s.DepartmentGlobal = true
		return s, nil
	}
	buys, err := RoleMayOnDoctype(tenantID, s.Role, "PurchaseOrder", "read")
	if err != nil {
		return s, err
	}
	if buys {
		s.DepartmentGlobal = true
		return s, nil
	}
	if s.UserID == "" {
		return s, nil
	}
	if s.Department, err = userDepartment(tenantID, s.UserID); err != nil {
		return s, err
	}
	s.HeadOf, err = departmentsHeadedBy(tenantID, s.UserID)
	return s, err
}

// userDepartment is a user's own department (users.department, which follows
// a linked employee's - person_department.go).
func userDepartment(tenantID, userID string) (string, error) {
	if strings.TrimSpace(userID) == "" {
		return "", nil
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return "", err
	}
	var dept string
	err = db.DB.QueryRow(fmt.Sprintf(`SELECT COALESCE(department, '') FROM %s.users WHERE id = $1`, schema), userID).Scan(&dept)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return dept, err
}

// departmentsHeadedBy lists the Active departments whose Head is this user,
// named by user id or username as the user picker stores it.
func departmentsHeadedBy(tenantID, userID string) ([]string, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT d.id FROM %[1]s.documents d JOIN %[1]s.users u ON u.id = $1
		WHERE d.doctype = 'Department' AND d.deleted_at IS NULL AND d.status = 'Active'
		  AND NULLIF(trim(d.data->>'head_user'), '') IS NOT NULL
		  AND (d.data->>'head_user' = u.id OR lower(trim(d.data->>'head_user')) = lower(u.username))
		ORDER BY d.id`, schema), userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// departmentHeadUserID is the user id of the Active head of the department a
// document names, "" when it names none, the department has no head, or the
// head's login is not Active.
func departmentHeadUserID(tenantID string, data map[string]interface{}) string {
	ref := strings.TrimSpace(strField(data, "department"))
	if ref == "" {
		return ""
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return ""
	}
	var id string
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT u.id FROM %[1]s.documents d JOIN %[1]s.users u
		  ON (u.id = d.data->>'head_user' OR lower(u.username) = lower(trim(d.data->>'head_user')))
		WHERE d.doctype = 'Department' AND d.deleted_at IS NULL AND d.status = 'Active'
		  AND (d.id = $1 OR d.data->>'code' = $1)
		  AND COALESCE(u.status, 'Active') = 'Active'
		ORDER BY (d.id = $1) DESC, (u.id = d.data->>'head_user') DESC LIMIT 1`, schema), ref).Scan(&id); err != nil {
		return ""
	}
	return id
}

// departmentApprover is the approver a document goes to when its rule (or, for
// a Company use requisition, the department itself) names the department's
// head: DepartmentHeadApprover when the department has an Active head, Admin
// when a rule names the head and there is none, and the role unchanged
// otherwise (646.2).
func departmentApprover(tenantID, doctype string, data map[string]interface{}, role string) string {
	if role == DepartmentHeadApprover {
		if departmentHeadUserID(tenantID, data) == "" {
			return RoleAdmin // no head to decide it: an administrator does
		}
		return role
	}
	if doctype == "PurchaseRequisition" && POKindOf(data) == poKindCompanyUse && departmentHeadUserID(tenantID, data) != "" {
		return DepartmentHeadApprover
	}
	return role
}

// isDocumentDepartmentHead reports whether the user heads the department a
// document names - who may decide it when it waits for DepartmentHeadApprover.
func isDocumentDepartmentHead(tenantID string, data map[string]interface{}, userID string) bool {
	return userID != "" && departmentHeadUserID(tenantID, data) == userID
}

// OfferFieldDefaults (646.1) fills Default on the boxes a new record starts with
// for this user: a requisition's department starts as the requester's own. The
// meta route calls it, as it calls OfferFieldSuggestions.
func OfferFieldDefaults(tenantID, userID, doctype string, fields []FieldMeta) {
	if doctype != "PurchaseRequisition" {
		return
	}
	for i := range fields {
		if fields[i].Fieldname == "department" {
			fields[i].Default, _ = userDepartment(tenantID, userID)
		}
	}
}

// PrepareRequisitionDepartment (646.1) is the department a requisition is saved
// under: a blank one starts as the requester's own, a code or name is stored as
// the Department's id, and a session that sees only its own department files
// only for it or for a department it heads, so it never files a request it
// could not see again. session is the request's resolved scope.
func PrepareRequisitionDepartment(tenantID string, session SessionScope, payload map[string]interface{}) error {
	ref := strings.TrimSpace(strField(payload, "department"))
	if ref == "" {
		mine, err := userDepartment(tenantID, session.UserID)
		if err != nil {
			return err
		}
		ref = mine
	}
	if ref == "" {
		return nil // the form's mandatory check asks for it
	}
	id, err := ResolveDepartmentReference(tenantID, ref)
	if err != nil {
		return err
	}
	payload["department"] = id
	if session.HasGlobalScope(ScopeDepartment, "PurchaseRequisition") || id == session.Department || containsString(session.HeadOf, id) {
		return nil
	}
	return &ValidationError{Code: codeRequisitionDepartment, Message: fmt.Sprintf("you raise requisitions for your own department only - %s is another department's", id)}
}
