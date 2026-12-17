// engines: formulas on the import side - a supplier's columns turned into item fields, colour and
// size, PIM properties and website text.

package engines

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"wholeops_erp/db"
	"wholeops_erp/internal/formula"
)

// 573.2 (owner, 2026-12-17). A column mapping may be a formula over the file's
// own columns: [Style No] & "-" & upper(left([Colour], 2)). What it fills is an
// item field (mrp), a PIM property (property:COLOR), one of the item's design
// options (option:SIZE) or website text (content:title). A template that fills
// more than item fields is written by the product sheet (146.5.4), so every
// check a sheet has is kept.

const (
	fileSource   = "file"
	optionTarget = "option"
)

// importColumn is one mapping ready to run.
type importColumn struct {
	PIMImportColumnMapping
	templateColumn
}

// importTargetParts splits "property:COLOR"; a plain item field has no kind.
func importTargetParts(target string) (kind, key string) {
	target = strings.TrimSpace(target)
	k, rest, found := strings.Cut(target, ":")
	if !found {
		return "", strings.ToLower(target)
	}
	return strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(rest)
}

// importFileColumns is a file's headings as names a formula may read.
func importFileColumns(headers []string) *ruleCatalog {
	c := &ruleCatalog{byName: map[string]ruleSource{}, targets: map[string]RuleField{}}
	for i, h := range headers {
		if h = fileHeading(h); h != "" {
			c.add(RuleField{Name: h, Label: h, Group: "File", Type: "Data", source: ruleSource{fileSource, strconv.Itoa(i)}})
		}
	}
	return c
}

// fileHeading is a heading without Excel's hidden mark and extra spaces.
func fileHeading(h string) string {
	return strings.Join(strings.Fields(strings.TrimPrefix(h, "\ufeff")), " ")
}

// compileImportColumns reads a template's formulas against a file's headings;
// with no headings (a template being saved) only the writing is checked.
func compileImportColumns(mappings []PIMImportColumnMapping, headers []string) ([]importColumn, *TemplateProblem) {
	out := make([]importColumn, len(mappings))
	var c *ruleCatalog
	if headers != nil {
		c = importFileColumns(headers)
	}
	for i, m := range mappings {
		out[i].PIMImportColumnMapping = m
		if strings.TrimSpace(m.Formula) == "" {
			continue
		}
		f, err := formula.Parse(m.Formula)
		if err != nil {
			return nil, &TemplateProblem{Row: i, RuleProblem: *ruleProblem("formula", err)}
		}
		out[i].formula, out[i].sources = f, map[string]ruleSource{}
		if c == nil {
			continue
		}
		for _, n := range f.Names() {
			k := strings.ToLower(fileHeading(n.Name))
			s, ok := c.byName[k]
			if !ok {
				msg := fmt.Sprintf("The file has no column “%s”.", truncateRunes(n.Name, 40))
				if near := formula.Nearest(n.Name, c.names); near != "" {
					msg += fmt.Sprintf(" Did you mean %s?", writtenName(near))
				} else {
					msg += " If it is a text, put it in \"quotes\"."
				}
				return nil, &TemplateProblem{Row: i, RuleProblem: RuleProblem{Part: "formula", Message: msg, Offset: n.Offset, Length: n.Length}}
			}
			out[i].sources[strings.ToLower(n.Name)] = s
		}
	}
	return out, nil
}

// cell is a mapping's value on one row of the file.
func (c *importColumn) cell(tenantID string, at map[string]int, row []string) (string, error) {
	from := func(heading string) string {
		if i, ok := at[strings.ToLower(fileHeading(heading))]; ok && i < len(row) {
			return strings.TrimSpace(row[i])
		}
		return ""
	}
	if c.formula != nil {
		v, err := c.value(func(s ruleSource) (formula.Value, error) {
			if i, err := strconv.Atoi(s.key); err == nil && i < len(row) {
				return formula.TextValue(strings.TrimSpace(row[i])), nil
			}
			return formula.Value{}, nil
		})
		if err != nil || v != "" {
			return v, err
		}
		return c.DefaultValue, nil
	}
	val := from(c.SourceColumn)
	if val == "" {
		val = c.DefaultValue
	}
	if c.TransformRule == "" {
		return val, nil
	}
	return ApplyPIMTransformRuleCtx(c.TransformRule, val, PIMTransformContext{TenantID: tenantID, Lookup: from})
}

