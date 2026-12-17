package engines

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lib/pq"
	"wholeops_erp/db"
)

// 556.6: a workflow acts once when a record comes to fit it, never on what was
// there before, never twice, and says what did not go out and why.

type wfWorld struct{ vrWorld }

func wfSetup(t *testing.T) wfWorld {
	tenant, schema, insert := stage135Tenant(t)
	jobWakes.Store(schema, true) // jobs() below is the only runner; the real one would do each run a second time
	t.Cleanup(func() { jobWakes.Delete(schema) })
	w := wfWorld{vrWorld{t, tenant, schema, insert}}
	w.ownersAreUsers()
	return w
}

func (w wfWorld) saveFlow(f Workflow) *Workflow {
	w.t.Helper()
	f.Status = "Active"
	saved, err := SaveWorkflow(w.tenant, "owner", "Super Admin", f)
	if err != nil {
		w.t.Fatalf("save %q: %v", f.Name, err)
	}
	return saved
}

func (w wfWorld) order(id, status string) {
	w.insert(id, "SalesOrder", status, map[string]interface{}{"order_status": status, "status": status, "customer_name": "Asha", "hold_reason": "Address"})
}

func (w wfWorld) move(id, status string) {
	w.exec(`UPDATE $S.documents SET status = $2::text, data = data || jsonb_build_object('status', $2::text, 'order_status', $2::text) WHERE id = $1`, id, status)
}

// minute is one round of the watcher, and the jobs it queued.
func (w wfWorld) minute() {
	w.t.Helper()
	watchChanges(context.Background(), w.schema)
	w.jobs()
}

// jobs does every queued run, as the job runner would.
func (w wfWorld) jobs() {
	w.t.Helper()
	var ids []string
	if err := scanRows(db.DB, `SELECT id FROM `+w.schema+`.workflow_runs WHERE status = 'Waiting' AND job_id <> '' ORDER BY id`, func(scan func(...interface{}) error) error {
		var id string
		err := scan(&id)
		ids = append(ids, id)
		return err
	}); err != nil {
		w.t.Fatal(err)
	}
	for _, id := range ids {
		_, _ = doWorkflowRun(context.Background(), w.schema, Job{Payload: map[string]interface{}{"run": id}, MaxAttempts: 5})
	}
}

func (w wfWorld) count(q string, args ...interface{}) int {
	w.t.Helper()
	var n int
	if err := db.DB.QueryRow(strings.ReplaceAll(q, "$S", w.schema), args...).Scan(&n); err != nil {
		w.t.Fatal(err)
	}
	return n
}

func (w wfWorld) wantCount(what string, want int, q string, args ...interface{}) {
	w.t.Helper()
	if n := w.count(q, args...); n != want {
		w.t.Errorf("%s: %d, want %d", what, n, want)
	}
}

const openTasks = `SELECT count(*) FROM $S.documents WHERE doctype = 'WorkflowTask' AND status = 'Open'`
const allTasks = `SELECT count(*) FROM $S.documents WHERE doctype = 'WorkflowTask'`

var heldOrder = Workflow{Name: "Held", Doctype: "SalesOrder", When: WhenReaches, Field: "status", Value: "On Hold", Do: DoTask, Each: true, Role: "Store Manager",
	Subject: "Order {id} is on hold", Message: "{customer_name}: {hold_reason}"}

