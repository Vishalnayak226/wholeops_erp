package engines

import (
	"testing"

	"wholeops_erp/db"
)

// Item 646.17: the Income-tax Act's block sums, and that they reach the report.

func TestTaxBookSettings(t *testing.T) {
	m, bad := parseTaxRates("Computers=40, Chairs = 10% Furniture and fittings; Land=0")
	if bad != "" || m["computers"].name != "Computers 40%" || m["chairs"].name != "Furniture and fittings 10%" || m["land"].rate != 0 {
		t.Errorf("rates %v, bad %q", m, bad)
	}
	for _, s := range []string{"Computers", "=40", "Computers=", "Computers=forty", "Computers=101", "Computers=-1"} {
		if _, bad := parseTaxRates(s); bad == "" {
			t.Errorf("%q was accepted", s)
		}
	}
	day, o, bad := parseTaxOpening("2026-04-01, Furniture and fittings 10%=250000; Computers 40=90000.50")
	if bad != "" || day != "2026-04-01" || o["furniture and fittings 10%"].paise != 25000000 || o["computers 40%"].paise != 9000050 {
		t.Errorf("opening %s %v, bad %q", day, o, bad)
	}
	for _, s := range []string{"2026-04-02, Computers 40=1", "Computers 40=1", "2026-04-01, Computers=1", "2026-04-01, Computers 40=x", "2026-04-01, Computers 40=-1"} {
		if _, _, bad := parseTaxOpening(s); bad == "" {
			t.Errorf("%q was accepted", s)
		}
	}
	db.InitDB(testConnStr())
	pinAssetSetting(t, "default", SettingAssetTaxRates, "")
	if err := SetSetting("default", SettingAssetTaxRates, "Computers=forty", "system"); validationCode(err) != "GLOBAL-0002" {
		t.Errorf("a bad rate was saved: %v", err)
	}
}

func TestTaxBlockYears(t *testing.T) {
	block := taxBlock{"Plant 40%", 40}
	at := func(used string, cost int64) taxAsset { return taxAsset{used: used, cost: cost, block: block} }
	sold := func(a taxAsset, day string, received int64) taxAsset { a.sold, a.received = day, received; return a }
	const k = "plant 40%"
	check := func(name string, got *taxYear, opening, dep, closing, gain, loss int64) {
		t.Helper()
		if got == nil {
			t.Fatalf("%s: no block", name)
		}
		if got.opening != opening || got.depreciation != dep || got.closing != closing || got.gain != gain || got.loss != loss {
			t.Errorf("%s: %+v, want opening %d, depreciation %d, closing %d, gain %d, loss %d", name, *got, opening, dep, closing, gain, loss)
		}
	}
	// 3 October to 31 March is 180 days, 4 October 179.
	if a, b := at("2025-10-03", 0).daysUsed(), at("2025-10-04", 0).daysUsed(); a != 180 || b != 179 {
		t.Errorf("days %d and %d, want 180 and 179", a, b)
	}
	two := []taxAsset{at("2025-04-10", 100000), at("2025-10-04", 50000)}
	check("full and half", taxBookYear(two, "", nil, 2025)[k], 0, 50000, 100000, 0, 0)
	check("next year", taxBookYear(two, "", nil, 2026)[k], 100000, 40000, 60000, 0, 0)
	one := []taxAsset{sold(two[0], "2026-05-01", 30000), two[1]}
	check("the money received comes off", taxBookYear(one, "", nil, 2026)[k], 100000, 28000, 42000, 0, 0)
	one[0].received = 130000
	check("more than the block", taxBookYear(one, "", nil, 2026)[k], 100000, 0, 0, 30000, 0)
	all := []taxAsset{sold(two[0], "2026-05-01", 30000), sold(two[1], "2026-06-01", 0)}
	check("the block is empty", taxBookYear(all, "", nil, 2026)[k], 100000, 0, 0, 0, 70000)
	late := []taxAsset{at("2025-04-10", 100000), at("2025-12-01", 50000)}
	late[0] = sold(late[0], "2025-12-31", 120000)
	check("late additions left after sales", taxBookYear(late, "", nil, 2025)[k], 0, 6000, 24000, 0, 0)

	open := map[string]taxOpening{k: {block, 80000}}
	check("opening, no register", taxBookYear(nil, "2026-04-01", open, 2026)[k], 80000, 32000, 48000, 0, 0)
	check("opening replaces older cost", taxBookYear(two, "2026-04-01", open, 2026)[k], 80000, 32000, 48000, 0, 0)
	check("opening, then a sale", taxBookYear([]taxAsset{sold(two[0], "2026-05-01", 30000), two[1]}, "2026-04-01", open, 2026)[k], 80000, 20000, 30000, 0, 0)
}

