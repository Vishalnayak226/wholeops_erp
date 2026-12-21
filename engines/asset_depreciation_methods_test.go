package engines

import (
	"context"
	"testing"
	"wholeops_erp/db"
)

// Items 618.3 and 618.4: a low-value asset is written off in the month it is
// capitalised, and an asset in a category with a WDV rate depreciates on its
// written-down value. Both are stamped at capitalisation, so an asset already
// on the books keeps its straight-line plan.

// pinAssetSetting sets one of a client's settings for this test and puts the
// old value back after it.
func pinAssetSetting(t *testing.T, tenantID, key, value string) {
	t.Helper()
	old := rawSetting(tenantID, key)
	if err := SetSetting(tenantID, key, value, "system"); err != nil {
		t.Fatalf("set %s=%q: %v", key, value, err)
	}
	t.Cleanup(func() { SetSetting(tenantID, key, old, "system") })
}

func planSum(p assetDepPlan, from, to int) int64 {
	var s int64
	for i := from; i <= to; i++ {
		s += p.amount(i)
	}
	return s
}

func TestAssetDepreciationMethods(t *testing.T) {
	t.Run("rates setting", func(t *testing.T) {
		m, bad := parseWDVRates(" Computers=40, furniture = 10% ; Plant=15")
		if bad != "" || m["computers"] != 40 || m["furniture"] != 10 || m["plant"] != 15 {
			t.Fatalf("got %v, bad %q", m, bad)
		}
		for _, s := range []string{"Computers", "Computers=0", "Computers=100", "=40", "Computers=forty"} {
			if _, bad := parseWDVRates(s); bad == "" {
				t.Errorf("%q should be refused", s)
			}
		}
	})

	wdv := func() map[string]interface{} {
		return map[string]interface{}{"status": "Capitalised", "capitalised_paise": float64(10000000), "useful_life_years": float64(3),
			"capitalisation_date": "2025-01-10", "depreciation_method": "WDV", "wdv_rate": float64(40)}
	}
	t.Run("WDV plan", func(t *testing.T) {
		p, ok := assetDepreciationPlan(wdv(), "")
		if !ok || p.method() != "WDV" || p.months != 36 {
			t.Fatalf("plan %+v ok %v", p, ok)
		}
		// Rs 1,00,000 at 40%: 40,000 in year 1, 24,000 in year 2, and year 3
		// ends the life by writing off what is left.
		if y1, y2, all := planSum(p, 1, 12), planSum(p, 13, 24), planSum(p, 1, 36); y1 != 4000000 || y2 != 2400000 || all != 10000000 {
			t.Fatalf("year 1 %d, year 2 %d, all %d", y1, y2, all)
		}
		if p.amount(25) != 120000 || p.amount(36) != 2280000 {
			t.Fatalf("month 25 %d, month 36 %d", p.amount(25), p.amount(36))
		}
	})
	t.Run("WDV restarts from an impairment", func(t *testing.T) {
		d := wdv()
		d["dep_rebases"] = []interface{}{map[string]interface{}{"idx": float64(13), "per": float64(1), "last": float64(1), "book": float64(5000000)}}
		p, _ := assetDepreciationPlan(d, "")
		if y1, y2, rest := planSum(p, 1, 12), planSum(p, 13, 24), planSum(p, 13, 36); y1 != 4000000 || y2 != 2000000 || rest != 5000000 {
			t.Fatalf("year 1 %d, year 2 %d, months 13-36 %d", y1, y2, rest)
		}
	})
	t.Run("low value and old assets", func(t *testing.T) {
		d := wdv()
		d["low_value_writeoff"] = true
		if p, ok := assetDepreciationPlan(d, ""); !ok || p.months != 1 || p.amount(1) != 10000000 || p.method() != "Low value" {
			t.Fatalf("low value plan %+v", p)
		}
		old := wdv()
		delete(old, "depreciation_method")
		delete(old, "wdv_rate")
		if p, _ := assetDepreciationPlan(old, ""); p.method() != "Straight line" || p.amount(1) != 10000000/36 || planSum(p, 1, 36) != 10000000 {
			t.Fatalf("an unstamped asset must stay straight line: %+v", p)
		}
	})

	db.InitDB(testConnStr())
	schema, _ := db.GetTenantSchema("default")
	cleanup := func() {
		db.DB.Exec("DELETE FROM " + schema + ".gl_postings WHERE document_type = 'Asset' AND document_id LIKE 'T618D-%'")
		db.DB.Exec("DELETE FROM " + schema + ".documents WHERE id LIKE 'T618D-%'")
	}
	cleanup()
	defer cleanup()
	pinAssetSetting(t, "default", SettingAssetLowValue, "5000")
	pinAssetSetting(t, "default", SettingAssetWDVRates, "Computers=40, Furniture=10")

	t.Run("stamp", func(t *testing.T) {
		cases := []struct {
			category string
			rupees   float64
			low      bool
			rate     float64
		}{{"Computers", 4999.99, true, 0}, {" computers ", 60000, false, 40}, {"Furniture", 5000, false, 10}, {"Vehicles", 60000, false, 0}}
		for _, c := range cases {
			d := map[string]interface{}{"category": c.category, "depreciation_method": "WDV", "wdv_rate": float64(99)}
			stampAssetDepreciationMethod("default", d, RupeesToPaise(c.rupees))
			if (d["low_value_writeoff"] == true) != c.low || numFromInterface(d["wdv_rate"]) != c.rate || (c.rate > 0) != (d["depreciation_method"] == "WDV") {
				t.Errorf("%q at %.2f: %v", c.category, c.rupees, d)
			}
		}
		if err := SetSetting("default", SettingAssetWDVRates, "Computers=forty", "system"); validationCode(err) != "GLOBAL-0002" {
			t.Fatalf("a bad rate list must be refused, got %v", err)
		}
	})

	t.Run("posted to the books", func(t *testing.T) {
		insertTestDoc(t, schema, "T618D-PC", "Asset", map[string]interface{}{"code": "T618D-PC", "category": "Computers", "cost": float64(60000),
			"useful_life_years": float64(1), "capitalisation_date": "2019-01-15", "location": "HQ"})
		insertTestDoc(t, schema, "T618D-CHAIR", "Asset", map[string]interface{}{"code": "T618D-CHAIR", "category": "Furniture", "cost": float64(3000),
			"useful_life_years": float64(5), "capitalisation_date": "2019-01-15", "location": "HQ"})
		db.DB.Exec("UPDATE " + schema + ".documents SET status = 'Draft' WHERE id LIKE 'T618D-%'")
		if lc, err := GetAssetLifecycle("default", "T618D-PC"); err != nil || lc.Depreciation.Method != "WDV" || lc.Depreciation.WDVRate != 40 {
			t.Fatalf("a Draft's preview must show the plan it will take: %+v %v", lc, err)
		}
		for _, id := range []string{"T618D-PC", "T618D-CHAIR"} {
			if err := CapitalizeAsset("default", id); err != nil {
				t.Fatalf("capitalise %s: %v", id, err)
			}
		}
		pc, _, _ := fetchAssetData("default", "T618D-PC")
		chair, _, _ := fetchAssetData("default", "T618D-CHAIR")
		if pc["depreciation_method"] != "WDV" || chair["low_value_writeoff"] != true {
			t.Fatalf("stamps: pc %v, chair %v", pc, chair)
		}
		result, err := RunAssetDepreciation(context.Background(), "default")
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		// WDV over one year at 40%: 2,000 a month, the last month writing off the rest.
		if o := outcomeFor(result, "T618D-PC"); len(o.MonthsPosted) != 12 || o.AmountPosted != 60000 {
			t.Fatalf("pc outcome %+v", o)
		}
		if gl := assetGLNet(t, schema, "T618D-PC"); gl["1410"][1] != 6000000 {
			t.Fatalf("pc 1410 %v", gl["1410"])
		}
		if o := outcomeFor(result, "T618D-CHAIR"); len(o.MonthsPosted) != 1 || o.MonthsPosted[0] != "2019-01" || o.AmountPosted != 3000 {
			t.Fatalf("chair outcome %+v", o)
		}
		if lc, err := GetAssetLifecycle("default", "T618D-CHAIR"); err != nil || lc.Depreciation.Method != "Low value" || lc.Depreciation.TotalMonths != 1 {
			t.Fatalf("chair lifecycle %+v %v", lc, err)
		}
	})
}
