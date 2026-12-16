package engines

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"wholeops_erp/db"
)

// 556.4: 36 pieces are in a store and one is sold online. Every way out of
// stock keeps that one for the order and names the 35 that are free, or, where
// the business says "Take it", takes it and the order finds another store.

type rsWorld struct {
	t              *testing.T
	tenant, schema string
	insert         func(id, doctype, status string, data map[string]interface{})
}

func rsSetup(t *testing.T) rsWorld {
	tenant, schema, insert := stage135Tenant(t)
	for _, loc := range []string{"RS-A", "RS-B"} {
		insert(loc, "Location", "Active", map[string]interface{}{"code": loc, "name": loc, "type": "Store", "sellable": "Yes", "state": "Karnataka"})
	}
	return rsWorld{t, tenant, schema, insert}
}

func (w rsWorld) item(sku string, atA, atB int) {
	w.t.Helper()
	w.insert(sku, "Item", "Active", map[string]interface{}{"code": sku, "name": sku, "sale_price": 500.0, "hsn_code": "6109", "tax_treatment": "Taxable", "gst_rate": 5.0, "standard_cost": 100.0})
	for loc, n := range map[string]int{"RS-A": atA, "RS-B": atB} {
		if n > 0 {
			if _, err := PostInventoryLedger(w.tenant, loc, []interface{}{map[string]interface{}{"sku": sku, "qty": float64(n)}}, false); err != nil {
				w.t.Fatal(err)
			}
		}
	}
}

// order is one piece sold online and reserved at RS-A.
func (w rsWorld) order(id, sku string) {
	w.t.Helper()
	w.insert(id, "SalesOrder", "Reserved", map[string]interface{}{"code": id, "order_status": "Reserved", "total_amount": 500, "customer_name": "Asha", "payment_status": "Confirmed",
		"shipping_address": "12 Test Road, Bengaluru 560001", "shipping_state": "Karnataka"})
	w.insert(id+"-L1", "SalesOrderLine", "Reserved", map[string]interface{}{"code": id + "-L1", "order_id": id, "sku": sku, "qty": 1, "unit_price": 500, "location_code": "RS-A", "line_status": "Reserved"})
	if _, err := CreateReservation(w.tenant, sku, "RS-A", 1, "Online", 0, ReservationAttribution{OrderID: id, LineID: id + "-L1"}); err != nil {
		w.t.Fatal(err)
	}
}

func (w rsWorld) set(key, value string) {
	w.t.Helper()
	if err := SetSetting(w.tenant, key, value, "system"); err != nil {
		w.t.Fatal(err)
	}
}

// where is the store an order's line is promised at, with the order's status.
func (w rsWorld) where(id string) (store, status, hold string) {
	w.t.Helper()
	if err := db.DB.QueryRow(`SELECT COALESCE(l.data->>'location_code', ''), o.data->>'order_status', COALESCE(o.data->>'hold_reason', '')
		FROM `+w.schema+`.documents l JOIN `+w.schema+`.documents o ON o.id = l.data->>'order_id' WHERE l.id = $1`, id+"-L1").Scan(&store, &status, &hold); err != nil {
		w.t.Fatal(err)
	}
	return
}

