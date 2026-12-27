// engines: tests of scheduled-report alerts (666.1) - which lines match, that a
// line is told once, and that the mail really leaves - and of plain schedules
// and digests really emailing once saved (666.2).

package engines

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"wholeops_erp/db"
)

func TestReportAlertConditions(t *testing.T) {
	for _, c := range []struct {
		op, value string
		cell      interface{}
		want      bool
	}{
		{alertAnyRow, "", nil, true},
		{alertOver, "5", 6.0, true}, {alertOver, "5", 5.0, false}, {alertOver, "5", nil, false}, {alertOver, "1,000", "1001", true},
		{alertOver, "9", 10.0, true}, // as numbers, not as text
		{alertUnder, "5", 4, true}, {alertUnder, "5", 5, false}, {alertUnder, "0", -1.5, true},
		{alertOver, "2026-12-01", "2026-12-02", true}, {alertUnder, "2026-12-01", "2026-12-02", false},
		{alertIs, "late", "Late", true}, {alertIs, "late", "Later", false}, {alertIs, "5", 5.0, true},
		{alertIsNot, "late", "Late", false}, {alertIsNot, "late", "On time", true}, {alertIsNot, "late", nil, true},
		{alertContains, "LAT", "Too late", true}, {alertContains, "lat", "On time", false},
	} {
		if got := (reportAlert{column: "x", op: c.op, value: c.value}).keep(c.cell); got != c.want {
			t.Errorf("%v %s %q = %v, want %v", c.cell, c.op, c.value, got, c.want)
		}
	}
}

func alertTestReport(t *testing.T, id string, rows *[]map[string]interface{}) {
	reg1574b(t, ReportDefinition{ID: id, Label: "Late orders", Category: "Inventory", StoreKey: "-",
		Columns: []ReportColumn{{Key: "order", Label: "Order"}, {Key: "days", Label: "Days late"}, {Key: "amount", Label: "Amount", Total: true},
			{Key: "cost", Label: "Cost", Sensitive: true}},
		Run: func(string, map[string]string) ([]map[string]interface{}, error) {
			out := make([]map[string]interface{}, len(*rows)) // a run may change the rows it is given
			for i, r := range *rows {
				out[i] = map[string]interface{}{}
				for k, v := range r {
					out[i][k] = v
				}
			}
			return out, nil
		}})
}

func alertOrder(order string, days int) map[string]interface{} {
	return map[string]interface{}{"order": order, "days": days, "amount": float64(days) * 10.5, "cost": 7.0}
}

func TestReportAlertSaveChecks(t *testing.T) {
	tenantID, _ := outsideCallsTenant(t)
	rows := []map[string]interface{}{}
	alertTestReport(t, "alert-save-666", &rows)
	save := func(role, op, column, value string) (map[string]interface{}, error) {
		d := map[string]interface{}{"report_id": "alert-save-666", "requested_role": role, "alert_op": op, "alert_column": column, "alert_value": value, alertSentField: "old"}
		return d, prepareReportAlert(tenantID, d)
	}
	if d, err := save("HR/Admin", "over", " days ", "5"); err != nil || d["alert_op"] != alertOver || d["alert_column"] != "days" {
		t.Errorf("a good condition = %v %v", d, err)
	}
	if d, err := save("HR/Admin", "", "days", "5"); err != nil || d["alert_column"] != "" || d[alertSentField] != nil {
		t.Errorf("no condition keeps leftovers: %v %v", d, err)
	}
	if d, err := save("HR/Admin", "Any row", "days", "5"); err != nil || d["alert_value"] != "" {
		t.Errorf("any row keeps a value: %v %v", d, err)
	}
	for name, a := range map[string][4]string{
		"unknown condition": {"HR/Admin", "Like", "days", "5"},
		"no column":         {"HR/Admin", "Over", "", "5"},
		"no value":          {"HR/Admin", "Over", "days", ""},
		"text over":         {"HR/Admin", "Over", "days", "many"},
		"unknown column":    {"HR/Admin", "Over", "nope", "5"},
		"masked column":     {"Cashier", "Over", "cost", "5"},
	} {
		if _, err := save(a[0], a[1], a[2], a[3]); err == nil {
			t.Errorf("%s was saved", name)
		} else if code, _ := code1574b(err); code != "GLOBAL-0002" {
			t.Errorf("%s: code %q (%v)", name, code, err)
		}
	}
	if _, err := save("HR/Admin", "Over", "cost", "5"); err != nil {
		t.Errorf("a full-access role may watch cost: %v", err)
	}
}

