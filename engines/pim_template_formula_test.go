package engines

import (
	"context"
	"encoding/csv"
	"fmt"
	"strings"
	"testing"

	"wholeops_erp/db"
)

// 573: formulas in export templates, import templates and channel field maps;
// the ready templates; and the property map.

// tplSetup is vrSetup with a colour and a size as options of the item, a PIM
// property, and the website text of one item.
func tplSetup(t *testing.T) vrWorld {
	w := vrSetup(t)
	w.insert("COLOR", "ItemAttribute", "Active", map[string]interface{}{"code": "COLOR", "label": "Colour", "value_type": "Select", "value_options": "Red, Green, Rose Gold"})
	w.insert("SIZE", "ItemAttribute", "Active", map[string]interface{}{"code": "SIZE", "label": "Size", "value_type": "Data"})
	w.insert("POLISH", "ProductAttributeDef", "Active", map[string]interface{}{"code": "POLISH", "label": "Polish", "value_type": "Data"})
	w.exec(`UPDATE $S.documents SET data = data::jsonb || '{"variant_option_values": "COLOR:Red;SIZE:2.4"}' WHERE id = 'VR-RING'`)
	w.typed("VR-RING", "POLISH", "Rose Gold")
	w.insert("VR-RING::en", "ProductContent", "Approved", map[string]interface{}{"id": "VR-RING::en", "product_id": "VR-RING", "language": "en", "title": "Red ring", "status": "Approved"})
	w.insert("VR-NECK::en", "ProductContent", "Draft", map[string]interface{}{"id": "VR-NECK::en", "product_id": "VR-NECK", "language": "en", "title": "Not approved", "status": "Draft"})
	return w
}

func (w vrWorld) template(id string, cols ...[2]string) {
	w.t.Helper()
	rows := make([]map[string]interface{}, len(cols))
	for i, c := range cols {
		rows[i] = map[string]interface{}{"column_header": c[0], "formula": c[1]}
	}
	data := map[string]interface{}{"code": id, "name": id, "column_mappings": rows, "headerless": "No", "variant_mode": "All Rows", "status": "Active"}
	if err := ValidatePIMExportTemplateDocument(w.tenant, data); err != nil {
		w.t.Fatalf("template %s: %v", id, err)
	}
	w.insert(id, "PIMExportTemplate", "Active", data)
}

// exported is a template's file, as item -> heading -> value; the first column
// is the item.
func (w vrWorld) exported(id, role string) map[string]map[string]string {
	w.t.Helper()
	res, err := RunPIMExport(w.tenant, id, PIMExportFilter{Role: role})
	if err != nil {
		w.t.Fatalf("export %s: %v", id, err)
	}
	if len(res.Skipped) > 0 {
		w.t.Fatalf("export %s left out %+v", id, res.Skipped)
	}
	rows, err := csv.NewReader(strings.NewReader(string(res.Data))).ReadAll()
	if err != nil {
		w.t.Fatal(err)
	}
	out := map[string]map[string]string{}
	for _, row := range rows[1:] {
		m := map[string]string{}
		for i, h := range rows[0] {
			m[h] = row[i]
		}
		out[row[0]] = m
	}
	return out
}

func TestExportTemplateColumnsMayBeFormulas(t *testing.T) {
	w := tplSetup(t)
	w.template("XP-1",
		[2]string{"SKU", `item_code`},
		[2]string{"Title", `first(title, name)`},
		[2]string{"Colour", `COLOR`},
		[2]string{"Finish", `IF POLISH IS NOT EMPTY THEN upper(POLISH)`},
		[2]string{"Band", `CASE WHEN mrp < 500 THEN "Low" WHEN mrp < 1000 THEN "Mid" ELSE "High" END`},
		[2]string{"Sale", `decimals(mrp * 0.9, 2)`},
		[2]string{"Available", `IF stock > 0 THEN "in stock" ELSE "out of stock"`},
		[2]string{"Blank", ``},
	)
	got := w.exported("XP-1", "Super Admin")
	ring, neck := got["VR-RING"], got["VR-NECK"]
	w.want("title", ring["Title"], "Red ring")
	w.want("colour from the item's own option", ring["Colour"], "Red")
	w.want("finish", ring["Finish"], "ROSE GOLD")
	w.want("band", ring["Band"], "Low")
	w.want("sale", ring["Sale"], "360.00")
	w.want("stock", ring["Available"], "out of stock")
	w.want("a column left blank", ring["Blank"], "")
	w.want("text that is not approved stays home", neck["Title"], "vr-neck")
	w.want("no polish", neck["Finish"], "")
	w.want("band 2", neck["Band"], "High")

	check, err := CheckExportTemplate(w.tenant, "Super Admin", "", []PIMExportColumn{{ColumnHeader: "A", Formula: `upper(name)`}, {ColumnHeader: "B", Formula: `nmae`}}, "")
	if err != nil {
		t.Fatal(err)
	}
	if check.Problem == nil || check.Problem.Row != 1 || !strings.Contains(check.Problem.Message, "Did you mean name?") {
		t.Errorf("the mistake in the second column was not named: %+v", check.Problem)
	}
	check, err = CheckExportTemplate(w.tenant, "Super Admin", "", []PIMExportColumn{{ColumnHeader: "A", Formula: `upper(name)`}}, "VR-RING")
	if err != nil || check.Problem != nil || len(check.Samples) != 1 || check.Columns[0].Values[0] != "VR-RING" {
		t.Errorf("trying one item = %+v, %v", check, err)
	}
}

