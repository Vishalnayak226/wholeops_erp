package engines

import (
	"context"
	"testing"
)

// 562.6: a count on one sheet - its items in one press, its quantities in
// another, one reason for every difference, and the approved ones posted
// together, once.

func TestCountSheet(t *testing.T) {
	w := binsSetup(t)
	w.exec(`INSERT INTO $S.approval_rules (doctype, min_amount, max_amount, required_role) VALUES ('CycleCountLine', 0, NULL, 'Store Manager') ON CONFLICT (doctype, min_amount) DO NOTHING`)
	w.insert("CC-LOST", "ReasonCode", "Active", map[string]interface{}{"code": "CC-LOST", "category": "Cycle Count Variance"})
	for sku, n := range map[string]int{"CUP": 10, "PLATE": 4, "BOWL": 7} {
		w.stockItem(sku, "", n)
	}
	if _, _, err := StartCountSheet(w.tenant, "", "WH", []string{"CUP", "NOBODY"}, "owner"); err == nil {
		t.Error("an item that does not exist went on the sheet")
	}
	session, added, err := StartCountSheet(w.tenant, "", "WH", []string{"CUP", "PLATE", "CUP"}, "owner")
	if err != nil || added != 2 || session == "" {
		t.Fatalf("start: %q %d %v", session, added, err)
	}
	if again, added, err := StartCountSheet(w.tenant, session, "WH", []string{"CUP", "BOWL"}, "owner"); err != nil || again != session || added != 1 {
		t.Errorf("one more item: %q %d %v", again, added, err)
	}
	lines, err := CycleCountSessionLines(w.tenant, session)
	if err != nil || len(lines) != 3 {
		t.Fatalf("lines: %+v %v", lines, err)
	}
	id := map[string]string{}
	for _, l := range lines {
		id[l.Sku] = l.ID
		if l.CountedQty != nil || l.SystemQty != nil {
			t.Errorf("the counter is shown a quantity before counting: %+v", l)
		}
	}
	if _, err := SaveCountSheet(w.tenant, session, []CountedLine{{id["CUP"], -1}}, "", "owner", "Store Manager"); err == nil {
		t.Error("a quantity below zero was taken")
	}
	res, err := SaveCountSheet(w.tenant, session, []CountedLine{{id["CUP"], 8}, {id["PLATE"], 4}}, "CC-LOST", "owner", "Store Manager")
	if err != nil || res.Posted != 1 || res.PendingApproval != 1 || res.AwaitingCount != 1 {
		t.Fatalf("compare: %+v %v", res, err)
	}
	w.wantCount("the reason on the difference only", 1, `SELECT count(*) FROM $S.documents WHERE doctype = 'CycleCountLine' AND data->>'variance_reason_code' = 'CC-LOST'`)
	// A line already compared keeps its count.
	if _, err := SaveCountSheet(w.tenant, session, []CountedLine{{id["CUP"], 99}}, "", "owner", "Store Manager"); err != nil {
		t.Fatal(err)
	}
	w.wantCount("the compared count changed", 0, `SELECT count(*) FROM $S.documents WHERE doctype = 'CycleCountLine' AND data->>'counted_qty' = '99'`)

	ctx := context.Background()
	if out, err := PostApprovedCounts(ctx, w.tenant, session, "owner"); err != nil || out.Done != 0 {
		t.Errorf("posted before it was approved: %+v %v", out, err)
	}
	w.exec(`UPDATE $S.documents SET status = 'Approved', data = data || '{"status":"Approved"}' WHERE id = $1`, id["CUP"])
	for i, want := range []int{1, 0} {
		if out, err := PostApprovedCounts(ctx, w.tenant, session, "owner"); err != nil || out.Done != want {
			t.Errorf("post, press %d: %+v %v", i+1, out, err)
		}
	}
	w.wantCount("cups on hand", 8, `SELECT on_hand FROM $S.inventory_availability WHERE sku = 'CUP' AND location_code = 'WH'`)
}