func TestScheduledReportAlertTellsEachLineOnce(t *testing.T) {
	tenantID, schema := outsideCallsTenant(t)
	t.Setenv("SMTP_HOST", "127.0.0.1")
	rows := []map[string]interface{}{alertOrder("SO-1", 9), alertOrder("SO-2", 2), alertOrder("SO-3", 7)}
	alertTestReport(t, "alert-run-666", &rows)
	const id = "SR-ALERT-666"
	data := map[string]interface{}{"report_id": "alert-run-666", "frequency": "Daily", "requested_role": "HR/Admin",
		"recipient_email": "ops@example.test", "alert_column": "days", "alert_op": "Over", "alert_value": "5"}
	sent := 0
	run := func(step, wantStatus string, wantOrders ...string) {
		t.Helper()
		data["next_run_date"] = "2026-01-01"
		runScheduledReport(context.Background(), schema, tenantID, id, "", data)
		// The schedule is stored as JSON between runs.
		raw, _ := json.Marshal(data)
		data = map[string]interface{}{}
		_ = json.Unmarshal(raw, &data)
		if data["last_run_status"] != wantStatus {
			t.Fatalf("%s: status %v, want %s", step, data["last_run_status"], wantStatus)
		}
		if data["next_run_date"] == "2026-01-01" {
			t.Errorf("%s: the schedule did not move on", step)
		}
		if len(wantOrders) > 0 {
			sent++
		}
		var n int
		var csv, alert string
		if err := db.DB.QueryRow(`SELECT COUNT(*), COALESCE((array_agg(payload->>'csv' ORDER BY created_at DESC))[1], ''), COALESCE((array_agg(payload->>'alert' ORDER BY created_at DESC))[1], '')
			FROM `+schema+`.integration_event_outbox WHERE event_name = 'report.scheduled_delivery' AND payload->>'schedule_id' = $1`, id).Scan(&n, &csv, &alert); err != nil {
			t.Fatal(err)
		}
		if n != sent {
			t.Fatalf("%s: %d deliveries, want %d", step, n, sent)
		}
		if len(wantOrders) == 0 {
			return
		}
		if alert != "Days late over 5" {
			t.Errorf("%s: condition %q", step, alert)
		}
		for i := 1; i <= 4; i++ {
			o := fmt.Sprintf("SO-%d", i)
			want := strings.Contains(strings.Join(wantOrders, " "), o)
			if strings.Contains(csv, o) != want {
				t.Errorf("%s: %s in the file = %v, want %v\n%s", step, o, !want, want, csv)
			}
		}
		if data["last_run_rows"] != float64(len(wantOrders)) {
			t.Errorf("%s: last_run_rows %v", step, data["last_run_rows"])
		}
	}

	run("first", "Delivered", "SO-1", "SO-3")
	run("again", scheduleNothingStatus)
	rows[0], rows[2] = alertOrder("SO-1", 10), alertOrder("SO-3", 8)
	run("a day older", scheduleNothingStatus)
	rows = append(rows, alertOrder("SO-4", 6))
	run("one more", "Delivered", "SO-4")
	rows = rows[1:] // SO-1 is shipped
	run("one cleared", scheduleNothingStatus)
	rows = append(rows, alertOrder("SO-1", 6))
	run("it came back", "Delivered", "SO-1")
	data["recipient_email"] = "new@example.test"
	alertNow := []string{"SO-3", "SO-4", "SO-1"}
	run("someone new", "Delivered", alertNow...)

	// Nobody can be told: the run fails, and the lines wait for the next one.
	rows = append(rows, alertOrder("SO-2", 30))
	t.Setenv("SMTP_HOST", "")
	before := data[alertSentField]
	run("no mail account", "Failed: mail is not set up on this server")
	if data[alertSentField] != before {
		t.Error("a failed run marked lines as sent")
	}
	if err := SetExportFreeze(tenantID, true, "tester", "suspected leak"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = SetSetting(tenantID, SettingFreezeExports, "false", "test") })
	t.Setenv("SMTP_HOST", "127.0.0.1")
	run("paused", exportsPausedRunStatus)
	if data[alertSentField] != before {
		t.Error("a paused run marked lines as sent")
	}
	if err := SetExportFreeze(tenantID, false, "tester", "all clear now"); err != nil {
		t.Fatal(err)
	}

	// The role lost the column since the save: say so, never guess.
	data["requested_role"], data["alert_column"] = "Cashier", "cost"
	run("hidden column", "Failed: Cashier does not see Cost in this report")
}

