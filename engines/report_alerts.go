// engines: a scheduled report that speaks only when something needs it.

package engines

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// 666.1: a ScheduledReport may carry a condition: a column (alert_column), a
// test (alert_op) and what to test against (alert_value). Each run then sends
// only the lines that match it, and only those it has not sent before; with
// none, nothing goes out. A line that stops matching is forgotten, so it is
// sent again if it comes back. A schedule with no condition is untouched: it
// sends the whole report every time.
//
// What was sent is kept on the schedule as alert_sent: a print of the
// schedule's own settings, then twelve characters a line. When the report,
// its filters, the condition or who gets it change, the print no longer
// matches and the alert starts afresh.
const (
	alertAnyRow   = "Any row"
	alertOver     = "Over"
	alertUnder    = "Under"
	alertIs       = "Is"
	alertIsNot    = "Is not"
	alertContains = "Contains"

	// scheduleNothingStatus is a run that worked and had nothing new to say.
	scheduleNothingStatus = "Nothing to send"

	alertSentField = "alert_sent"
	alertKeyLen    = 12
)

var alertOps = []string{alertAnyRow, alertOver, alertUnder, alertIs, alertIsNot, alertContains}

type reportAlert struct{ column, op, value string }

func reportAlertOf(data map[string]interface{}) reportAlert {
	get := func(k string) string { return strings.TrimSpace(strField(data, k)) }
	return reportAlert{column: get("alert_column"), op: get("alert_op"), value: get("alert_value")}
}

func (a reportAlert) on() bool { return a.op != "" }

// text says the condition in a few words: "Qty over 5", "Any row".
func (a reportAlert) text(label string) string {
	if a.op == alertAnyRow {
		return alertAnyRow
	}
	return label + " " + strings.ToLower(a.op) + " " + a.value
}

// keep is the test on one cell. It compares as the report screen's column
// filters do: numbers as numbers, dates as days, the rest as text.
func (a reportAlert) keep(v interface{}) bool {
	switch a.op {
	case alertAnyRow:
		return true
	case alertContains:
		return strings.Contains(strings.ToLower(reportViewText(v)), strings.ToLower(a.value))
	}
	c, ok := reportCompareCell(v, a.value)
	switch a.op {
	case alertOver:
		return ok && c > 0
	case alertUnder:
		return ok && c < 0
	case alertIs:
		return ok && c == 0
	case alertIsNot:
		return !ok || c != 0
	}
	return false
}

// prepareReportAlert checks a condition as the schedule is saved.
func prepareReportAlert(tenantID string, data map[string]interface{}) error {
	bad := func(field, format string, args ...interface{}) error {
		return &ValidationError{Code: "GLOBAL-0002", SubFor: field, Message: fmt.Sprintf(format, args...)}
	}
	a := reportAlertOf(data)
	if a.op == "" || strings.EqualFold(a.op, alertAnyRow) {
		if a.op != "" {
			data["alert_op"] = alertAnyRow
		} else {
			delete(data, alertSentField)
		}
		data["alert_column"], data["alert_value"] = "", ""
		return nil
	}
	known := false
	for _, op := range alertOps {
		if strings.EqualFold(a.op, op) {
			a.op, known = op, true
		}
	}
	if !known {
		return bad("Condition", "%q is not a condition", a.op)
	}
	if a.column == "" {
		return bad("Column", "Choose the column to watch")
	}
	if a.value == "" {
		return bad("Value", "Fill in the value to compare with")
	}
	if a.op == alertOver || a.op == alertUnder {
		if _, err := strconv.ParseFloat(strings.ReplaceAll(a.value, ",", ""), 64); err != nil && !reportTypedDate.MatchString(a.value) {
			return bad("Value", "Over and Under need a number, or a date like 2026-12-31")
		}
	}
	if def, ok := reportRegistry[strings.TrimSpace(strField(data, "report_id"))]; ok {
		if _, err := alertColumnLabel(tenantID, strField(data, "requested_role"), def, a.column); err != nil {
			return bad("Column", "%v", err)
		}
	}
	data["alert_column"], data["alert_op"], data["alert_value"] = a.column, a.op, a.value
	return nil
}

// alertColumnLabel is the watched column's heading. A column the report does
// not have, or that the role it runs as may not read, is refused: an alert on
// a hidden value would tell what it is, or never speak at all.
func alertColumnLabel(tenantID, role string, def ReportDefinition, key string) (string, error) {
	if reportItemColumn(def) >= 0 {
		def = withItemColumns(def, reportItemAttributes(tenantID))
	}
	columns := def.Columns
	if hide := reportHideFor(tenantID, role, def); hide != nil {
		columns = hide.columns(columns)
	}
	for _, c := range def.Columns {
		if c.Key != key || c.Type == "image" {
			continue
		}
		for _, seen := range columns {
			if seen.Key == key && !reportColumnMasked(tenantID, c, role) {
				return c.Label, nil
			}
		}
		return "", fmt.Errorf("%s does not see %s in this report", role, c.Label)
	}
	return "", fmt.Errorf("this report has no column %q - choose it again", key)
}

