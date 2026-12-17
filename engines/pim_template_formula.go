// engines: formulas in PIM templates - an export column, an import column or a channel's field
// mapping worked out from an item's own values.

package engines

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"wholeops_erp/db"
	"wholeops_erp/internal/formula"

	"github.com/lib/pq"
)

// 573.1 to 573.3 (owner, 2026-12-17: "complex rule logic for that property of
// pim by derving from atribute in import and export side"). The language is
// the one value rules use (556.5, internal/formula), so a person learns it
// once. This file is the export side: what a column may read, reading it for
// many items in a few queries, and trying a template before it is saved.
// pim_import_formula.go is the import side.

const (
	exportSource  = "export"  // values only an export has: stock, picture links
	channelSource = "channel" // what the channel's own field mapping gives
)

// exportNames are the values a column may read besides the item's own.
var exportNames = []RuleField{
	{Name: "item_code", Label: "Item code", Group: "Export", Type: "Data"},
	{Name: "stock", Label: "Stock to sell", Group: "Export", Type: "Number"},
	{Name: "image_url", Label: "Main picture link", Group: "Export", Type: "Data"},
	{Name: "image_url_2", Label: "Picture 2 link", Group: "Export", Type: "Data"},
	{Name: "image_url_3", Label: "Picture 3 link", Group: "Export", Type: "Data"},
	{Name: "image_url_4", Label: "Picture 4 link", Group: "Export", Type: "Data"},
	{Name: "image_url_5", Label: "Picture 5 link", Group: "Export", Type: "Data"},
	{Name: "variant_count", Label: "Number of variants", Group: "Export", Type: "Number"},
	{Name: "completeness_score", Label: "Complete (%)", Group: "Export", Type: "Number"},
	{Name: "has_main_image", Label: "Has a main picture", Group: "Export", Type: "Data"},
}

// templateColumn is one column ready to run: the old fixed field, or a formula.
type templateColumn struct {
	PIMExportColumn
	formula *formula.Formula // nil: the column is its field_key, as before
	sources map[string]ruleSource
}

// value works the column out.
func (c *templateColumn) value(read func(ruleSource) (formula.Value, error)) (string, error) {
	var failed error
	v, err := c.formula.Run(func(name string) formula.Value {
		v, err := read(c.sources[strings.ToLower(name)])
		if err != nil && failed == nil {
			failed = err
		}
		return v
	})
	if failed != nil {
		return "", failed
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(v.String()), nil
}

func (c *templateColumn) reads(kind, key string) bool {
	for _, s := range c.sources {
		if s.kind == kind && (key == "" || s.key == key) {
			return true
		}
	}
	return false
}

// TemplateProblem is one thing wrong in a template, and the column it is in.
type TemplateProblem struct {
	Row int `json:"row"` // from 0
	RuleProblem
}

func (p *TemplateProblem) Error() string {
	return fmt.Sprintf("column %d: %s", p.Row+1, p.Message)
}

// templateCatalog is what a role's template may read. With no role - a feed or
// a schedule running by itself - cost stays out, as it does for a role that
// may not see it.
func templateCatalog(tenantID, role, channel string) (*ruleCatalog, error) {
	c, err := loadRuleCatalog(tenantID, role)
	if err != nil {
		return nil, err
	}
	for _, f := range exportNames {
		f.source = ruleSource{exportSource, f.Name}
		c.add(f)
	}
	if channel == "" {
		return c, nil
	}
	group := "From the channel's mapping"
	for _, k := range []string{"title", "description", "channel_category", "product_type"} {
		c.add(RuleField{Name: "channel." + k, Label: strings.ReplaceAll(k, "_", " "), Group: group, Type: "Data", source: ruleSource{channelSource, k}})
	}
	targets, err := channelFieldMapTargets(tenantID, channel)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(targets))
	for k := range targets {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		c.add(RuleField{Name: "channel." + k, Label: k, Group: group, Type: "Data", source: ruleSource{channelSource, k}})
	}
	return c, nil
}

