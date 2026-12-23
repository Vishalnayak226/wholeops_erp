package engines

import (
	"errors"
	"testing"

	"wholeops_erp/db"
)

// Ask 639.4: a long sticker run keeps how far it got, so Resume starts at the
// next label. Progress only grows (a late or repeated report never sends a
// run back), a run is Done at its last label and leaves the Unfinished list,
// a discarded run is never listed again, and only its own user sees or moves it.
func TestStickerRunProgress(t *testing.T) {
	spInitDB()
	schema, err := db.GetTenantSchema("default")
	if err != nil {
		t.Fatalf("schema: %v", err)
	}
	drop := func() {
		if _, err := db.DB.Exec(`DELETE FROM ` + schema + `.sticker_print_runs WHERE request_key LIKE 'TEST639-RUN-%'`); err != nil {
			t.Fatalf("cleanup: %v", err)
		}
	}
	drop()
	t.Cleanup(drop)
	const me, other = "TEST639-USER", "TEST639-OTHER"
	open := func(user string) map[string]StickerRun {
		runs, err := OpenStickerRuns("default", user)
		if err != nil {
			t.Fatalf("open runs: %v", err)
		}
		out := map[string]StickerRun{}
		for _, r := range runs {
			out[r.RequestKey] = r
		}
		return out
	}
	save := func(user, key string, done int) (StickerRun, error) {
		return SaveStickerRunProgress("default", user, StickerRunProgress{RequestKey: key, Title: "MRP change MRP-1", PrinterCode: "P1",
			Request: []byte(`{"source_doctype":"MRPChange","source_doc_id":"MRP-1"}`), Total: 10000, Done: done})
	}

	run := "TEST639-RUN-A"
	if r, err := save(me, run, 0); err != nil || r.Status != "Printing" || r.Done != 0 || r.Total != 10000 {
		t.Fatalf("start: %+v %v", r, err)
	}
	for _, done := range []int{25, 2500, 2475} { // the 2475 report came late
		if _, err := save(me, run, done); err != nil {
			t.Fatalf("progress %d: %v", done, err)
		}
	}
	r, ok := open(me)[run]
	if !ok || r.Done != 2500 || string(r.Request) == "" || r.Title != "MRP change MRP-1" {
		t.Fatalf("unfinished run = %+v (listed %v), want 2500 of 10000 with its request", r, ok)
	}
	if _, ok := open(other)[run]; ok {
		t.Errorf("another user sees the run")
	}
	var ve *ValidationError
	if _, err := save(other, run, 9000); !errors.As(err, &ve) {
		t.Errorf("another user moved the run: %v", err)
	}
	if _, err := save(me, run, 10001); !errors.As(err, &ve) {
		t.Errorf("more labels than the run has: %v", err)
	}
	if err := DiscardStickerRun("default", other, run); err == nil {
		t.Errorf("another user discarded the run")
	}

	if r, err := save(me, run, 10000); err != nil || r.Status != "Done" {
		t.Fatalf("finish: %+v %v", r, err)
	}
	if _, ok := open(me)[run]; ok {
		t.Errorf("a finished run is still Unfinished")
	}
	if r, err := save(me, run, 10); err != nil || r.Status != "Done" || r.Done != 10000 {
		t.Errorf("a late report reopened a finished run: %+v %v", r, err)
	}

	gone := "TEST639-RUN-B"
	if _, err := save(me, gone, 300); err != nil {
		t.Fatalf("second run: %v", err)
	}
	if err := DiscardStickerRun("default", me, gone); err != nil {
		t.Fatalf("discard: %v", err)
	}
	if _, ok := open(me)[gone]; ok {
		t.Errorf("a discarded run is still listed")
	}
	if r, err := save(me, gone, 400); err != nil || r.Status != "Discarded" {
		t.Errorf("a report after Discard brought the run back: %+v %v", r, err)
	}
	if err := DiscardStickerRun("default", me, gone); err == nil {
		t.Errorf("discarding twice did not say so")
	}
}