// A schedule with no condition sends everything every time, as before.
func TestScheduledReportWithoutAlertUnchanged(t *testing.T) {
	tenantID, schema := outsideCallsTenant(t)
	t.Setenv("SMTP_HOST", "") // a plain schedule does not ask for one
	rows := []map[string]interface{}{alertOrder("SO-1", 9), alertOrder("SO-2", 2)}
	alertTestReport(t, "alert-plain-666", &rows)
	data := map[string]interface{}{"report_id": "alert-plain-666", "frequency": "Daily", "requested_role": "HR/Admin", "recipient_email": "ops@example.test"}
	for i := 1; i <= 2; i++ {
		data["next_run_date"] = "2026-01-01"
		runScheduledReport(context.Background(), schema, tenantID, "SR-PLAIN-666", "", data)
		// 666.2: saved before its emails went out, it says so rather than Delivered.
		if data["last_run_status"] != scheduleOldRunStatus || data["last_run_rows"] != 2 {
			t.Fatalf("run %d: %v, %v rows", i, data["last_run_status"], data["last_run_rows"])
		}
	}
	if _, has := data[alertSentField]; has {
		t.Error("a plain schedule keeps an alert memory")
	}
	var plain int
	db.DB.QueryRow(`SELECT COUNT(*) FROM ` + schema + `.integration_event_outbox WHERE event_name = 'report.scheduled_delivery' AND NOT (payload ? 'alert')`).Scan(&plain)
	if plain != 2 {
		t.Errorf("%d plain deliveries, want 2", plain)
	}
}

// An alert that matches more lines than a schedule may carry is refused whole.
func TestScheduledReportAlertTooManyLines(t *testing.T) {
	tenantID, schema := outsideCallsTenant(t)
	if err := SetSetting(tenantID, "platform.max_sync_report_rows", "100", "test"); err != nil {
		t.Fatal(err)
	}
	var rows []map[string]interface{}
	for i := 0; i < 101; i++ {
		rows = append(rows, alertOrder(fmt.Sprintf("SO-%d", i), i))
	}
	alertTestReport(t, "alert-big-666", &rows)
	data := map[string]interface{}{"report_id": "alert-big-666", "frequency": "Daily", "requested_role": "HR/Admin", "alert_op": alertAnyRow}
	runScheduledReport(context.Background(), schema, tenantID, "SR-BIG-666", "", data)
	if s, _ := data["last_run_status"].(string); !strings.HasPrefix(s, "Failed: ") || data[alertSentField] != nil {
		t.Errorf("101 lines over a limit of 100: %v, memory %v", s, data[alertSentField])
	}
	// The same report with a condition that matches few of them is fine.
	data["alert_op"], data["alert_column"], data["alert_value"] = alertOver, "days", "98"
	runScheduledReport(context.Background(), schema, tenantID, "SR-BIG-666", "", data)
	if data["last_run_status"] != "Delivered" || data["last_run_rows"] != 2 {
		t.Errorf("a narrow alert: %v, %v rows", data["last_run_status"], data["last_run_rows"])
	}
}

