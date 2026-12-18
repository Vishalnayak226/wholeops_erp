// engines: payroll for everyone in one press - make every payslip of a period, then post them together.

package engines

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"wholeops_erp/db"

	"github.com/lib/pq"
)

// Item 562.3: payroll was one person at a time, twice - make the payslip,
// then post it. Both presses here run the single-person action for each
// person in turn (RunPayroll, PostPayslipToGL), so every check and every
// posting is the same; who could not be done is named with that action's own
// reason, and the rest go on.

// PayrollRun is what paying everyone did.
type PayrollRun struct {
	BulkOutcome
	Payslips []string `json:"payslips"`
}

// RunPayrollForEveryone makes the period's Draft payslip for every employee
// on the books in it (a store-limited role: its own stores' staff). A Draft
// already there is worked out again; a Posted one is left alone. Who joined
// or left part-way is paid for the days they were employed (562.13). startAt
// is the employee a run that ran out of time goes on from (578.4).
func RunPayrollForEveryone(ctx context.Context, tenantID, periodFrom, periodTo, startAt string, stores []string, cut bool, actorUserID string) (*PayrollRun, error) {
	for _, d := range []string{periodFrom, periodTo} {
		if _, err := dayOf(d); err != nil {
			return nil, err
		}
	}
	if periodTo < periodFrom {
		return nil, &ValidationError{Code: "GLOBAL-0002", Message: "the last date is before the first"}
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	run := &PayrollRun{BulkOutcome: BulkOutcome{Skipped: []BulkSkip{}}, Payslips: []string{}}
	err = OneAtATime(ctx, tenantID, "payroll:"+periodFrom+":"+periodTo, func() error {
		run.Track()
		people, err := peopleOnBooks(schema, "", stores, cut, periodFrom)
		if err != nil {
			return err
		}
		attendance := payrollAttendance(tenantID)
		for taskAt := bulkFrom(len(people), startAt, func(i int) string { return people[i].ID }); taskAt < len(people); taskAt++ {
			p := people[taskAt]
			TaskProgress(taskAt, len(people))
			if _, _, employed := p.employedIn(periodFrom, periodTo); !employed {
				continue
			}
			if run.Stop(ctx, len(people)-taskAt, p.ID) {
				break
			}
			id, err := runPayrollOn(tenantID, p, periodFrom, periodTo, actorUserID, attendance)
			run.did(personLabel(p), BulkRef{"Employee", p.ID}, err)
			if err == nil {
				run.Payslips = append(run.Payslips, id)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	LogAuditEvent(tenantID, actorUserID, "PAYROLL_RUN_ALL", "SUCCESS", fmt.Sprintf("Payroll %s to %s: %d payslip(s) made, %d left out, %d not reached", periodFrom, periodTo, run.Done, len(run.Skipped), run.Left))
	return run, nil
}

// employedIn gives the first and last day of from..to this person was
// employed, the joining and the leaving day both counted; ok is false when
// they were not employed in it at all. A date that is not a date is ignored.
func (p dayPerson) employedIn(from, to string) (first, last string, ok bool) {
	first, last = from, to
	if d, err := dayOf(dateHead(p.Joined)); err == nil && d.Format("2006-01-02") > first {
		first = d.Format("2006-01-02")
	}
	if d, err := dayOf(dateHead(p.Left)); err == nil && d.Format("2006-01-02") < last {
		last = d.Format("2006-01-02")
	}
	return first, last, first <= last
}

func personLabel(p dayPerson) string {
	if p.Name == "" {
		return p.ID
	}
	return p.Name + " (" + p.ID + ")"
}

// ---- posting a pay run (578.2) ---------------------------------------------------

// Post all used to send every Draft the list showed, whatever its month. What
// is posted now is one run: a period, and the stores asked for. The screen
// shows the run's payslips and total, and sends back exactly those, each with
// the mark (Rev) of the figures that were read. One that changed since then -
// payroll run again, an adjustment - stops the whole press before anything is
// posted, so the total agreed to is the total that reaches the ledger.

// DraftPayslip is one Draft payslip of a run.
type DraftPayslip struct {
	ID       string  `json:"id"`
	Rev      string  `json:"rev"`
	Employee string  `json:"employee_id,omitempty"`
	Name     string  `json:"name,omitempty"`
	Store    string  `json:"store,omitempty"`
	Net      float64 `json:"net"`
}

// UnmarshalJSON also reads a bare payslip number, as a screen opened before
// this change sends it.
func (p *DraftPayslip) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '"' {
		return json.Unmarshal(b, &p.ID)
	}
	type plain DraftPayslip
	return json.Unmarshal(b, (*plain)(p))
}

// DraftPayRun is one period's Draft payslips.
type DraftPayRun struct {
	PeriodFrom string         `json:"period_from"`
	PeriodTo   string         `json:"period_to"`
	Payslips   []DraftPayslip `json:"payslips"`
}

// DraftPayRuns lists every Draft payslip by period, the latest first, with no
// cap. A store-limited role gets its own stores' staff only.
func DraftPayRuns(ctx context.Context, tenantID string, stores []string, cut bool) ([]DraftPayRun, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := db.DB.QueryContext(ctx, fmt.Sprintf(`
		SELECT s.id, md5(s.data::text), COALESCE(s.data->>'period_from', ''), COALESCE(s.data->>'period_to', ''), COALESCE(s.data->>'employee_id', ''),
		       COALESCE(e.data->>'name', ''), COALESCE(e.data->>'location', ''), COALESCE(NULLIF(s.data->>'net_pay', '')::numeric, 0)
		  FROM %[1]s.documents s
		  LEFT JOIN %[1]s.documents e ON e.doctype = 'Employee' AND e.id = s.data->>'employee_id'
		 WHERE s.doctype = 'Payslip' AND s.status = 'Draft' AND s.deleted_at IS NULL AND (NOT $1 OR e.data->>'location' = ANY($2))
		 ORDER BY 4 DESC, 3 DESC, lower(COALESCE(e.data->>'name', '')), s.id`, schema), cut, pq.Array(stores))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	runs := []DraftPayRun{}
	for rows.Next() {
		var p DraftPayslip
		var from, to string
		if err := rows.Scan(&p.ID, &p.Rev, &from, &to, &p.Employee, &p.Name, &p.Store, &p.Net); err != nil {
			return nil, err
		}
		if n := len(runs); n == 0 || runs[n-1].PeriodFrom != from || runs[n-1].PeriodTo != to {
			runs = append(runs, DraftPayRun{PeriodFrom: from, PeriodTo: to})
		}
		last := &runs[len(runs)-1]
		last.Payslips = append(last.Payslips, p)
	}
	return runs, rows.Err()
}

// checkPayRun refuses a run that is not what its sender read: a payslip gone,
// in another period, or worked out again since. One already Posted is no
// change - it is what a press that lost its answer finds.
func checkPayRun(ctx context.Context, schema string, run DraftPayRun) error {
	ids := make([]string, 0, len(run.Payslips))
	for _, p := range run.Payslips {
		ids = append(ids, p.ID)
	}
	rows, err := db.DB.QueryContext(ctx, fmt.Sprintf(`
		SELECT id, status, md5(data::text), COALESCE(data->>'period_from', ''), COALESCE(data->>'period_to', '')
		  FROM %s.documents WHERE doctype = 'Payslip' AND deleted_at IS NULL AND id = ANY($1)`, schema), pq.Array(ids))
	if err != nil {
		return err
	}
	defer rows.Close()
	same := map[string]bool{}
	marks := map[string]string{}
	for _, p := range run.Payslips {
		marks[p.ID] = p.Rev
	}
	for rows.Next() {
		var id, status, rev, from, to string
		if err := rows.Scan(&id, &status, &rev, &from, &to); err != nil {
			return err
		}
		same[id] = from == run.PeriodFrom && to == run.PeriodTo && (status == "Posted" || (status == "Draft" && rev == marks[id]))
	}
	if err := rows.Err(); err != nil {
		return err
	}
	changed := []string{}
	for _, id := range ids {
		if !same[id] {
			changed = append(changed, id)
		}
	}
	if len(changed) == 0 {
		return nil
	}
	named := strings.Join(changed[:min(3, len(changed))], ", ")
	if len(changed) > 3 {
		named += fmt.Sprintf(" and %d more", len(changed)-3)
	}
	return payRunChanged(named)
}

func payRunChanged(what string) error {
	return &ValidationError{Code: "HRPAYR-1776", Message: what + " changed since you looked - open the pay run again"}
}

// PostPayslips posts a run's Draft payslips to the ledger, each in its own
// transaction, so one that is refused does not hold the others back. A run
// with a period is checked whole first (checkPayRun). startAt is the payslip a
// press that ran out of time goes on from.
func PostPayslips(ctx context.Context, tenantID string, run DraftPayRun, startAt, actorUserID string) (*BulkOutcome, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	if run.PeriodFrom != "" || run.PeriodTo != "" {
		if err := checkPayRun(ctx, schema, run); err != nil {
			return nil, err
		}
	}
	out := NewBulkOutcome()
	slips := run.Payslips
	for taskAt := bulkFrom(len(slips), startAt, func(i int) string { return slips[i].ID }); taskAt < len(slips); taskAt++ {
		TaskProgress(taskAt, len(slips))
		p := slips[taskAt]
		if p.ID = strings.TrimSpace(p.ID); p.ID == "" {
			continue
		}
		if out.Stop(ctx, len(slips)-taskAt, p.ID) {
			break
		}
		fix := BulkRef{"Payslip", p.ID}
		err := postPayslip(tenantID, p.ID, p.Rev, actorUserID)
		var refused *ValidationError
		if p.Employee != "" && errors.As(err, &refused) && refused.Code == "HRPAYR-0155" {
			fix = BulkRef{"Employee", p.Employee} // no bank account: it is added there
		}
		out.did(p.ID, fix, err)
	}
	return out, nil
}