func TestIncomeTaxDepreciationReport(t *testing.T) {
	w := newAssetGSTWorld(t)
	category := "TaxCat" + w.run
	pinAssetSetting(t, "default", SettingAssetTaxRates, category+"=40 Plant"+w.run)
	pinAssetSetting(t, "default", SettingAssetTaxOpening, "")
	pinAssetSetting(t, "default", SettingAssetLowValue, "5000")
	today := BusinessToday()
	mk := func(extra map[string]interface{}) string {
		extra["category"] = category
		id := w.asset("Draft", extra)
		if err := CapitalizeAssetWithLife(w.tenant, id, 5); err != nil {
			t.Fatal(err)
		}
		return id
	}
	// GST kept in cost counts; the low-value write-off does not touch the block.
	mk(map[string]interface{}{"gst_amount": 18.0, "gst_rate": 18.0, "itc": itcBlocked, "gst_in_bill": itcBlocked})
	sell := mk(map[string]interface{}{"gst_amount": 18.0, "gst_rate": 18.0, "itc": itcEligible, "gst_in_bill": itcEligible})
	if _, err := DisposeAssetWithGST(w.tenant, sell, "Sale", 59, "", AssetSaleGST{}); err != nil {
		t.Fatal(err)
	}
	rows, err := incomeTaxDepreciation(w.tenant, map[string]string{})
	if err != nil {
		t.Fatal(err)
	}
	block := "Plant" + w.run + " 40%"
	var row map[string]interface{}
	for _, r := range rows {
		if r["block"] == block {
			row = r
		}
	}
	if row == nil {
		t.Fatalf("no row for %s", block)
	}
	if got := row["added"].(float64) + row["added_late"].(float64); got != 218 {
		t.Errorf("added %v, want 218 (118 with its GST, 100 without)", got)
	}
	d, _, _ := fetchAssetData(w.tenant, sell)
	tax := numFromInterface(d["disposal_cgst"]) + numFromInterface(d["disposal_sgst"])
	if got := row["received"].(float64); got != round2(59-tax) || tax == 0 {
		t.Errorf("sold for %v with GST %v, want the price without it", got, tax)
	}
	if got, want := row["closing"].(float64), round2(218-row["received"].(float64)-row["depreciation"].(float64)); got != want || row["depreciation"].(float64) <= 0 {
		t.Errorf("closing %v, want %v: %v", got, want, row)
	}
	if row["book_net"].(float64) != 118 || row["difference"].(float64) != round2(118-row["closing"].(float64)) {
		t.Errorf("beside the books: %v", row)
	}
	list, err := incomeTaxBlockAssets(w.tenant, block, map[string]string{"as_on": today})
	if err != nil || len(list) != 2 {
		t.Errorf("details %v, %v", list, err)
	}
	_, err = incomeTaxDepreciation(w.tenant, map[string]string{"as_on": "2999-01-01"})
	wantTagCode(t, "a year not started", err, "GLOBAL-0002")
	pinAssetSetting(t, "default", SettingAssetTaxOpening, "2026-04-01, Plant 40=1")
	_, err = incomeTaxDepreciation(w.tenant, map[string]string{"as_on": "2020-01-01"})
	wantTagCode(t, "before the opening values", err, "GLOBAL-0002")
}
