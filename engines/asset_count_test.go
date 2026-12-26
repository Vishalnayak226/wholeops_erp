package engines

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"wholeops_erp/db"
)

// 646.13: asset counts are blind, a difference is looked into before anything
// is written off, and a leaver's assets hold the final pay.

type assetCountWorld struct {
	assetTagWorld
	other string // a second place
}

func newAssetCountWorld(t *testing.T) assetCountWorld {
	w := assetCountWorld{assetTagWorld: assetTagWorld{newMC1481(t)}}
	w.other = w.id("LOC")
	w.doc(w.other, "Location", "Active", map[string]interface{}{"code": w.other, "name": w.other, "type": "Store"})
	t.Cleanup(func() {
		db.DB.Exec("DELETE FROM "+w.schema+".documents WHERE doctype IN ('AssetCount', 'AssetCountScan') AND data->>'location' IN ($1, $2)", w.loc, w.other)
	})
	return w
}

func (w assetCountWorld) start() string {
	w.t.Helper()
	id, err := StartAssetCount(w.tenant, w.loc, "counter", "system")
	if err != nil {
		w.t.Fatalf("start: %v", err)
	}
	return id
}

func (w assetCountWorld) scan(count string, codes ...string) {
	w.t.Helper()
	for _, c := range codes {
		if _, err := ScanAssetCount(w.tenant, count, c, "counter", "system"); err != nil {
			w.t.Fatalf("scan %s: %v", c, err)
		}
	}
}

func (w assetCountWorld) finish(count, want string) *AssetCountView {
	w.t.Helper()
	got, err := FinishAssetCount(w.tenant, count, "counter")
	if err != nil || got != want {
		w.t.Fatalf("finish: %q %v, want %q", got, err, want)
	}
	view, err := GetAssetCount(w.tenant, count, "counter")
	if err != nil {
		w.t.Fatal(err)
	}
	return view
}

func (w assetCountWorld) field(id, name string) string {
	var v string
	db.DB.QueryRow("SELECT COALESCE(data->>$2, '') FROM "+w.schema+".documents WHERE id = $1", id, name).Scan(&v)
	return v
}

func countFinding(view *AssetCountView, kind, asset string) *AssetCountFinding {
	for i := range view.Findings {
		if view.Findings[i].Kind == kind && view.Findings[i].Asset == asset {
			return &view.Findings[i]
		}
	}
	return nil
}

