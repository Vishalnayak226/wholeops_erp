package server

// Item 660.11: every route that changes something asks what the role may do,
// not only whether someone is signed in. Item 660.12: an extension's token
// reads the one record type it was made for, and reaches nothing else.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"wholeops_erp/db"
	"wholeops_erp/engines"
)

// routesWithoutARecordRight are the action routes that need no row in
// routeRecordRights, each with what guards it instead.
var routesWithoutARecordRight = map[string]string{
	"POST /api/v1/approval/bulk-decide":                          "the approval engine checks the step's approver",
	"POST /api/v1/approval/decide":                               "the approval engine checks the step's approver",
	"POST /api/v1/approval/decide-batch":                         "the approval engine checks the step's approver",
	"POST /api/v1/procurement/contract/{id}/activate":            "the engine checks the role",
	"POST /api/v1/procurement/contract/{id}/close":               "the engine checks the role",
	"POST /api/v1/procurement/service-entry/{id}/accept":         "the engine checks the role",
	"POST /api/v1/hr/appraisals/{id}/calibrate":                  "the engine checks the role",
	"POST /api/v1/orders/{id}/margin-release":                    "ReleaseMarginHold checks the role",
	"POST /api/v1/pos/bills/{id}/cancel":                         "CancelPOSBillBy checks the role",
	"POST /api/v1/workflow-tasks/{id}/done":                      "FinishWorkflowTask checks the task's role",
	"POST /api/v1/reports/schedules/{kind}/{id}/{action}":        "the engine checks the schedule's owner",
	"POST /api/v1/supplier-portal/asn":                           "the supplier's own order only",
	"POST /api/v1/pos/offline-heartbeat":                         "the cashier's own open shift only",
	"DELETE /api/v1/dashboards/custom/{id}":                      "own record",
	"DELETE /api/v1/dashboards/layouts/{id}":                     "own record",
	"POST /api/v1/dashboards/custom/{id}/digest":                 "own record",
	"POST /api/v1/dashboards/layouts":                            "own record",
	"DELETE /api/v1/guide/me":                                    "own record",
	"POST /api/v1/guide/me":                                      "own record",
	"DELETE /api/v1/oms/views/{id}":                              "own record",
	"POST /api/v1/oms/views":                                     "own record",
	"POST /api/v1/reports/export":                                "the report's own right, in the engine",
	"POST /api/v1/reports/export/{id}/cancel":                    "own record",
	"POST /api/v1/stickers/runs":                                 "own record",
	"POST /api/v1/stickers/runs/{key}/discard":                   "own record",
	"PUT /api/v1/uploads/{id}":                                   "own record",
	"POST /api/v1/print/agent/assignments":                       "this PC's own printers",
	"POST /api/v1/print/agent/log":                               "a print log line",
	"POST /api/v1/print/agent/sign":                              "signs a print for this PC",
	"POST /api/v1/print/qz/assignments":                          "this PC's own printers",
	"POST /api/v1/print/qz/log":                                  "a print log line",
	"POST /api/v1/print/qz/sign":                                 "signs a print for this PC",
	"POST /api/v1/dashboards/query":                              "a read; the engine asks each dataset's right",
	"POST /api/v1/gst/calculate":                                 "a calculator",
	"POST /api/v1/pos/offers/preview":                            "a calculator",
	"POST /api/v1/pos/quote":                                     "a calculator",
	"POST /api/v1/sales/custom-orders/quote":                     "a calculator",
	"POST /api/v1/optimization/forecast":                         "a calculator",
	"POST /api/v1/wms/cartonization/suggest":                     "a calculator",
	"POST /api/v1/wms/cartonization/suggest-v2":                  "a calculator",
	"POST /api/v1/wms/cross-dock/check":                          "a calculator",
	"POST /api/v1/wms/robotics/event":                            "the robot's own key",
	"POST /api/v1/integrations/clevertap/segment-sync":           "the sender's own passcode",
	"POST /api/v1/integration/bigcommerce/webhook/{channelCode}": "the sender's signature",
	"POST /api/v1/integration/courier/{provider}/tracking":       "the sender's signature",
	"POST /api/v1/integration/shopify/order":                     "the sender's signature",
	"POST /api/v1/integration/shopify/product/map":               "the sender's signature",
	"POST /api/v1/logs/browser-error":                            "a browser's error line",
	"POST /api/v1/unusual-values/answer":                         "only the person who was asked, once",
	"/api/v1/debug/panic":                                        "registered only outside production",
}

