// engines: My tasks - the signed-in user's own long jobs with a progress bar.

package engines

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
	"wholeops_erp/db"

	"github.com/lib/pq"
)

// 297.3: a progress bar for every long task.
//
// "My tasks" is the signed-in user's own long work - an import, a report
// export, an image copy - wherever it runs, so the Progress button and each
// module's Progress page can show it with a bar while the user works on other
// screens. Four sources feed it, each read as it already is: async_jobs rows
// the user queued (actor = the user's id, stamped by apiMiddleware), long
// requests being worked on now (task_runs.go, 577.1), the user's
// ReportExportJob documents, and the uploaded workbooks being applied.
//
// Only job types registered with RegisterUserTask are listed. Most jobs a
// request queues are side effects the user never asked for (a notification,
// a webhook, a push to a marketplace); those stay on Admin › Jobs only.

// MyTask is one row of the tasks list.
type MyTask struct {
	ID         string                 `json:"id"`     // "job:<id>", "export:<id>", "run:<id>" or "upload:<id>"
	Kind       string                 `json:"kind"`   // job | export | run | upload
	Type       string                 `json:"type"`   // the job type, or the report id
	Module     string                 `json:"module"` // the sidebar module it shows under (577.1)
	Label      string                 `json:"label"`  // what the user sees
	State      string                 `json:"state"`  // queued | running | done | failed | cancelled
	Pct        int                    `json:"pct"`    // -1: running, how far is not known
	Done       int64                  `json:"done,omitempty"`
	Total      int64                  `json:"total,omitempty"`
	EtaSec     int64                  `json:"eta_sec,omitempty"`
	About      bool                   `json:"about,omitempty"` // pct and eta_sec come from past runs, not from rows done
	ElapsedSec int64                  `json:"elapsed_sec"`     // so far, or in all once finished
	Error      string                 `json:"error,omitempty"`
	Result     map[string]interface{} `json:"result,omitempty"`
	CreatedAt  time.Time              `json:"created_at"`
	FinishedAt *time.Time             `json:"finished_at,omitempty"`
}

type userTaskType struct{ label, module string }

var userTaskTypes = struct {
	sync.RWMutex
	m map[string]userTaskType
}{m: map[string]userTaskType{}}

// RegisterUserTask marks a job type as work a user starts and waits for, with
// the name the tasks list shows when the job has no label of its own and the
// sidebar module it belongs to (TaskModules).
func RegisterUserTask(jobType, label, module string) {
	userTaskTypes.Lock()
	userTaskTypes.m[jobType] = userTaskType{label, module}
	userTaskTypes.Unlock()
}

func isUserTask(jobType string) bool {
	userTaskTypes.RLock()
	defer userTaskTypes.RUnlock()
	_, ok := userTaskTypes.m[jobType]
	return ok
}

func init() {
	// A scheduled MRP change is not listed: it waits days for its date, and
	// one applied now runs inside the request.
	RegisterUserTask(imageDriveCopyJobType, "Copy images", "pim")
	// 577.1: queued by a user's press since they were built, never listed.
	RegisterUserTask(aiPhotoJobType, "AI photos", "pim")
	RegisterUserTask(myntraHarvestJobType, "Myntra prices", "pim")
}

// EnqueueUserTask queues a job a user waits for, with the label the tasks
// list shows ("Import · Item · items.csv"). The job is stamped with ctx's
// actor like any other, which is what puts it in that user's list.
func EnqueueUserTask(ctx context.Context, tenantID, jobType, label string, payload map[string]interface{}, idempotencyKey string) (string, error) {
	id, err := EnqueueJobContext(ctx, tenantID, jobType, payload, idempotencyKey)
	if err != nil || strings.TrimSpace(label) == "" {
		return id, err
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return id, err
	}
	label = truncateRunes(strings.TrimSpace(label), 200)
	_, err = db.DB.Exec(fmt.Sprintf(`UPDATE %s.async_jobs SET label = $1 WHERE id = $2 AND label = ''`, schema), label, id)
	return id, err
}

