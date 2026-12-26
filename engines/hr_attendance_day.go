// engines: one store's people for one day or week, for marking attendance and the roster in one press.

package engines

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
	"wholeops_erp/db"
)

// Item 562.2: attendance was one form per person per day. This lists a
// store's people for a day with the status the records already point to -
// approved leave, a holiday, a weekly off, no shift that day - so whoever
// marks it changes only the exceptions. The save itself is the normal record
// save, one per person (internal/server/handlers_hr_day.go), so every rule of
// the Attendance form still applies.

// AttendancePerson is one person's line for the day.
type AttendancePerson struct {
	EmployeeID string `json:"employee_id"`
	Name       string `json:"name"`
	Location   string `json:"location"`
	Status     string `json:"status"`              // what is marked, else what the day suggests
	RecordID   string `json:"record_id,omitempty"` // set once the day is marked
	Note       string `json:"note,omitempty"`
}

type dayPerson struct {
	ID, Name, Location, Joined, Left string
}

// peopleOnBooks lists the Active employees of a store (blank = every store in
// stores, or all of them when cut is off), by name, and with leftSince also
// those who left on or after that date.
func peopleOnBooks(schema, location string, stores []string, cut bool, leftSince string) ([]dayPerson, error) {
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT id, COALESCE(data->>'name', ''), COALESCE(data->>'location', ''), COALESCE(NULLIF(data->>'date_of_joining', ''), data->>'joining_date', ''),
		       COALESCE(NULLIF(data->>'exit_date', ''), data->>'date_of_exit', '')
		  FROM %s.documents
		 WHERE doctype = 'Employee' AND deleted_at IS NULL
		   AND (COALESCE(NULLIF(data->>'status', ''), status) = 'Active'
		        OR ($4 <> '' AND COALESCE(NULLIF(data->>'exit_date', ''), data->>'date_of_exit', '') >= $4))
		   AND ($1 = '' OR data->>'location' = $1) AND (NOT $2 OR data->>'location' = ANY($3))
		 ORDER BY lower(COALESCE(data->>'name', '')), id`, schema), location, cut, pq.Array(stores), leftSince)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []dayPerson
	for rows.Next() {
		var p dayPerson
		if err := rows.Scan(&p.ID, &p.Name, &p.Location, &p.Joined, &p.Left); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// personOnRecord reads one employee's name and dates, whatever their status.
// An id with no Employee record comes back with the id alone.
func personOnRecord(schema, id string) (dayPerson, error) {
	p := dayPerson{ID: id}
	err := db.DB.QueryRow(fmt.Sprintf(`
		SELECT COALESCE(data->>'name', ''), COALESCE(data->>'location', ''), COALESCE(NULLIF(data->>'date_of_joining', ''), data->>'joining_date', ''),
		       COALESCE(NULLIF(data->>'exit_date', ''), data->>'date_of_exit', '')
		  FROM %s.documents WHERE doctype = 'Employee' AND id = $1 AND deleted_at IS NULL`, schema), id).Scan(&p.Name, &p.Location, &p.Joined, &p.Left)
	if err != nil && err != sql.ErrNoRows {
		return p, err
	}
	return p, nil
}

// onBooks says whether the person works here on that date.
func (p dayPerson) onBooks(date string) bool {
	if len(p.Joined) >= 10 && p.Joined[:10] > date {
		return false
	}
	return len(p.Left) < 10 || p.Left[:10] >= date
}

// personDays reads every record of one type that names these dates, as
// employee|date -> its data. It is one query however many people there are.
func personDays(schema, doctype, from, to string) (map[string]map[string]interface{}, error) {
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT id, data FROM %s.documents WHERE doctype = $1 AND deleted_at IS NULL AND COALESCE(status, '') <> 'Cancelled'
		   AND data->>'date' BETWEEN $2 AND $3 ORDER BY created_at, id`, schema), doctype, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]map[string]interface{}{}
	for rows.Next() {
		var id, raw string
		if err := rows.Scan(&id, &raw); err != nil {
			return nil, err
		}
		var d map[string]interface{}
		if json.Unmarshal([]byte(raw), &d) != nil {
			continue
		}
		d["id"] = id
		out[strField(d, "employee_id")+"|"+strField(d, "date")] = d
	}
	return out, rows.Err()
}

type leaveSpan struct {
	Type, From, To string
	Days           float64
}

