// engines: the screens, reports and rights ticked for a role, one by one.
//
// 617.3 (owner, ask 617, 2026-12-20: "I can one screen access also to anyone,
// Make access that detailed and functional"). A role's record types
// (role_permissions) and its template decide what it reaches. This adds one
// tick per screen, per report and per right on top, kept in role_access:
//
//   - no row: the item follows the role's record types and template, so a role
//     nobody touched keeps exactly what it had;
//   - allowed: the role has the item whatever its record types say;
//   - refused: the role does not have it, whatever they say.
//
// A ticked screen lends the role what the screen needs: its record types, the
// lists its fields pick from and its right (roleScreens in role_screens.go).
// Lent access is worked out from the ticks each time, never stored, so taking
// the tick away takes everything with it and a screen that needs one more list
// after a release gets it. The server's checks honour lent access
// (RoleMayOnDoctype, RoleRightTick); the menu and the reports do not count it
// as the role's own, so giving one screen opens one screen.
//
// Every save goes through ChangeRoleGrants (role_grant_change.go), which keeps
// the history, the undo, the reason for sensitive access and the access stamp.

package engines

import (
	"errors"
	"fmt"
	"log"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"wholeops_erp/db"

	"github.com/lib/pq"
)

// The kinds of item, as the first part of an item's name: "screen:menu-grn".
const (
	accessScreen = "screen"
	accessReport = "report"
	accessRight  = "right"
)

// RoleRight is one right the role page can tick.
type RoleRight struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// roleRights are the rights that can be ticked for a role, in the order the
// role page shows them. What is not here stays with Admin: users, roles and
// the security controls would let a role raise its own access.
var roleRights = []RoleRight{
	{"finance.statements", "Financial statements"},
	{"finance.post", "Post and settle money"},
	{"assets.manage", "Fixed assets"},
	{"expenses.manage", "Expenses"},
	{SensitiveCategoryPayroll, "Payroll"},
	{"pos.price_override", "Change price at the till"},
	{"pos.offline_validate", "Check offline sales"},
	{"returns.exception", "Returns without a bill"},
	{"admin.settings", "Configuration"},
	{"admin.stock_locations", "Stock locations"},
	{"admin.ai_photos", "AI Photos setup"},
	{"audit.logs", "Activity Log"},
	{"jobs.view", "See background jobs"},
	{"jobs.manage", "Re-run background jobs"},
	{CapPrivacyApproval, "Privacy approvals"},
}

// RoleRights lists the rights the role page offers.
func RoleRights() []RoleRight { return append([]RoleRight(nil), roleRights...) }

func grantableRight(right string) bool {
	for _, r := range roleRights {
		if r.Key == right {
			return true
		}
	}
	return false
}

// rightRiskCategory is why a right deserves a reason: the dangerous list, plus
// posting money, which reaches the ledgers as a journal voucher does.
func rightRiskCategory(right string) (string, bool) {
	if right == "finance.post" {
		return "finance posting", true
	}
	return DangerousCapabilityCategory(right)
}

// isAccessItem tells an item of role_access from a record type.
func isAccessItem(name string) bool { return strings.Contains(name, ":") }

// checkAccessItem refuses a tick the server would not honour.
func checkAccessItem(role, item string) error {
	kind, id, _ := strings.Cut(item, ":")
	refuse := func(why string) error { return &ValidationError{Code: "GLOBAL-0002", Message: why} }
	if HasFullAccess(role) {
		return refuse(role + " already has everything.")
	}
	switch kind {
	case accessScreen:
		s, ok := roleScreens[id]
		if !ok {
			return refuse("No such screen: " + id)
		}
		if s.Locked {
			return refuse("That screen is for Admin only.")
		}
		if s.Always {
			return refuse("Every role opens on Home.")
		}
		return nil
	case accessReport:
		if _, ok := reportRegistry[id]; ok {
			return nil
		}
		return refuse("No such report: " + id)
	case accessRight:
		if grantableRight(id) {
			return nil
		}
		return refuse("That right is for Admin only.")
	}
	return refuse("Unknown access: " + item)
}

// roleTicks is one role's ticks, with what its ticked screens lend it.
type roleTicks struct {
	screens map[string]bool // sidebar id -> given or refused
	reports map[string]bool // report id
	rights  map[string]bool // right
	// lent: record type -> what the ticked screens may do on it.
	lent       map[string]storedRolePermissionRow
	lentRights map[string]bool
	lentRoutes map[string]bool // route pattern, where the right behind it is not lent
	drawn      map[string]bool // report a ticked screen draws itself
}

