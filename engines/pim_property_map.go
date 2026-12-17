// engines: the property map - for each property, what fills it and where it goes.

package engines

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"wholeops_erp/db"
	"wholeops_erp/internal/formula"
)

// 573.6 (owner, 2026-12-17: "PIMS where is all attribute/property and template
// mapping"). Value rules, import templates, export templates and channel field
// maps each name properties in their own place. This reads them all once and
// turns them round: one line per property.

// PropertyLink is one rule, template or mapping that uses a property.
type PropertyLink struct {
	Kind string `json:"kind"` // rule, import, export or channel
	ID   string `json:"id"`
	Name string `json:"name"`
	As   string `json:"as,omitempty"` // the column it is there
}

// PropertyMapRow is one property.
type PropertyMapRow struct {
	RuleField
	Filled int            `json:"filled"` // items that have it
	From   []PropertyLink `json:"from"`
	To     []PropertyLink `json:"to"`
}

// PropertyMap is every property a role may see.
type PropertyMap struct {
	Items int              `json:"items"`
	Rows  []PropertyMapRow `json:"rows"`
}

// propertyMapKinds is the doctype whose read right shows each kind of link.
var propertyMapKinds = map[string]string{
	"rule": PIMValueRuleDoctype, "import": "PIMImportTemplate", "export": "PIMExportTemplate", "channel": "ChannelFieldMap",
}

// PropertyMapDoctypes is what a person must be allowed to read for each kind
// of link.
func PropertyMapDoctypes() map[string]string {
	out := map[string]string{}
	for k, v := range propertyMapKinds {
		out[k] = v
	}
	return out
}

type propertyMapper struct {
	rows map[string]*PropertyMapRow // by kind and key
	c    *ruleCatalog
}

func mapKey(s ruleSource) string {
	if s.kind == optionTarget {
		s.kind = "design"
	}
	return s.kind + ":" + strings.ToLower(s.key)
}

func (m *propertyMapper) row(s ruleSource) *PropertyMapRow {
	if r := m.rows[mapKey(s)]; r != nil {
		return r
	}
	if s.kind == optionTarget { // an option a property or item field answers for
		if at, ok := m.c.byName[strings.ToLower(s.key)]; ok {
			return m.rows[mapKey(at)]
		}
	}
	return nil
}

func addLink(to *[]PropertyLink, l PropertyLink) {
	for _, had := range *to {
		if had.Kind == l.Kind && had.ID == l.ID {
			return
		}
	}
	*to = append(*to, l)
}

func (m *propertyMapper) reads(l PropertyLink, texts ...string) {
	for _, text := range texts {
		if strings.TrimSpace(text) == "" {
			continue
		}
		f, err := formula.Parse(text)
		if err != nil {
			continue
		}
		for _, n := range f.Names() {
			if s, ok := m.c.byName[strings.ToLower(n.Name)]; ok {
				if r := m.row(s); r != nil {
					addLink(&r.To, l)
				}
			}
		}
	}
}

func (m *propertyMapper) fills(l PropertyLink, target string) {
	kind, key := importTargetParts(target)
	if kind == "" {
		kind = ruleItemTarget
	}
	if r := m.row(ruleSource{kind, key}); r != nil {
		addLink(&r.From, l)
	}
}

func (m *propertyMapper) plain(l PropertyLink, name string) {
	if s, ok := m.c.byName[strings.ToLower(strings.TrimSpace(name))]; ok {
		if r := m.row(s); r != nil {
			addLink(&r.To, l)
		}
	}
}

