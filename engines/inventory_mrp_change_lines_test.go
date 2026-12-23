package engines

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"wholeops_erp/db"
)

// Ask 639: the lines of a new MRP change come from a file (by Design,
// Combination ID or Barcode) or from any stock document, and an applied
// change prints its stickers for the stock on hand, store by store, each
// store's run opened by a label with its name and a blank one.

const (
	t639Family  = "TEST639-FAM"
	t639A       = "TEST639-A"
	t639B       = "TEST639-B"
	t639C       = "TEST639-C"
	t639StoreZ  = "TEST639-L1" // "Zeta Store": 1 of A
	t639StoreA  = "TEST639-L2" // "Alpha Store": 5 of A, 2 of B
	t639GRN     = "TEST639-GRN"
	t639Printer = "TEST639-PRINTER"
)

func t639Fixture(t *testing.T) string {
	t.Helper()
	spInitDB()
	schema, err := db.GetTenantSchema("default")
	if err != nil {
		t.Fatalf("schema: %v", err)
	}
	cleanup := func() {
		for _, stmt := range []string{
			`DELETE FROM ` + schema + `.async_jobs WHERE job_type = 'inventory_mrp_change_apply' AND payload->>'mrp_change_id' IN (SELECT id FROM ` + schema + `.documents WHERE doctype = 'MRPChange' AND data->>'items' LIKE '%TEST639-%')`,
			`DELETE FROM ` + schema + `.sticker_print_log WHERE source_doc_id IN (SELECT id FROM ` + schema + `.documents WHERE doctype = 'MRPChange' AND data->>'items' LIKE '%TEST639-%')`,
			`DELETE FROM ` + schema + `.documents WHERE doctype = 'MRPChange' AND data->>'items' LIKE '%TEST639-%'`,
			`DELETE FROM ` + schema + `.inventory_availability WHERE sku LIKE 'TEST639-%'`,
			`DELETE FROM ` + schema + `.documents WHERE id LIKE 'TEST639-%'`,
		} {
			if _, err := db.DB.Exec(stmt); err != nil {
				t.Fatalf("cleanup: %v", err)
			}
		}
	}
	cleanup()
	t.Cleanup(cleanup)
	put := func(id, doctype string, data map[string]interface{}) {
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec(`INSERT INTO `+schema+`.documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, 'Active', 'system')`, id, doctype, string(raw)); err != nil {
			t.Fatalf("%s %s: %v", doctype, id, err)
		}
	}
	put(t639Family, "ProductFamily", map[string]interface{}{"code": t639Family, "design_number": "D639", "name": "Test design 639"})
	put(t639A, "Item", map[string]interface{}{"code": t639A, "name": "Ring A", "mrp": 100, "sale_price": 90, "family": t639Family, "barcode": "8900639000011"})
	put(t639B, "Item", map[string]interface{}{"code": t639B, "name": "Ring B", "mrp": 200, "sale_price": 180, "family": t639Family, "barcode": "8900639000028"})
	put(t639C, "Item", map[string]interface{}{"code": t639C, "name": "Chain C", "mrp": 300, "sale_price": 300})
	put(t639StoreZ, "Location", map[string]interface{}{"code": t639StoreZ, "name": "Zeta Store"})
	put(t639StoreA, "Location", map[string]interface{}{"code": t639StoreA, "name": "Alpha Store"})
	put(t639Printer, "Printer", map[string]interface{}{"code": t639Printer, "name": "Test Printer 639", "status": "Active", "printer_language": "ZPL"})
	received, _ := json.Marshal([]map[string]interface{}{{"sku": t639A, "qty": 2, "accepted_qty": 2}, {"sku": t639C, "qty": 1, "accepted_qty": 1}})
	put(t639GRN, "GRN", map[string]interface{}{"code": "GRN-T639", "location": t639StoreA, "received_items": string(received)})
	for _, s := range []struct {
		sku, loc string
		n        int
	}{{t639A, t639StoreZ, 1}, {t639A, t639StoreA, 5}, {t639B, t639StoreA, 2}} {
		if _, err := db.DB.Exec(`INSERT INTO `+schema+`.inventory_availability (sku, location_code, on_hand, available) VALUES ($1, $2, $3, $3)`, s.sku, s.loc, s.n); err != nil {
			t.Fatalf("stock: %v", err)
		}
	}
	return schema
}