// A template is no way round field access, and one running by itself never
// reads cost.
func TestTemplateFormulaRespectsHiddenFields(t *testing.T) {
	w := tplSetup(t)
	w.exec(`INSERT INTO $S.field_permissions (role, doctype_name, fieldname, allow_read, allow_write) VALUES ('Cataloguer', 'Item', 'mrp', FALSE, FALSE)`)
	doc := map[string]interface{}{"code": "HID", "column_mappings": []interface{}{map[string]interface{}{"column_header": "A", "formula": "mrp * 2"}}}
	if err := TemplateFormulasReadable(w.tenant, "Cataloguer", "PIMExportTemplate", doc); err == nil {
		t.Error("a role that may not see the MRP saved a template that reads it")
	}
	if err := TemplateFormulasReadable(w.tenant, "Super Admin", "PIMExportTemplate", doc); err != nil {
		t.Errorf("a role that may see it was refused: %v", err)
	}
	w.template("HID", [2]string{"SKU", "item_code"}, [2]string{"Twice", "mrp * 2"})
	if _, err := RunPIMExport(w.tenant, "HID", PIMExportFilter{Role: "Cataloguer"}); err == nil {
		t.Error("the role downloaded a column it may not see")
	}
	w.want("another role's download", w.exported("HID", "Super Admin")["VR-RING"]["Twice"], "800")
	w.template("COST", [2]string{"SKU", "item_code"}, [2]string{"Cost", "standard_cost"})
	if _, err := RunPIMExport(w.tenant, "COST", PIMExportFilter{}); err == nil {
		t.Error("a template with no one behind it read the cost")
	}
}

func TestChannelFieldMapMayBeAFormula(t *testing.T) {
	w := tplSetup(t)
	w.insert("SHOP", "Channel", "Active", map[string]interface{}{"code": "SHOP", "name": "Shop", "platform": "Custom", "status": "Active"})
	for id, m := range map[string]map[string]interface{}{
		"M1": {"target_field": "finish", "formula": `title(POLISH) & " finish"`},
		"M2": {"target_field": "band", "formula": `IF mrp < 500 THEN "Low" ELSE "High"`},
		"M3": {"target_field": "old", "source_field": "category"},
	} {
		m["code"], m["channel"], m["mandatory"] = id, "SHOP", "No"
		if err := ValidateChannelFieldMapDocument(w.tenant, m); err != nil {
			t.Fatal(err)
		}
		w.insert(id, "ChannelFieldMap", "Active", m)
	}
	w.exec(`UPDATE $S.documents SET deleted_at = NOW() WHERE id = 'M3'`)
	p, err := BuildChannelPayload(w.tenant, "VR-RING", "SHOP")
	if err != nil {
		t.Fatal(err)
	}
	w.want("finish", p.Attributes["finish"], "Rose Gold finish")
	w.want("band", p.Attributes["band"], "Low")
	if _, there := p.Attributes["old"]; there {
		t.Error("a deleted mapping was still sent to the channel")
	}
	if err := ValidateChannelFieldMapDocument(w.tenant, map[string]interface{}{"channel": "SHOP", "target_field": "x", "formula": "nothing_like_it"}); err == nil {
		t.Error("a formula over a property that is not there was saved")
	}
	if err := ValidateChannelFieldMapDocument(w.tenant, map[string]interface{}{"channel": "SHOP", "target_field": "x"}); err == nil {
		t.Error("a mapping with neither a source nor a formula was saved")
	}
}

