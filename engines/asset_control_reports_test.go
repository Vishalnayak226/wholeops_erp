package engines

import (
	"errors"
	"fmt"
	"math"
	"testing"
	"time"

	"wholeops_erp/db"
)

// 646.14: the asset control reports must explain every asset and still add up
// to the ledger. Each test reads one asset's own figures and then checks the
// whole report against the account it ties to.

func (w assetTagWorld) report(id string, p map[string]string) []map[string]interface{} {
	w.t.Helper()
	def, ok := GetReportDefinition(id)
	if !ok {
		w.t.Fatalf("%s is not registered", id)
	}
	rows, err := def.Run(w.tenant, p)
	if err != nil {
		w.t.Fatalf("%s: %v", id, err)
	}
	for _, r := range rows {
		for _, c := range def.Columns {
			if _, ok := r[c.Key]; !ok {
				w.t.Errorf("%s: column %s has no value", id, c.Key)
			}
		}
	}
	return rows
}

func (w assetTagWorld) wantRow(what string, rows []map[string]interface{}, key, val string, fields map[string]float64) {
	w.t.Helper()
	for _, r := range rows {
		if r[key] != val {
			continue
		}
		for k, v := range fields {
			if got, _ := r[k].(float64); math.Abs(got-v) > 0.001 {
				w.t.Errorf("%s: %s = %v, want %v", what, k, r[k], v)
			}
		}
		return
	}
	w.t.Errorf("%s: no row for %s", what, val)
}

// wantTotal compares a column's total with an account's balance.
func (w assetTagWorld) wantTotal(what string, rows []map[string]interface{}, col, account string, sign float64) {
	w.t.Helper()
	var paise int64
	if err := db.DB.QueryRow("SELECT COALESCE(SUM(debit - credit), 0)::bigint FROM "+w.schema+".gl_postings WHERE account_code = $1", account).Scan(&paise); err != nil {
		w.t.Fatal(err)
	}
	sum := 0.0
	for _, r := range rows {
		n, _ := r[col].(float64)
		sum += n
	}
	if math.Abs(sum-sign*PaiseToRupees(paise)) > 0.01 {
		w.t.Errorf("%s: %s adds to %.2f, account %s holds %.2f", what, col, sum, account, sign*PaiseToRupees(paise))
	}
}

func (w assetTagWorld) post(docType, doc, account, key string, rupees float64, day string) {
	w.t.Helper()
	debit, credit := RupeesToPaise(rupees), int64(0)
	if debit < 0 {
		debit, credit = 0, -debit
	}
	if _, err := db.DB.Exec("INSERT INTO "+w.schema+`.gl_postings (account_code, debit, credit, document_type, document_id, idempotency_key, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, public.erp_day_start($7::date) + interval '10 hours')`, account, debit, credit, docType, doc, key+":"+account, day); err != nil {
		w.t.Fatalf("post %s: %v", key, err)
	}
}