// compileTemplateColumns reads every formula of a template. The catalog is
// read only when there is one, so a template without any costs nothing more.
func compileTemplateColumns(tenantID, role, channel string, cols []PIMExportColumn) ([]templateColumn, *TemplateProblem, error) {
	out := make([]templateColumn, len(cols))
	var c *ruleCatalog
	for i, col := range cols {
		out[i].PIMExportColumn = col
		if strings.TrimSpace(col.Formula) == "" {
			continue
		}
		if c == nil {
			var err error
			if c, err = templateCatalog(tenantID, role, channel); err != nil {
				return nil, nil, err
			}
		}
		f, sources, p := compileTemplateFormula(c, col.Formula)
		if p != nil {
			return nil, &TemplateProblem{Row: i, RuleProblem: *p}, nil
		}
		out[i].formula, out[i].sources = f, sources
	}
	return out, nil, nil
}

func compileTemplateFormula(c *ruleCatalog, text string) (*formula.Formula, map[string]ruleSource, *RuleProblem) {
	f, err := formula.Parse(text)
	if err != nil {
		return nil, nil, ruleProblem("formula", err)
	}
	sources := map[string]ruleSource{}
	if p := learnNames(c, "formula", f, sources); p != nil {
		return nil, nil, p
	}
	return f, sources, nil
}

// ---- reading items ----------------------------------------------------------

// exportReader gives the values of an export's columns, a batch of items at a
// time.
type exportReader struct {
	tenantID, schema, channel, locale string
	cols                              []templateColumn
	world                             *compiledRule // every source the columns read
	formulas, fixed                   bool
	maps                              []channelFieldMap
	extra                             func(item, key string) (string, bool)
	variants                          map[string]int

	items map[string]*ruleItem
	feed  map[string]searchFeedRow
	stock map[string]int
}

func newExportReader(tenantID, schema, channel string, cols []templateColumn, variants map[string]int) (*exportReader, error) {
	e := &exportReader{tenantID: tenantID, schema: schema, channel: channel, locale: "en", cols: cols, variants: variants,
		world: &compiledRule{sources: map[string]ruleSource{}}, extra: channelExportExtras(tenantID, channel)}
	for i := range cols {
		if cols[i].formula == nil {
			e.fixed = true
			continue
		}
		e.formulas = true
		for k, s := range cols[i].sources {
			e.world.sources[fmt.Sprintf("%d/%s", i, k)] = s
		}
	}
	if channel != "" {
		var err error
		if e.maps, err = loadChannelFieldMaps(tenantID, channel); err != nil {
			return nil, err
		}
		e.locale = channelLocale(schema, channel)
	}
	return e, nil
}

func (e *exportReader) needs(kind, key string) bool {
	for i := range e.cols {
		if e.cols[i].reads(kind, key) {
			return true
		}
	}
	return false
}

// prepare reads one batch of items.
func (e *exportReader) prepare(codes []string) error {
	e.items, e.feed, e.stock = map[string]*ruleItem{}, map[string]searchFeedRow{}, map[string]int{}
	if e.channel == "" {
		rows, err := fetchSearchFeedRows(e.tenantID, codes)
		if err != nil {
			return err
		}
		for _, r := range rows {
			e.feed[r.ItemCode] = r
		}
	}
	if !e.formulas {
		return nil
	}
	w, err := loadRuleItems(e.tenantID, e.schema, codes, []*compiledRule{e.world})
	if err != nil {
		return err
	}
	for _, it := range w.items {
		e.items[it.id] = it
	}
	if e.needs(exportSource, "stock") {
		if e.stock, err = stockToSell(e.tenantID, e.schema, codes); err != nil {
			return err
		}
	}
	return nil
}

