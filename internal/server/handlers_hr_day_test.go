package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"wholeops_erp/db"
	"wholeops_erp/engines"
)

// 562.2 and 562.9: a whole store's day and a week of shifts are saved through
// the normal record save - numbered, checked against the same rules, once per
// person however often it is pressed - and one refused person never stops the
// rest.
func TestDayAndRosterSaveThroughTheRecordSave(t *testing.T) {
	db.InitDB(testConnStr())
	suffix := fmt.Sprintf("%d", time.Now().UnixNano()%1_000_000_000)
	tenantID, schema := "hrday"+suffix, "tenant_hrday"+suffix
	defer func() {
		db.DB.Exec("DROP SCHEMA IF EXISTS " + schema + " CASCADE")
		db.DB.Exec(`DELETE FROM public.tenants WHERE tenant_id = $1`, tenantID)
		db.DB.Exec(`DELETE FROM public.tenant_lifecycle_events WHERE tenant_id = $1`, tenantID)
		engines.InvalidateTenantLifecycleCache(tenantID)
	}()
	if _, err := engines.ProvisionTenantSchema(tenantID, schema, "0.1.0-test"); err != nil {
		t.Fatalf("ProvisionTenantSchema: %v", err)
	}
	insert := func(id, doctype string, data map[string]interface{}) {
		t.Helper()
		data["code"], data["status"] = id, "Active"
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec(`INSERT INTO `+schema+`.documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, 'Active', 'hr-1')`, id, doctype, string(raw)); err != nil {
			t.Fatal(err)
		}
	}
	insert("S1", "Location", map[string]interface{}{"name": "Store one", "type": "Store"})
	insert("DAY", "Shift", map[string]interface{}{"name": "Day", "start_time": "10:00", "end_time": "19:00"})
	for id, name := range map[string]string{"E1": "Asha", "E2": "Bala", "E3": "Chitra"} {
		insert(id, "Employee", map[string]interface{}{"name": name, "location": "S1"})
	}
	press := func(h http.HandlerFunc, body string) engines.BulkOutcome {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, "/api/v1/hr/test", strings.NewReader(body))
		for k, v := range map[string]string{"Tenant-ID": tenantID, "User-ID": "hr-1", "Username": "hr-1", "Role": "Super Admin", "Location": "S1"} {
			r.Header.Set("Resolved-"+k, v)
		}
		w := httptest.NewRecorder()
		h(w, r)
		var out engines.BulkOutcome
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || w.Code != http.StatusOK {
			t.Fatalf("%d %s", w.Code, w.Body.String())
		}
		return out
	}
	rows := func(doctype, field string) string {
		t.Helper()
		var s string
		if err := db.DB.QueryRow(`SELECT COALESCE(string_agg((data->>'employee_id') || ' ' || COALESCE(data->>'`+field+`', ''), ', ' ORDER BY data->>'employee_id', data->>'date'), '')
			FROM `+schema+`.documents WHERE doctype = $1 AND deleted_at IS NULL`, doctype).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}

	day := `{"date":"2026-06-02","location":"S1","marks":{"E1":"Present","E2":"Absent","E3":"%s"}}`
	if out := press(handleSaveAttendanceDay, fmt.Sprintf(day, "Sleeping")); out.Done != 2 || len(out.Skipped) != 1 || out.Skipped[0].What != "Chitra" || out.Skipped[0].Why == "" {
		t.Errorf("a status that does not exist: %+v", out)
	}
	if out := press(handleSaveAttendanceDay, fmt.Sprintf(day, "Late")); out.Done != 1 || len(out.Skipped) != 0 {
		t.Errorf("the rest of the day: %+v", out)
	}
	if got := rows("Attendance", "status"); got != "E1 Present, E2 Absent, E3 Late" {
		t.Errorf("marked %q", got)
	}
	var numbered int
	if err := db.DB.QueryRow(`SELECT count(DISTINCT data->>'code') FROM ` + schema + `.documents WHERE doctype = 'Attendance' AND COALESCE(data->>'code', '') <> ''`).Scan(&numbered); err != nil || numbered != 3 {
		t.Errorf("%d of 3 records have their own number (%v)", numbered, err)
	}
	// A correction changes the record it has.
	if out := press(handleSaveAttendanceDay, `{"date":"2026-06-02","location":"S1","marks":{"E2":"Present"}}`); out.Done != 1 {
		t.Errorf("a correction: %+v", out)
	}
	if got := rows("Attendance", "status"); got != "E1 Present, E2 Present, E3 Late" {
		t.Errorf("after the correction %q", got)
	}

	week := `{"shift_id":"%s","from":"2026-06-01","to":"2026-06-03","employees":["E1","E2"]}`
	if out := press(handleGiveShifts, fmt.Sprintf(week, "NIGHT")); out.Done != 0 || len(out.Skipped) != 2 {
		t.Errorf("a shift that does not exist: %+v", out)
	}
	if out := press(handleGiveShifts, fmt.Sprintf(week, "DAY")); out.Done != 6 || len(out.Skipped) != 0 {
		t.Errorf("three days for two people: %+v", out)
	}
	if out := press(handleGiveShifts, fmt.Sprintf(week, "DAY")); out.Done != 0 {
		t.Errorf("pressed again: %+v", out)
	}
	if got := rows("ShiftAssignment", "date"); got != "E1 2026-06-01, E1 2026-06-02, E1 2026-06-03, E2 2026-06-01, E2 2026-06-02, E2 2026-06-03" {
		t.Errorf("the roster %q", got)
	}
}

