// engines: finds the records a workflow is for, does the work, and keeps the log.

package engines

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"wholeops_erp/db"
	"wholeops_erp/internal/formula"

	"github.com/lib/pq"
)

// A record is acted on when it comes to fit a workflow, and again only after
// it has stopped fitting it: workflow_records holds which records fit now.
// One that reached the value and went on before anyone looked (a one-click
// order passes five statuses in a second) is found in the change log.
// That mark and the run that will do the work are saved together, so a
// restart neither loses a record nor does it twice.
//
// A run is one piece of work. It is queued as a job, so a mail server or a web
// address that is down is tried again, and then shown as Failed with Try again.

const (
	workflowJob = "workflow_run"

	workflowCollecting = "Collecting" // still being added to, in this look
	workflowWaiting    = "Waiting"
	workflowDone       = "Done"
	workflowFailed     = "Failed"
	workflowNotSent    = "Not sent" // nothing left the server, and why
	workflowHeld       = "Held"     // more at once than anyone meant: a person decides

	// workflowEachMost is how many single messages or tasks one look makes by
	// itself. An import of 20,000 items must not send 20,000 emails.
	workflowEachMost = 50
	workflowAllMost  = 20000
	workflowLogDays  = 90
)

func init() {
	RegisterJobHandler(workflowJob, doWorkflowRun)
	changeReaders = append(changeReaders, changeReader{name: "workflows", wants: workflowReaderWants, take: runWorkflowsOnChanges, finish: finishWorkflowLook})
	everyMinute = append(everyMinute, runDueWorkflows, clearWorkflowLog)
}

func workflowReaderWants(schema string) ([]string, error) {
	var out []string
	err := scanRows(db.DB, fmt.Sprintf(`SELECT DISTINCT data->>'doctype' FROM %s.documents WHERE doctype = $1 AND deleted_at IS NULL AND status = 'Active' AND data->>'when' IN ($2, $3)`, schema), func(scan func(...interface{}) error) error {
		var d string
		err := scan(&d)
		out = append(out, d)
		return err
	}, WorkflowDoctype, WhenReaches, WhenAdded)
	return out, err
}

// activeWorkflows compiles the ones that are on. What each may read was
// settled when it was saved, by its writer.
func activeWorkflows(tenantID, schema string, wanted func(Workflow) bool) ([]*compiledWorkflow, error) {
	all, err := readWorkflows(schema, true)
	if err != nil {
		return nil, err
	}
	catalogs := map[string]*ruleCatalog{}
	var out []*compiledWorkflow
	for _, w := range all {
		if !wanted(w) {
			continue
		}
		c := catalogs[w.Doctype]
		if c == nil {
			if c, err = loadWorkflowCatalog(tenantID, "Super Admin", w.Doctype); err != nil {
				return nil, err
			}
			catalogs[w.Doctype] = c
		}
		compiled, problem := compileWorkflow(c, w)
		if problem != nil { // a field it uses was removed
			noteWorkflow(schema, w.Code, "Stopped: "+problem.Message)
			continue
		}
		out = append(out, compiled)
	}
	return out, nil
}

func noteWorkflow(schema, code, result string) {
	_, _ = execAsActor("Workflow", fmt.Sprintf(`
		UPDATE %s.documents SET data = data || jsonb_build_object('last_run_at', $1::text, 'last_result', $2::text)
		 WHERE id = $3 AND doctype = $4 AND data->>'last_result' IS DISTINCT FROM $2`, schema), time.Now().UTC().Format(workflowStamp), result, code, WorkflowDoctype)
}

// ---- reading a record ----------------------------------------------------------

// workflowLookup reads the values of one batch of records: their own fields,
// and for a record about an item the item's fields and product groups.
type workflowLookup struct {
	tenantID, schema string
	items            map[string]map[string]interface{}
	groups           map[string][]string
}

func newWorkflowLookup(tenantID, schema string, w *compiledWorkflow, docs []changedDoc) (*workflowLookup, error) {
	l := &workflowLookup{tenantID: tenantID, schema: schema}
	needItems, needGroups := false, false
	for _, s := range w.sources {
		needItems = needItems || s.kind == "item"
		needGroups = needGroups || s.kind == "groups"
	}
	if needItems {
		var ids []string
		for _, d := range docs {
			ids = append(ids, workflowItemOf(d))
		}
		l.items = map[string]map[string]interface{}{}
		items, err := changedDocs(schema, []string{"Item"}, ids)
		if err != nil {
			return nil, err
		}
		for _, it := range items {
			l.items[it.ID] = it.Data
		}
	}
	if needGroups {
		l.groups = map[string][]string{}
		var codes, names []string
		err := scanRows(db.DB, fmt.Sprintf(`SELECT id, COALESCE(NULLIF(data->>'name', ''), id) FROM %s.documents WHERE doctype = 'PIMProductGroup' AND deleted_at IS NULL AND COALESCE(status, '') <> 'Inactive' ORDER BY 2`, schema), func(scan func(...interface{}) error) error {
			var id, name string
			err := scan(&id, &name)
			codes, names = append(codes, id), append(names, name)
			return err
		})
		if err != nil {
			return nil, err
		}
		for i, code := range codes {
			members, err := ResolvePIMProductGroupItemCodes(tenantID, code)
			if err != nil {
				continue // a group whose own conditions are broken holds nothing
			}
			for _, m := range members {
				l.groups[m] = append(l.groups[m], names[i])
			}
		}
	}
	return l, nil
}

func workflowItemOf(d changedDoc) string {
	field := workflowItemField[d.Doctype]
	if field == "" || field == "id" {
		return d.ID
	}
	return strField(d.Data, field)
}

