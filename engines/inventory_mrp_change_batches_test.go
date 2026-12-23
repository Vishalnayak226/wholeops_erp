package engines

import (
	"fmt"
	"testing"
	"time"

	"wholeops_erp/db"
)

// Ask 638: an applied MRP Change reaches the stock's batches, which the till
// charges (94.6) and a lot's sticker prints (640.1), and the Heal brings the batches
// of a change applied before 638.1 into line.

func batchMRPOf(t *testing.T, schema, id string) string {
	t.Helper()
	var mrp string
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT COALESCE(data->>'mrp', '') FROM %s.documents WHERE id = $1`, schema), id).Scan(&mrp); err != nil {
		t.Fatalf("read %s: %v", id, err)
	}
	return mrp
}

// TestMRPChangeRepricesTheStockBatches (638.1): today's change gives every
// priced batch of the item the new MRP, so the till sells the shelf at it; a
// batch with no MRP still sells at the item's and is left alone.
func TestMRPChangeRepricesTheStockBatches(t *testing.T) {
	schema := s88iFixture(t)
	batches := map[string]string{"TEST-S88I-B1": `{"item":"` + s88iSKU + `","batch_no":"B1","mrp":100}`,
		"TEST-S88I-B2": `{"item":"` + s88iSKU + `","batch_no":"B2","mrp":"100.00"}`,
		"TEST-S88I-B3": `{"item":"` + s88iSKU + `","batch_no":"B3"}`}
	drop := func() {
		if _, err := db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.documents WHERE id LIKE 'TEST-S88I-B%%'`, schema)); err != nil {
			t.Fatalf("cleanup: %v", err)
		}
	}
	drop()
	t.Cleanup(drop)
	for id, data := range batches {
		if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1, 'Batch', $2, 'Active', 'system')`, schema), id, data); err != nil {
			t.Fatalf("batch %s: %v", id, err)
		}
	}
	if got := BatchMRPChoices("default", s88iSKU, ""); len(got) != 1 || got[0] != 100 {
		t.Fatalf("shelf MRPs before the change = %v, want [100]", got)
	}
	lotSticker := func() string {
		l, err := resolveStickerLabel("default", schema, s88iSKU, "", "GRN", "", "B1", "", "")
		if err != nil {
			t.Fatalf("lot sticker: %v", err)
		}
		return l.Fields["mrp"]
	}
	if got := lotSticker(); got != "100" {
		t.Fatalf("lot B1 sticker MRP before the change = %q, want 100", got)
	}

	if _, status, err := CreateMRPChange("default", MRPChangeInput{Reason: "test 638", Lines: []MRPChangeLine{{SKU: s88iSKU, NewMRP: 120}}}, "tester"); err != nil || status != "Applied" {
		t.Fatalf("change: %s %v", status, err)
	}
	for id, want := range map[string]string{"TEST-S88I-B1": "120", "TEST-S88I-B2": "120", "TEST-S88I-B3": ""} {
		if got := batchMRPOf(t, schema, id); got != want {
			t.Errorf("%s MRP = %q, want %q", id, got, want)
		}
	}
	if got := BatchMRPChoices("default", s88iSKU, ""); len(got) != 1 || got[0] != 120 {
		t.Errorf("shelf MRPs after the change = %v, want [120]: the till still sells at the old MRP", got)
	}
	if mrp, choices := resolveLineBatchMRP("default", "", s88iSKU, QuoteLineRequest{}); mrp != 120 || len(choices) != 0 {
		t.Errorf("till line MRP = %v (choices %v), want 120", mrp, choices)
	}
	// Ask 640: a receipt's sticker prints its lot's MRP, so it prints the new one too.
	if got := lotSticker(); got != "120" {
		t.Errorf("lot B1 sticker MRP after the change = %q, want 120: stickers still print the old MRP", got)
	}
	var by string
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT COALESCE(user_id, '') FROM %s.audit_logs WHERE entity_id = 'TEST-S88I-B1' ORDER BY created_at DESC LIMIT 1`, schema)).Scan(&by); err != nil || by != "tester" {
		t.Errorf("batch change logged by %q (%v), want the person who made the change", by, err)
	}
}