func TestAssetCountFindsAndSettlesDifferences(t *testing.T) {
	w := newAssetCountWorld(t)
	good, moved, lost, late := w.asset("Capitalised", nil), w.asset("Capitalised", nil), w.asset("Capitalised", nil), w.asset("Capitalised", nil)
	foreign := w.asset("Capitalised", map[string]interface{}{"location": w.other})
	w.asset("Disposed", nil) // never expected
	arriving := w.asset("Capitalised", map[string]interface{}{"location": w.other})
	count := w.start()
	if _, err := StartAssetCount(w.tenant, w.loc, "counter", "system"); err == nil {
		t.Fatal("a second open count was allowed")
	} else {
		wantTagCode(t, "second count", err, "ASSET-1736")
	}

	// Blind: the answer to a scan never says it is not from here.
	row, err := ScanAssetCount(w.tenant, count, w.tag(foreign), "counter", "system")
	if err != nil || !row.Known || row.Again {
		t.Fatalf("foreign scan: %+v %v", row, err)
	}
	w.scan(count, good, "STRAY-"+w.run)
	if row, err := ScanAssetCount(w.tenant, count, good, "counter", "system"); err != nil || !row.Again {
		t.Fatalf("double beep: %+v %v", row, err)
	}
	view, err := GetAssetCount(w.tenant, count, "counter")
	if err != nil || len(view.Scans) != 3 || len(view.Findings) != 0 || view.Open != 0 {
		t.Fatalf("while counting: %+v %v", view, err)
	}
	if view, _ := GetAssetCount(w.tenant, count, "someone"); len(view.Scans) != 0 {
		t.Errorf("another counter's scans were shown: %+v", view.Scans)
	}
	// One that comes in after the start is not missing.
	if err := TransferAsset(w.tenant, arriving, w.loc, "", "tester"); err != nil {
		t.Fatal(err)
	}

	view = w.finish(count, countSecond)
	for _, id := range []string{moved, lost, late} {
		if countFinding(view, findMissing, id) == nil {
			t.Errorf("%s is not missing: %+v", id, view.Findings)
		}
	}
	if countFinding(view, findMissing, good) != nil || countFinding(view, findMissing, arriving) != nil || countFinding(view, findDuplicate, good) != nil {
		t.Errorf("a counted, arriving or double-beeped asset is a difference: %+v", view.Findings)
	}
	if countFinding(view, findFound, foreign) == nil || countFinding(view, findFound, "") == nil || len(view.Findings) != 5 {
		t.Errorf("found: %+v", view.Findings)
	}
	_, err = DisposeAssetWithProceeds(w.tenant, lost, "Scrap", 0, "")
	wantTagCode(t, "dispose while counted again", err, "ASSET-1737")

	w.scan(count, late)
	view = w.finish(count, countInvestigating)
	if f := countFinding(view, findMissing, late); f == nil || f.State != findingCleared || view.Open != 4 {
		t.Fatalf("second count: open %d, %+v", view.Open, view.Findings)
	}
	if _, err := ScanAssetCount(w.tenant, count, good, "counter", "system"); err == nil {
		t.Error("a scan was taken after the count")
	}

	decide := func(kind, asset, outcome, note, to, by string) (string, error) {
		return DecideAssetCount(w.tenant, count, countFinding(view, kind, asset).Key, outcome, note, to, by)
	}
	_, err = decide(findMissing, lost, outcomeLost, "Not seen since June", "", "counter")
	wantTagCode(t, "a counter confirms the loss", err, "ASSET-1742")
	_, err = decide(findMissing, lost, outcomeLost, "", "", "manager")
	wantTagCode(t, "loss without a note", err, "ASSET-1741")
	_, err = decide(findMissing, moved, outcomeMoved, "", "", "manager")
	wantTagCode(t, "moved without a place", err, "ASSET-1741")
	_, err = decide(findMissing, moved, outcomeMovedHere, "", "", "manager")
	wantTagCode(t, "an answer to another question", err, "ASSET-1741")
	if CancelAssetCount(w.tenant, count, "why not", "manager") == nil {
		t.Error("a count under investigation was cancelled")
	}
	for _, d := range []struct{ kind, asset, outcome, note, to, status string }{
		{findMissing, lost, outcomeLost, "Not seen since June", "", countInvestigating},
		{findMissing, moved, outcomeMoved, "", w.other, countInvestigating},
		{findFound, foreign, outcomeMovedHere, "", "", countInvestigating},
		{findFound, "", outcomeToAdd, "", "", countClosed},
	} {
		if status, err := decide(d.kind, d.asset, d.outcome, d.note, d.to, "manager"); err != nil || status != d.status {
			t.Fatalf("%s %s: %q %v", d.kind, d.outcome, status, err)
		}
	}
	if w.field(moved, "location") != w.other || w.field(foreign, "location") != w.loc || w.field(foreign, "located_at") == "" {
		t.Errorf("places: %s, %s at %q", w.field(moved, "location"), w.field(foreign, "location"), w.field(foreign, "located_at"))
	}
	// The count posts nothing: the loss is booked by disposing of the asset.
	var posted int
	db.DB.QueryRow("SELECT COUNT(*) FROM "+w.schema+".gl_postings WHERE document_id = $1", lost).Scan(&posted)
	if posted != 0 || w.field(lost, "location") != w.loc {
		t.Errorf("the count itself wrote the asset off: %d postings", posted)
	}
	if err := assetUnderInvestigation(w.schema, lost); err != nil {
		t.Errorf("a decided loss still cannot be disposed of: %v", err)
	}
}

func TestAssetCountClosesWhenAllMatch(t *testing.T) {
	w := newAssetCountWorld(t)
	a := w.asset("Capitalised", nil)
	count := w.start()
	w.scan(count, w.tag(a))
	if view := w.finish(count, countClosed); len(view.Findings) != 0 {
		t.Errorf("findings: %+v", view.Findings)
	}
	again := w.start()
	if err := CancelAssetCount(w.tenant, again, " ", "counter"); err == nil {
		t.Error("cancelled without a reason")
	}
	if err := CancelAssetCount(w.tenant, again, "wrong place", "counter"); err != nil {
		t.Fatal(err)
	}
	rows, err := AssetCounts(w.tenant, func(d map[string]interface{}) bool { return strField(d, "location") == w.loc })
	if err != nil || len(rows) != 2 || rows[0].Status != countCancelled || rows[1].Status != countClosed || rows[0].Code == rows[0].ID {
		t.Fatalf("list: %+v %v", rows, err)
	}
}