func TestReadyWorkflowsCanAllBeSaved(t *testing.T) {
	w := wfSetup(t)
	w.insert("WEB", "Channel", "Active", map[string]interface{}{"code": "WEB", "name": "Website"})
	w.insert("EXP-1", "PIMExportTemplate", "Active", map[string]interface{}{"code": "EXP-1", "name": "Marketplace"})
	for _, r := range readyList {
		f := r.Workflow
		if f.Field != "" && f.Value == "" {
			f.Value = "Certified"
		}
		if f.Do == DoEmail {
			f.To = "someone@example.com"
		}
		if f.File == FileTemplate {
			f.Template = "EXP-1"
		}
		if f.Do == DoPublish {
			f.Channel = "WEB"
		}
		f.Status = "Active"
		saved, err := SaveWorkflow(w.tenant, "owner", "Super Admin", f)
		if err != nil {
			t.Errorf("%s: %v", f.Name, err)
			continue
		}
		if check, err := CheckWorkflow(context.Background(), w.tenant, "owner", "Super Admin", *saved); err != nil || check.Problem != nil {
			t.Errorf("%s: %+v %v", f.Name, check, err)
		}
	}
	w.minute()
	help, err := LoadWorkflowHelp(w.tenant, "owner", "Super Admin", "")
	if err != nil || len(help.Types) == 0 || len(help.Roles) == 0 || len(help.Functions) == 0 {
		t.Fatalf("help: %+v %v", help, err)
	}
	for _, d := range help.Types {
		if APIDoctypeClass(d.Doctype) == APIDoctypeNever {
			t.Errorf("%s must not be offered", d.Doctype)
		}
	}
}

func TestWorkflowActsOnceWhenARecordComesToFit(t *testing.T) {
	w := wfSetup(t)
	w.order("SO-OLD", "On Hold")
	w.order("SO-1", "New")
	w.saveFlow(heldOrder)
	w.minute()
	w.wantCount("tasks for what was there before", 0, allTasks)

	w.move("SO-1", "On Hold")
	w.minute()
	w.minute()
	w.wantCount("tasks after it reached On Hold", 1, openTasks)
	w.want("title", w.taskField("SO-1", "title"), "Order SO-1 is on hold")
	w.want("detail", w.taskField("SO-1", "detail"), "Asha: Address")

	// Another change while it is on hold says nothing new.
	w.exec(`UPDATE $S.documents SET data = data || '{"hold_reason":"Payment"}' WHERE id = 'SO-1'`)
	w.minute()
	w.wantCount("tasks after another change", 1, allTasks)

	// It moves on: the question is closed. It comes back: it is asked again.
	w.move("SO-1", "Allocated")
	w.minute()
	w.wantCount("open tasks after it moved on", 0, openTasks)
	w.move("SO-1", "On Hold")
	w.minute()
	w.wantCount("tasks when it came back", 1, openTasks)

	// The old one leaves and returns: now it counts.
	w.move("SO-OLD", "New")
	w.minute()
	w.move("SO-OLD", "On Hold")
	w.minute()
	w.wantCount("open tasks", 2, openTasks)
}

func (w wfWorld) taskField(record, field string) string {
	w.t.Helper()
	var v string
	_ = db.DB.QueryRow(`SELECT COALESCE(data->>$2, '') FROM `+w.schema+`.documents WHERE doctype = 'WorkflowTask' AND data->>'record_id' = $1 ORDER BY created_at DESC LIMIT 1`, record, field).Scan(&v)
	return v
}

// An order processed in one click passes through a status between two looks.
func TestWorkflowSeesARecordThatPassedThrough(t *testing.T) {
	w := wfSetup(t)
	w.order("SO-FAST", "New")
	f := heldOrder
	f.Value = "Packed"
	w.saveFlow(f)
	w.minute()
	w.move("SO-FAST", "Packed")
	w.move("SO-FAST", "Dispatched")
	w.minute()
	w.minute()
	w.wantCount("tasks for an order that went on", 1, allTasks)
	w.exec(`UPDATE $S.documents SET data = data || '{"hold_reason":"none"}' WHERE id = 'SO-FAST'`)
	w.minute()
	w.wantCount("tasks after a later change", 1, allTasks)
}

func TestWorkflowOnAddedAndIf(t *testing.T) {
	w := wfSetup(t)
	w.insert("TK-OLD", "ServiceTicket", "Open", map[string]interface{}{"priority": "High", "description": "old"})
	w.saveFlow(Workflow{Name: "Urgent", Doctype: "ServiceTicket", When: WhenAdded, If: `priority IN ("High", "Urgent")`, Do: DoTask, Each: true, Role: "Store Manager", Subject: "Urgent: {description}"})
	time.Sleep(20 * time.Millisecond)
	w.insert("TK-1", "ServiceTicket", "Open", map[string]interface{}{"priority": "High", "description": "broken clasp"})
	w.insert("TK-2", "ServiceTicket", "Open", map[string]interface{}{"priority": "Low", "description": "polish"})
	w.exec(`UPDATE $S.documents SET data = data || '{"description":"old one, changed"}' WHERE id = 'TK-OLD'`)
	w.minute()
	w.wantCount("tasks", 1, allTasks)
	w.want("title", w.taskField("TK-1", "title"), "Urgent: broken clasp")
}

