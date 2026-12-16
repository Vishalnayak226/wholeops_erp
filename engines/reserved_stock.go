// engines: stock promised to an order - who may take it, and what happens to
// the order when it is taken.

package engines

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"wholeops_erp/db"

	"github.com/lib/pq"
)

// 36 pieces are in a store and one is sold online: 35 are free. Two settings
// say what the other ways out of stock may do with the 36th:
//
//	Till and reserved stock   a till sale, an invoice that issues stock
//	Moves and reserved stock  a stock move, a transfer, a challan, an issue,
//	                          a return to the vendor, production
//
// "Keep for orders" refuses them and names the free quantity. "Take it" lets
// them have it, and the order finds another store. A count, a hold, damage and
// a sale made offline report what already happened, so they are never refused;
// they too leave the order to find another store.
//
// keepForOrders marks the lines of a posting, and the floor in
// PostInventoryLedgerWithVoucherTx obeys the mark. askPromiseCheckTx asks for
// the order side, in the same transaction, only where the promise is broken.

const (
	// SettingReservedSales is the till's side, SettingReservedMoves every
	// other way out of stock.
	SettingReservedSales = "inventory.reserved_stock_sales"
	SettingReservedMoves = "inventory.reserved_stock_moves"

	reservedKeep = "keep"
	reservedTake = "take"

	promiseCheckJob = "oms_check_promises"

	// HopReasonStockTaken is why a store lost an order it had stock for.
	HopReasonStockTaken = "stock_taken"
)

func init() {
	options := []SettingOption{{Value: reservedKeep, Label: "Keep for orders"}, {Value: reservedTake, Label: "Take it"}}
	RegisterSetting(SettingDefinition{Key: SettingReservedSales, Module: "Inventory", Label: "Till and reserved stock",
		Type: SettingTypeSelect, Default: reservedKeep, Options: options,
		Description: "A till sale or an invoice that needs stock an order has reserved at that store. Keep for orders refuses it. Take it sells the piece, and the order moves to another store or waits for stock."})
	RegisterSetting(SettingDefinition{Key: SettingReservedMoves, Module: "Inventory", Label: "Moves and reserved stock",
		Type: SettingTypeSelect, Default: reservedKeep, Options: options,
		Description: "A stock move, transfer, challan, issue, vendor return or production that needs stock an order has reserved at that store. Keep for orders offers the free quantity. Take it takes the piece, and the order moves to another store or waits for stock."})
	RegisterJobHandler(promiseCheckJob, runPromiseCheckJob)
}

// keepsReserved is whether a way out of stock leaves reserved stock alone.
func keepsReserved(schema, setting string) bool {
	return GetSettingStringForSchema(schema, setting) != reservedTake
}

// keepForOrders marks a posting's lines so its floor leaves the units orders
// have reserved alone, when the setting says so. Lines coming in are not
// affected by the mark.
func keepForOrders(schema, setting string, items []interface{}) {
	if !keepsReserved(schema, setting) {
		return
	}
	for _, it := range items {
		if m, ok := it.(map[string]interface{}); ok {
			m["respect_reserved"] = true
		}
	}
}

// keptForOrdersNote is the end of a "not enough stock" sentence when orders
// hold the rest: "" when they do not.
func keptForOrdersNote(reserved int) string {
	if reserved <= 0 {
		return ""
	}
	return fmt.Sprintf(" (%d kept for orders)", reserved)
}

// TillMayTake is how many units of each item the till may sell at a store
// although orders have reserved them: none, unless the business lets the till
// take them. The till adds it to what is free.
func TillMayTake(tenantID string, skus []string, store string) (map[string]int, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	return tillMayTakeIn(db.DB, schema, skus, store)
}

func tillMayTakeIn(q healQuerier, schema string, skus []string, store string) (map[string]int, error) {
	out := map[string]int{}
	if len(skus) == 0 || store == "" || keepsReserved(schema, SettingReservedSales) {
		return out, nil
	}
	rows, err := q.Query(fmt.Sprintf(`SELECT sku, SUM(quantity)::int FROM %s.inventory_reservation
		WHERE order_id IS NOT NULL AND location_code = $1 AND sku = ANY($2) GROUP BY 1`, schema), store, pq.Array(skus))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var sku string
		var n int
		if err := rows.Scan(&sku, &n); err != nil {
			return nil, err
		}
		out[sku] = n
	}
	return out, rows.Err()
}

// brokenPromise is one item at one store that holds less than its orders were
// promised.
type brokenPromise struct {
	sku, store string
	short      int
}

