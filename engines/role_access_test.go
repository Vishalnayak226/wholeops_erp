// Tests for 617.3 and 617.4: a screen, a report or a right ticked for a role by
// itself gives that and nothing else, shows in the history like any other
// change, and no sidebar screen is left out of the role page.

package engines

import (
	"context"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"wholeops_erp/db"
)

func tickAccess(t *testing.T, tenant, role, reason string, items ...RoleGrantInput) RoleGrantChangeResult {
	t.Helper()
	r, err := ChangeRoleGrants(context.Background(), tenant, RoleGrantChangeRequest{Role: role, Actor: "qa-admin", Reason: reason, Grants: items})
	if err != nil {
		t.Fatalf("tick %+v: %v", items, err)
	}
	return r
}

func mayOn(t *testing.T, tenant, role, doctype, action string) bool {
	t.Helper()
	ok, err := RoleMayOnDoctype(tenant, role, doctype, action)
	if err != nil {
		t.Fatalf("RoleMayOnDoctype(%s, %s): %v", doctype, action, err)
	}
	return ok
}

// TestOneScreenGivesOneScreen: the owner's words, "I can one screen access also
// to anyone". The role works on that screen, and nothing else opens on it.
func TestOneScreenGivesOneScreen(t *testing.T) {
	tenant, _ := healTestTenant(t)
	const role = "Gate Clerk 617"
	grnScreen := roleScreens["menu-grn"]
	if len(grnScreen.Types) != 1 || grnScreen.Types[0] != "GRN" || len(grnScreen.Reads) == 0 {
		t.Fatalf("fixture: menu-grn needs %+v", grnScreen)
	}
	if mayOn(t, tenant, role, "GRN", "read") {
		t.Fatal("a role with nothing reads goods receipts")
	}

	given := tickAccess(t, tenant, role, "one screen", RoleGrantInput{Doctype: "screen:menu-grn", Read: true, Create: true})
	if !mayOn(t, tenant, role, "GRN", "read") || !mayOn(t, tenant, role, "GRN", "create") {
		t.Fatal("the ticked screen does not work: no read or create on its own record")
	}
	if mayOn(t, tenant, role, "GRN", "update") || mayOn(t, tenant, role, "GRN", "delete") {
		t.Fatal("the screen gave a right nobody ticked")
	}
	for _, d := range grnScreen.Reads {
		if !mayOn(t, tenant, role, d, "read") || mayOn(t, tenant, role, d, "create") {
			t.Fatalf("%s: a list the screen picks from must be read only", d)
		}
	}
	view, err := RoleAccessFor(tenant, role, func(string, string) bool { return false })
	if err != nil || !view.Screens["menu-grn"] || !containsString(view.LentReads, "GRN") {
		t.Fatalf("the browser is not told that the access is lent: %+v (%v)", view, err)
	}
	access := reportAccessOf(t, tenant, role)
	for _, def := range ListReportDefinitions() {
		if len(ReportReadTypes(def)) > 0 && access.Allows(def) {
			t.Fatalf("report %s opened on what one screen lent", def.ID)
		}
	}
	if stored, err := StoredRoleGrants(tenant, role); err != nil || stored["GRN"] != AccessOperate {
		t.Fatalf("the access review does not see the screen's rights: %v (%v)", stored["GRN"], err)
	}

	// Taking the tick away takes everything it lent, and Undo brings it back.
	off := tickAccess(t, tenant, role, "", RoleGrantInput{Doctype: "screen:menu-grn"})
	if mayOn(t, tenant, role, "GRN", "read") || mayOn(t, tenant, role, grnScreen.Reads[0], "read") {
		t.Fatal("access outlived the screen's tick")
	}
	if _, _, err := RollbackRoleGrantChange(context.Background(), tenant, off.ChangeID, "qa-admin", "", "wrong role"); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if !mayOn(t, tenant, role, "GRN", "create") {
		t.Fatal("undo did not bring the screen back")
	}
	if err := VerifyRoleGrantChangeEvidence(tenant, given.ChangeID); err != nil {
		t.Fatalf("evidence: %v", err)
	}
}