// Many at once wait for a person: an import must not send 20,000 messages.
func TestWorkflowHoldsAFlood(t *testing.T) {
	w := wfSetup(t)
	w.saveFlow(heldOrder)
	w.exec(`INSERT INTO $S.documents (id, doctype, status, data, created_by) SELECT 'SO-F' || n, 'SalesOrder', 'On Hold', '{"status":"On Hold"}', 'import' FROM generate_series(1, 51) n`)
	w.minute()
	w.wantCount("tasks before anyone said yes", 0, allTasks)
	runs, err := ListWorkflowRuns(w.tenant, "", 10)
	if err != nil || len(runs) != 1 || runs[0].Status != workflowHeld || runs[0].Records != 51 {
		t.Fatalf("one held run of 51: %+v %v", runs, err)
	}
	if err := RetryWorkflowRun(context.Background(), w.tenant, "owner", runs[0].ID); err != nil {
		t.Fatal(err)
	}
	w.jobs()
	w.wantCount("tasks after Go ahead", 51, openTasks)
}

func TestWorkflowCallIsTriedAgainAndNeverDoubled(t *testing.T) {
	w := wfSetup(t)
	outsideCallsEnv(t, "", "1", "") // the test stands in for the other side
	real := workflowPost
	defer func() { workflowPost = real }()
	var keys []string
	var last map[string]interface{}
	fail := true
	workflowPost = func(_ context.Context, _, _, _ string, payload map[string]interface{}, key string, _ webhookMeta) (map[string]interface{}, error) {
		keys = append(keys, key)
		raw, _ := json.Marshal(payload)
		last = nil
		_ = json.Unmarshal(raw, &last)
		if fail {
			return nil, errors.New("the other side is down")
		}
		return map[string]interface{}{"status": 200}, nil
	}
	w.order("SO-1", "New")
	w.saveFlow(Workflow{Name: "Tell the warehouse", Doctype: "SalesOrder", When: WhenReaches, Field: "status", Value: "Packed", Do: DoCall, URL: "https://example.com/hook", Columns: []string{"id", "customer_name"}})
	w.minute()
	w.move("SO-1", "Packed")
	w.minute()
	w.wantCount("still waiting after a failure", 1, `SELECT count(*) FROM $S.workflow_runs WHERE status = 'Waiting' AND note LIKE 'Trying again%' AND attempts = 1`)
	fail = false
	w.jobs()
	w.jobs()
	if len(keys) != 2 || keys[0] != keys[1] {
		t.Fatalf("two tries under one number: %v", keys)
	}
	row, _ := last["records"].([]interface{})
	if len(row) != 1 || strField(row[0].(map[string]interface{}), "customer_name") != "Asha" {
		t.Errorf("what was sent: %v", last)
	}
	w.wantCount("done once", 1, `SELECT count(*) FROM $S.workflow_runs WHERE status = 'Done' AND note LIKE 'Sent 1 to %'`)
}

func TestWorkflowOnASchedule(t *testing.T) {
	w := wfSetup(t)
	w.order("SO-1", "On Hold")
	w.order("SO-2", "On Hold")
	w.order("SO-3", "New")
	f := heldOrder
	f.When, f.Day, f.Time, f.Each = WhenSchedule, workflowEveryDay, "10:00", false
	saved := w.saveFlow(f)
	if saved.NextRunAt == "" {
		t.Fatal("a schedule has a next time")
	}
	w.minute()
	w.wantCount("tasks before its time", 0, allTasks)
	w.exec(`UPDATE $S.documents SET data = data || '{"next_run_at":"2020-01-01T00:00:00Z"}' WHERE id = $1`, saved.Code)
	w.minute()
	w.minute()
	w.wantCount("one task for both", 1, `SELECT count(*) FROM $S.documents WHERE doctype = 'WorkflowTask' AND data->>'records' = '2' AND data->>'title' = 'Held: 2'`)
	if next := w.field(saved.Code, "next_run_at"); next <= time.Now().UTC().Format(workflowStamp) {
		t.Errorf("the next time is in the past: %s", next)
	}
}

