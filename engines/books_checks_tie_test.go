package engines

import (
	"context"
	"encoding/json"
	"testing"
	"wholeops_erp/db"
)

// Item 575.2: the two nightly sales checks tie on an ordinary day - a bill with
// an offer, rounded to the rupee, with its revenue moved by a posting rule - and
// still show a bill whose posting failed. On minn they said "not tied" every
// night from its first two bills: 139.80 was the offers, 0.20 the round-off.
func TestSalesChecksTieWithOffersAndRoundOff(t *testing.T) {
	tenantID, schema, cleanup, insert := gateEntryTestTenant(t)
	defer cleanup()
	const loc = "STORE-575"
	insert(loc, "Location", "Active", map[string]interface{}{"code": loc, "name": "Store 575", "type": "Store", "sellable": "Yes"})
	for code, price := range map[string]float64{"RING-575": 799, "CHAIN-575": 599} {
		insert(code, "Item", "Active", map[string]interface{}{"code": code, "name": code, "sale_price": price, "hsn_code": "7117", "tax_treatment": "Taxable", "gst_rate": 3.0})
		if _, err := PostInventoryLedger(tenantID, loc, []interface{}{map[string]interface{}{"sku": code, "qty": 10.0}}, false); err != nil {
			t.Fatal(err)
		}
	}
	sell := func(cart, sku string) {
		t.Helper()
		quote, err := ResolvePOSQuote(tenantID, QuoteRequest{Location: loc, Lines: []QuoteLineRequest{{Sku: sku, Qty: 1}}})
		if err != nil {
			t.Fatal(err)
		}
		insert(cart, "POSCart", "Processing", map[string]interface{}{"location": loc, "payment_mode": "Cash", "items": POSCartItemsFromQuote(quote), "round_off": quote.RoundOff,
			"applied_offers": quote.AppliedOffers, "offer_discount": quote.OfferDiscount})
		if _, _, err := FinalizePOSCheckout(tenantID, cart, ""); err != nil {
			t.Fatalf("finalize %s: %v", cart, err)
		}
	}
	check := func(id, why string, tied bool, gap float64) {
		t.Helper()
		_, _, _, c, err := RunReportWithControlTotals(context.Background(), tenantID, id, RoleSuperAdmin, "admin", nil)
		if err != nil || c == nil || c.SummaryVsLedger == nil {
			t.Fatalf("%s, %s: %v %+v", id, why, err, c)
		}
		if c.Tied != tied || !near(*c.SummaryVsLedger, gap) || !near(c.DetailVsSummary, 0) {
			t.Errorf("%s, %s: tied %v gap %.2f (detail gap %.2f), want tied %v gap %.2f", id, why, c.Tied, *c.SummaryVsLedger, c.DetailVsSummary, tied, gap)
		}
	}
	both := func(why string) {
		t.Helper()
		check("sales-register", why, true, 0)
		check("cat-sales-register", why, true, 0)
	}

	sell("CART-PLAIN", "RING-575")
	both("a bill with no offer")

	insert("OFF-575", "Offer", "Active", map[string]interface{}{"name": "Ten off the bill", "offer_type": "Percentage Off", "scope": "Bill", "discount_pct": 10.0})
	sell("CART-OFFER", "RING-575")
	sell("CART-OFFER2", "CHAIN-575")
	var raw string
	if err := db.DB.QueryRow("SELECT data FROM " + schema + ".documents WHERE id = 'CART-OFFER'").Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var bill struct {
		AmountPaid float64 `json:"amount_paid"`
	}
	_ = json.Unmarshal([]byte(raw), &bill)
	if bill.AmountPaid != 719 { // 799 less 79.90, rounded down by 0.10
		t.Fatalf("the offer bill came to %v, want 719", bill.AmountPaid)
	}
	both("two bills with a 10% offer and a round-off")

	if _, err := db.DB.Exec("INSERT INTO " + schema + ".gl_accounts (account_code, account_name, account_type) VALUES ('4150', 'Jewellery Sales', 'Revenue') ON CONFLICT DO NOTHING"); err != nil {
		t.Fatal(err)
	}
	insert("PSP-575", "PostingProfile", "Approved", map[string]interface{}{"code": "PSP-575", "event": PostingEventPOSSaleRevenue, "credit_account": "4150", "status": "Approved"})
	sell("CART-RULE", "RING-575")
	both("a bill whose revenue a posting rule moved to 4150")

	// A bill whose posting never happened is what these checks are for.
	if _, err := db.DB.Exec("DELETE FROM " + schema + ".gl_postings WHERE document_id = 'CART-OFFER'"); err != nil {
		t.Fatal(err)
	}
	check("sales-register", "one bill not posted", false, 719.10)
	check("cat-sales-register", "one bill not posted", false, 719)
}