// newAlertLines cuts a run's rows to the lines that match and were not sent
// before, and returns what to remember once they have gone out.
func newAlertLines(data map[string]interface{}, columns []ReportColumn, rows []map[string]interface{}) (news []map[string]interface{}, sent string) {
	a := reportAlertOf(data)
	mark := alertPrint(data)
	before := map[string]bool{}
	if old, ok := strings.CutPrefix(strField(data, alertSentField), mark+":"); ok {
		for ; len(old) >= alertKeyLen; old = old[alertKeyLen:] {
			before[old[:alertKeyLen]] = true
		}
	}
	var memory strings.Builder
	memory.WriteString(mark + ":")
	seen := map[string]int{}
	news = []map[string]interface{}{}
	for _, r := range rows {
		if !a.keep(r[a.column]) {
			continue
		}
		line := alertLineText(columns, r, a.column)
		seen[line]++
		key := alertHash(line, strconv.Itoa(seen[line]))
		memory.WriteString(key)
		if !before[key] {
			news = append(news, r)
		}
	}
	return news, memory.String()
}

// alertRows is what a run sends: every row of a plain schedule, or an alert's
// new lines with what to remember. An alert that matches more than a schedule
// may carry is refused, as the whole report would be.
func alertRows(tenantID string, data map[string]interface{}, def *ReportDefinition, rows []map[string]interface{}) ([]map[string]interface{}, string, error) {
	if !reportAlertOf(data).on() {
		return rows, "", nil
	}
	news, sent := newAlertLines(data, def.Columns, rows)
	if limit := GetSettingInt(tenantID, "platform.max_sync_report_rows"); len(sent)/alertKeyLen > limit+1 {
		return nil, "", reportTooBig(limit)
	}
	return news, sent, nil
}

// alertPrint is the settings that make one alert: change any and it is a new one.
func alertPrint(data map[string]interface{}) string {
	parts := []string{}
	for _, k := range []string{"report_id", "params_json", "requested_role", "alert_column", "alert_op", "alert_value", "recipient_email", "webhook_url"} {
		parts = append(parts, strings.TrimSpace(strField(data, k)))
	}
	return alertHash(parts...)
}

func alertHash(parts ...string) string {
	raw, _ := json.Marshal(parts) // a []string always marshals
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])[:alertKeyLen]
}

var alertDecimalText = regexp.MustCompile(`^-?\d+\.\d+$`)

// alertLineText is what makes a line the same line tomorrow: its names, codes
// and dates. Its figures and the watched column are left out, since "12 days
// late" is the same late order as "11 days late". A line with nothing but
// figures is told by them.
func alertLineText(columns []ReportColumn, row map[string]interface{}, watched string) string {
	var names, all []string
	for _, c := range columns {
		v := row[c.Key]
		if reportCellBlank(v) {
			continue
		}
		text := reportViewText(v)
		all = append(all, c.Key, text)
		if _, figure := reportCellNumber(v, false); figure || c.Total || c.Key == watched || alertDecimalText.MatchString(text) {
			continue
		}
		names = append(names, c.Key, text)
	}
	if len(names) == 0 {
		names = all
	}
	raw, _ := json.Marshal(names)
	return string(raw)
}

// alertMailProblem says why an alert's email cannot leave this server, so its
// lines are not marked as sent when nobody was told.
func alertMailProblem(data map[string]interface{}) error {
	if strings.TrimSpace(strField(data, "recipient_email")) != "" && os.Getenv("SMTP_HOST") == "" {
		return fmt.Errorf("mail is not set up on this server")
	}
	return nil
}

// alertEmail is the message an alert sends. ok is false for a delivery with no
// condition.
func alertEmail(payload map[string]interface{}) (m OutboxEmail, ok bool) {
	condition := pimString(payload["alert"])
	if condition == "" {
		return m, false
	}
	label := pimString(payload["report_id"])
	if def, found := reportRegistry[label]; found {
		label = def.Label
	}
	lines := fmt.Sprintf("%v new lines", payload["row_count"])
	if lines == "1 new lines" {
		lines = "1 new line"
	}
	return OutboxEmail{
		To: pimString(payload["recipient_email"]), Subject: "Alert: " + label + " - " + lines,
		Body:       fmt.Sprintf("%s: %s.\nCondition: %s.\nThe lines are attached.", label, lines, condition),
		AttachName: pimString(payload["report_id"]) + ".csv", AttachType: "text/csv", Attach: []byte(pimString(payload["csv"])),
	}, true
}