func t639Lines(r *MRPChangeLinesResult) string {
	parts := []string{}
	for _, l := range r.Lines {
		parts = append(parts, fmt.Sprintf("%s:%g:%d", l.SKU, l.NewMRP, l.OnHand))
	}
	return strings.Join(parts, " ")
}

// TestDraftMRPChangeLines (639.1, 639.2): a design brings every combination
// of it, a combination or barcode brings its item, each item comes once with
// the last row's MRP, a code that matches nothing is named, and a document
// brings its items with no new MRP.
func TestDraftMRPChangeLines(t *testing.T) {
	t639Fixture(t)
	cases := []struct {
		name, by    string
		rows        []MRPChangeUploadRow
		want        string
		wantMissing string
	}{
		{"design", "design", []MRPChangeUploadRow{{Code: "d639", NewMRP: 150}, {Code: "NO-SUCH-DESIGN", NewMRP: 1}},
			t639A + ":150:6 " + t639B + ":150:2", "NO-SUCH-DESIGN"},
		{"combination", "combination", []MRPChangeUploadRow{{Code: t639C, NewMRP: 350}, {Code: t639A}, {Code: " " + t639A + " ", NewMRP: 120}, {Code: "", NewMRP: 5}, {Code: "TEST639-NONE", NewMRP: 9}},
			t639C + ":350:0 " + t639A + ":120:6", "TEST639-NONE"},
		{"barcode", "Barcode", []MRPChangeUploadRow{{Code: "8900639000028", NewMRP: 250}},
			t639B + ":250:2", ""},
	}
	for _, c := range cases {
		got, err := DraftMRPChangeLines("default", MRPChangeLinesInput{By: c.by, Rows: c.rows})
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if s := t639Lines(got); s != c.want {
			t.Errorf("%s lines = %q, want %q", c.name, s, c.want)
		}
		if s := strings.Join(got.Missing, ","); s != c.wantMissing {
			t.Errorf("%s missing = %q, want %q", c.name, s, c.wantMissing)
		}
	}
	got, err := DraftMRPChangeLines("default", MRPChangeLinesInput{By: "combination", Rows: []MRPChangeUploadRow{{Code: t639A}}})
	if err != nil || len(got.Lines) != 1 || got.Lines[0].MRP != 100 || got.Lines[0].SalePrice != 90 || got.Lines[0].Name != "Ring A" {
		t.Errorf("a line shows the item's current prices: %+v %v", got, err)
	}

	// From a document, by its printed number or its id.
	for _, id := range []string{"GRN-T639", t639GRN} {
		got, err := DraftMRPChangeLines("default", MRPChangeLinesInput{SourceDoctype: "GRN", SourceID: id})
		if err != nil {
			t.Fatalf("from GRN %s: %v", id, err)
		}
		if s := t639Lines(got); s != t639A+":0:6 "+t639C+":0:0" {
			t.Errorf("from GRN %s = %q", id, s)
		}
	}

	var ve *ValidationError
	for name, in := range map[string]MRPChangeLinesInput{
		"no By":         {By: "colour", Rows: []MRPChangeUploadRow{{Code: t639A}}},
		"no rows":       {By: "barcode", Rows: []MRPChangeUploadRow{{Code: "  "}}},
		"an MRP change": {SourceDoctype: MRPChangeDoctype, SourceID: "MRP-1"},
		"no number":     {SourceDoctype: "GRN"},
		"no document":   {SourceDoctype: "GRN", SourceID: "GRN-NOT-THERE-639"},
	} {
		if _, err := DraftMRPChangeLines("default", in); !errors.As(err, &ve) {
			t.Errorf("%s: err = %v, want a ValidationError", name, err)
		}
	}
}

