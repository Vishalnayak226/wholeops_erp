package server

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"wholeops_erp/db"
	"wholeops_erp/engines"
)

// 577.5: a long action cannot be forgotten. An address that reads like an
// import, export, sync or a run over many records is either named in
// longTasks, so the Progress list shows it by name, or in shortTasks with why.
func TestLongRoutesAreTracked(t *testing.T) {
	for _, table := range []map[string]bool{shortTasks, keysOf(longTasks)} {
		for pattern := range table {
			if _, ok := routeCapabilities[pattern]; !ok {
				t.Errorf("%s is listed, but no such route is registered", pattern)
			}
		}
	}
	modules := map[string]bool{"": true}
	for _, m := range engines.TaskModules {
		modules[m] = true
	}
	for pattern, task := range longTasks {
		if task.Name == "" || !modules[task.Module] {
			t.Errorf("%s: name %q, module %q (want one of %v)", pattern, task.Name, task.Module, engines.TaskModules)
		}
		if shortTasks[pattern] {
			t.Errorf("%s is listed as long and as short", pattern)
		}
	}
	longWrite := regexp.MustCompile(`/(import|export|bulk|bulk-[a-z]+|sync|[a-z]+-sync|sync-[a-z]+|pull|pull-[a-z]+|publish|backfill|rebuild|reparse|scan|reconcile|run|run-[a-z]+|auto-run|all|[a-z]+-all)(/[a-z]+)?$`)
	longRead := regexp.MustCompile(`(export|\.csv$|\.zip$|bulk-download)`)
	known := regexp.MustCompile(`/(preview|approve|discard|cancel|test|settings|status)$`)
	for pattern := range routeCapabilities {
		method, path, _ := strings.Cut(pattern, " ")
		if !strings.HasPrefix(path, "/api/v1/") || known.MatchString(path) {
			continue
		}
		looks := method == http.MethodGet && longRead.MatchString(path) || method == http.MethodPost && longWrite.MatchString(path)
		if looks && longTasks[pattern].Name == "" && !shortTasks[pattern] {
			t.Errorf("%s reads like long work: name it in longTasks (task_tracking.go) or say in shortTasks why it is not", pattern)
		}
	}
}

func keysOf(m map[string]longTask) map[string]bool {
	out := map[string]bool{}
	for k := range m {
		out[k] = true
	}
	return out
}

func TestServeTracked(t *testing.T) {
	db.InitDB(testConnStr())
	const tenantID, me = "default", "task-run-http"
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		t.Fatal(err)
	}
	clean := func() { db.DB.Exec("DELETE FROM "+schema+".async_jobs WHERE actor = $1", me) }
	clean()
	t.Cleanup(clean)
	mine := func() []engines.MyTask {
		list, err := engines.ListMyTasksFor(tenantID, me, engines.TaskQuery{})
		if err != nil {
			t.Fatal(err)
		}
		return list
	}
	call := func(command, purpose string, h http.HandlerFunc) *httptest.ResponseRecorder {
		method, path, _ := strings.Cut(command, " ")
		w := httptest.NewRecorder()
		serveTracked(w, httptest.NewRequest(method, path, nil), h, tenantID, me, purpose, command)
		return w
	}
	ok := func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("fine")) }

	const payroll = "POST /api/v1/hr/run-payroll/everyone"
	during := []engines.MyTask{}
	w := call(payroll, "", func(w http.ResponseWriter, r *http.Request) {
		engines.TaskProgress(3, 4)
		during = mine()
		ok(w, r)
	})
	if w.Body.String() != "fine" {
		t.Fatalf("the answer changed: %q", w.Body.String())
	}
	if len(during) != 1 || during[0].State != "running" || during[0].Pct != 75 || during[0].Module != "hr" || during[0].Label != "Payroll · everyone" {
		t.Fatalf("while it runs: %+v", during)
	}
	after := mine()
	if len(after) != 1 || after[0].State != "done" || after[0].ID != during[0].ID {
		t.Fatalf("once finished: %+v", after)
	}

	// None of these belongs on the list.
	call("GET /api/v1/hr/employees-577", "", ok)                     // a read
	call("POST /api/v1/checkout", "", ok)                            // the till waits for its bill
	call("POST /api/v1/wms/wave/create", "", ok)                     // quick, and not named as long
	call(payroll, "mfa_enroll", ok)                                  // not a full session
	call(payroll, "", func(w http.ResponseWriter, r *http.Request) { // refused at once
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Choose a period.")
	})
	if list := mine(); len(list) != 1 {
		t.Errorf("want the one payroll run, got %+v", list)
	}

	// A check writes nothing: it is named one, and a quick one is not kept.
	checking := []engines.MyTask{}
	const load = "POST /api/v1/import/{doctype}"
	r := httptest.NewRequest(http.MethodPost, "/api/v1/import/Brand?dry_run=1", nil)
	r.SetPathValue("doctype", "Brand")
	serveTracked(httptest.NewRecorder(), r, func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(3100 * time.Millisecond)
		checking = mine()
		ok(w, r)
	}, tenantID, me, "", load)
	if len(checking) != 2 || checking[0].Label != "Check · Brand" || checking[0].Module != "pim" {
		t.Errorf("a slow check: %+v", checking)
	}
	db.DB.Exec("DELETE FROM "+schema+".async_jobs WHERE actor = $1 AND job_type = $2", me, engines.TaskRunPrefix+load)

	// A long one that breaks says so, and the panic still reaches the recover above.
	func() {
		defer func() {
			if recover() == nil {
				t.Error("the panic was swallowed")
			}
		}()
		call(payroll, "", func(http.ResponseWriter, *http.Request) { panic("boom") })
	}()
	if testing.Short() {
		return
	}
	call(payroll, "", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(3100 * time.Millisecond)
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "The period is closed.")
	})
	list := mine()
	if len(list) != 2 || list[0].State != "failed" || !strings.Contains(list[0].Error, "The period is closed.") || list[0].ElapsedSec < 3 {
		t.Errorf("a run refused after three seconds: %+v", list)
	}
}

func TestTaskNameFromRoute(t *testing.T) {
	for pattern, want := range map[string]string{
		"POST /api/v1/wms/wave/create":              "Wave create",
		"POST /api/v1/orders/{id}/convert-to-bill":  "Orders convert to bill",
		"GET /api/v1/admin/audit-logs/evidence.zip": "Audit logs evidence zip",
	} {
		if got := taskNameFromRoute(pattern); got != want {
			t.Errorf("%s = %q, want %q", pattern, got, want)
		}
	}
}
