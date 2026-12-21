// server: attendance, roster and payroll for many people in one press.

package server

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"wholeops_erp/engines"
)

// Items 562.2, 562.3 and 562.9. Attendance and roster rows are saved through
// the record save itself (swCaller, as the setup workbook does), one per
// person, so permission, store scope, numbering, the shift rule and the
// holiday calendar apply exactly as on the form.

func bulkSkip(out *engines.BulkOutcome, what, employeeID string, status int, body []byte) {
	out.Skip(what, swMessage(status, body), engines.BulkRef{Doctype: "Employee", ID: employeeID})
}

// saveRecord runs one record save and reports whether it was accepted.
func (c *swCaller) saveRecord(doctype, id string, data map[string]interface{}) (int, []byte) {
	path := "/api/v1/doc/" + url.PathEscape(doctype)
	if id == "" {
		return c.call("/api/v1/doc/{doctype}", http.MethodPost, path, map[string]string{"doctype": doctype}, data, handleGenericDoc)
	}
	return c.call("/api/v1/doc/{doctype}/{id}", http.MethodPost, path+"/"+url.PathEscape(id), map[string]string{"doctype": doctype, "id": id}, data, handleGenericDoc)
}

// hrStores is the stores this session's HR work is cut to.
func hrStores(r *http.Request) ([]string, bool) {
	return engines.ReportStoreCut(r.Header.Get("Resolved-Tenant-ID"), r.Header.Get("Resolved-Role"), r.Header.Get("Resolved-User-ID"))
}

// handleAttendanceDay lists a store's people for a date (GET).
func handleAttendanceDay(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if !requireCreate(w, r, "Attendance") || !requireStoreInScope(w, r, "Attendance", q.Get("location")) {
		return
	}
	stores, cut := hrStores(r)
	people, err := engines.AttendanceDay(r.Header.Get("Resolved-Tenant-ID"), q.Get("date"), q.Get("location"), stores, cut)
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(people)
}

// handleSaveAttendanceDay marks the day: {date, location, marks: {employee: status}}.
func handleSaveAttendanceDay(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Date     string            `json:"date"`
		Location string            `json:"location"`
		Marks    map[string]string `json:"marks"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Date == "" || len(req.Marks) == 0 {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Fields 'date' and 'marks' are required")
		return
	}
	if !requireCreate(w, r, "Attendance") || !requireStoreInScope(w, r, "Attendance", req.Location) {
		return
	}
	tenantID := r.Header.Get("Resolved-Tenant-ID")
	stores, cut := hrStores(r)
	out := &engines.BulkOutcome{Skipped: []engines.BulkSkip{}}
	caller := newSWCaller(r)
	err := engines.OneAtATime(r.Context(), tenantID, "attendance:"+req.Date, func() error {
		out.Track()
		people, err := engines.AttendanceDay(tenantID, req.Date, req.Location, stores, cut)
		if err != nil {
			return err
		}
		for i, p := range people {
			status := strings.TrimSpace(req.Marks[p.EmployeeID])
			if status == "" || (p.RecordID != "" && status == p.Status) {
				continue // not on this sheet, or already marked so
			}
			if out.Stop(r.Context(), len(people)-i, p.EmployeeID) {
				break
			}
			data := map[string]interface{}{"employee_id": p.EmployeeID, "date": req.Date, "status": status}
			if p.RecordID == "" {
				data["location"] = p.Location
			}
			if code, body := caller.saveRecord("Attendance", p.RecordID, data); code >= 300 {
				bulkSkip(out, p.Name, p.EmployeeID, code, body)
				continue
			}
			out.Done++
		}
		return nil
	})
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(out)
}

// handleGiveShifts gives one shift to several people between two dates.
func handleGiveShifts(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Shift     string   `json:"shift_id"`
		From      string   `json:"from"`
		To        string   `json:"to"`
		Employees []string `json:"employees"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Shift == "" || req.From == "" || req.To == "" || len(req.Employees) == 0 {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Choose the shift, the dates and at least one person.")
		return
	}
	if !requireCreate(w, r, "ShiftAssignment") {
		return
	}
	tenantID := r.Header.Get("Resolved-Tenant-ID")
	stores, cut := hrStores(r)
	type answer struct {
		engines.BulkOutcome
		LeftOut int `json:"left_out"`
	}
	out := answer{BulkOutcome: engines.BulkOutcome{Skipped: []engines.BulkSkip{}}}
	caller := newSWCaller(r)
	err := engines.OneAtATime(r.Context(), tenantID, "roster", func() error {
		out.Track()
		slots, leftOut, err := engines.RosterPlan(tenantID, req.From, req.To, req.Employees, stores, cut)
		if err != nil {
			return err
		}
		out.LeftOut = leftOut
		refused := map[string]bool{}
		for i, s := range slots {
			if refused[s.EmployeeID] {
				continue
			}
			if out.Stop(r.Context(), len(slots)-i, s.EmployeeID) {
				break
			}
			code, body := caller.saveRecord("ShiftAssignment", "", map[string]interface{}{
				"employee_id": s.EmployeeID, "shift_id": req.Shift, "date": s.Date, "location": s.Location, "status": "Assigned"})
			if code >= 300 {
				refused[s.EmployeeID] = true // the reason is the same on the next day
				bulkSkip(&out.BulkOutcome, s.Name, s.EmployeeID, code, body)
				continue
			}
			out.Done++
		}
		return nil
	})
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(out)
}