// TestRightAndReportTicks: a right ticked for a role made on the Roles screen
// works, a screen's right is lent and opens no finance report, one report can
// be given or refused alone, and a right can be taken from a built-in role.
func TestRightAndReportTicks(t *testing.T) {
	tenant, _ := healTestTenant(t)
	const role = "Bill Poster 617"
	one := ""
	for _, def := range ListReportDefinitions() {
		if def.ModuleKey == "finance" {
			one = def.ID
			break
		}
	}
	finance := func(r string) (n int) {
		access := reportAccessOf(t, tenant, r)
		for _, def := range ListReportDefinitions() {
			if def.ModuleKey == "finance" && access.Allows(def) {
				n++
			}
		}
		return n
	}

	tickAccess(t, tenant, role, "", RoleGrantInput{Doctype: "screen:menu-finance-trial-balance", Read: true})
	if !RoleMayCallRoute(tenant, role, "GET /api/v1/finance/trial-balance") || RoleMayUseRight(tenant, role, "finance.statements") {
		t.Fatal("the Trial Balance screen must lend its own route, not every financial statement")
	}
	if n := finance(role); n != 0 {
		t.Fatalf("one finance screen opened %d finance reports", n)
	}
	tickAccess(t, tenant, role, "", RoleGrantInput{Doctype: "screen:menu-inventory-ledger", Read: true})
	ledger, known := reportRegistry["stock-ledger"]
	if !known || !reportAccessOf(t, tenant, role).Allows(ledger) {
		t.Fatal("the Inventory Ledger screen did not bring the report it draws")
	}
	tickAccess(t, tenant, role, "", RoleGrantInput{Doctype: "report:" + one, Read: true})
	if n := finance(role); n != 1 {
		t.Fatalf("one ticked report opened %d finance reports", n)
	}

	post := []RoleGrantInput{{Doctype: "right:finance.post", Read: true}}
	preview, err := PreviewRoleGrantChange(tenant, RoleGrantChangeRequest{Role: role, Actor: "qa-admin", Grants: post})
	if err != nil || !preview.HighRisk || len(preview.DangerousGained) != 1 || preview.DangerousGained[0].Capability != "finance.post" {
		t.Fatalf("giving finance.post must ask for a reason: %+v (%v)", preview.DangerousGained, err)
	}
	if RoleMayUseRight(tenant, role, "finance.post") {
		t.Fatal("a preview gave the right")
	}
	tickAccess(t, tenant, role, "posts the bills", post...)
	if !RoleOwnsRight(tenant, role, "finance.post") {
		t.Fatal("the ticked right does not work")
	}

	if finance("Accountant") == 0 {
		t.Fatal("fixture: the Accountant reads finance reports")
	}
	tickAccess(t, tenant, "Accountant", "no statements", RoleGrantInput{Doctype: "right:finance.statements", Refused: true})
	if n := finance("Accountant"); n != 0 || RoleMayUseRight(tenant, "Accountant", "finance.statements") {
		t.Fatalf("a refused right still opens %d finance reports", n)
	}
	if !RoleMayUseRight("default", "Accountant", "finance.statements") {
		t.Fatal("one client's tick reached another client")
	}

	for _, bad := range []RoleGrantInput{{Doctype: "screen:menu-users", Read: true}, {Doctype: "right:admin.users", Read: true},
		{Doctype: "screen:menu-none", Read: true}, {Doctype: "report:none", Read: true}} {
		if _, err := ChangeRoleGrants(context.Background(), tenant, RoleGrantChangeRequest{Role: role, Actor: "qa-admin", Grants: []RoleGrantInput{bad}}); err == nil {
			t.Errorf("%s was accepted", bad.Doctype)
		}
	}
}

// TestPayrollScreenShowsPay: the payroll screen given alone shows its figures
// and is flagged before it is given.
func TestPayrollScreenShowsPay(t *testing.T) {
	tenant, _ := healTestTenant(t)
	const role = "Pay Clerk 617"
	if RoleMaySeePay(tenant, role) {
		t.Fatal("fixture: a new role sees pay")
	}
	item := RoleGrantInput{Doctype: "screen:menu-hr-payroll", Read: true}
	preview, err := PreviewRoleGrantChange(tenant, RoleGrantChangeRequest{Role: role, Actor: "qa-admin", Grants: []RoleGrantInput{item}})
	if err != nil || !preview.HighRisk {
		t.Fatalf("payroll was given without a warning: %+v (%v)", preview, err)
	}
	tickAccess(t, tenant, role, "runs payroll", item)
	if !RoleMaySeePay(tenant, role) {
		t.Fatal("the payroll screen shows no pay")
	}
	if off := tickAccess(t, tenant, role, "stopped", RoleGrantInput{Doctype: "screen:menu-hr-payroll"}); !off.Preview.SessionsWillEnd {
		t.Fatal("taking payroll away must end the role's sessions")
	}
}

