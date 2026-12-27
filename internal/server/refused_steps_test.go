package server

// Item 675.1: a button whose step the server refuses a role does not show. The
// server lists those steps in /me/permissions; the screens name each button's
// step (data-does, or does: on a menu item). Item 675.6: the same for a button
// that saves, adds or deletes a record on a screen of its own ("create Lease").

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"wholeops_erp/db"
	"wholeops_erp/engines"
)

// stepsWithoutAMark are the guarded steps a screen calls that no button names,
// each with why no one meets a refusal there.
var stepsWithoutAMark = map[string]string{
	"oms/shipping-packages":                      "part of Pack, whose button is marked",
	"oms/shipping-packages/{id}/update":          "part of Pack, whose button is marked",
	"oms/shipping-packages/{id}/invoice":         "part of Pack, whose button is marked",
	"oms/gate-passes/{id}/complete":              "part of Hand over, whose button is marked",
	"refunds/{id}/approve":                       "part of Refund, whose button is marked",
	"wms/batch/putaway":                          "the phone's task list marks each task from its endpoint",
	"wms/batch/consume":                          "the phone's task list marks each task from its endpoint",
	"wms/batch/expiry-sweep":                     "the phone's task list marks each task from its endpoint",
	"wms/serial/status":                          "the phone's task list marks each task from its endpoint",
	"marketplace/channels/{channel}/push-status": "the server's own queue; no button",
}

// tillSteps run only inside an open shift, and Open Session is marked.
func tillStep(step string) bool { return strings.HasPrefix(step, "pos/") }

func publicScripts(t *testing.T) map[string]string {
	t.Helper()
	files, err := filepath.Glob("../../public/*.js")
	if err != nil || len(files) == 0 {
		t.Fatalf("no browser scripts found: %v", err)
	}
	out := map[string]string{}
	for _, name := range files {
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		out[filepath.Base(name)] = string(src)
	}
	return out
}

var (
	stepMarkRE  = regexp.MustCompile("data-does=\"([^\"]*)\"|\\bdoes: '([^']*)'|mayStep\\('([^']*)'\\)")
	stepsMapRE  = regexp.MustCompile(`(?s)const \w+_STEPS = \{\n(.*?)\n\};`)
	stepValueRE = regexp.MustCompile(`'([a-z0-9-]+/[^']*)'`)
	exprRE      = regexp.MustCompile(`\$\{[^{}]*\}`)
	pathParamRE = regexp.MustCompile(`\{[A-Za-z]+\}`)
	addressRE   = regexp.MustCompile("[\"'`]/api/v1/")

	recordRightRE = regexp.MustCompile("^(create|update|delete) ([A-Za-z]\\w*)$")
	rightAskedRE  = regexp.MustCompile("[\"'](create|update|delete) ([A-Z]\\w*)[\"']|can(Create|Update|Delete)Doctype\\??\\.?\\('(\\w+)'\\)|canDo\\??\\.?\\('(create|update|delete)', '(\\w+)'\\)")
	recordCallRE  = regexp.MustCompile("^([A-Z][A-Za-z]+)[^;]{0,120}?,\\s*\\{[^;]{0,60}?method: '(POST|DELETE|PUT|PATCH)'")
)

// savesWithoutAMark are the record saves whose script never asks for the right,
// each with why no one is offered a button that is refused.
var savesWithoutAMark = map[string]string{
	"shortcuts.js delete UserShortcut":           "a person's own favourite or view: they saved it",
	"sticker-engine.js save StickerTemplate":     "saves a built-in design when one is picked; both pickers offer them only to a role that may",
	"view-journal-tools.js save JournalTemplate": "the Save as template dialog; its button is marked in view-journal.js",
	"view-procurement.js save ProductFamily":     "part of a purchase order line: a saved design needs no new one, so only the save knows",
	"view-procurement.js save Item":              "part of a purchase order line: a saved design needs no new one, so only the save knows",
}

func TestEveryGuardedStepNamesItsButton(t *testing.T) {
	steps := map[string]bool{}
	for pattern := range routeRecordRights {
		if step, ok := strings.CutPrefix(pattern, "POST /api/v1/"); ok {
			steps[step] = true
		}
	}
	scripts := publicScripts(t)
	marked := map[string]bool{}
	for name, src := range scripts {
		var values []string
		for _, m := range stepMarkRE.FindAllStringSubmatch(src, -1) {
			values = append(values, m[1]+m[2]+m[3])
		}
		for _, m := range stepsMapRE.FindAllStringSubmatch(src, -1) {
			for _, v := range stepValueRE.FindAllStringSubmatch(m[1], -1) {
				values = append(values, v[1])
			}
		}
		for _, v := range values {
			if recordRightRE.MatchString(v) {
				continue // TestEverySaveButtonNamesItsRight
			}
			parts := exprRE.Split(v, -1)
			if strings.Trim(strings.Join(parts, ""), "/ ") == "" {
				continue // named wholly in code: its map is read above
			}
			for i := range parts {
				parts[i] = regexp.QuoteMeta(parts[i])
			}
			want, hit := regexp.MustCompile("^"+strings.Join(parts, "[^/]+")+"$"), false
			for step := range steps {
				if want.MatchString(step) {
					marked[step], hit = true, true
				}
			}
			if !hit {
				t.Errorf("%s marks a button with %q, which is no guarded step", name, v)
			}
		}
	}
	// Every address a script writes, cut out once: 172 patterns over the whole
	// of public/ took half a minute.
	type address struct{ script, text string }
	var addresses []address
	for name, src := range scripts {
		for _, at := range addressRE.FindAllStringIndex(src, -1) {
			addresses = append(addresses, address{name, src[at[1]:min(len(src), at[1]+400)]})
		}
	}
	for step := range steps {
		if marked[step] || stepsWithoutAMark[step] != "" || tillStep(step) {
			continue
		}
		// The step's address as a script writes it: `/api/v1/orders/${id}/edit`, or
		// '/api/v1/orders/' + id + '/edit'.
		parts := pathParamRE.Split(step, -1)
		first := parts[0]
		for i := range parts {
			parts[i] = regexp.QuoteMeta(parts[i])
		}
		call := regexp.MustCompile("^" + strings.Join(parts, `(?:\$\{(?:[^{}]|\{[^{}]*\})*\}|' \+ [^;\n]{1,60}? \+ ')`) + "[\"'`?$]")
		for _, a := range addresses {
			if strings.HasPrefix(a.text, first) && call.MatchString(a.text) {
				t.Errorf("%s runs %s, and no button names it: a role refused it still sees the button. Add data-does=\"%s\" to the button (does: in a rowActions item), or say in stepsWithoutAMark why none is needed", a.script, step, step)
			}
		}
	}
	for step := range stepsWithoutAMark {
		if !steps[step] || marked[step] {
			t.Errorf("stepsWithoutAMark lists %s, which is marked or gone", step)
		}
	}
}