func (w vrWorld) importTemplate(id string, cols ...PIMImportColumnMapping) {
	w.t.Helper()
	rows := make([]map[string]interface{}, len(cols))
	for i, c := range cols {
		rows[i] = map[string]interface{}{"source_column": c.SourceColumn, "target_field": c.TargetField, "formula": c.Formula, "default_value": c.DefaultValue}
	}
	data := map[string]interface{}{"code": id, "name": id, "target_doctype": "Item", "column_mappings": rows, "status": "Active"}
	if err := ValidatePIMImportTemplateDocument(w.tenant, data); err != nil {
		w.t.Fatalf("template %s: %v", id, err)
	}
	w.insert(id, "PIMImportTemplate", "Active", data)
}

func (w vrWorld) imported(id, file string, dryRun bool) *ImportResult {
	w.t.Helper()
	res, err := RunPIMImportTemplateContext(context.Background(), w.tenant, id, strings.NewReader(file), "owner", "Super Admin", dryRun)
	if err != nil {
		w.t.Fatalf("import %s: %v", id, err)
	}
	return res
}

// A supplier's file: codes joined, words tidied, a price worked out, and the
// colour, the property and the website title filled in the same pass.
func TestImportTemplateFormulasFillFieldsOptionsPropertiesAndText(t *testing.T) {
	w := tplSetup(t)
	w.importTemplate("IN-1",
		PIMImportColumnMapping{TargetField: "code", Formula: `upper(join("-", [Style No], left(Shade, 3)))`},
		PIMImportColumnMapping{TargetField: "name", Formula: `title(trim(Item))`},
		PIMImportColumnMapping{TargetField: "hsn_code", SourceColumn: "HSN"},
		PIMImportColumnMapping{TargetField: "gst_rate", Formula: `number(replace([GST %], "%", ""))`},
		PIMImportColumnMapping{TargetField: "mrp", Formula: `roundup(number(Cost) * 3, 100) - 1`},
		PIMImportColumnMapping{TargetField: "option:COLOR", Formula: `title(Shade)`},
		PIMImportColumnMapping{TargetField: "property:POLISH", Formula: `switch(upper(Polish), "RG", "Rose Gold", "YG", "Yellow Gold")`, DefaultValue: "Plain"},
		PIMImportColumnMapping{TargetField: "content:title", Formula: `title(Item) & " in " & title(Shade)`},
	)
	file := "Style No,Item,Shade,HSN,GST %,Cost,Polish\n" +
		"SN1,stud earring,red,7117,3%,210,rg\n" +
		"SN2,hoop earring,green,7117,3%,400,\n" +
		"SN3,bad shade,purple,7117,3%,100,yg\n"
	tried := w.imported("IN-1", file, true)
	if tried.SuccessRows != 2 || tried.FailedRows != 1 || len(tried.CreatedIDs) != 2 || len(tried.Errors) == 0 || tried.Errors[0].RowNumber != 4 {
		t.Fatalf("preview = %+v", tried)
	}
	if w.field("SN1-RED", "name") != "" {
		t.Fatal("the preview wrote an item")
	}
	done := w.imported("IN-1", file, false)
	if len(done.CreatedIDs) != 2 || done.FailedRows != 1 {
		t.Fatalf("import = %+v", done)
	}
	w.want("name", w.field("SN1-RED", "name"), "Stud Earring")
	w.want("mrp", w.field("SN1-RED", "mrp"), "699")
	w.want("gst", w.field("SN1-RED", "gst_rate"), "3")
	w.want("colour", parseOptionPairs(w.field("SN1-RED", "variant_option_values"))["COLOR"], "Red")
	w.want("polish", w.value("SN1-RED", "POLISH"), "Rose Gold")
	w.want("polish left out", w.value("SN2-GRE", "POLISH"), "Plain")
	w.want("title", w.field("SN1-RED::en", "title"), "Stud Earring in Red")
	w.want("a colour that is not listed", w.field("SN3-PUR", "name"), "")

	w.importTemplate("IN-BAD", PIMImportColumnMapping{TargetField: "code", Formula: `[Styel No]`}, PIMImportColumnMapping{TargetField: "mrp", SourceColumn: "Cost"})
	_, err := RunPIMImportTemplateContext(context.Background(), w.tenant, "IN-BAD", strings.NewReader(file), "owner", "Super Admin", true)
	if err == nil || !strings.Contains(err.Error(), "Styel No") || !strings.Contains(err.Error(), "Style No") {
		t.Errorf("a heading the file has not should be named with the nearest one: %v", err)
	}
}