// record is one item's row, or why it is left out. ok is false for an item
// this export does not hold at all.
func (e *exportReader) record(code string) (record []string, skip *PIMExportSkip, ok bool) {
	var payload *ChannelProductPayload
	row := e.feed[code]
	if e.channel == "" {
		if row.ItemCode == "" {
			return nil, nil, false
		}
	} else {
		withImages := false
		for _, c := range e.cols {
			withImages = withImages || c.formula == nil && strings.EqualFold(strings.TrimSpace(c.FieldKey), "image_count")
		}
		var err error
		if payload, err = buildChannelPayload(e.tenantID, code, e.channel, withImages, e.maps); err != nil {
			return nil, &PIMExportSkip{Item: code, Reason: err.Error()}, true
		}
	}
	it := e.items[code]
	if e.formulas && it == nil {
		return nil, &PIMExportSkip{Item: code, Reason: "This item was merged into another."}, true
	}
	var own *channelItemReader
	read := func(s ruleSource) (formula.Value, error) {
		switch s.kind {
		case exportSource:
			return e.exportValue(code, row, s.key), nil
		case channelSource:
			if v, ok := e.extra(code, s.key); ok {
				return formula.TextValue(v), nil
			}
			return formula.TextValue(channelExportFieldValue(payload, s.key)), nil
		}
		if e.channel != "" {
			if own == nil {
				own = &channelItemReader{tenantID: e.tenantID, schema: e.schema, item: code, locale: e.locale, channel: e.channel, it: it}
			}
			return own.read(s)
		}
		if s.kind == ruleContentTarget && it.contents != "Approved" {
			return formula.Value{}, nil // only approved text leaves, as in the fixed columns
		}
		return it.read(s), nil
	}
	record = make([]string, len(e.cols))
	for i := range e.cols {
		c := &e.cols[i]
		if c.formula != nil {
			v, err := c.value(read)
			if err != nil {
				return nil, &PIMExportSkip{Item: code, Column: c.ColumnHeader, Reason: err.Error()}, true
			}
			record[i] = v
			continue
		}
		key := strings.ToLower(strings.TrimSpace(c.FieldKey))
		if e.channel == "" {
			record[i] = rawExportFieldValue(row, e.variants[code], key)
		} else if v, found := e.extra(code, key); found {
			record[i] = v
		} else {
			record[i] = channelExportFieldValue(payload, key)
		}
	}
	return record, nil, true
}

func (e *exportReader) exportValue(code string, row searchFeedRow, key string) formula.Value {
	switch key {
	case "item_code":
		return formula.TextValue(code)
	case "stock":
		return formula.NumberValue(float64(e.stock[code]))
	case "variant_count":
		return formula.NumberValue(float64(e.variants[code]))
	}
	if strings.HasPrefix(key, "image_url") {
		v, _ := e.extra(code, key)
		return formula.TextValue(v)
	}
	if row.ItemCode == "" { // a channel export has no feed row
		rows, err := fetchSearchFeedRows(e.tenantID, []string{code})
		if err != nil || len(rows) == 0 {
			return formula.Value{}
		}
		row = rows[0]
	}
	return formula.TextValue(rawExportFieldValue(row, 0, key))
}

// stockToSell is what may be sold of each item over every store, the figure
// the channels are sent (ComputeSellableSKUATS), in two queries. A kit sold
// from its parts is worked out by itself.
func stockToSell(tenantID, schema string, codes []string) (map[string]int, error) {
	out := map[string]int{}
	policy := atsPolicyFor(schema)
	err := scanRows(db.DB, fmt.Sprintf(`SELECT sku, available, reserved, safety_stock, blocked, qc_hold, damaged, channel_buffer, hold_qty
		  FROM %s.inventory_availability WHERE sku = ANY($1)`, schema), func(scan func(...interface{}) error) error {
		var sku string
		var available, reserved, safety, blocked, qc, damaged, buffer, held int
		if err := scan(&sku, &available, &reserved, &safety, &blocked, &qc, &damaged, &buffer, &held); err != nil {
			return err
		}
		if n := computeATS(policy, available, reserved, safety, blocked, qc, damaged, buffer, held); n > 0 {
			out[sku] += n
		}
		return nil
	}, pq.Array(codes))
	if err != nil {
		return nil, err
	}
	var kits []string
	err = scanRows(db.DB, fmt.Sprintf(`SELECT DISTINCT data->>'bundle_sku' FROM %s.documents
		 WHERE doctype = 'ProductBundle' AND deleted_at IS NULL AND status = 'Active' AND data->>'bundle_sku' = ANY($1)`, schema), func(scan func(...interface{}) error) error {
		var sku string
		if err := scan(&sku); err != nil {
			return err
		}
		kits = append(kits, sku)
		return nil
	}, pq.Array(codes))
	if err != nil {
		return nil, err
	}
	for _, sku := range kits {
		n, err := ComputeSellableSKUATS(tenantID, sku, "")
		if err != nil {
			return nil, err
		}
		out[sku] = n
	}
	return out, nil
}

// ---- a channel's field mapping (573.3) --------------------------------------