func (l *workflowLookup) read(d changedDoc, s ruleSource) formula.Value {
	switch s.kind {
	case "item":
		return formula.ValueOf(l.items[workflowItemOf(d)][s.key])
	case "groups":
		return formula.TextValue(strings.Join(l.groups[workflowItemOf(d)], ", "))
	}
	switch {
	case s.key == "id":
		return formula.TextValue(d.ID)
	case strings.EqualFold(s.key, "status"):
		return formula.TextValue(firstNonEmpty(d.Status, strField(d.Data, "status")))
	}
	return formula.ValueOf(d.Data[s.key])
}

func (l *workflowLookup) names(w *compiledWorkflow, d changedDoc) formula.Lookup {
	return func(name string) formula.Value { return l.read(d, w.sources[strings.ToLower(name)]) }
}

// fits is whether a record is one for this workflow as it stands now.
func (w *compiledWorkflow) fits(l *workflowLookup, d changedDoc) (bool, error) {
	if d.Deleted {
		return false, nil
	}
	if w.When == WhenAdded && (w.started.IsZero() || d.CreatedAt.Before(w.started)) {
		return false, nil
	}
	return w.matches(l, d)
}

// matches is the same without asking when a record was added.
func (w *compiledWorkflow) matches(l *workflowLookup, d changedDoc) (bool, error) {
	if w.Field != "" && w.When != WhenAdded && l.read(d, ruleSource{"doc", w.Field}).String() != w.Value {
		return false, nil
	}
	return w.holds(l, d)
}

// holds is whether the If is true of a record.
func (w *compiledWorkflow) holds(l *workflowLookup, d changedDoc) (bool, error) {
	if d.Deleted {
		return false, nil
	}
	if w.only == nil {
		return true, nil
	}
	v, err := w.only.Run(l.names(w, d))
	return err == nil && v.Truth(), err
}

// render fills a message's {names} for a record.
func (l *workflowLookup) render(w *compiledWorkflow, parts []messagePart, d changedDoc) string {
	var b strings.Builder
	for _, p := range parts {
		if p.f == nil {
			b.WriteString(p.text)
			continue
		}
		if v, err := p.f.Run(l.names(w, d)); err == nil {
			b.WriteString(v.String())
		}
	}
	return strings.TrimSpace(b.String())
}

// ---- after a change --------------------------------------------------------------

func runWorkflowsOnChanges(ctx context.Context, tenantID, schema string, changes []changedDoc) error {
	flows, err := activeWorkflows(tenantID, schema, func(w Workflow) bool { return w.When != WhenSchedule })
	if err != nil {
		return err
	}
	for _, w := range flows {
		if err := ctx.Err(); err != nil {
			return err
		}
		var docs []changedDoc
		for _, d := range changes {
			if d.Doctype == w.Doctype {
				docs = append(docs, d)
			}
		}
		if len(docs) == 0 {
			continue
		}
		if err := w.look(tenantID, schema, docs); err != nil {
			return err
		}
	}
	return nil
}

// look finds which records have come to fit, and which no longer do.
func (w *compiledWorkflow) look(tenantID, schema string, docs []changedDoc) error {
	l, err := newWorkflowLookup(tenantID, schema, w, docs)
	if err != nil {
		return err
	}
	ids := make([]string, len(docs))
	for i, d := range docs {
		ids[i] = d.ID
	}
	tx, err := db.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := SetAuditActorTx(tx, "Workflow"); err != nil {
		return err
	}
	inside := map[string]bool{}
	err = scanRows(tx, fmt.Sprintf(`SELECT record_id, inside FROM %s.workflow_records WHERE workflow = $1 AND record_id = ANY($2) FOR UPDATE`, schema), func(scan func(...interface{}) error) error {
		var id string
		var in bool
		err := scan(&id, &in)
		inside[id] = in
		return err
	}, w.Code, pq.Array(ids))
	if err != nil {
		return err
	}
	var came, left, through []string
	var gone []changedDoc // not at the value now, and not known to have been
	var wrong error
	for _, d := range docs {
		fits, err := w.fits(l, d)
		if err != nil {
			wrong = fmt.Errorf("%s: %w", d.ID, err)
		}
		switch {
		case fits && !inside[d.ID]:
			came = append(came, d.ID)
		case !fits && inside[d.ID]:
			left = append(left, d.ID)
		case !fits && w.When == WhenReaches && !d.Deleted && l.read(d, ruleSource{"doc", w.Field}).String() != w.Value:
			gone = append(gone, d)
		}
	}
	passed, err := w.passedThrough(tx, schema, gone)
	if err != nil {
		return err
	}
	stay := len(came)
	for _, d := range gone {
		if !passed[d.ID] {
			continue
		}
		through = append(through, d.ID)
		if holds, err := w.holds(l, d); err != nil {
			wrong = fmt.Errorf("%s: %w", d.ID, err)
		} else if holds {
			came = append(came, d.ID)
		}
	}
	if len(came)+len(left)+len(through) > 0 {
		for _, m := range []struct {
			ids []string
			in  bool
		}{{came[:stay], true}, {left, false}, {through, false}} {
			if len(m.ids) == 0 {
				continue
			}
			if _, err := tx.Exec(fmt.Sprintf(`
				INSERT INTO %s.workflow_records (workflow, record_id, inside) SELECT $1, unnest($2::text[]), $3
				ON CONFLICT (workflow, record_id) DO UPDATE SET inside = EXCLUDED.inside, at = LOCALTIMESTAMP`, schema), w.Code, pq.Array(m.ids), m.in); err != nil {
				return err
			}
		}
	}
	if len(came) > 0 {
		res, err := tx.Exec(fmt.Sprintf(`UPDATE %s.workflow_runs SET records = records || $2::text[] WHERE workflow = $1 AND status = $3`, schema), w.Code, pq.Array(came), workflowCollecting)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			if err := insertWorkflowRun(tx, schema, w.Workflow, workflowCollecting, came); err != nil {
				return err
			}
		}
	}
	if len(left) > 0 {
		// What was asked about a record that has moved on is no longer open.
		if _, err := tx.Exec(fmt.Sprintf(`
			UPDATE %s.documents SET status = 'Done', data = data || jsonb_build_object('status', 'Done', 'done_by', 'Moved on', 'done_at', $3::text), updated_at = CURRENT_TIMESTAMP
			 WHERE doctype = $1 AND status = 'Open' AND deleted_at IS NULL AND data->>'workflow' = $2 AND data->>'record_id' = ANY($4)`, schema),
			WorkflowTaskDoctype, w.Code, time.Now().UTC().Format(workflowStamp), pq.Array(left)); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if wrong != nil {
		noteWorkflow(schema, w.Code, "If could not be worked out - "+truncateRunes(wrong.Error(), 200))
	}
	return nil
}

