// Asset counts and a leaver's assets over HTTP (646.13, engines/asset_count.go).

package server

import (
	"encoding/json"
	"net/http"

	"wholeops_erp/engines"
)

// assetCountBody reads a count action's body, and holds the action to the
// count's own store.
func assetCountBody(w http.ResponseWriter, r *http.Request, action string, body interface{}) bool {
	if err := json.NewDecoder(r.Body).Decode(body); err != nil {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "The request could not be read")
		return false
	}
	return requireRecordInScope(w, r, engines.AssetCountDoctype, r.PathValue("id"), action)
}

func writeAssetCountResult(w http.ResponseWriter, r *http.Request, result interface{}, err error) {
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(result)
}

// handleAssetCounts answers GET /api/v1/asset-counts for the session's stores.
func handleAssetCounts(w http.ResponseWriter, r *http.Request) {
	tenantID := r.Header.Get("Resolved-Tenant-ID")
	rule, err := sessionReadRule(r, tenantID, engines.AssetCountDoctype)
	if err != nil {
		writeAPIErrorGeneric(w, r, http.StatusInternalServerError, "Failed to resolve the access scope for this session")
		return
	}
	visible := rule.visible
	if rule.seesEveryRow() {
		visible = nil
	}
	counts, err := engines.AssetCounts(tenantID, visible)
	writeAssetCountResult(w, r, counts, err)
}

// handleStartAssetCount answers POST /api/v1/asset-counts {"location": "..."}.
func handleStartAssetCount(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Location string `json:"location"`
	}
	// No count yet, so the body helper's own store check has nothing to hold;
	// the place asked for is checked instead.
	if !assetCountBody(w, r, "start", &req) || !requireStoreInScope(w, r, engines.AssetCountDoctype, req.Location) {
		return
	}
	id, err := engines.StartAssetCount(r.Header.Get("Resolved-Tenant-ID"), req.Location, r.Header.Get("Resolved-Username"), r.Header.Get("Resolved-User-ID"))
	writeAssetCountResult(w, r, map[string]string{"id": id}, err)
}

// handleAssetCount answers GET /api/v1/asset-counts/{id}.
func handleAssetCount(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !requireRecordInScope(w, r, engines.AssetCountDoctype, id, "read") {
		return
	}
	view, err := engines.GetAssetCount(r.Header.Get("Resolved-Tenant-ID"), id, r.Header.Get("Resolved-Username"))
	writeAssetCountResult(w, r, view, err)
}

// handleScanAssetCount answers POST /api/v1/asset-counts/{id}/scan {"code": "..."}.
func handleScanAssetCount(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code string `json:"code"`
	}
	if !assetCountBody(w, r, "count", &req) {
		return
	}
	row, err := engines.ScanAssetCount(r.Header.Get("Resolved-Tenant-ID"), r.PathValue("id"), req.Code, r.Header.Get("Resolved-Username"), r.Header.Get("Resolved-User-ID"))
	writeAssetCountResult(w, r, row, err)
}

// handleFinishAssetCount answers POST /api/v1/asset-counts/{id}/finish.
func handleFinishAssetCount(w http.ResponseWriter, r *http.Request) {
	if !requireRecordInScope(w, r, engines.AssetCountDoctype, r.PathValue("id"), "finish") {
		return
	}
	status, err := engines.FinishAssetCount(r.Header.Get("Resolved-Tenant-ID"), r.PathValue("id"), r.Header.Get("Resolved-Username"))
	writeAssetCountResult(w, r, map[string]string{"status": status}, err)
}

// handleDecideAssetCount answers POST /api/v1/asset-counts/{id}/decide
// {"key", "outcome", "note", "to_location"}.
func handleDecideAssetCount(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Key        string `json:"key"`
		Outcome    string `json:"outcome"`
		Note       string `json:"note"`
		ToLocation string `json:"to_location"`
	}
	if !assetCountBody(w, r, "decide", &req) {
		return
	}
	status, err := engines.DecideAssetCount(r.Header.Get("Resolved-Tenant-ID"), r.PathValue("id"), req.Key, req.Outcome, req.Note, req.ToLocation, r.Header.Get("Resolved-Username"))
	writeAssetCountResult(w, r, map[string]string{"status": status}, err)
}

// handleCancelAssetCount answers POST /api/v1/asset-counts/{id}/cancel {"reason": "..."}.
func handleCancelAssetCount(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Reason string `json:"reason"`
	}
	if !assetCountBody(w, r, "cancel", &req) {
		return
	}
	err := engines.CancelAssetCount(r.Header.Get("Resolved-Tenant-ID"), r.PathValue("id"), req.Reason, r.Header.Get("Resolved-Username"))
	writeAssetCountResult(w, r, map[string]string{"status": "Cancelled"}, err)
}

// handleExitAssets answers GET /api/v1/hr/onboarding/{id}/assets: what the
// leaver on this checklist still holds.
func handleExitAssets(w http.ResponseWriter, r *http.Request) {
	tenantID, role := r.Header.Get("Resolved-Tenant-ID"), r.Header.Get("Resolved-Role")
	allowed, err := checkPermission(tenantID, role, "OnboardingChecklist", "read")
	if err != nil {
		writeAPIErrorGeneric(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	if !allowed {
		writeAPIError(w, r, "GLOBAL-0011", "")
		return
	}
	held, err := engines.ExitAssets(tenantID, r.PathValue("id"), engines.SessionScope{
		Role: role, UserID: r.Header.Get("Resolved-User-ID"), LocationCode: r.Header.Get("Resolved-Location")})
	writeAssetCountResult(w, r, held, err)
}
