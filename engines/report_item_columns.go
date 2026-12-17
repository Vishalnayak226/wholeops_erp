// engines: a report shows each property of an item in its own column.

package engines

import (
	"strings"
	"wholeops_erp/db"
)

// Ask 566 (the owner, 2026-12-17: "This rep only for UI not for report module.
// Reports each proprt will be coulmn"). A screen stacks an item's Design No,
// Combination ID, barcode and attributes under its name. About forty reports
// carried one "Item" column with the SKU, and the Reports page drew the same
// stack in it, while their exports held the bare SKU.
//
// Every such report now has real columns instead, put in here once for all of
// them because every run passes RunReportContext: Combination ID (the report's
// own column, so a drill-down or a saved filter keeps working), Item Name,
// Design No, Barcode and one column per active item attribute, in the client's
// order. The screen, CSV, Excel, scheduled mails and the public API therefore
// carry the same columns. A property the report already has is not added again.

// reportItemColumnKeys are the row keys that hold an item's code. A report
// whose "Item" column holds a name (backorder_list.go) has another key.
var reportItemColumnKeys = map[string]bool{"sku": true, "item": true, "item_code": true}

const (
	reportItemNameKey    = "item_prop_name"
	reportItemDesignKey  = "item_prop_design_no"
	reportItemBarcodeKey = "item_prop_barcode"
	reportItemAttrPrefix = "item_prop_attr_"
	reportItemPrefix     = "item_prop_"
)

// reportItemColumnLabels are the headings such a column carries.
var reportItemColumnLabels = map[string]bool{"item": true, "product": true, "sku": true, "item / barcode": true, "component": true}

// reportItemNameLabels are the headings under which a report already shows the
// item's name.
var reportItemNameLabels = map[string]bool{"item": true, "item name": true, "product": true, "product name": true, "name": true, "title": true, "description": true}

// reportItemColumn is the index of the one column that names an item by code,
// or -1. finance_cash_position.go's "Item" is a cash line, so a Finance report
// is left alone.
func reportItemColumn(def ReportDefinition) int {
	if def.ModuleKey == "finance" || def.Category == "Finance" {
		return -1
	}
	for i, c := range def.Columns {
		if reportItemColumnKeys[c.Key] && c.Type == "" && reportItemColumnLabels[strings.ToLower(c.Label)] {
			return i
		}
	}
	return -1
}

// WithItemColumns gives each report that names an item its property columns,
// for the report catalog: the attributes are read once for all of them.
func WithItemColumns(tenantID string, defs []ReportDefinition) []ReportDefinition {
	attrs := reportItemAttributes(tenantID)
	for i := range defs {
		defs[i] = withItemColumns(defs[i], attrs)
	}
	return defs
}

// reportItemAttributes is the client's active item attributes, in its order. A
// client whose attributes cannot be read still gets the report.
func reportItemAttributes(tenantID string) []DesignAttribute {
	m, err := GetDesignMatrix(tenantID)
	if err != nil {
		return nil
	}
	return m.Attributes
}

// withItemColumns returns the definition with the item's properties as columns.
// The registered definition is not changed.
func withItemColumns(def ReportDefinition, attrs []DesignAttribute) ReportDefinition {
	at := reportItemColumn(def)
	if at < 0 {
		return def
	}
	has := map[string]bool{}
	for i, c := range def.Columns {
		if i == at {
			continue
		}
		l := itemColumnLabel(c.Label)
		has[l] = true
		if reportItemNameLabels[l] {
			has["item name"] = true
		}
	}
	// "SKU" already says it is the code; any other heading promised the item.
	own := def.Columns[at]
	if own.Label != "SKU" && !has["combination id"] {
		own.Label = "Combination ID"
	}
	cols := append([]ReportColumn{}, def.Columns[:at]...)
	cols = append(cols, own)
	add := func(key, label string) {
		if l := itemColumnLabel(label); !has[l] {
			has[l] = true
			cols = append(cols, ReportColumn{Key: key, Label: label})
		}
	}
	add(reportItemNameKey, "Item Name")
	add(reportItemDesignKey, "Design No")
	add(reportItemBarcodeKey, "Barcode")
	for _, a := range attrs {
		add(reportItemAttrPrefix+strings.ToLower(a.Code), a.Label)
	}
	def.Columns = append(cols, def.Columns[at+1:]...)
	return def
}

