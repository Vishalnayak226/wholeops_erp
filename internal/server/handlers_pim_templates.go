// Handlers for writing PIM templates: what a column may use, trying one, reading a file's headings,
// the ready templates and the property map (573).

package server

import (
	"io"
	"net/http"
	"strings"

	"wholeops_erp/engines"
)

// templateSide is export or import, and the doctype it is kept as.
func templateSide(s string) (side, doctype string) {
	if s == "import" {
		return "import", "PIMImportTemplate"
	}
	return "export", "PIMExportTemplate"
}

// handlePIMTemplateHelp is what a template's columns may read, fill and do.
func handlePIMTemplateHelp(w http.ResponseWriter, r *http.Request) {
	side, doctype := templateSide(r.URL.Query().Get("side"))
	tenantID, _, ok := pimDataGate(w, r, "read", doctype)
	if !ok {
		return
	}
	role := r.Header.Get("Resolved-Role")
	var help *engines.TemplateHelp
	var err error
	if side == "import" {
		fills := strings.TrimSpace(r.URL.Query().Get("doctype"))
		if fills == "" {
			fills = "Item"
		}
		help, err = engines.ImportTemplateHelp(tenantID, role, fills)
	} else {
		help, err = engines.ExportTemplateHelp(tenantID, role, strings.TrimSpace(r.URL.Query().Get("channel")))
	}
	if err != nil {
		writeEngineError(w, r, err, http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, help)
}

// handlePIMTemplateCheck tries a template on real items, or on the top of a
// file; it writes nothing. The answer shows item values, so an export asks for
// what reading an item asks for.
func handlePIMTemplateCheck(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Side     string                           `json:"side"`
		Channel  string                           `json:"channel"`
		Item     string                           `json:"item"`
		Columns  []engines.PIMExportColumn        `json:"columns"`
		Mappings []engines.PIMImportColumnMapping `json:"mappings"`
		File     engines.TemplateFile             `json:"file"`
	}
	if !pimDecodeBody(w, r, &req) {
		return
	}
	side, doctype := templateSide(req.Side)
	needs := []string{doctype}
	if side == "export" {
		needs = append(needs, "Item", "ProductAttributeValue")
	}
	tenantID, _, ok := pimDataGate(w, r, "read", needs...)
	if !ok {
		return
	}
	var check *engines.TemplateCheck
	var err error
	if side == "import" {
		check, err = engines.CheckImportTemplate(tenantID, req.Mappings, req.File)
	} else {
		check, err = engines.CheckExportTemplate(tenantID, r.Header.Get("Resolved-Role"), strings.TrimSpace(req.Channel), req.Columns, req.Item)
	}
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	writeJSON(w, http.StatusOK, check)
}

// handlePIMTemplateFile reads a file's headings and first rows, and writes
// what each heading tells. Nothing is kept.
func handlePIMTemplateFile(w http.ResponseWriter, r *http.Request) {
	side, doctype := templateSide(r.URL.Query().Get("side"))
	tenantID, _, ok := pimDataGate(w, r, "read", doctype)
	if !ok {
		return
	}
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		writeAPIError(w, r, "GLOBAL-0007", "")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Choose a file.")
		return
	}
	defer file.Close()
	body, err := io.ReadAll(io.LimitReader(file, 20<<20))
	if err != nil {
		writeAPIError(w, r, "GLOBAL-0007", "")
		return
	}
	top, err := engines.ReadTemplateFile(r.Context(), tenantID, header.Filename, body)
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	columns, err := engines.SuggestTemplateColumns(tenantID, r.Header.Get("Resolved-Role"), side, strings.TrimSpace(r.URL.Query().Get("channel")), top.Headers)
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"file": top, "columns": columns})
}

// handlePIMReadyTemplates lists the ready templates of one side.
func handlePIMReadyTemplates(w http.ResponseWriter, r *http.Request) {
	side, doctype := templateSide(r.URL.Query().Get("side"))
	tenantID, _, ok := pimDataGate(w, r, "read", doctype)
	if !ok {
		return
	}
	list, err := engines.ReadyTemplates(tenantID, side)
	if err != nil {
		writeEngineError(w, r, err, http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"templates": list})
}

// handlePIMReadyTemplate writes one ready template in the business's own
// names. It is only looked at: saving it is the template page's Save.
func handlePIMReadyTemplate(w http.ResponseWriter, r *http.Request) {
	_, doctype := templateSide(r.URL.Query().Get("side"))
	tenantID, _, ok := pimDataGate(w, r, "read", doctype)
	if !ok {
		return
	}
	t, err := engines.OpenReadyTemplate(tenantID, r.Header.Get("Resolved-Role"), r.PathValue("code"), r.URL.Query().Get("site"))
	if err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// handlePIMPropertyMap is every property, what fills it and where it goes.
// Links of a kind the role may not read are left out.
func handlePIMPropertyMap(w http.ResponseWriter, r *http.Request) {
	tenantID, _, ok := pimDataGate(w, r, "read", "Item", "ProductAttributeDef")
	if !ok {
		return
	}
	role := r.Header.Get("Resolved-Role")
	show := map[string]bool{}
	for kind, doctype := range engines.PropertyMapDoctypes() {
		allowed, err := checkPermission(tenantID, role, doctype, "read")
		if err != nil {
			writeAPIErrorGeneric(w, r, http.StatusInternalServerError, err.Error())
			return
		}
		show[kind] = allowed
	}
	m, err := engines.ReadPropertyMap(tenantID, role, show)
	if err != nil {
		writeEngineError(w, r, err, http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, m)
}
