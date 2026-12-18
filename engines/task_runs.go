// engines: long work that runs inside a request, shown on the Progress list.

package engines

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"
	"wholeops_erp/db"
)

// 577.1: every long action is tracked, in one place.
//
// Most long actions - a PIM export, a CSV import, a stock sync, a payroll run
// - work inside the request that asked for them, so the Progress list
// (jobs_my_tasks.go), which read background jobs only, never showed them. The
// API middleware now opens a TaskRun around each one
// (internal/server/task_tracking.go). A run lives in memory while it works,
// where its user's list reads it, and is kept as a finished async_jobs row:
// no second table, the same 30-day clean-up, and Admin's job list sees it.
//
// A loop anywhere below calls TaskProgress(done, total). It finds its run by
// goroutine, as a ledger posting finds its actor (posting_actor.go), so no
// signature changes; with no run bound it does nothing.

// TaskRunPrefix starts the job_type of a run that was a request, not a job:
// the runner has no handler for it and never claims or replays it.
const TaskRunPrefix = "run:"

// taskRunShowAfter is how long an action nobody listed as long may take
// before it is shown and kept; one that is listed always is.
const taskRunShowAfter = 3 * time.Second

// TaskRun is one long request being worked on.
type TaskRun struct {
	ID       string
	TenantID string
	UserID   string
	Type     string // TaskRunPrefix + the route
	Module   string // a sidebar module, see TaskModuleFor
	Keep     bool   // a listed long action: shown at once and always kept
	Started  time.Time

	mu      sync.Mutex
	label   string
	done    int64
	total   int64
	result  map[string]interface{}
	outcome *BulkOutcome // a press over many records: what it did to each (578.4)
	dropped bool         // a background job or run took the work over and is listed itself
	ended   bool
}

var taskRuns = struct {
	sync.Mutex
	byID map[string]*TaskRun
}{byID: map[string]*TaskRun{}}

var taskRunBound sync.Map // goroutine id (uint64) -> *TaskRun

// BeginTaskRun opens a run for the calling goroutine. End must be called on
// the same goroutine.
func BeginTaskRun(tenantID, userID, route, module, label string, keep bool) *TaskRun {
	run := &TaskRun{ID: NewDocID("RUN"), TenantID: tenantID, UserID: userID, Type: TaskRunPrefix + route,
		Module: module, Keep: keep, Started: time.Now(), label: label}
	taskRuns.Lock()
	taskRuns.byID[run.ID] = run
	taskRuns.Unlock()
	if id := currentGoroutineID(); id != 0 {
		taskRunBound.Store(id, run)
	}
	return run
}

// boundTaskRun is the calling goroutine's run, or nil.
func boundTaskRun() *TaskRun {
	if id := currentGoroutineID(); id != 0 {
		if v, ok := taskRunBound.Load(id); ok {
			return v.(*TaskRun)
		}
	}
	return nil
}

// TaskProgress says how far the request's long action is: rows (or orders,
// people, photos) done, of how many in all.
func TaskProgress(done, total int) {
	if run := boundTaskRun(); run != nil {
		run.mu.Lock()
		run.done, run.total = int64(done), int64(max(done, total))
		run.mu.Unlock()
	}
}

// taskRowsResult is what an import did: rows in, and rows it could not take.
func taskRowsResult(in, bad int) {
	if run := boundTaskRun(); run != nil {
		run.mu.Lock()
		run.result = map[string]interface{}{"rows_in": in, "rows_bad": bad}
		run.mu.Unlock()
	}
}

// trackTaskOutcome has the run keep a press's outcome. From here the press may
// be changing records, so the row is put in now, reading as stopped part-way:
// End writes over it, and only a server that died leaves it so.
func trackTaskOutcome(o *BulkOutcome) {
	run := boundTaskRun()
	if run == nil {
		return
	}
	run.mu.Lock()
	first := run.outcome == nil
	run.outcome = o
	label := run.label
	run.mu.Unlock()
	if first {
		if err := saveTaskRun(run, "failed", "The server stopped part-way. What was done is saved: open the list for the rest.", label, 0, 0, nil); err != nil {
			log.Printf("[TASKS] %s could not be kept: %v", run.Type, err)
		}
	}
}