// What was collected when the server stopped goes at the next look.
func TestWorkflowPicksUpAfterARestart(t *testing.T) {
	w := wfSetup(t)
	w.order("SO-1", "On Hold")
	saved := w.saveFlow(heldOrder)
	if err := insertWorkflowRun(db.DB, w.schema, *saved, workflowCollecting, []string{"SO-1"}); err != nil {
		t.Fatal(err)
	}
	w.minute()
	w.wantCount("tasks", 1, openTasks)
}

func TestWorkflowLogSaysItInPlainWords(t *testing.T) {
	raw := fmt.Errorf("task: %w", &pq.Error{Code: "23503", Message: `insert or update on table "documents" violates foreign key constraint`})
	if got := plainReason(raw); got != "it could not be saved (23503)" {
		t.Errorf("the log says %q", got)
	}
	if got := plainReason(fmt.Errorf("the mail server did not answer")); got != "the mail server did not answer" {
		t.Errorf("the log says %q", got)
	}
}

func TestWorkflowTaskIsForItsRoleAndStore(t *testing.T) {
	w := wfSetup(t)
	w.order("SO-1", "New")
	w.saveFlow(heldOrder)
	w.minute()
	w.exec(`UPDATE $S.documents SET data = data || '{"location":"STORE-1"}' WHERE id = 'SO-1'`)
	w.move("SO-1", "On Hold")
	w.minute()
	at := func(role string, access StoreAccess) int {
		t.Helper()
		items, err := WorkflowTasksFor(w.schema, role, access, 50)
		if err != nil {
			t.Fatal(err)
		}
		return len(items)
	}
	for _, c := range []struct {
		who    string
		role   string
		access StoreAccess
		want   int
	}{
		{"its store", "Store Manager", StoreAccess{Home: "STORE-1"}, 1},
		{"a store granted", "Store Manager", StoreAccess{Home: "STORE-2", Stores: map[string]bool{"STORE-1": true, "STORE-2": true}}, 1},
		{"another store", "Store Manager", StoreAccess{Home: "STORE-2"}, 0},
		{"every store", "Store Manager", StoreAccess{All: true}, 1},
		{"another role", "Cashier", StoreAccess{All: true}, 0},
	} {
		if n := at(c.role, c.access); n != c.want {
			t.Errorf("%s sees %d tasks, want %d", c.who, n, c.want)
		}
	}
	items, _ := WorkflowTasksFor(w.schema, "Store Manager", StoreAccess{All: true}, 50)
	if err := FinishWorkflowTask(w.tenant, "someone", "Cashier", items[0].TaskID); err == nil {
		t.Error("a cashier closed a store manager's task")
	}
	for i := 0; i < 2; i++ { // pressed twice
		if err := FinishWorkflowTask(w.tenant, "owner", "Super Admin", items[0].TaskID); err != nil {
			t.Fatal(err)
		}
	}
	w.wantCount("open tasks", 0, openTasks)
}