// Lines alike but for their figures are told apart by count, and a line of
// figures alone by the figures.
func TestReportAlertLineIdentity(t *testing.T) {
	cols := []ReportColumn{{Key: "item", Label: "Item"}, {Key: "qty", Label: "Qty", Total: true}}
	data := map[string]interface{}{"alert_op": alertAnyRow}
	step := func(want int, rows ...map[string]interface{}) {
		t.Helper()
		news, sent := newAlertLines(data, cols, rows)
		data[alertSentField] = sent
		if len(news) != want {
			t.Errorf("%d new lines, want %d", len(news), want)
		}
	}
	a, b := map[string]interface{}{"item": "Ring", "qty": 1}, map[string]interface{}{"item": "Ring", "qty": 2}
	step(1, a)
	step(1, a, b)
	step(0, b, a)
	step(1, map[string]interface{}{"qty": 5})
	step(1, map[string]interface{}{"qty": 6})
	step(0, map[string]interface{}{"qty": 6})
}

// 666.2: a plain schedule saved since emails its report for real; one saved
// before, or on a server with no mail account, runs and says "Not emailed",
// and the Schedules list shows which is which.
func TestScheduledReportSavedIsEmailed(t *testing.T) {
	tenantID, schema := outsideCallsTenant(t)
	smtp := s14656StartSMTP(t)
	rows := []map[string]interface{}{alertOrder("SO-1", 9), alertOrder("SO-2", 2)}
	alertTestReport(t, "plain-mail-666", &rows)
	saved := map[string]interface{}{"report_id": "plain-mail-666", "frequency": "Daily", "requested_role": "HR/Admin", "recipient_email": "ops@example.test"}
	if err := prepareScheduledReport(tenantID, saved); err != nil {
		t.Fatal(err)
	}
	if saved[scheduleEmailOnField] != true {
		t.Fatalf("a save does not turn the email on: %v", saved)
	}
	saved["next_run_date"] = "2026-01-01"
	runScheduledReport(context.Background(), schema, tenantID, "SR-MAIL-666", "", saved)
	if saved["last_run_status"] != "Delivered" || saved["last_run_rows"] != 2 {
		t.Fatalf("a saved schedule = %v, %v rows", saved["last_run_status"], saved["last_run_rows"])
	}
	var payload string
	if err := db.DB.QueryRow(`SELECT payload::text FROM ` + schema + `.integration_event_outbox WHERE event_name = 'report.scheduled_delivery' AND payload->>'schedule_id' = 'SR-MAIL-666'`).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	var ev map[string]interface{}
	_ = json.Unmarshal([]byte(payload), &ev)
	if isEmail, status, why := dispatchOutboxEmailEvent(tenantID, "report.scheduled_delivery", ev); !isEmail || status != EmailSent {
		t.Fatalf("the saved schedule's delivery = %v %q %s", isEmail, status, why)
	}
	msgs := smtp.messages()
	if len(msgs) != 1 {
		t.Fatalf("%d mails, want 1", len(msgs))
	}
	body := base64.StdEncoding.EncodeToString([]byte("Late orders: 2 lines, attached."))
	for _, want := range []string{"Report: Late orders", body, "filename=plain-mail-666.csv"} {
		if !strings.Contains(string(msgs[0]), want) {
			t.Errorf("the mail does not say %q:\n%s", want, msgs[0])
		}
	}

	t.Setenv("SMTP_HOST", "")
	saved["next_run_date"] = "2026-01-01"
	runScheduledReport(context.Background(), schema, tenantID, "SR-MAIL-666", "", saved)
	if saved["last_run_status"] != scheduleNotEmailedStatus+": "+scheduleNoMailReason {
		t.Errorf("no mail account = %v", saved["last_run_status"])
	}

	// The list: one saved since, one saved before.
	for id, data := range map[string]map[string]interface{}{
		"SR-LIST-NEW-666": {"report_id": "plain-mail-666", "recipient_email": "ops@example.test", scheduleEmailOnField: true, "last_run_status": "Delivered"},
		"SR-LIST-OLD-666": {"report_id": "plain-mail-666", "recipient_email": "ops@example.test", "last_run_status": scheduleOldRunStatus},
	} {
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec(`INSERT INTO `+schema+`.documents (id, doctype, data, status, created_by) VALUES ($1, 'ScheduledReport', $2, 'Active', 'system')`, id, raw); err != nil {
			t.Fatal(err)
		}
	}
	list, err := ListReportSchedules(tenantID, "admin", "Super Admin")
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, v := range list {
		switch v.ID {
		case "SR-LIST-NEW-666":
			seen++
			if v.NotEmailed || v.LastResult != "ok" {
				t.Errorf("saved since: not_emailed=%v last=%q", v.NotEmailed, v.LastResult)
			}
		case "SR-LIST-OLD-666":
			seen++
			if !v.NotEmailed || v.LastResult != "notemailed" || v.LastError != scheduleNotSavedReason {
				t.Errorf("saved before: not_emailed=%v last=%q %q", v.NotEmailed, v.LastResult, v.LastError)
			}
		}
	}
	if seen != 2 {
		t.Errorf("the list shows %d of the 2 schedules", seen)
	}
}