// Item 575.3: the paise a whole-paisa average cannot carry are kept on the item,
// so both stock value checks stay tied. The receipts are app's own of 2026-11-26
// and 27, which left its ledger 0.17 short of its stock value ever since.
func TestStockValueChecksTieWhenTheAverageIsRounded(t *testing.T) {
	m := newMC1481(t)
	gaps := func() (valuation, summary float64) {
		t.Helper()
		_, v := runWithControls(t, m.tenant, "inventory-valuation", RoleSuperAdmin, nil)
		_, s := runWithControls(t, m.tenant, "cat-stock-valuation-summary", RoleSuperAdmin, nil)
		if v.SummaryVsLedger == nil || s.SummaryVsLedger == nil {
			t.Fatalf("no ledger leg: %+v %+v", v, s)
		}
		return *v.SummaryVsLedger, *s.SummaryVsLedger
	}
	kept := func(sku string) float64 {
		t.Helper()
		var r float64
		if err := db.DB.QueryRow("SELECT rounding_paise::float8 FROM "+m.schema+".item_cost WHERE item_code = $1", sku).Scan(&r); err != nil {
			t.Fatal(err)
		}
		return r
	}
	v0, s0 := gaps()
	same := func(why string) {
		t.Helper()
		if v, s := gaps(); !near(v, v0) || !near(s, s0) {
			t.Errorf("%s: the checks moved by %.2f and %.2f, want 0", why, v-v0, s-s0)
		}
	}

	sku := m.item(nil)
	m.receive(sku, 24, 100)
	same("a first receipt")
	m.receive(sku, 6, 95.24)
	m.wantAvg(sku, 9905, "24 at 100 and 6 at 95.24") // 9904.8
	if got := kept(sku); !near(got, -6) {
		t.Errorf("after the second receipt %.4f paise are kept, want -6", got)
	}
	same("a receipt that rounds the average")
	m.mustSell(sku, 1, nil)
	same("a sale at the rounded average")
	m.receive(sku, 6, 95.24)
	m.wantAvg(sku, 9840, "29 at 99.05 and 6 at 95.24") // 9839.69
	if got := kept(sku); !near(got, -17) {
		t.Errorf("after the third receipt %.4f paise are kept, want -17 (app's 0.17)", got)
	}
	same("a second rounded receipt")
	m.mustSell(sku, 35, nil)
	same("everything sold: the rounding stays in the ledger and is still named")

	// Stock that moved without a posting is still a difference.
	if _, err := db.DB.Exec("UPDATE "+m.schema+".inventory_availability SET on_hand = on_hand + 1, available = available + 1 WHERE sku = $1 AND location_code = $2", sku, m.loc); err != nil {
		t.Fatal(err)
	}
	if v, s := gaps(); near(v, v0) || near(s, s0) {
		t.Errorf("a unit nobody posted was absorbed: valuation %.2f, summary %.2f", v-v0, s-s0)
	}
}

// Item 575.4: the schedule leaves a channel alone until it has credentials, its
// own or its platform's. Two such test channels wrote 15,053 failed runs on app.
func TestScheduleSkipsAChannelNobodyConnected(t *testing.T) {
	tenantID, schema, cleanup, insert := gateEntryTestTenant(t)
	defer cleanup()
	t.Setenv("ERP_ENABLE_EXTERNAL_SIDE_EFFECTS", "1")
	registerOmnichannelConnector(&guardFixtureConnector{})
	t.Cleanup(func() {
		omnichannelConnectorMu.Lock()
		delete(omnichannelConnectors, "guard-fixture")
		omnichannelConnectorMu.Unlock()
		delete(connectorRegistry, "guard-fixture")
	})
	for _, code := range []string{"NEW-575", "OWN-575"} {
		insert(code, "Channel", "Active", map[string]interface{}{"code": code, "platform": "guard-fixture", "sync_interval_minutes": 1})
	}
	runs := func(channel string) (n int) {
		t.Helper()
		if err := db.DB.QueryRow("SELECT COUNT(*) FROM "+schema+".documents WHERE doctype = 'ChannelSyncRun' AND data->>'channel' = $1", channel).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if err := SetSetting(tenantID, SettingRequireRehearsal, "false", "system"); err != nil { // 162.19, not under test
		t.Fatal(err)
	}
	if err := SaveChannelCredential(tenantID, "OWN-575", map[string]string{"token": "t"}); err != nil {
		t.Fatal(err)
	}
	RunScheduledChannelSyncs(context.Background(), tenantID)
	if runs("NEW-575") != 0 || runs("OWN-575") == 0 {
		t.Fatalf("runs: not connected %d (want 0), connected %d (want some)", runs("NEW-575"), runs("OWN-575"))
	}
	if err := SaveChannelCredential(tenantID, "guard-fixture", map[string]string{"token": "t"}); err != nil {
		t.Fatal(err)
	}
	RunScheduledChannelSyncs(context.Background(), tenantID)
	if runs("NEW-575") == 0 {
		t.Fatal("a channel signed in by its platform's credentials must run")
	}
}