// channelFieldMap is one ChannelFieldMap row: a field sent as it is, through a
// transform rule, or a formula.
type channelFieldMap struct {
	source, target, transformRule string
	mandatory                     bool
	col                           templateColumn
}

// loadChannelFieldMaps reads a channel's mappings. A deleted one is not read.
func loadChannelFieldMaps(tenantID, channel string) ([]channelFieldMap, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	var maps []channelFieldMap
	err = scanRows(db.DB, fmt.Sprintf(`
		SELECT COALESCE(data->>'source_field', ''), COALESCE(data->>'target_field', ''), COALESCE(data->>'transform_rule', ''),
		       COALESCE(data->>'formula', ''), COALESCE(data->>'mandatory', '') FROM %s.documents
		 WHERE doctype = 'ChannelFieldMap' AND deleted_at IS NULL AND data->>'channel' = $1 ORDER BY id`, schema), func(scan func(...interface{}) error) error {
		var m channelFieldMap
		var mandatory string
		if err := scan(&m.source, &m.target, &m.transformRule, &m.col.Formula, &mandatory); err != nil {
			return err
		}
		m.mandatory = mandatory == "Yes"
		if m.target != "" && (m.source != "" || strings.TrimSpace(m.col.Formula) != "") {
			maps = append(maps, m)
		}
		return nil
	}, channel)
	if err != nil {
		return nil, err
	}
	var c *ruleCatalog
	for i := range maps {
		m := &maps[i]
		if strings.TrimSpace(m.col.Formula) == "" {
			continue
		}
		if c == nil {
			if c, err = templateCatalog(tenantID, "", ""); err != nil {
				return nil, err
			}
		}
		var p *RuleProblem
		if m.col.formula, m.col.sources, p = compileTemplateFormula(c, m.col.Formula); p != nil {
			return nil, &ValidationError{Code: "GLOBAL-0002", SubFor: "Formula", Message: fmt.Sprintf("the field mapping for %s: %s", m.target, p.Message)}
		}
	}
	return maps, nil
}

// ValidateChannelFieldMapDocument refuses a mapping whose formula cannot run,
// so a listing never fails later over a typing mistake.
func ValidateChannelFieldMapDocument(tenantID string, payload map[string]interface{}) error {
	text := strings.TrimSpace(pimString(payload["formula"]))
	if text == "" {
		if strings.TrimSpace(pimString(payload["source_field"])) == "" {
			return &ValidationError{Code: "GLOBAL-0001", SubFor: "Source Field (ERP/PIM)", Message: "give a source field or a formula"}
		}
		return nil
	}
	if db.DB == nil {
		return nil
	}
	_, problem, err := compileTemplateColumns(tenantID, RoleSuperAdmin, "", []PIMExportColumn{{Formula: text}})
	if err != nil {
		return err
	}
	if problem != nil {
		return &ValidationError{Code: "GLOBAL-0002", SubFor: "Formula", Message: problem.Message}
	}
	return nil
}

// channelLocale is the language a channel sells in.
func channelLocale(schema, channel string) string {
	var l string
	_ = db.DB.QueryRow(channelByRefSQL(schema, `COALESCE(data->>'default_locale', 'en')`), channel).Scan(&l)
	return firstNonEmpty(l, "en")
}

// channelItemReader reads one item as a channel sees it: a value set for that
// channel or its language wins, and only approved text counts.
type channelItemReader struct {
	tenantID, schema, item, locale, channel string
	it                                      *ruleItem
	content                                 map[string]interface{} // nil: not read yet
	stock                                   *int
}

func newChannelItemReader(tenantID, schema, item, locale, channel string, maps []channelFieldMap) (*channelItemReader, error) {
	all := &compiledRule{sources: map[string]ruleSource{}}
	for i := range maps {
		for k, s := range maps[i].col.sources {
			all.sources[fmt.Sprintf("%d/%s", i, k)] = s
		}
	}
	w, err := loadRuleItems(tenantID, schema, []string{item}, []*compiledRule{all})
	if err != nil {
		return nil, err
	}
	if len(w.items) == 0 {
		return nil, fmt.Errorf("item %s was not found", item)
	}
	return &channelItemReader{tenantID: tenantID, schema: schema, item: item, locale: locale, channel: channel, it: w.items[0]}, nil
}

