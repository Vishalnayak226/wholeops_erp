// engines: the staff-ask-leave-and-claims heal - lets an older client's staff roles ask for leave
// and claim expenses in My Requests.

package engines

import (
	"context"
	"fmt"
	"strings"
)

// The staff-ask-leave-and-claims heal (686.2, 2026-12-27). A screen hides the
// buttons a role is refused (675.1), and most staff roles never held Leave or
// Expense Claim, so My Requests showed them nothing to ask with. The role
// templates now give both (686.1). This heal does the same for a client's own
// copy of those roles, through ChangeRoleGrants, so each change has its
// evidence row, its audit line and an undo in Roles.
//
// It adds only a right with no row at all: once a client sets a role's leave or
// claim rights the row exists, even with nothing ticked, and it is left as
// chosen. A role with no template of ours (Buyer, Store Keeper) is the
// client's own and is not listed; Roles gives it the two rights. What it adds
// is what the shipped Cashier holds: ask for leave, and write a claim and send
// it, which needs edit. Scope keeps both to the person's own records.

const healStaffRequests = "staff-ask-leave-and-claims"

// staffRequestRights are the two rights, as the shipped Cashier holds them.
var staffRequestRights = []RoleGrantInput{
	{Doctype: "Leave", Read: true, Create: true},
	{Doctype: "ExpenseClaim", Read: true, Create: true, Update: true},
}

type staffRequestGap struct {
	role    string
	missing []RoleGrantInput
}

// staffRequestGaps lists the roles whose template lets them ask and whose
// client copy has no row for it, by name.
func staffRequestGaps(q healQuerier, schema string) ([]staffRequestGap, error) {
	modules, err := doctypeModulesIn(q, schema)
	if err != nil {
		return nil, err
	}
	rows, err := q.Query(fmt.Sprintf(`SELECT role, BOOL_OR(doctype_name = 'Leave'), BOOL_OR(doctype_name = 'ExpenseClaim')
		FROM %s.role_permissions GROUP BY role ORDER BY role`, schema))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []staffRequestGap{}
	for rows.Next() {
		gap, has := staffRequestGap{}, make([]bool, len(staffRequestRights))
		if err := rows.Scan(&gap.role, &has[0], &has[1]); err != nil {
			return nil, err
		}
		template, ok := RoleTemplateFor(gap.role)
		if !ok || HasFullAccess(gap.role) {
			continue
		}
		grants := expandTemplateGrants(modules, template)
		for i, right := range staffRequestRights {
			if _, create, _, _ := grants[right.Doctype].Permissions(); create && !has[i] {
				gap.missing = append(gap.missing, right)
			}
		}
		if len(gap.missing) > 0 {
			out = append(out, gap)
		}
	}
	return out, rows.Err()
}

func staffRequestsHeal() healDef {
	return healDef{
		ID: healStaffRequests, Item: "686.2", Title: "Staff ask for leave and claim expenses", FieldLabel: "Becomes",
		Doctypes: []string{},
		ReadOnly: true,
		count: func(q healQuerier, schema string) (int, error) {
			gaps, err := staffRequestGaps(q, schema)
			return len(gaps), err
		},
		records: func(q healQuerier, schema string, limit int) ([]HealRecord, error) {
			gaps, err := staffRequestGaps(q, schema)
			out := []HealRecord{}
			for _, gap := range gaps {
				if len(out) == limit {
					break
				}
				var names []string
				for _, right := range gap.missing {
					names = append(names, map[string]string{"Leave": "Leave", "ExpenseClaim": "Expense Claim"}[right.Doctype])
				}
				out = append(out, HealRecord{Doctype: "Role", ID: gap.role, Label: gap.role + " · " + strings.Join(names, ", "),
					Current: "None", Proposed: "See and add"})
			}
			return out, err
		},
		check: func(r HealRecord, typed string) error {
			return &ValidationError{Code: "GLOBAL-0002", SubFor: "Becomes", Message: "This heal takes no typed value."}
		},
		apply: applyStaffRequestsHeal,
	}
}

func applyStaffRequestsHeal(q healQuerier, schema string, typed map[string]string) (fixed, typedUsed int, err error) {
	gaps, err := staffRequestGaps(q, schema)
	if err != nil || len(gaps) == 0 {
		return 0, 0, err
	}
	tenantID, err := tenantIDForSchema(schema)
	if err != nil {
		return 0, 0, err
	}
	for _, gap := range gaps {
		res, err := ChangeRoleGrants(context.Background(), tenantID, RoleGrantChangeRequest{Role: gap.role, Grants: gap.missing,
			Actor: "data_healer", Reason: "Data Healer 686.2: staff ask for their own leave and claim their own expenses (My Requests)"})
		if err != nil {
			return fixed, 0, err
		}
		if res.ChangeID != "" {
			fixed++
		}
	}
	return fixed, 0, nil
}
