// Sticker runs (639.4): how far a long sticker run got, its Unfinished list and Discard, so a run
// resumes where it stopped and never prints twice on its own.

package server

import (
	"encoding/json"
	"net/http"

	"wholeops_erp/engines"
)

// handleSaveStickerRun records a long run's request and how many of its
// labels have gone out; the browser calls it after each part.
func handleSaveStickerRun(w http.ResponseWriter, r *http.Request) {
	var req engines.StickerRunProgress
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Invalid request payload")
		return
	}
	run, err := engines.SaveStickerRunProgress(r.Header.Get("Resolved-Tenant-ID"), r.Header.Get("Resolved-User-ID"), req)
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(run)
}

// handleOpenStickerRuns lists the user's Unfinished runs.
func handleOpenStickerRuns(w http.ResponseWriter, r *http.Request) {
	runs, err := engines.OpenStickerRuns(r.Header.Get("Resolved-Tenant-ID"), r.Header.Get("Resolved-User-ID"))
	if err != nil {
		writeEngineError(w, r, err, http.StatusInternalServerError)
		return
	}
	_ = json.NewEncoder(w).Encode(runs)
}

// handleDiscardStickerRun takes an Unfinished run off the list for good.
func handleDiscardStickerRun(w http.ResponseWriter, r *http.Request) {
	if err := engines.DiscardStickerRun(r.Header.Get("Resolved-Tenant-ID"), r.Header.Get("Resolved-User-ID"), r.PathValue("key")); err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "Discarded"})
}