func TestAssetRollForwardTiesToTheLedger(t *testing.T) {
	w := assetTagWorld{newMC1481(t)}
	cat := "Roll " + w.run
	extra := map[string]interface{}{"category": cat, "cost": 1000.0, "useful_life_years": 5.0}
	kept, sold, stock, early := w.asset("Draft", extra), w.asset("Draft", extra), w.asset("Draft", extra), w.asset("Capitalised", extra)
	for _, id := range []string{kept, sold} {
		if err := CapitalizeAsset(w.tenant, id); err != nil {
			t.Fatalf("capitalise: %v", err)
		}
	}
	w.patchDoc(stock, `{"source_issue":"MI-X","source_cost_paise":100000}`)
	if err := CapitalizeAsset(w.tenant, stock); err != nil {
		t.Fatalf("capitalise from stock: %v", err)
	}
	w.post("Asset", early, assetAccFixed, "Asset:"+early+":CAPITALIZE", 1000, "2001-05-10")
	w.post("Asset", early, assetAccAccumulated, "Asset:"+early+":DEP:2001-05", -40, "2001-05-31")
	w.post("Asset", early, assetAccAccumulated, "Asset:"+early+":DEP:"+BusinessToday()[:7], -10, BusinessToday())
	w.post("Asset", early, assetAccFixed, "Asset:"+early+":ADJ:1", 200, BusinessToday())
	if _, err := DisposeAssetWithProceeds(w.tenant, sold, "Scrap", 0, ""); err != nil {
		t.Fatalf("dispose: %v", err)
	}

	rows := w.report("asset-roll-forward", map[string]string{"from": BusinessToday()[:7] + "-01"})
	w.wantRow("this month", rows, "category", cat, map[string]float64{"opening": 1000, "bought": 2000, "from_cwip": 1000, "revalued": 200,
		"disposed": -1000, "other": 0, "closing": 3200, "dep_opening": 40, "dep_closing": 50, "register_gap": -200})
	w.wantTotal("cost", rows, "closing", assetAccFixed, 1)
	w.wantTotal("depreciation", rows, "dep_closing", assetAccAccumulated, -1)

	past := w.report("asset-roll-forward", map[string]string{"from": "2001-06-01", "to": "2001-06-30"})
	w.wantRow("June 2001", past, "category", cat, map[string]float64{"opening": 1000, "bought": 0, "closing": 1000, "dep_opening": 40, "dep_charge": 0})
	def, _ := GetReportDefinition("asset-roll-forward")
	under, err := def.DrillDown(w.tenant, cat, map[string]string{})
	if err != nil || len(under) != 4 {
		t.Errorf("drill-down: %d assets, %v; want 4", len(under), err)
	}
	var v *ValidationError
	if _, err := def.Run(w.tenant, map[string]string{"from": "31/12/2026"}); !errors.As(err, &v) || v.Code != "GLOBAL-0002" {
		t.Errorf("a wrong date: %v", err)
	}
}

func TestCwipAgeingTiesToTheLedger(t *testing.T) {
	w := assetTagWorld{newMC1481(t)}
	day := func(years, days int) string {
		d, _ := time.Parse("2006-01-02", BusinessToday())
		return d.AddDate(-years, 0, -days).Format("2006-01-02")
	}
	shop := w.asset("CWIP", map[string]interface{}{"cwip_budget": 500.0})
	done := w.asset("Capitalised", nil)
	bill := func(asset, on string, paise int, status string) {
		id := w.id("VI")
		w.doc(id, "VendorInvoice", status, map[string]interface{}{"expense_posted": "Yes",
			"expense_lines": []map[string]interface{}{{"cwip_asset": asset, "net_paise": paise - 1800, "tax_paise": 1800, "blocked": true}}})
		if status != "Cancelled" {
			w.post("VendorInvoice", id, cwipAccount, "EXP:"+id, float64(paise)/100, on)
		}
	}
	bill(shop, day(3, 1), 40000, "Posted")
	bill(shop, day(1, 2), 30000, "Posted")
	bill(shop, day(0, 5), 20000, "Posted")
	bill(shop, day(0, 5), 99900, "Cancelled")
	bill(done, day(2, 0), 70000, "Posted")
	w.post("Asset", done, cwipAccount, "Asset:"+done+":CWIP-CAPITALIZE", -700, day(0, 3))
	piece := w.asset("Draft", map[string]interface{}{"source_issue": "none", "source_cost_paise": 12500})
	issue := w.id("MI")
	w.patchDoc(piece, `{"source_issue":"`+issue+`"}`)
	w.post(MaterialIssueDoctype, issue, cwipAccount, "MI:"+issue, 125, day(2, 1))

	rows := w.report("cwip-ageing", map[string]string{"from": day(0, 10)})
	w.wantRow("shop", rows, "asset", shop, map[string]float64{"opening": 700, "added": 200, "capitalised": 0, "closing": 900,
		"over_3": 400, "y1_2": 300, "under_1": 200, "y2_3": 0, "budget": 500, "over_budget": 400})
	w.wantRow("done", rows, "asset", done, map[string]float64{"opening": 700, "capitalised": -700, "closing": 0, "under_1": 0, "y2_3": 0})
	w.wantRow("from stock", rows, "asset", piece, map[string]float64{"opening": 125, "closing": 125, "y2_3": 125})
	w.wantTotal("cwip", rows, "closing", cwipAccount, 1)
	for _, r := range w.report("cwip-ageing", nil) {
		if r["asset"] == piece && r["days"].(int) < 730 {
			t.Errorf("days = %v, want two years", r["days"])
		}
	}
}