// readsWithoutARecordRight are the reads that need no row, each with what it
// shows or what guards it instead (item 664.1).
var readsWithoutARecordRight = map[string]string{
	"GET /api/v1/setup/status":                "a count of what is set up, no record",
	"GET /api/v1/localization":                "formats for the page",
	"GET /api/v1/meta/field-formats":          "formats for the page",
	"GET /api/v1/meta/doctypes":               "the names of the record types, for the page",
	"GET /api/v1/doc/{doctype}/meta":          "the fields this role may see, per role",
	"GET /api/v1/system/environment":          "the banner of a test copy",
	"GET /api/v1/help/index":                  "the handbook",
	"GET /api/v1/help/search-index":           "the handbook",
	"GET /api/v1/help/article/{slug}":         "the handbook",
	"GET /api/v1/help/img/{name}":             "the handbook",
	"GET /api/v1/doc-find":                    "only record types the role may read (docReadable)",
	"GET /api/v1/guide/why":                   "only record types the role may read (docReadable)",
	"GET /api/v1/guide/catalog":               "the handbook",
	"GET /api/v1/guide/me":                    "own record",
	"GET /api/v1/hr/my-employee":              "own record",
	"GET /api/v1/hr/leave-balance":            "own record",
	"GET /api/v1/oms/views":                   "own record",
	"GET /api/v1/stickers/runs":               "own record",
	"GET /api/v1/uploads/{id}":                "own record",
	"GET /api/v1/reports/exports":             "own record",
	"GET /api/v1/reports/export/{id}":         "own record",
	"GET /api/v1/stock-age-inspections":       "the engine checks the role and store",
	"GET /api/v1/approval/pending":            "record types the role may read, plus what it sent or decides (scopePendingApprovals)",
	"GET /api/v1/reports/catalog":             "the engine asks each report's right",
	"GET /api/v1/reports/ask":                 "the engine asks each report's right",
	"GET /api/v1/reports/run/{id}":            "the engine asks each report's right",
	"GET /api/v1/reports/drilldown/{id}":      "the engine asks each report's right",
	"GET /api/v1/reports/schedules":           "own record; all with full access",
	"GET /api/v1/reports/runs/{id}":           "own record; all with full access",
	"GET /api/v1/dashboards/layouts":          "own and the role's tile lists; each tile's report asks its right",
	"GET /api/v1/dashboards/custom/{id}":      "own and shared tile lists (dashboardVisibleTo); each tile's data asks its right",
	"GET /api/v1/dashboards/home":             "own and shared tile lists (dashboardVisibleTo); each tile's data asks its right",
	"GET /api/v1/supplier-portal/orders":      "the supplier's own orders only",
	"GET /api/v1/supplier-portal/asns":        "the supplier's own orders only",
	"GET /api/v1/supplier-portal/bills":       "the supplier's own orders only",
	"GET /api/v1/supplier-portal/payments":    "the supplier's own orders only",
	"GET /api/v1/reason-codes":                "the list of reasons a form offers",
	"GET /api/v1/images/{id}/thumbnail":       "a product picture, shown on every screen",
	"GET /api/v1/images/{id}/file":            "a product picture, shown on every screen",
	"GET /api/v1/print/agent/certificate":     "this PC's certificate",
	"GET /api/v1/print/qz/certificate":        "this PC's certificate",
	"GET /api/v1/print/agent/printers":        "the printers a print can go to",
	"GET /api/v1/print/qz/printers":           "the printers a print can go to",
	"GET /api/v1/print/agent/assignments":     "the printers a print can go to",
	"GET /api/v1/print/qz/assignments":        "the printers a print can go to",
	"GET /api/v1/import/{doctype}/template":   "a column list with no record in it",
	"GET /api/v1/import/{doctype}/load-order": "a column list with no record in it",
	"GET /api/v1/master-codes/{doctype}":      "the next free code of a list, no record",
	"GET /api/v1/pos/session/current":         "the cashier's own open shift only",
	"GET /api/v1/stock-locations/txn-header":  "the stock locations of one transaction screen",
	"GET /api/v1/oms/tiles":                   "each tile is a report, and the engine asks its right",
	"GET /api/v1/pim/media/{id}/thumbnail":    "a product picture, shown in any report with a photo; the full pictures are open to everyone signed in",
}

