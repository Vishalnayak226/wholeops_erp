package engines

import (
	"context"
	"strings"
	"testing"
)

// 562.2, 562.3 and 562.9: the day's list already knows who is on leave, off
// or without a shift; a roster leaves those days out; payroll for everyone
// makes and posts the same payslips the single action does, names whoever it
// could not do, and a second press changes nothing.

func hrDaySetup(t *testing.T) wfWorld {
	w := wfSetup(t)
	person := func(id, name, store string, more map[string]interface{}) {
		d := map[string]interface{}{"code": id, "name": name, "location": store, "status": "Active", "bank_account_no": "0011223344"}
		for k, v := range more {
			d[k] = v
		}
		w.insert(id, "Employee", d["status"].(string), d)
	}
	person("E1", "Asha", "S1", nil)
	person("E2", "Bala", "S1", nil)
	person("E3", "Chitra", "S1", nil)
	person("E4", "Dev", "S2", nil)
	person("E5", "Esha", "S1", map[string]interface{}{"date_of_joining": "2026-07-01"})
	person("E6", "Farhan", "S1", map[string]interface{}{"status": "Inactive"})
	person("E7", "Gita", "S1", map[string]interface{}{"exit_date": "2026-05-31"})
	w.insert("LV-1", "Leave", "Approved", map[string]interface{}{"employee_id": "E2", "leave_type": "Sick", "from_date": "2026-06-02", "to_date": "2026-06-03", "days": 2.0})
	w.insert("LV-2", "Leave", "Applied", map[string]interface{}{"employee_id": "E1", "leave_type": "Casual", "from_date": "2026-06-02", "to_date": "2026-06-02", "days": 1.0})
	w.insert("LV-3", "Leave", "Approved", map[string]interface{}{"employee_id": "E1", "leave_type": "Casual", "from_date": "2026-06-03", "to_date": "2026-06-03", "days": 0.5})
	w.insert("CAL", "HolidayCalendar", "Active", map[string]interface{}{"code": "CAL", "status": "Active", "weekly_off": "Sun", "holidays": []map[string]interface{}{{"date": "2026-06-04", "name": "Founders' day"}}})
	w.insert("SA-1", "ShiftAssignment", "Assigned", map[string]interface{}{"employee_id": "E3", "shift_id": "DAY", "date": "2026-06-01", "status": "Assigned"})
	return w
}