var (
	sidebarEntry = regexp.MustCompile(`<a\b[^>]*\bid="(menu-[a-z0-9-]+)"[^>]*>`)
	menuRuleLine = regexp.MustCompile(`(?m)^\s*'(menu-[a-z0-9-]+)':\s*\{(.*)\}`)
	quotedNames  = regexp.MustCompile(`'([A-Za-z][A-Za-z._-]*)'`)
)

// TestEveryScreenCanBeGiven walks the sidebar: every screen a client can hold is
// in roleScreens, so the role page can give or take it, and asks for at least
// what its menu rule asks for. A new screen fails here until it is added.
func TestEveryScreenCanBeGiven(t *testing.T) {
	db.InitDB(testConnStr())
	read := func(name string) string {
		b, err := os.ReadFile("../public/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	html, app := read("index.html"), read("app.js")
	start := strings.Index(html, "sidebar-menu")
	html = html[start : start+strings.Index(html[start:], "</aside>")]
	from := strings.Index(app, "const MENU_PERMISSION_MAP = {")
	rules := map[string]string{}
	for _, m := range menuRuleLine.FindAllStringSubmatch(app[from:from+strings.Index(app[from:], "\n};")], -1) {
		rules[m[1]] = m[2]
	}
	meta, err := doctypeModules("default")
	if err != nil {
		t.Fatal(err)
	}
	like := regexp.MustCompile(`data-like="([^"]+)"`)
	go2 := regexp.MustCompile(`data-go="progress:`)
	seen := map[string]bool{}
	for _, m := range sidebarEntry.FindAllStringSubmatch(html, -1) {
		tag, id := m[0], m[1]
		rule := rules[id]
		if l := like.FindStringSubmatch(tag); l != nil && rule == "" {
			rule = rules[l[1]]
		}
		if go2.MatchString(tag) || id == "menu-master-definition" || strings.Contains(rule, "devOnly") || strings.Contains(rule, "opOnly") {
			if _, listed := roleScreens[id]; listed {
				t.Errorf("%s is not a client's screen, yet the role page offers it", id)
			}
			continue
		}
		seen[id] = true
		s, ok := roleScreens[id]
		if !ok {
			t.Errorf("%s is in the sidebar and missing from roleScreens (engines/role_screens.go): nobody can be given it alone", id)
			continue
		}
		if s.Locked {
			if len(s.Types)+len(s.Reads)+len(s.Updates)+len(s.Rights) > 0 {
				t.Errorf("%s is for Admin only and lends access", id)
			}
			continue
		}
		for _, right := range append(append([]string{}, s.Rights...), s.Needs...) {
			if !grantableRight(right) {
				t.Errorf("%s names %s, which a tick may not give", id, right)
			}
		}
		for _, report := range s.Reports {
			if _, ok := reportRegistry[report]; !ok {
				t.Errorf("%s draws the report %s, which does not exist", id, report)
			}
		}
		if i := strings.Index(rules[id], "capability:"); i >= 0 && len(s.Routes) == 0 {
			any := false
			for _, q := range quotedNames.FindAllStringSubmatch(rules[id][i:], -1) {
				any = any || containsString(s.Rights, q[1])
			}
			if !any {
				t.Errorf("%s: its menu rule asks for %s and the screen lends %v", id, rules[id][i:], s.Rights)
			}
		} else if strings.Contains(rule, "adminOnly") && len(s.Rights) == 0 {
			t.Errorf("%s is for Admin only: mark it Locked, or give it the right its routes ask for", id)
		}
		for _, d := range append(append(append([]string{}, s.Types...), s.Reads...), s.Updates...) {
			if _, ok := meta[d]; !ok {
				t.Errorf("%s names the record type %s, which does not exist", id, d)
			}
		}
	}
	var stale []string
	for id := range roleScreens {
		if !seen[id] {
			stale = append(stale, id)
		}
	}
	sort.Strings(stale)
	if len(stale) > 0 {
		t.Errorf("roleScreens names screens the sidebar no longer has: %s", strings.Join(stale, ", "))
	}
	if len(seen) < 150 {
		t.Fatalf("only %d sidebar screens were read: the test no longer finds them", len(seen))
	}
}
