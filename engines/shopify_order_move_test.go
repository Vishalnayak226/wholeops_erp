package engines

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"wholeops_erp/db"
)

// fakeShopifyMoves answers the two calls a hop's move makes: the order's
// fulfillment orders (fos, as Shopify sends them) and fulfillmentOrderMove
// (refused with refuse when set), recording each move sent.
type fakeShopifyMoves struct {
	mu     sync.Mutex
	fos    string
	refuse string
	moves  []map[string]interface{}
}

func withFakeShopifyMoves(t *testing.T, f *fakeShopifyMoves) map[string]string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req struct {
			Query     string                 `json:"query"`
			Variables map[string]interface{} `json:"variables"`
		}
		_ = json.Unmarshal(body, &req)
		data := `{}`
		switch {
		case strings.Contains(req.Query, "fulfillmentOrderMove("):
			f.mu.Lock()
			f.moves = append(f.moves, req.Variables)
			f.mu.Unlock()
			errs := `[]`
			if f.refuse != "" {
				errs = `[{"field":["newLocationId"],"message":"` + f.refuse + `"}]`
			}
			data = `{"fulfillmentOrderMove":{"movedFulfillmentOrder":{"id":"gid://shopify/FulfillmentOrder/9"},"userErrors":` + errs + `}}`
		case strings.Contains(req.Query, "fulfillmentOrders"):
			data = `{"order":{"fulfillmentOrders":{"edges":[` + f.fos + `]}}}`
		}
		_, _ = w.Write([]byte(`{"data":` + data + `}`))
	}))
	old := shopifyGraphQLURL
	shopifyGraphQLURL = func(string) string { return server.URL }
	t.Cleanup(func() { shopifyGraphQLURL = old; server.Close() })
	return map[string]string{"shop_domain": "demo.myshopify.com", "access_token": "tok"}
}

func shopifyFO(id, status, location string, lines ...string) string {
	return `{"node":{"id":"gid://shopify/FulfillmentOrder/` + id + `","status":"` + status + `","assignedLocation":{"location":{"id":"` + location +
		`"}},"lineItems":{"edges":[` + strings.Join(lines, ",") + `]}}}`
}

func shopifyFOLine(id, sku string, remaining string) string {
	return `{"node":{"id":"gid://shopify/FulfillmentOrderLineItem/` + id + `","remainingQuantity":` + remaining + `,"lineItem":{"sku":"` + sku + `"}}}`
}

// 332.18: the pieces of a hopped task move to the new store's location; what
// is already there, or no longer open, stays; a refusal is an error.
func TestShopifyHopMovesFulfilment(t *testing.T) {
	const loc1, loc2 = "gid://shopify/Location/1", "gid://shopify/Location/2"
	f := &fakeShopifyMoves{fos: shopifyFO("1", "OPEN", loc1, shopifyFOLine("11", "MV-A", "2"), shopifyFOLine("12", "MV-B", "1")) + "," +
		shopifyFO("2", "CLOSED", loc1, shopifyFOLine("21", "MV-A", "3"))}
	cred := withFakeShopifyMoves(t, f)
	ctx := context.Background()

	moved, err := moveShopifyFulfilment(ctx, cred, "33218001", loc2, map[string]int{"MV-A": 2})
	if err != nil || moved != 2 || len(f.moves) != 1 {
		t.Fatalf("one move of 2 pieces: moved %d, %v, moves %v", moved, err, f.moves)
	}
	m := f.moves[0]
	lines, _ := m["lines"].([]interface{})
	if m["id"] != "gid://shopify/FulfillmentOrder/1" || m["loc"] != loc2 || len(lines) != 1 ||
		lines[0].(map[string]interface{})["id"] != "gid://shopify/FulfillmentOrderLineItem/11" || lines[0].(map[string]interface{})["quantity"].(float64) != 2 {
		t.Errorf("only MV-A's 2 pieces of the open order move to Location/2, never the closed one: %v", m)
	}

	f.moves = nil
	if moved, err := moveShopifyFulfilment(ctx, cred, "33218001", loc1, map[string]int{"MV-A": 2}); err != nil || moved != 2 || len(f.moves) != 0 {
		t.Errorf("pieces already at the location are not moved: moved %d, %v, moves %v", moved, err, f.moves)
	}

	f.refuse = "Location does not stock all items"
	if _, err := moveShopifyFulfilment(ctx, cred, "33218001", loc2, map[string]int{"MV-B": 1}); err == nil || !strings.Contains(err.Error(), "does not stock") {
		t.Errorf("Shopify's refusal is the error, in its own words: %v", err)
	}
}