// taskOutcomeMax is how many left records a Progress row keeps by name.
const taskOutcomeMax = 2000

// forTask is the outcome as a Progress row keeps it. A record is named by its
// id where it has one: the admin's job list shows these rows too, and a
// person's name does not belong there.
func (o *BulkOutcome) forTask() map[string]interface{} {
	kept := make([]BulkSkip, 0, min(len(o.Skipped), taskOutcomeMax))
	for _, s := range o.Skipped[:min(len(o.Skipped), taskOutcomeMax)] {
		if s.ID != "" {
			s.What = s.ID
		}
		kept = append(kept, s)
	}
	return map[string]interface{}{"done_n": o.Done, "skipped_n": len(o.Skipped), "left_n": o.Left, "skipped": kept}
}

// dropTaskRun takes the request off the list because what it started is
// listed itself: a background job, or an uploaded workbook's run.
func dropTaskRun() {
	if run := boundTaskRun(); run != nil {
		run.mu.Lock()
		run.dropped = true
		run.mu.Unlock()
	}
}

// TaskIsCheck says the request only checks: it writes nothing, so it is
// named a check and listed only when it is slow.
func TaskIsCheck() {
	if run := boundTaskRun(); run != nil {
		run.mu.Lock()
		run.Keep = false
		run.label = "Check · " + strings.TrimPrefix(run.label, "Import · ")
		run.mu.Unlock()
	}
}

// AddLabel puts a detail after the run's name: "Import" + "items.csv".
func (run *TaskRun) AddLabel(detail string) {
	if detail = strings.TrimSpace(detail); detail == "" {
		return
	}
	run.mu.Lock()
	run.label = truncateRunes(run.label+" · "+detail, 200)
	run.mu.Unlock()
}

// End closes the run. state is "done", "failed" or "cancelled"; errText is
// what the user sees for the last two. A refusal that came back at once is
// not kept: the screen showed it and no work was done.
func (run *TaskRun) End(state, errText string) {
	if id := currentGoroutineID(); id != 0 {
		taskRunBound.Delete(id)
	}
	took := time.Since(run.Started)
	run.mu.Lock()
	run.ended = true
	keep := !run.dropped && (took >= taskRunShowAfter || (run.Keep && state == "done"))
	label, done, total, result, outcome := run.label, run.done, run.total, run.result, run.outcome
	run.mu.Unlock()
	if outcome != nil {
		keep = true // its row is in already
		done, total, result = int64(outcome.Done), int64(outcome.Done+len(outcome.Skipped)+outcome.Left), outcome.forTask()
	}
	if keep {
		if err := saveTaskRun(run, state, errText, label, done, total, result); err != nil {
			log.Printf("[TASKS] %s could not be kept: %v", run.Type, err)
		}
	}
	// Taken off only after the row is in, so no read falls between the two.
	taskRuns.Lock()
	delete(taskRuns.byID, run.ID)
	taskRuns.Unlock()
}

