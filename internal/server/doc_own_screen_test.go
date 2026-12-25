package server

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"wholeops_erp/db"
	"wholeops_erp/engines"
)

// 439.1: a record type with no form fields can never be saved on the generic
// form (META-0196 "This form is not configured"), so it must be on
// madeOnOwnScreen, which takes New off its list. AddonInstall (370.18) was
// missed and offered a blank New form.
func TestRecordTypesWithoutFieldsAreMadeOnOwnScreen(t *testing.T) {
	db.InitDB(testConnStr())
	rows, err := db.DB.Query(`SELECT m.name FROM tenant_default.doctype_meta m
		WHERE NOT EXISTS (SELECT 1 FROM tenant_default.doctype_fields f WHERE f.doctype_name = m.name)
		ORDER BY 1`)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer rows.Close()
	own := map[string]bool{}
	for _, d := range madeOnOwnScreen {
		own[d] = true
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan: %v", err)
		}
		if !own[name] {
			t.Errorf("%s has no form fields but is not in madeOnOwnScreen, so its list offers a New that cannot save", name)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
}

// 628.14: a record type whose plain save is refused because it is made on its
// own page must be on madeOnOwnScreen too, or Setup's list offers a New that
// always fails (Workflow, WorkflowTask and PIMValueRule did, from 556.5/556.6).
func TestRecordTypesSavedOnlyOnTheirPageAreMadeOnOwnScreen(t *testing.T) {
	own := map[string]bool{}
	for _, d := range madeOnOwnScreen {
		own[d] = true
	}
	for _, d := range []string{engines.WorkflowDoctype, engines.WorkflowTaskDoctype, engines.PIMValueRuleDoctype} {
		err := engines.ValidateParityFoundationDocument("default", d, map[string]interface{}{"name": "x"})
		if err == nil || !strings.Contains(err.Error(), "are made on") {
			t.Errorf("%s: a plain save should be refused as made on its own page, got %v", d, err)
		}
		if !own[d] {
			t.Errorf("%s is saved only on its own page but is not in madeOnOwnScreen, so Setup's list offers a New that always fails", d)
		}
	}
}

// 628.14: canCreateDoctype is false for every type on madeOnOwnScreen (it is
// Setup's New), so a page that makes one must ask canDo('create', ...). The
// OMS Raise claim and Carrier claim buttons asked canCreateDoctype('CarrierClaim')
// and were hidden from everyone.
func TestOwnScreenPagesDoNotHideTheirOwnNew(t *testing.T) {
	var files []string
	_ = filepath.WalkDir("../../public", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".js") && !strings.HasSuffix(p, ".test.mjs") {
			files = append(files, p)
		}
		return nil
	})
	if len(files) < 20 {
		t.Fatalf("found only %d scripts under public/", len(files))
	}
	for _, f := range files {
		body, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range madeOnOwnScreen {
			if regexp.MustCompile(`canCreateDoctype\(\s*['"]` + regexp.QuoteMeta(d) + `['"]\s*\)`).Match(body) {
				t.Errorf("%s asks canCreateDoctype('%s'), which is always false for a type made on its own screen: use canDo('create', '%s')", filepath.ToSlash(f), d, d)
			}
		}
	}
}

// 660.7: a return or a refund typed by hand - a refund already Approved could be
// paid out with no return behind it - is refused for everyone, reads are not.
func TestReturnsAndRefundsCannotBeTyped(t *testing.T) {
	db.InitDB(testConnStr())
	for _, d := range []string{"ReturnRequest", "RefundRequest"} {
		for method, want := range map[string]int{http.MethodPost: http.StatusForbidden, http.MethodDelete: http.StatusForbidden, http.MethodGet: http.StatusNotFound} {
			req := httptest.NewRequest(method, "/api/v1/doc/"+d+"/S6607-NONE", strings.NewReader(`{"status":"Approved","amount":500}`))
			req.SetPathValue("doctype", d)
			req.SetPathValue("id", "S6607-NONE")
			req.Header.Set("Resolved-Tenant-ID", "default")
			req.Header.Set("Resolved-Role", "Super Admin")
			req.Header.Set("Resolved-User-ID", "admin")
			rec := httptest.NewRecorder()
			handleGenericDoc(rec, req)
			if rec.Code != want {
				t.Errorf("%s %s: %d %s, want %d", method, d, rec.Code, rec.Body.String(), want)
			}
		}
		if !engines.OwnScreenRecord(d) {
			t.Errorf("%s can still be imported", d)
		}
	}
}

// 660.6: a log the app writes about itself cannot be typed, changed, deleted or
// imported by anyone, a Super Admin included, and no list offers New for it.
func TestSystemLogsCannotBeWrittenByHand(t *testing.T) {
	db.InitDB(testConnStr())
	own := map[string]bool{}
	for _, d := range madeOnOwnScreen {
		own[d] = true
	}
	for _, d := range []string{"DocumentEditHistory", "StockLedgerEntry", "ReportRunLog", "NotificationLog", "TaskCompletionLog",
		"StorageBalanceSnapshot", "CourierTrackingEvent", "ContentAssistLog", "ReportExportJob", "ChannelSyncRun"} {
		if !engines.SystemWritten(d) || !own[d] {
			t.Errorf("%s: SystemWritten %v, madeOnOwnScreen %v; both must hold", d, engines.SystemWritten(d), own[d])
		}
		for _, method := range []string{http.MethodPost, http.MethodDelete} {
			req := httptest.NewRequest(method, "/api/v1/doc/"+d+"/X1", strings.NewReader(`{"reason":"forged"}`))
			req.SetPathValue("doctype", d)
			req.SetPathValue("id", "X1")
			req.Header.Set("Resolved-Tenant-ID", "default")
			req.Header.Set("Resolved-Role", "Super Admin")
			rec := httptest.NewRecorder()
			handleGenericDocInner(rec, req)
			if rec.Code != http.StatusForbidden {
				t.Errorf("%s %s answered %d, want 403", method, d, rec.Code)
			}
		}
	}
	if _, err := engines.BulkImportCSV("default", "DocumentEditHistory", strings.NewReader("document_type,document_id,edited_by,reason,edited_at\nPOSCart,B1,x,y,2026-12-01\n"), "system", "", true); err == nil || !strings.Contains(err.Error(), "writes this record itself") {
		t.Errorf("an import of the edit history was not refused: %v", err)
	}
}