// A screen of its own that saves or deletes a record says which right that takes,
// so the role without it sees no button; and the right it names exists.
func TestEverySaveButtonNamesItsRight(t *testing.T) {
	db.InitDB(testConnStr())
	rows, err := db.DB.Query("SELECT name FROM tenant_default.doctype_meta")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	types := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		types[name] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	unused, saves := map[string]bool{}, 0
	for place := range savesWithoutAMark {
		unused[place] = true
	}
	for name, src := range publicScripts(t) {
		asked := map[string]bool{}
		for _, m := range rightAskedRE.FindAllStringSubmatch(src, -1) {
			verb, doctype := strings.ToLower(m[1]+m[3]+m[5]), m[2]+m[4]+m[6]
			if !types[doctype] {
				t.Errorf("%s asks for the right to %s %q, and there is no such record type", name, verb, doctype)
			}
			if verb != "delete" {
				verb = "save"
			}
			asked[verb+" "+doctype] = true
		}
		for _, at := range regexp.MustCompile("/api/v1/doc/").FindAllStringIndex(src, -1) {
			m := recordCallRE.FindStringSubmatch(src[at[1]:min(len(src), at[1]+400)])
			if m == nil {
				continue
			}
			saves++
			does := "save " + m[1]
			if m[2] == "DELETE" {
				does = "delete " + m[1]
			}
			place := name + " " + does
			if savesWithoutAMark[place] != "" {
				delete(unused, place)
				continue
			}
			if !asked[does] {
				t.Errorf("%s can %s, and never asks if the role may: the button shows to a person who only gets \"You do not have permission\". Add data-does=\"create %s\" (update, delete) to it, and does: to its + New, or say in savesWithoutAMark why none is needed", name, does, m[1])
			}
		}
	}
	if saves < 60 {
		t.Errorf("only %d record saves found in the screens: this test no longer reads them", saves)
	}
	for place := range unused {
		t.Errorf("savesWithoutAMark lists %q, which is gone", place)
	}
}

// The list a role gets is exactly what the routes refuse it, for every role.
func TestTheRefusedListIsWhatTheRoutesRefuse(t *testing.T) {
	db.InitDB(testConnStr())
	rows, err := db.DB.Query(`SELECT name FROM tenant_default.roles UNION SELECT role FROM tenant_default.role_permissions ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var roles []string
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			t.Fatal(err)
		}
		roles = append(roles, role)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(roles, engines.RoleCashier) || !slices.Contains(roles, engines.RoleSuperAdmin) {
		t.Fatalf("the shipped roles are missing: %v", roles)
	}
	mux := apiMiddleware(handleMyPermissions)
	for _, role := range roles {
		user, done := seedStage47User(t, role, "HO")
		t.Cleanup(done)
		got := doRequestFromIP(t, mux, "GET", "/api/v1/me/permissions", stage47Token(user, role, "HO"), nil, mfaTestIP())
		if got.Code != http.StatusOK {
			t.Fatalf("%s: %d %.200s", role, got.Code, got.Body.String())
		}
		var answer struct {
			Refused []string `json:"refused"`
		}
		if err := json.Unmarshal(got.Body.Bytes(), &answer); err != nil {
			t.Fatal(err)
		}
		for pattern := range routeRecordRights {
			step, writes := strings.CutPrefix(pattern, "POST /api/v1/")
			if !writes {
				continue
			}
			may, err := roleMayRunRoute("default", pattern, role)
			if err != nil {
				t.Fatal(err)
			}
			if may == slices.Contains(answer.Refused, step) {
				t.Errorf("%s: the route allows %s = %v, and the button list says the opposite", role, step, may)
			}
		}
		if role == engines.RoleCashier && (!slices.Contains(answer.Refused, "orders/{id}/cancel") || slices.Contains(answer.Refused, "pos/session/open")) {
			t.Errorf("a cashier's list is wrong: %v", answer.Refused)
		}
		if engines.HasFullAccess(role) && len(answer.Refused) > 0 {
			t.Errorf("%s is refused %v", role, answer.Refused)
		}
	}
}