// ownRecordRoutes: a person's sign-in and profile, and the store app, whose
// device is bound to one person and store.
var ownRecordRoutes = regexp.MustCompile(` /api/v1/(me|auth|store-app|import-batches)(/|$)`)

var roleCheck = regexp.MustCompile(`require(HRAdmin|SuperAdmin|AdminCap|AdminGate|Create|Update|Doctype|StoreManager|TreatmentAdmin|Import|Doc|Transfer|Any|Attach|Platform)\w*\(|hrPermitted|checkPermission|HasFullAccess|RoleMay|RoleReadsEveryRecord|IsSuperAdmin|routeAllowed`)

// Reads too since 664.1; the name stays the one release/guard-tests.txt lists.
func TestEveryActionRouteAsksForARight(t *testing.T) {
	bodies := map[string]string{}
	files, _ := filepath.Glob("*.go")
	funcBody := regexp.MustCompile(`(?ms)^func (\w+)\((?:[^\n]*\}$|.*?^})`)
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		text := strings.ReplaceAll(string(src), "\r\n", "\n")
		for _, m := range funcBody.FindAllStringSubmatch(text, -1) {
			bodies[m[1]] = m[0]
		}
	}
	passesRequest := regexp.MustCompile(`\b([a-z]\w+)\((?:w, r|r[,)]|[^()\n]*\)\(w, r\)|func\()`)
	var checks func(name string, depth int) bool
	checks = func(name string, depth int) bool {
		body := bodies[name]
		if roleCheck.MatchString(body) {
			return true
		}
		if depth == 2 {
			return false
		}
		for _, m := range passesRequest.FindAllStringSubmatch(body, -1) {
			// A store check says where a person works, not what they may do.
			if m[1] != name && !strings.Contains(m[1], "InScope") && !strings.Contains(m[1], "refuse") && checks(m[1], depth+1) {
				return true
			}
		}
		return false
	}

	src, err := os.ReadFile("routes.go")
	if err != nil {
		t.Fatal(err)
	}
	handlers := map[string]string{}
	handlerName := regexp.MustCompile(`\bhandle\w+`)
	for _, line := range strings.Split(string(src), "\n") {
		if m := routeLinePattern.FindStringSubmatch(line); m != nil {
			if names := handlerName.FindAllString(line, -1); len(names) > 0 {
				handlers[m[1]] = names[len(names)-1]
			} else {
				handlers[m[1]] = ""
			}
		}
	}
	if len(handlers) < 500 {
		t.Fatalf("only %d routes read from routes.go, so this test reads nothing", len(handlers))
	}
	restricted := map[string]bool{}
	for _, c := range restrictedCapabilities {
		restricted[c] = true
	}
	for pattern, handler := range handlers {
		c := routeCapabilities[pattern]
		if c.Level != LevelAuthenticated || restricted[c.Capability] ||
			routeRecordRights[pattern] != nil || routesWithoutARecordRight[pattern] != "" || readsWithoutARecordRight[pattern] != "" || ownRecordRoutes.MatchString(pattern) {
			continue
		}
		if !checks(handler, 0) {
			t.Errorf("%s (%s) asks only that someone is signed in: give it a row in routeRecordRights, or a reason in routesWithoutARecordRight (a read: readsWithoutARecordRight)", pattern, handler)
		}
	}
	for _, reasons := range []map[string]string{routesWithoutARecordRight, readsWithoutARecordRight} {
		for pattern := range reasons {
			if _, ok := handlers[pattern]; !ok {
				t.Errorf("%q has a reason here, but routes.go does not register it", pattern)
			}
			if routeRecordRights[pattern] != nil {
				t.Errorf("%q has both a row and a reason to have none", pattern)
			}
		}
	}

	rights := map[string]bool{} // and what the role page can tick
	for _, r := range engines.RoleRights() {
		rights[r.Key] = true
	}
	db.InitDB(testConnStr())
	for pattern, needs := range routeRecordRights {
		if _, ok := handlers[pattern]; !ok {
			t.Errorf("routeRecordRights names %q, which routes.go does not register", pattern)
		}
		for _, need := range needs {
			name, action, _ := strings.Cut(need, ":")
			if name == "right" {
				if !restricted[action] && !rights[action] {
					t.Errorf("%s: %q is not a right", pattern, action)
				}
				continue
			}
			var known bool
			if err := db.DB.QueryRow(`SELECT EXISTS (SELECT 1 FROM tenant_default.doctype_meta WHERE name = $1)`, name).Scan(&known); err != nil {
				t.Fatal(err)
			}
			if !known || (action != "read" && action != "create" && action != "update") {
				t.Errorf("%s: %q is not a record type with read, create or update", pattern, need)
			}
		}
	}
}