func TestGRNIByTypeTiesToTheLedger(t *testing.T) {
	w := assetTagWorld{newMC1481(t)}
	sum := func(rows []map[string]interface{}, kind, col string) float64 {
		for _, r := range rows {
			if r["type"] == kind {
				n, _ := r[col].(float64)
				return n
			}
		}
		return 0
	}
	before := w.report("grni-by-type", nil)
	receipt := func(kind string, rupees float64, days int) string {
		id := w.id("GRN")
		w.doc(id, "GRN", "Submitted", map[string]interface{}{"code": id, "po_kind": kind, "vendor": "V", "location": w.loc})
		d, _ := time.Parse("2006-01-02", BusinessToday())
		w.post("GRN", id, AccountGRNI, "GRN:"+id, -rupees, d.AddDate(0, 0, -days).Format("2006-01-02"))
		return id
	}
	trading, pens := receipt("", 300, 10), receipt(poKindCompanyUse, 80, 95)
	paid := receipt(poKindCompanyUse, 55, 40)
	w.post("GRN", paid, AccountGRNI, "GRNI:"+paid, 55, BusinessToday())
	w.asset("Draft", map[string]interface{}{"source_grn": pens, "cost": 45.0})
	after := w.report("grni-by-type", nil)
	for _, c := range []struct {
		kind, col string
		want      float64
	}{{buyingTypeTrading, "d30", 300}, {buyingTypeTrading, "open", 300}, {poKindCompanyUse, "older", 80}, {poKindCompanyUse, "open", 80}, {poKindCompanyUse, "d60", 0},
		{poKindCompanyUse, "assets", 45}, {buyingTypeTrading, "assets", 0}} {
		if got := sum(after, c.kind, c.col) - sum(before, c.kind, c.col); math.Abs(got-c.want) > 0.001 {
			t.Errorf("%s %s moved by %v, want %v", c.kind, c.col, got, c.want)
		}
	}
	w.wantTotal("grni", after, "open", AccountGRNI, -1)
	def, _ := GetReportDefinition("grni-by-type")
	list, err := def.DrillDown(w.tenant, poKindCompanyUse, map[string]string{})
	found := false
	for _, r := range list {
		if r["receipt"] == trading || r["receipt"] == paid {
			t.Errorf("%v should not be listed", r["receipt"])
		}
		found = found || r["receipt"] == pens
	}
	if err != nil || !found {
		t.Errorf("drill-down misses the open receipt: %v", err)
	}
	for _, r := range w.report("grni", nil) {
		if want := map[interface{}]string{trading: buyingTypeTrading, pens: poKindCompanyUse}[r["grn"]]; want != "" && r["type"] != want {
			t.Errorf("GRNI shows %v as %v, want %s", r["grn"], r["type"], want)
		}
	}
}

func TestLowValueAssetsListWhatWasExpensed(t *testing.T) {
	w := assetTagWorld{newMC1481(t)}
	small := w.asset("Capitalised", map[string]interface{}{"low_value_writeoff": true, "capitalisation_date": "2003-02-10", "cost": 100.0, "custodian": "Asha"})
	w.asset("Capitalised", map[string]interface{}{"capitalisation_date": "2003-02-10"})
	w.asset("Draft", map[string]interface{}{"low_value_writeoff": true, "capitalisation_date": "2003-02-10"})
	w.post("Asset", small, assetAccDepExpense, "Asset:"+small+":DEP:2003-02", 60, "2003-02-28")
	rows := w.report("low-value-assets", map[string]string{"from": "2003-02-01", "to": "2003-02-28"})
	if len(rows) != 1 {
		t.Fatalf("%d rows, want 1: %v", len(rows), rows)
	}
	w.wantRow("small", rows, "asset", small, map[string]float64{"cost": 100, "written_off": 60, "to_write_off": 40})
	if fmt.Sprint(rows[0]["custodian"]) != "Asha" {
		t.Errorf("custodian = %v", rows[0]["custodian"])
	}
}