func TestReservedStockOnEveryWayOut(t *testing.T) {
	w := rsSetup(t)
	n := 0
	ways := []struct {
		name, setting string
		take          func(sku string, qty int) error
	}{
		{"till", SettingReservedSales, func(sku string, qty int) error {
			n++
			cart := fmt.Sprintf("CART-RS-%d", n)
			q, err := ResolvePOSQuote(w.tenant, QuoteRequest{Location: "RS-A", CustomerID: "CUST-RS", Lines: []QuoteLineRequest{{Sku: sku, Qty: qty}}})
			if err != nil {
				return err
			}
			w.insert(cart, "POSCart", "Processing", map[string]interface{}{"location": "RS-A", "payment_mode": "Cash", "customer_id": "CUST-RS", "items": POSCartItemsFromQuote(q), "gst_breakdown": q.GSTBreakdown})
			_, _, err = FinalizePOSCheckout(w.tenant, cart, "")
			return err
		}},
		{"stock move", SettingReservedMoves, func(sku string, qty int) error {
			_, err := MoveStock(w.tenant, StockMoveRequest{Store: "RS-A", SKU: sku, Qty: qty, From: "MAIN", To: "DAMAGE"}, "admin", "admin")
			return err
		}},
		{"transfer", SettingReservedMoves, func(sku string, qty int) error {
			n++
			id := fmt.Sprintf("TO-RS-%d", n)
			items, _ := json.Marshal([]map[string]interface{}{{"sku": sku, "qty": qty}})
			w.insert(id, "TransferOrder", "Approved", map[string]interface{}{"id": id, "transfer_number": id, "from_warehouse": "RS-A", "to_warehouse": "RS-B", "status": "Approved", "items": string(items)})
			return DispatchTransferOrder(w.tenant, id, "admin")
		}},
		{"challan", SettingReservedMoves, func(sku string, qty int) error {
			n++
			id := fmt.Sprintf("DC-RS-%d", n)
			w.insert(id, DeliveryChallanDoctype, "Approved", map[string]interface{}{"code": id, "location": "RS-A", "returnable": false, "items": []map[string]interface{}{{"sku": sku, "qty": qty, "unit_cost": 100.0}}})
			return DispatchDeliveryChallan(w.tenant, id, "admin", ChallanDispatch{TransportMode: "Road", VehicleNo: "KA01AB1234"})
		}},
		{"challan to come back", SettingReservedMoves, func(sku string, qty int) error {
			n++
			id := fmt.Sprintf("DC-RS-%d", n)
			w.insert(id, DeliveryChallanDoctype, "Approved", map[string]interface{}{"code": id, "location": "RS-A", "returnable": true, "items": []map[string]interface{}{{"sku": sku, "qty": qty, "unit_cost": 100.0}}})
			return DispatchDeliveryChallan(w.tenant, id, "admin", ChallanDispatch{TransportMode: "Road", VehicleNo: "KA01AB1234"})
		}},
		{"material issue", SettingReservedMoves, func(sku string, qty int) error {
			n++
			id := fmt.Sprintf("MI-RS-%d", n)
			w.insert(id, MaterialIssueDoctype, "Approved", map[string]interface{}{"code": id, "location": "RS-A", "items": []map[string]interface{}{{"sku": sku, "qty": qty}}})
			return IssueMaterial(w.tenant, id, "admin")
		}},
	}
	for i, way := range ways {
		for _, setting := range []string{reservedKeep, reservedTake} {
			t.Run(way.name+" "+setting, func(t *testing.T) {
				w := w
				w.t = t
				sku, order := fmt.Sprintf("RING-%d-%s", i, setting), fmt.Sprintf("SO-RS-%d-%s", i, setting)
				w.set(way.setting, setting)
				w.item(sku, 36, 5)
				w.order(order, sku)
				err := way.take(sku, 36)
				if setting == reservedKeep {
					if err == nil {
						t.Fatal("all 36 left the store although an order has one")
					}
					if !strings.Contains(err.Error(), "35") || !strings.Contains(err.Error(), "for orders") {
						t.Fatalf("the refusal does not say 35 are free and one is kept for orders: %v", err)
					}
					if err := way.take(sku, 35); err != nil {
						t.Fatalf("the 35 free pieces must leave: %v", err)
					}
					runClaimedJobs(w.schema)
					if store, status, _ := w.where(order); store != "RS-A" || status != "Reserved" {
						t.Fatalf("the order lost its piece: %s at %s", status, store)
					}
					return
				}
				if err != nil {
					t.Fatalf("with Take it all 36 must leave: %v", err)
				}
				runClaimedJobs(w.schema)
				if store, status, _ := w.where(order); store != "RS-B" || status != "Reserved" {
					t.Fatalf("the order is %s at %q, want it Reserved at the other store", status, store)
				}
				if _, _, reserved := stage135Stock(t, w.schema, sku, "RS-A"); reserved != 0 {
					t.Fatalf("RS-A still holds %d for the order", reserved)
				}
				if _, _, reserved := stage135Stock(t, w.schema, sku, "RS-B"); reserved != 1 {
					t.Fatalf("RS-B holds %d for the order, want 1", reserved)
				}
			})
		}
	}
}