// passedThrough is which of these records have been at the workflow's value
// since they were last looked at, by the change log.
func (w *compiledWorkflow) passedThrough(tx *sql.Tx, schema string, docs []changedDoc) (map[string]bool, error) {
	out := map[string]bool{}
	if len(docs) == 0 || w.startedAt == "" {
		return out, nil
	}
	ids := make([]string, len(docs))
	for i, d := range docs {
		ids[i] = d.ID
	}
	const lead = "Fields changed: "
	err := scanRows(tx, fmt.Sprintf(`
		SELECT l.entity_id, l.details FROM %s.audit_logs l LEFT JOIN %s.workflow_records r ON r.workflow = $1 AND r.record_id = l.entity_id
		 WHERE l.entity_type = $2 AND l.entity_id = ANY($3) AND l.created_at > GREATEST($4::timestamp, r.at) AND l.details LIKE $5 AND strpos(l.details, $6) > 0`, schema, schema), func(scan func(...interface{}) error) error {
		var id, details string
		if err := scan(&id, &details); err != nil {
			return err
		}
		var changes map[string]struct{ Old, New interface{} }
		if json.NewDecoder(strings.NewReader(strings.TrimPrefix(details, lead))).Decode(&changes) != nil {
			return nil // not a change of fields
		}
		c := changes[w.Field]
		if formula.ValueOf(c.Old).String() == w.Value || formula.ValueOf(c.New).String() == w.Value {
			out[id] = true
		}
		return nil
	}, w.Code, w.Doctype, pq.Array(ids), w.startedAt, lead+"%", `"`+w.Field+`"`)
	return out, err
}

func insertWorkflowRun(q interface {
	Exec(string, ...interface{}) (sql.Result, error)
}, schema string, w Workflow, status string, records []string) error {
	_, err := q.Exec(fmt.Sprintf(`INSERT INTO %s.workflow_runs (id, workflow, name, action, doctype, status, records) VALUES ($1, $2, $3, $4, $5, $6, $7)`, schema),
		NewDocID("WR"), w.Code, w.Name, w.Do, w.Doctype, status, pq.Array(records))
	return err
}

// finishWorkflowLook sends off what one look collected: one run for all the
// records, or one for each. A run left behind by a restart goes now too.
func finishWorkflowLook(ctx context.Context, tenantID, schema string) error {
	type run struct {
		id, workflow string
		records      []string
	}
	var runs []run
	err := scanRows(db.DB, fmt.Sprintf(`SELECT id, workflow, records FROM %s.workflow_runs WHERE status = $1`, schema), func(scan func(...interface{}) error) error {
		var r run
		err := scan(&r.id, &r.workflow, pq.Array(&r.records))
		runs = append(runs, r)
		return err
	}, workflowCollecting)
	if err != nil {
		return err
	}
	for _, r := range runs {
		if err := releaseWorkflowRun(schema, r.id, false); err != nil {
			return err
		}
	}
	return queueWorkflowRuns(ctx, schema)
}