// 332.18: a hop of a Shopify order queues one move to the mapped location;
// the job sends it; an unmapped store and the one-location layout send nothing.
func TestShopifyHopQueuesMove(t *testing.T) {
	db.InitDB(testConnStr())
	const tenantID = "default"
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		t.Fatal(err)
	}
	const loc1, loc2 = "gid://shopify/Location/1", "gid://shopify/Location/2"
	f := &fakeShopifyMoves{fos: shopifyFO("1", "OPEN", loc1, shopifyFOLine("11", "MV-A", "2"))}
	cred := withFakeShopifyMoves(t, f)
	ctx := context.Background()
	const ch, storeA, storeB, order = "SHOP-T33218", "S33218-A", "S33218-B", "SO-T33218"
	tasks := []string{"TSK-T33218-B", "TSK-T33218-C"}
	cleanup := func() {
		db.DB.Exec("DELETE FROM "+schema+".channel_credentials WHERE channel_code = $1", ch)
		db.DB.Exec("DELETE FROM "+schema+".async_jobs WHERE job_type = $1 AND payload->>'order_id' = $2", shopifyMoveJobType, order)
		db.DB.Exec("DELETE FROM "+schema+".documents WHERE id IN ($1, $2, $3, $4, $5, $6)", ch, storeA, storeB, order, tasks[0], tasks[1])
	}
	cleanup()
	defer cleanup()
	doc := func(id, doctype string, data map[string]interface{}) {
		t.Helper()
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec("INSERT INTO "+schema+".documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, 'Active', 'system')", id, doctype, raw); err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range []string{storeA, storeB} {
		doc(s, "Location", map[string]interface{}{"code": s, "name": s, "type": "Store", "status": "Active", "state": "Karnataka"})
	}
	doc(ch, "Channel", map[string]interface{}{"code": ch, "name": "Move shop", "platform": "Shopify", "location_code": storeA})
	doc(order, "SalesOrder", map[string]interface{}{"code": order, "channel": ch, "channel_order_id": "33218001"})
	doc(tasks[0], "FulfillmentTask", map[string]interface{}{"order_id": order, "location_code": storeB, "items": []interface{}{map[string]interface{}{"sku": "MV-A", "qty": 2}}})
	doc(tasks[1], "FulfillmentTask", map[string]interface{}{"order_id": order, "location_code": "S33218-NOMAP", "items": []interface{}{map[string]interface{}{"sku": "MV-A", "qty": 2}}})
	if err := SaveChannelCredential(tenantID, ch, map[string]string{"shop_domain": cred["shop_domain"], "access_token": cred["access_token"]}); err != nil {
		t.Fatal(err)
	}
	if err := SaveShopifySettings(tenantID, ch, ShopifySettings{Locations: map[string]string{loc1: storeA, loc2: storeB}, SyncOrders: true}, "tester"); err != nil {
		t.Fatal(err)
	}
	moveOf := func() map[string]interface{} {
		var raw []byte
		_ = db.DB.QueryRow("SELECT COALESCE(data->'shopify_move', '{}'::jsonb) FROM "+schema+".documents WHERE id = $1", order).Scan(&raw)
		var m map[string]interface{}
		_ = json.Unmarshal(raw, &m)
		return m
	}
	jobs := func() []map[string]interface{} {
		rows, err := db.DB.Query("SELECT payload FROM "+schema+".async_jobs WHERE job_type = $1 AND payload->>'order_id' = $2", shopifyMoveJobType, order)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []map[string]interface{}
		for rows.Next() {
			var raw []byte
			var p map[string]interface{}
			if rows.Scan(&raw) == nil && json.Unmarshal(raw, &p) == nil {
				out = append(out, p)
			}
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return out
	}

	queueShopifyHop(tenantID, schema, order, tasks[:1])
	queueShopifyHop(tenantID, schema, order, tasks[:1]) // the same hop twice: one job
	js := jobs()
	if len(js) != 1 || js[0]["location_id"] != loc2 || js[0]["store"] != storeB || js[0]["channel_order_id"] != "33218001" {
		t.Fatalf("one move job to store B's location: %v", js)
	}

	t.Setenv("ERP_ENABLE_EXTERNAL_SIDE_EFFECTS", "1")
	if _, err := pushShopifyMoveJob(ctx, schema, Job{Payload: js[0]}); err != nil {
		t.Fatalf("move job: %v", err)
	}
	if len(f.moves) != 1 || f.moves[0]["loc"] != loc2 {
		t.Errorf("the move reached Shopify: %v", f.moves)
	}
	if m := moveOf(); m["result"] != "Sent" || m["moved"].(float64) != 2 || m["store"] != storeB {
		t.Errorf("the order keeps the move: %v", m)
	}

	queueShopifyHop(tenantID, schema, order, tasks[1:])
	if m := moveOf(); m["result"] != "Not sent" || !strings.Contains(m["error"].(string), "S33218-NOMAP has no Shopify location") {
		t.Errorf("an unmapped store is named on the order: %v", m)
	}
	if len(jobs()) != 1 {
		t.Errorf("an unmapped store queues nothing")
	}

	if err := SaveShopifySettings(tenantID, ch, ShopifySettings{Locations: map[string]string{loc1: storeA, loc2: storeB}, StockLayout: ShopifyLayoutOne,
		OneLocation: loc1, OneStores: []string{storeA, storeB}, SyncOrders: true}, "tester"); err != nil {
		t.Fatal(err)
	}
	db.DB.Exec("DELETE FROM "+schema+".async_jobs WHERE job_type = $1 AND payload->>'order_id' = $2", shopifyMoveJobType, order)
	queueShopifyHop(tenantID, schema, order, tasks[:1])
	if len(jobs()) != 0 {
		t.Errorf("one location: every store ships from it, nothing moves")
	}
}
