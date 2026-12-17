// engines: payroll for everyone in one press - make every payslip of a period, then post them together.

package engines

import (
	"context"
	"fmt"
	"strings"

	"wholeops_erp/db"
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
// or left part-way is paid for the days they were employed (562.13).
func RunPayrollForEveryone(ctx context.Context, tenantID, periodFrom, periodTo string, stores []string, cut bool, actorUserID string) (*PayrollRun, error) {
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
	run := &PayrollRun{BulkOutcome: *newBulkOutcome(), Payslips: []string{}}
	err = OneAtATime(ctx, tenantID, "payroll:"+periodFrom+":"+periodTo, func() error {
		people, err := peopleOnBooks(schema, "", stores, cut, periodFrom)
		if err != nil {
			return err
		}
		attendance := payrollAttendance(tenantID)
		for _, p := range people {
			if _, _, employed := p.employedIn(periodFrom, periodTo); !employed {
				continue
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			id, err := runPayrollOn(tenantID, p, periodFrom, periodTo, actorUserID, attendance)
			run.did(personLabel(p), err)
			if err == nil {
				run.Payslips = append(run.Payslips, id)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	LogAuditEvent(tenantID, actorUserID, "PAYROLL_RUN_ALL", "SUCCESS", fmt.Sprintf("Payroll %s to %s: %d payslip(s) made, %d left out", periodFrom, periodTo, run.Done, len(run.Skipped)))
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

// PostPayslips posts these Draft payslips to the ledger, each in its own
// transaction, so one that is refused does not hold the others back.
func PostPayslips(ctx context.Context, tenantID string, payslips []string, actorUserID string) (*BulkOutcome, error) {
	out := newBulkOutcome()
	for _, id := range payslips {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if id = strings.TrimSpace(id); id != "" {
			out.did(id, PostPayslipToGL(tenantID, id, actorUserID))
		}
	}
	return out, nil
}