// brokenPromisesIn lists them for one item and store, or for all when sku is
// empty. It counts the reservations themselves, not the reserved column, so a
// column that drifted cannot take stock from an order that has it.
func brokenPromisesIn(q healQuerier, schema, sku, store string) ([]brokenPromise, error) {
	rows, err := q.Query(fmt.Sprintf(`
		SELECT a.sku, a.location_code, a.available, a.blocked, a.qc_hold, a.damaged, a.hold_qty, r.qty
		  FROM (SELECT sku, location_code, SUM(quantity)::int AS qty FROM %s.inventory_reservation
		         WHERE $1 = '' OR (sku = $1 AND location_code = $2) GROUP BY 1, 2) r
		  JOIN %s.inventory_availability a ON a.sku = r.sku AND a.location_code = r.location_code
		 WHERE r.qty > a.available - a.blocked - a.hold_qty
		 ORDER BY 1, 2 LIMIT 500`, schema, schema), sku, store)
	if err != nil {
		return nil, err
	}
	type row struct {
		brokenPromise
		available, blocked, qc, damaged, held, promised int
	}
	var all []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.sku, &r.store, &r.available, &r.blocked, &r.qc, &r.damaged, &r.held, &r.promised); err != nil {
			rows.Close()
			return nil, err
		}
		all = append(all, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var out []brokenPromise
	for _, r := range all {
		// The same sum an order reserves against, so a pool the business
		// sells from (QC, damage) counts here too.
		has := maxInt(computeATS(atsPolicyFor(schema), r.available, 0, 0, r.blocked, r.qc, r.damaged, 0, r.held), 0)
		if r.short = r.promised - has; r.short > 0 {
			out = append(out, r.brokenPromise)
		}
	}
	return out, nil
}

// askPromiseCheckTx asks for the orders of one item at one store to be looked
// at, when what is left there no longer covers them. The request commits with
// the movement that caused it, so it is never lost and never early.
func askPromiseCheckTx(tx *sql.Tx, schema, sku, store string) error {
	broken, err := brokenPromisesIn(tx, schema, sku, store)
	if err != nil || len(broken) == 0 {
		return err
	}
	_, err = enqueueJobWith(tx, schema, promiseCheckJob, map[string]interface{}{"sku": sku, "store": store}, "", "", "system")
	return err
}

func runPromiseCheckJob(ctx context.Context, schema string, job Job) (map[string]interface{}, error) {
	moved, err := RepairPromises(ctx, strField(job.Payload, "tenant_id"), strField(job.Payload, "sku"), strField(job.Payload, "store"))
	return map[string]interface{}{"orders": moved}, err
}

// PromiseRepair is what became of one order that lost its stock.
type PromiseRepair struct {
	OrderID string `json:"order_id"`
	SKU     string `json:"sku"`
	From    string `json:"from"`
	Outcome string `json:"outcome"` // HopOutcome...
}

// RepairPromises finds another store for the orders an item can no longer
// cover at one store. The newest order gives way first; a piece already picked
// or packed is in the store's hands and is left alone. A stop between two
// orders leaves the rest for the job's next try.
func RepairPromises(ctx context.Context, tenantID, sku, store string) ([]PromiseRepair, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	if sku == "" || store == "" {
		return nil, fmt.Errorf("a promise check names an item and a store")
	}
	var done []PromiseRepair
	tried := map[string]bool{}
	for pass := 0; pass < 200; pass++ {
		if err := ctx.Err(); err != nil {
			return done, err
		}
		broken, err := brokenPromisesIn(db.DB, schema, sku, store)
		if err != nil || len(broken) == 0 {
			return done, err
		}
		lineID, orderID, err := newestPromise(schema, sku, store, tried)
		if err != nil || lineID == "" {
			return done, err
		}
		tried[lineID] = true
		outcome, err := movePromise(tenantID, schema, orderID, lineID, sku, store)
		if err != nil {
			// One order that cannot move must not keep the rest from moving.
			log.Printf("[PROMISES] %s: order %s lost %s at %s and was not moved: %v", schema, orderID, sku, store, err)
			LogSystemError(tenantID, "", "WARN", "RepairPromises", fmt.Sprintf("order %s lost %s at %s and was not moved: %v", orderID, sku, store, err), "")
			continue
		}
		LogAuditEvent(tenantID, "system", "ORDER_STOCK_TAKEN", "SUCCESS", fmt.Sprintf("%s: %s at %s was taken - %s", orderID, sku, store, outcome))
		done = append(done, PromiseRepair{OrderID: orderID, SKU: sku, From: store, Outcome: outcome})
	}
	return done, nil
}

