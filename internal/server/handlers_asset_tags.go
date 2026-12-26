// Asset tags and Asset Lookup over HTTP (646.12, engines/asset_tags.go).

package server

import (
	"encoding/json"
	"net/http"

	"wholeops_erp/engines"
)

// handleAssetLookup answers GET /api/v1/assets/lookup?code= with everything the
// code stands for; an empty list when nothing matches.
func handleAssetLookup(w http.ResponseWriter, r *http.Request) {
	found, err := engines.AssetLookup(r.Header.Get("Resolved-Tenant-ID"), r.URL.Query().Get("code"))
	if err != nil {
		writeEngineError(w, r, err, http.StatusInternalServerError)
		return
	}
	_ = json.NewEncoder(w).Encode(found)
}

// handleAssetTags answers POST /api/v1/assets/tags: the labels to print for
// {"ids": [...]}, or for every asset without a tag when ids is empty.
func handleAssetTags(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs []string `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Send the assets to tag")
		return
	}
	labels, err := engines.AssetTags(r.Header.Get("Resolved-Tenant-ID"), req.IDs, r.Header.Get("Resolved-Username"))
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(labels)
}

// handleRetagAsset answers POST /api/v1/assets/{id}/retag {"reason": "..."}.
func handleRetagAsset(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Field 'reason' is required")
		return
	}
	label, err := engines.RetagAsset(r.Header.Get("Resolved-Tenant-ID"), r.PathValue("id"), req.Reason, r.Header.Get("Resolved-Username"))
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(label)
}