var noTicks = &roleTicks{}

// buildRoleTicks reads a role's role_access rows. An item the server no longer
// knows (a screen a release took away) is left out.
func buildRoleTicks(items []storedRolePermissionRow) *roleTicks {
	if len(items) == 0 {
		return noTicks
	}
	t := &roleTicks{screens: map[string]bool{}, reports: map[string]bool{}, rights: map[string]bool{},
		lent: map[string]storedRolePermissionRow{}, lentRights: map[string]bool{}, lentRoutes: map[string]bool{}, drawn: map[string]bool{}}
	lend := func(doctype string, create, update, del bool) {
		r := t.lent[doctype]
		r.Doctype, r.Read = doctype, true
		r.Create, r.Update, r.Delete = r.Create || create, r.Update || update, r.Delete || del
		t.lent[doctype] = r
	}
	for _, it := range items {
		if !it.Read && !it.Refused {
			continue
		}
		kind, id, _ := strings.Cut(it.Doctype, ":")
		switch kind {
		case accessReport:
			t.reports[id] = it.Read
		case accessRight:
			if grantableRight(id) {
				t.rights[id] = it.Read
			}
		case accessScreen:
			s, ok := roleScreens[id]
			if !ok || s.Locked || s.Always {
				continue
			}
			t.screens[id] = it.Read
			if !it.Read {
				continue
			}
			for _, d := range s.Types {
				lend(d, it.Create, it.Update, it.Delete)
			}
			for _, d := range append(append([]string{}, screenBase...), s.Reads...) {
				lend(d, false, false, false)
			}
			for _, d := range s.Updates {
				lend(d, false, true, false)
			}
			for _, right := range s.Rights {
				t.lentRights[right] = true
			}
			for _, pattern := range s.Routes {
				t.lentRoutes[pattern] = true
			}
			for _, report := range s.Reports {
				t.drawn[report] = true
			}
		}
	}
	return t
}

// lends says whether a ticked screen lets the role do action on doctype.
func (t *roleTicks) lends(doctype, action string) bool {
	r := t.lent[doctype]
	switch action {
	case "read":
		return r.Read
	case "create":
		return r.Create
	case "update":
		return r.Update
	case "delete":
		return r.Delete
	}
	return false
}

// ownRights is what the role's template and right ticks give, without what a
// ticked screen lends.
func (t *roleTicks) ownRights(role string) []string {
	out := []string{}
	for _, c := range CapabilitiesForRole(role) {
		if on, set := t.rights[c]; !set || on {
			out = append(out, c)
		}
	}
	for c, on := range t.rights {
		if on && !RoleHasCapability(role, c) {
			out = append(out, c)
		}
	}
	sort.Strings(out)
	return out
}

// allRights is ownRights with what the ticked screens lend.
func (t *roleTicks) allRights(role string) []string {
	out := t.ownRights(role)
	for c := range t.lentRights {
		if !containsString(out, c) {
			out = append(out, c)
		}
	}
	sort.Strings(out)
	return out
}

// withLent lays what the ticked screens lend over a role's record types.
func (t *roleTicks) withLent(grants map[string]AccessLevel) map[string]AccessLevel {
	out := make(map[string]AccessLevel, len(grants)+len(t.lent))
	for d, level := range grants {
		out[d] = level
	}
	for d, r := range t.lent {
		if level := rowLevel(r); level > out[d] {
			out[d] = level
		}
	}
	return out
}

// tenantTicks is one client's ticks for every role, as last read.
type tenantTicks struct {
	gen    int64
	at     time.Time
	byRole map[string]*roleTicks
}

// roleTickMaxAge is a safety net only: every save moves the generation, which
// drops the copy at once. The age catches a row changed outside the app.
const roleTickMaxAge = 30 * time.Second

var roleTickCache sync.Map // tenantID -> *tenantTicks

func roleAccessGeneration(tenantID string) int64 {
	if v, ok := roleAccessGen.Load(tenantID); ok {
		return v.(*atomic.Int64).Load()
	}
	return 0
}