func TestAttendanceDayKnowsTheDay(t *testing.T) {
	w := hrDaySetup(t)
	day := func(date, store string) string {
		t.Helper()
		people, err := AttendanceDay(w.tenant, date, store, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, p := range people {
			out = append(out, strings.TrimSpace(p.Name+" "+p.Status+" "+p.Note))
		}
		return strings.Join(out, ", ")
	}
	w.want("a working day", day("2026-06-02", "S1"), "Asha Present, Bala Leave Sick leave, Chitra WeeklyOff No shift")
	w.want("half a day's leave", day("2026-06-03", "S1"), "Asha Present Half day casual leave, Bala Leave Sick leave, Chitra WeeklyOff No shift")
	w.want("a holiday", day("2026-06-04", "S2"), "Dev Holiday Founders' day")
	w.want("a Sunday", day("2026-06-07", "S2"), "Dev WeeklyOff")
	w.want("her first day", day("2026-07-01", "S1"), "Asha Present, Bala Present, Chitra WeeklyOff No shift, Esha Present")
	if people, err := AttendanceDay(w.tenant, "2026-06-02", "", []string{"S2"}, true); err != nil || len(people) != 1 || people[0].EmployeeID != "E4" {
		t.Errorf("a role kept to its store sees %+v %v", people, err)
	}
	// What is marked is shown as marked.
	w.insert("ATT-1", "Attendance", "Late", map[string]interface{}{"employee_id": "E2", "date": "2026-06-02", "status": "Late"})
	people, err := AttendanceDay(w.tenant, "2026-06-02", "S1", nil, false)
	if err != nil || people[1].Status != "Late" || people[1].RecordID != "ATT-1" {
		t.Errorf("a marked day: %+v %v", people, err)
	}
	if _, err := AttendanceDay(w.tenant, "yesterday", "", nil, false); err == nil {
		t.Error("a date that is not one was taken")
	}
}

func TestRosterPlanLeavesOutDaysOff(t *testing.T) {
	w := hrDaySetup(t)
	slots, left, err := RosterPlan(w.tenant, "2026-06-01", "2026-06-07", []string{"E1", "E2", "E3", "nobody"}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range slots {
		got = append(got, s.EmployeeID+" "+s.Date[8:])
	}
	// Thursday the 4th is a holiday and the 7th a Sunday for all three.
	w.want("shifts", strings.Join(got, ", "), "E1 01, E1 02, E1 03, E1 05, E1 06, E2 01, E2 05, E2 06, E3 02, E3 03, E3 05, E3 06")
	if left != 9 {
		t.Errorf("left out %d, want 9", left)
	}
	if _, _, err := RosterPlan(w.tenant, "2026-06-07", "2026-06-01", []string{"E1"}, nil, false); err == nil {
		t.Error("dates the wrong way round were taken")
	}
	if _, _, err := RosterPlan(w.tenant, "2026-01-01", "2028-12-31", []string{"E1"}, nil, false); err == nil {
		t.Error("a thousand shifts in one press were taken")
	}
}

func TestPayrollForEveryone(t *testing.T) {
	w := hrDaySetup(t)
	for _, e := range []string{"E1", "E2", "E4"} {
		w.insert("SS-"+e, "SalaryStructure", "Active", map[string]interface{}{"employee_id": e, "basic": 20000.0, "hra": 5000.0, "other_allowances": 1000.0, "pf_percent": 12.0, "effective_from": "2026-01-01"})
	}
	for _, e := range []string{"E1", "E2", "E3"} {
		w.insert("ATT-"+e, "Attendance", "Present", map[string]interface{}{"employee_id": e, "date": "2026-06-01", "status": "Present"})
	}
	// Joined or left inside the month: named, not paid a full month unseen.
	w.insert("E8", "Employee", "Active", map[string]interface{}{"name": "Hari", "location": "S1", "status": "Active", "date_of_joining": "2026-06-20"})
	w.insert("E9", "Employee", "Inactive", map[string]interface{}{"name": "Isha", "location": "S1", "status": "Inactive", "date_of_exit": "2026-06-10"})
	w.insert("E10", "Employee", "Inactive", map[string]interface{}{"name": "Jaya", "location": "S1", "status": "Inactive", "date_of_exit": "2026-04-30"})
	ctx := context.Background()
	run := func() *PayrollRun {
		t.Helper()
		out, err := RunPayrollForEveryone(ctx, w.tenant, "2026-06-01", "2026-06-30", nil, false, "owner")
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	first := run()
	if first.Done != 2 || len(first.Payslips) != 2 || len(first.Skipped) != 4 {
		t.Fatalf("first press: %+v", first)
	}
	why := ""
	for _, s := range first.Skipped {
		why += s.What + ": " + s.Why + "\n"
	}
	if !strings.Contains(why, "Chitra (E3): ") || !strings.Contains(why, "salary structure") || !strings.Contains(why, "Dev (E4): ") || !strings.Contains(why, "no attendance") ||
		!strings.Contains(why, "Hari (E8): Joined 20 Jun") || !strings.Contains(why, "Isha (E9): Left 10 Jun") || strings.Contains(why, "Jaya") {
		t.Errorf("left out: %s", why)
	}
	const slips = `SELECT count(*) FROM $S.documents WHERE doctype = 'Payslip'`
	run()
	w.wantCount("payslips after a second press", 2, slips)
	w.wantCount("drafts a list filtered on Draft finds", 2, slips+` AND data->>'status' = 'Draft'`)

	// The same figures the single action gives.
	one, err := RunPayroll(w.tenant, "E1", "2026-06-01", "2026-06-30", "owner")
	if err != nil || (one != first.Payslips[0] && one != first.Payslips[1]) {
		t.Errorf("the single action made another payslip: %s %v", one, err)
	}

	w.exec(`UPDATE $S.documents SET data = data - 'bank_account_no' WHERE id = 'E2'`)
	posted, err := PostPayslips(ctx, w.tenant, first.Payslips, "owner")
	if err != nil || posted.Done != 1 || len(posted.Skipped) != 1 || !strings.Contains(posted.Skipped[0].Why, "bank account") {
		t.Fatalf("post all: %+v %v", posted, err)
	}
	const booked = `SELECT count(DISTINCT document_id) FROM $S.gl_postings WHERE document_type = 'Payslip'`
	w.wantCount("payslips in the ledger", 1, booked)
	w.exec(`UPDATE $S.documents SET data = data || '{"bank_account_no":"99"}' WHERE id = 'E2'`)
	again, err := PostPayslips(ctx, w.tenant, first.Payslips, "owner")
	if err != nil || again.Done != 1 || len(again.Skipped) != 1 {
		t.Errorf("a second post: %+v %v", again, err)
	}
	w.wantCount("payslips in the ledger, posted twice", 2, booked)
	if late := run(); late.Done != 0 {
		t.Errorf("a posted month was worked out again: %+v", late)
	}
}