func (r *channelItemReader) read(s ruleSource) (formula.Value, error) {
	switch s.kind {
	case rulePropertyTarget:
		v, err := ResolveAttributeValue(r.tenantID, r.item, s.key, r.locale, r.channel)
		if err != nil || strings.TrimSpace(v) != "" {
			return formula.TextValue(v), err
		}
	case ruleContentTarget:
		if r.content == nil {
			r.content = map[string]interface{}{}
			var raw []byte
			if err := db.DB.QueryRow(fmt.Sprintf(`SELECT data FROM %s.documents WHERE doctype = 'ProductContent' AND deleted_at IS NULL AND status = 'Approved'
				AND data->>'product_id' = $1 AND data->>'language' = $2 ORDER BY updated_at DESC LIMIT 1`, r.schema), r.item, r.locale).Scan(&raw); err == nil {
				_ = json.Unmarshal(raw, &r.content)
			}
		}
		return formula.ValueOf(r.content[s.key]), nil
	case exportSource:
		return r.exportValue(s.key)
	}
	return r.it.read(s), nil
}

// exportValue answers the names of exportNames for a published item.
func (r *channelItemReader) exportValue(key string) (formula.Value, error) {
	switch {
	case key == "item_code":
		return formula.TextValue(r.item), nil
	case key == "stock":
		if r.stock == nil {
			m, err := stockToSell(r.tenantID, r.schema, []string{r.item})
			if err != nil {
				return formula.Value{}, err
			}
			n := m[r.item]
			r.stock = &n
		}
		return formula.NumberValue(float64(*r.stock)), nil
	case key == "variant_count":
		var n int
		err := db.DB.QueryRow(fmt.Sprintf(`SELECT COUNT(*) FROM %s.documents WHERE doctype = 'Item' AND deleted_at IS NULL AND status <> 'Cancelled'
			AND data->>'parent_product_code' = $1`, r.schema), r.item).Scan(&n)
		return formula.NumberValue(float64(n)), err
	case strings.HasPrefix(key, "image_url"):
		v, _ := channelExportExtras(r.tenantID, r.channel)(r.item, key)
		return formula.TextValue(v), nil
	}
	rows, err := fetchSearchFeedRows(r.tenantID, []string{r.item})
	if err != nil || len(rows) == 0 {
		return formula.Value{}, err
	}
	return formula.TextValue(rawExportFieldValue(rows[0], 0, key)), nil
}

// channelFormulaFilled says whether a mandatory mapping written as a formula
// gives this item something to send.
func channelFormulaFilled(tenantID, item, locale, channel, target string) (bool, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return false, err
	}
	maps, err := loadChannelFieldMaps(tenantID, channel)
	if err != nil {
		return false, err
	}
	for i := range maps {
		if maps[i].target != target || maps[i].col.formula == nil {
			continue
		}
		r, err := newChannelItemReader(tenantID, schema, item, locale, channel, maps)
		if err != nil {
			return false, err
		}
		v, err := maps[i].col.value(r.read)
		return err == nil && v != "", nil
	}
	return false, nil
}

// ---- who may write a formula -------------------------------------------------

// templateFormulaDoctypes are the records that hold formulas saved with the
// ordinary document save.
var templateFormulaDoctypes = map[string]bool{"PIMExportTemplate": true, "ChannelFieldMap": true, "PIMExportSchedule": true, "PIMFeed": true}

// TemplateFormulasReadable refuses a formula that reads a field the writer may
// not see, and a schedule or feed of such a template: a template is no way
// round field access. The same person trying it on the page is told there.
func TemplateFormulasReadable(tenantID, role, doctype string, data map[string]interface{}) error {
	if !templateFormulaDoctypes[doctype] || role == "" {
		return nil
	}
	channel := strings.TrimSpace(pimString(data["channel"]))
	var cols []PIMExportColumn
	switch doctype {
	case "ChannelFieldMap":
		cols, channel = []PIMExportColumn{{Formula: pimString(data["formula"])}}, ""
	case "PIMExportTemplate":
		cols, _ = decodePIMExportColumns(data["column_mappings"])
	default:
		id := strings.TrimSpace(pimString(data["export_template"]))
		if id == "" {
			return nil
		}
		var err error
		if _, channel, cols, _, _, err = fetchPIMExportTemplate(tenantID, id); err != nil {
			return nil // the document's own check says what is wrong with it
		}
	}
	_, problem, err := compileTemplateColumns(tenantID, role, channel, cols)
	if err != nil {
		return err
	}
	if problem != nil {
		if doctype == "ChannelFieldMap" {
			return &ValidationError{Code: "GLOBAL-0002", SubFor: "Formula", Message: problem.Message}
		}
		return &ValidationError{Code: "GLOBAL-0002", SubFor: "Columns", Message: problem.Error()}
	}
	return nil
}

