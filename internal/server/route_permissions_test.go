package server

// Item 660.11: every route that changes something asks what the role may do,
// not only whether someone is signed in. Item 660.12: an extension's token
// reads the one record type it was made for, and reaches nothing else.

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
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

// ownRecordRoutes: a person's sign-in and profile, and the store app, whose
// device is bound to one person and store.
var ownRecordRoutes = regexp.MustCompile(` /api/v1/(me|auth|store-app|import-batches)(/|$)`)

var roleCheck = regexp.MustCompile(`require(HRAdmin|SuperAdmin|AdminCap|AdminGate|Create|Update|Doctype|StoreManager|TreatmentAdmin|Import|Doc|Transfer|Any|Attach|Platform)\w*\(|hrPermitted|checkPermission|HasFullAccess|RoleMay|IsSuperAdmin|routeAllowed`)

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
		if strings.HasPrefix(pattern, "GET ") || c.Level != LevelAuthenticated || restricted[c.Capability] ||
			routeRecordRights[pattern] != nil || routesWithoutARecordRight[pattern] != "" || ownRecordRoutes.MatchString(pattern) {
			continue
		}
		if !checks(handler, 0) {
			t.Errorf("%s (%s) asks only that someone is signed in: give it a row in routeRecordRights, or a reason in routesWithoutARecordRight", pattern, handler)
		}
	}
	for pattern := range routesWithoutARecordRight {
		if _, ok := handlers[pattern]; !ok {
			t.Errorf("routesWithoutARecordRight names %q, which routes.go does not register", pattern)
		}
	}

	db.InitDB(testConnStr())
	for pattern, needs := range routeRecordRights {
		if _, ok := handlers[pattern]; !ok {
			t.Errorf("routeRecordRights names %q, which routes.go does not register", pattern)
		}
		for _, need := range needs {
			name, action, _ := strings.Cut(need, ":")
			if name == "right" {
				if !restricted[action] {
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
