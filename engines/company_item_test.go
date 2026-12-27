package engines

import (
	"encoding/json"
	"math"
	"testing"
	"time"
	"wholeops_erp/db"
)

// The company item tests (ask 672) share one set of records, all T672-.

func cleanupCompanyItemTest(schema string) {
	db.DB.Exec("DELETE FROM " + schema + ".gl_postings WHERE document_id IN (SELECT id FROM " + schema + ".documents WHERE id LIKE 'T672-%' OR (doctype = 'Asset' AND data->>'source_grn' LIKE 'T672-%'))")
	db.DB.Exec("DELETE FROM " + schema + ".documents WHERE id LIKE 'T672-%' OR (doctype = 'Asset' AND data->>'source_grn' LIKE 'T672-%')")
	db.DB.Exec("DELETE FROM " + schema + ".item_cost WHERE item_code LIKE 'T672-%'")
}

func companyItemTestSchema(t *testing.T) string {
	t.Helper()
	db.InitDB(testConnStr())
	schema, err := db.GetTenantSchema("default")
	if err != nil {
		t.Fatalf("schema: %v", err)
	}
	cleanupCompanyItemTest(schema)
	t.Cleanup(func() { cleanupCompanyItemTest(schema) })
	return schema
}

// testCompanyItem is a valid company item, changed by more.
func testCompanyItem(code string, more map[string]interface{}) map[string]interface{} {
	d := map[string]interface{}{"code": code, "name": code + " name", "kind": companyKindAsset, "category": "T672 Kit",
		"uom": "PCS", "hsn_code": "8471", "tax_treatment": "Taxable", "gst_rate": 18.0, "value_change": valueLoses, "status": "Active"}
	for k, v := range more {
		if v == nil {
			delete(d, k)
		} else {
			d[k] = v
		}
	}
	return d
}

// TestCompanyItemRules: 672.1's own rules, its code against the Item master
// both ways, and its number series.
func TestCompanyItemRules(t *testing.T) {
	schema := companyItemTestSchema(t)
	insertTestDoc(t, schema, "T672-SHIRT", "Item", map[string]interface{}{"code": "T672-SHIRT", "name": "Shirt", "barcode": "T672-BAR", "hsn_code": "6205", "gst_rate": 5.0})

	for _, c := range []struct {
		name string
		more map[string]interface{}
		want string // "" = accepted
	}{
		{"an asset with a life", map[string]interface{}{"useful_life_years": 5.0}, ""},
		{"an asset with a depreciation %", map[string]interface{}{"depreciation_rate": 40.0}, ""},
		{"an asset with neither", nil, codeCompanyItemRule},
		{"a figure that is not a number", map[string]interface{}{"useful_life_years": "five"}, codeCompanyItemRule},
		{"a gain with its %", map[string]interface{}{"value_change": valueGains, "appreciation_rate": 6.0}, ""},
		{"a gain without its %", map[string]interface{}{"value_change": valueGains}, codeCompanyItemRule},
		{"an asset that stays the same", map[string]interface{}{"value_change": valueSame}, ""},
		{"a used-up item", map[string]interface{}{"kind": companyKindUsedUp}, ""},
		{"a used-up item on an account that is not an expense", map[string]interface{}{"kind": companyKindUsedUp, "expense_account_code": "1100"}, codeCompanyItemRule},
		{"no HSN code", map[string]interface{}{"useful_life_years": 5.0, "hsn_code": ""}, "MASTER-0042"},
		{"a taxable item at 0%", map[string]interface{}{"useful_life_years": 5.0, "gst_rate": 0.0}, "MASTER-0044"},
		{"a code an item uses", map[string]interface{}{"useful_life_years": 5.0, "code": "T672-SHIRT"}, codeCompanyItemCode},
		{"a code that is an item's barcode", map[string]interface{}{"useful_life_years": 5.0, "code": "T672-BAR"}, codeCompanyItemCode},
	} {
		err := validateCompanyItemRules("default", testCompanyItem("T672-NEW", c.more))
		if c.want == "" && err != nil {
			t.Errorf("%s: %v", c.name, err)
		}
		if c.want != "" && !hasCode(err, c.want) {
			t.Errorf("%s: want %s, got %v", c.name, c.want, err)
		}
	}

	// What its choice does not use is cleared, so it can never drive a posting.
	d := testCompanyItem("T672-NEW", map[string]interface{}{"value_change": valueGains, "appreciation_rate": 6.0, "useful_life_years": 5.0, "depreciation_rate": 40.0, "expense_account_code": "5180"})
	if err := validateCompanyItemRules("default", d); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"useful_life_years", "depreciation_rate", "expense_account_code"} {
		if _, there := d[f]; there {
			t.Errorf("%s should be cleared on an item that gains value", f)
		}
	}
	d = testCompanyItem("T672-NEW", map[string]interface{}{"useful_life_years": 5.0, "gst_rate": "18"})
	if err := validateCompanyItemRules("default", d); err != nil || d["gst_rate"] != 18.0 {
		t.Errorf("a GST rate sent as text is kept as a number: %T %v, %v", d["gst_rate"], d["gst_rate"], err)
	}

	insertTestDoc(t, schema, "T672-LAPTOP", CompanyItemDoctype, testCompanyItem("T672-LAPTOP", map[string]interface{}{"useful_life_years": 5.0}))
	if err := itemCodeFreeOfCompanyItems("default", map[string]interface{}{"code": "T672-LAPTOP"}); !hasCode(err, codeCompanyItemCode) {
		t.Errorf("an Item may not take a company item's code: %v", err)
	}
	if err := itemCodeFreeOfCompanyItems("default", map[string]interface{}{"code": "T672-X", "barcode": "T672-LAPTOP"}); !hasCode(err, codeCompanyItemCode) {
		t.Errorf("an Item may not take it as a barcode: %v", err)
	}
	if got := suggestedMasterPrefixes[CompanyItemDoctype]; got != "CI" {
		t.Errorf("company items number from their own series, got prefix %q", got)
	}
	for _, c := range []struct{ life, rate, want float64 }{{5, 40, 5}, {0, 40, 6}, {0, 0.01, 100}, {0, 0, 0}} {
		if got := companyItemLife(c.life, c.rate); got != c.want {
			t.Errorf("companyItemLife(%v, %v) = %v, want %v", c.life, c.rate, got, c.want)
		}
	}
}