func saveTaskRun(run *TaskRun, state, errText, label string, done, total int64, result map[string]interface{}) error {
	schema, err := db.GetTenantSchema(run.TenantID)
	if err != nil {
		return err
	}
	status := map[string]string{"done": "Succeeded", "cancelled": "Cancelled"}[state]
	if status == "" {
		status = "Failed"
	}
	if _, press := result["done_n"]; state == "done" && total > 0 && !press {
		done = total
	}
	pct := 0
	if total > 0 {
		pct = int(done * 100 / total)
	}
	var resultJSON interface{}
	if result != nil {
		raw, _ := json.Marshal(result)
		resultJSON = string(raw)
	}
	_, err = db.DB.Exec(fmt.Sprintf(`
		INSERT INTO %s.async_jobs (id, job_type, status, attempts, actor, label, module, progress_done, progress_total, progress_pct,
			result, last_error, created_at, started_at, updated_at, completed_at)
		VALUES ($1, $2, $3, 1, $4, $5, $6, $7, $8, $9, $10::jsonb, $11, $12, $12, $13, $13)
		ON CONFLICT (id) DO UPDATE SET status = EXCLUDED.status, label = EXCLUDED.label, progress_done = EXCLUDED.progress_done,
			progress_total = EXCLUDED.progress_total, progress_pct = EXCLUDED.progress_pct, result = EXCLUDED.result,
			last_error = EXCLUDED.last_error, updated_at = EXCLUDED.updated_at, completed_at = EXCLUDED.completed_at`, schema),
		run.ID, truncateRunes(run.Type, 200), status, run.UserID, label, run.Module, done, total, pct,
		resultJSON, truncateRunes(errText, 2000), run.Started, time.Now())
	pastTaskTimes.Lock()
	delete(pastTaskTimes.m, schema+"|"+run.Type) // the next one is timed with this one
	pastTaskTimes.Unlock()
	return err
}

// liveTaskRuns is the user's runs being worked on now.
func liveTaskRuns(tenantID, userID string, now time.Time) []MyTask {
	taskRuns.Lock()
	mine := []*TaskRun{}
	for _, run := range taskRuns.byID {
		if run.TenantID == tenantID && run.UserID == userID {
			mine = append(mine, run)
		}
	}
	taskRuns.Unlock()
	out := []MyTask{}
	for _, run := range mine {
		run.mu.Lock()
		show := !run.dropped && !run.ended && (run.Keep || now.Sub(run.Started) >= taskRunShowAfter)
		t := MyTask{ID: "run:" + run.ID, Kind: "run", Type: run.Type, Module: run.Module, Label: run.label,
			State: "running", Pct: -1, Done: run.done, Total: run.total, CreatedAt: run.Started}
		run.mu.Unlock()
		if !show {
			continue
		}
		if t.Total > 0 {
			t.Pct = int(t.Done * 100 / t.Total)
		}
		out = append(out, t)
	}
	return out
}

// ---- time left from past runs ---------------------------------------------------

// pastTaskTimes remembers how long each kind of action usually takes, so a
// list read every few seconds does not ask the database again.
var pastTaskTimes = struct {
	sync.Mutex
	m map[string]pastTaskTime
}{m: map[string]pastTaskTime{}}

type pastTaskTime struct {
	sec int64
	at  time.Time
}

// A kind that has never run is asked about again soon: its first run may have
// just finished.
const (
	pastTaskTTL = 10 * time.Minute
	neverRunTTL = 30 * time.Second
)

// usualTaskSeconds is the middle of the last five good runs of one kind of
// action, or 0 when it has never run. query returns that number; key names
// the kind.
func usualTaskSeconds(key string, query func() *sql.Row) int64 {
	now := time.Now()
	pastTaskTimes.Lock()
	p, ok := pastTaskTimes.m[key]
	pastTaskTimes.Unlock()
	if age := now.Sub(p.at); ok && (age < neverRunTTL || (p.sec > 0 && age < pastTaskTTL)) {
		return p.sec
	}
	var sec sql.NullFloat64
	if err := query().Scan(&sec); err != nil && err != sql.ErrNoRows {
		return 0
	}
	p = pastTaskTime{at: now}
	if sec.Valid && sec.Float64 > 0 {
		p.sec = int64(sec.Float64 + 0.5)
	}
	pastTaskTimes.Lock()
	if len(pastTaskTimes.m) > 5000 { // clients × actions; far above any real count
		pastTaskTimes.m = map[string]pastTaskTime{}
	}
	pastTaskTimes.m[key] = p
	pastTaskTimes.Unlock()
	return p.sec
}

