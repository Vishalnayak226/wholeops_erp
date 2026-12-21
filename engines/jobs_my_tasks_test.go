package engines

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
	"wholeops_erp/db"
)

// 297.3: the Progress list shows the caller's own long tasks and nobody else's,
// with rows done and the time left, and lets the caller cancel only their own.
func TestMyTasksListsOnlyTheCallersOwnTasks(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID := "default"
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		t.Fatalf("schema: %v", err)
	}
	const taskType, sideType = "test-2973-task", "test-2973-side"
	ensureTestJobHandler(taskType, sideType)
	RegisterUserTask(taskType, "Test task", "admin")

	stamp := time.Now().UnixNano()
	me, other := fmt.Sprintf("t2973-me-%d", stamp), fmt.Sprintf("t2973-other-%d", stamp)
	for _, u := range []string{me, other} {
		if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.users (id, username, password_hash, role, status, location_code)
			VALUES ($1, $1, 'x', $2, 'Active', 'HO') ON CONFLICT (id) DO NOTHING`, schema), u, RoleSuperAdmin); err != nil {
			t.Fatalf("seed user %s: %v", u, err)
		}
	}
	defer func() {
		db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.async_jobs WHERE actor IN ($1, $2)`, schema), me, other)
		db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.documents WHERE created_by IN ($1, $2)`, schema), me, other)
		db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.users WHERE id IN ($1, $2)`, schema), me, other)
	}()

	mine, err := EnqueueUserTask(WithJobActor(context.Background(), me), tenantID, taskType, "Import · Item · items.csv", map[string]interface{}{}, "")
	if err != nil {
		t.Fatalf("EnqueueUserTask (mine): %v", err)
	}
	theirs, err := EnqueueUserTask(WithJobActor(context.Background(), other), tenantID, taskType, "Their import", map[string]interface{}{}, "")
	if err != nil {
		t.Fatalf("EnqueueUserTask (theirs): %v", err)
	}
	// A side effect the user never asked to wait for (a notification, a
	// webhook) is queued under their name too, but is not a task.
	side, err := EnqueueJobContext(WithJobActor(context.Background(), me), tenantID, sideType, map[string]interface{}{}, "")
	if err != nil {
		t.Fatalf("EnqueueJobContext (side): %v", err)
	}

	var reportID, reportLabel string
	for id, def := range reportRegistry {
		reportID, reportLabel = id, def.Label
		break
	}
	exportID := fmt.Sprintf("t2973-export-%d", stamp)
	if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, data, status, created_by)
		VALUES ($1, 'ReportExportJob', $2, 'Pending', $3)`, schema), exportID, fmt.Sprintf(`{"report_id": %q}`, reportID), me); err != nil {
		t.Fatalf("seed export: %v", err)
	}

	list, err := ListMyTasks(tenantID, me)
	if err != nil {
		t.Fatalf("ListMyTasks: %v", err)
	}
	byID := map[string]MyTask{}
	for _, task := range list {
		byID[task.ID] = task
	}
	if len(list) != 2 {
		t.Fatalf("expected my import and my export only, got %d: %+v", len(list), list)
	}
	if _, ok := byID["job:"+theirs]; ok {
		t.Fatalf("another user's task is in my list")
	}
	if _, ok := byID["job:"+side]; ok {
		t.Fatalf("a side-effect job is in my tasks list")
	}
	got := byID["job:"+mine]
	if got.Label != "Import · Item · items.csv" || got.State != "queued" || got.Kind != "job" {
		t.Fatalf("my queued import: %+v", got)
	}
	exp := byID["export:"+exportID]
	// 577.1: it cannot count its rows: no bar, or one guessed from earlier runs.
	if exp.State != "running" || (exp.Pct != -1 && !exp.About) || exp.Label != "Export · "+reportLabel {
		t.Fatalf("my running export: %+v", exp)
	}

	t.Run("ReportJobProgress records the counts, renews the lease and the list shows the time left", func(t *testing.T) {
		if _, err := db.DB.Exec(fmt.Sprintf(`UPDATE %s.async_jobs SET status = 'Leased', leased_by = 'test',
			leased_until = CURRENT_TIMESTAMP + INTERVAL '10 seconds', started_at = CURRENT_TIMESTAMP - INTERVAL '20 seconds' WHERE id = $1`, schema), mine); err != nil {
			t.Fatalf("lease: %v", err)
		}
		if err := ReportJobProgress(schema, mine, 50, 200); err != nil {
			t.Fatalf("ReportJobProgress: %v", err)
		}
		var pct int
		var leaseLeft float64
		if err := db.DB.QueryRow(fmt.Sprintf(`SELECT progress_pct, EXTRACT(EPOCH FROM leased_until - CURRENT_TIMESTAMP) FROM %s.async_jobs WHERE id = $1`, schema), mine).Scan(&pct, &leaseLeft); err != nil {
			t.Fatalf("reload: %v", err)
		}
		if pct != 25 {
			t.Fatalf("expected 25%% for 50 of 200, got %d", pct)
		}
		if leaseLeft < 240 {
			t.Fatalf("a job reporting progress must keep its lease (5 min), %0.f s left", leaseLeft)
		}
		list, err := ListMyTasks(tenantID, me)
		if err != nil {
			t.Fatalf("ListMyTasks: %v", err)
		}
		for _, task := range list {
			if task.ID != "job:"+mine {
				continue
			}
			if task.State != "running" || task.Done != 50 || task.Total != 200 || task.Pct != 25 {
				t.Fatalf("running import: %+v", task)
			}
			// 50 rows in 20 s: 150 left is about 60 s.
			if task.EtaSec < 50 || task.EtaSec > 75 {
				t.Fatalf("expected about 60 s left, got %d", task.EtaSec)
			}
			return
		}
		t.Fatalf("my running import is missing from the list")
	})

	t.Run("CancelMyJob cancels only the caller's own task", func(t *testing.T) {
		if err := CancelMyJob(tenantID, me, theirs); err != ErrMyTaskNotFound {
			t.Fatalf("cancelling another user's task: expected not found, got %v", err)
		}
		if err := CancelMyJob(tenantID, me, side); err != ErrMyTaskNotFound {
			t.Fatalf("cancelling a side-effect job: expected not found, got %v", err)
		}
		if err := CancelMyJob(tenantID, "", mine); err != ErrMyTaskNotFound {
			t.Fatalf("cancelling with no user: expected not found, got %v", err)
		}
		var status string
		db.DB.QueryRow(fmt.Sprintf(`SELECT status FROM %s.async_jobs WHERE id = $1`, schema), theirs).Scan(&status)
		if status != "Pending" {
			t.Fatalf("another user's task was touched: %s", status)
		}
		if err := CancelMyJob(tenantID, me, mine); err != nil {
			t.Fatalf("cancelling my own task: %v", err)
		}
		if err := CancelMyJob(tenantID, me, mine); err == nil || !strings.Contains(err.Error(), "finished") {
			t.Fatalf("cancelling a finished task: expected 'already finished', got %v", err)
		}
		list, _ := ListMyTasks(tenantID, me)
		for _, task := range list {
			if task.ID == "job:"+mine && task.State != "cancelled" {
				t.Fatalf("expected my task cancelled, got %s", task.State)
			}
		}
	})
}

// 622.1: the button's list and the page's Today start at the business's
// midnight, by the day a task ended. Every source of the list is held to it.
func TestMyTasksTodayStartsAtMidnight(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID := "default"
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		t.Fatal(err)
	}
	const taskType = "test-6221-task"
	RegisterUserTask(taskType, "Test task", "admin")
	me := fmt.Sprintf("t6221-%d", time.Now().UnixNano())
	exec := func(q string, args ...interface{}) {
		t.Helper()
		if _, err := db.DB.Exec(fmt.Sprintf(q, schema), args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO %s.users (id, username, password_hash, role, status, location_code) VALUES ($1, $1, 'x', $2, 'Active', 'HO')`, me, RoleSuperAdmin)
	t.Cleanup(func() {
		db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.async_jobs WHERE actor = $1`, schema), me)
		db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.documents WHERE created_by = $1`, schema), me)
		db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.users WHERE id = $1`, schema), me)
	})

	midnight := BusinessDayStart(time.Now())
	before, dayBefore := midnight.Add(-time.Minute), midnight.Add(-2*time.Hour)
	job := func(id, status string, created time.Time, ended interface{}) {
		t.Helper()
		exec(`INSERT INTO %s.async_jobs (id, job_type, status, actor, created_at, started_at, completed_at) VALUES ($1, $2, $3, $4, $5, $5, $6)`,
			me+id, taskType, status, me, created, ended)
	}
	doc := func(id, doctype, data, status string, created, updated time.Time) {
		t.Helper()
		exec(`INSERT INTO %s.documents (id, doctype, data, status, created_by, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6::timestamptz::timestamp, $7::timestamptz::timestamp)`, me+id, doctype, data, status, me, created, updated)
	}
	upload := fmt.Sprintf(`{"doctype_name": %q, "file_name": "po.xlsx"}`, BulkPurchaseDoctype)
	job("-yesterday", "Succeeded", dayBefore, before)
	job("-overnight", "Succeeded", before, midnight)
	job("-running", "Leased", dayBefore, nil)
	doc("-exp-yesterday", "ReportExportJob", `{"report_id": "x"}`, "Completed", dayBefore, before)
	doc("-exp-overnight", "ReportExportJob", `{"report_id": "x"}`, "Completed", before, midnight)
	doc("-up-yesterday", "ImportJob", upload, "Completed", dayBefore, before)
	doc("-up-overnight", "ImportJob", upload, "Completed", before, midnight)
	doc("-up-cut-off", "ImportJob", upload, "Running", midnight.AddDate(0, 0, -3), midnight.AddDate(0, 0, -3))

	today := "export:-exp-overnight job:-overnight job:-running upload:-up-overnight"
	week := "export:-exp-overnight export:-exp-yesterday job:-overnight job:-running job:-yesterday upload:-up-cut-off upload:-up-overnight upload:-up-yesterday"
	for days, want := range map[int]string{0: today, 1: today, 7: week} {
		list, err := ListMyTasksFor(tenantID, me, TaskQuery{Days: days})
		if err != nil {
			t.Fatal(err)
		}
		got := []string{}
		for _, task := range list {
			got = append(got, strings.Replace(task.ID, me, "", 1))
		}
		slices.Sort(got)
		if s := strings.Join(got, " "); s != want {
			t.Errorf("Days %d lists\n  %s\nwant\n  %s", days, s, want)
		}
	}
}

func TestMyTaskStateAndTimeLeft(t *testing.T) {
	for _, c := range []struct {
		status  string
		started bool
		want    string
	}{
		{"Pending", false, "queued"},
		{"Pending", true, "running"}, // between retries
		{"Leased", true, "running"},
		{"Succeeded", true, "done"},
		{"Cancelled", false, "cancelled"},
		{"DeadLettered", true, "failed"},
		{"Quarantined", true, "failed"},
	} {
		if got := jobTaskState(c.status, c.started); got != c.want {
			t.Errorf("%s started=%v: got %s, want %s", c.status, c.started, got, c.want)
		}
	}
	now := time.Now()
	started := sql.NullTime{Time: now.Add(-30 * time.Second), Valid: true}
	if got := taskEta(100, 400, started, now); got != 90 {
		t.Errorf("100 of 400 in 30 s: expected 90 s left, got %d", got)
	}
	if got := taskEta(100, 400, sql.NullTime{Time: now.Add(-2 * time.Second), Valid: true}, now); got != 0 {
		t.Errorf("under 5 s of run time is too little to say, got %d", got)
	}
	if got := taskEta(0, 400, started, now); got != 0 {
		t.Errorf("nothing done yet is too little to say, got %d", got)
	}
	if got := taskEta(10, 0, started, now); got != 0 {
		t.Errorf("no total: no time left, got %d", got)
	}
}