// A till holds the pieces of a card payment while it waits for the bank. It may
// hold what orders have only when the business lets the till sell it, and never
// the same piece twice; an order's own hold never takes another order's.
func TestTillHoldAndReservedStock(t *testing.T) {
	w := rsSetup(t)
	w.item("RS-HOLD", 36, 0)
	w.order("SO-RS-HOLD", "RS-HOLD")
	hold := func(qty int, kind string) error {
		id, err := CreateReservation(w.tenant, "RS-HOLD", "RS-A", qty, kind, 60)
		if err == nil && kind != posAuthorizationReservation {
			t.Errorf("%s held %d as %s", kind, qty, id)
		}
		return err
	}
	for _, setting := range []string{reservedKeep, reservedTake} {
		w.set(SettingReservedSales, setting)
		if err := hold(36, "Online"); err == nil || !strings.Contains(err.Error(), "ATS: 35") {
			t.Errorf("%s: an order held a piece another order has: %v", setting, err)
		}
		more, err := TillMayTake(w.tenant, []string{"RS-HOLD"}, "RS-A")
		if err != nil || more["RS-HOLD"] != map[string]int{reservedKeep: 0, reservedTake: 1}[setting] {
			t.Errorf("%s: the till may take %v, %v", setting, more, err)
		}
	}
	w.set(SettingReservedSales, reservedKeep)
	if err := hold(36, posAuthorizationReservation); err == nil {
		t.Error("the till held the ordered piece with Keep for orders on")
	}
	w.set(SettingReservedSales, reservedTake)
	if err := hold(36, posAuthorizationReservation); err != nil {
		t.Errorf("with Take it the till holds all 36: %v", err)
	}
	if err := hold(1, posAuthorizationReservation); err == nil {
		t.Error("a second till held a piece the first already has")
	}
}

// A hold, damage or a sale made offline is a fact, so it is never refused; the
// newest order gives way, an order with a store moves as a reject does, and
// with no other store it waits for stock and can come back to the same store.
func TestBrokenPromiseFindsAnotherStore(t *testing.T) {
	w := rsSetup(t)
	w.insert("RECALL", "HoldCode", "Active", map[string]interface{}{"code": "RECALL", "name": "Recall", "status": "Active"})

	// Two orders, three pieces; two go on hold. Only the newer order moves.
	w.item("BAND", 3, 4)
	w.order("SO-OLD", "BAND")
	w.order("SO-NEW", "BAND")
	if _, err := db.DB.Exec(`UPDATE ` + w.schema + `.inventory_reservation SET created_at = created_at - interval '1 hour' WHERE order_id = 'SO-OLD'`); err != nil {
		t.Fatal(err)
	}
	if _, err := PlaceHold(w.tenant, "RECALL", "BAND", "RS-A", "", 2, "recall", "admin"); err != nil {
		t.Fatal(err)
	}
	runClaimedJobs(w.schema)
	if store, _, _ := w.where("SO-OLD"); store != "RS-A" {
		t.Fatalf("the older order moved to %s", store)
	}
	if store, status, _ := w.where("SO-NEW"); store != "RS-B" || status != "Reserved" {
		t.Fatalf("the newer order is %s at %s, want Reserved at RS-B", status, store)
	}

	// An order already on a store's Pick list moves with its task.
	w.item("CHAIN", 1, 1)
	w.order("SO-PICK", "CHAIN")
	tasks, _, err := ReleaseOrderToFulfillment(w.tenant, "SO-PICK", "admin")
	if err != nil || len(tasks) != 1 {
		t.Fatalf("release: %v %v", tasks, err)
	}
	if _, err := PostInventoryLedger(w.tenant, "RS-A", []interface{}{map[string]interface{}{"sku": "CHAIN", "qty": -1.0}}, true); err != nil { // sold offline
		t.Fatal(err)
	}
	runClaimedJobs(w.schema)
	var status, reason string
	_ = db.DB.QueryRow(`SELECT status, data->>'reject_reason' FROM `+w.schema+`.documents WHERE id = $1`, tasks[0]).Scan(&status, &reason)
	if status != "Rejected" || reason != HopReasonStockTaken {
		t.Fatalf("the first store's task is %s (%s)", status, reason)
	}
	var open int
	_ = db.DB.QueryRow(`SELECT count(*) FROM ` + w.schema + `.documents WHERE doctype = 'FulfillmentTask' AND status NOT IN ('Rejected', 'Cancelled') AND data->>'order_id' = 'SO-PICK' AND data->>'location_code' = 'RS-B'`).Scan(&open)
	if open != 1 {
		t.Fatalf("%d open tasks at the other store, want 1", open)
	}

	// No other store has it: the order waits, and comes back to the same store.
	w.item("STUD", 1, 0)
	w.order("SO-WAIT", "STUD")
	if _, err := PostInventoryLedger(w.tenant, "RS-A", []interface{}{map[string]interface{}{"sku": "STUD", "qty": -1.0}}, true); err != nil {
		t.Fatal(err)
	}
	runClaimedJobs(w.schema)
	if _, status, hold := w.where("SO-WAIT"); status != "On Hold" || hold != HoldAllocationFailed {
		t.Fatalf("the order is %s (%s), want it waiting for stock", status, hold)
	}
	if _, err := PostInventoryLedger(w.tenant, "RS-A", []interface{}{map[string]interface{}{"sku": "STUD", "qty": 2.0}}, false); err != nil {
		t.Fatal(err)
	}
	if released, _, err := ReleaseBackorders(w.tenant, "system"); err != nil || released != 1 {
		t.Fatalf("released %d (%v), want the waiting order back on stock", released, err)
	}
	if store, status, _ := w.where("SO-WAIT"); store != "RS-A" || status != "Reserved" {
		t.Fatalf("the order is %s at %s, want Reserved at RS-A", status, store)
	}
}