// newestPromise is the newest order line still waiting for its piece.
func newestPromise(schema, sku, store string, tried map[string]bool) (lineID, orderID string, err error) {
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT r.line_id, r.order_id
		  FROM %s.inventory_reservation r
		  JOIN %s.documents l ON l.doctype = 'SalesOrderLine' AND l.id = r.line_id AND l.deleted_at IS NULL
		  JOIN %s.documents o ON o.doctype = 'SalesOrder' AND o.id = r.order_id AND o.deleted_at IS NULL
		 WHERE r.sku = $1 AND r.location_code = $2
		   AND COALESCE(l.data->>'line_status', l.status) NOT IN ('Picked', 'Packed', 'Dispatched', 'Cancelled')
		   AND COALESCE(o.data->>'fba_location', '') = ''
		 ORDER BY r.created_at DESC, r.id LIMIT 500`, schema, schema, schema), sku, store)
	if err != nil {
		return "", "", err
	}
	defer rows.Close()
	for rows.Next() {
		var l, o string
		if err := rows.Scan(&l, &o); err != nil {
			return "", "", err
		}
		if !tried[l] {
			return l, o, nil
		}
	}
	return "", "", rows.Err()
}

// movePromise finds one order line another store. An order already with a
// store goes the way a store's own reject goes; one not yet released gives its
// reservation back and is allocated again.
func movePromise(tenantID, schema, orderID, lineID, sku, store string) (string, error) {
	var taskID, status string
	var raw []byte
	err := db.DB.QueryRow(fmt.Sprintf(`
		SELECT id, status, data FROM %s.documents
		 WHERE doctype = 'FulfillmentTask' AND deleted_at IS NULL
		   AND data->>'order_id' = $1 AND data->>'location_code' = $2
		   AND status NOT IN ('Dispatched', 'Rejected', $3)
		   AND EXISTS (SELECT 1 FROM jsonb_array_elements(CASE WHEN jsonb_typeof(data->'items') = 'array' THEN data->'items' ELSE '[]'::jsonb END) i WHERE i->>'line_id' = $4)
		 ORDER BY created_at DESC LIMIT 1`, schema), orderID, store, FulfillmentTaskCancelled, lineID).Scan(&taskID, &status, &raw)
	if err != nil && err != sql.ErrNoRows {
		return "", err
	}
	if taskID != "" {
		if status == "Packed" || taskLinePicked(raw, lineID) {
			return "", fmt.Errorf("task %s has already picked it", taskID)
		}
		res, err := hopTask(tenantID, taskID, hopRequest{reason: HopReasonStockTaken, note: sku + " was sold or moved", actor: "system"})
		if err != nil {
			return "", err
		}
		return res.Outcome, nil
	}
	return reallocateLine(tenantID, schema, orderID, lineID, store)
}

// taskLinePicked is whether a task has the line's piece in hand.
func taskLinePicked(raw []byte, lineID string) bool {
	var task struct {
		Items []map[string]interface{} `json:"items"`
	}
	if json.Unmarshal(raw, &task) != nil {
		return false
	}
	for _, it := range task.Items {
		if strField(it, "line_id") == lineID && numFromInterface(it["picked_qty"]) > 0 {
			return true
		}
	}
	return false
}

// reallocateLine gives back the reservation of an order not yet with a store
// and allocates it again. With no store left it waits for stock, as an order
// that never found any does.
func reallocateLine(tenantID, schema, orderID, lineID, store string) (string, error) {
	_, orderData, err := fetchSalesOrder(tenantID, orderID)
	if err != nil {
		return "", err
	}
	_, line, _, err := fetchOrderLine(tenantID, lineID)
	if err != nil {
		return "", err
	}
	was := strField(orderData, "order_status")
	if strField(line, "line_status") != "Reserved" || (was != "Reserved" && was != "On Hold") {
		return "", fmt.Errorf("order is %s and its line %s", was, strField(line, "line_status"))
	}
	if err := releaseLineReservation(schema, strField(line, "sku"), store, int(numFromInterface(line["qty"])), lineID); err != nil {
		return "", err
	}
	line["line_status"] = "Pending"
	delete(line, "location_code")
	if err := writeOrderLine(schema, lineID, line); err != nil {
		return "", err
	}
	if was == "On Hold" {
		return HopOutcomePerson, nil // it waits for its own hold; the release allocates it
	}
	auto := GetSettingBoolForSchema(schema, SettingHopAuto)
	orderData["order_status"], orderData["hold_reason"] = "On Hold", HoldAllocationFailed
	orderData["hold_owner"], orderData["hold_since"] = "system", time.Now().UTC().Format(time.RFC3339)
	if !auto {
		orderData["route_by_person"] = true
		orderData["route_note"] = "its stock at " + store + " was taken"
	}
	body, err := json.Marshal(orderData)
	if err != nil {
		return "", err
	}
	if _, err := execAsActor("system", fmt.Sprintf(
		`UPDATE %s.documents SET data = $1, status = 'On Hold', updated_at = CURRENT_TIMESTAMP WHERE doctype = 'SalesOrder' AND id = $2`, schema),
		body, orderID); err != nil {
		return "", err
	}
	if !auto {
		return HopOutcomePerson, nil
	}
	if err := releaseOrderHoldWith(tenantID, orderID, false, "", true); err != nil {
		return "", err
	}
	if now, _, err := GetOrderStatus(tenantID, orderID); err == nil && !strings.EqualFold(now, "On Hold") {
		return HopOutcomeHopped, nil
	}
	return HopOutcomeWaiting, nil
}
