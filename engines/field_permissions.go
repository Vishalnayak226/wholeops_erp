// engines: field permissions - which roles may see or change each sensitive field.

package engines

import (
	"database/sql"
	"fmt"
	"wholeops_erp/db"
)

type FieldPermission struct {
	AllowRead  bool
	AllowWrite bool
}

func fieldPermissions(tenantID, role, doctype string) (map[string]FieldPermission, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT fieldname, allow_read, allow_write FROM %s.field_permissions WHERE role=$1 AND doctype_name=$2`, schema), role, doctype)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]FieldPermission{}
	for rows.Next() {
		var field string
		var p FieldPermission
		if err := rows.Scan(&field, &p.AllowRead, &p.AllowWrite); err != nil {
			return nil, err
		}
		result[field] = p
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Stage 47.1.3: merge the code-declared sensitive-field policy
	// (sensitive_fields.go) on top of the tenant's own rows. This is the
	// single choke point every field-permission caller already runs
	// through - read, form meta, write, CSV import and PIM bulk edit - so
	// the policy needs no call-site change anywhere.
	//
	// The merge only ever TIGHTENS: a tenant row that already denies stays
	// denying, and a tenant cannot grant a role access to payroll, bank
	// details or a connector secret by inserting an allow row. Before this,
	// a doctype with no rows meant every field was readable by every role
	// that passed the doctype gate.
	for field, policy := range sensitiveFieldPolicy(tenantID, role, doctype) {
		existing, ok := result[field]
		if !ok {
			result[field] = policy
			continue
		}
		existing.AllowRead = existing.AllowRead && policy.AllowRead
		existing.AllowWrite = existing.AllowWrite && policy.AllowWrite
		result[field] = existing
	}
	return result, nil
}

// HiddenFieldsForRole (BLD-034) returns just the field names this role
// cannot read for this doctype - the same set FilterFieldsForRole deletes
// from a document's data, but resolved once up front instead of per row.
// The generic list endpoint's SQL-side free-text search needs this so a
// search term can never surface whether a role-hidden field (payroll, a
// connector secret, ...) contains it: a document must not become findable
// by searching on a value the response itself would redact.
func HiddenFieldsForRole(tenantID, role, doctype string) ([]string, error) {
	permissions, err := fieldPermissions(tenantID, role, doctype)
	if err != nil {
		return nil, err
	}
	hidden := make([]string, 0, len(permissions))
	for field, permission := range permissions {
		if !permission.AllowRead {
			hidden = append(hidden, field)
		}
	}
	// Stage 101.1.4: masked contacts are not searchable either, or a search
	// for digits would reveal whose number it is.
	if doctype == "Customer" && !RoleSeesContacts(tenantID, role) {
		hidden = append(hidden, "phone", "email")
	}
	// 403.6: nor are coupon codes a role sees masked.
	if doctype == "Voucher" && !RoleSeesVoucherCodes(tenantID, role) {
		hidden = append(hidden, "code")
	}
	return hidden, nil
}

// FieldFilter takes out of a record what one session may not read. It holds the
// role's field permissions, so a list reads them once and not once a row: 100
// rows were 100 more trips to the database, most of the till's item search
// (item 678.3).
type FieldFilter struct {
	tenantID, role, doctype string
	permissions             map[string]FieldPermission
	own                     []ScopeConstraint
}

// NewFieldFilter reads the role's permissions on a doctype. own (OwnRecordScope)
// keeps a record's ownRecordReadable fields for its own subject; nil for none.
func NewFieldFilter(tenantID, role, doctype string, own []ScopeConstraint) (*FieldFilter, error) {
	permissions, err := fieldPermissions(tenantID, role, doctype)
	if err != nil {
		return nil, err
	}
	return &FieldFilter{tenantID: tenantID, role: role, doctype: doctype, permissions: permissions, own: own}, nil
}

// Apply takes the hidden fields out of data, in place, and returns it.
func (f *FieldFilter) Apply(data map[string]interface{}) map[string]interface{} {
	keep := map[string]interface{}{}
	if len(f.own) > 0 && DocumentMatchesScope(f.own, data) == "" {
		for _, name := range ownRecordReadable[f.doctype] {
			if v, ok := data[name]; ok {
				keep[name] = v
			}
		}
	}
	for field, permission := range f.permissions {
		if !permission.AllowRead {
			delete(data, field)
		}
	}
	// Stage 101.1.4: a role without contact access sees a customer's phone
	// and email masked - here, so every Customer read agrees.
	if f.doctype == "Customer" {
		MaskCustomerContacts(f.tenantID, f.role, data)
	}
	if f.doctype == "Voucher" { // 403.6
		MaskVoucherCodes(f.tenantID, f.role, data)
	}
	for name, v := range keep {
		data[name] = v
	}
	return data
}

// FilterFieldsForRole is a FieldFilter for one record. A list makes one
// FieldFilter for all its rows instead.
func FilterFieldsForRole(tenantID, role, doctype string, data map[string]interface{}) (map[string]interface{}, error) {
	return FilterFieldsForSession(tenantID, role, doctype, data, nil)
}

// ownRecordReadable (73.D.2, user decision 2026-10-22) lists the sensitive
// fields a record's own subject reads back whatever their role: an employee
// their own grievance's description and how it was resolved.
var ownRecordReadable = map[string][]string{"Grievance": {"description", "resolution_notes"}}

// OwnRecordReadableFields is ownRecordReadable for one doctype.
func OwnRecordReadableFields(doctype string) []string { return ownRecordReadable[doctype] }

// OwnRecordScope is the self-scope test that makes a record the session's
// own, for a doctype with ownRecordReadable fields - nil otherwise, or for a
// session that sees every record anyway. A session with no Employee record
// matches nothing.
func OwnRecordScope(tenantID, doctype string, s SessionScope) []ScopeConstraint {
	if len(ownRecordReadable[doctype]) == 0 {
		return nil
	}
	session, err := ResolveSessionScope(tenantID, doctype, s)
	if err != nil || session.EmployeeCode == "" {
		return nil
	}
	constraints, _ := ScopeConstraints(doctype, session)
	var self []ScopeConstraint
	for _, c := range constraints {
		if c.Dimension == ScopeSelf {
			self = append(self, c)
		}
	}
	return self
}

// FilterFieldsForSession is FilterFieldsForRole, except that a record own
// matches (OwnRecordScope) keeps its ownRecordReadable fields.
func FilterFieldsForSession(tenantID, role, doctype string, data map[string]interface{}, own []ScopeConstraint) (map[string]interface{}, error) {
	filter, err := NewFieldFilter(tenantID, role, doctype, own)
	if err != nil {
		return nil, err
	}
	return filter.Apply(data), nil
}

func RejectRestrictedFieldWrites(tenantID, role, doctype string, data map[string]interface{}) error {
	permissions, err := fieldPermissions(tenantID, role, doctype)
	if err != nil {
		return err
	}
	if err := rejectRestrictedFieldWritesIn(permissions, role, data); err != nil {
		return err
	}
	return TemplateFormulasReadable(tenantID, role, doctype, data) // 573.1: a formula may not read what the writer may not
}

// rejectRestrictedFieldWritesIn checks against an already-loaded permission
// map, so an import loads it once per file rather than once per row.
func rejectRestrictedFieldWritesIn(permissions map[string]FieldPermission, role string, data map[string]interface{}) error {
	for field := range data {
		if permission, exists := permissions[field]; exists && !permission.AllowWrite {
			return fmt.Errorf("field %q is not writable for role %s", field, role)
		}
	}
	return nil
}

func FilterFieldMetaForRole(tenantID, role, doctype string, fields []FieldMeta) ([]FieldMeta, error) {
	permissions, err := fieldPermissions(tenantID, role, doctype)
	if err != nil {
		return nil, err
	}
	out := make([]FieldMeta, 0, len(fields))
	for _, field := range fields {
		if permission, exists := permissions[field.Fieldname]; exists && !permission.AllowRead {
			continue
		}
		out = append(out, field)
	}
	return out, nil
}

// RoleReadsEveryRecord (686.5) is the read check for what shows many people's
// records at once - a report, a dashboard's figures, a workflow. A role that
// may read a type but sees only its own records of it (a cashier's own leave)
// passes RoleMayOnDoctype and not this.
func RoleReadsEveryRecord(tenantID, role, doctype string) (bool, error) {
	if OwnRecordsReach(tenantID, role, doctype) != "" {
		return false, nil
	}
	return RoleMayOnDoctype(tenantID, role, doctype, "read")
}

// RoleMayOnDoctype is the record-type permission check (role_permissions):
// may this role read, create, update or delete this doctype at all. A role
// with full access may; a role with no row may not. The HTTP layer's
// checkPermission and the CSV import (Stage 49.3.4) both ask it here. 617.3: a
// role also has what the screens ticked for it need (role_access.go).
func RoleMayOnDoctype(tenantID, role, doctype, action string) (bool, error) {
	if HasFullAccess(role) {
		return true, nil
	}
	// 165.1: every signed-in role keeps its own favourites and saved views, so
	// a role made after Stage 139 needs no grant row. Safe because UserShortcut
	// is creator-owned (CreatorMayAccess): each role reads and changes only
	// the rows it made.
	if doctype == UserShortcutDoctype && role != "" {
		return true, nil
	}
	// 276.2: every role chooses its own list and report columns. Safe because
	// a role that does not manage column profiles reads the shared ones and its
	// own, and changes only its own (ColumnProfileWriteAllowed).
	if doctype == ReportColumnProfileDoctype && role != "" {
		return true, nil
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return false, err
	}
	column := ""
	switch action {
	case "read":
		column = "allow_read"
	case "create":
		column = "allow_create"
	case "update":
		column = "allow_update"
	case "delete":
		column = "allow_delete"
	default:
		return false, fmt.Errorf("invalid permission action: %s", action)
	}
	var allowed bool
	err = db.DB.QueryRow(fmt.Sprintf("SELECT COALESCE(%s, false) FROM %s.role_permissions WHERE role = $1 AND doctype_name = $2", column, schema), role, doctype).Scan(&allowed)
	if err == sql.ErrNoRows {
		err = nil // default: deny if no mapping rule exists
	}
	if err != nil || allowed {
		return allowed, err
	}
	ticks, err := roleTicksFor(tenantID, role)
	if err != nil {
		return false, err
	}
	return ticks.lends(doctype, action), nil
}

// RedactPrintDocument (Stage 49.3.4) takes out of a print what the role may
// not read: the transaction's own hidden header fields, and the hidden Item
// fields every line carries under "item" (printItemFields copies the whole
// item, cost price and standard cost included, so a cashier printing a till
// bill was handed each item's cost). The print endpoint is the one place a
// print leaves the server, so it runs there, after the issued copy is chosen;
// the issued copy's checksum is taken before this and does not change.
func RedactPrintDocument(tenantID, role string, d *PrintDocument) error {
	hidden, err := HiddenFieldsForRole(tenantID, role, d.Doctype)
	if err != nil {
		return err
	}
	for _, f := range hidden {
		delete(d.Fields, f)
	}
	itemHidden, err := HiddenFieldsForRole(tenantID, role, "Item")
	if err != nil || len(itemHidden) == 0 {
		return err
	}
	for _, l := range d.Lines {
		if item, ok := l["item"].(map[string]interface{}); ok {
			for _, f := range itemHidden {
				delete(item, f)
			}
		}
	}
	return nil
}