func headingPlaces(headers []string) map[string]int {
	at := map[string]int{}
	for i, h := range headers {
		if k := strings.ToLower(fileHeading(h)); k != "" {
			if _, taken := at[k]; !taken {
				at[k] = i
			}
		}
	}
	return at
}

// fillsMoreThanFields says whether a template fills a property, an option or
// website text, which the product sheet writes.
func fillsMoreThanFields(mappings []PIMImportColumnMapping) bool {
	for _, m := range mappings {
		if kind, _ := importTargetParts(m.TargetField); kind != "" {
			return true
		}
	}
	return false
}

// ImportTemplateTargets is what an import of a record type may fill: its
// fields and, for items, their options, properties and website text.
func ImportTemplateTargets(tenantID, role, doctype string) ([]RuleField, error) {
	fields, err := GetDocTypeMeta(tenantID, doctype)
	if err != nil {
		return nil, err
	}
	if fields, err = FilterFieldMetaForRole(tenantID, role, doctype, fields); err != nil {
		return nil, err
	}
	var out []RuleField
	for _, f := range fields {
		switch {
		case f.Fieldtype == "JSONTable" || f.Fieldtype == "JSONMap" || f.Fieldtype == "JSON":
		case containsString(importOwnFields, f.Fieldname):
		default:
			out = append(out, RuleField{Name: f.Fieldname, Label: f.Label, Group: doctype, Type: f.Fieldtype, Target: f.Fieldname})
		}
	}
	if doctype != "Item" {
		return out, nil
	}
	m, err := GetDesignMatrix(tenantID)
	if err != nil {
		return nil, err
	}
	for _, a := range m.Attributes {
		out = append(out, RuleField{Name: a.Code, Label: a.Label, Group: "Design options", Type: a.ValueType, Target: optionTarget + ":" + a.Code})
	}
	c, err := loadRuleCatalog(tenantID, role)
	if err != nil {
		return nil, err
	}
	for _, f := range c.fields {
		if f.source.kind == rulePropertyTarget || f.source.kind == ruleContentTarget {
			out = append(out, f)
		}
	}
	return out, nil
}

// importOwnFields are written by the ERP itself, never by a file.
var importOwnFields = []string{"merged_into", "alias_codes", "variant_option_values", "status"}

// importTargetProblem says why a target cannot be filled; "" when it can.
func importTargetProblem(tenantID, target string) (string, error) {
	kind, key := importTargetParts(target)
	switch kind {
	case ruleContentTarget:
		if containsString(ruleContentFields, key) {
			return "", nil
		}
	case rulePropertyTarget:
		schema, err := db.GetTenantSchema(tenantID)
		if err != nil {
			return "", err
		}
		if _, _, found := attributeDefType(schema, key); found && key != "" {
			return "", nil
		}
	case optionTarget:
		m, err := GetDesignMatrix(tenantID)
		if err != nil {
			return "", err
		}
		for _, a := range m.Attributes {
			if strings.EqualFold(a.Code, key) {
				return "", nil
			}
		}
	}
	return fmt.Sprintf("%q is not something an import can fill", target), nil
}

// readImportFile is a file's rows, from a CSV or the first filled sheet of an
// Excel workbook. above is how many rows stood over the headings.
func readImportFile(ctx context.Context, tenantID string, r io.Reader) (records [][]string, above int, err error) {
	name := ""
	if n, ok := r.(interface{ Name() string }); ok {
		name = n.Name()
	} else if s, ok := r.(*importSourceReader); ok {
		name = s.name
	}
	if !strings.HasSuffix(strings.ToLower(strings.TrimSpace(name)), ".xlsx") {
		records, err = readCSVRecordsContext(ctx, tenantID, r)
		return records, 0, err
	}
	body, err := io.ReadAll(io.LimitReader(r, importWorkbookLimit+1))
	if err != nil {
		return nil, 0, err
	}
	if len(body) > importWorkbookLimit {
		return nil, 0, uploadRefused(UploadWorkbook, "it is larger than 20 MB")
	}
	sheets, err := ReadXLSX(body)
	if err != nil {
		return nil, 0, err
	}
	for _, sh := range sheets {
		for i, row := range sh.Rows {
			filled := 0
			for _, cell := range row {
				if strings.TrimSpace(cell) != "" {
					filled++
				}
			}
			if filled < 2 && len(sh.Rows) > i+1 { // a title over the table
				continue
			}
			width := len(row)
			records = append(records, row)
			for _, line := range sh.Rows[i+1:] {
				if !nonBlankRow(line) {
					continue
				}
				for len(line) < width {
					line = append(line, "")
				}
				records = append(records, line)
			}
			if limit := GetSettingInt(tenantID, "platform.max_import_rows"); limit > 0 && len(records)-1 > limit {
				return nil, 0, &ValidationError{Code: "DATAIM-0189", Message: fmt.Sprintf("uploaded file has more than %d data rows - split it into smaller files and import them separately", limit)}
			}
			if len(records) < 2 {
				return nil, 0, &ValidationError{Code: "DATAIM-0163", Message: "the sheet has headings but no rows"}
			}
			return records, i, nil
		}
	}
	return nil, 0, &ValidationError{Code: "DATAIM-0163", Message: "the workbook has no filled sheet"}
}

