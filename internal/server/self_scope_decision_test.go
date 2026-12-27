package server

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"wholeops_erp/db"
	"wholeops_erp/engines"
)

// 686.4: leave has no approval rule, so a plain save decides it. Whoever sees
// only their own records may not save their own request as approved, nor change
// leave already approved; their manager decides it. The screens learn this
// from own_only and from the statuses the form leaves out.
func TestNoOneApprovesTheirOwnLeave(t *testing.T) {
	db.InitDB(testConnStr())
	const role = "Employee Self-Service"
	staff, dropStaff := seedStage47User(t, role, "HO")
	defer dropStaff()
	manager, dropManager := seedStage47User(t, engines.RoleStoreManager, "HO")
	defer dropManager()
	clean := func() {
		db.DB.Exec(`DELETE FROM tenant_default.documents WHERE id LIKE 'T686-%' OR data->>'code' LIKE 'T686-%'`)
	}
	clean()
	defer clean()
	res, err := db.DB.Exec(`INSERT INTO tenant_default.role_permissions (role, doctype_name, allow_read, allow_create, allow_update, allow_delete)
		VALUES ($1, 'Leave', TRUE, TRUE, TRUE, FALSE) ON CONFLICT (role, doctype_name) DO NOTHING`, role)
	if err != nil {
		t.Fatal(err)
	}
	if added, _ := res.RowsAffected(); added == 1 {
		defer db.DB.Exec(`DELETE FROM tenant_default.role_permissions WHERE role = $1 AND doctype_name = 'Leave'`, role)
	}
	leave := func(id, employee, day, status string) map[string]interface{} {
		return map[string]interface{}{"code": id, "employee_id": employee, "leave_type": "Casual", "from_date": day, "to_date": day, "days": 1, "status": status}
	}
	seed := func(id, doctype, status string, data map[string]interface{}) {
		t.Helper()
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec(`INSERT INTO tenant_default.documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, $4, 'admin')`, id, doctype, raw, status); err != nil {
			t.Fatalf("seed %s: %v", id, err)
		}
	}
	seed("T686-EMP", "Employee", "Active", map[string]interface{}{"code": "T686-EMP", "name": "T686 Staff", "user_id": staff, "manager": "T686-MGR", "location": "HO"})
	seed("T686-MGR", "Employee", "Active", map[string]interface{}{"code": "T686-MGR", "name": "T686 Manager", "user_id": manager, "location": "HO"})
	seed("T686-ASKED", "Leave", "Applied", leave("T686-ASKED", "T686-EMP", "2031-05-01", "Applied"))
	seed("T686-GIVEN", "Leave", "Approved", leave("T686-GIVEN", "T686-EMP", "2031-05-02", "Approved"))
	seed("T686-MINE", "Leave", "Applied", leave("T686-MINE", "T686-MGR", "2031-05-03", "Applied"))

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/doc/{doctype}", apiMiddleware(handleGenericDoc))
	mux.HandleFunc("/api/v1/doc/{doctype}/{id}", apiMiddleware(handleGenericDoc))
	mux.HandleFunc("GET /api/v1/doc/{doctype}/meta", apiMiddleware(handleGetDocTypeMeta))
	mux.HandleFunc("GET /api/v1/me/permissions", apiMiddleware(handleMyPermissions))
	tokens := map[string]string{"staff": stage47Token(staff, role, "HO"), "manager": stage47Token(manager, engines.RoleStoreManager, "HO")}
	save := func(what, who, path string, body map[string]interface{}, want int) {
		t.Helper()
		rec := doRequest(t, mux.ServeHTTP, http.MethodPost, "/api/v1/doc/Leave"+path, tokens[who], body)
		var answer struct {
			Code string `json:"code"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &answer)
		if rec.Code != want || want == http.StatusUnprocessableEntity && answer.Code != "GLOBAL-0019" {
			t.Errorf("%s: %d %.300s, want %d", what, rec.Code, rec.Body.String(), want)
		}
	}
	stored := func(id, want string) {
		t.Helper()
		var got string
		_ = db.DB.QueryRow(`SELECT status || ' ' || (data->>'from_date') FROM tenant_default.documents WHERE id = $1`, id).Scan(&got)
		if got != want {
			t.Errorf("%s is stored as %q, want %q", id, got, want)
		}
	}

	save("their own leave added as approved", "staff", "", leave("T686-NEW", "T686-EMP", "2031-05-04", "Approved"), http.StatusUnprocessableEntity)
	save("their own leave approved", "staff", "/T686-ASKED", leave("T686-ASKED", "T686-EMP", "2031-05-01", "Approved"), http.StatusUnprocessableEntity)
	save("the dates of approved leave changed", "staff", "/T686-GIVEN", leave("T686-GIVEN", "T686-EMP", "2031-06-02", "Approved"), http.StatusUnprocessableEntity)
	stored("T686-ASKED", "Applied 2031-05-01")
	stored("T686-GIVEN", "Approved 2031-05-02")
	save("their own request changed", "staff", "/T686-ASKED", leave("T686-ASKED", "T686-EMP", "2031-05-05", "Applied"), http.StatusOK)

	if err := engines.SetSetting("default", engines.SettingManagerTeamScope, "true", "test"); err != nil {
		t.Fatal(err)
	}
	defer engines.SetSetting("default", engines.SettingManagerTeamScope, "false", "test")
	save("a team manager's own leave approved", "manager", "/T686-MINE", leave("T686-MINE", "T686-MGR", "2031-05-03", "Approved"), http.StatusUnprocessableEntity)
	save("a report's leave approved", "manager", "/T686-ASKED", leave("T686-ASKED", "T686-EMP", "2031-05-05", "Approved"), http.StatusOK)
	stored("T686-MINE", "Applied 2031-05-03")
	stored("T686-ASKED", "Approved 2031-05-05")
	if err := engines.SetSetting("default", engines.SettingManagerTeamScope, "false", "test"); err != nil {
		t.Fatal(err)
	}

	for who, own := range map[string]string{"staff": engines.ReachOwn, "manager": ""} {
		var mine struct {
			OwnOnly map[string]string `json:"own_only"`
		}
		rec := doRequest(t, mux.ServeHTTP, http.MethodGet, "/api/v1/me/permissions", tokens[who], nil)
		if err := json.Unmarshal(rec.Body.Bytes(), &mine); err != nil {
			t.Fatal(err)
		}
		if mine.OwnOnly["Leave"] != own {
			t.Errorf("own_only for %s: %v, want Leave %q", who, mine.OwnOnly, own)
		}
		var fields []engines.FieldMeta
		rec = doRequest(t, mux.ServeHTTP, http.MethodGet, "/api/v1/doc/Leave/meta", tokens[who], nil)
		if err := json.Unmarshal(rec.Body.Bytes(), &fields); err != nil {
			t.Fatalf("%v: %.200s", err, rec.Body.String())
		}
		for _, f := range fields {
			if f.Fieldname == "status" && slices.Contains(f.ApprovalOnly, "Approved") != (own != "") {
				t.Errorf("the leave form keeps %v from %s", f.ApprovalOnly, who)
			}
		}
	}
}
