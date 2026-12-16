// Handlers for workflows: list, help, check while writing, save, try, the log, and a task's Done (556.6).

package server

import (
	"net/http"
	"strconv"

	"wholeops_erp/engines"
)

// workflowGate lets a person through who may do action on workflows. An
// extension's token never may: a workflow can send records out.
func workflowGate(w http.ResponseWriter, r *http.Request, action string) (tenantID, userID, role string, ok bool) {
	if healExtensionRefused(w, r) {
		return "", "", "", false
	}
	tenantID, userID, ok = pimDataGate(w, r, action, engines.WorkflowDoctype)
	return tenantID, userID, r.Header.Get("Resolved-Role"), ok
}

// handleWorkflows lists the workflows.
func handleWorkflows(w http.ResponseWriter, r *http.Request) {
	tenantID, _, _, ok := workflowGate(w, r, "read")
	if !ok {
		return
	}
	flows, err := engines.ListWorkflows(tenantID)
	if err != nil {
		writeEngineError(w, r, err, http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"workflows": flows})
}

// handleWorkflowHelp is what a workflow may be: the record types and the
// ready-made ones, or with ?doctype= the fields of one type.
func handleWorkflowHelp(w http.ResponseWriter, r *http.Request) {
	tenantID, userID, role, ok := workflowGate(w, r, "read")
	if !ok {
		return
	}
	help, err := engines.LoadWorkflowHelp(tenantID, userID, role, r.URL.Query().Get("doctype"))
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	writeJSON(w, http.StatusOK, help)
}

// handleWorkflowCheck reads a workflow being written. It sends nothing.
func handleWorkflowCheck(w http.ResponseWriter, r *http.Request) {
	tenantID, userID, role, ok := workflowGate(w, r, "read")
	if !ok {
		return
	}
	var flow engines.Workflow
	if !pimDecodeBody(w, r, &flow) {
		return
	}
	check, err := engines.CheckWorkflow(r.Context(), tenantID, userID, role, flow)
	if err != nil {
		writeEngineError(w, r, err, http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, check)
}

// handleWorkflowSave saves a new or changed workflow.
func handleWorkflowSave(w http.ResponseWriter, r *http.Request) {
	var flow engines.Workflow
	if !pimDecodeBody(w, r, &flow) {
		return
	}
	action := "create"
	if flow.Code != "" {
		action = "update"
	}
	tenantID, userID, role, ok := workflowGate(w, r, action)
	if !ok {
		return
	}
	saved, err := engines.SaveWorkflow(tenantID, userID, role, flow)
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

// handleWorkflowTry does a workflow once, now.
func handleWorkflowTry(w http.ResponseWriter, r *http.Request) {
	tenantID, userID, role, ok := workflowGate(w, r, "update")
	if !ok {
		return
	}
	id, err := engines.TryWorkflow(r.Context(), tenantID, userID, role, r.PathValue("code"))
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"run": id})
}

// handleWorkflowRuns is the log, newest first.
func handleWorkflowRuns(w http.ResponseWriter, r *http.Request) {
	tenantID, _, _, ok := workflowGate(w, r, "read")
	if !ok {
		return
	}
	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit < 1 || limit > 500 {
		limit = 200
	}
	runs, err := engines.ListWorkflowRuns(tenantID, r.URL.Query().Get("workflow"), limit)
	if err != nil {
		writeEngineError(w, r, err, http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"runs": runs})
}

// handleWorkflowRunRetry tries a run again, or lets a held one go.
func handleWorkflowRunRetry(w http.ResponseWriter, r *http.Request) {
	tenantID, userID, _, ok := workflowGate(w, r, "update")
	if !ok {
		return
	}
	if err := engines.RetryWorkflowRun(r.Context(), tenantID, userID, r.PathValue("id")); err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "Waiting"})
}

// handleWorkflowTaskDone closes a task. It needs no grant on workflows: the
// engine checks the task is for this person's role and store.
func handleWorkflowTaskDone(w http.ResponseWriter, r *http.Request) {
	if healExtensionRefused(w, r) {
		return
	}
	if err := engines.FinishWorkflowTask(r.Header.Get("Resolved-Tenant-ID"), r.Header.Get("Resolved-User-ID"), r.Header.Get("Resolved-Role"), r.PathValue("id")); err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "Done"})
}
