// Tests for 676.1 ("fix all approval"): a report that lists many record types -
// the approval history, the own approval decisions, the stale approvals -
// shows a role only the rows of types it reads, as the Approvals list does
// (664.1); full access and the audit log right still see every row.

package engines

import (
	"context"
	"fmt"
	"testing"

	"wholeops_erp/db"
)

// TestRowTypedReportsCutEveryRow: every report that names a row's record type
// has that column, and none pages or totals in SQL, where the cut in
// RunReportContext would come after the page and the count were taken.
func TestRowTypedReportsCutEveryRow(t *testing.T) {
	want := map[string]bool{"cat-approval-history-report": false, "own-approval-decisions": false, "exception-stale-approvals": false}
	for _, def := range ListReportDefinitions() {
		if def.RowTypeKey == "" {
			continue
		}
		if _, listed := want[def.ID]; listed {
			want[def.ID] = true
		}
		if def.RunPage != nil || def.EachRow != nil {
			t.Errorf("%s names its rows' record type but pages or totals in SQL", def.ID)
		}
		found := false
		for _, c := range def.Columns {
			found = found || c.Key == def.RowTypeKey
		}
		if !found {
			t.Errorf("%s: no column %q holds its rows' record type", def.ID, def.RowTypeKey)
		}
	}
	for id, ok := range want {
		if !ok {
			t.Errorf("%s lists approvals of every record type but does not name its rows' type", id)
		}
	}
}

// TestApprovalReportsShowOnlyTheTypesARoleReads: a buyer reading purchase
// orders sees the order's approvals and not a salary revision's, on all three
// reports; Admin and an Auditor (audit log right) see both.
func TestApprovalReportsShowOnlyTheTypesARoleReads(t *testing.T) {
	tenant, schema := healTestTenant(t)
	const buyer = "Report Reader 676"
	const po, salary = "T676-PO", "T676-SR"
	if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.module_entitlements (module_key, enabled) VALUES ('reports', TRUE)
		ON CONFLICT (module_key) DO UPDATE SET enabled = TRUE`, schema)); err != nil {
		t.Fatalf("reports on: %v", err)
	}
	for _, d := range [][2]string{{po, "PurchaseOrder"}, {salary, "SalaryRevision"}} {
		if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, data, status, created_by, updated_at)
			VALUES ($1, $2, jsonb_build_object('code', $3::text), 'Pending Approval', 'tester', now() - interval '48 hours')`, schema), d[0], d[1], d[0]); err != nil {
			t.Fatalf("seed %s: %v", d[1], err)
		}
		if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.approval_log (doctype, document_id, action, actor_user_id, actor_role, amount, comment)
			VALUES ($1, $2, 'Approved', 'owner676', 'Store Manager', 500, $3)`, schema), d[1], d[0], ownDecisionMark+" test 676"); err != nil {
			t.Fatalf("log %s: %v", d[1], err)
		}
	}
	reportAccessGrant(t, schema, buyer, "PurchaseOrder")
	if !RoleOwnsRight(tenant, "Auditor", "audit.logs") || HasFullAccess("Auditor") {
		t.Fatal("fixture: the Auditor should hold the audit log right without full access")
	}

	reports := []struct{ id, idKey, typeKey string }{
		{"cat-approval-history-report", "document_no", "document_type"},
		{"own-approval-decisions", "document_id", "doctype"},
		{"exception-stale-approvals", "id", "doctype"},
	}
	seen := func(role, report, idKey string, params map[string]string) map[string]bool {
		t.Helper()
		_, rows, _, err := RunReportContext(context.Background(), tenant, report, role, "", params)
		if err != nil {
			t.Fatalf("%s as %s: %v", report, role, err)
		}
		out := map[string]bool{}
		for _, r := range rows {
			if v, _ := r[idKey].(string); v == po || v == salary {
				out[v] = true
			}
		}
		return out
	}
	for _, r := range reports {
		params := map[string]string{}
		if r.id == "exception-stale-approvals" {
			params["threshold_hours"] = "24"
		}
		if got := seen(buyer, r.id, r.idKey, params); !got[po] || got[salary] {
			t.Errorf("%s as a buyer reading purchase orders: want the order only, got %v", r.id, got)
		}
		for _, role := range []string{RoleAdmin, "Auditor"} {
			if got := seen(role, r.id, r.idKey, params); !got[po] || !got[salary] {
				t.Errorf("%s as %s: want both records, got %v", r.id, role, got)
			}
		}
	}
}