const importWorkbookLimit = 20 << 20

// runImportThroughSheet writes a template's rows as a product sheet. Rows that
// cannot go in are named and left out; the rest go in together.
func runImportThroughSheet(ctx context.Context, tenantID string, cols []importColumn, cells [][]string, refused []string, userID, role string, dryRun bool) (*ImportResult, error) {
	has := map[string]bool{}
	for _, c := range cols {
		has[strings.ToLower(strings.TrimSpace(c.TargetField))] = true
	}
	if !has["id"] && !has["code"] {
		return nil, &ValidationError{Code: "GLOBAL-0001", SubFor: "Column Mappings", Message: "the template must fill Code, so each row names its item"}
	}
	head := make([]string, len(cols))
	for i, c := range cols {
		kind, key := importTargetParts(c.TargetField)
		switch kind {
		case rulePropertyTarget:
			head[i] = "attr:" + key
		case ruleContentTarget:
			head[i] = "content:" + ruleContentLanguage + ":" + key
		case optionTarget:
			head[i] = "option:" + key
		default:
			if key == "code" && !has["id"] {
				key = "id"
			}
			head[i] = key
		}
	}
	sheet := func(keep func(i int) bool) (records [][]string, why []string, at []int) {
		records = append(records, head)
		for i, row := range cells {
			if keep(i) {
				records, why, at = append(records, row), append(why, refused[i]), append(at, i)
			}
		}
		return records, why, at
	}
	records, why, _ := sheet(func(int) bool { return true })
	first, err := importSheetRecords(ctx, tenantID, records, why, userID, role, false)
	if err != nil {
		return nil, err
	}
	if len(first.UnknownHeaders) > 0 {
		return nil, &ValidationError{Code: "META-0198", SubFor: "Column Mappings", Message: "the template fills something this business no longer has: " + strings.Join(first.UnknownHeaders, ", ")}
	}
	bad := map[int]bool{}
	for _, e := range first.Errors {
		if e.RowNumber >= 2 {
			bad[e.RowNumber-2] = true
		}
	}
	out := &ImportResult{TotalRows: len(cells), FailedRows: len(bad), SuccessRows: len(cells) - len(bad), Errors: first.Errors, DryRun: dryRun,
		CreatedIDs: first.Items.CreatedIDs, UpdatedIDs: first.Items.UpdatedIDs, Controls: first.Items.Controls, Warnings: first.Items.Warnings}
	// A trial writes a refused row's item before its property or design option
	// refuses it, so the item is not one that will be there.
	for i := range bad {
		for c, h := range head {
			if h == "id" && i < len(cells) && c < len(cells[i]) {
				id := strings.TrimSpace(cells[i][c])
				same := func(x string) bool { return strings.EqualFold(x, id) }
				out.CreatedIDs, out.UpdatedIDs = slices.DeleteFunc(out.CreatedIDs, same), slices.DeleteFunc(out.UpdatedIDs, same)
			}
		}
	}
	if dryRun || out.SuccessRows == 0 {
		return out, nil
	}
	records, why, at := sheet(func(i int) bool { return !bad[i] })
	done, err := importSheetRecords(ctx, tenantID, records, why, userID, role, true)
	if err != nil {
		return nil, err
	}
	if !done.Committed { // a record changed between the two passes
		for _, e := range done.Errors {
			if n := e.RowNumber - 2; n >= 0 && n < len(at) {
				e.RowNumber = at[n] + 2
			}
			out.Errors = append(out.Errors, e)
		}
		out.FailedRows, out.SuccessRows, out.CreatedIDs, out.UpdatedIDs = out.TotalRows, 0, nil, nil
		return out, nil
	}
	out.CreatedIDs, out.UpdatedIDs = done.Items.CreatedIDs, done.Items.UpdatedIDs
	return out, nil
}

