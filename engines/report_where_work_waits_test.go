package engines

import (
	"errors"
	"testing"
	"wholeops_erp/db"
)

// workWaitOnward decides which statuses count as waiting: the next step does,
// giving up, reopening and resting states do not.
func TestWorkWaitOnward(t *testing.T) {
	for _, c := range []struct {
		from, to string
		want     bool
	}{
		{"Draft", "Pending Approval", true}, {"Pending Approval", "Approved", true}, {"Approved", "Closed", true},
		{"Approved", "Paid", true}, {"Draft", "Active", true}, {"Recount Requested", "Pending Approval", true},
		{"Approved", "Pending Approval", false}, {"Approved", "Cancelled", false}, {"Rejected", "Draft", false},
		{"Active", "Inactive", false}, {"Paused", "Active", false}, {"Closed", "Open", false},
	} {
		if got := workWaitOnward(c.from, c.to); got != c.want {
			t.Errorf("%s to %s: onward %v, want %v", c.from, c.to, got, c.want)
		}
	}
}

// Item 661.1: the report times each stay from the trigger's own audit rows,
// counts what was sent back, lists what waits now with the longest first,
// leaves finished and deleted records out, and needs the audit log right.
func TestWhereWorkWaits(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID, schema := uniqueLifecycleTenant(t)
	defer dropLifecycleTenant(tenantID, schema)
	if _, err := ProvisionTenantSchema(tenantID, schema, "0.1.0-test"); err != nil {
		t.Fatalf("ProvisionTenantSchema: %v", err)
	}
	exec := func(q string, args ...interface{}) {
		t.Helper()
		if _, err := db.DB.Exec(q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	// make writes a record through its statuses, then dates each step: ages[i]
	// is how many days ago it entered statuses[i]. The trigger writes the rows;
	// only their times are moved.
	make := func(doctype, id string, statuses []string, ages []float64) {
		t.Helper()
		exec(`INSERT INTO `+schema+`.documents (id, doctype, data, status, created_by, updated_by, created_at)
			VALUES ($1, $2, '{}', $3, 'maker1', 'maker1', LOCALTIMESTAMP - $4::float8 * interval '1 day')`, id, doctype, statuses[0], ages[0])
		exec(`UPDATE `+schema+`.audit_logs SET created_at = LOCALTIMESTAMP - $2::float8 * interval '1 day' WHERE entity_id = $1`, id, ages[0])
		for i, s := range statuses[1:] {
			var seq int64
			if err := db.DB.QueryRow(`SELECT COALESCE(MAX(seq), 0) FROM ` + schema + `.audit_logs`).Scan(&seq); err != nil {
				t.Fatal(err)
			}
			exec(`UPDATE `+schema+`.documents SET status = $2, updated_by = 'manager1' WHERE id = $1`, id, s)
			exec(`UPDATE `+schema+`.audit_logs SET created_at = LOCALTIMESTAMP - $3::float8 * interval '1 day' WHERE entity_id = $1 AND seq > $2`, id, seq, ages[i+1])
		}
	}
	const draft, pending, approved, rejected, closed = "Draft", "Pending Approval", "Approved", "Rejected", "Closed"
	make("PurchaseOrder", "WW-1", []string{draft, pending, approved, closed}, []float64{20, 19, 17, 7})
	make("PurchaseOrder", "WW-2", []string{draft, pending, draft, pending, approved, closed}, []float64{30, 29, 25, 24, 20, 10})
	make("PurchaseOrder", "WW-3", []string{draft, pending, rejected}, []float64{12, 11, 9})
	make("PurchaseOrder", "WW-4", []string{draft, pending}, []float64{16, 15})
	make("PurchaseOrder", "WW-5", []string{draft, pending}, []float64{4, 3})
	make("PurchaseOrder", "WW-6", []string{draft, pending}, []float64{40, 39})
	exec(`UPDATE ` + schema + `.documents SET deleted_at = CURRENT_TIMESTAMP, updated_by = 'manager1' WHERE id = 'WW-6'`)
	make("Brand", "WW-7", []string{"Active"}, []float64{50})
	// Nobody has ever moved one of these on: the step must still show.
	make("ServiceTicket", "WW-8", []string{"Open"}, []float64{33})

	run := func(p map[string]string) map[string]map[string]interface{} {
		t.Helper()
		_, rows, _, err := RunReport(tenantID, WhereWorkWaitsReportID, "Auditor", "auditor1", p)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]map[string]interface{}{}
		for _, r := range rows {
			out[r["step"].(string)] = r
		}
		return out
	}
	expect := func(got map[string]interface{}, want map[string]interface{}) {
		t.Helper()
		for k, v := range want {
			if got[k] != v {
				t.Errorf("%v %s = %v, want %v", got["step"], k, got[k], v)
			}
		}
	}
	all := run(nil)
	// Stays in approval: 2, 4, 4 and 2 days. Two went back: one returned, one rejected.
	expect(all["Purchase Order · Pending Approval"], map[string]interface{}{"passed": 4, "usual_days": 2.0, "slow_days": 4.0,
		"sent_back": 2, "waiting": 2, "late": 1, "longest_days": 15.0})
	expect(all["Purchase Order · Approved"], map[string]interface{}{"passed": 2, "usual_days": 10.0, "sent_back": 0, "waiting": 0, "longest_days": nil})
	expect(all["Service Ticket · Open"], map[string]interface{}{"passed": 0, "usual_days": nil, "waiting": 1, "longest_days": 33.0})
	for _, step := range []string{"Purchase Order · Rejected", "Purchase Order · Closed", "Brand · Active"} {
		if all[step] != nil {
			t.Errorf("%s is finished, not waiting: %v", step, all[step])
		}
	}

	// The filters: a type by either spelling, and dates that keep only some stays.
	if got := run(map[string]string{"record_type": "purchase order"}); got["Service Ticket · Open"] != nil || got["Purchase Order · Pending Approval"] == nil {
		t.Errorf("record type filter gave %v", got)
	}
	var day string
	if err := db.DB.QueryRow(`SELECT (LOCALTIMESTAMP - interval '14 days')::date::text`).Scan(&day); err != nil {
		t.Fatal(err)
	}
	expect(run(map[string]string{"from": day})["Purchase Order · Pending Approval"], map[string]interface{}{"passed": 1, "usual_days": 2.0, "waiting": 2})
	expect(run(map[string]string{"to": day})["Purchase Order · Pending Approval"], map[string]interface{}{"passed": 3, "sent_back": 1, "waiting": 2})

	lines, err := RunReportDrillDown(tenantID, WhereWorkWaitsReportID, "Auditor", "Purchase Order · Pending Approval", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 || lines[0]["record"] != "WW-4" || lines[1]["record"] != "WW-5" || lines[0]["waiting_days"] != 15.0 {
		t.Errorf("records behind the step: %v", lines)
	}

	_, _, _, err = RunReport(tenantID, WhereWorkWaitsReportID, RoleCashier, "cashier1", nil)
	var refused *ValidationError
	if !errors.As(err, &refused) || refused.Code != "GLOBAL-0011" {
		t.Errorf("a cashier ran it: %v", err)
	}
}
