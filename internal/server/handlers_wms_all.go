// server: warehouse work done for the whole list in one press - putaway, refill and counts.

package server

import (
	"encoding/json"
	"net/http"

	"wholeops_erp/engines"
)

// Items 562.4 to 562.6. Each press runs the single action for every line, so
// the same refusals apply; the answer names each line left alone and why.

// handlePutawayPlan is the waiting list with the bins each line should go to.
func handlePutawayPlan(w http.ResponseWriter, r *http.Request) {
	location := r.URL.Query().Get("location")
	if !rfqAllowed(w, r, "ASN", "read") || !requireStoreInScope(w, r, "Bin", location) {
		return
	}
	tenantID := r.Header.Get("Resolved-Tenant-ID")
	work, err := engines.InboundWork(tenantID, location)
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	waiting := work.Putaway
	if stores, cut := hrStores(r); cut {
		mine := map[string]bool{}
		for _, s := range stores {
			mine[s] = true
		}
		kept := waiting[:0]
		for _, p := range waiting {
			if mine[p.Location] {
				kept = append(kept, p)
			}
		}
		waiting = kept
	}
	lines, err := engines.PlanPutaway(tenantID, waiting)
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"has_bins": work.HasBins, "putaway": lines})
}

// handlePutAllAway puts the lines of the plan where it says.
func handlePutAllAway(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Lines   []engines.PutawayLine `json:"lines"`
		StartAt string                `json:"start_at"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Lines) == 0 {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Nothing to put away.")
		return
	}
	checked := map[string]bool{}
	for _, l := range req.Lines {
		if l.Location == "" {
			writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Every line needs its location.")
			return
		}
		if checked[l.Location] {
			continue
		}
		checked[l.Location] = true
		if !requireStoreInScope(w, r, "Bin", l.Location) {
			return
		}
	}
	out, err := engines.PutAllAway(r.Context(), r.Header.Get("Resolved-Tenant-ID"), req.Lines, req.StartAt, r.Header.Get("Resolved-User-ID"))
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(out)
}

// handleRefillAllBins makes every replenishment move of a location.
func handleRefillAllBins(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Location string `json:"location_code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Location == "" {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Field 'location_code' is required")
		return
	}
	if !requireStoreInScope(w, r, "Bin", req.Location) {
		return
	}
	out, err := engines.RefillAllBins(r.Context(), r.Header.Get("Resolved-Tenant-ID"), req.Location, r.Header.Get("Resolved-User-ID"))
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(out)
}

// handleStartCountSheet puts items on a count sheet, new or open.
func handleStartCountSheet(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Session  string   `json:"count_session"`
		Location string   `json:"location"`
		Skus     []string `json:"skus"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Invalid request body")
		return
	}
	if !requireCreate(w, r, "CycleCountLine") || !requireStoreInScope(w, r, "CycleCountLine", req.Location) ||
		!requireRecordInScope(w, r, engines.CycleCountSessionScope, req.Session, "count") {
		return
	}
	session, added, err := engines.StartCountSheet(r.Header.Get("Resolved-Tenant-ID"), req.Session, req.Location, req.Skus, r.Header.Get("Resolved-User-ID"))
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"count_session": session, "added": added})
}

// handleSaveCountSheet keeps the typed quantities and compares them.
func handleSaveCountSheet(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Session string                `json:"count_session"`
		Counts  []engines.CountedLine `json:"counts"`
		Reason  string                `json:"reason_code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Session == "" {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Field 'count_session' is required")
		return
	}
	if !requireCreate(w, r, "CycleCountLine") || !requireRecordInScope(w, r, engines.CycleCountSessionScope, req.Session, "count") {
		return
	}
	res, err := engines.SaveCountSheet(r.Header.Get("Resolved-Tenant-ID"), req.Session, req.Counts, req.Reason, r.Header.Get("Resolved-User-ID"), r.Header.Get("Resolved-Role"))
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(res)
}

// handlePostApprovedCounts sets the reason on the differences that have none,
// when one is given, and posts every approved one.
func handlePostApprovedCounts(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Session string `json:"count_session"`
		Reason  string `json:"reason_code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Session == "" {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Field 'count_session' is required")
		return
	}
	if !requireCreate(w, r, "CycleCountLine") || !requireRecordInScope(w, r, engines.CycleCountSessionScope, req.Session, "post") {
		return
	}
	tenantID, userID := r.Header.Get("Resolved-Tenant-ID"), r.Header.Get("Resolved-User-ID")
	if req.Reason != "" {
		if _, err := engines.SetCountReasonForAll(tenantID, req.Session, req.Reason, userID); err != nil {
			writeEngineError(w, r, err, http.StatusUnprocessableEntity)
			return
		}
	}
	out, err := engines.PostApprovedCounts(r.Context(), tenantID, req.Session, userID)
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(out)
}
