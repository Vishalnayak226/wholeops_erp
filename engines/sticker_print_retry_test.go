package engines

import (
	"encoding/json"
	"strings"
	"testing"
	"wholeops_erp/db"
)

// Stage 55.19: a retried print with the same request key returns the labels
// again but writes the print history once; without a key, behaviour is as
// before (each request is its own run).
func TestStickerPrintRetryWritesHistoryOnce(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID, schema := uniqueLifecycleTenant(t)
	defer dropLifecycleTenant(tenantID, schema)
	if _, err := ProvisionTenantSchema(tenantID, schema, "0.1.0-test"); err != nil {
		t.Fatalf("ProvisionTenantSchema: %v", err)
	}
	for id, data := range map[string]map[string]interface{}{
		"PRN-1":    {"code": "PRN-1", "name": "Label printer", "status": "Active"},
		"ITEM-R-1": {"code": "R-1", "name": "Retry one", "barcode": "8900000000011"},
		"ITEM-R-2": {"code": "R-2", "name": "Retry two"},
	} {
		doctype := "Item"
		if id == "PRN-1" {
			doctype = "Printer"
		}
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec("INSERT INTO "+schema+".documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, 'Active', 'system')", id, doctype, raw); err != nil {
			t.Fatal(err)
		}
	}
	rows := func() int {
		var n int
		db.DB.QueryRow("SELECT COUNT(*) FROM " + schema + ".sticker_print_log WHERE sku IN ('R-1', 'R-2')").Scan(&n)
		return n
	}
	key := StickerPrintOptions{RequestKey: "retry-key-1"}
	first, err := PrintStickers(tenantID, []string{"R-1", "R-2"}, "PRN-1", "admin", "", 2, key)
	if err != nil || len(first) != 2 {
		t.Fatalf("first print: %v %v", first, err)
	}
	again, err := PrintStickers(tenantID, []string{"R-1", "R-2"}, "PRN-1", "admin", "", 2, key)
	if err != nil || len(again) != 2 || again[0].Barcode != "8900000000011" || again[1].Barcode != "R-2" {
		t.Fatalf("a retry still returns the labels (barcode, or the SKU when there is none): %+v %v", again, err)
	}
	if rows() != 2 {
		t.Fatalf("history rows after a keyed retry = %d, want 2", rows())
	}
	if _, err := PrintStickers(tenantID, []string{"R-1"}, "PRN-1", "admin", "reprint: torn", 1); err != nil {
		t.Fatal(err)
	}
	if rows() != 3 {
		t.Fatalf("an unkeyed print is its own run: rows = %d, want 3", rows())
	}

	// Stage 133.3: a preview returns the same labels and writes no history,
	// even with the key a later Print reuses; that Print then logs once.
	preview := StickerPrintOptions{RequestKey: "preview-key-1", Preview: true}
	shown, err := PrintStickers(tenantID, []string{"R-1", "R-2"}, "PRN-1", "admin", "", 3, preview)
	if err != nil || len(shown) != 2 || shown[0].Barcode != "8900000000011" || shown[0].Name != "Retry one" {
		t.Fatalf("preview labels: %+v %v", shown, err)
	}
	if rows() != 3 {
		t.Fatalf("history rows after a preview = %d, want 3 (nothing logged)", rows())
	}
	if _, err := PrintStickers(tenantID, []string{"R-1", "R-2"}, "PRN-1", "admin", "", 3, StickerPrintOptions{RequestKey: "preview-key-1"}); err != nil {
		t.Fatal(err)
	}
	if rows() != 5 {
		t.Fatalf("the print after a preview logs its run: rows = %d, want 5", rows())
	}
	if _, err := PrintStickers(tenantID, []string{"R-1"}, "NO-SUCH-PRN", "admin", "", 1, preview); err == nil {
		t.Fatal("a preview still checks the printer like a print does")
	}
}

// 572.1: a print the printer refused says Failed on its own history rows, with
// the reason, and only there; a later try that goes out takes it back. Someone
// else cannot mark it, and a phone's label request it was for is not Printed.
func TestStickerHistorySaysAPrintFailed(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID, schema := uniqueLifecycleTenant(t)
	defer dropLifecycleTenant(tenantID, schema)
	if _, err := ProvisionTenantSchema(tenantID, schema, "0.1.0-test"); err != nil {
		t.Fatalf("ProvisionTenantSchema: %v", err)
	}
	if _, err := db.DB.Exec("INSERT INTO " + schema + `.documents (id, doctype, data, status, created_by) VALUES ('PRN-1', 'Printer', '{"code":"PRN-1","name":"Label printer","status":"Active"}', 'Active', 'system')`); err != nil {
		t.Fatal(err)
	}
	for _, p := range []struct{ sku, key string }{{"R-1", "key-1"}, {"R-2", "key-2"}, {"R-3", ""}} {
		if _, err := PrintStickers(tenantID, []string{p.sku}, "PRN-1", "asha", "", 1, StickerPrintOptions{RequestKey: p.key}); err != nil {
			t.Fatal(err)
		}
	}
	mark := func(user, key string, failed bool, detail string) {
		t.Helper()
		if err := MarkStickerPrint(tenantID, user, key, failed, detail, ""); err != nil {
			t.Fatal(err)
		}
	}
	check := func(when, want string) {
		t.Helper()
		rows, err := GetPrintHistory(tenantID)
		if err != nil || len(rows) != 3 {
			t.Fatalf("%s: %d rows, %v", when, len(rows), err)
		}
		got := map[string]string{}
		for _, r := range rows {
			got[r.SKU] = r.Outcome + "/" + r.ErrorDetail
		}
		if s := got["R-1"] + " " + got["R-2"] + " " + got["R-3"]; s != want {
			t.Errorf("%s: %q, want %q", when, s, want)
		}
	}
	check("as printed", "/ / /")
	mark("asha", "key-1", true, " LD0801: off ")
	check("refused", "Failed/LD0801: off / /")
	mark("bala", "key-2", true, "not bala's print")
	mark("asha", "", true, "no key")
	check("another user's, and one with no key", "Failed/LD0801: off / /")
	stickers, err := stickerRows(tenantID, schema, map[string]string{})
	if err != nil || len(stickers) != 3 {
		t.Fatalf("label print report: %d rows, %v", len(stickers), err)
	}
	for _, r := range stickers {
		if said := r.hs("reason"); (r.hs("sku") == "R-1") != (said == "Not printed: LD0801: off") {
			t.Errorf("report row %s says %q", r.hs("sku"), said)
		}
	}
	mark("asha", "key-1", true, strings.Repeat("é", 600))
	rows, _ := GetPrintHistory(tenantID)
	for _, r := range rows {
		if r.SKU == "R-1" && len([]rune(r.ErrorDetail)) != 500 {
			t.Errorf("a long reason kept %d characters, want 500", len([]rune(r.ErrorDetail)))
		}
	}
	mark("asha", "key-1", false, "left over")
	check("a later try went out", "/ / /")
}
