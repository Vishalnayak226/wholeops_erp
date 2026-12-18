package engines

import (
	"fmt"
	"testing"
	"time"

	"wholeops_erp/db"
)

// 577.1: a long request shows on its user's Progress list while it works,
// with its rows, and stays there with the time it took.

func taskByID(t *testing.T, tenantID, userID, id string, q TaskQuery) (MyTask, bool) {
	t.Helper()
	list, err := ListMyTasksFor(tenantID, userID, q)
	if err != nil {
		t.Fatalf("ListMyTasksFor: %v", err)
	}
	for _, task := range list {
		if task.ID == id {
			return task, true
		}
	}
	return MyTask{}, false
}

func TestTaskRunLiveThenKept(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID, me := "default", "task-run-me"
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		t.Fatal(err)
	}
	clean := func() { db.DB.Exec("DELETE FROM " + schema + ".async_jobs WHERE actor LIKE 'task-run-%'") }
	clean()
	t.Cleanup(clean)

	run := BeginTaskRun(tenantID, me, "POST /api/v1/test-577", "pim", "Export", true)
	run.AddLabel("ITEMS")
	TaskProgress(40, 100)
	id := "run:" + run.ID
	live, ok := taskByID(t, tenantID, me, id, TaskQuery{})
	if !ok || live.State != "running" || live.Done != 40 || live.Total != 100 || live.Pct != 40 || live.Module != "pim" || live.Label != "Export · ITEMS" {
		t.Fatalf("live run: ok=%v %+v", ok, live)
	}
	if _, ok := taskByID(t, tenantID, "task-run-other", id, TaskQuery{}); ok {
		t.Error("another user sees the run")
	}
	if _, ok := taskByID(t, tenantID, me, id, TaskQuery{Module: "wms"}); ok {
		t.Error("the run shows under another module")
	}

	run.Started = run.Started.Add(-70 * time.Second) // it took 70 s
	taskRowsResult(95, 5)
	run.End("done", "")
	for _, q := range []TaskQuery{{}, {Module: "pim", Days: 30, Limit: 200}} {
		kept, ok := taskByID(t, tenantID, me, id, q)
		if !ok || kept.State != "done" || kept.Pct != 100 || kept.Done != 100 || kept.Module != "pim" || kept.FinishedAt == nil {
			t.Fatalf("kept run (%+v): ok=%v %+v", q, ok, kept)
		}
		if kept.ElapsedSec < 69 || kept.ElapsedSec > 72 {
			t.Errorf("time taken = %d s, want about 70", kept.ElapsedSec)
		}
		if in, _ := kept.Result["rows_in"].(float64); in != 95 {
			t.Errorf("rows in = %v, want 95", kept.Result["rows_in"])
		}
	}
	if boundTaskRun() != nil {
		t.Error("the finished run is still bound to this goroutine")
	}
	TaskProgress(1, 2) // nothing bound: must be harmless

	// The next one like it has no rows to count, so the past run times it.
	next := BeginTaskRun(tenantID, me, "POST /api/v1/test-577", "pim", "Export", true)
	next.Started = next.Started.Add(-35 * time.Second)
	guessed, ok := taskByID(t, tenantID, me, "run:"+next.ID, TaskQuery{})
	if !ok || !guessed.About || guessed.Pct < 48 || guessed.Pct > 52 || guessed.EtaSec < 33 || guessed.EtaSec > 37 {
		t.Errorf("a run like a 70 s one, 35 s in: ok=%v %+v", ok, guessed)
	}
	next.End("failed", "The file was not read.")
	failed, ok := taskByID(t, tenantID, me, "run:"+next.ID, TaskQuery{})
	if !ok || failed.State != "failed" || failed.Error != "The file was not read." {
		t.Errorf("failed run: ok=%v %+v", ok, failed)
	}
	if err := ReplayJob(tenantID, next.ID); err == nil {
		t.Error("a kept request was put back in the job queue")
	}
}

func TestTaskRunNotKept(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID, me := "default", "task-run-quiet"
	schema, _ := db.GetTenantSchema(tenantID)
	t.Cleanup(func() { db.DB.Exec("DELETE FROM " + schema + ".async_jobs WHERE actor LIKE 'task-run-%'") })
	kept := func(id string) bool {
		_, ok := taskByID(t, tenantID, me, "run:"+id, TaskQuery{})
		return ok
	}

	refused := BeginTaskRun(tenantID, me, "POST /api/v1/test-577-a", "pim", "Import", true)
	refused.End("failed", "Wrong file.")
	if kept(refused.ID) {
		t.Error("a refusal that came back at once was kept")
	}

	quick := BeginTaskRun(tenantID, me, "POST /api/v1/test-577-b", "pim", "Wave create", false)
	if kept(quick.ID) {
		t.Error("an action nobody lists as long shows before three seconds")
	}
	quick.Started = quick.Started.Add(-4 * time.Second)
	if !kept(quick.ID) {
		t.Error("an action running four seconds does not show")
	}
	quick.End("done", "")
	if !kept(quick.ID) {
		t.Error("an action that took four seconds was not kept")
	}

	// The job it queues is listed itself, so the request is not.
	queued := BeginTaskRun(tenantID, me, "POST /api/v1/test-577-c", "pim", "Fill values", true)
	job, err := EnqueueUserTask(WithJobActor(t.Context(), me), tenantID, valueRuleJob, "Fill values", map[string]interface{}{"rule": "none"}, "")
	if err != nil {
		t.Fatal(err)
	}
	db.DB.Exec("UPDATE "+schema+".async_jobs SET status = 'Cancelled', completed_at = CURRENT_TIMESTAMP WHERE id = $1", job)
	if kept(queued.ID) {
		t.Error("the request is listed beside the job it queued")
	}
	queued.End("done", "")
	if kept(queued.ID) {
		t.Error("the request was kept beside the job it queued")
	}
	if task, ok := taskByID(t, tenantID, me, "job:"+job, TaskQuery{Module: "pim"}); !ok || task.Module != "pim" {
		t.Errorf("the job is not under its type's module: ok=%v %+v", ok, task)
	}
}