// 578.2: the pay run on screen is what is posted. Only who may see pay reads
// it, and a run that changed since is refused whole.
func TestDraftPayRunsAndPost(t *testing.T) {
	db.InitDB(testConnStr())
	suffix := fmt.Sprintf("%d", time.Now().UnixNano()%1_000_000_000)
	tenantID, schema := "hrrun"+suffix, "tenant_hrrun"+suffix
	defer func() {
		db.DB.Exec("DROP SCHEMA IF EXISTS " + schema + " CASCADE")
		db.DB.Exec(`DELETE FROM public.tenants WHERE tenant_id = $1`, tenantID)
		db.DB.Exec(`DELETE FROM public.tenant_lifecycle_events WHERE tenant_id = $1`, tenantID)
		engines.InvalidateTenantLifecycleCache(tenantID)
	}()
	if _, err := engines.ProvisionTenantSchema(tenantID, schema, "0.1.0-test"); err != nil {
		t.Fatalf("ProvisionTenantSchema: %v", err)
	}
	for id, data := range map[string]string{
		"E1": `{"code":"E1","name":"Asha","location":"S1","status":"Active"}`, "PS-1": `{"code":"PS-1","employee_id":"E1","period_from":"2026-06-01","period_to":"2026-06-30","net_pay":1000,"gross_pay":1000,"status":"Draft"}`} {
		doctype, status := "Employee", "Active"
		if strings.HasPrefix(id, "PS") {
			doctype, status = "Payslip", "Draft"
		}
		if _, err := db.DB.Exec(`INSERT INTO `+schema+`.documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, $4, 'hr-1')`, id, doctype, data, status); err != nil {
			t.Fatal(err)
		}
	}
	call := func(h http.HandlerFunc, role, method, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/api/v1/hr/test", strings.NewReader(body))
		for k, v := range map[string]string{"Tenant-ID": tenantID, "User-ID": "hr-1", "Username": "hr-1", "Role": role, "Location": "S1"} {
			r.Header.Set("Resolved-"+k, v)
		}
		w := httptest.NewRecorder()
		h(w, r)
		return w
	}
	if w := call(handleDraftPayRuns, "Cashier", http.MethodGet, ""); w.Code != http.StatusForbidden || strings.Contains(w.Body.String(), "1000") {
		t.Errorf("a cashier read the pay run: %d %s", w.Code, w.Body.String())
	}
	var got struct{ Runs []engines.DraftPayRun }
	w := call(handleDraftPayRuns, "Super Admin", http.MethodGet, "")
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != http.StatusOK || len(got.Runs) != 1 || len(got.Runs[0].Payslips) != 1 || got.Runs[0].Payslips[0].Net != 1000 {
		t.Fatalf("the pay run: %d %s", w.Code, w.Body.String())
	}
	if _, err := db.DB.Exec(`UPDATE ` + schema + `.documents SET data = data || '{"net_pay":1100}' WHERE id = 'PS-1'`); err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(got.Runs[0])
	if w := call(handlePostPayslips, "Super Admin", http.MethodPost, string(body)); w.Code != http.StatusConflict && w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "HRPAYR-1776") {
		t.Errorf("a run worked out again since: %d %s", w.Code, w.Body.String())
	}
}