func TestAssetCountRefusesUnclearCodes(t *testing.T) {
	w := newAssetCountWorld(t)
	serial := "SR-" + w.run
	a := w.asset("Capitalised", map[string]interface{}{"serial_number": serial})
	w.asset("Capitalised", map[string]interface{}{"serial_number": serial})
	item := w.item(nil)
	count := w.start()
	_, err := ScanAssetCount(w.tenant, count, serial, "counter", "system")
	wantTagCode(t, "a serial two assets share", err, "ASSET-1739")
	_, err = ScanAssetCount(w.tenant, count, item, "counter", "system")
	wantTagCode(t, "an item's code", err, "ASSET-1738")
	_, err = ScanAssetCount(w.tenant, "no-such-count", a, "counter", "system")
	wantTagCode(t, "no count", err, "ASSET-1740")
}

func TestAssetCountTwoLabelsOnOneNumber(t *testing.T) {
	w := newAssetCountWorld(t)
	a := w.asset("Capitalised", nil)
	count := w.start()
	w.scan(count, a)
	if row, err := ScanAssetCount(w.tenant, count, a, "helper", "system"); err != nil || !row.Again {
		t.Fatalf("second person: %+v %v", row, err)
	}
	if view := w.finish(count, countSecond); countFinding(view, findDuplicate, a) == nil || view.Open != 1 {
		t.Fatalf("duplicate: %+v", view.Findings)
	}
	w.scan(count, a)
	w.finish(count, countClosed) // only one there on the second look
}

func TestAssetCountOneOpenPerPlaceUnderRace(t *testing.T) {
	w := newAssetCountWorld(t)
	var wg sync.WaitGroup
	won := make(chan string, 6)
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if id, err := StartAssetCount(w.tenant, w.loc, "counter", "system"); err == nil {
				won <- id
			}
		}()
	}
	wg.Wait()
	close(won)
	if len(won) != 1 {
		t.Fatalf("%d counts opened at one place", len(won))
	}
}

func TestAssetPlaceIsStampedOnAFormEdit(t *testing.T) {
	w := newAssetCountWorld(t)
	a := w.asset("Capitalised", nil)
	edit := map[string]interface{}{"location": w.other, "located_at": "typed"}
	KeepEngineOnlyFields(w.tenant, "Asset", a, edit)
	if at, _ := edit["located_at"].(string); len(at) != len("2026-12-25T00:00:00.000000") {
		t.Errorf("a new place was not stamped: %v", edit)
	}
	same := map[string]interface{}{"location": w.loc, "located_at": "typed"}
	KeepEngineOnlyFields(w.tenant, "Asset", a, same)
	if _, ok := same["located_at"]; ok {
		t.Errorf("a typed stamp was kept: %v", same)
	}
}

func TestLeaverAssetsHoldFinalPay(t *testing.T) {
	w := newAssetCountWorld(t)
	was := GetSettingBool(w.tenant, SettingExitClearanceRequired)
	_ = SetSetting(w.tenant, SettingExitClearanceRequired, "true", "test")
	t.Cleanup(func() { _ = SetSetting(w.tenant, SettingExitClearanceRequired, fmt.Sprint(was), "test") })
	emp, code := w.id("EMP"), w.id("ECODE")
	// date_of_exit is the form's own field, which this check used to miss.
	w.doc(emp, "Employee", "Active", map[string]interface{}{"code": code, "name": "Leaver", "status": "Active", "location": w.loc,
		"date_of_exit": time.Now().AddDate(0, 0, -2).Format("2006-01-02")})
	laptop := w.asset("Capitalised", map[string]interface{}{"custodian": code})
	w.asset("Disposed", map[string]interface{}{"custodian": code})
	list := w.id("OFF")
	w.doc(list, "OnboardingChecklist", "Completed", map[string]interface{}{"employee_id": emp, "checklist_type": "Offboarding", "status": "Completed"})

	held, err := ExitAssets(w.tenant, list, SessionScope{Role: RoleSuperAdmin, UserID: "admin"})
	if err != nil || len(held) != 1 || held[0].ID != laptop {
		t.Fatalf("held: %+v %v", held, err)
	}
	wantTagCode(t, "final pay", CheckExitClearance(w.tenant, emp), "HR-1721")
	if err := TransferAsset(w.tenant, laptop, w.loc, "", "tester"); err != nil {
		t.Fatal(err)
	}
	if err := CheckExitClearance(w.tenant, emp); err != nil {
		t.Errorf("after the hand-back: %v", err)
	}
}

func TestEmployeeDatesReadBothNames(t *testing.T) {
	form := map[string]interface{}{"date_of_joining": "2026-01-02", "date_of_exit": "2026-03-04"}
	older := map[string]interface{}{"joining_date": "2026-01-02", "exit_date": "2026-03-04"}
	for _, e := range []map[string]interface{}{form, older} {
		if employeeJoinDate(e) != "2026-01-02" || employeeExitDate(e) != "2026-03-04" {
			t.Errorf("dates of %v: %q %q", e, employeeJoinDate(e), employeeExitDate(e))
		}
	}
}
