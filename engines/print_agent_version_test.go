package engines

import (
	"testing"
	"wholeops_erp/db"
)

// 589.1: the page sends the PrintBridge release it read from the PC's agent;
// only a plain release number is kept, so nothing else reaches a history.
func TestCleanAgentVersionKeepsOnlyAReleaseNumber(t *testing.T) {
	for in, want := range map[string]string{
		"0.3.5": "0.3.5", " 0.3.5 ": "0.3.5", "1.2.3.4": "1.2.3.4", "10.0": "10.0",
		"": "", "1": "", "v0.3.5": "", "0.3.5-beta": "", "0.3.5<b>": "", "12345.1": "", "1.2.3.4.5": "", "0..5": "",
	} {
		if got := CleanAgentVersion(in); got != want {
			t.Errorf("CleanAgentVersion(%q) = %q, want %q", in, got, want)
		}
	}
}

// 589.1: every print history keeps the PrintBridge release that printed it -
// the PrintBridge job log, the document print log (agent prints only) and the
// sticker print history, where a retry that went out names its own release.
func TestPrintHistoryKeepsThePrintBridgeRelease(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID, schema := uniqueLifecycleTenant(t)
	defer dropLifecycleTenant(tenantID, schema)
	if _, err := ProvisionTenantSchema(tenantID, schema, "0.1.0-test"); err != nil {
		t.Fatalf("ProvisionTenantSchema: %v", err)
	}

	// The PrintBridge job log, a failed try included; a bad value is no release.
	for _, j := range []struct{ ref, status, version string }{{"J-1", "Submitted", "0.3.5"}, {"J-2", "Failed", "0.3.4"}, {"J-3", "Submitted", "<b>0.3.5</b>"}, {"J-4", "Submitted", ""}} {
		if err := LogPrintJob(tenantID, "Sticker", j.ref, "PRN-1", "DP27 Label Printer", "PDF", 1, "asha", j.status, "", j.version); err != nil {
			t.Fatal(err)
		}
	}
	jobs, err := GetPrintJobLog(tenantID, 10)
	if err != nil || len(jobs) != 4 {
		t.Fatalf("job log: %d rows, %v", len(jobs), err)
	}
	gotJobs := map[string]string{}
	for _, j := range jobs {
		gotJobs[j.DocumentRef] = j.AgentVersion
	}
	if gotJobs["J-1"] != "0.3.5" || gotJobs["J-2"] != "0.3.4" || gotJobs["J-3"] != "" || gotJobs["J-4"] != "" {
		t.Errorf("job log releases: %v", gotJobs)
	}

	// Document prints: kept only when the print went out through PrintBridge.
	for _, p := range []struct{ id, channel string }{{"PO-1", "agent"}, {"PO-2", "browser"}, {"PO-3", ""}} {
		if err := RecordDocumentPrint(tenantID, "manager1", DocumentPrint{Txn: "PurchaseOrder", Doctype: "PurchaseOrder", DocID: p.id, Number: p.id,
			Action: PrintActionPrint, Channel: p.channel, AgentVersion: "0.3.5"}); err != nil {
			t.Fatal(err)
		}
	}
	docs, err := ListDocumentPrints(tenantID, DocumentPrintFilter{})
	if err != nil || len(docs) != 3 {
		t.Fatalf("document prints: %d rows, %v", len(docs), err)
	}
	for _, d := range docs {
		if want := map[string]string{"PO-1": "0.3.5"}[d.DocID]; d.AgentVersion != want {
			t.Errorf("document print %s (%s) kept release %q, want %q", d.DocID, d.Outcome, d.AgentVersion, want)
		}
	}

	// Sticker history: the release of the PC that asked; a failed try that
	// names a release keeps it, one that names none keeps the one before.
	if _, err := db.DB.Exec("INSERT INTO " + schema + `.documents (id, doctype, data, status, created_by) VALUES ('PRN-1', 'Printer', '{"code":"PRN-1","name":"Label printer","status":"Active"}', 'Active', 'system')`); err != nil {
		t.Fatal(err)
	}
	for _, p := range []struct{ sku, key, version string }{{"V-1", "vkey-1", "0.3.4"}, {"V-2", "vkey-2", ""}, {"V-3", "vkey-3", "not a release"}} {
		if _, err := PrintStickers(tenantID, []string{p.sku}, "PRN-1", "asha", "", 1, StickerPrintOptions{RequestKey: p.key, AgentVersion: p.version}); err != nil {
			t.Fatal(err)
		}
	}
	stickers := func() map[string]string {
		t.Helper()
		rows, err := GetPrintHistory(tenantID)
		if err != nil || len(rows) != 3 {
			t.Fatalf("sticker history: %d rows, %v", len(rows), err)
		}
		got := map[string]string{}
		for _, r := range rows {
			got[r.SKU] = r.AgentVersion
		}
		return got
	}
	if got := stickers(); got["V-1"] != "0.3.4" || got["V-2"] != "" || got["V-3"] != "" {
		t.Errorf("sticker history as asked: %v", got)
	}
	if err := MarkStickerPrint(tenantID, "asha", "vkey-1", true, "refused", ""); err != nil {
		t.Fatal(err)
	}
	if got := stickers(); got["V-1"] != "0.3.4" {
		t.Errorf("a try that names no release keeps the one before: %v", got)
	}
	if err := MarkStickerPrint(tenantID, "asha", "vkey-1", false, "", "0.3.5"); err != nil {
		t.Fatal(err)
	}
	if err := MarkStickerPrint(tenantID, "bala", "vkey-2", false, "", "0.3.5"); err != nil {
		t.Fatal(err)
	}
	if got := stickers(); got["V-1"] != "0.3.5" || got["V-2"] != "" {
		t.Errorf("the retry's release, and not on another user's print: %v", got)
	}
}
