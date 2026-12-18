package engines

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"wholeops_erp/db"
)

// 578.2 and 578.4: what is posted is one pay run, exactly as it was read, and
// a press that runs out of time says where it stopped and goes on from there.

// draftRun is the Draft payslips of the period that starts on from, with the
// marks a screen would hold.
func draftRun(w wfWorld, from string) DraftPayRun {
	w.t.Helper()
	runs, err := DraftPayRuns(context.Background(), w.tenant, nil, false)
	if err != nil {
		w.t.Fatal(err)
	}
	for _, r := range runs {
		if r.PeriodFrom == from {
			return r
		}
	}
	return DraftPayRun{}
}

func (w wfWorld) payslip(id, employee, from, to string, net float64) {
	w.insert(id, "Payslip", "Draft", map[string]interface{}{"code": id, "employee_id": employee, "period_from": from, "period_to": to,
		"status": "Draft", "gross_pay": net, "net_pay": net})
}

const payslipsBooked = `SELECT count(DISTINCT document_id) FROM $S.gl_postings WHERE document_type = 'Payslip'`

func TestPostPayslipsPostsOneRunAsRead(t *testing.T) {
	w := hrDaySetup(t)
	ctx := context.Background()
	w.payslip("PS-MAY-1", "E1", "2026-05-01", "2026-05-31", 900)
	w.payslip("PS-1", "E1", "2026-06-01", "2026-06-30", 1000)
	w.payslip("PS-2", "E2", "2026-06-01", "2026-06-30", 1100)
	w.payslip("PS-4", "E4", "2026-06-01", "2026-06-30", 1200)

	runs, err := DraftPayRuns(ctx, w.tenant, nil, false)
	if err != nil || len(runs) != 2 || runs[0].PeriodFrom != "2026-06-01" || len(runs[0].Payslips) != 3 || len(runs[1].Payslips) != 1 {
		t.Fatalf("two months are two runs, the latest first: %+v %v", runs, err)
	}
	if p := runs[0].Payslips[0]; p.ID != "PS-1" || p.Name != "Asha" || p.Store != "S1" || p.Net != 1000 || p.Rev == "" {
		t.Errorf("a payslip of the run: %+v", p)
	}
	if kept, err := DraftPayRuns(ctx, w.tenant, []string{"S2"}, true); err != nil || len(kept) != 1 || len(kept[0].Payslips) != 1 || kept[0].Payslips[0].ID != "PS-4" {
		t.Errorf("a role kept to S2 sees %+v %v", kept, err)
	}

	// A late correction between reading and posting: nothing is posted.
	run := runs[0]
	w.exec(`UPDATE $S.documents SET data = data || '{"net_pay":1500}' WHERE id = 'PS-2'`)
	_, err = PostPayslips(ctx, w.tenant, run, "", "owner")
	var refused *ValidationError
	if !errors.As(err, &refused) || refused.Code != "HRPAYR-1776" || !strings.Contains(err.Error(), "PS-2") || strings.Contains(err.Error(), "PS-1") {
		t.Fatalf("a run changed since it was read: %v", err)
	}
	// One that is not of this run is refused the same way.
	other := draftRun(w, "2026-06-01")
	other.Payslips = append(other.Payslips, runs[1].Payslips[0])
	if _, err := PostPayslips(ctx, w.tenant, other, "", "owner"); !errors.As(err, &refused) || refused.Code != "HRPAYR-1776" || !strings.Contains(err.Error(), "PS-MAY-1") {
		t.Errorf("May's payslip went with June's run: %v", err)
	}
	w.wantCount("posted by a refused press", 0, payslipsBooked)

	// Read again and posted, then sent a second time: June only, once.
	run = draftRun(w, "2026-06-01")
	if out, err := PostPayslips(ctx, w.tenant, run, "", "owner"); err != nil || out.Done != 3 || len(out.Skipped) != 0 {
		t.Fatalf("post June: %+v %v", out, err)
	}
	out, err := PostPayslips(ctx, w.tenant, run, "", "owner")
	if err != nil || out.Done != 0 || len(out.Skipped) != 3 || !strings.Contains(out.Skipped[0].Why, "already posted") {
		t.Errorf("June sent twice: %+v %v", out, err)
	}
	w.wantCount("June in the ledger", 3, payslipsBooked)
	w.wantCount("May still a draft", 1, `SELECT count(*) FROM $S.documents WHERE id = 'PS-MAY-1' AND status = 'Draft'`)
}