// 666.2: a dashboard's digest saved since is mailed; a custom dashboard's
// digest mails itself and its event never carries the mark.
func TestDashboardDigestSavedIsEmailed(t *testing.T) {
	tenantID, _ := outsideCallsTenant(t)
	smtp := s14656StartSMTP(t)
	ev := map[string]interface{}{"digest_id": "DD-666", "recipient_email": "ops@example.test", "row_count": float64(3), "csv": "## Sales\nA\n"}
	if isEmail, _, _ := dispatchOutboxEmailEvent(tenantID, "dashboard.digest_delivery", ev); isEmail {
		t.Error("a digest saved before is mailed")
	}
	ev[scheduleMailField], ev["dashboard_name"] = true, "Daily sales"
	if isEmail, status, why := dispatchOutboxEmailEvent(tenantID, "dashboard.digest_delivery", ev); !isEmail || status != EmailSent {
		t.Fatalf("a digest saved since = %v %q %s", isEmail, status, why)
	}
	if msgs := smtp.messages(); len(msgs) != 1 || !strings.Contains(string(msgs[0]), "Dashboard: Daily sales") {
		t.Errorf("%d mails: %s", len(msgs), msgs)
	}
	data := map[string]interface{}{"dashboard_layout_id": "L-666", "frequency": "Daily", "requested_role": "Store Manager", "recipient_email": "ops@example.test", "next_run_date": "2026-01-01"}
	if err := ValidateDocument(tenantID, "DashboardDigest", data); err != nil {
		t.Fatalf("saving a digest: %v", err)
	}
	if data[scheduleEmailOnField] != true {
		t.Error("saving a digest does not turn its email on")
	}
}

// The alert's mail really leaves; a plain schedule's unmarked delivery does
// not (666.2: only one saved since carries the mail mark).
func TestScheduledReportAlertIsMailed(t *testing.T) {
	tenantID, _ := outsideCallsTenant(t)
	smtp := s14656StartSMTP(t)
	rows := []map[string]interface{}{}
	alertTestReport(t, "alert-mail-666", &rows)
	payload := map[string]interface{}{"report_id": "alert-mail-666", "recipient_email": "ops@example.test", "row_count": float64(1), "csv": "Order\nSO-1\n"}
	if isEmail, status, _ := dispatchOutboxEmailEvent(tenantID, "report.scheduled_delivery", payload); isEmail || status != "" {
		t.Errorf("a plain schedule = %v %q", isEmail, status)
	}
	payload["alert"] = "Days late over 5"
	if isEmail, status, why := dispatchOutboxEmailEvent(tenantID, "report.scheduled_delivery", payload); !isEmail || status != EmailSent {
		t.Fatalf("an alert = %v %q %s", isEmail, status, why)
	}
	msgs := smtp.messages()
	if len(msgs) != 1 {
		t.Fatalf("%d mails, want 1", len(msgs))
	}
	for _, want := range []string{"Late orders - 1 new line", "alert-mail-666.csv"} {
		if !strings.Contains(string(msgs[0]), want) {
			t.Errorf("the mail does not say %q:\n%s", want, msgs[0])
		}
	}
	if err := SetExportFreeze(tenantID, true, "tester", "suspected leak"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = SetSetting(tenantID, SettingFreezeExports, "false", "test") })
	if _, status, _ := dispatchOutboxEmailEvent(tenantID, "report.scheduled_delivery", payload); status != EmailNotSent || len(smtp.messages()) != 1 {
		t.Errorf("an alert under the freeze = %q, %d mails", status, len(smtp.messages()))
	}
}
