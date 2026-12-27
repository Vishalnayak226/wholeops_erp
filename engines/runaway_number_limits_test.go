package engines

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
	"wholeops_erp/db"
)

// TestOneBigNumberCannotMakeEndlessWork (675.3): the break probe sent a huge
// slot count and the server kept adding sort slots until it was stopped. Every
// loop bounded only by a number a user sends or saves now has a limit, refused
// before any work starts.
func TestOneBigNumberCannotMakeEndlessWork(t *testing.T) {
	db.InitDB(testConnStr())
	const tenantID, huge = "default", 2000000000
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		t.Fatal(err)
	}
	refused := func(what string, err error, words string) {
		t.Helper()
		var verr *ValidationError
		if !errors.As(err, &verr) || verr.Code != "GLOBAL-0002" || !strings.Contains(verr.Message, words) {
			t.Errorf("%s: got %v, want a GLOBAL-0002 refusal saying %q", what, err, words)
		}
	}
	seed := func(id, doctype string, data map[string]interface{}) {
		t.Helper()
		raw, _ := json.Marshal(data)
		drop := func() {
			_, _ = db.DB.Exec(`DELETE FROM `+schema+`.documents WHERE id = $1 AND doctype = $2`, id, doctype)
		}
		drop()
		t.Cleanup(drop)
		if _, err := db.DB.Exec(`INSERT INTO `+schema+`.documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, 'Active', 'system')`,
			id, doctype, raw); err != nil {
			t.Fatal(err)
		}
	}

	created, err := ProvisionSortSlots(tenantID, "S6753-WALL", huge, "system")
	refused("sort slots", err, "at most 1000 slots")
	var slots int
	db.DB.QueryRow(`SELECT COUNT(*) FROM ` + schema + `.documents WHERE doctype = 'SortSlot' AND data->>'station' = 'S6753-WALL'`).Scan(&slots)
	if created != 0 || slots != 0 {
		t.Errorf("a refused station still made %d slot(s), %d stored", created, slots)
	}

	_, err = MintPieceCodes(tenantID, huge)
	refused("piece codes", err, "at most 10000 at a time")

	seed("S6753-CT", "CartonType", map[string]interface{}{"code": "S6753-CT", "max_qty_capacity": 1, "status": "Active"})
	_, err = SuggestCartonization(tenantID, "S6753-CT", []CartonizationItem{{Sku: "S6753", Qty: huge}})
	refused("carton suggestion", err, "more than 2000 cartons")
	_, err = SuggestCartonizationV2(tenantID, "S6753-CT", []CartonizationItemV2{{Sku: "S6753", Qty: huge}})
	refused("carton suggestion by weight", err, "more than 2000 cartons")
	if boxes, err := SuggestCartonization(tenantID, "S6753-CT", []CartonizationItem{{Sku: "S6753", Qty: maxSuggestedCartons}}); err != nil || len(boxes) != maxSuggestedCartons {
		t.Errorf("a suggestion of exactly the limit gave %d carton(s), %v", len(boxes), err)
	}

	seed("S6753-CARD", "StoredValueProfile", map[string]interface{}{"code": "S6753-CARD", "instrument_type": "Gift card", "number_length": huge, "status": "Active"})
	_, err = RegisterStoredValueCards(tenantID, "system", RegisterCardsRequest{Profile: "S6753-CARD", Generate: 1})
	refused("gift card numbers", err, "at most 64")

	life := func(years float64) map[string]interface{} {
		return map[string]interface{}{"cost": 1000.0, "status": "Draft", "useful_life_years": years,
			"depreciation_method": assetMethodWDV, "wdv_rate": 10.0}
	}
	refused("an asset's life", checkAssetLife(life(huge)), "at most 200 years")
	if _, ok := assetDepreciationPlan(life(1e12), "2026-04-01"); ok {
		t.Error("an asset saved with a life of a million million years still got a monthly plan")
	}
	if plan, ok := assetDepreciationPlan(life(60), "2026-04-01"); !ok || plan.months != 720 || checkAssetLife(life(60)) != nil {
		t.Errorf("a 60-year life lost its plan: %d month(s), %v", plan.months, ok)
	}

	// An event from year 1 to year 9999 marks the series' own days, and no more.
	day := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	s := &demandSeries{Start: day, Qty: make([]float64, 3), Flag: make([]byte, 3)}
	for i := range s.Flag {
		s.Flag[i] = dayClean
	}
	var events []planningEvent
	for i := 0; i < 200; i++ {
		events = append(events, planningEvent{From: time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC), To: time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC)})
	}
	began := time.Now()
	markEventDays(s, events)
	if took := time.Since(began); took > time.Second {
		t.Errorf("200 endless events took %v to mark 3 days", took)
	}
	for i := range s.Flag {
		if s.Flag[i] != dayEvent {
			t.Errorf("day %d of the series was not marked", i)
		}
	}
}