func TestACashierCannotDoAManagersStep(t *testing.T) {
	db.InitDB(testConnStr())
	previous := http.DefaultServeMux
	http.DefaultServeMux = http.NewServeMux()
	registerRoutes()
	mux := http.DefaultServeMux
	t.Cleanup(func() { http.DefaultServeMux = previous })
	tokens := map[string]string{}
	for _, role := range []string{engines.RoleCashier, engines.RoleStoreManager} {
		user, done := seedStage47User(t, role, "HO")
		t.Cleanup(done)
		tokens[role] = stage47Token(user, role, "HO")
	}
	refused := func(role, method, path string) bool {
		// An empty body: past the role check it is refused for its fields, so
		// nothing is written.
		return doRequestFromIP(t, mux.ServeHTTP, method, path, tokens[role], map[string]interface{}{}, mfaTestIP()).Code == http.StatusForbidden
	}
	for _, c := range [][2]string{
		{"POST", "/api/v1/orders/none/cancel"},
		{"POST", "/api/v1/marketplace/sku-mappings"},
		{"POST", "/api/v1/oms/gate-passes/none/issue"},
		{"POST", "/api/v1/wms/hold/place"},
		{"POST", "/api/v1/wms/facility/copy"},
		{"POST", "/api/v1/wms/physical-inventory/start"},
		{"POST", "/api/v1/crm/loyalty-tier-rules"},
	} {
		if !refused(engines.RoleCashier, c[0], c[1]) {
			t.Errorf("a cashier reached %s %s", c[0], c[1])
		}
		if refused(engines.RoleStoreManager, c[0], c[1]) {
			t.Errorf("a store manager was refused %s %s", c[0], c[1])
		}
	}
	for _, path := range []string{"/api/v1/meta/doctypes"} {
		for role := range tokens {
			if !refused(role, "POST", path) {
				t.Errorf("%s reached POST %s, which changes a record type for everyone", role, path)
			}
		}
	}
	// What a till does all day still works for the cashier.
	if refused(engines.RoleCashier, "POST", "/api/v1/pos/quote") {
		t.Error("a cashier was refused the till's price")
	}
}

// Item 664.1: a list answers only a role that may read the record it shows,
// and the screens a role works on every day still open.
func TestAReadAsksForTheRecordItShows(t *testing.T) {
	db.InitDB(testConnStr())
	previous := http.DefaultServeMux
	http.DefaultServeMux = http.NewServeMux()
	registerRoutes()
	mux := http.DefaultServeMux
	t.Cleanup(func() { http.DefaultServeMux = previous })
	reads := []struct {
		path             string
		refused, allowed []string
	}{
		{"/api/v1/finance/tds/due", []string{engines.RoleCashier}, []string{"Accountant", engines.RoleStoreManager}},
		{"/api/v1/finance/bank-reconciliation/workbench", []string{engines.RoleCashier}, []string{"Accountant"}},
		{"/api/v1/finance/set-off/suggestions", []string{engines.RoleCashier}, []string{"Accountant"}},
		{"/api/v1/integration/logs", []string{engines.RoleCashier, "Accountant", engines.RoleStoreManager}, nil},
		{"/api/v1/print/agent/log", []string{engines.RoleCashier, "Accountant", engines.RoleStoreManager}, nil},
		{"/api/v1/pinelabs/credentials", []string{engines.RoleCashier, "Accountant", engines.RoleStoreManager}, nil},
		{"/api/v1/pim/media", []string{engines.RoleCashier, "Accountant"}, []string{engines.RoleStoreManager}},
		{"/api/v1/marketplace/connectors", []string{engines.RoleCashier, "Accountant"}, []string{engines.RoleStoreManager}},
		{"/api/v1/wms/lpn/contents?lpn=none", []string{"Accountant"}, []string{engines.RoleStoreManager}},
		{"/api/v1/pos/session/summary?session_id=none", []string{engines.RolePrivacyApprover}, []string{engines.RoleCashier, engines.RoleStoreManager}},
		{"/api/v1/pos/bills", []string{engines.RolePrivacyApprover}, []string{engines.RoleCashier, engines.RoleStoreManager}},
		{"/api/v1/pim/taxonomy-history/ItemType/none", []string{engines.RolePrivacyApprover}, []string{engines.RoleStoreManager}},
		// No record in these: everyone signed in has them.
		{"/api/v1/help/index", nil, []string{engines.RoleCashier, "Accountant", engines.RolePrivacyApprover}},
		{"/api/v1/meta/field-formats", nil, []string{engines.RoleCashier, "Accountant", engines.RolePrivacyApprover}},
	}
	for _, role := range []string{engines.RoleCashier, engines.RoleStoreManager, "Accountant", engines.RolePrivacyApprover} {
		user, done := seedStage47User(t, role, "HO")
		t.Cleanup(done)
		token := stage47Token(user, role, "HO")
		for _, c := range reads {
			refuse := slices.Contains(c.refused, role)
			if !refuse && !slices.Contains(c.allowed, role) {
				continue
			}
			got := doRequestFromIP(t, mux.ServeHTTP, "GET", c.path, token, nil, mfaTestIP())
			if (got.Code == http.StatusForbidden) != refuse {
				t.Errorf("%s reading %s: %d %.120s, want refused = %v", role, c.path, got.Code, got.Body.String(), refuse)
			}
		}
	}
}