// itemColumnLabel folds the spellings of one property: Colour is Color, Design
// is Design No.
func itemColumnLabel(label string) string {
	l := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(label)), "colour", "color")
	switch l {
	case "design", "design number":
		return "design no"
	case "bar code":
		return "barcode"
	}
	return l
}

// fillItemDrillRows gives a drill-down's rows the same properties: its rows
// have no column list, their keys are the headings.
func fillItemDrillRows(tenantID string, rows []map[string]interface{}) ([]map[string]interface{}, error) {
	if len(rows) == 0 {
		return rows, nil
	}
	def := ReportDefinition{}
	for _, key := range []string{"sku", "item_code", "item"} {
		if _, ok := rows[0][key].(string); ok {
			def.Columns = append(def.Columns, ReportColumn{Key: key, Label: "SKU"})
			break
		}
	}
	if len(def.Columns) == 0 {
		return rows, nil
	}
	for key := range rows[0] {
		if key != def.Columns[0].Key {
			def.Columns = append(def.Columns, ReportColumn{Key: key, Label: strings.ReplaceAll(key, "_", " ")})
		}
	}
	def = withItemColumns(def, reportItemAttributes(tenantID))
	rows, err := fillItemColumns(tenantID, def, rows)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		for _, c := range def.Columns {
			if strings.HasPrefix(c.Key, reportItemPrefix) {
				r[strings.ReplaceAll(strings.ToLower(c.Label), " ", "_")] = r[c.Key]
				delete(r, c.Key)
			}
		}
	}
	return rows, nil
}

// fillItemColumns writes the item's properties on each row. Rows are copied,
// never changed in place: a report may hand out rows it keeps.
func fillItemColumns(tenantID string, def ReportDefinition, rows []map[string]interface{}) ([]map[string]interface{}, error) {
	key, wanted := "", map[string]bool{}
	for _, c := range def.Columns {
		if strings.HasPrefix(c.Key, reportItemPrefix) {
			wanted[c.Key] = true
		} else if key == "" && reportItemColumnKeys[c.Key] {
			key = c.Key
		}
	}
	if key == "" || len(wanted) == 0 || len(rows) == 0 {
		return rows, nil
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	skus, seen := []string{}, map[string]bool{}
	for _, r := range rows {
		if s, _ := r[key].(string); s != "" && !seen[s] {
			seen[s] = true
			skus = append(skus, s)
		}
	}
	info := map[string]*StockItem{}
	for len(skus) > 0 {
		n := min(len(skus), 2000)
		part, err := loadStockItems(tenantID, schema, skus[:n])
		if err != nil {
			return nil, err
		}
		for k, v := range part {
			info[k] = v
		}
		skus = skus[n:]
	}
	out := make([]map[string]interface{}, len(rows))
	for i, r := range rows {
		row := make(map[string]interface{}, len(r)+len(wanted))
		for k, v := range r {
			row[k] = v
		}
		s, _ := r[key].(string)
		if it, ok := info[s]; ok && it.Code != "" {
			row[reportItemNameKey] = it.FullName
			row[reportItemDesignKey] = it.DesignNo
			row[reportItemBarcodeKey] = it.Barcode
			for code, v := range it.Attrs {
				if k := reportItemAttrPrefix + strings.ToLower(code); wanted[k] {
					row[k] = v
				}
			}
		}
		out[i] = row
	}
	return out, nil
}

// usesItemColumns reports whether a filter or sort asks for an item property,
// so the rows need it before they are cut rather than after.
func (v reportView) usesItemColumns() bool {
	if strings.HasPrefix(v.sortKey, reportItemPrefix) {
		return true
	}
	for _, f := range v.filters {
		if strings.HasPrefix(f.key, reportItemPrefix) {
			return true
		}
	}
	return false
}
