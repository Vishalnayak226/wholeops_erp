package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"wholeops_erp/db"
	"wholeops_erp/engines"
)

// Stage 49.3.6 over HTTP: the Roles screen's save endpoint previews on
// request, and a real save returns the change id and the dangerous grants it
// gave, with the evidence row written.
func TestStage4936RolePermissionsPreviewAndEvidence(t *testing.T) {
	db.InitDB(testConnStr())
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/admin/role-permissions", apiMiddleware(handleRolePermissions))
	adminID, cleanupAdmin := seedStage47User(t, engines.RoleSuperAdmin, "")
	t.Cleanup(cleanupAdmin)
	token := stage47Token(adminID, engines.RoleSuperAdmin, "")
	role := fmt.Sprintf("QA HTTP %d", time.Now().UnixNano()%1_000_000_000)
	t.Cleanup(func() {
		db.DB.Exec(`DELETE FROM tenant_default.role_permissions WHERE role = $1`, role)
		db.DB.Exec(`DELETE FROM tenant_default.role_grant_changes WHERE role = $1`, role)
	})
	body := map[string]interface{}{
		"role":    role,
		"grants":  []map[string]interface{}{{"doctype_name": "PaymentProposal", "allow_read": true, "allow_create": true, "allow_update": true}},
		"reason":  "covering the payables clerk",
		"preview": true,
	}
	ip := mfaTestIP()

	rec := doRequestFromIP(t, mux.ServeHTTP, "POST", "/api/v1/admin/role-permissions", token, body, ip)
	if rec.Code != http.StatusOK {
		t.Fatalf("preview: %d %s", rec.Code, rec.Body.String())
	}
	var preview struct {
		Status  string `json:"status"`
		Preview struct {
			HighRisk        bool                     `json:"high_risk"`
			DangerousGained []engines.DangerousGrant `json:"dangerous_gained"`
		} `json:"preview"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &preview); err != nil || preview.Status != "preview" || !preview.Preview.HighRisk {
		t.Fatalf("preview body %s (%v)", rec.Body.String(), err)
	}
	var n int
	db.DB.QueryRow(`SELECT count(*) FROM tenant_default.role_permissions WHERE role = $1`, role).Scan(&n)
	if n != 0 {
		t.Fatalf("a preview saved %d grant(s)", n)
	}

	body["preview"] = false
	rec = doRequestFromIP(t, mux.ServeHTTP, "POST", "/api/v1/admin/role-permissions", token, body, ip)
	if rec.Code != http.StatusOK {
		t.Fatalf("save: %d %s", rec.Code, rec.Body.String())
	}
	var saved struct {
		Status          string                   `json:"status"`
		ChangeID        string                   `json:"change_id"`
		HighRisk        bool                     `json:"high_risk"`
		DangerousGained []engines.DangerousGrant `json:"dangerous_gained"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &saved); err != nil || saved.Status != "success" || saved.ChangeID == "" ||
		!saved.HighRisk || len(saved.DangerousGained) != 1 || saved.DangerousGained[0].Doctype != "PaymentProposal" {
		t.Fatalf("save body %s (%v)", rec.Body.String(), err)
	}
	var reason, changedBy string
	if err := db.DB.QueryRow(`SELECT reason, changed_by FROM tenant_default.role_grant_changes WHERE id = $1`, saved.ChangeID).Scan(&reason, &changedBy); err != nil {
		t.Fatalf("evidence row: %v", err)
	}
	if reason != "covering the payables clerk" || changedBy != adminID {
		t.Fatalf("evidence reason=%q changed_by=%q", reason, changedBy)
	}
	if err := engines.VerifyRoleGrantChangeEvidence("default", saved.ChangeID); err != nil {
		t.Fatalf("evidence: %v", err)
	}
}