// TestDataHealMRPChangeBatches (638.2): a change applied before 638.1 left its
// batches at the old MRP. The heal lists and reprices only a batch received
// before the item's latest applied change, while the item still has that MRP.
func TestDataHealMRPChangeBatches(t *testing.T) {
	tenant, schema := healTestTenant(t)
	applied := time.Now().UTC().Add(-2 * time.Hour)
	at := applied.Format(time.RFC3339)
	healSeed(t, schema, "Item", "HEAL-MRP-I1", map[string]interface{}{"code": "HEAL-MRP-I1", "mrp": 150})
	healSeed(t, schema, "Item", "HEAL-MRP-I2", map[string]interface{}{"code": "HEAL-MRP-I2", "mrp": 175}) // moved on since its change
	healSeed(t, schema, "MRPChange", "HEAL-MRP-C0", map[string]interface{}{"status": "Applied", "applied_at": applied.Add(-24 * time.Hour).Format(time.RFC3339),
		"items": `[{"item_id":"HEAL-MRP-I1","sku":"HEAL-MRP-I1","old_mrp":90,"new_mrp":100}]`})
	healSeed(t, schema, "MRPChange", "HEAL-MRP-C1", map[string]interface{}{"status": "Applied", "applied_at": at,
		"items": `[{"item_id":"HEAL-MRP-I1","sku":"HEAL-MRP-I1","old_mrp":100,"new_mrp":150},{"item_id":"HEAL-MRP-I2","sku":"HEAL-MRP-I2","old_mrp":100,"new_mrp":160}]`})
	healSeed(t, schema, "MRPChange", "HEAL-MRP-C2", map[string]interface{}{"status": "Cancelled",
		"items": `[{"item_id":"HEAL-MRP-I1","sku":"HEAL-MRP-I1","old_mrp":150,"new_mrp":999}]`})
	healSeed(t, schema, "Batch", "HEAL-MRP-B1", map[string]interface{}{"item": "HEAL-MRP-I1", "batch_no": "B1", "mrp": 100})
	healSeed(t, schema, "Batch", "HEAL-MRP-B2", map[string]interface{}{"item": "HEAL-MRP-I1", "batch_no": "B2", "mrp": 130}) // received after: keeps 130
	healSeed(t, schema, "Batch", "HEAL-MRP-B3", map[string]interface{}{"item": "HEAL-MRP-I1", "batch_no": "B3"})             // no MRP
	healSeed(t, schema, "Batch", "HEAL-MRP-B4", map[string]interface{}{"item": "HEAL-MRP-I2", "batch_no": "B4", "mrp": 100}) // item moved on
	for id, when := range map[string]time.Time{"HEAL-MRP-B1": applied.Add(-time.Hour), "HEAL-MRP-B2": applied.Add(time.Hour),
		"HEAL-MRP-B3": applied.Add(-time.Hour), "HEAL-MRP-B4": applied.Add(-time.Hour)} {
		if _, err := db.DB.Exec(fmt.Sprintf(`UPDATE %s.documents SET created_at = $1::timestamptz WHERE id = $2`, schema), when.Format(time.RFC3339), id); err != nil {
			t.Fatalf("date %s: %v", id, err)
		}
	}
	// A change's own status column is what the heal reads, as ApplyMRPChange writes it.
	if _, err := db.DB.Exec(fmt.Sprintf(`UPDATE %s.documents SET status = data->>'status' WHERE doctype = 'MRPChange'`, schema)); err != nil {
		t.Fatalf("change status: %v", err)
	}

	var heal HealState
	list, err := ListHeals(tenant)
	if err != nil {
		t.Fatalf("ListHeals: %v", err)
	}
	for _, h := range list {
		if h.ID == healMRPBatches {
			heal = h
		}
	}
	if heal.Status != HealStatusWaiting || heal.Count != 1 || !heal.ReadOnly {
		t.Fatalf("want the heal waiting on 1 batch, read-only; got %+v", heal)
	}
	_, recs, err := HealRecords(tenant, healMRPBatches)
	if err != nil || len(recs) != 1 || recs[0].ID != "HEAL-MRP-B1" || recs[0].Current != "100" || recs[0].Proposed != "150.00" {
		t.Fatalf("records = %+v (%v), want HEAL-MRP-B1 100 -> 150.00", recs, err)
	}

	res, err := RunHeal(tenant, healMRPBatches, "tester", nil)
	if err != nil || res.Fixed != 1 {
		t.Fatalf("run: %+v %v", res, err)
	}
	for id, want := range map[string]string{"HEAL-MRP-B1": "150.00", "HEAL-MRP-B2": "130", "HEAL-MRP-B3": "", "HEAL-MRP-B4": "100"} {
		if got := batchMRPOf(t, schema, id); got != want {
			t.Errorf("%s MRP = %q, want %q", id, got, want)
		}
	}
	if res, err := RunHeal(tenant, healMRPBatches, "tester", nil); err != nil || !res.AlreadyDone {
		t.Errorf("second run: %+v %v, want already done", res, err)
	}
}