const myTasksMax = 20

// TaskQuery narrows the list for a Progress page (577.3): one module, and
// further back than today.
type TaskQuery struct {
	Username string // uploaded workbooks are filed under the sign-in name
	Module   string // "" = every module
	Days     int    // 0 or 1 = today, from the business's midnight (622.1)
	Limit    int    // 0 = 20
}

// taskDaysMax is how long a finished job row is kept (SweepJobRunnerRetention).
const taskDaysMax = jobDefaultRetention

// ListMyTasks is the user's own tasks: every one still running, and those
// finished today - running first, then newest first, at most 20.
func ListMyTasks(tenantID, userID string) ([]MyTask, error) {
	return ListMyTasksFor(tenantID, userID, TaskQuery{})
}

// ListMyTasksFor is ListMyTasks over the module and days q names.
func ListMyTasksFor(tenantID, userID string, q TaskQuery) ([]MyTask, error) {
	out := []MyTask{}
	if strings.TrimSpace(userID) == "" {
		return out, nil
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	limit := myTasksMax
	if q.Limit > 0 {
		limit = min(q.Limit, 500)
	}
	now := time.Now()
	since := BusinessDayStart(now)
	if q.Days > 1 {
		since = now.AddDate(0, 0, -min(q.Days, taskDaysMax))
	}

	seen := map[string]bool{}
	add := func(list []MyTask) {
		for _, t := range list {
			if seen[t.ID] || (q.Module != "" && t.Module != q.Module) {
				continue
			}
			// The day a task ended is its day: one begun before midnight and
			// done after it is today's, one cut off last week is not.
			if t.FinishedAt != nil && t.FinishedAt.Before(since) {
				continue
			}
			seen[t.ID] = true
			out = append(out, t)
		}
	}
	// The live runs are read before the kept rows and added after them: one
	// that ends between the two reads is seen finished, and never missed.
	live := liveTaskRuns(tenantID, userID, now)
	for i := range live {
		live[i].ElapsedSec = int64(now.Sub(live[i].CreatedAt) / time.Second)
		live[i].EtaSec = taskEta(live[i].Done, live[i].Total, sql.NullTime{Time: live[i].CreatedAt, Valid: true}, now)
		live[i].guessFromPast(usualJobSeconds(schema, live[i].Type))
	}
	jobs, err := listMyJobTasks(schema, userID, q.Module, since, limit)
	if err != nil {
		return nil, err
	}
	// A press over many records has its row in from the start, reading as
	// stopped (trackTaskOutcome): while it works, the live run is the truth.
	working := map[string]bool{}
	for _, t := range live {
		working[t.ID] = true
	}
	add(slices.DeleteFunc(jobs, func(t MyTask) bool { return t.State == "failed" && working[t.ID] }))
	add(live)
	exports, err := listMyExportTasks(schema, userID, since, limit)
	if err != nil {
		return nil, err
	}
	add(exports)
	uploads, err := listMyUploadTasks(schema, userID, q.Username, since, limit)
	if err != nil {
		return nil, err
	}
	add(uploads)

	sort.SliceStable(out, func(i, j int) bool {
		ai, aj := taskActive(out[i].State), taskActive(out[j].State)
		if ai != aj {
			return ai
		}
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	if len(out) > limit {
		out = out[:limit]
	}
	if q.Days > 0 { // a page of many: only what its rows show, not every job's whole answer
		for i := range out {
			short := map[string]interface{}{}
			for _, k := range []string{"rows_in", "rows_bad", "error_file", "done_n", "skipped_n", "left_n"} {
				if v, ok := out[i].Result[k]; ok {
					short[k] = v
				}
			}
			out[i].Result = short
		}
	}
	for i := range out { // polled every few seconds: MyTaskLeft gives these when asked
		delete(out[i].Result, "skipped")
	}
	return out, nil
}

// MyTaskLeft is what a press of the user's own left undone, record by record,
// as its Progress row keeps it (578.4).
func MyTaskLeft(tenantID, userID, id string) ([]BulkSkip, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	var kept []byte
	err = db.DB.QueryRow(fmt.Sprintf(`SELECT COALESCE(result->'skipped', '[]') FROM %s.async_jobs WHERE id = $1 AND actor = $2`, schema),
		strings.TrimPrefix(id, "run:"), userID).Scan(&kept)
	if err == sql.ErrNoRows {
		return nil, ErrMyTaskNotFound
	}
	if err != nil {
		return nil, err
	}
	left := []BulkSkip{}
	return left, json.Unmarshal(kept, &left)
}

func taskActive(state string) bool { return state == "queued" || state == "running" }

func listMyJobTasks(schema, userID, module string, since time.Time, limit int) ([]MyTask, error) {
	out := []MyTask{}
	userTaskTypes.RLock()
	known := make(map[string]userTaskType, len(userTaskTypes.m))
	types, moduleTypes := []string{}, []string{}
	for name, t := range userTaskTypes.m {
		known[name] = t
		types = append(types, name)
		if t.module == module {
			moduleTypes = append(moduleTypes, name)
		}
	}
	userTaskTypes.RUnlock()
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT id, job_type, label, status, progress_pct, progress_done, progress_total, started_at,
		       COALESCE(result::text, ''), last_error, created_at, completed_at, module
		FROM %s.async_jobs
		WHERE actor = $1 AND (job_type = ANY($2) OR job_type LIKE $7)
		  AND (status IN ('Pending', 'Leased') OR COALESCE(completed_at, created_at) >= $3)
		  AND ($5 = '' OR module = $5 OR (module = '' AND job_type = ANY($6)))
		ORDER BY created_at DESC LIMIT $4`, schema), userID, pq.Array(types), since, limit, module, pq.Array(moduleTypes), TaskRunPrefix+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	now := time.Now()
	guess := []int{} // running, with no rows to count: timed from past runs below
	for rows.Next() {
		var t MyTask
		var id, status, resultText, lastError string
		var started, completed sql.NullTime
		if err := rows.Scan(&id, &t.Type, &t.Label, &status, &t.Pct, &t.Done, &t.Total, &started,
			&resultText, &lastError, &t.CreatedAt, &completed, &t.Module); err != nil {
			return nil, err
		}
		t.ID, t.Kind = "job:"+id, "job"
		if strings.HasPrefix(t.Type, TaskRunPrefix) {
			t.ID, t.Kind = "run:"+id, "run"
		}
		if t.Label == "" {
			t.Label = known[t.Type].label
		}
		if t.Module == "" {
			t.Module = known[t.Type].module
		}
		t.State = jobTaskState(status, started.Valid)
		if started.Valid {
			end := now
			if completed.Valid {
				end = completed.Time
			}
			t.ElapsedSec = int64(end.Sub(started.Time).Round(time.Second) / time.Second)
		}
		if completed.Valid {
			c := completed.Time
			t.FinishedAt = &c
		}
		if resultText != "" {
			_ = json.Unmarshal([]byte(resultText), &t.Result)
		}
		switch t.State {
		case "running":
			if t.Total == 0 && t.Pct == 0 {
				t.Pct = -1
			}
			t.EtaSec = taskEta(t.Done, t.Total, started, now)
			if t.Total == 0 {
				guess = append(guess, len(out))
			}
		case "done":
			t.Pct = 100
		case "failed":
			t.Error = firstLine(lastError, 200)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for _, i := range guess {
		out[i].guessFromPast(usualJobSeconds(schema, out[i].Type))
	}
	return out, nil
}

// jobTaskState maps the runner's status taxonomy to the four a user needs.
// A Pending job that has started before is between retries: still running.
func jobTaskState(status string, started bool) string {
	switch status {
	case "Pending":
		if started {
			return "running"
		}
		return "queued"
	case "Leased":
		return "running"
	case "Succeeded":
		return "done"
	case "Cancelled":
		return "cancelled"
	default: // Failed is retried (Pending again); DeadLettered, Quarantined
		return "failed"
	}
}

// taskEta is the time left at the rate so far, or 0 while too little has
// run to say (under 5 seconds, or nothing done yet).
func taskEta(done, total int64, started sql.NullTime, now time.Time) int64 {
	if !started.Valid || done <= 0 || total <= done {
		return 0
	}
	elapsed := now.Sub(started.Time)
	if elapsed < 5*time.Second {
		return 0
	}
	left := time.Duration(float64(elapsed) * float64(total-done) / float64(done))
	return int64(left.Round(time.Second) / time.Second)
}

// documents keeps its times without a zone, in the database session's own, so
// this and the uploads below read them as ::timestamptz: the time taken is
// right whatever zone the server runs in.
func listMyExportTasks(schema, userID string, since time.Time, limit int) ([]MyTask, error) {
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT id, COALESCE(data->>'report_id', ''), status, created_at::timestamptz, COALESCE(updated_at, created_at)::timestamptz
		FROM %s.documents
		WHERE doctype = 'ReportExportJob' AND created_by = $1 AND (status = 'Pending' OR COALESCE(updated_at, created_at) >= $2::timestamptz::timestamp)
		ORDER BY created_at DESC LIMIT $3`, schema), userID, since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []MyTask{}
	now := time.Now()
	for rows.Next() {
		var t MyTask
		var id, status string
		var updated time.Time
		if err := rows.Scan(&id, &t.Type, &status, &t.CreatedAt, &updated); err != nil {
			return nil, err
		}
		t.ID, t.Kind = "export:"+id, "export"
		t.Label, t.Module = "Export", "reports"
		if def, ok := reportRegistry[t.Type]; ok {
			t.Label = "Export · " + def.Label
			if def.ModuleKey != "" && def.ModuleKey != "core" {
				t.Module = TaskModuleFor(def.ModuleKey)
			}
		}
		switch status {
		case "Pending":
			// The export worker runs a report in one query: how far it is
			// cannot be known, so the bar moves by what past runs took.
			t.State, t.Pct = "running", -1
			t.ElapsedSec = int64(max(0, now.Sub(t.CreatedAt)) / time.Second)
		case "Completed":
			t.State, t.Pct = "done", 100
		case "Failed":
			t.State, t.Error = "failed", "Narrow the filters and export again."
		default: // Cancelled, Revoked
			t.State = "cancelled"
		}
		if t.State != "running" {
			u := updated
			t.FinishedAt = &u
			t.ElapsedSec = int64(max(0, u.Sub(t.CreatedAt)).Round(time.Second) / time.Second)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for i := range out {
		if out[i].State == "running" {
			out[i].guessFromPast(usualExportSeconds(schema, out[i].Type))
		}
	}
	return out, nil
}

// usualExportSeconds is what the last good exports of one report took.
func usualExportSeconds(schema, reportID string) int64 {
	return usualTaskSeconds(schema+"|export:"+reportID, func() *sql.Row {
		return db.DB.QueryRow(fmt.Sprintf(`SELECT percentile_cont(0.5) WITHIN GROUP (ORDER BY s) FROM (
			SELECT EXTRACT(EPOCH FROM updated_at - created_at) AS s FROM %s.documents
			WHERE doctype = 'ReportExportJob' AND status = 'Completed' AND data->>'report_id' = $1
			ORDER BY created_at DESC LIMIT 5) last`, schema), reportID)
	})
}

// uploadTaskKinds are the workbook uploads applied in the background
// (CreateWorkbookRun), with the name and module each is listed under.
var uploadTaskKinds = map[string]userTaskType{
	SetupWorkbookDoctype: {"Setup Workbook", "admin"},
	BulkPurchaseDoctype:  {"Bulk Purchase", "procurement"},
	BulkSalesDoctype:     {"Sales upload", "fulfillment"},
	PosBulkBillsDoctype:  {"Bulk Billing", "pos"},
}

// listMyUploadTasks (577.1) is the workbooks this user uploaded. A run whose
// server stopped shows as failed, as its own screen does
// (markStaleSetupWorkbookRun).
func listMyUploadTasks(schema, userID, username string, since time.Time, limit int) ([]MyTask, error) {
	kinds := make([]string, 0, len(uploadTaskKinds))
	for k := range uploadTaskKinds {
		kinds = append(kinds, k)
	}
	if username == "" {
		username = userID
	}
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT id, data->>'doctype_name', COALESCE(data->>'file_name', ''), status, COALESCE(data->>'message', ''),
		       COALESCE((data->>'progress_done')::bigint, 0), COALESCE((data->>'progress_total')::bigint, 0),
		       COALESCE((data->>'success_rows')::bigint, 0), COALESCE((data->>'failed_rows')::bigint, 0),
		       created_at::timestamptz, COALESCE(updated_at, created_at)::timestamptz
		FROM %s.documents
		WHERE doctype = 'ImportJob' AND created_by = ANY($1) AND data->>'doctype_name' = ANY($2)
		  AND deleted_at IS NULL AND (status = 'Running' OR COALESCE(updated_at, created_at) >= $3::timestamptz::timestamp)
		ORDER BY created_at DESC LIMIT $4`, schema), pq.Array([]string{userID, username}), pq.Array(kinds), since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []MyTask{}
	now := time.Now()
	for rows.Next() {
		var t MyTask
		var id, file, status, message string
		var in, bad int64
		var updated time.Time
		if err := rows.Scan(&id, &t.Type, &file, &status, &message, &t.Done, &t.Total, &in, &bad, &t.CreatedAt, &updated); err != nil {
			return nil, err
		}
		kind := uploadTaskKinds[t.Type]
		t.ID, t.Kind, t.Label, t.Module = "upload:"+id, "upload", kind.label, kind.module
		if file != "" {
			t.Label = truncateRunes(t.Label+" · "+file, 200)
		}
		started := sql.NullTime{Time: t.CreatedAt, Valid: true}
		switch {
		case status == "Running" && now.Sub(updated) <= setupWorkbookStaleAfter:
			t.State, t.Pct = "running", -1
			if t.Total > 0 {
				t.Pct = int(t.Done * 100 / t.Total)
			}
			t.ElapsedSec = int64(max(0, now.Sub(t.CreatedAt)) / time.Second)
			t.EtaSec = taskEta(t.Done, t.Total, started, now)
		case status == "Running":
			t.State, t.Error = "failed", "Cut off. Upload the same file again to finish it."
		case status == "Failed":
			t.State, t.Error = "failed", firstLine(message, 200)
		default: // Completed, Completed with errors
			t.State, t.Pct = "done", 100
			t.Done, t.Total = 0, 0 // steps, not rows: the result says the rows
			t.Result = map[string]interface{}{"rows_in": in, "rows_bad": bad}
		}
		if t.State != "running" {
			u := updated
			t.FinishedAt = &u
			t.ElapsedSec = int64(max(0, u.Sub(t.CreatedAt)).Round(time.Second) / time.Second)
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func firstLine(s string, max int) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return truncateRunes(strings.TrimSpace(s), max)
}

// ErrMyTaskNotFound answers a cancel for a task that is not the caller's.
var ErrMyTaskNotFound = fmt.Errorf("task not found")

// CancelMyJob stops a job the caller queued, through CancelJob, so a running
// handler is told to stop. A job of another user, or of a type that is not a
// user task, answers not found - never cancelled.
func CancelMyJob(tenantID, userID, jobID string) error {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	var actor, jobType string
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT actor, job_type FROM %s.async_jobs WHERE id = $1`, schema), jobID).Scan(&actor, &jobType); err != nil {
		return ErrMyTaskNotFound
	}
	if userID == "" || actor != userID || !isUserTask(jobType) {
		return ErrMyTaskNotFound
	}
	if err := CancelJob(tenantID, jobID); err != nil {
		return fmt.Errorf("this task has already finished")
	}
	return nil
}