// A file that only changes items already here needs their code and what
// changes, in a template and in the Product sheet.
func TestImportOfStoredItemsNeedsOnlyWhatChanges(t *testing.T) {
	w := tplSetup(t)
	w.importTemplate("PRICES", PIMImportColumnMapping{TargetField: "code", SourceColumn: "Item"}, PIMImportColumnMapping{TargetField: "mrp", Formula: `number(MRP)`})
	res := w.imported("PRICES", "Item,MRP\nVR-RING,450\n", false)
	if len(res.UpdatedIDs) != 1 || res.FailedRows != 0 {
		t.Fatalf("new prices = %+v", res)
	}
	w.want("mrp", w.field("VR-RING", "mrp"), "450")
	w.want("the rest is kept", w.field("VR-RING", "hsn_code"), "7113")
	if _, err := RunPIMImportTemplateContext(context.Background(), w.tenant, "PRICES", strings.NewReader("Item,MRP\nNOT-HERE,450\n"), "owner", "Super Admin", true); err == nil {
		t.Error("a file of new items without their name went through")
	}

	sheet, err := ImportProductSheet(context.Background(), w.tenant, strings.NewReader("id,option:COLOR,option:SIZE,attr:POLISH\nVR-NECK,green,18,Silver\nVR-RING,Red,2.6,\n"), "owner", "Super Admin", true)
	if err != nil || !sheet.Committed {
		t.Fatalf("a product sheet with options only: %v %+v", err, sheet)
	}
	neck, ring := parseOptionPairs(w.field("VR-NECK", "variant_option_values")), parseOptionPairs(w.field("VR-RING", "variant_option_values"))
	w.want("colour as it is listed", neck["COLOR"], "Green")
	w.want("size", neck["SIZE"], "18")
	w.want("polish", w.value("VR-NECK", "POLISH"), "Silver")
	w.want("a new size", ring["SIZE"], "2.6")
	w.want("name untouched", w.field("VR-NECK", "name"), "vr-neck")
}

// Excel files go through a template too, with a title row over the headings.
func TestImportTemplateReadsExcel(t *testing.T) {
	w := tplSetup(t)
	w.importTemplate("XL", PIMImportColumnMapping{TargetField: "code", SourceColumn: "Item"}, PIMImportColumnMapping{TargetField: "mrp", Formula: `number(MRP) + 1`})
	row := func(cells ...string) []XLSXCell {
		out := make([]XLSXCell, len(cells))
		for i, c := range cells {
			out[i] = XLSXCell{Text: c}
		}
		return out
	}
	book, err := WriteXLSXBook([]XLSXSheet{{Name: "Prices", Rows: [][]XLSXCell{row("New prices"), row("Item", "MRP"), row("VR-RING", "500"), row("VR-NECK", "1600")}}})
	if err != nil {
		t.Fatal(err)
	}
	res, err := RunPIMImportTemplateContext(context.Background(), w.tenant, "XL", NamedUpload(strings.NewReader(string(book)), "prices.xlsx"), "owner", "Super Admin", false)
	if err != nil || len(res.UpdatedIDs) != 2 {
		t.Fatalf("excel import = %+v, %v", res, err)
	}
	w.want("mrp", w.field("VR-NECK", "mrp"), "1601")
	top, err := ReadTemplateFile(context.Background(), w.tenant, "prices.xlsx", book)
	if err != nil || strings.Join(top.Headers, ",") != "Item,MRP" || len(top.Rows) != 2 {
		t.Fatalf("headings = %+v, %v", top, err)
	}
}

