// Handlers for PIM value rules: list, help, check while writing, save, approve, run and undo (556.5).

package server

import (
	"net/http"

	"wholeops_erp/engines"
)

// handlePIMValueRules lists the rules.
func handlePIMValueRules(w http.ResponseWriter, r *http.Request) {
	tenantID, userID, ok := pimDataGate(w, r, "read", engines.PIMValueRuleDoctype)
	if !ok {
		return
	}
	rules, err := engines.ListValueRules(tenantID, r.Header.Get("Resolved-Role"), userID)
	if err != nil {
		writeEngineError(w, r, err, http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"rules": rules})
}

// handlePIMValueRuleHelp is what a rule may read, fill and do.
func handlePIMValueRuleHelp(w http.ResponseWriter, r *http.Request) {
	tenantID, _, ok := pimDataGate(w, r, "read", engines.PIMValueRuleDoctype)
	if !ok {
		return
	}
	help, err := engines.ValueRuleHelp(tenantID, r.Header.Get("Resolved-Role"))
	if err != nil {
		writeEngineError(w, r, err, http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, help)
}

// handlePIMValueRuleCheck tries a rule on real items; it writes nothing. The
// preview shows item values, so it asks for what reading an item asks for.
func handlePIMValueRuleCheck(w http.ResponseWriter, r *http.Request) {
	tenantID, _, ok := pimDataGate(w, r, "read", engines.PIMValueRuleDoctype, "Item", "ProductAttributeValue")
	if !ok {
		return
	}
	var req struct {
		Rule engines.ValueRule `json:"rule"`
		Item string            `json:"item"`
	}
	if !pimDecodeBody(w, r, &req) {
		return
	}
	check, err := engines.CheckValueRule(tenantID, r.Header.Get("Resolved-Role"), req.Rule, req.Item)
	if err != nil {
		writeEngineError(w, r, err, http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, check)
}

// handlePIMValueRuleSave saves a new or changed rule.
func handlePIMValueRuleSave(w http.ResponseWriter, r *http.Request) {
	var rule engines.ValueRule
	if !pimDecodeBody(w, r, &rule) {
		return
	}
	action := "create"
	if rule.Code != "" {
		action = "update"
	}
	tenantID, userID, ok := pimDataGate(w, r, action, engines.PIMValueRuleDoctype)
	if !ok {
		return
	}
	saved, err := engines.SaveValueRule(tenantID, userID, r.Header.Get("Resolved-Role"), rule)
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

// handlePIMValueRuleApprove lets a waiting rule run.
func handlePIMValueRuleApprove(w http.ResponseWriter, r *http.Request) {
	tenantID, userID, ok := pimDataGate(w, r, "read", engines.PIMValueRuleDoctype)
	if !ok {
		return
	}
	if err := engines.ApproveValueRule(tenantID, userID, r.Header.Get("Resolved-Role"), r.PathValue("code")); err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "Active"})
}

// handlePIMValueRuleRun queues one rule, or every active one, over all items.
func handlePIMValueRuleRun(w http.ResponseWriter, r *http.Request) {
	tenantID, userID, ok := pimDataGate(w, r, "update", engines.PIMValueRuleDoctype)
	if !ok {
		return
	}
	jobID, err := engines.StartValueRuleRun(r.Context(), tenantID, userID, r.Header.Get("Resolved-Role"), r.PathValue("code"))
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"job_id": jobID})
}

// handlePIMValueRuleUndo queues putting back what a rule replaced.
func handlePIMValueRuleUndo(w http.ResponseWriter, r *http.Request) {
	tenantID, userID, ok := pimDataGate(w, r, "update", engines.PIMValueRuleDoctype)
	if !ok {
		return
	}
	jobID, err := engines.StartValueRuleUndo(r.Context(), tenantID, userID, r.Header.Get("Resolved-Role"), r.PathValue("code"))
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"job_id": jobID})
}