// A move by many items takes what is free of each when asked to.
func TestStockMoveFreeOnly(t *testing.T) {
	w := rsSetup(t)
	w.item("M1", 36, 0)
	w.item("M2", 4, 0)
	w.order("SO-M1", "M1")
	lines := []StockMoveLine{{SKU: "M1", Qty: 36}, {SKU: "M2", Qty: 4}}
	if _, err := MoveStock(w.tenant, StockMoveRequest{Store: "RS-A", Lines: lines, From: "MAIN", To: "DAMAGE"}, "admin", "admin"); err == nil {
		t.Fatal("the move took a piece an order has")
	}
	if _, err := MoveStock(w.tenant, StockMoveRequest{Store: "RS-A", Lines: lines, From: "MAIN", To: "DAMAGE", FreeOnly: true}, "admin", "admin"); err != nil {
		t.Fatal(err)
	}
	if _, available, reserved := stage135Stock(t, w.schema, "M1", "RS-A"); available != 1 || reserved != 1 {
		t.Fatalf("M1 has %d left and %d reserved, want 1 and 1", available, reserved)
	}
	if _, available, _ := stage135Stock(t, w.schema, "M2", "RS-A"); available != 0 {
		t.Fatalf("M2 has %d left, want 0", available)
	}
	if _, err := MoveStock(w.tenant, StockMoveRequest{Store: "RS-A", SKU: "M1", Qty: 1, From: "MAIN", To: "DAMAGE", FreeOnly: true}, "admin", "admin"); err == nil {
		t.Fatal("a move with nothing free must say so")
	}
}

// A new way out of stock must decide about reserved stock: it marks its lines
// with keepForOrders, or is named here with the reason it does not.
func TestEveryStockOutDecidesAboutReservedStock(t *testing.T) {
	exempt := map[string]string{
		"backflush_rules.go":           "packaging an order already shipped in",
		"fulfillment.go":               "ships the order's own reservation",
		"grn_steps_post.go":            "goods coming in",
		"import_migration_history.go":  "history that already happened",
		"inventory.go":                 "the posting point itself",
		"inventory_documents.go":       "a count or adjustment states a fact",
		"item_treatment_correction.go": "writes off stock an item should not have",
		"job_work.go":                  "goods coming in",
		"pim_item_merge.go":            "the same stock under one item code",
		"scale.go":                     "the load test",
		"wms_receiving.go":             "goods coming in",
	}
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("no source files: %v", err)
	}
	call := regexp.MustCompile(`PostInventoryLedger(WithVoucherTx)?\(`)
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if !call.Match(src) || exempt[f] != "" {
			continue
		}
		if !strings.Contains(string(src), "keepForOrders(") {
			t.Errorf("%s takes stock out without keepForOrders(...): an order's reserved piece could leave unseen. Mark its lines, or add it to the exempt list here with the reason.", f)
		}
	}
}