// ---- trying a template on a file ---------------------------------------------

// TemplateFile is the top of a file, read to write a template from it.
type TemplateFile struct {
	Headers []string   `json:"headers"`
	Rows    [][]string `json:"rows"`
}

const templateFileRows = 5

// ReadTemplateFile reads a file's headings and first rows. One with headings
// only, as a marketplace's empty template is, is fine.
func ReadTemplateFile(ctx context.Context, tenantID, name string, body []byte) (*TemplateFile, error) {
	out := &TemplateFile{Headers: []string{}, Rows: [][]string{}}
	var records [][]string
	if strings.HasSuffix(strings.ToLower(name), ".xlsx") {
		sheets, err := ReadXLSX(body)
		if err != nil {
			return nil, err
		}
		best := 0
		for _, sh := range sheets { // the sheet with the widest top row: an index sheet is narrow
			for i, row := range sh.Rows {
				if i > 10 {
					break
				}
				n := 0
				for _, c := range row {
					if strings.TrimSpace(c) != "" {
						n++
					}
				}
				if n > best {
					best, records = n, sh.Rows[i:]
				}
			}
		}
	} else {
		if err := CheckUpload(UploadCSV, body); err != nil {
			return nil, err
		}
		r := csv.NewReader(bytes.NewReader(body))
		r.FieldsPerRecord, r.LazyQuotes = -1, true
		for len(records) <= templateFileRows {
			rec, err := r.Read()
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, fmt.Errorf("failed to read CSV: %w", err)
			}
			records = append(records, rec)
		}
	}
	if len(records) == 0 {
		return nil, &ValidationError{Code: "DATAIM-0163", Message: "the file has no headings"}
	}
	seen := map[string]bool{}
	var keep []int
	for i, h := range records[0] {
		if h = fileHeading(h); h != "" && !seen[strings.ToLower(h)] && utf8.RuneCountInString(h) <= 200 {
			seen[strings.ToLower(h)] = true
			out.Headers, keep = append(out.Headers, h), append(keep, i)
		}
	}
	for _, rec := range records[1:] {
		if len(out.Rows) == templateFileRows {
			break
		}
		if !nonBlankRow(rec) {
			continue
		}
		row := make([]string, len(keep))
		for i, at := range keep {
			row[i] = truncateRunes(cellAt(rec, at), 500)
		}
		out.Rows = append(out.Rows, row)
	}
	return out, nil
}

// CheckImportTemplate tries a template on the top of a file, with nothing
// written.
func CheckImportTemplate(tenantID string, mappings []PIMImportColumnMapping, file TemplateFile) (*TemplateCheck, error) {
	out := &TemplateCheck{Samples: []TemplateSample{}, Columns: make([]TemplateCheckColumn, len(mappings))}
	for i := range out.Columns {
		out.Columns[i].Values = []string{}
	}
	headers := file.Headers
	if len(headers) == 0 {
		headers = nil
	}
	cols, problem := compileImportColumns(mappings, headers)
	if problem != nil {
		out.Problem = problem
		return out, nil
	}
	options := map[string]DesignAttribute{}
	if m, err := GetDesignMatrix(tenantID); err == nil {
		for _, a := range m.Attributes {
			options[strings.ToLower(a.Code)] = a
		}
	}
	at := headingPlaces(file.Headers)
	for r, row := range file.Rows {
		if r == templateFileRows {
			break
		}
		out.Looked++
		s := TemplateSample{Code: "Row " + strconv.Itoa(r+2)}
		for i := range cols {
			v, err := cols[i].cell(tenantID, at, row)
			if err == nil && v != "" {
				switch kind, key := importTargetParts(cols[i].TargetField); kind {
				case rulePropertyTarget:
					v, err = CheckAttributeValue(tenantID, key, v)
				case optionTarget:
					if listed := listedOption(options[strings.ToLower(key)], v); listed != "" {
						v = listed
					} else {
						err = fmt.Errorf("%s: %q is not one of its values", options[strings.ToLower(key)].Label, v)
					}
				}
			}
			if err != nil && s.Note == "" {
				s.Note = err.Error()
			}
			if v == "" {
				out.Columns[i].Empty++
			}
			if r < templateSamples {
				out.Columns[i].Values = append(out.Columns[i].Values, v)
			}
		}
		if r < templateSamples {
			out.Samples = append(out.Samples, s)
		}
	}
	return out, nil
}