// releaseWorkflowRun makes a collected run ready: split into one for each
// record when the workflow says so, or held when those are very many and
// nobody has said yes.
func releaseWorkflowRun(schema, id string, agreed bool) error {
	tx, err := db.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var code, status string
	var records []string
	if err := tx.QueryRow(fmt.Sprintf(`SELECT workflow, status, records FROM %s.workflow_runs WHERE id = $1 FOR UPDATE`, schema), id).Scan(&code, &status, pq.Array(&records)); err != nil {
		return err
	}
	if status != workflowCollecting && status != workflowHeld {
		return nil
	}
	var each bool
	if err := tx.QueryRow(fmt.Sprintf(`SELECT COALESCE((SELECT (data->>'each')::boolean FROM %s.documents WHERE id = $1 AND doctype = $2), FALSE)`, schema), code, WorkflowDoctype).Scan(&each); err != nil {
		return err
	}
	switch {
	case each && len(records) > workflowEachMost && !agreed:
		_, err = tx.Exec(fmt.Sprintf(`UPDATE %s.workflow_runs SET status = $2, note = $3 WHERE id = $1`, schema), id, workflowHeld, fmt.Sprintf("%d at once - press Go ahead to do them all", len(records)))
	case each && len(records) > 1:
		if _, err = tx.Exec(fmt.Sprintf(`
			INSERT INTO %s.workflow_runs (id, workflow, name, action, doctype, status, records)
			SELECT $1 || '-' || n, workflow, name, action, doctype, $2, ARRAY[r] FROM %s.workflow_runs, unnest(records) WITH ORDINALITY AS u(r, n) WHERE id = $1`, schema, schema), id, workflowWaiting); err == nil {
			_, err = tx.Exec(fmt.Sprintf(`DELETE FROM %s.workflow_runs WHERE id = $1`, schema), id)
		}
	default:
		_, err = tx.Exec(fmt.Sprintf(`UPDATE %s.workflow_runs SET status = $2, note = '' WHERE id = $1`, schema), id, workflowWaiting)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

// queueWorkflowRuns queues every ready run that has no job yet.
func queueWorkflowRuns(ctx context.Context, schema string) error {
	var ids []string
	err := scanRows(db.DB, fmt.Sprintf(`SELECT id FROM %s.workflow_runs WHERE status = $1 AND job_id = '' ORDER BY created_at, id`, schema), func(scan func(...interface{}) error) error {
		var id string
		err := scan(&id)
		ids = append(ids, id)
		return err
	}, workflowWaiting)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := queueWorkflowRun(schema, id, "workflow:"+id); err != nil {
			return err
		}
	}
	if len(ids) > 0 {
		WakeJobRunner(schema)
	}
	return nil
}

func queueWorkflowRun(schema, id, key string) error {
	job, err := enqueueJobInSchema(SystemJobContext("workflows"), schema, workflowJob, map[string]interface{}{"run": id}, key, "")
	if err != nil {
		return err
	}
	_, err = db.DB.Exec(fmt.Sprintf(`UPDATE %s.workflow_runs SET job_id = $2 WHERE id = $1`, schema), id, job)
	return err
}

// ---- on a schedule -----------------------------------------------------------------

// runDueWorkflows starts the schedules whose time has come.
func runDueWorkflows(ctx context.Context, tenantID, schema string) error {
	now := time.Now().UTC()
	flows, err := activeWorkflows(tenantID, schema, func(w Workflow) bool {
		return w.When == WhenSchedule && w.NextRunAt != "" && w.NextRunAt <= now.Format(workflowStamp)
	})
	if err != nil || len(flows) == 0 {
		return err
	}
	for _, w := range flows {
		// One server takes it: the next time is written only over the old one.
		res, err := execAsActor("Workflow", fmt.Sprintf(`
			UPDATE %s.documents SET data = data || jsonb_build_object('next_run_at', $3::text) WHERE id = $1 AND doctype = $2 AND status = 'Active' AND data->>'next_run_at' = $4`, schema),
			w.Code, WorkflowDoctype, nextWorkflowRun(w.Day, w.Time, now).UTC().Format(workflowStamp), w.NextRunAt)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			continue
		}
		records, err := w.fittingNow(ctx, tenantID, schema, workflowAllMost)
		if err != nil {
			noteWorkflow(schema, w.Code, "Could not run: "+truncateRunes(err.Error(), 200))
			continue
		}
		if len(records) == 0 {
			noteWorkflow(schema, w.Code, "Nothing to do on "+now.In(BusinessLocation()).Format("2 Jan 15:04"))
			continue
		}
		if err := insertWorkflowRun(db.DB, schema, w.Workflow, workflowCollecting, records); err != nil {
			return err
		}
	}
	return finishWorkflowLook(ctx, tenantID, schema)
}

// fittingNow is every record that fits at this moment, at most limit.
func (w *compiledWorkflow) fittingNow(ctx context.Context, tenantID, schema string, limit int) ([]string, error) {
	var out []string
	for last := ""; len(out) < limit; {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		q, args := fmt.Sprintf(`SELECT id FROM %s.documents WHERE doctype = $1 AND deleted_at IS NULL AND id > $2`, schema), []interface{}{w.Doctype, last}
		if w.Field != "" && w.When != WhenAdded {
			q, args = q+` AND `+workflowFieldSQL(w.Field)+` = $3`, append(args, w.Value)
		}
		var ids []string
		err := scanRows(db.DB, q+fmt.Sprintf(` ORDER BY id LIMIT %d`, changeWatchPage), func(scan func(...interface{}) error) error {
			var id string
			err := scan(&id)
			ids = append(ids, id)
			return err
		}, args...)
		if err != nil {
			return nil, err
		}
		if len(ids) == 0 {
			break
		}
		last = ids[len(ids)-1]
		if w.only == nil {
			out = append(out, ids...)
			continue
		}
		docs, err := changedDocs(schema, []string{w.Doctype}, ids)
		if err != nil {
			return nil, err
		}
		l, err := newWorkflowLookup(tenantID, schema, w, docs)
		if err != nil {
			return nil, err
		}
		for _, d := range docs {
			fits, err := w.matches(l, d)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", d.ID, err)
			}
			if fits {
				out = append(out, d.ID)
			}
		}
	}
	return out[:min(len(out), limit)], nil
}

// ---- doing it -----------------------------------------------------------------------

// errNotSent is work that did not leave the server and will not by trying again.
type errNotSent struct{ why string }

func (e errNotSent) Error() string { return e.why }