// TestCompanyItemIsBoughtNotSold: 672.2. A company item resolves wherever a
// typed code does, a Company use PO takes it, and no sale, goods PO or
// catalogue tool does.
func TestCompanyItemIsBoughtNotSold(t *testing.T) {
	schema := companyItemTestSchema(t)
	insertTestDoc(t, schema, "T672-LAPTOP", CompanyItemDoctype, testCompanyItem("T672-LAPTOP", map[string]interface{}{"useful_life_years": 5.0}))
	insertTestDoc(t, schema, "T672-TEA", CompanyItemDoctype, testCompanyItem("T672-TEA", map[string]interface{}{"kind": companyKindUsedUp, "expense_account_code": "5180"}))
	insertTestDoc(t, schema, "T672-SHIRT", "Item", map[string]interface{}{"code": "T672-SHIRT", "name": "Shirt", "hsn_code": "6205", "gst_rate": 5.0, "sale_price": 999.0})

	laptop, err := ResolveItemBySKU("default", "T672-LAPTOP")
	if err != nil || !laptop.Company || !IsFixedAssetItem("default", laptop.Data) {
		t.Fatalf("the laptop resolves as a fixed asset: %+v %v", laptop, err)
	}
	tea, err := ResolveItemBySKU("default", "T672-TEA")
	if err != nil || !tea.Company || strField(tea.Data, "expense_account") != "5180" || IsFixedAssetItem("default", tea.Data) {
		t.Fatalf("the tea resolves as an expense: %+v %v", tea, err)
	}
	if _, err := ResolveCatalogueItem("default", "T672-TEA"); !hasCode(err, codeCompanyItemCode) {
		t.Errorf("a catalogue tool refuses a company item by name: %v", err)
	}

	po := func(kind string, skus ...string) map[string]interface{} {
		lines := make([]map[string]interface{}, len(skus))
		for i, s := range skus {
			lines[i] = map[string]interface{}{"sku": s, "qty": 1, "rate": 100.0}
		}
		raw, _ := json.Marshal(lines)
		return map[string]interface{}{"po_kind": kind, "items": string(raw)}
	}
	if err := validatePOKindLines("default", "", po(poKindCompanyUse, "T672-LAPTOP", "T672-TEA")); err != nil {
		t.Errorf("Company use takes both: %v", err)
	}
	for _, sku := range []string{"T672-LAPTOP", "T672-TEA"} {
		if err := validatePOKindLines("default", "", po(poKindGoods, sku)); !hasCode(err, codePOKindLine) {
			t.Errorf("a Goods PO refuses %s: %v", sku, err)
		}
		if err := RejectNonSellableItem("default", sku); !hasCode(err, "ASSET-0273") {
			t.Errorf("%s cannot be sold: %v", sku, err)
		}
		if _, err := ResolvePOSQuote("default", QuoteRequest{Location: "T672-LOC", Lines: []QuoteLineRequest{{Sku: sku, Qty: 1, FallbackUnitPrice: 100}}}); !hasCode(err, "ASSET-0273") {
			t.Errorf("the till refuses %s: %v", sku, err)
		}
	}
	if _, err := db.DB.Exec("UPDATE " + schema + ".documents SET status = 'Inactive' WHERE id = 'T672-TEA'"); err != nil {
		t.Fatal(err)
	}
	if err := validatePOKindLines("default", "", po(poKindCompanyUse, "T672-TEA")); !hasCode(err, codePOKindLine) {
		t.Errorf("a switched-off company item goes on no new PO: %v", err)
	}
	found, err := ResolveLineCodes("default", []string{"T672-LAPTOP", "T672-SHIRT", "T672-NOPE"})
	if err != nil || len(found) != 3 {
		t.Fatalf("three codes, three answers: %+v %v", found, err)
	}
	if !found[0].Company || found[0].Name != "T672-LAPTOP name" || found[1].Company || found[2].Company || found[2].Name != "" {
		t.Errorf("an uploaded list tells the two masters apart: %+v", found)
	}
}