// Stage 49.3.6 over HTTP: the role's change history lists a saved change,
// the rollback route undoes it (a reason is required), and a store-access
// save previews on request and records its evidence.
func TestStage4936HistoryRollbackAndStoreEvidenceOverHTTP(t *testing.T) {
	db.InitDB(testConnStr())
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/admin/role-permissions", apiMiddleware(handleRolePermissions))
	mux.HandleFunc("GET /api/v1/admin/role-permissions/changes", apiMiddleware(handleRoleGrantChanges))
	mux.HandleFunc("POST /api/v1/admin/role-permissions/rollback", apiMiddleware(handleRoleGrantRollback))
	mux.HandleFunc("POST /api/v1/admin/roles/stores", apiMiddleware(handleRoleStores))
	adminID, cleanupAdmin := seedStage47User(t, engines.RoleSuperAdmin, "")
	t.Cleanup(cleanupAdmin)
	token := stage47Token(adminID, engines.RoleSuperAdmin, "")
	role := fmt.Sprintf("QA Hist %d", time.Now().UnixNano()%1_000_000_000)
	t.Cleanup(func() {
		db.DB.Exec(`DELETE FROM tenant_default.role_permissions WHERE role = $1`, role)
		db.DB.Exec(`DELETE FROM tenant_default.role_grant_changes WHERE role = $1`, role)
		db.DB.Exec(`DELETE FROM tenant_default.role_store_access WHERE role = $1`, role)
		db.DB.Exec(`DELETE FROM tenant_default.store_access_changes WHERE subject = $1`, role)
	})
	ip := mfaTestIP()
	rec := doRequestFromIP(t, mux.ServeHTTP, "POST", "/api/v1/admin/role-permissions", token, map[string]interface{}{
		"role": role, "reason": "cover for leave",
		"grants": []map[string]interface{}{{"doctype_name": "Item", "allow_read": true, "allow_create": true}},
	}, ip)
	var saved struct {
		ChangeID string `json:"change_id"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &saved) != nil || saved.ChangeID == "" {
		t.Fatalf("save: %d %s", rec.Code, rec.Body.String())
	}
	rec = doRequestFromIP(t, mux.ServeHTTP, "GET", "/api/v1/admin/role-permissions/changes?role="+url.QueryEscape(role), token, nil, ip)
	var hist struct {
		Changes []engines.RoleGrantChangeRow `json:"changes"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &hist) != nil || len(hist.Changes) != 1 ||
		hist.Changes[0].ID != saved.ChangeID || hist.Changes[0].Reason != "cover for leave" {
		t.Fatalf("history: %d %s", rec.Code, rec.Body.String())
	}
	rec = doRequestFromIP(t, mux.ServeHTTP, "POST", "/api/v1/admin/role-permissions/rollback", token, map[string]interface{}{"change_id": saved.ChangeID, "reason": "x"}, ip)
	if rec.Code == http.StatusOK {
		t.Fatalf("a rollback without a reason must be refused: %s", rec.Body.String())
	}
	rec = doRequestFromIP(t, mux.ServeHTTP, "POST", "/api/v1/admin/role-permissions/rollback", token, map[string]interface{}{"change_id": saved.ChangeID, "reason": "granted by mistake"}, ip)
	if rec.Code != http.StatusOK {
		t.Fatalf("rollback: %d %s", rec.Code, rec.Body.String())
	}
	rec = doRequestFromIP(t, mux.ServeHTTP, "GET", "/api/v1/admin/role-permissions/changes?role="+url.QueryEscape(role), token, nil, ip)
	_ = json.Unmarshal(rec.Body.Bytes(), &hist)
	if len(hist.Changes) != 2 || hist.Changes[1].RolledBackBy == "" || hist.Changes[0].RollbackOf != saved.ChangeID {
		t.Fatalf("history after rollback: %s", rec.Body.String())
	}

	// Store access: preview saves nothing, a real save returns its change id.
	body := map[string]interface{}{"role": role, "access": "All", "reason": "area cover", "preview": true}
	rec = doRequestFromIP(t, mux.ServeHTTP, "POST", "/api/v1/admin/roles/stores", token, body, ip)
	var n int
	db.DB.QueryRow(`SELECT count(*) FROM tenant_default.role_store_access WHERE role = $1`, role).Scan(&n)
	if rec.Code != http.StatusOK || n != 0 || !strings.Contains(rec.Body.String(), `"widened":true`) {
		t.Fatalf("store preview: %d %s (rows %d)", rec.Code, rec.Body.String(), n)
	}
	body["preview"] = false
	rec = doRequestFromIP(t, mux.ServeHTTP, "POST", "/api/v1/admin/roles/stores", token, body, ip)
	var st struct {
		ChangeID string `json:"change_id"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &st) != nil || st.ChangeID == "" {
		t.Fatalf("store save: %d %s", rec.Code, rec.Body.String())
	}
	if err := engines.VerifyStoreAccessChangeEvidence("default", st.ChangeID); err != nil {
		t.Fatalf("store evidence: %v", err)
	}
}

// 609.1: a role's holder learns of a grant change without a reload. Every
// reply carries X-ERP-Access; an idle tab's ?since=<stamp> gets a tiny
// "unchanged" answer until a save that changes something moves the stamp, and
// then the full permissions with the new grant. A save that changes nothing,
// and another client's change, leave it alone.
func TestRoleAccessStampFollowsAGrantChange(t *testing.T) {
	db.InitDB(testConnStr())
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/admin/role-permissions", apiMiddleware(handleRolePermissions))
	mux.HandleFunc("GET /api/v1/me/permissions", apiMiddleware(handleMyPermissions))
	adminID, cleanupAdmin := seedStage47User(t, engines.RoleSuperAdmin, "")
	t.Cleanup(cleanupAdmin)
	adminToken := stage47Token(adminID, engines.RoleSuperAdmin, "")
	role := fmt.Sprintf("QA Stamp %d", time.Now().UnixNano()%1_000_000_000)
	holderID, cleanupHolder := seedStage47User(t, role, "")
	t.Cleanup(cleanupHolder)
	holderToken := stage47Token(holderID, role, "")
	t.Cleanup(func() {
		db.DB.Exec(`DELETE FROM tenant_default.role_permissions WHERE role = $1`, role)
		db.DB.Exec(`DELETE FROM tenant_default.role_grant_changes WHERE role = $1`, role)
	})
	ip := mfaTestIP()
	ask := func(path string) (string, string) {
		rec := doRequestFromIP(t, mux.ServeHTTP, "GET", path, holderToken, nil, ip)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: %d %s", path, rec.Code, rec.Body.String())
		}
		return rec.Header().Get("X-ERP-Access"), rec.Body.String()
	}
	save := func(read bool) {
		rec := doRequestFromIP(t, mux.ServeHTTP, "POST", "/api/v1/admin/role-permissions", adminToken, map[string]interface{}{
			"role": role, "grants": []map[string]interface{}{{"doctype_name": "Item", "allow_read": read}},
		}, ip)
		if rec.Code != http.StatusOK {
			t.Fatalf("save: %d %s", rec.Code, rec.Body.String())
		}
	}
	otherBefore := engines.RoleAccessStamp("qa-other-client", role)

	stamp, body := ask("/api/v1/me/permissions")
	if stamp == "" || strings.Contains(body, `"Item"`) {
		t.Fatalf("first answer: stamp %q body %s", stamp, body)
	}
	if again, body := ask("/api/v1/me/permissions?since=" + url.QueryEscape(stamp)); again != stamp || body != "{\"unchanged\":true}\n" {
		t.Fatalf("idle check before a change: stamp %q body %s", again, body)
	}

	save(true)
	moved, body := ask("/api/v1/me/permissions?since=" + url.QueryEscape(stamp))
	if moved == stamp || !strings.Contains(body, `"Item"`) {
		t.Fatalf("after the grant: stamp %q (was %q) body %s", moved, stamp, body)
	}
	save(true) // the same ticks again: nothing changed
	if same, body := ask("/api/v1/me/permissions?since=" + url.QueryEscape(moved)); same != moved || !strings.Contains(body, "unchanged") {
		t.Fatalf("a save that changes nothing moved the stamp: %q -> %q %s", moved, same, body)
	}
	save(false) // unticked: the holder's next answer drops it
	if gone, body := ask("/api/v1/me/permissions?since=" + url.QueryEscape(moved)); gone == moved || strings.Contains(body, `"Item"`) {
		t.Fatalf("after unticking: stamp %q body %s", gone, body)
	}
	if engines.RoleAccessStamp("qa-other-client", role) != otherBefore {
		t.Fatal("another client's stamp moved")
	}
}

// 617.3 over HTTP: a role given one screen gets through that screen's routes on
// this client alone, its own permissions say what is only lent, and the role
// page lists screens, rights and reports.
func TestRoleAccessTicksOverHTTP(t *testing.T) {
	db.InitDB(testConnStr())
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/admin/role-permissions", apiMiddleware(handleRolePermissions))
	mux.HandleFunc("GET /api/v1/admin/role-permissions", apiMiddleware(handleRolePermissions))
	mux.HandleFunc("GET /api/v1/admin/roles/access", apiMiddleware(handleRoleAccess))
	mux.HandleFunc("GET /api/v1/me/permissions", apiMiddleware(handleMyPermissions))
	adminID, cleanupAdmin := seedStage47User(t, engines.RoleSuperAdmin, "")
	t.Cleanup(cleanupAdmin)
	admin := stage47Token(adminID, engines.RoleSuperAdmin, "")
	role := fmt.Sprintf("QA Screen %d", time.Now().UnixNano()%1_000_000_000)
	t.Cleanup(func() {
		db.DB.Exec(`DELETE FROM tenant_default.role_access WHERE role = $1`, role)
		db.DB.Exec(`DELETE FROM tenant_default.role_grant_changes WHERE role = $1`, role)
	})
	userID, cleanupUser := seedStage47User(t, role, "")
	t.Cleanup(cleanupUser)
	user := stage47Token(userID, role, "")
	ip := mfaTestIP()
	const statements = "GET /api/v1/finance/trial-balance"
	if ok, _, found := routeAllowed("default", statements, role); ok || !found {
		t.Fatalf("a new role reaches %s (known route: %v)", statements, found)
	}

	rec := doRequestFromIP(t, mux.ServeHTTP, "POST", "/api/v1/admin/role-permissions", admin, map[string]interface{}{"role": role,
		"grants": []map[string]interface{}{{"doctype_name": "screen:menu-finance-trial-balance", "allow_read": true},
			{"doctype_name": "screen:menu-grn", "allow_read": true, "allow_update": true}, {"doctype_name": "screen:menu-assets", "allow_read": true},
			{"doctype_name": "screen:menu-reports", "refused": true}}}, ip)
	if rec.Code != http.StatusOK {
		t.Fatalf("save: %d %s", rec.Code, rec.Body.String())
	}
	if ok, _, _ := routeAllowed("default", statements, role); !ok {
		t.Fatal("the ticked screen's route is refused")
	}
	if ok, _, _ := routeAllowed("default", "GET /api/v1/reports/sales-register", role); ok {
		t.Fatal("the Trial Balance screen opened another finance statement")
	}
	if ok, _, _ := routeAllowed("some-other-client", statements, role); ok {
		t.Fatal("the tick works on another client")
	}

	rec = doRequestFromIP(t, mux.ServeHTTP, "GET", "/api/v1/me/permissions", user, nil, ip)
	var mine struct {
		Doctypes, Update, Capabilities []string
		Access                         struct {
			Screens    map[string]bool `json:"screens"`
			LentReads  []string        `json:"lent_reads"`
			LentRights []string        `json:"lent_rights"`
		}
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &mine); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("my permissions: %d %s", rec.Code, rec.Body.String())
	}
	has := func(list []string, want string) bool {
		return strings.Contains(","+strings.Join(list, ",")+",", ","+want+",")
	}
	if !has(mine.Doctypes, "GRN") || !has(mine.Update, "GRN") || !has(mine.Access.LentReads, "GRN") || !has(mine.Capabilities, "assets.manage") || has(mine.Capabilities, "finance.statements") ||
		!has(mine.Access.LentRights, "assets.manage") || !mine.Access.Screens["menu-grn"] || mine.Access.Screens["menu-reports"] {
		t.Fatalf("my permissions do not carry the ticks: %s", rec.Body.String())
	}

	rec = doRequestFromIP(t, mux.ServeHTTP, "GET", "/api/v1/admin/role-permissions", admin, nil, ip)
	if !strings.Contains(rec.Body.String(), `"screen:menu-grn"`) {
		t.Fatal("the role page is not sent the stored ticks")
	}
	rec = doRequestFromIP(t, mux.ServeHTTP, "GET", "/api/v1/admin/roles/access?role="+url.QueryEscape(role), admin, nil, ip)
	var page struct {
		Screens map[string]engines.RoleScreen `json:"screens"`
		Rights  []engines.RoleRight           `json:"rights"`
		Reports []engines.RoleReport          `json:"reports"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil || len(page.Screens) < 150 || len(page.Rights) == 0 || len(page.Reports) < 100 {
		t.Fatalf("role page: %d, %d screens, %d rights, %d reports (%v)", rec.Code, len(page.Screens), len(page.Rights), len(page.Reports), err)
	}
	if rec = doRequestFromIP(t, mux.ServeHTTP, "GET", "/api/v1/admin/roles/access?role=x", user, nil, ip); rec.Code != http.StatusForbidden {
		t.Fatalf("a plain role reads the role page: %d", rec.Code)
	}
}

// TestLentRoutesAreReal: every route a screen lends by name exists and is held
// back by a right of its own or by the record it shows (664.1). A renamed route would leave its screen empty for
// a role given that screen alone.
func TestLentRoutesAreReal(t *testing.T) {
	n := 0
	for id, s := range engines.RoleScreens() {
		for _, pattern := range s.Routes {
			n++
			c, ok := routeCapabilities[pattern]
			_, restricted := capabilityRoleAllowlist[c.Capability]
			if !ok || c.Level != LevelAuthenticated || !restricted && routeRecordRights[pattern] == nil {
				t.Errorf("%s lends %s, which is not a route held back by a right or a record (%+v)", id, pattern, c)
			}
		}
	}
	if n == 0 {
		t.Fatal("no screen lends a route: the test no longer reads them")
	}
}