// doWorkflowRun does one run. An error is tried again by the job runner.
func doWorkflowRun(ctx context.Context, schema string, job Job) (map[string]interface{}, error) {
	id := strField(job.Payload, "run")
	var code, status string
	var records []string
	err := db.DB.QueryRow(fmt.Sprintf(`SELECT workflow, status, records FROM %s.workflow_runs WHERE id = $1`, schema), id).Scan(&code, &status, pq.Array(&records))
	if err == sql.ErrNoRows || (err == nil && status != workflowWaiting) {
		return map[string]interface{}{"skipped": true}, nil
	}
	if err != nil {
		return nil, err
	}
	note, err := func() (string, error) {
		tenantID, err := tenantIDForSchema(schema)
		if err != nil {
			return "", err
		}
		w, err := workflowByCode(tenantID, schema, code)
		if err != nil {
			return "", errNotSent{err.Error()}
		}
		return w.do(ctx, tenantID, schema, id, records)
	}()
	var stays errNotSent
	last := job.MaxAttempts > 0 && job.Attempts+1 >= job.MaxAttempts
	switch {
	case err == nil:
		status = workflowDone
	case errors.As(err, &stays):
		status, note, err = workflowNotSent, stays.why, nil
	case last:
		status, note = workflowFailed, plainReason(err)
	default:
		status, note = workflowWaiting, "Trying again: "+plainReason(err)
	}
	note = truncateRunes(note, 400)
	if _, uErr := db.DB.Exec(fmt.Sprintf(`UPDATE %s.workflow_runs SET status = $2, note = $3, attempts = attempts + 1, done_at = CASE WHEN $2 = 'Waiting' THEN NULL ELSE LOCALTIMESTAMP END WHERE id = $1`, schema), id, status, note); uErr != nil {
		return nil, uErr
	}
	if status != workflowWaiting {
		noteWorkflow(schema, code, fmt.Sprintf("%s: %s", status, note))
	}
	return map[string]interface{}{"status": status, "note": note}, err
}

// plainReason is what the log says to people: a database's own words mean
// nothing to them. Those stay on the job, which keeps the whole error.
func plainReason(err error) string {
	var pe *pq.Error
	if errors.As(err, &pe) {
		return "it could not be saved (" + string(pe.Code) + ")"
	}
	return err.Error()
}

func workflowByCode(tenantID, schema, code string) (*compiledWorkflow, error) {
	all, err := readWorkflows(schema, false)
	if err != nil {
		return nil, err
	}
	for _, w := range all {
		if w.Code != code {
			continue
		}
		c, err := loadWorkflowCatalog(tenantID, "Super Admin", w.Doctype)
		if err != nil {
			return nil, err
		}
		compiled, problem := compileWorkflow(c, w)
		if problem != nil {
			return nil, problem
		}
		// A file or a web address is given its columns: read them too.
		for _, col := range compiled.Columns {
			if s, ok := c.byName[strings.ToLower(col)]; ok {
				compiled.sources[strings.ToLower(col)] = s
			}
		}
		return compiled, nil
	}
	return nil, errors.New("this workflow was deleted")
}

func (w *compiledWorkflow) do(ctx context.Context, tenantID, schema, runID string, records []string) (string, error) {
	docs, err := changedDocs(schema, []string{w.Doctype}, records)
	if err != nil {
		return "", err
	}
	live := docs[:0]
	for _, d := range docs {
		if !d.Deleted {
			live = append(live, d)
		}
	}
	if len(live) == 0 {
		return "", errNotSent{"the records were deleted"}
	}
	l, err := newWorkflowLookup(tenantID, schema, w, live)
	if err != nil {
		return "", err
	}
	if w.Do != DoTask && GetSettingBool(tenantID, SettingFreezeExports) {
		return "", errNotSent{"exports are paused for this business"}
	}
	switch w.Do {
	case DoTask:
		return w.makeTask(schema, runID, l, live)
	case DoEmail:
		return w.email(tenantID, runID, l, live)
	case DoSFTP:
		return w.sftp(ctx, tenantID, schema, runID, l, live)
	case DoPublish:
		return w.publish(tenantID, live)
	}
	return w.call(ctx, tenantID, schema, runID, l, live)
}

// title is the subject for one record, or for many one line that says how many.
func (w *compiledWorkflow) title(l *workflowLookup, docs []changedDoc) string {
	if len(docs) == 1 || !anyFormula(w.subject) {
		return truncateRunes(l.render(w, w.subject, docs[0]), 250)
	}
	return fmt.Sprintf("%s: %d", w.Name, len(docs))
}

// text is the message: once when it says the same for every record, else a
// line for each.
func (w *compiledWorkflow) text(l *workflowLookup, docs []changedDoc) string {
	const most = 200
	if len(docs) == 1 || !anyFormula(w.message) {
		return l.render(w, w.message, docs[0])
	}
	var lines []string
	for _, d := range docs[:min(len(docs), most)] {
		lines = append(lines, d.ID+": "+l.render(w, w.message, d))
	}
	if n := len(docs) - most; n > 0 {
		lines = append(lines, fmt.Sprintf("and %d more", n))
	}
	return strings.Join(lines, "\n")
}