// approvedLeaves reads the approved leave that touches these dates, by person.
func approvedLeaves(schema, from, to string) (map[string][]leaveSpan, error) {
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT data->>'employee_id', COALESCE(data->>'leave_type', ''), data->>'from_date', data->>'to_date', COALESCE(data->>'days', '')
		  FROM %s.documents WHERE doctype = 'Leave' AND deleted_at IS NULL AND status = 'Approved'
		   AND data->>'from_date' <= $2 AND data->>'to_date' >= $1`, schema), from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]leaveSpan{}
	for rows.Next() {
		var who, days string
		var l leaveSpan
		if err := rows.Scan(&who, &l.Type, &l.From, &l.To, &days); err != nil {
			return nil, err
		}
		l.Days = numFromInterface(days)
		out[who] = append(out[who], l)
	}
	return out, rows.Err()
}

// onLeave returns the whole-day leave covering the date, and any half day's note.
func onLeave(spans []leaveSpan, date string) (leave, note string) {
	for _, l := range spans {
		if l.From > date || l.To < date {
			continue
		}
		if l.Days > 0 && l.Days < 1 {
			note = "Half day " + strings.ToLower(l.Type) + " leave"
			continue
		}
		return firstNonEmpty(l.Type, "Approved") + " leave", note
	}
	return "", note
}

// calendarBook reads each store's holiday calendar once.
type calendarBook struct {
	tenantID string
	byStore  map[string]*HolidayCalendarView
}

func (b *calendarBook) off(location string, date time.Time) (kind, name string, err error) {
	cal, seen := b.byStore[location]
	if !seen {
		if cal, err = HolidayCalendarFor(b.tenantID, location); err != nil {
			return "", "", err
		}
		b.byStore[location] = cal
	}
	is, kind := cal.IsOff(date)
	if !is {
		return "", "", nil
	}
	return kind, cal.Holidays[date.Format("2006-01-02")], nil
}

func dayOf(date string) (time.Time, error) {
	d, err := time.Parse("2006-01-02", strings.TrimSpace(date))
	if err != nil {
		return d, &ValidationError{Code: "GLOBAL-0002", Message: "choose the date"}
	}
	return d, nil
}

// AttendanceDay lists the people of a store for one date.
func AttendanceDay(tenantID, date, location string, stores []string, cut bool) ([]AttendancePerson, error) {
	day, err := dayOf(date)
	if err != nil {
		return nil, err
	}
	date = day.Format("2006-01-02")
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	people, err := peopleOnBooks(schema, strings.TrimSpace(location), stores, cut, "")
	if err != nil {
		return nil, err
	}
	marked, err := personDays(schema, "Attendance", date, date)
	if err != nil {
		return nil, err
	}
	shifts, err := personDays(schema, "ShiftAssignment", date, date)
	if err != nil {
		return nil, err
	}
	rostered, err := rosteredPeople(schema)
	if err != nil {
		return nil, err
	}
	leaves, err := approvedLeaves(schema, date, date)
	if err != nil {
		return nil, err
	}
	book := &calendarBook{tenantID: tenantID, byStore: map[string]*HolidayCalendarView{}}
	out := []AttendancePerson{}
	for _, p := range people {
		line := AttendancePerson{EmployeeID: p.ID, Name: p.Name, Location: p.Location, Status: "Present"}
		if rec := marked[p.ID+"|"+date]; rec != nil {
			line.Status, line.RecordID = strField(rec, "status"), strField(rec, "id")
			out = append(out, line)
			continue
		}
		if !p.onBooks(date) {
			continue
		}
		kind, holiday, err := book.off(p.Location, day)
		if err != nil {
			return nil, err
		}
		leave, half := onLeave(leaves[p.ID], date)
		line.Note = half
		switch {
		case kind != "":
			line.Status, line.Note = kind, holiday
		case leave != "":
			line.Status, line.Note = "Leave", leave
		case rostered[p.ID] && shifts[p.ID+"|"+date] == nil:
			// An attendance for a day with no shift is refused (HR-0269).
			line.Status, line.Note = "WeeklyOff", "No shift"
		}
		out = append(out, line)
	}
	return out, nil
}

// rosteredPeople are the employees who have ever been given a shift.
func rosteredPeople(schema string) (map[string]bool, error) {
	return scanStringSet(db.DB.Query(fmt.Sprintf(`SELECT DISTINCT COALESCE(data->>'employee_id', '') FROM %s.documents WHERE doctype = 'ShiftAssignment'`, schema)))
}

// maxRosterSlots is the most shifts one press gives: a store of 25 for a month.
const maxRosterSlots = 800

// RosterSlot is one shift to give: a person on a date.
type RosterSlot struct {
	EmployeeID, Name, Location, Date string
}

// RosterPlan (item 562.9) is the shifts to give these people between two
// dates. Days off, approved leave and days that already have a shift are left
// out and counted, not refused.
func RosterPlan(tenantID, from, to string, employees []string, stores []string, cut bool) (slots []RosterSlot, leftOut int, err error) {
	start, err := dayOf(from)
	if err != nil {
		return nil, 0, err
	}
	end, err := dayOf(to)
	if err != nil {
		return nil, 0, err
	}
	days := int(end.Sub(start).Hours()/24) + 1
	if days < 1 {
		return nil, 0, &ValidationError{Code: "GLOBAL-0002", Message: "the last date is before the first"}
	}
	if days*len(employees) > maxRosterSlots {
		return nil, 0, &ValidationError{Code: "GLOBAL-0002", Message: fmt.Sprintf("that is %d shifts - give up to %d at a time: fewer people or fewer days", days*len(employees), maxRosterSlots)}
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, 0, err
	}
	people, err := peopleOnBooks(schema, "", stores, cut, "")
	if err != nil {
		return nil, 0, err
	}
	first, last := start.Format("2006-01-02"), end.Format("2006-01-02")
	given, err := personDays(schema, "ShiftAssignment", first, last)
	if err != nil {
		return nil, 0, err
	}
	leaves, err := approvedLeaves(schema, first, last)
	if err != nil {
		return nil, 0, err
	}
	want := map[string]bool{}
	for _, e := range employees {
		want[strings.TrimSpace(e)] = true
	}
	book := &calendarBook{tenantID: tenantID, byStore: map[string]*HolidayCalendarView{}}
	for _, p := range people {
		if !want[p.ID] {
			continue
		}
		for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
			date := d.Format("2006-01-02")
			kind, _, err := book.off(p.Location, d)
			if err != nil {
				return nil, 0, err
			}
			leave, _ := onLeave(leaves[p.ID], date)
			if kind != "" || leave != "" || given[p.ID+"|"+date] != nil || !p.onBooks(date) {
				leftOut++
				continue
			}
			slots = append(slots, RosterSlot{EmployeeID: p.ID, Name: p.Name, Location: p.Location, Date: date})
		}
	}
	return slots, leftOut, nil
}