// handleRunPayrollForEveryone makes every payslip of a period.
func handleRunPayrollForEveryone(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PeriodFrom string `json:"period_from"`
		PeriodTo   string `json:"period_to"`
		StartAt    string `json:"start_at"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.PeriodFrom == "" || req.PeriodTo == "" {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Fields 'period_from' and 'period_to' are required")
		return
	}
	stores, cut := hrStores(r)
	run, err := engines.RunPayrollForEveryone(r.Context(), r.Header.Get("Resolved-Tenant-ID"), req.PeriodFrom, req.PeriodTo, req.StartAt, stores, cut, r.Header.Get("Resolved-User-ID"))
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(run)
}

// handleDraftPayRuns lists the Draft payslips by period: what Post can post
// (578.2). It shows everyone's net pay, so only to who may see pay.
func handleDraftPayRuns(w http.ResponseWriter, r *http.Request) {
	if !engines.RoleMaySeePay(r.Header.Get("Resolved-Tenant-ID"), r.Header.Get("Resolved-Role")) {
		writeAPIError(w, r, "GLOBAL-0011", "")
		return
	}
	if !requireDoctypeAction(w, r, "Payslip", "read") {
		return
	}
	stores, cut := hrStores(r)
	runs, err := engines.DraftPayRuns(r.Context(), r.Header.Get("Resolved-Tenant-ID"), stores, cut)
	if err != nil {
		writeEngineError(w, r, err, http.StatusInternalServerError)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"runs": runs})
}

// handlePostPayslips posts one pay run's Draft payslips: {period_from,
// period_to, payslips: [{id, rev, employee_id}]}, as handleDraftPayRuns gave them.
func handlePostPayslips(w http.ResponseWriter, r *http.Request) {
	var req struct {
		engines.DraftPayRun
		StartAt string `json:"start_at"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Payslips) == 0 {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Field 'payslips' is required")
		return
	}
	ids := make([]string, 0, len(req.Payslips))
	for _, p := range req.Payslips {
		ids = append(ids, p.ID)
	}
	if !requireRecordsInScope(w, r, "Payslip", ids, "post") {
		return
	}
	out, err := engines.PostPayslips(r.Context(), r.Header.Get("Resolved-Tenant-ID"), req.DraftPayRun, req.StartAt, r.Header.Get("Resolved-User-ID"))
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(out)
}