// makeTask puts the work in the inbox of everyone with the role, at the
// record's own store. The run's number is the task's, so a retry makes none.
func (w *compiledWorkflow) makeTask(schema, runID string, l *workflowLookup, docs []changedDoc) (string, error) {
	id := "WT-" + strings.TrimPrefix(runID, "WR-")
	task := map[string]interface{}{"code": id, "title": w.title(l, docs), "detail": truncateRunes(w.text(l, docs), 2000), "role": w.Role, "workflow": w.Code,
		"record_type": w.Doctype, "records": len(docs), "status": "Open"}
	if len(docs) == 1 {
		task["record_id"] = docs[0].ID
		for _, f := range []string{"location", "location_code", "store", "to_warehouse", "return_location", "warehouse"} {
			if s := strField(docs[0].Data, f); s != "" {
				task["location"] = s
				break
			}
		}
	}
	body, err := json.Marshal(task)
	if err != nil {
		return "", err
	}
	_, err = execAsActor("Workflow", fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, 'Open', %s) ON CONFLICT (id) DO NOTHING`, schema, ownerSQL(schema, "$4")), id, WorkflowTaskDoctype, string(body), "Workflow")
	return "Task for " + w.Role, err
}

func (w *compiledWorkflow) email(tenantID, runID string, l *workflowLookup, docs []changedDoc) (string, error) {
	m := OutboxEmail{To: w.To, Subject: w.title(l, docs), Body: w.text(l, docs)}
	if anyFormula(w.to) {
		m.To = l.render(w, w.to, docs[0])
		if strings.TrimSpace(m.To) == "" {
			return "", errNotSent{"the record has no email address"}
		}
		if _, err := MailRecipients(m.To); err != nil {
			return "", errNotSent{err.Error()}
		}
	}
	if w.File != FileNone {
		f, err := w.file(tenantID, l, docs)
		if err != nil {
			return "", err
		}
		m.Attach, m.AttachType, m.AttachName = f.data, f.kind, workflowFileName(w.Name, f.ext, time.Now())
		if n := len(f.left); n > 0 {
			m.Body += fmt.Sprintf("\n\n%d left out: %s", n, skippedList(f.left))
		}
	} else if len(docs) > 1 && !anyFormula(w.message) {
		var ids []string
		for _, d := range docs[:min(len(docs), 200)] {
			ids = append(ids, d.ID)
		}
		m.Body += "\n\n" + strings.Join(ids, "\n")
	}
	status, note := SendOutboxEmail(tenantID, m)
	switch status {
	case EmailSent:
		LogAuditEvent(tenantID, "Workflow", "DATA_EXPORT", "SUCCESS", fmt.Sprintf("%s %s: %d records emailed", w.Code, runID, len(docs)))
		return fmt.Sprintf("Emailed %d to %s", len(docs), maskEmailAddress(m.To)), nil
	case EmailFailed:
		return "", errors.New(note)
	case EmailUnconfirmed: // 578.13: a retry could send it twice
		return "", JobStopError{errors.New(note)}
	}
	return "", errNotSent{note}
}

type workflowFile struct {
	data      []byte
	kind, ext string
	left      []PIMExportSkip
}

// file is the records as the workflow's list, or in its export template.
func (w *compiledWorkflow) file(tenantID string, l *workflowLookup, docs []changedDoc) (workflowFile, error) {
	if w.File == FileList {
		data, err := w.list(l, docs)
		return workflowFile{data: data, kind: "text/csv", ext: "csv"}, err
	}
	var items []string
	for _, d := range docs {
		items = append(items, workflowItemOf(d))
	}
	out, err := RunPIMExport(tenantID, w.Template, PIMExportFilter{Format: w.Format, Items: items})
	if err != nil {
		return workflowFile{}, errNotSent{err.Error()}
	}
	if out.Rows == 0 {
		why := "the template left every item out"
		if len(out.Skipped) > 0 {
			why += " - " + out.Skipped[0].Item + ": " + out.Skipped[0].Reason
		}
		return workflowFile{}, errNotSent{why}
	}
	return workflowFile{data: out.Data, kind: out.ContentType, ext: out.Extension, left: out.Skipped}, nil
}

func skippedList(skipped []PIMExportSkip) string {
	var parts []string
	for _, s := range skipped[:min(len(skipped), 20)] {
		parts = append(parts, s.Item+" ("+s.Reason+")")
	}
	return strings.Join(parts, ", ")
}

func workflowFileName(name, ext string, at time.Time) string {
	clean := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return r
		}
		return '-'
	}, truncateRunes(name, 60))
	return fmt.Sprintf("%s-%s.%s", strings.Trim(clean, "-"), at.In(BusinessLocation()).Format("2006-01-02-150405"), strings.TrimPrefix(ext, "."))
}

// list is the records as a CSV of the workflow's columns.
func (w *compiledWorkflow) list(l *workflowLookup, docs []changedDoc) ([]byte, error) {
	var b bytes.Buffer
	out := NewSafeCSVWriter(&b)
	row := make([]string, len(w.Columns))
	for i, c := range w.Columns {
		row[i] = firstNonEmpty(w.labels[c], c)
	}
	if err := out.Write(row); err != nil {
		return nil, err
	}
	for _, d := range docs {
		for i, c := range w.Columns {
			row[i] = l.read(d, w.sources[strings.ToLower(c)]).String()
		}
		if err := out.Write(row); err != nil {
			return nil, err
		}
	}
	out.Flush()
	return b.Bytes(), out.Error()
}

// mayLeaveTheServer is nil when this client's records may go to an outside
// address now.
func mayLeaveTheServer(schema, host string) error {
	if sandbox, _ := IsSandboxSchema(schema); sandbox {
		noteSandboxSuppressed(schema, "workflow -> "+host)
		return errNotSent{"sandbox client: nothing was sent"}
	}
	if ok, reason := OutsideCallsAllowed(schema); !ok {
		return errNotSent{firstNonEmpty(reason, "outside calls are off") + ": nothing was sent"}
	}
	return nil
}

// call posts the records to the workflow's web address, signed like every
// other webhook. The run's number stays the same when it is tried again, so
// the other side can tell a repeat.
func (w *compiledWorkflow) call(ctx context.Context, tenantID, schema, runID string, l *workflowLookup, docs []changedDoc) (string, error) {
	if err := mayLeaveTheServer(schema, sandboxHostOf(w.URL)); err != nil {
		return "", err
	}
	if err := validateWebhookURL(w.URL); err != nil {
		return "", errNotSent{err.Error()}
	}
	rows := make([]map[string]interface{}, len(docs))
	for i, d := range docs {
		row := map[string]interface{}{"id": d.ID}
		for _, c := range w.Columns {
			row[c] = l.read(d, w.sources[strings.ToLower(c)]).String()
		}
		rows[i] = row
	}
	payload := map[string]interface{}{"workflow": w.Name, "type": w.Doctype, "records": rows}
	if text := w.text(l, docs); text != "" {
		payload["message"] = text
	}
	if _, err := workflowPost(ctx, w.URL, w.Secret, "workflow.run", payload, runID, webhookMeta{EventID: runID}); err != nil {
		return "", err
	}
	LogAuditEvent(tenantID, "Workflow", "DATA_EXPORT", "SUCCESS", fmt.Sprintf("%s %s: %d records to %s", w.Code, runID, len(docs), sandboxHostOf(w.URL)))
	return fmt.Sprintf("Sent %d to %s", len(docs), sandboxHostOf(w.URL)), nil
}

// workflowPost is a variable so a test can stand in for the other side.
var workflowPost = sendWebhookEnvelope

// ---- the workflow page: trying one, its log -------------------------------------

// WorkflowCheck is what a workflow being written would do now.
type WorkflowCheck struct {
	Problem *RuleProblem `json:"problem,omitempty"`
	// Fitting is how many records fit at this moment ("5000+" past that).
	Fitting string `json:"fitting"`
	Record  string `json:"record,omitempty"` // the one the message is shown for
	Subject string `json:"subject,omitempty"`
	Message string `json:"message,omitempty"`
	To      string `json:"to,omitempty"`
	Next    string `json:"next,omitempty"` // a schedule's next time
}

const workflowCheckMost = 5000

// CheckWorkflow reads a workflow being written; nothing is sent.
func CheckWorkflow(ctx context.Context, tenantID, userID, role string, w Workflow) (*WorkflowCheck, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	out := &WorkflowCheck{}
	var problem *RuleProblem
	if err := workflowWriter(tenantID, userID, role, w.Doctype); err != nil {
		if errors.As(err, &problem) {
			out.Problem = problem
			return out, nil
		}
		return nil, err
	}
	c, err := loadWorkflowCatalog(tenantID, role, w.Doctype)
	if err != nil {
		return nil, err
	}
	compiled, problem := compileWorkflow(c, w)
	if problem != nil {
		out.Problem = problem
		return out, nil
	}
	if w.When == WhenSchedule {
		out.Next = nextWorkflowRun(w.Day, w.Time, time.Now()).Format("Mon 2 Jan, 15:04")
	}
	ids, err := compiled.fittingNow(ctx, tenantID, schema, workflowCheckMost)
	if err != nil {
		out.Problem = &RuleProblem{Part: "if", Message: err.Error()}
		return out, nil
	}
	if out.Fitting = fmt.Sprint(len(ids)); len(ids) == workflowCheckMost {
		out.Fitting += "+"
	}
	// With none fitting now, the newest record shows how the message reads.
	sample := ids
	if len(sample) == 0 {
		err := scanRows(db.DB, fmt.Sprintf(`SELECT id FROM %s.documents WHERE doctype = $1 AND deleted_at IS NULL ORDER BY updated_at DESC LIMIT 1`, schema), func(scan func(...interface{}) error) error {
			var id string
			err := scan(&id)
			sample = append(sample, id)
			return err
		}, w.Doctype)
		if err != nil {
			return nil, err
		}
	}
	if len(sample) == 0 {
		return out, nil
	}
	docs, err := changedDocs(schema, []string{w.Doctype}, sample[:1])
	if err != nil || len(docs) == 0 {
		return out, err
	}
	l, err := newWorkflowLookup(tenantID, schema, compiled, docs)
	if err != nil {
		return nil, err
	}
	out.Record, out.Subject, out.Message = docs[0].ID, l.render(compiled, compiled.subject, docs[0]), l.render(compiled, compiled.message, docs[0])
	if anyFormula(compiled.to) {
		out.To = l.render(compiled, compiled.to, docs[0])
	}
	return out, nil
}

// TryWorkflow does a saved workflow once, for the newest record that fits it
// (a schedule: for all that fit), whether or not it is on.
func TryWorkflow(ctx context.Context, tenantID, userID, role, code string) (string, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return "", err
	}
	w, err := workflowByCode(tenantID, schema, code)
	if err != nil {
		return "", &ValidationError{Code: "GLOBAL-0004", Message: err.Error()}
	}
	if err := workflowWriter(tenantID, userID, role, w.Doctype); err != nil {
		return "", err
	}
	records, err := w.fittingNow(ctx, tenantID, schema, workflowAllMost)
	if err != nil {
		return "", err
	}
	if len(records) == 0 {
		return "", &ValidationError{Code: "GLOBAL-0019", Message: "no record fits this workflow now"}
	}
	if w.When != WhenSchedule {
		if err := db.DB.QueryRow(fmt.Sprintf(`SELECT id FROM %s.documents WHERE id = ANY($1) ORDER BY updated_at DESC, id LIMIT 1`, schema), pq.Array(records)).Scan(&records[0]); err != nil {
			return "", err
		}
		records = records[:1]
	}
	id := NewDocID("WR")
	if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.workflow_runs (id, workflow, name, action, doctype, status, records) VALUES ($1, $2, $3, $4, $5, $6, $7)`, schema),
		id, w.Code, w.Name, w.Do, w.Doctype, workflowCollecting, pq.Array(records)); err != nil {
		return "", err
	}
	LogAuditEvent(tenantID, userID, "WORKFLOW_TRIED", "SUCCESS", fmt.Sprintf("%s %q for %d records", w.Code, w.Name, len(records)))
	if err := releaseWorkflowRun(schema, id, false); err != nil {
		return "", err
	}
	return id, queueWorkflowRuns(ctx, schema)
}

