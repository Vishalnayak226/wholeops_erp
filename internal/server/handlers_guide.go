// server: Guide's own routes - why a record is stuck, the live guides and the client's words, and what Guide learned (ask 648).

package server

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"

	"wholeops_erp/engines"
)

const guideNotFound = "No record with that number that you can open."

// handleGuideWhy answers GET /api/v1/guide/why?doctype=&id=. The record's own
// read decides whether this person may see it, exactly as when it is opened,
// so a record they cannot open and one that does not exist look the same.
func handleGuideWhy(w http.ResponseWriter, r *http.Request) {
	doctype, id := strings.TrimSpace(r.URL.Query().Get("doctype")), strings.TrimSpace(r.URL.Query().Get("id"))
	tenantID := r.Header.Get("Resolved-Tenant-ID")
	scope := engines.SessionScope{Role: r.Header.Get("Resolved-Role"), UserID: r.Header.Get("Resolved-User-ID"), LocationCode: r.Header.Get("Resolved-Location")}
	var why *engines.GuideWhy
	var err error
	switch {
	case doctype == "Leave" && id == "":
		why, err = engines.ExplainMyLeave(tenantID, scope)
	case doctype == "" || id == "" || len(doctype) > 100 || len(id) > 120:
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Give a record to explain.")
		return
	case !docReadable(r, doctype, id):
		writeAPIErrorGeneric(w, r, http.StatusNotFound, guideNotFound)
		return
	default:
		why, err = engines.ExplainRecord(tenantID, doctype, id, scope)
	}
	if errors.Is(err, sql.ErrNoRows) {
		writeAPIErrorGeneric(w, r, http.StatusNotFound, guideNotFound)
		return
	}
	if err != nil {
		writeEngineError(w, r, err, http.StatusInternalServerError)
		return
	}
	_ = json.NewEncoder(w).Encode(why)
}

var guideCatalog = sync.OnceValues(func() (string, error) {
	tours, err := engines.GuideTours()
	if err != nil {
		return "", err
	}
	b, err := json.Marshal(tours)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:6]), nil
})

// handleGuideCatalog answers GET /api/v1/guide/catalog: the live guides, the
// record types with reasons of their own and the client's words that apply to
// this person today. The browser shows a guide only to someone who has its
// screen; every step still goes through the ERP's own checks.
func handleGuideCatalog(w http.ResponseWriter, r *http.Request) {
	version, err := guideCatalog()
	if err != nil {
		writeAPIErrorGeneric(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	tours, _ := engines.GuideTours()
	words, err := engines.GuideWordsFor(r.Header.Get("Resolved-Tenant-ID"), r.Header.Get("Resolved-Role"), r.Header.Get("Resolved-Location"))
	if err != nil {
		writeEngineError(w, r, err, http.StatusInternalServerError)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"version": version, "tours": tours, "explained": engines.GuideExplained(), "words": words})
}

// handleGuideMeGet answers GET /api/v1/guide/me: this person's own habits and places.
func handleGuideMeGet(w http.ResponseWriter, r *http.Request) {
	mine, err := engines.GuideMe(r.Header.Get("Resolved-Tenant-ID"), r.Header.Get("Resolved-User-ID"), r.Header.Get("Resolved-Role"))
	if err != nil {
		writeEngineError(w, r, err, http.StatusInternalServerError)
		return
	}
	_ = json.NewEncoder(w).Encode(mine)
}

// handleGuideMeSave takes POST /api/v1/guide/me: outcomes, a place in a guide, or both.
func handleGuideMeSave(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Signals []engines.GuideSignal `json:"signals"`
		Key     string                `json:"key"`
		Data    json.RawMessage       `json:"data"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&in); err != nil {
		writeAPIErrorGeneric(w, r, http.StatusBadRequest, "That could not be read.")
		return
	}
	tenantID, userID := r.Header.Get("Resolved-Tenant-ID"), r.Header.Get("Resolved-User-ID")
	if in.Key != "" {
		if err := engines.SaveGuideProgress(tenantID, userID, in.Key, in.Data); err != nil {
			writeEngineError(w, r, err, http.StatusUnprocessableEntity)
			return
		}
	}
	kept, err := engines.RecordGuideSignals(tenantID, userID, r.Header.Get("Resolved-Role"), in.Signals)
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]int{"kept": kept})
}

// handleGuideMeForget takes DELETE /api/v1/guide/me: forget what was learned from this person.
func handleGuideMeForget(w http.ResponseWriter, r *http.Request) {
	if err := engines.ForgetGuide(r.Header.Get("Resolved-Tenant-ID"), r.Header.Get("Resolved-User-ID")); err != nil {
		writeEngineError(w, r, err, http.StatusInternalServerError)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}