func usualJobSeconds(schema, jobType string) int64 {
	return usualTaskSeconds(schema+"|"+jobType, func() *sql.Row {
		return db.DB.QueryRow(fmt.Sprintf(`SELECT percentile_cont(0.5) WITHIN GROUP (ORDER BY s) FROM (
			SELECT EXTRACT(EPOCH FROM completed_at - started_at) AS s FROM %s.async_jobs
			WHERE job_type = $1 AND status = 'Succeeded' AND started_at IS NOT NULL AND completed_at IS NOT NULL
			ORDER BY completed_at DESC LIMIT 5) last`, schema), jobType)
	})
}

// guessFromPast fills in a bar and a time left for a running action that
// cannot count its own rows, from what it usually takes. About marks both as
// an estimate; the bar stops at 95 until the action really ends.
func (t *MyTask) guessFromPast(usual int64) {
	if usual <= 0 || t.State != "running" || t.Total > 0 || t.ElapsedSec < 0 {
		return
	}
	t.About = true
	if t.Pct = int(t.ElapsedSec * 100 / usual); t.Pct > 95 {
		t.Pct = 95
	}
	if usual > t.ElapsedSec {
		t.EtaSec = usual - t.ElapsedSec
	}
}

// ---- modules ----------------------------------------------------------------------

// TaskModules are the sidebar's modules a long action can belong to, by the
// id each has in public/index.html ("module-<key>").
var TaskModules = []string{"pos", "finance", "fulfillment", "crm", "reports", "procurement", "inventory", "wms",
	"hr", "manufacturing", "pim", "admin"}

// taskModuleOf maps a module entitlement, or the first part of a route's
// capability, to its sidebar module. Anything else is work under Settings.
var taskModuleOf = map[string]string{
	"pos": "pos", "checkout": "pos", "store_app": "pos", "custom_orders": "pos", "pinelabs": "pos",
	"finance": "finance", "gst": "finance", "expenses": "finance", "assets": "finance", "approval": "finance",
	"oms": "fulfillment", "sales": "fulfillment", "availability": "fulfillment", "reserve": "fulfillment", "wholesale": "fulfillment",
	"crm_loyalty": "crm", "clevertap": "crm", "service": "crm",
	"reports":     "reports",
	"procurement": "procurement", "rfq": "procurement", "supplier_portal": "procurement",
	"inventory": "inventory", "stickers": "inventory", "optimization": "inventory", "labels": "inventory",
	"wms": "wms", "hr": "hr",
	"manufacturing": "manufacturing", "quality": "manufacturing",
	"pim": "pim", "images": "pim",
}

// taskModuleOfDoctype is for the masters a module works on daily but the
// shared "core", "sales" and "master data" modules own.
var taskModuleOfDoctype = map[string]string{"Item": "pim", "Vendor": "procurement", "Customer": "crm", "Employee": "hr", "Location": "inventory",
	"Brand": "pim", "Category": "pim", "Color": "pim", "Size": "pim", "Style": "pim", "Model": "pim", "ProductType": "pim",
	"UOM": "pim", "UOMConversion": "pim", "HSNCode": "pim", "Batch": "inventory", "SerialNumber": "inventory",
	"CostCenter": "finance", "LegalEntity": "finance", "Department": "hr", "PriceListVersion": "pim"}

// TaskModuleFor is the sidebar module of a module key or capability name.
func TaskModuleFor(key string) string {
	key, _, _ = strings.Cut(key, ".")
	if m := taskModuleOf[key]; m != "" {
		return m
	}
	return "admin"
}

// TaskModuleForDoctype is the sidebar module an import of doctype shows under.
func TaskModuleForDoctype(tenantID, doctype string) string {
	if m := taskModuleOfDoctype[doctype]; m != "" {
		return m
	}
	key, err := ModuleForDoctype(tenantID, doctype)
	if err != nil {
		return "admin"
	}
	if key == "sales" { // the sidebar keeps bills, offers and tills under POS
		return "pos"
	}
	return TaskModuleFor(key)
}

// TaskDoctypeName reads a record type as words: "PurchaseOrder" is "Purchase Order".
func TaskDoctypeName(doctype string) string { return humanizeDoctype(doctype) }
