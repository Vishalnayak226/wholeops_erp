// engines: tells Shopify when an order hops to another store.

package engines

// 332.18: a hop reaches Shopify. When an order hops (a store rejects its pick
// task, or a person moves the task) another store ships it, so the order's
// Shopify fulfillment order moves to the Shopify location mapped to that
// store. The shop's order page then shows where the order really ships from,
// and the fulfilment the dispatch sends (99.6) is made at that location.
//
// One location (407.1) has nothing to move: every store ships from it. A
// store with no Shopify location is recorded on the order and nothing is
// sent. The move is a job queued after the hop's commit, so Shopify being
// away never stops a hop; the runner retries, and the order keeps the last
// attempt under shopify_move.

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"wholeops_erp/db"
)

const shopifyMoveJobType = "shopify.order_move"

func init() {
	RegisterJobHandler(shopifyMoveJobType, pushShopifyMoveJob)
}

// queueShopifyHop queues one move per new task of a hop, for a Shopify
// channel's order only.
func queueShopifyHop(tenantID, schema, orderID string, newTasks []string) {
	var channel, ref string
	_ = db.DB.QueryRow(fmt.Sprintf(`SELECT COALESCE(data->>'channel', ''), COALESCE(data->>'channel_order_id', '') FROM %s.documents WHERE doctype = 'SalesOrder' AND id = $1`, schema), orderID).Scan(&channel, &ref)
	if ref == "" || !isShopifyChannel(tenantID, channel) {
		return
	}
	_, s, err := LoadShopifyChannel(tenantID, channel)
	if err != nil || s.StockLayout == ShopifyLayoutOne {
		return
	}
	for _, taskID := range newTasks {
		var store, itemsRaw string
		if err := db.DB.QueryRow(fmt.Sprintf(`SELECT COALESCE(data->>'location_code', ''), COALESCE(data->'items', '[]'::jsonb)::text FROM %s.documents WHERE doctype = 'FulfillmentTask' AND id = $1`, schema), taskID).Scan(&store, &itemsRaw); err != nil {
			continue
		}
		location := shopifyLocationOfStore(s, store)
		if location == "" {
			_ = mergeSalesOrderData(schema, orderID, map[string]interface{}{"shopify_move": map[string]interface{}{
				"store": store, "result": "Not sent", "error": fmt.Sprintf("store %s has no Shopify location: map it under Stores on the Shopify page", store),
				"at": time.Now().UTC().Format(time.RFC3339)}})
			continue
		}
		payload := map[string]interface{}{"tenant_id": tenantID, "channel": channel, "order_id": orderID, "channel_order_id": ref,
			"store": store, "location_id": location, "items": itemsRaw}
		if _, err := EnqueueJob(tenantID, shopifyMoveJobType, payload, "shopify:"+orderID+":move:"+taskID); err != nil {
			LogSystemError(tenantID, "", "WARN", "shopify.move", fmt.Sprintf("order %s: move to %s not queued: %v", orderID, store, err), "")
		}
	}
}

// shopifyLocationOfStore is the Shopify location mapped to an ERP store, ""
// when none is (the first in gid order when two are, so the answer is fixed).
func shopifyLocationOfStore(s ShopifySettings, store string) string {
	found := ""
	for gid, st := range s.Locations {
		if strings.EqualFold(strings.TrimSpace(st), strings.TrimSpace(store)) && (found == "" || gid < found) {
			found = gid
		}
	}
	return found
}

// pushShopifyMoveJob is the job: sent, simulated (sandbox, or outside calls
// off) or retried by the runner.
func pushShopifyMoveJob(ctx context.Context, schema string, job Job) (map[string]interface{}, error) {
	str := func(k string) string { v, _ := job.Payload[k].(string); return v }
	tenantID, orderID, store := str("tenant_id"), str("order_id"), str("store")
	record := func(st, detail string, moved int) {
		_ = mergeSalesOrderData(schema, orderID, map[string]interface{}{"shopify_move": map[string]interface{}{
			"store": store, "location": str("location_id"), "result": st, "error": detail, "moved": moved,
			"at": time.Now().UTC().Format(time.RFC3339), "attempts": job.Attempts + 1}})
	}
	ok, reason := OutsideCallsAllowed(schema)
	if sandbox, _ := IsSandboxSchema(schema); sandbox || !ok {
		record("Simulated", firstNonEmpty(reason, "a sandbox client")+" - nothing was sent", 0)
		return map[string]interface{}{"simulated": true}, nil
	}
	var lines []struct {
		SKU string  `json:"sku"`
		Qty float64 `json:"qty"`
	}
	_ = json.Unmarshal([]byte(str("items")), &lines)
	need := map[string]int{}
	for _, l := range lines {
		if l.SKU != "" && l.Qty > 0 {
			need[l.SKU] += int(l.Qty)
		}
	}
	cred, err := shopifyCredFor(tenantID, str("channel"), "orders")
	if err != nil {
		record("Failed", err.Error(), 0)
		return nil, err
	}
	moved, err := moveShopifyFulfilment(ctx, cred, str("channel_order_id"), str("location_id"), need)
	if err != nil {
		record("Failed", err.Error(), moved)
		return nil, err
	}
	record("Sent", "", moved)
	LogAuditEvent(tenantID, shopifyActor, "SHOPIFY_ORDER_MOVED", "SUCCESS",
		fmt.Sprintf("Order %s: %d piece(s) moved in Shopify to the location of %s", orderID, moved, store))
	return map[string]interface{}{"moved": moved}, nil
}