// ---- trying a template -------------------------------------------------------

// TemplateCheck is a template on real items (or on a file's rows), with
// nothing written.
type TemplateCheck struct {
	Problem *TemplateProblem      `json:"problem,omitempty"`
	Samples []TemplateSample      `json:"samples"`
	Columns []TemplateCheckColumn `json:"columns"`
	Looked  int                   `json:"looked"`
}

// TemplateSample is one item (or file row) the columns were tried on.
type TemplateSample struct {
	Code string `json:"code"`
	Name string `json:"name"`
	Note string `json:"note,omitempty"` // why it would be left out
}

// TemplateCheckColumn is one column over the samples.
type TemplateCheckColumn struct {
	Values []string `json:"values"`
	Empty  int      `json:"empty"` // of Looked
}

const (
	templateSamples = 3
	templateLooked  = 30 // the items changed last
)

// CheckExportTemplate tries a template's columns on real items.
func CheckExportTemplate(tenantID, role, channel string, cols []PIMExportColumn, item string) (*TemplateCheck, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	out := &TemplateCheck{Samples: []TemplateSample{}, Columns: make([]TemplateCheckColumn, len(cols))}
	for i := range out.Columns {
		out.Columns[i].Values = []string{}
	}
	compiled, problem, err := compileTemplateColumns(tenantID, role, channel, cols)
	if err != nil || problem != nil {
		out.Problem = problem
		return out, err
	}
	ids, err := recentItemIDs(schema, strings.TrimSpace(item), templateLooked)
	if err != nil {
		return nil, err
	}
	_, variants, err := exportableItemCodes(tenantID, false, PIMExportFilter{Items: append([]string{}, ids...)})
	if err != nil {
		return nil, err
	}
	e, err := newExportReader(tenantID, schema, channel, compiled, variants)
	if err != nil {
		return nil, err
	}
	if err := e.prepare(ids); err != nil {
		return nil, err
	}
	names := map[string]string{}
	if err := scanRows(db.DB, fmt.Sprintf(`SELECT id, COALESCE(data->>'name', '') FROM %s.documents WHERE doctype = 'Item' AND id = ANY($1)`, schema), func(scan func(...interface{}) error) error {
		var id, name string
		err := scan(&id, &name)
		names[id] = name
		return err
	}, pq.Array(ids)); err != nil {
		return nil, err
	}
	for _, id := range ids {
		record, skip, ok := e.record(id)
		if !ok {
			continue
		}
		out.Looked++
		show := len(out.Samples) < templateSamples
		if show {
			s := TemplateSample{Code: id, Name: names[id]}
			if skip != nil {
				s.Note = strings.TrimPrefix(skip.Column+": "+skip.Reason, ": ")
			}
			out.Samples = append(out.Samples, s)
		}
		for i := range cols {
			v := ""
			if record != nil {
				v = record[i]
			}
			if v == "" {
				out.Columns[i].Empty++
			}
			if show {
				out.Columns[i].Values = append(out.Columns[i].Values, v)
			}
		}
	}
	return out, nil
}

// TemplateHelp is everything the template page needs to help someone write
// one.
type TemplateHelp struct {
	Fields    []RuleField        `json:"fields"`
	Functions []formula.Function `json:"functions"`
	Targets   []RuleField        `json:"targets,omitempty"` // import: what a column may fill
}

// ExportTemplateHelp lists what an export's columns may read.
func ExportTemplateHelp(tenantID, role, channel string) (*TemplateHelp, error) {
	c, err := templateCatalog(tenantID, role, channel)
	if err != nil {
		return nil, err
	}
	return &TemplateHelp{Fields: c.fields, Functions: formula.Functions()}, nil
}