// roleTicksFor is the ticks of one role on one client. A full-access role and a
// call with no client (a template question) have none.
func roleTicksFor(tenantID, role string) (*roleTicks, error) {
	if tenantID == "" || role == "" || HasFullAccess(role) || db.DB == nil {
		return noTicks, nil
	}
	gen := roleAccessGeneration(tenantID) // before the read: a save during it drops the copy
	if v, ok := roleTickCache.Load(tenantID); ok {
		if c := v.(*tenantTicks); c.gen == gen && time.Since(c.at) < roleTickMaxAge {
			return c.role(role), nil
		}
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return noTicks, err
	}
	rows, err := readRoleAccess(db.DB, schema, "", nil, false)
	if err != nil {
		return noTicks, err
	}
	items := map[string][]storedRolePermissionRow{}
	for _, r := range rows {
		items[r.Role] = append(items[r.Role], r)
	}
	c := &tenantTicks{gen: gen, at: time.Now(), byRole: make(map[string]*roleTicks, len(items))}
	for name, list := range items {
		c.byRole[name] = buildRoleTicks(list)
	}
	roleTickCache.Store(tenantID, c)
	return c.role(role), nil
}

func (c *tenantTicks) role(role string) *roleTicks {
	if t, ok := c.byRole[role]; ok {
		return t
	}
	return noTicks
}