// A key runs as its owner, so it does no more than the owner may: a key call re-enters the handlers
// without passing apiMiddleware, and so skipped the record right until 664.3.
func TestAnAPIKeyDoesOnlyWhatItsOwnerMay(t *testing.T) {
	db.InitDB(testConnStr())
	const cancel = "POST /api/v1/orders/{id}/cancel"
	for role, want := range map[string]bool{"Accountant": false, engines.RoleStoreManager: true} {
		if ok, _, _ := routeAllowed("default", cancel, role); !ok {
			t.Fatalf("%s is refused before the record right is asked: pick another route", role)
		}
		owner, done := seedStage47User(t, role, "HO")
		t.Cleanup(done)
		r := httptest.NewRequest(http.MethodPost, "/api/public/v1/actions/oms/order-cancel", nil)
		r.Header.Set("Resolved-Tenant-ID", "default")
		r = r.WithContext(context.WithValue(r.Context(), publicAPICallKey{}, &publicAPICall{
			Credential: &engines.APICredential{Scopes: []string{"oms:write"}},
			Access:     &engines.APIKeyAccess{OwnerUserID: owner},
		}))
		list := httptest.NewRecorder()
		handlePublicActions(list, r)
		if got := strings.Contains(list.Body.String(), "order-cancel"); got != want {
			t.Errorf("a key owned by a %s lists order-cancel = %v, want %v (%.200s)", role, got, want, list.Body.String())
		}
		rec := httptest.NewRecorder()
		if _, ok := asKeyOwner(rec, r, cancel); ok != want {
			t.Errorf("a key owned by a %s cancelling an order: allowed = %v, want %v (%d %.120s)", role, ok, want, rec.Code, rec.Body.String())
		}
	}
}

func TestAnExtensionTokenReadsOnlyItsRecordType(t *testing.T) {
	db.InitDB(testConnStr())
	previous := http.DefaultServeMux
	http.DefaultServeMux = http.NewServeMux()
	registerRoutes()
	mux := http.DefaultServeMux
	t.Cleanup(func() { http.DefaultServeMux = previous })
	token := engines.SignExtensionToken("default", "Item", time.Hour)
	if got := doRequestFromIP(t, mux.ServeHTTP, "GET", "/api/v1/doc/Item?limit=1", token, nil, mfaTestIP()); got.Code != http.StatusOK {
		t.Fatalf("its own record type: %d %s", got.Code, got.Body.String())
	}
	for _, c := range [][2]string{
		{"GET", "/api/v1/doc/Customer?limit=1"},
		{"GET", "/api/v1/integration/logs"},
		{"GET", "/api/v1/logs/audit"},
		{"GET", "/api/v1/admin/users"},
		{"GET", "/api/v1/reports/catalog"},
		{"GET", "/api/v1/finance/periods"},
		{"POST", "/api/v1/marketplace/sku-mappings"},
		{"POST", "/api/v1/orders/none/cancel"},
		{"POST", "/api/v1/wms/putaway"},
	} {
		if got := doRequestFromIP(t, mux.ServeHTTP, c[0], c[1], token, map[string]interface{}{}, mfaTestIP()); got.Code != http.StatusForbidden && got.Code != http.StatusNotFound {
			t.Errorf("an extension token for Item reached %s %s: %d %.150s", c[0], c[1], got.Code, got.Body.String())
		}
	}
}