// Every ready template opens on a new business and on one with its own names,
// and what it writes can be saved as it is.
func TestReadyTemplatesOpenInTheBusinessNames(t *testing.T) {
	w := tplSetup(t)
	for _, code := range readyTemplateCodes() {
		r, err := OpenReadyTemplate(w.tenant, "Super Admin", code, "www.example.com/")
		if err != nil {
			t.Fatalf("%s: %v", code, err)
		}
		if r.Side == "import" {
			var m []PIMImportColumnMapping
			for _, c := range r.Columns {
				if c.Target != "" {
					m = append(m, PIMImportColumnMapping{TargetField: c.Target, Formula: c.Formula})
				}
			}
			check, err := CheckImportTemplate(w.tenant, m, *r.Sample)
			if err != nil || check.Problem != nil {
				t.Errorf("%s on its own sample: %v %+v", code, err, check.Problem)
				continue
			}
			w.importTemplate(code, m...)
			continue
		}
		cols := make([][2]string, len(r.Columns))
		blank := 0
		for i, c := range r.Columns {
			cols[i] = [2]string{c.Header, c.Formula}
			if c.Formula == "" {
				blank++
				if c.Need == "" {
					t.Errorf("%s: %s is blank and does not say why", code, c.Header)
				}
			}
			if strings.ContainsAny(c.Formula, "{}") {
				t.Errorf("%s: %s kept a word in brackets: %s", code, c.Header, c.Formula)
			}
		}
		if blank > len(cols)/2 {
			t.Errorf("%s: %d of %d columns are blank", code, blank, len(cols))
		}
		w.template(code, cols...)
	}

	google := w.exported("GOOGLE-SHOPPING", "Super Admin")["VR-RING"]
	w.want("google colour", google["color"], "Red")
	w.want("google link", google["link"], "https://www.example.com/products/vr-ring")
	w.want("google price", google["price"], "400.00 INR")
	w.want("google availability", google["availability"], "out_of_stock")
	shop := w.exported("SHOPIFY-PRODUCTS", "Super Admin")["Red ring"]
	w.want("shopify option 1", shop["Option1 name"]+"/"+shop["Option1 value"], "Colour/Red")
	w.want("shopify option 2", shop["Option2 name"]+"/"+shop["Option2 value"], "Size/2.4")
	all := w.exported("ALL-PROPERTIES", "Super Admin")["VR-RING"]
	w.want("every property", all["attr:POLISH"]+"/"+all["option:COLOR"]+"/"+all["content:en:title"], "Rose Gold/Red/Red ring")

	if r, err := OpenReadyTemplate(w.tenant, "Super Admin", "META-CATALOGUE", ""); err != nil || !strings.Contains(fmt.Sprint(r.Columns), "Needs the website address") {
		t.Errorf("a link with no website should say what it needs: %v", err)
	}
	list, err := ReadyTemplates(w.tenant, "import")
	if err != nil || len(list) == 0 || !list[0].Added {
		t.Errorf("the list should mark what is added: %+v, %v", list, err)
	}
}

func TestTemplateColumnsAreSuggestedFromHeadings(t *testing.T) {
	w := tplSetup(t)
	out, err := SuggestTemplateColumns(w.tenant, "Super Admin", "export", "", []string{"Seller SKU ID", "MRP (INR)", "Color", "Plating", "Something else", "Item Name"})
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"item_code", "mrp", "COLOR", "POLISH", "", "first(title, name)"} {
		w.want("export "+out[i].Header, out[i].Formula, want)
	}
	out, err = SuggestTemplateColumns(w.tenant, "Super Admin", "import", "", []string{"Style No", "Item Name", "Colour", "Polish", "HSN", "Supplier note"})
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"code", "name", "option:COLOR", "property:POLISH", "hsn_code", ""} {
		w.want("import "+out[i].Header, out[i].Target, want)
	}
}

