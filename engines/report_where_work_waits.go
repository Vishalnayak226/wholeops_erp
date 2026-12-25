// engines: the "Where work waits" report - how long records sit in each step of every module,
// how often they are sent back, and what is stuck there now.

package engines

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"wholeops_erp/db"

	"github.com/lib/pq"
)

// Item 661.1: process mining over the ERP's own history. Every status change
// is already in audit_logs, written by the documents trigger in the change's
// own transaction, so the time a record spent in a step is the time between
// two of its rows. Nothing new is stored and no module needs its own code: a
// record type with a status is covered the day it exists.

// WhereWorkWaitsReportID is the report's id. It reads across every module's
// records, so it needs the audit log right like the Audit trail
// (reportNeedsAuditRight).
const WhereWorkWaitsReportID = "where-work-waits"

// workWaitDefaultDays is the window the usual and slow times are measured over
// when the run names no From date.
const workWaitDefaultDays = 90

// workWaitDrillRows caps the records listed behind one step, longest wait first.
const workWaitDrillRows = 500

// workWaitFinished are statuses with no next step: a later move out of one is a
// correction or a reopening, not work that was waiting.
var workWaitFinished = map[string]bool{"Active": true, "Inactive": true, "Rejected": true, "Cancelled": true, "Closed": true,
	"Completed": true, "Posted": true, "Paid": true, "Resolved": true, "Expired": true, "Ended": true, "Discarded": true,
	"Reversed": true, "Failed": true}

// workWaitNotOnward are moves that are not the next step: giving up, or going
// back to be done again.
var workWaitNotOnward = map[string]bool{"Active": true, "Inactive": true, "Rejected": true, "Cancelled": true, "Expired": true,
	"Discarded": true, "Reversed": true, "Failed": true}

// workWaitBack are the steps an approved record returns to when it is reopened.
var workWaitBack = map[string]bool{"Draft": true, "Pending Approval": true, "Applied": true, "Submitted": true}

// workWaitOpen are statuses that wait on someone by their own name, for record
// types with no status rules.
var workWaitOpen = map[string]bool{"Draft": true, "Pending": true, "Pending Approval": true, "Open": true, "Requested": true,
	"Planned": true, "In Progress": true, "On Hold": true}

// workWaitMaster are the only waiting statuses of a master: its approval is
// work, but a serial in stock or a batch in quarantine is just its state.
var workWaitMaster = map[string]bool{"Draft": true, "Pending": true, "Pending Approval": true}

func init() {
	RegisterReport(ReportDefinition{ID: WhereWorkWaitsReportID, Label: "Where work waits", Category: "Admin", StoreKey: "-",
		Params: []ReportParam{
			{Key: "from", Label: "From", Type: "date"}, {Key: "to", Label: "To", Type: "date"},
			{Key: "module", Label: "Module", Type: "text"},
			{Key: "record_type", Label: "Record type", Type: "text"},
		},
		Columns: []ReportColumn{
			{Key: "step", Label: "Step"}, {Key: "module", Label: "Module"},
			{Key: "waiting", Label: "Waiting now", Total: true}, {Key: "late", Label: "Late", Total: true},
			{Key: "longest_days", Label: "Longest wait (days)"},
			{Key: "passed", Label: "Passed", Total: true}, {Key: "usual_days", Label: "Usual days"},
			{Key: "slow_days", Label: "Slow days"}, {Key: "sent_back", Label: "Sent back", Total: true},
		},
		HasDrillDown: true,
		Run: func(tenantID string, p map[string]string) ([]map[string]interface{}, error) {
			steps, err := workWaitSteps(tenantID, p)
			if err != nil {
				return nil, err
			}
			out := make([]map[string]interface{}, 0, len(steps))
			for _, s := range steps {
				row := map[string]interface{}{"step": s.label(), "module": s.module, "waiting": len(s.waiting), "late": nil,
					"longest_days": nil, "passed": s.passed, "usual_days": nil, "slow_days": nil, "sent_back": s.sentBack}
				if len(s.waiting) > 0 {
					row["longest_days"] = workWaitDays(s.waiting[0].seconds)
				}
				if len(s.stays) > 0 {
					row["late"] = s.late()
					row["usual_days"], row["slow_days"] = workWaitDays(s.percentile(0.5)), workWaitDays(s.percentile(0.9))
				}
				out = append(out, row)
			}
			return out, nil
		},
		DrillDown: func(tenantID, rowKey string, p map[string]string) ([]map[string]interface{}, error) {
			steps, err := workWaitSteps(tenantID, p)
			if err != nil {
				return nil, err
			}
			out := []map[string]interface{}{}
			for _, s := range steps {
				if s.label() != rowKey {
					continue
				}
				for i, w := range s.waiting {
					if i == workWaitDrillRows {
						break
					}
					out = append(out, map[string]interface{}{"record": w.id, "since": catStamp(w.since), "waiting_days": workWaitDays(w.seconds)})
				}
			}
			return out, nil
		},
	})
}