// TestCompanyAssetPostsAtReceipt: 672.3. A received laptop goes on the books
// with no one's help; one that cannot post stays Draft and the monthly run
// takes it.
func TestCompanyAssetPostsAtReceipt(t *testing.T) {
	schema := companyItemTestSchema(t)
	pinAssetSetting(t, "default", SettingAssetLowValue, "0")
	insertTestDoc(t, schema, "T672-LAPTOP", CompanyItemDoctype, testCompanyItem("T672-LAPTOP", map[string]interface{}{"depreciation_rate": 40.0}))
	insertTestDoc(t, schema, "T672-ART", CompanyItemDoctype, testCompanyItem("T672-ART", map[string]interface{}{"value_change": valueGains, "appreciation_rate": 6.0}))
	insertTestDoc(t, schema, "T672-V", "Vendor", map[string]interface{}{"code": "T672-V", "name": "T672 Vendor"})
	items, _ := json.Marshal([]map[string]interface{}{{"sku": "T672-LAPTOP", "qty": 2, "rate": 50000.0}, {"sku": "T672-ART", "qty": 1, "rate": 80000.0}})
	insertTestDoc(t, schema, "T672-PO", "PurchaseOrder", map[string]interface{}{"code": "T672-PO", "vendor": "T672-V", "gst_mode": GSTModeExclusive, "po_kind": poKindCompanyUse, "items": string(items)})
	received := []interface{}{
		map[string]interface{}{"sku": "T672-LAPTOP", "qty": 2.0, "accepted_qty": 2.0},
		map[string]interface{}{"sku": "T672-ART", "qty": 1.0, "accepted_qty": 1.0},
	}
	raw, _ := json.Marshal(received)
	insertTestDoc(t, schema, "T672-GRN", "GRN", map[string]interface{}{"code": "T672-GRN", "po_id": "T672-PO", "location": "T672-LOC", "received_items": string(raw)})
	if _, err := PostGRNReceiptWithQC("default", "T672-LOC", received, "system", "T672-GRN"); err != nil {
		t.Fatalf("receive: %v", err)
	}
	n := 0
	register, err := GetAssetRegister("default")
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range register {
		if a.SourceGRN != "T672-GRN" {
			continue
		}
		n++
		want := int64(5000000)
		if a.ItemCode == "T672-ART" {
			want = 8000000
		}
		if a.Status != "Capitalised" || a.CapitalisationDate == "" {
			t.Errorf("asset %s of %s should be on the books, is %s", a.ID, a.ItemCode, a.Status)
		}
		if gl := assetGLNet(t, schema, a.ID); gl["1400"][0] != want {
			t.Errorf("asset %s: Dr 1400 %d, want %d (%v)", a.ID, gl["1400"][0], want, gl)
		}
		data, _, _ := fetchAssetData("default", a.ID)
		if a.ItemCode == "T672-LAPTOP" && (strField(data, "depreciation_method") != assetMethodWDV || numFromInterface(data["wdv_rate"]) != 40 || a.UsefulLifeYears != 6) {
			t.Errorf("the laptop takes its item's 40%% and its life: %v", data)
		}
		if a.ItemCode == "T672-ART" && (a.ValueChange != valueGains || a.AppreciationRate != 6 || a.UsefulLifeYears != 0) {
			t.Errorf("the painting takes its item's gain: %+v", a)
		}
	}
	if n != 3 {
		t.Fatalf("want 3 assets from the receipt, got %d", n)
	}

	// The monthly run: one waiting asset can post now, one still cannot.
	draft := func(id string, cost float64) {
		insertTestDoc(t, schema, id, "Asset", map[string]interface{}{"code": id, "category": "T672 Kit", "cost": cost, "item_code": "T672-LAPTOP", "source_grn": "T672-GRN2", "location": "T672-LOC"})
		db.DB.Exec("UPDATE " + schema + ".documents SET status = 'Draft' WHERE id = '" + id + "'")
	}
	draft("T672-WAIT", 40000)
	draft("T672-NOCOST", 0)
	waiting, err := capitaliseReceivedCompanyAssets("default", schema)
	if err != nil {
		t.Fatal(err)
	}
	if a := registerEntry(t, "T672-WAIT"); a.Status != "Capitalised" {
		t.Errorf("the run puts a waiting asset on the books, it is %s", a.Status)
	}
	stuck := outcomeFor(&AssetDepreciationRunResult{Assets: waiting}, "T672-NOCOST")
	if stuck.Note == "" || registerEntry(t, "T672-NOCOST").Status != "Draft" {
		t.Errorf("an asset with no cost stays Draft and is named: %+v", waiting)
	}
}