func TestPostPayslipsGoesOnFromWhereItStopped(t *testing.T) {
	w := hrDaySetup(t)
	for i := 1; i <= 4; i++ {
		w.payslip(fmt.Sprintf("PS-%d", i), fmt.Sprintf("E%d", i), "2026-06-01", "2026-06-30", 1000)
	}
	run := draftRun(w, "2026-06-01")
	// Out of time before the third.
	stop, cancel := context.WithDeadline(context.Background(), time.Now().Add(bulkStopEarly-time.Millisecond))
	defer cancel()
	out, err := PostPayslips(stop, w.tenant, run, run.Payslips[2].ID, "owner")
	if err != nil || out.Done != 0 || out.Left != 2 || out.Next != run.Payslips[2].ID {
		t.Fatalf("no time left: %+v %v", out, err)
	}
	if out, err = PostPayslips(context.Background(), w.tenant, run, out.Next, "owner"); err != nil || out.Done != 2 || out.Left != 0 {
		t.Fatalf("going on: %+v %v", out, err)
	}
	if out, err = PostPayslips(context.Background(), w.tenant, run, "", "owner"); err != nil || out.Done != 2 || len(out.Skipped) != 2 {
		t.Errorf("from the start again: %+v %v", out, err)
	}
	w.wantCount("each once", 4, payslipsBooked)
}

func TestRunPayrollForEveryoneStopsWhenTheUserIsGone(t *testing.T) {
	w := hrDaySetup(t)
	gone, cancel := context.WithDeadline(context.Background(), time.Now().Add(bulkStopEarly-time.Millisecond))
	defer cancel()
	run, err := RunPayrollForEveryone(gone, w.tenant, "2026-06-01", "2026-06-30", "E3", nil, false, "owner")
	if err != nil || run.Next != "E3" || run.Left == 0 || len(run.Skipped) != 0 {
		t.Fatalf("no time left: %+v %v", run, err)
	}
	all, err := RunPayrollForEveryone(context.Background(), w.tenant, "2026-06-01", "2026-06-30", "", nil, false, "owner")
	if err != nil || all.Left != 0 || all.Next != "" {
		t.Fatalf("with time: %+v %v", all, err)
	}
	rest, err := RunPayrollForEveryone(context.Background(), w.tenant, "2026-06-01", "2026-06-30", run.Next, nil, false, "owner")
	if err != nil || rest.Done+len(rest.Skipped) >= all.Done+len(all.Skipped) {
		t.Errorf("going on from E3 took everyone again: %+v of %+v %v", rest, all, err)
	}
}