type workWaitKey struct{ doctype, status string }

type workWaitRecord struct {
	id      string
	since   time.Time
	seconds float64
}

// workWaitStep is one status of one record type.
type workWaitStep struct {
	workWaitKey
	module   string
	passed   int       // times a record left the step in the window
	stays    []float64 // seconds those stays took, where the start is known, shortest first
	sentBack int
	waiting  []workWaitRecord // longest wait first
}

func (s *workWaitStep) label() string { return humanizeDoctype(s.doctype) + " · " + s.status }

// percentile is the nearest-rank value, so it is always a time a record took.
func (s *workWaitStep) percentile(p float64) float64 {
	return s.stays[int(math.Ceil(p*float64(len(s.stays))))-1]
}

// late counts the records waiting longer than nine in ten took; it needs a timed stay.
func (s *workWaitStep) late() int {
	slow, n := s.percentile(0.9), 0
	for _, w := range s.waiting {
		if w.seconds > slow {
			n++
		}
	}
	return n
}

// waited is every waiting record's time together: what puts the worst step first.
func (s *workWaitStep) waited() (total float64) {
	for _, w := range s.waiting {
		total += w.seconds
	}
	return total
}

func workWaitDays(seconds float64) float64 { return math.Round(seconds/86400*100) / 100 }

// workWaitOnward says whether a move is a record going on to its next step.
func workWaitOnward(from, to string) bool {
	if from == to || from == "" || workWaitFinished[from] {
		return false
	}
	// A draft that goes live has moved on; anything else becoming Active is a state.
	if workWaitNotOnward[to] {
		return from == "Draft" && to == "Active"
	}
	return !workWaitBack[to] || workWaitOpen[from] || workWaitBack[from] || from == "Recount Requested"
}

// workWaitStatusRow picks the trigger's own rows for a status change. Rows from
// before the trigger named its record carry no entity_type and are not read.
const workWaitStatusRow = `a.action LIKE 'UPDATE\_%%' AND a.details ~ '"status": \{"new": "'`