const shopifyMoveFulfilmentOrdersQuery = `query fo($id: ID!) { order(id: $id) { fulfillmentOrders(first: 20) { edges { node { id status
  assignedLocation { location { id } }
  lineItems(first: 100) { edges { node { id remainingQuantity lineItem { sku } } } } } } } } }`

const shopifyFulfilmentOrderMoveMutation = `mutation move($id: ID!, $loc: ID!, $lines: [FulfillmentOrderLineItemInput!]) {
  fulfillmentOrderMove(id: $id, newLocationId: $loc, fulfillmentOrderLineItems: $lines) {
    movedFulfillmentOrder { id } userErrors { field message } } }`

// moveShopifyFulfilment moves the pieces named in need (SKU -> quantity) of a
// Shopify order to a location. Pieces already there count as moved; only open
// or scheduled fulfillment orders move (Shopify refuses one in progress or
// closed). It returns how many pieces sit at the location for need.
func moveShopifyFulfilment(ctx context.Context, cred map[string]string, orderRef, location string, need map[string]int) (int, error) {
	cred = shopifyLoginForWork(cred, "orders")
	var fo struct {
		Order *struct {
			FOs struct {
				Edges []struct {
					Node struct {
						ID       string `json:"id"`
						Status   string `json:"status"`
						Assigned struct {
							Location *struct {
								ID string `json:"id"`
							} `json:"location"`
						} `json:"assignedLocation"`
						Lines struct {
							Edges []struct {
								Node struct {
									ID        string `json:"id"`
									Remaining int    `json:"remainingQuantity"`
									LineItem  struct {
										SKU string `json:"sku"`
									} `json:"lineItem"`
								} `json:"node"`
							} `json:"edges"`
						} `json:"lineItems"`
					} `json:"node"`
				} `json:"edges"`
			} `json:"fulfillmentOrders"`
		} `json:"order"`
	}
	if err := shopifyGQL(ctx, cred, shopifyMoveFulfilmentOrdersQuery, map[string]interface{}{"id": shopifyOrderGID(orderRef)}, &fo); err != nil {
		return 0, err
	}
	if fo.Order == nil {
		return 0, shopifyError(fmt.Sprintf("Shopify has no order %s", orderRef))
	}
	left := map[string]int{}
	for k, v := range need {
		left[k] = v
	}
	moved := 0
	take := func(sku string, remaining int) int {
		n := left[sku]
		if remaining < n {
			n = remaining
		}
		if n > 0 {
			left[sku] -= n
		}
		return n
	}
	// Pieces already at the location first, so nothing moves that need not.
	for _, e := range fo.Order.FOs.Edges {
		if e.Node.Assigned.Location != nil && e.Node.Assigned.Location.ID == location && isOpenShopifyFO(e.Node.Status) {
			for _, l := range e.Node.Lines.Edges {
				moved += take(l.Node.LineItem.SKU, l.Node.Remaining)
			}
		}
	}
	var refused []string
	for _, e := range fo.Order.FOs.Edges {
		if (e.Node.Assigned.Location != nil && e.Node.Assigned.Location.ID == location) || !isOpenShopifyFO(e.Node.Status) {
			continue
		}
		var lines []map[string]interface{}
		pieces := 0
		for _, l := range e.Node.Lines.Edges {
			if n := take(l.Node.LineItem.SKU, l.Node.Remaining); n > 0 {
				lines = append(lines, map[string]interface{}{"id": l.Node.ID, "quantity": n})
				pieces += n
			}
		}
		if len(lines) == 0 {
			continue
		}
		var res struct {
			Move struct {
				UserErrors []shopifyUserError `json:"userErrors"`
			} `json:"fulfillmentOrderMove"`
		}
		if err := shopifyGQL(ctx, cred, shopifyFulfilmentOrderMoveMutation, map[string]interface{}{"id": e.Node.ID, "loc": location, "lines": lines}, &res); err != nil {
			return moved, err
		}
		if len(res.Move.UserErrors) > 0 {
			refused = append(refused, res.Move.UserErrors[0].Message)
			continue
		}
		moved += pieces
	}
	if len(refused) > 0 {
		return moved, shopifyError("Shopify refused the move: " + strings.Join(refused, "; "))
	}
	return moved, nil
}

func isOpenShopifyFO(status string) bool {
	return strings.EqualFold(status, "OPEN") || strings.EqualFold(status, "SCHEDULED")
}