// TestAssetAppreciation: 672.4. A gain posts month by month to the reserve and
// never to profit, compounds yearly, shows in the register and the lifecycle,
// restarts from an impairment and is released when the asset is sold.
func TestAssetAppreciation(t *testing.T) {
	schema := companyItemTestSchema(t)
	pinAssetSetting(t, "default", SettingAssetLowValue, "5000") // a small painting still gains; nothing is written off
	insertTestDoc(t, schema, "T672-ART", CompanyItemDoctype, testCompanyItem("T672-ART", map[string]interface{}{"value_change": valueGains, "appreciation_rate": 10.0}))
	insertTestDoc(t, schema, "T672-LAND", CompanyItemDoctype, testCompanyItem("T672-LAND", map[string]interface{}{"value_change": valueSame}))
	capitalised := func(id, item string, cost float64, capDate string) {
		insertTestDoc(t, schema, id, "Asset", map[string]interface{}{"code": id, "category": "T672 Kit", "cost": cost, "item_code": item, "capitalisation_date": capDate, "location": "T672-LOC"})
		db.DB.Exec("UPDATE " + schema + ".documents SET status = 'Draft' WHERE id = '" + id + "'")
		if err := CapitalizeAsset("default", id); err != nil {
			t.Fatalf("capitalise %s with no life: %v", id, err)
		}
	}
	run := func(id string) AssetDepreciationOutcome {
		t.Helper()
		data, _, err := fetchAssetData("default", id)
		if err != nil {
			t.Fatal(err)
		}
		out, err := depreciateAsset("default", schema, id, data, time.Now())
		if err != nil {
			t.Fatalf("run %s: %v", id, err)
		}
		return out
	}
	const art, land = "T672-A1", "T672-A2"
	capitalised(art, "T672-ART", 120000, monthsAgo(14))
	capitalised(land, "T672-LAND", 500000, monthsAgo(14))

	// 10% of 120,000 over year 1 is 1,000 a month; of 132,000, 1,100 in year 2.
	preview, err := PreviewAssetSale("default", art, 150000, "", AssetSaleGST{})
	if err != nil {
		t.Fatal(err)
	}
	if !preview.Appreciation || len(preview.DepreciationFirst) != 14 || preview.Cost != 134200 || preview.AccumulatedDepreciation != 0 || preview.ReserveReleased != 14200 {
		t.Errorf("the sale preview counts the gain still to post: %+v", preview)
	}
	out := run(art)
	if len(out.MonthsPosted) != 14 || out.AppreciationPosted != 14200 || out.AmountPosted != 0 {
		t.Fatalf("14 months, 14,200 of gain and no depreciation: %+v", out)
	}
	if again := run(art); len(again.MonthsPosted) != 0 {
		t.Errorf("a second run posts nothing: %+v", again)
	}
	gl := assetGLNet(t, schema, art)
	if gl["1400"] != [2]int64{13420000, 0} || gl["3500"] != [2]int64{0, 1420000} {
		t.Errorf("Dr 1400 / Cr 3500: %v", gl)
	}
	for _, code := range []string{"1410", "5310", "4300"} {
		if _, there := gl[code]; there {
			t.Errorf("a gain never touches %s: %v", code, gl)
		}
	}
	if e := registerEntry(t, art); e.Cost != 134200 || e.NetBlock != 134200 || e.AccumulatedDepreciation != 0 || e.CalculatedDepreciation != 0 {
		t.Errorf("the register carries the gain: %+v", e)
	}
	lc, err := GetAssetLifecycle("default", art)
	if err != nil {
		t.Fatal(err)
	}
	if lc.Depreciation.Method != "Appreciation" || lc.Depreciation.AppreciationPct != 10 || lc.Depreciation.MonthsPosted != 14 || lc.Depreciation.MonthlyAmount != 1100 || len(lc.Gaps) != 0 {
		t.Errorf("lifecycle: %+v gaps %v", lc.Depreciation, lc.Gaps)
	}
	if y := lc.Schedule[0]; y.Appreciation != 12000 || y.Depreciation != 0 || y.Closing != 132000 || lc.Schedule[1].Opening != 132000 {
		t.Errorf("year 1: %+v", y)
	}

	// An impairment restarts the gain from the new book value: the rest of
	// year 2 (10 months) gains 10% a year of 100,000.
	adj, err := AdjustAsset("default", art, "system", AssetAdjustmentInput{Kind: "Impairment", Amount: 34200, Reason: "Damaged"})
	if err != nil {
		t.Fatalf("impair: %v", err)
	}
	if adj.CarryingAfter != 100000 || math.Abs(adj.MonthlyCharge-833.33) > 0.01 {
		t.Errorf("the gain restarts from 100,000: %+v", adj)
	}

	sold, err := DisposeAssetWithProceeds("default", art, "Sale", 150000, "")
	if err != nil {
		t.Fatalf("sell: %v", err)
	}
	if sold.BookValue != 100000 || sold.GainLoss != 50000 || sold.ReserveReleased != 14200 || !sold.Appreciation {
		t.Errorf("the sale: %+v", sold)
	}
	for _, code := range []string{"1400", "1410", "3500"} {
		if v := assetGLNet(t, schema, art)[code]; v[0] != v[1] {
			t.Errorf("%s should be clear after the sale: %v", code, v)
		}
	}

	// Land stays the same: nothing posts, nothing is missing, it can be revalued.
	if out := run(land); len(out.MonthsPosted) != 0 || out.Note != "" {
		t.Errorf("land posts nothing: %+v", out)
	}
	if lc, err = GetAssetLifecycle("default", land); err != nil || lc.Depreciation.Method != valueSame || len(lc.Schedule) != 0 || len(lc.Gaps) != 0 {
		t.Errorf("land's lifecycle: %+v %v %v", lc.Depreciation, lc.Gaps, err)
	}
	up, err := AdjustAsset("default", land, "system", AssetAdjustmentInput{Kind: "Revaluation", NewValue: 600000, Reason: "Valued"})
	if err != nil || up.ToReserve != 100000 || up.MonthlyCharge != 0 {
		t.Errorf("land can be revalued: %+v %v", up, err)
	}
	if out := run(land); len(out.MonthsPosted) != 0 {
		t.Errorf("and still posts nothing: %+v", out)
	}
}

// TestAppreciationPlanAddsUp: 672.4. The months of a year add up to its gain to
// the paisa, and the plan never runs out.
func TestAppreciationPlanAddsUp(t *testing.T) {
	plan, ok := assetValuePlan(map[string]interface{}{"value_change": valueGains, "appreciation_rate": 7.0, "capitalised_paise": 1000003.0,
		"status": "Capitalised", "capitalisation_date": "2020-04-15"}, "", time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC))
	if !ok || plan.months < plan.monthsDue(time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC))+12 {
		t.Fatalf("the plan always reaches a year past today: %+v", plan)
	}
	// Each year's months add up to the rounded year's gain, whatever does not divide.
	book := int64(1000003)
	for y := 0; y*12 < plan.months; y++ {
		var sum int64
		for i := y*12 + 1; i <= y*12+12; i++ {
			sum += plan.amount(i)
		}
		if want := int64(math.Round(float64(book) * 0.07)); sum != want {
			t.Errorf("year %d gains %d, want %d", y+1, sum, want)
		}
		book += sum
	}
}
