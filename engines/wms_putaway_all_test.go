package engines

import (
	"context"
	"strings"
	"testing"
)

// 562.4 and 562.5: every waiting item is shown with the bin it belongs in and
// one press puts them all there, its lot with it; what cannot be done stays in
// the list with the reason. A refill makes every suggested move, once.

func binsSetup(t *testing.T) wfWorld {
	w := wfSetup(t)
	w.insert("WH", "Location", "Active", map[string]interface{}{"code": "WH", "name": "Warehouse", "type": "Warehouse"})
	for _, b := range []string{"A1", "A2"} {
		w.insert("BIN-"+b, "Bin", "Active", map[string]interface{}{"bin_code": b, "location": "WH", "status": "Active", "capacity": 100.0})
	}
	return w
}

func (w wfWorld) stockItem(sku, tracking string, onHand int) {
	w.insert(sku, "Item", "Active", map[string]interface{}{"code": sku, "name": "Item " + sku, "tracking_mode": tracking})
	w.exec(`INSERT INTO $S.inventory_availability (sku, location_code, on_hand, available) VALUES ($1, 'WH', $2, $2)`, sku, onHand)
}

func (w wfWorld) binned(bin, sku string) int {
	return w.count(`SELECT COALESCE(SUM(qty), 0) FROM $S.bin_stock WHERE bin_code = $1 AND sku = $2`, bin, sku)
}

func TestPutAllAway(t *testing.T) {
	w := binsSetup(t)
	w.stockItem("CUP", "", 30)
	w.stockItem("PLATE", "", 10)
	w.stockItem("MILK", TrackingBatch, 12)
	w.stockItem("RING", TrackingSerial, 2)
	w.stockItem("CURD", TrackingBatch, 6)
	if err := PutawayToBin(w.tenant, "A2", "CUP", 5, "owner"); err != nil {
		t.Fatal(err)
	}
	w.insert("GRN-1", "GRN", "Approved", map[string]interface{}{"location": "WH", "received_items": `[{"sku":"MILK","accepted_qty":12,"batch_no":"LOT-7"},{"sku":"CURD","accepted_qty":3,"batch_no":"C1"},{"sku":"CURD","accepted_qty":3,"batch_no":"C2"}]`})
	if _, err := EnsureBatch(w.tenant, BatchInfo{Item: "MILK", BatchNo: "LOT-7"}, 12, "owner"); err != nil {
		t.Fatal(err)
	}
	plan := func() map[string]PutawayLine {
		t.Helper()
		work, err := InboundWork(w.tenant, "WH")
		if err != nil {
			t.Fatal(err)
		}
		lines, err := PlanPutaway(w.tenant, work.Putaway)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]PutawayLine{}
		for _, l := range lines {
			out[l.Sku] = l
		}
		return out
	}
	p := plan()
	if l := p["CUP"]; len(l.Parts) != 1 || l.Parts[0] != (PutawayPart{"A2", 25}) || l.Why != "This item is already there" {
		t.Errorf("an item with a bin of its own: %+v", l)
	}
	if l := p["PLATE"]; len(l.Parts) != 0 || l.Why == "" {
		t.Errorf("an item with no bin and a choice to make: %+v", l)
	}
	if l := p["MILK"]; l.GRN != "GRN-1" || l.BatchNo != "LOT-7" {
		t.Errorf("the goods receipt and its lot were not found: %+v", l)
	}
	if l := p["RING"]; !strings.Contains(l.Why, "Serial") {
		t.Errorf("serial numbers: %+v", l)
	}
	if l := p["CURD"]; !strings.Contains(l.Why, "More than one lot") {
		t.Errorf("two lots: %+v", l)
	}

	// One bin left: everything that can go, goes there.
	w.exec(`UPDATE $S.documents SET status = 'Inactive' WHERE id = 'BIN-A1'`)
	var lines []PutawayLine
	for _, l := range plan() {
		lines = append(lines, l)
	}
	out, err := PutAllAway(context.Background(), w.tenant, lines, "", "owner")
	if err != nil || out.Done != 3 || len(out.Skipped) != 2 {
		t.Fatalf("put all away: %+v %v", out, err)
	}
	if w.binned("A2", "CUP") != 30 {
		t.Errorf("cups in A2: %d, want 30", w.binned("A2", "CUP"))
	}
	w.wantCount("its lot", 12, `SELECT COALESCE(SUM(qty), 0) FROM $S.bin_stock_batch WHERE bin_code = 'A2' AND sku = 'MILK' AND batch_no = 'LOT-7'`)
	// The same list pressed again finds nothing waiting and puts nothing in twice.
	again, err := PutAllAway(context.Background(), w.tenant, lines, "", "owner")
	if err != nil || again.Done != 0 || w.binned("A2", "CUP") != 30 || w.binned("A2", "MILK") != 12 {
		t.Errorf("pressed twice: %+v %v, cups %d, milk %d", again, err, w.binned("A2", "CUP"), w.binned("A2", "MILK"))
	}
}

func TestRefillAllBins(t *testing.T) {
	w := binsSetup(t)
	w.stockItem("CUP", "", 40)
	w.stockItem("PLATE", "", 3)
	for _, p := range []struct {
		bin, sku string
		qty      int
	}{{"A2", "CUP", 38}, {"A1", "CUP", 2}, {"A1", "PLATE", 3}} {
		if err := PutawayToBin(w.tenant, p.bin, p.sku, p.qty, "owner"); err != nil {
			t.Fatal(err)
		}
	}
	// One rule holds the bin's code, one its record id as the rule form saves
	// it, and one is for a bin of another store.
	for sku, bin := range map[string]string{"CUP": "BIN-A1", "PLATE": "A1"} {
		w.insert("BR-"+sku, "BinReplenishmentRule", "Active", map[string]interface{}{"bin_code": bin, "sku": sku, "min_qty": 5.0, "max_qty": 20.0})
	}
	w.insert("BIN-OTHER", "Bin", "Active", map[string]interface{}{"bin_code": "Z1", "location": "ELSEWHERE", "status": "Active", "capacity": 100.0})
	w.insert("BR-OTHER", "BinReplenishmentRule", "Active", map[string]interface{}{"bin_code": "BIN-OTHER", "sku": "CUP", "min_qty": 5.0, "max_qty": 20.0})
	out, err := RefillAllBins(context.Background(), w.tenant, "WH", "owner")
	if err != nil || out.Done != 1 || len(out.Skipped) != 1 || out.Skipped[0].Why != "No reserve stock" {
		t.Fatalf("refill: %+v %v", out, err)
	}
	if w.binned("A1", "CUP") != 20 || w.binned("A2", "CUP") != 20 {
		t.Errorf("cups: A1 %d, A2 %d, want 20 and 20", w.binned("A1", "CUP"), w.binned("A2", "CUP"))
	}
	if out, err := RefillAllBins(context.Background(), w.tenant, "WH", "owner"); err != nil || out.Done != 0 {
		t.Errorf("pressed twice: %+v %v", out, err)
	}
}