// A marketplace's file fills what its headings tell, and loading it again
// keeps a formula someone wrote.
func TestMarketplaceFileKeepsWrittenFormulas(t *testing.T) {
	w := tplSetup(t)
	w.insert("AMZ", "Channel", "Active", map[string]interface{}{"code": "AMZ", "name": "Amazon", "platform": "Amazon", "status": "Active"})
	res, err := LoadChannelTemplate(w.tenant, "owner", "AMZ", "Necklaces", s14652File(t), ChannelTemplateOptions{FileName: "a.xlsx"})
	if err != nil {
		t.Fatal(err)
	}
	if !containsString(res.Filled, "Colour") || containsString(res.Unmapped, "Colour") {
		t.Errorf("Colour was not filled from its heading: filled %v, left %v", res.Filled, res.Unmapped)
	}
	// A plain column with a fixed list is not guessed: a wrong word would stop an item that went through.
	if containsString(res.Filled, "Material") {
		t.Errorf("an optional column with a fixed list was guessed: %v", res.Filled)
	}
	w.exec(`UPDATE $S.documents SET data = jsonb_set(data::jsonb, '{column_mappings}', (SELECT jsonb_agg(CASE WHEN c->>'column_header' = 'Material' THEN c || '{"formula": "IF category = \"Rings\" THEN \"Gold\" ELSE \"Silver\""}' ELSE c END) FROM jsonb_array_elements(data::jsonb->'column_mappings') c)) WHERE id = $1`, res.ExportTemplateID)
	if _, err := LoadChannelTemplate(w.tenant, "owner", "AMZ", "Necklaces", s14652File(t), ChannelTemplateOptions{FileName: "b.xlsx"}); err != nil {
		t.Fatal(err)
	}
	kept, err := writtenTemplateFormulas(w.schema, res.ExportTemplateID)
	if err != nil || !strings.Contains(kept["material"], `"Gold"`) {
		t.Errorf("loading the file again lost the formula: %v %v", kept, err)
	}
}

func TestPropertyMapShowsWhereAPropertyComesFromAndGoes(t *testing.T) {
	w := tplSetup(t)
	w.save(ValueRule{Name: "Band rule", Target: "property:vr_band", Formula: `IF mrp < 500 THEN "Low" ELSE "High"`, WriteMode: RuleFillEmpty, RunMode: RuleByHand})
	w.template("OUT", [2]string{"SKU", "item_code"}, [2]string{"Band", "vr_band"}, [2]string{"Shade", "COLOR"})
	w.importTemplate("IN", PIMImportColumnMapping{TargetField: "code", SourceColumn: "A"}, PIMImportColumnMapping{TargetField: "option:COLOR", SourceColumn: "B"})
	w.insert("CM", "ChannelFieldMap", "Active", map[string]interface{}{"code": "CM", "channel": "SHOP", "source_field": "POLISH", "target_field": "finish", "mandatory": "No"})
	show := map[string]bool{"rule": true, "import": true, "export": true, "channel": true}
	m, err := ReadPropertyMap(w.tenant, "Super Admin", show)
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]PropertyMapRow{}
	for _, r := range m.Rows {
		by[r.Name] = r
	}
	has := func(list []PropertyLink, kind, id string) bool {
		for _, l := range list {
			if l.Kind == kind && (id == "" || l.ID == id) {
				return true
			}
		}
		return false
	}
	if !has(by["vr_band"].From, "rule", "") || !has(by["vr_band"].To, "export", "OUT") {
		t.Errorf("vr_band = %+v", by["vr_band"])
	}
	if !has(by["mrp"].To, "rule", "") {
		t.Errorf("mrp = %+v", by["mrp"])
	}
	if c := by["COLOR"]; !has(c.From, "import", "IN") || !has(c.To, "export", "OUT") || c.Filled != 1 {
		t.Errorf("COLOR = %+v", c)
	}
	if p := by["POLISH"]; !has(p.To, "channel", "CM") || p.Filled != 1 {
		t.Errorf("POLISH = %+v", p)
	}
	if m.Items != 3 || by["mrp"].Filled != 3 {
		t.Errorf("counts: %d items, mrp on %d", m.Items, by["mrp"].Filled)
	}
	m, err = ReadPropertyMap(w.tenant, "Super Admin", map[string]bool{"export": true})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range m.Rows {
		if has(r.From, "rule", "") || has(r.To, "channel", "") {
			t.Fatalf("%s shows a link the person may not read", r.Name)
		}
	}
}

// A property whose code is also an item field's name can still be read and
// filled, as pim.<code>.
func TestAPropertyNamedLikeAnItemField(t *testing.T) {
	w := tplSetup(t)
	w.insert("weight", "ProductAttributeDef", "Active", map[string]interface{}{"code": "weight", "label": "Weight note", "value_type": "Data"})
	w.typed("VR-RING", "weight", "about 5 g")
	w.template("TWIN", [2]string{"SKU", "item_code"}, [2]string{"Note", "[pim.weight]"})
	w.want("the property", w.exported("TWIN", "Super Admin")["VR-RING"]["Note"], "about 5 g")
	w.save(ValueRule{Name: "Note", Target: "property:weight", Formula: `"light"`, WriteMode: RuleFillEmpty, RunMode: RuleByHand})
	if db.DB == nil {
		t.Fatal("no database")
	}
}
