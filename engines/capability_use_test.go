package engines

import (
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
	"wholeops_erp/db"
)

// Item 575.6: a limit that names a tracker item stands only while that item is
// open. By December nearly every limit in the register named an item closed in
// November, and the sidebar marked finished screens Preview.
func TestMaturityLimitsNameOpenItems(t *testing.T) {
	raw, err := os.ReadFile("../docs/micro_checklist.md")
	if err != nil {
		t.Fatal(err)
	}
	open := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^\s*- \[ \] \*\*(\d+(?:\.\d+)+[a-z]?)\b`).FindAllStringSubmatch(string(raw), -1) {
		open[m[1]] = true
	}
	if len(open) == 0 {
		t.Fatal("no open item was read from the tracker; has its format changed?")
	}
	itemID := regexp.MustCompile(`\((\d+(?:\.\d+)+[a-z]?)\)`)
	for _, c := range CapabilityMaturityRegistry() {
		for _, m := range itemID.FindAllStringSubmatch(c.Limits, -1) {
			if !open[m[1]] {
				t.Errorf("%s: its limit names %s, which is not an open item. Take the limit out, or say what is still true", c.Key, m[1])
			}
		}
		for _, e := range c.Evidence {
			doc, _, _ := strings.Cut(e, " ")
			if !strings.HasPrefix(doc, "docs/") {
				continue
			}
			if _, err := os.Stat("../" + doc); err != nil {
				t.Errorf("%s: its evidence %s does not exist", c.Key, doc)
			}
		}
	}
	for key := range capabilityRecords {
		if _, ok := maturityByKey()[key]; !ok {
			t.Errorf("capabilityRecords counts %s, which is not in the register", key)
		}
	}
}

// Item 575.7: use is counted from finished records of the last 90 days, client
// by client; a draft, an old record and a sandbox count for nothing.
func TestCapabilityUseCountsFinishedRecords(t *testing.T) {
	_, schema, cleanup, insert := gateEntryTestTenant(t)
	defer cleanup()
	insert("TO-1", "TransferOrder", "Received", map[string]interface{}{"code": "TO-1"})
	insert("TO-2", "TransferOrder", "Received", map[string]interface{}{"code": "TO-2"})
	insert("TO-3", "TransferOrder", "Draft", map[string]interface{}{"code": "TO-3"})
	insert("TO-OLD", "TransferOrder", "Received", map[string]interface{}{"code": "TO-OLD"})
	insert("EC-1", "ExpenseClaim", "Pending Approval", map[string]interface{}{"code": "EC-1"})
	if _, err := db.DB.Exec("UPDATE " + schema + ".documents SET updated_at = LOCALTIMESTAMP - INTERVAL '100 days' WHERE id = 'TO-OLD'"); err != nil {
		t.Fatal(err)
	}
	use := func(clients ...ControlPanelClient) map[string]CapabilityMaturity {
		out := map[string]CapabilityMaturity{}
		for _, c := range CapabilityMaturityWithUse(clients) {
			out[c.Key] = c
		}
		return out
	}
	got := use(ControlPanelClient{Name: "Shop A", Schema: schema}, ControlPanelClient{Name: "Sandbox", Schema: schema, IsSandbox: true})
	tr := got["inventory.transfers_adjustments"]
	if !tr.Measured || len(tr.UsedBy) != 1 || tr.UsedBy[0].Client != "Shop A" || tr.UsedBy[0].Records != 2 || time.Since(tr.UsedBy[0].Last) > 24*time.Hour {
		t.Errorf("transfers: %+v", tr.UsedBy)
	}
	if ec := got["expenses.claims"]; !ec.Measured || len(ec.UsedBy) != 0 {
		t.Errorf("a claim waiting for approval is not use: %+v", ec)
	}
	if ec := got["expenses.claims"]; !strings.HasPrefix(ec.Limits, "no client ") {
		t.Errorf("with no claim paid the limit should say so: %q", ec.Limits)
	}
	insert("EC-2", "ExpenseClaim", "Paid", map[string]interface{}{"code": "EC-2"})
	if ec := use(ControlPanelClient{Name: "Shop A", Schema: schema})["expenses.claims"]; len(ec.UsedBy) != 1 || strings.Contains(ec.Limits, "no client ") {
		t.Errorf("a paid claim ends the no-client limit: %+v", ec)
	}
	if rc := got["reports.catalog"]; rc.Measured || len(rc.UsedBy) != 0 {
		t.Errorf("reports have no record of their own to count: %+v", rc)
	}
	for _, c := range CapabilityMaturityRegistry() {
		if c.Measured || c.UsedBy != nil {
			t.Fatalf("the register itself was changed by a count: %+v", c)
		}
	}
}

// Item 575.5: Needs action names a client whose books checks do not tie, since
// when, and a client whose printer refuses its prints.
func TestClientFindingsNameBooksAndPrints(t *testing.T) {
	_, schema, cleanup, _ := gateEntryTestTenant(t)
	defer cleanup()
	night := func(daysAgo int, id, label string, tied bool) {
		t.Helper()
		if _, err := db.DB.Exec("INSERT INTO "+schema+".reconciliation_results (check_id, label, tied, difference, detail, ran_at) VALUES ($1, $2, $3, 0, '', LOCALTIMESTAMP - make_interval(days => $4))",
			id, label, tied, daysAgo); err != nil {
			t.Fatal(err)
		}
	}
	if got := booksCheckFindings(schema); len(got) != 0 {
		t.Fatalf("no nights, no finding: %+v", got)
	}
	night(5, "sales-register", "Sales Register", false) // an older fault, since put right
	night(4, "sales-register", "Sales Register", true)
	night(2, "sales-register", "Sales Register", false)
	night(1, "sales-register", "Sales Register", false)
	night(1, "ar", "AR Aging", true)
	got := booksCheckFindings(schema)
	var since string
	if err := db.DB.QueryRow("SELECT TO_CHAR(LOCALTIMESTAMP - INTERVAL '2 days', 'DD/MM/YYYY')").Scan(&since); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Title != "Books checks not tied: 1" || got[0].Detail != "Since "+since+": Sales Register" || got[0].Next == "" {
		t.Fatalf("books finding = %+v, want one since %s", got, since)
	}
	night(0, "sales-register", "Sales Register", true)
	if got := booksCheckFindings(schema); len(got) != 0 {
		t.Fatalf("a check that ties again is still listed: %+v", got)
	}

	prints := func(n int, status string) {
		t.Helper()
		if _, err := db.DB.Exec("INSERT INTO "+schema+".print_job_log (job_type, status, error_detail) SELECT 'Sticker', $2::text, CASE WHEN $2::text = 'Failed' THEN 'the printer refused the page' END FROM generate_series(1, $1)", n, status); err != nil {
			t.Fatal(err)
		}
	}
	prints(4, "Failed")
	if got := printFailureFindings(schema); len(got) != 0 {
		t.Fatalf("four refusals are not a failing printer: %+v", got)
	}
	prints(2, "Failed")
	prints(10, "Submitted")
	if got := printFailureFindings(schema); len(got) != 1 || got[0].Title != "Prints failed in the last day: 6 of 16" || !strings.Contains(got[0].Detail, "refused the page") {
		t.Fatalf("print finding = %+v", got)
	}
	prints(20, "Submitted")
	if got := printFailureFindings(schema); len(got) != 0 {
		t.Fatalf("6 of 36 is not a failing printer: %+v", got)
	}
}