// TestMRPChangeStickersPrintStoreByStore (639.3): an applied change prints a
// sticker for each piece on hand at its new MRP, store after store by name,
// with the store's name and a blank label before each store when asked; one
// store can be picked, and a change not yet applied prints nothing.
func TestMRPChangeStickersPrintStoreByStore(t *testing.T) {
	schema := t639Fixture(t)
	id, status, err := CreateMRPChange("default", MRPChangeInput{Reason: "test 639", Lines: []MRPChangeLine{{SKU: t639A, NewMRP: 130}, {SKU: t639B, NewMRP: 230}}}, "tester")
	if err != nil || status != "Applied" {
		t.Fatalf("change: %s %v", status, err)
	}
	show := func(labels []StickerLabel) string {
		parts := []string{}
		for _, l := range labels {
			switch l.Kind {
			case "store":
				parts = append(parts, "["+l.Name+"]")
			case "blank":
				parts = append(parts, "[]")
			default:
				parts = append(parts, fmt.Sprintf("%s@%s x%d", l.SKU, l.Store, l.Qty))
			}
		}
		return strings.Join(parts, " ")
	}

	var number string
	if err := db.DB.QueryRow(`SELECT COALESCE(data->>'code', '') FROM `+schema+`.documents WHERE id = $1`, id).Scan(&number); err != nil || number == "" || number == id {
		t.Fatalf("the change's number = %q (%v)", number, err)
	}
	docs, err := SearchStickerSourceDocs("default", MRPChangeDoctype, number, 10, SessionScope{Role: "Super Admin"})
	if err != nil || len(docs) != 1 || docs[0].ID != id || docs[0].Number != number {
		t.Errorf("sticker document search = %+v %v, want the change listed by its number %s", docs, err, number)
	}

	lines, err := ResolveDocumentStickerLines("default", MRPChangeDoctype, id)
	if err != nil || len(lines) != 3 || lines[0].StoreName != "Alpha Store" || lines[2].Store != t639StoreZ {
		t.Fatalf("stock lines = %+v %v, want A and B at Alpha Store, then A at Zeta Store", lines, err)
	}

	labels, err := PrintStickersForDocument("default", MRPChangeDoctype, id, t639Printer, "tester", "", nil, StickerPrintOptions{StoreSeparators: true})
	if err != nil {
		t.Fatalf("print: %v", err)
	}
	want := "[Alpha Store] [] " + t639A + "@" + t639StoreA + " x5 " + t639B + "@" + t639StoreA + " x2 [Zeta Store] [] " + t639A + "@" + t639StoreZ + " x1"
	if got := show(labels); got != want {
		t.Errorf("labels = %s\nwant     %s", got, want)
	}
	for _, l := range labels {
		if l.Kind == "" && l.SKU == t639A && !strings.HasPrefix(l.Fields["mrp"], "130") {
			t.Errorf("%s sticker MRP = %q, want the new 130", l.SKU, l.Fields["mrp"])
		}
		if l.Kind != "" && (l.LabelWidthMM != labels[2].LabelWidthMM || l.TemplateID != labels[2].TemplateID) {
			t.Errorf("a separator takes the size of the sticker after it: %+v", l)
		}
	}

	plain, err := PrintStickersForDocument("default", MRPChangeDoctype, id, t639Printer, "tester", "", nil)
	if err != nil || show(plain) != t639A+"@"+t639StoreA+" x5 "+t639B+"@"+t639StoreA+" x2 "+t639A+"@"+t639StoreZ+" x1" {
		t.Errorf("without separators = %s %v", show(plain), err)
	}
	one, err := PrintStickersForDocument("default", MRPChangeDoctype, id, t639Printer, "tester", "", []StickerLineSelection{{SKU: t639A, Store: t639StoreZ}}, StickerPrintOptions{StoreSeparators: true})
	if err != nil || show(one) != "[Zeta Store] [] "+t639A+"@"+t639StoreZ+" x1" {
		t.Errorf("one store = %s %v", show(one), err)
	}

	later, status, err := CreateMRPChange("default", MRPChangeInput{Reason: "test 639 later", EffectiveDate: time.Now().AddDate(0, 0, 7).Format("2006-01-02"), Lines: []MRPChangeLine{{SKU: t639C, NewMRP: 333}}}, "tester")
	if err != nil || status != "Scheduled" {
		t.Fatalf("scheduled change: %s %v", status, err)
	}
	if _, err := PrintStickersForDocument("default", MRPChangeDoctype, later, t639Printer, "tester", "", nil); err == nil || !strings.Contains(err.Error(), "once it applies") {
		t.Errorf("a scheduled change printed: %v", err)
	}
}