// workWaitSteps measures every step that waits on someone, worst first.
func workWaitSteps(tenantID string, p map[string]string) ([]*workWaitStep, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	noise := make([]string, 0, len(activityNoise))
	for d := range activityNoise {
		noise = append(noise, d)
	}

	// The record types asked for, with their module.
	type kind struct {
		module string
		master bool
	}
	kinds := map[string]kind{}
	var names []string
	rows, err := dbQuery(fmt.Sprintf(`SELECT dm.name, COALESCE(pm.display_name, ''), COALESCE(dm.document_type, 'Master') = 'Master'
		  FROM %s.doctype_meta dm LEFT JOIN public.modules pm ON pm.module_key = dm.module_key
		 WHERE NOT (dm.name = ANY($1)) AND COALESCE(pm.display_name, '') ILIKE '%%' || $2 || '%%'`, schema),
		pq.Array(noise), strings.TrimSpace(p["module"]))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	want := strings.ToLower(strings.ReplaceAll(p["record_type"], " ", ""))
	for rows.Next() {
		var name string
		var k kind
		if err := rows.Scan(&name, &k.module, &k.master); err != nil {
			return nil, err
		}
		if strings.Contains(strings.ToLower(name), want) || strings.Contains(strings.ToLower(strings.ReplaceAll(humanizeDoctype(name), " ", "")), want) {
			kinds[name] = k
			names = append(names, name)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// The moves each type is allowed, then (below) the moves its records made.
	waits := map[workWaitKey]bool{}
	move := func(doctype, from, to string) {
		if workWaitOnward(from, to) && (!kinds[doctype].master || workWaitMaster[from]) {
			waits[workWaitKey{doctype, from}] = true
		}
	}
	rules, err := dbQuery(fmt.Sprintf(`SELECT data->>'entity', COALESCE(data->>'from_status', ''), COALESCE(data->>'to_status', '')
		  FROM %s.documents WHERE doctype = 'StatusTransitionRule' AND status = 'Active' AND deleted_at IS NULL
		   AND COALESCE(data->>'allowed', 'Yes') = 'Yes' AND data->>'entity' = ANY($1)`, schema), pq.Array(names))
	if err != nil {
		return nil, err
	}
	defer rules.Close()
	for rules.Next() {
		var entity, from, to string
		if err := rules.Scan(&entity, &from, &to); err != nil {
			return nil, err
		}
		move(entity, from, to)
	}
	if err := rules.Err(); err != nil {
		return nil, err
	}

	// History starts at the first row that names its record. A stay that began
	// before it has no known start, so it is not timed.
	var floor time.Time
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT COALESCE((SELECT created_at FROM %s.audit_logs a WHERE entity_type IS NOT NULL
		   AND (action LIKE 'CREATE\_%%' OR action LIKE 'UPDATE\_%%') ORDER BY created_at LIMIT 1), LOCALTIMESTAMP)`, schema)).Scan(&floor); err != nil {
		return nil, err
	}

	from, to := strings.TrimSpace(p["from"]), strings.TrimSpace(p["to"])
	window := "a.created_at >= LOCALTIMESTAMP - make_interval(days => $2::int)"
	args := []interface{}{pq.Array(names), workWaitDefaultDays}
	if from != "" {
		window, args[1] = "a.created_at >= public.erp_day_start($2::date)", from
	} else if to != "" {
		window, args[1] = fmt.Sprintf("a.created_at >= public.erp_day_start($2::date - %d)", workWaitDefaultDays), to
	}
	until := ""
	if to != "" {
		args = append(args, to)
		until = " AND a.created_at < public.erp_day_start($3::date + 1)"
	}
	steps := map[workWaitKey]*workWaitStep{}
	step := func(k workWaitKey) *workWaitStep {
		if steps[k] == nil {
			steps[k] = &workWaitStep{workWaitKey: k, module: kinds[k.doctype].module}
		}
		return steps[k]
	}
	// Every status change of each record that moved in the window: the ones
	// before it say when the first stay began and which steps it had been in.
	moves, err := dbQuery(fmt.Sprintf(`
		WITH moved AS (SELECT DISTINCT a.entity_type, a.entity_id FROM %[1]s.audit_logs a
		                WHERE a.entity_type = ANY($1) AND %[2]s%[3]s AND `+workWaitStatusRow+`)
		SELECT a.entity_type, a.entity_id, a.created_at, %[2]s,
		       COALESCE(substring(a.details from '"status": \{"new": "[^"]*", "old": "([^"]*)"'), ''),
		       COALESCE(substring(a.details from '"status": \{"new": "([^"]*)"'), ''), d.created_at
		  FROM moved m
		  JOIN %[1]s.audit_logs a ON a.entity_type = m.entity_type AND a.entity_id = m.entity_id
		  LEFT JOIN %[1]s.documents d ON d.id = m.entity_id AND d.doctype = m.entity_type
		 WHERE `+workWaitStatusRow+`%[3]s
		 ORDER BY a.entity_type, a.entity_id, a.seq`, schema, window, until), args...)
	if err != nil {
		return nil, err
	}
	defer moves.Close()
	var record workWaitKey // the record being read: its type and id
	var entered time.Time
	var reached map[string]int // the order it first reached each status in
	for moves.Next() {
		var doctype, id, old, new string
		var at time.Time
		var inWindow bool
		var made *time.Time
		if err := moves.Scan(&doctype, &id, &at, &inWindow, &old, &new, &made); err != nil {
			return nil, err
		}
		if (workWaitKey{doctype, id}) != record {
			record, reached, entered = workWaitKey{doctype, id}, map[string]int{}, time.Time{}
			if made != nil && !made.Before(floor) {
				entered = *made
			}
		}
		if _, seen := reached[old]; !seen {
			reached[old] = len(reached)
		}
		if _, seen := reached[new]; !seen {
			reached[new] = len(reached)
		}
		if old != "" && inWindow {
			move(doctype, old, new)
			s := step(workWaitKey{doctype, old})
			s.passed++
			if !entered.IsZero() && !at.Before(entered) {
				s.stays = append(s.stays, at.Sub(entered).Seconds())
			}
			if new == "Rejected" || reached[new] < reached[old] {
				s.sentBack++
			}
		}
		entered = at
	}
	if err := moves.Err(); err != nil {
		return nil, err
	}

	// What waits now, in the steps that lead somewhere and the ones whose name
	// says they are open.
	var types, statuses []string
	for _, name := range names {
		for status := range workWaitOpen {
			if !kinds[name].master {
				waits[workWaitKey{name, status}] = true
			}
		}
	}
	for k := range waits {
		types, statuses = append(types, k.doctype), append(statuses, k.status)
	}
	// Since: the change that put the record in this status, else when it was
	// made; a record older than the history has at least waited since its last save.
	open, err := dbQuery(fmt.Sprintf(`
		SELECT d.doctype, d.status, d.id, w.since, GREATEST(EXTRACT(EPOCH FROM LOCALTIMESTAMP - w.since), 0)::float8
		  FROM unnest($1::text[], $2::text[]) k(doctype, status)
		  JOIN %[1]s.documents d ON d.doctype = k.doctype AND d.status = k.status AND d.deleted_at IS NULL
		  LEFT JOIN LATERAL (SELECT a.created_at FROM %[1]s.audit_logs a
		                      WHERE a.entity_type = d.doctype AND a.entity_id = d.id AND `+workWaitStatusRow+`
		                      ORDER BY a.created_at DESC, a.seq DESC LIMIT 1) last ON true
		 CROSS JOIN LATERAL (SELECT COALESCE(last.created_at, CASE WHEN d.created_at >= $3::timestamp THEN d.created_at
		                                                          ELSE COALESCE(d.updated_at, d.created_at) END)) w(since)
		 WHERE w.since IS NOT NULL
		 ORDER BY w.since, d.id`, schema), pq.Array(types), pq.Array(statuses), floor.Format("2006-01-02 15:04:05.999999"))
	if err != nil {
		return nil, err
	}
	defer open.Close()
	for open.Next() {
		var k workWaitKey
		var w workWaitRecord
		if err := open.Scan(&k.doctype, &k.status, &w.id, &w.since, &w.seconds); err != nil {
			return nil, err
		}
		s := step(k)
		s.waiting = append(s.waiting, w)
	}
	if err := open.Err(); err != nil {
		return nil, err
	}

	var out []*workWaitStep
	for k, s := range steps {
		if waits[k] {
			sort.Float64s(s.stays)
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if a, b := out[i].waited(), out[j].waited(); a != b {
			return a > b
		}
		if out[i].passed != out[j].passed {
			return out[i].passed > out[j].passed
		}
		return out[i].label() < out[j].label()
	})
	return out, nil
}