// readRoleAccess reads role_access rows in the shape the grant history keeps:
// the item in Doctype, given in Read, refused in Refused. role "" is every
// role, items nil every item. A client without the table yet has no ticks.
func readRoleAccess(q queryer, schema, role string, items []string, forUpdate bool) ([]storedRolePermissionRow, error) {
	stmt := fmt.Sprintf(`SELECT role, item, allowed, allow_create, allow_update, allow_delete FROM %s.role_access
		WHERE ($1 = '' OR role = $1) AND ($2::text[] IS NULL OR item = ANY($2)) ORDER BY role, item`, schema)
	if forUpdate {
		stmt += " FOR UPDATE"
	}
	var only interface{}
	if items != nil {
		only = pq.Array(items)
	}
	rows, err := q.Query(stmt, role, only)
	if err != nil {
		if isUndefinedTable(err) && !forUpdate {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()
	var out []storedRolePermissionRow
	for rows.Next() {
		var r storedRolePermissionRow
		var allowed bool
		if err := rows.Scan(&r.Role, &r.Doctype, &allowed, &r.Create, &r.Update, &r.Delete); err != nil {
			return nil, err
		}
		r.Read, r.Refused = allowed, !allowed
		out = append(out, r)
	}
	return out, rows.Err()
}

// writeRoleAccess stores one item inside the grant change's transaction; a row
// that neither gives nor refuses goes back to following the record types.
func writeRoleAccess(tx sqlExecer, schema string, r storedRolePermissionRow) error {
	if !r.Read && !r.Refused {
		_, err := tx.Exec(fmt.Sprintf(`DELETE FROM %s.role_access WHERE role = $1 AND item = $2`, schema), r.Role, r.Doctype)
		return err
	}
	_, err := tx.Exec(fmt.Sprintf(`INSERT INTO %s.role_access (role, item, allowed, allow_create, allow_update, allow_delete)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (role, item) DO UPDATE SET allowed = EXCLUDED.allowed, allow_create = EXCLUDED.allow_create,
			allow_update = EXCLUDED.allow_update, allow_delete = EXCLUDED.allow_delete`, schema),
		r.Role, r.Doctype, r.Read, r.Create, r.Update, r.Delete)
	return err
}

// RoleRightTick is what the ticks say about a right a request needs: set is
// false when they say nothing and the template decides. A ticked screen that
// needs the right counts as given, even over a refused right tick: the screen
// is the more exact of the two. A read that fails refuses.
func RoleRightTick(tenantID, role, right string) (allowed, set bool) {
	t, err := roleTicksFor(tenantID, role)
	if err != nil {
		if !isUndefinedTable(err) {
			log.Printf("role ticks of %s: %v", tenantID, err)
		}
		return false, true
	}
	if t.lentRights[right] {
		return true, true
	}
	allowed, set = t.rights[right]
	return allowed, set
}

// RoleMayCallRoute reports whether a ticked screen lends this one route, whose
// right the role does not hold.
func RoleMayCallRoute(tenantID, role, pattern string) bool {
	t, err := roleTicksFor(tenantID, role)
	return err == nil && t.lentRoutes[pattern]
}

// RoleMayUseRight answers a request: may this role use the right on this
// client, by template, by tick or through a ticked screen. Full access is the
// caller's own check, as it was with RoleHasCapability.
func RoleMayUseRight(tenantID, role, right string) bool {
	if allowed, set := RoleRightTick(tenantID, role, right); set {
		return allowed
	}
	return RoleHasCapability(role, right)
}

// RoleOwnsRight is the same without what a ticked screen lends: a role given
// the Trial Balance screen alone does not get every finance report with it.
func RoleOwnsRight(tenantID, role, right string) bool {
	t, err := roleTicksFor(tenantID, role)
	if err != nil {
		return false
	}
	if allowed, set := t.rights[right]; set {
		return allowed
	}
	return RoleHasCapability(role, right)
}

// RoleAccessView is a role's ticks as the browser needs them: each screen given
// or refused, and what is only lent, which its menu rules leave out.
type RoleAccessView struct {
	Rights      []string                           `json:"-"`
	Lent        map[string]storedRolePermissionRow `json:"-"`
	Screens     map[string]bool                    `json:"screens"`
	Reports     map[string]bool                    `json:"reports"`
	LentReads   []string                           `json:"lent_reads"`
	LentUpdates []string                           `json:"lent_updates"`
	LentRights  []string                           `json:"lent_rights"`
}

// RoleAccessFor reads that view; owns answers whether the role's own record
// types already give an action, which is then not lent.
func RoleAccessFor(tenantID, role string, owns func(doctype, action string) bool) (RoleAccessView, error) {
	v := RoleAccessView{Screens: map[string]bool{}, Reports: map[string]bool{}, LentReads: []string{}, LentUpdates: []string{}, LentRights: []string{}}
	t, err := roleTicksFor(tenantID, role)
	if err != nil {
		return v, err
	}
	v.Rights, v.Lent = t.allRights(role), t.lent
	for id, on := range t.screens {
		v.Screens[id] = on
	}
	for id, on := range t.reports {
		v.Reports[id] = on
	}
	for d, r := range t.lent {
		if r.Read && !owns(d, "read") {
			v.LentReads = append(v.LentReads, d)
		}
		if r.Update && !owns(d, "update") {
			v.LentUpdates = append(v.LentUpdates, d)
		}
	}
	own := t.ownRights(role)
	for _, c := range v.Rights {
		if !containsString(own, c) {
			v.LentRights = append(v.LentRights, c)
		}
	}
	sort.Strings(v.LentReads)
	sort.Strings(v.LentUpdates)
	return v, nil
}

// RoleAccessItem is one stored tick, for the role page.
type RoleAccessItem struct {
	Role    string `json:"role"`
	Item    string `json:"doctype_name"`
	Read    bool   `json:"allow_read"`
	Create  bool   `json:"allow_create"`
	Update  bool   `json:"allow_update"`
	Delete  bool   `json:"allow_delete"`
	Refused bool   `json:"refused"`
}

// ListRoleAccess is every role's stored ticks on one client.
func ListRoleAccess(tenantID string) ([]RoleAccessItem, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := readRoleAccess(db.DB, schema, "", nil, false)
	if err != nil {
		return nil, err
	}
	out := make([]RoleAccessItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, RoleAccessItem{Role: r.Role, Item: r.Doctype, Read: r.Read, Create: r.Create, Update: r.Update, Delete: r.Delete, Refused: r.Refused})
	}
	return out, nil
}

// RoleReport is one report on the role page: open says whether the role's
// record types and rights give it, before its own tick.
type RoleReport struct {
	ID     string `json:"id"`
	Number string `json:"number"`
	Label  string `json:"label"`
	Module string `json:"module"`
	Open   bool   `json:"open"`
}

// RoleReports lists every report for the role page.
func RoleReports(tenantID, role string) ([]RoleReport, error) {
	if role == "" {
		return nil, errors.New("role is required")
	}
	access, err := ReportAccessFor(tenantID, role)
	if err != nil {
		return nil, err
	}
	out := []RoleReport{}
	for _, def := range ListReportDefinitions() {
		out = append(out, RoleReport{ID: def.ID, Number: def.Number, Label: def.Label, Module: def.ModuleKey, Open: access.follows(def)})
	}
	return out, nil
}