// Every job type a user's press queues is listed (AI photos' bar vanished
// for want of this), and every module a task can name is a sidebar module.
func TestTaskTypesAndModules(t *testing.T) {
	for _, jobType := range []string{importBatchJobType, imageDriveCopyJobType, omsProcessJobType, valueRuleJob, aiPhotoJobType, myntraHarvestJobType} {
		if !isUserTask(jobType) {
			t.Errorf("%s is queued by a user's press but not listed", jobType)
		}
	}
	known := map[string]bool{}
	for _, m := range TaskModules {
		known[m] = true
	}
	for _, kind := range uploadTaskKinds {
		if !known[kind.module] {
			t.Errorf("%s is under %q, which is no sidebar module", kind.label, kind.module)
		}
	}
	for name, kind := range userTaskTypes.m {
		if !known[kind.module] {
			t.Errorf("job type %s is under %q, which is no sidebar module", name, kind.module)
		}
	}
	for key, m := range taskModuleOf {
		if !known[m] {
			t.Errorf("%s maps to %q, which is no sidebar module", key, m)
		}
	}
	for doctype, m := range taskModuleOfDoctype {
		if !known[m] {
			t.Errorf("%s maps to %q, which is no sidebar module", doctype, m)
		}
	}
	if m := TaskModuleFor("crm_loyalty.write"); m != "crm" {
		t.Errorf("crm_loyalty.write is under %q", m)
	}
}

func TestTaskUploadsListed(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID, me := "default", "task-run-up"
	schema, _ := db.GetTenantSchema(tenantID)
	// The first client's records name a real user (created_by has a foreign key).
	if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.users (id, username, password_hash, role, status, location_code)
		VALUES ($1, $1, 'x', $2, 'Active', 'HO') ON CONFLICT (id) DO NOTHING`, schema), me, RoleSuperAdmin); err != nil {
		t.Fatal(err)
	}
	var ids []string
	t.Cleanup(func() {
		for _, id := range ids {
			db.DB.Exec("DELETE FROM "+schema+".documents WHERE doctype = 'ImportJob' AND id = $1", id)
		}
		db.DB.Exec("DELETE FROM "+schema+".users WHERE id = $1", me)
	})
	start := func() string {
		id, err := CreateWorkbookRun(tenantID, BulkPurchaseDoctype, me, "po.xlsx", []byte("x"))
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
		return id
	}
	// The sign-in name files the upload; the list is asked for by user id.
	q := TaskQuery{Username: me, Module: "procurement"}
	going := start()
	if err := UpdateWorkbookRun(tenantID, BulkPurchaseDoctype, going, map[string]interface{}{"progress_done": 3, "progress_total": 12}); err != nil {
		t.Fatal(err)
	}
	task, ok := taskByID(t, tenantID, "some-user-id", "upload:"+going, q)
	if !ok || task.State != "running" || task.Pct != 25 || task.Label != "Bulk Purchase · po.xlsx" {
		t.Fatalf("running upload: ok=%v %+v", ok, task)
	}
	if task.ElapsedSec < 0 || task.ElapsedSec > 60 {
		t.Errorf("elapsed = %d s for an upload started now (a time zone slip?)", task.ElapsedSec)
	}
	if err := UpdateWorkbookRun(tenantID, BulkPurchaseDoctype, going, map[string]interface{}{"status": "Completed with errors", "success_rows": 10, "failed_rows": 2}); err != nil {
		t.Fatal(err)
	}
	task, _ = taskByID(t, tenantID, "some-user-id", "upload:"+going, q)
	if task.State != "done" || fmt.Sprint(task.Result["rows_in"], task.Result["rows_bad"]) != "10 2" {
		t.Errorf("finished upload: %+v", task)
	}
	cut := start()
	db.DB.Exec("UPDATE "+schema+".documents SET updated_at = CURRENT_TIMESTAMP - INTERVAL '20 minutes' WHERE id = $1", cut)
	if task, _ = taskByID(t, tenantID, "some-user-id", "upload:"+cut, q); task.State != "failed" {
		t.Errorf("an upload cut off 20 minutes ago reads %q", task.State)
	}
}