// WorkflowRun is one line of the log.
type WorkflowRun struct {
	ID       string    `json:"id"`
	Workflow string    `json:"workflow"`
	Name     string    `json:"name"`
	Action   string    `json:"action"`
	Doctype  string    `json:"doctype"`
	Status   string    `json:"status"`
	Note     string    `json:"note"`
	Records  int       `json:"records"`
	First    string    `json:"first"` // a few of their numbers
	At       time.Time `json:"at"`
}

// ListWorkflowRuns is the newest runs, of one workflow or of all.
func ListWorkflowRuns(tenantID, workflow string, limit int) ([]WorkflowRun, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	out := []WorkflowRun{}
	err = scanRows(db.DB, fmt.Sprintf(`
		SELECT id, workflow, name, action, doctype, status, note, cardinality(records), array_to_string(records[1:3], ', '), created_at AT TIME ZONE current_setting('TimeZone')
		  FROM %s.workflow_runs WHERE ($1 = '' OR workflow = $1) ORDER BY created_at DESC, id DESC LIMIT $2`, schema), func(scan func(...interface{}) error) error {
		var r WorkflowRun
		err := scan(&r.ID, &r.Workflow, &r.Name, &r.Action, &r.Doctype, &r.Status, &r.Note, &r.Records, &r.First, &r.At)
		out = append(out, r)
		return err
	}, workflow, limit)
	return out, err
}