// 578.4: the outcome is on the press's Progress row when the user's screen
// never got it, and a press the server died in says so.
func TestTaskRunKeepsTheOutcome(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID, me := "default", "task-run-outcome"
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		t.Fatal(err)
	}
	clean := func() { db.DB.Exec("DELETE FROM " + schema + ".async_jobs WHERE actor LIKE 'task-run-%'") }
	clean()
	t.Cleanup(clean)

	run := BeginTaskRun(tenantID, me, "POST /api/v1/hr/payslips/post-all", "hr", "Post payslips", true)
	TaskProgress(0, 5)
	out := NewBulkOutcome()
	var state, message string
	row := func() {
		t.Helper()
		if err := db.DB.QueryRow(`SELECT status, COALESCE(last_error, '') FROM `+schema+`.async_jobs WHERE id = $1`, run.ID).Scan(&state, &message); err != nil {
			t.Fatalf("the press's row: %v", err)
		}
	}
	row()
	if !strings.Contains(message, "stopped part-way") {
		t.Errorf("a server that dies now leaves: %s %q", state, message)
	}
	// Its user sees one running line, not that one too.
	list, err := ListMyTasksFor(tenantID, me, TaskQuery{})
	if err != nil || len(list) != 1 || list[0].State != "running" {
		t.Errorf("while it works: %+v %v", list, err)
	}
	out.did("a", BulkRef{}, nil)
	out.did("Asha (E1)", BulkRef{"Employee", "E1"}, errors.New("no attendance"))
	out.Left = 3
	run.End("done", "")

	task, ok := taskByID(t, tenantID, me, "run:"+run.ID, TaskQuery{})
	if !ok || task.State != "done" || fmt.Sprint(task.Result["done_n"], task.Result["skipped_n"], task.Result["left_n"]) != "1 1 3" {
		t.Fatalf("kept: %v %+v", ok, task)
	}
	if task.Result["skipped"] != nil {
		t.Error("the polled list carries every record left")
	}
	if left, err := MyTaskLeft(tenantID, me, "run:"+run.ID); err != nil || len(left) != 1 || left[0] != (BulkSkip{What: "E1", Why: "no attendance", Doctype: "Employee", ID: "E1"}) {
		t.Errorf("who was left, by number and not by name: %+v %v", left, err)
	}
	if _, err := MyTaskLeft(tenantID, "task-run-other", "run:"+run.ID); !errors.Is(err, ErrMyTaskNotFound) {
		t.Errorf("another user read it: %v", err)
	}
}

// 578.11: any number of people pressing the same thing hold one connection
// between them, and nobody waits for ever.
func TestOneAtATimeKeepsThePoolFree(t *testing.T) {
	db.InitDB(testConnStr())
	was := oneAtATimeWait
	oneAtATimeWait = 1500 * time.Millisecond
	most := db.DB.Stats().MaxOpenConnections
	db.DB.SetMaxOpenConns(8)
	t.Cleanup(func() { oneAtATimeWait = was; db.DB.SetMaxOpenConns(most) })

	started, finish := make(chan struct{}), make(chan struct{})
	first := make(chan error, 1)
	go func() {
		first <- OneAtATime(context.Background(), "t578", "drill", func() error { close(started); <-finish; return nil })
	}()
	<-started
	waiting := make(chan error, 40)
	for i := 0; i < 40; i++ {
		go func() {
			waiting <- OneAtATime(context.Background(), "t578", "drill", func() error { return errors.New("ran beside the first") })
		}()
	}
	time.Sleep(300 * time.Millisecond)
	if n := db.DB.Stats().InUse; n > 2 {
		t.Errorf("%d connections held by one press and 40 waiting", n)
	}
	// The till: another read gets its connection at once.
	quick, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var one int
	if err := db.DB.QueryRowContext(quick, `SELECT 1`).Scan(&one); err != nil {
		t.Errorf("a till read while they wait: %v", err)
	}
	if err := OneAtATime(context.Background(), "t578-other", "drill", func() error { return nil }); err != nil {
		t.Errorf("another client's press: %v", err)
	}
	leave, left := context.WithCancel(context.Background())
	left()
	if err := OneAtATime(leave, "t578", "drill", func() error { return nil }); !errors.Is(err, context.Canceled) {
		t.Errorf("a user who left while waiting: %v", err)
	}
	for i := 0; i < 40; i++ {
		var busy *ValidationError
		if err := <-waiting; !errors.As(err, &busy) || busy.Code != "GLOBAL-1775" {
			t.Fatalf("one that waited: %v", err)
		}
	}
	close(finish)
	if err := <-first; err != nil {
		t.Fatal(err)
	}
	ran := false
	if err := OneAtATime(context.Background(), "t578", "drill", func() error { ran = true; return nil }); err != nil || !ran {
		t.Errorf("after it ended: %v", err)
	}
	var locks int
	if err := db.DB.QueryRow(`SELECT count(*) FROM pg_locks WHERE locktype = 'advisory' AND objid = hashtext('t578:drill')::oid`).Scan(&locks); err != nil || locks != 0 {
		t.Errorf("locks left behind: %d %v", locks, err)
	}
	heldKeys.Lock()
	defer heldKeys.Unlock()
	if len(heldKeys.m) != 0 {
		t.Errorf("keys left behind: %v", heldKeys.m)
	}
}