func TestWorkflowRefusals(t *testing.T) {
	w := wfSetup(t)
	w.insert("U-KEY", "User", "Active", map[string]interface{}{"username": "x"})
	for name, c := range map[string]struct {
		change func(*Workflow)
		part   string
	}{
		"no record type":        {func(f *Workflow) { f.Doctype = "" }, "doctype"},
		"a type with secrets":   {func(f *Workflow) { f.Doctype = WorkflowDoctype }, "doctype"},
		"a field not there":     {func(f *Workflow) { f.Field = "nothing_like_it" }, "field"},
		"no value":              {func(f *Workflow) { f.Value = "" }, "value"},
		"a wrong If":            {func(f *Workflow) { f.If = "status = " }, "if"},
		"a name not there":      {func(f *Workflow) { f.Message = "Hello {custmer_name}" }, "message"},
		"an open brace":         {func(f *Workflow) { f.Subject = "Order {id" }, "subject"},
		"nobody":                {func(f *Workflow) { f.Role = "" }, "role"},
		"not an email":          {func(f *Workflow) { f.Do, f.To = DoEmail, "someone" }, "to"},
		"a file for each":       {func(f *Workflow) { f.Do, f.To, f.File = DoEmail, "a@example.com", FileList }, "file"},
		"an address not https":  {func(f *Workflow) { f.Do, f.URL = DoCall, "http://example.com" }, "url"},
		"an address inside":     {func(f *Workflow) { f.Do, f.URL = DoCall, "https://127.0.0.1/x" }, "url"},
		"a password in the URL": {func(f *Workflow) { f.Do, f.URL = DoCall, "https://a:b@example.com" }, "url"},
	} {
		f := heldOrder
		c.change(&f)
		_, err := SaveWorkflow(w.tenant, "owner", "Super Admin", f)
		var p *RuleProblem
		if !errors.As(err, &p) || p.Part != c.part {
			t.Errorf("%s: %v, want a problem with %q", name, err, c.part)
		}
	}
	// A role that may not read the records cannot have them sent to it.
	if _, err := SaveWorkflow(w.tenant, "someone", "Supplier", heldOrder); err == nil {
		t.Error("a supplier made a workflow on sales orders")
	}
	// The signing key is kept, and never shown.
	f := heldOrder
	f.Do, f.URL, f.Secret = DoCall, "https://example.com/hook", "s3cret"
	saved := w.saveFlow(f)
	if saved.Secret != "" || !saved.HasSecret {
		t.Errorf("the key came back: %+v", saved)
	}
	again := w.saveFlow(*saved)
	if w.field(again.Code, "secret") != "s3cret" {
		t.Error("saving without typing the key again lost it")
	}
	if list, err := ListWorkflows(w.tenant); err != nil || strings.Contains(fmt.Sprint(list), "s3cret") {
		t.Errorf("the list shows the key: %v", err)
	}
}

func TestNextWorkflowRun(t *testing.T) {
	loc := BusinessLocation()
	at := func(s string) time.Time {
		v, err := time.ParseInLocation("2006-01-02 15:04", s, loc)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	for _, c := range []struct{ day, clock, after, want string }{
		{workflowEveryDay, "09:00", "2026-12-16 08:59", "2026-12-16 09:00"},
		{workflowEveryDay, "09:00", "2026-12-16 09:00", "2026-12-17 09:00"},
		{"Monday", "10:30", "2026-12-16 08:00", "2026-12-21 10:30"},
		{"Wednesday", "10:30", "2026-12-16 10:30", "2026-12-23 10:30"},
		{workflowMonthStart, "07:00", "2026-12-16 08:00", "2027-01-01 07:00"},
	} {
		if got := nextWorkflowRun(c.day, c.clock, at(c.after)).In(loc).Format("2006-01-02 15:04"); got != c.want {
			t.Errorf("%s %s after %s: %s, want %s", c.day, c.clock, c.after, got, c.want)
		}
	}
}

// The signing key is kept, and no reader of the record is shown it.
func TestWorkflowSigningKeyIsNeverShown(t *testing.T) {
	w := wfSetup(t)
	saved := w.saveFlow(Workflow{Name: "Tell the warehouse", Doctype: "SalesOrder", When: WhenAdded, Do: DoCall, URL: "https://example.com/hook", Secret: "walk-key", Columns: []string{"id"}})
	if !saved.HasSecret || saved.Secret != "" {
		t.Errorf("the answer to a save: %+v", saved)
	}
	w.want("kept", w.field(saved.Code, "secret"), "walk-key")
	for _, role := range []string{"Super Admin", RoleStoreManager} {
		hidden, err := HiddenFieldsForRole(w.tenant, role, WorkflowDoctype)
		if err != nil || !slices.Contains(hidden, "secret") {
			t.Errorf("%s is shown the signing key (%v)", role, err)
		}
	}
}