// RetryWorkflowRun tries a failed or unsent run again, or lets a held one go.
func RetryWorkflowRun(ctx context.Context, tenantID, userID, id string) error {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	var status string
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT status FROM %s.workflow_runs WHERE id = $1`, schema), id).Scan(&status); err != nil {
		return &ValidationError{Code: "GLOBAL-0004", Message: "this run is no longer in the log"}
	}
	LogAuditEvent(tenantID, userID, "WORKFLOW_RUN_RETRIED", "SUCCESS", id+" was "+status)
	switch status {
	case workflowHeld:
		if err := releaseWorkflowRun(schema, id, true); err != nil {
			return err
		}
		return queueWorkflowRuns(ctx, schema)
	case workflowFailed, workflowNotSent:
		res, err := db.DB.Exec(fmt.Sprintf(`UPDATE %s.workflow_runs SET status = $2, note = '', job_id = '', done_at = NULL WHERE id = $1 AND status = $3`, schema), id, workflowWaiting, status)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil
		}
		if err := queueWorkflowRun(schema, id, "workflow:"+NewDocID(id)); err != nil {
			return err
		}
		WakeJobRunner(schema)
		return nil
	}
	return &ValidationError{Code: "GLOBAL-0019", Message: "this run is done or on its way"}
}

// clearWorkflowLog drops runs older than the log keeps.
func clearWorkflowLog(_ context.Context, _, schema string) error {
	_, err := db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.workflow_runs WHERE created_at < LOCALTIMESTAMP - make_interval(days => $2) AND status <> $1`, schema), workflowWaiting, workflowLogDays)
	return err
}

// ---- tasks ------------------------------------------------------------------------------

// WorkflowTasksFor is the open tasks of one person: their role's, at the
// stores they work at.
func WorkflowTasksFor(schema, role string, access StoreAccess, limit int) ([]TaskInboxItem, error) {
	stores := []string{access.Home}
	for s := range access.Stores {
		stores = append(stores, s)
	}
	var out []TaskInboxItem
	err := scanRows(db.DB, fmt.Sprintf(`
		SELECT id, COALESCE(data->>'title', ''), COALESCE(data->>'detail', ''), COALESCE(data->>'record_type', ''), COALESCE(data->>'record_id', ''), created_at
		  FROM %s.documents WHERE doctype = $1 AND status = 'Open' AND deleted_at IS NULL AND data->>'role' = $2
		   AND ($3 OR COALESCE(data->>'location', '') = '' OR data->>'location' = ANY($4)) ORDER BY created_at LIMIT $5`, schema), func(scan func(...interface{}) error) error {
		var id, title, detail, recordType, recordID string
		var at time.Time
		if err := scan(&id, &title, &detail, &recordType, &recordID, &at); err != nil {
			return err
		}
		out = append(out, TaskInboxItem{Source: "Task", Title: title, Reason: detail, DocType: recordType, DocID: recordID, TaskID: id, View: "record",
			WaitingSince: at, Overdue: time.Since(at) > 24*time.Hour, NextStep: "Open it, then press Done"})
		return nil
	}, WorkflowTaskDoctype, role, access.All, pq.Array(stores), limit)
	return out, err
}

// FinishWorkflowTask marks a task done, by someone it was for.
func FinishWorkflowTask(tenantID, userID, role, id string) error {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	d, status, err := fetchDocData(tenantID, WorkflowTaskDoctype, id)
	if err != nil {
		return &ValidationError{Code: "GLOBAL-0004", Message: "this task no longer exists"}
	}
	if role != strField(d, "role") && !HasFullAccess(role) {
		return &ValidationError{Code: "GLOBAL-0011", Message: "this task is for " + strField(d, "role")}
	}
	if location := strField(d, "location"); location != "" && !HasFullAccess(role) {
		access, err := UserStoreAccess(tenantID, userID)
		if err != nil {
			return err
		}
		if !access.All && !access.Allows(location) {
			return &ValidationError{Code: "GLOBAL-0011", Message: "this task is for another store"}
		}
	}
	if status != "Open" {
		return nil // pressed twice, or the record moved on
	}
	body, _ := json.Marshal(map[string]interface{}{"status": "Done", "done_by": userID, "done_at": time.Now().UTC().Format(workflowStamp)})
	_, err = execAsActor(userID, fmt.Sprintf(`UPDATE %s.documents SET status = 'Done', data = data || $2::jsonb, updated_at = CURRENT_TIMESTAMP WHERE id = $1 AND doctype = $3 AND status = 'Open'`, schema), id, string(body), WorkflowTaskDoctype)
	return err
}