// ReadPropertyMap builds the map. show says which kinds of link the person may
// see.
func ReadPropertyMap(tenantID, role string, show map[string]bool) (*PropertyMap, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	c, err := templateCatalog(tenantID, role, "")
	if err != nil {
		return nil, err
	}
	out := &PropertyMap{Rows: make([]PropertyMapRow, 0, len(c.fields))}
	m := &propertyMapper{rows: map[string]*PropertyMapRow{}, c: c}
	for _, f := range c.fields {
		if f.source.kind == exportSource {
			continue
		}
		out.Rows = append(out.Rows, PropertyMapRow{RuleField: f, From: []PropertyLink{}, To: []PropertyLink{}})
	}
	for i := range out.Rows {
		m.rows[mapKey(out.Rows[i].source)] = &out.Rows[i]
	}

	if show["rule"] {
		rules, err := readValueRules(schema, false)
		if err != nil {
			return nil, err
		}
		for _, r := range rules {
			l := PropertyLink{Kind: "rule", ID: r.Code, Name: firstNonEmpty(r.Name, r.Code)}
			m.fills(l, r.Target)
			m.reads(l, r.Formula, r.Condition)
		}
	}
	docs := func(kind string, f func(l PropertyLink, d map[string]interface{})) error {
		if !show[kind] {
			return nil
		}
		return scanRows(db.DB, fmt.Sprintf(`SELECT id, data FROM %s.documents WHERE doctype = $1 AND deleted_at IS NULL AND status <> 'Inactive' ORDER BY id`, schema), func(scan func(...interface{}) error) error {
			var id string
			var raw []byte
			if err := scan(&id, &raw); err != nil {
				return err
			}
			var d map[string]interface{}
			if json.Unmarshal(raw, &d) == nil {
				f(PropertyLink{Kind: kind, ID: id, Name: firstNonEmpty(pimString(d["name"]), id)}, d)
			}
			return nil
		}, propertyMapKinds[kind])
	}
	if err := docs("import", func(l PropertyLink, d map[string]interface{}) {
		if t := strings.TrimSpace(pimString(d["target_doctype"])); t != "" && t != "Item" {
			return
		}
		cols, _ := decodePIMImportColumnMappings(d["column_mappings"])
		for _, col := range cols {
			m.fills(l, col.TargetField)
		}
	}); err != nil {
		return nil, err
	}
	if err := docs("export", func(l PropertyLink, d map[string]interface{}) {
		cols, _ := decodePIMExportColumns(d["column_mappings"])
		for _, col := range cols {
			l.As = col.ColumnHeader
			if strings.TrimSpace(col.Formula) != "" {
				m.reads(l, col.Formula)
			} else if strings.TrimSpace(pimString(d["channel"])) == "" {
				m.plain(l, col.FieldKey)
			}
		}
	}); err != nil {
		return nil, err
	}
	if err := docs("channel", func(l PropertyLink, d map[string]interface{}) {
		l.As = strings.TrimSpace(pimString(d["target_field"]))
		l.Name = strings.TrimSpace(pimString(d["channel"])) + ": " + l.As
		if f := pimString(d["formula"]); strings.TrimSpace(f) != "" {
			m.reads(l, f)
		} else {
			m.plain(l, pimString(d["source_field"]))
		}
	}); err != nil {
		return nil, err
	}
	return out, m.count(schema, out)
}

// count says how many items have each property.
func (m *propertyMapper) count(schema string, out *PropertyMap) error {
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT COUNT(*) FROM %s.documents WHERE doctype = 'Item' AND deleted_at IS NULL`, schema)).Scan(&out.Items); err != nil {
		return err
	}
	tally := func(kind, query string, args ...interface{}) error {
		return scanRows(db.DB, fmt.Sprintf(query, schema), func(scan func(...interface{}) error) error {
			var key string
			var n int
			if err := scan(&key, &n); err != nil {
				return err
			}
			if r := m.rows[kind+":"+strings.ToLower(key)]; r != nil {
				r.Filled += n
			}
			return nil
		}, args...)
	}
	if err := tally(ruleItemTarget, `SELECT v.key, COUNT(*) FROM %s.documents d, jsonb_each_text(d.data::jsonb) v
		 WHERE d.doctype = 'Item' AND d.deleted_at IS NULL AND v.value <> '' GROUP BY 1`); err != nil {
		return err
	}
	if err := tally(rulePropertyTarget, `SELECT COALESCE(data->>'attribute', ''), COUNT(DISTINCT data->>'item') FROM %s.documents
		 WHERE doctype = 'ProductAttributeValue' AND deleted_at IS NULL AND COALESCE(data->>'value', '') <> '' GROUP BY 1`); err != nil {
		return err
	}
	if err := tally(ruleContentTarget, `SELECT v.key, COUNT(*) FROM %s.documents d, jsonb_each_text(d.data::jsonb) v
		 WHERE d.doctype = 'ProductContent' AND d.deleted_at IS NULL AND d.id LIKE $1 AND v.value <> '' GROUP BY 1`, "%::"+ruleContentLanguage); err != nil {
		return err
	}
	// An item's options are kept as "COLOR: Red; SIZE: 2.4".
	options := map[string]int{}
	if err := scanRows(db.DB, fmt.Sprintf(`SELECT data->>'variant_option_values' FROM %s.documents
		 WHERE doctype = 'Item' AND deleted_at IS NULL AND COALESCE(data->>'variant_option_values', '') <> ''`, schema), func(scan func(...interface{}) error) error {
		var pairs string
		if err := scan(&pairs); err != nil {
			return err
		}
		for k, v := range parseOptionPairs(pairs) {
			if v != "" {
				options[strings.ToLower(k)]++
			}
		}
		return nil
	}); err != nil {
		return err
	}
	for k, n := range options {
		if r := m.row(ruleSource{optionTarget, k}); r != nil && r.Filled < n {
			r.Filled = n
		}
	}
	sort.SliceStable(out.Rows, func(i, j int) bool {
		return len(out.Rows[i].From)+len(out.Rows[i].To) > len(out.Rows[j].From)+len(out.Rows[j].To)
	})
	return nil
}
