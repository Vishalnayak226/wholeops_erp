package engines

import (
	"strings"
	"testing"
	"time"

	"wholeops_erp/db"
)

// Item 646.15: an asset's GST claimed or kept in its cost, and the tax when it
// is sold, all the way to the GST return.

func gstinFor(first14 string) string {
	for _, c := range "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ" {
		if g := first14 + string(c); ValidGSTINChecksum(g) {
			return g
		}
	}
	return ""
}

func rupee(v float64) *float64 { return &v }

func newAssetGSTWorld(t *testing.T) assetTagWorld {
	w := assetTagWorld{newMC1481(t)}
	entity := w.id("LE")
	w.doc(entity, "LegalEntity", "Active", map[string]interface{}{"code": entity, "gstin": gstinFor("27AAPFU0939F1Z"), "state": "Maharashtra"})
	w.patchDoc(w.loc, `{"legal_entity": "`+entity+`", "state": "Maharashtra"}`)
	return w
}

func TestAssetGSTAtCapitalise(t *testing.T) {
	w := newAssetGSTWorld(t)
	for _, c := range []struct {
		name, billed        string
		in                  AssetGSTInput
		fixed, credit, susp int64 // debit less credit on 1400, 1500, 2100
	}{
		{"claimed, already in 1500", itcEligible, AssetGSTInput{ITC: "eligible"}, 10000, 0, -10000},
		{"kept in cost, was in 1500", itcEligible, AssetGSTInput{ITC: itcBlocked, TaxDepreciation: "Yes"}, 11800, -1800, -10000},
		{"kept in cost, bill blocked it", itcBlocked, AssetGSTInput{}, 11800, 0, -11800},
		{"claimed though the bill blocked it", itcBlocked, AssetGSTInput{ITC: itcEligible}, 10000, 1800, -11800},
		{"no GST", itcEligible, AssetGSTInput{Amount: rupee(0)}, 10000, 0, -10000},
	} {
		id := w.asset("Draft", map[string]interface{}{"gst_amount": 18.0, "gst_rate": 18.0, "itc": c.billed, "gst_in_bill": c.billed})
		if err := CapitalizeAssetWithGST(w.tenant, id, 5, c.in); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		w.wantGL(id, "1400", c.fixed)
		w.wantGL(id, "1500", c.credit)
		w.wantGL(id, "2100", c.susp)
		d, _, _ := fetchAssetData(w.tenant, id)
		if assetCostPaise(d) != c.fixed || RupeesToPaise(numFromInterface(d["cost"])) != c.fixed {
			t.Errorf("%s: cost %v, capitalised %v, want %d paise", c.name, d["cost"], d["capitalised_paise"], c.fixed)
		}
	}
	for name, in := range map[string]AssetGSTInput{
		"credit and tax depreciation": {TaxDepreciation: "Yes"},
		"above cost":                  {Amount: rupee(101)},
		"negative":                    {Amount: rupee(-1)},
		"rate":                        {Rate: rupee(41)},
		"date":                        {Date: "04/11/2026"},
		"list value":                  {ITC: "Maybe"},
	} {
		id := w.asset("Draft", map[string]interface{}{"gst_amount": 18.0, "gst_rate": 18.0})
		wantTagCode(t, name, CapitalizeAssetWithGST(w.tenant, id, 5, in), assetGSTCode)
		w.wantGL(id, "1400", 0)
	}
}

func TestAssetGSTComesFromTheOrder(t *testing.T) {
	m := itc42Setup(t)
	for _, itc := range []string{itcEligible, itcBlocked} {
		sku, _ := m.itc42Item(nil)
		po := m.id("PO")
		data := itc42PO(sku, 1000, itc)
		data["code"] = po
		m.doc(po, "PurchaseOrder", "Approved", data)
		if gst, rate, got := assetGSTAtReceipt(m.tenant, po, sku); gst != 180 || rate != 18 || got != itc {
			t.Errorf("%s order: GST %v at %v%%, %s", itc, gst, rate, got)
		}
	}
	if gst, _, _ := assetGSTAtReceipt(m.tenant, "", "X"); gst != 0 {
		t.Errorf("no order gave GST %v", gst)
	}
}

func TestAssetCreditLeftByQuarter(t *testing.T) {
	day := func(s string) time.Time { d, _ := time.Parse("2006-01-02", s); return d }
	for sold, want := range map[string]int64{
		"2026-01-01": 9500, "2026-03-31": 9500, "2026-04-01": 9000, "2026-12-31": 8000, "2027-01-01": 7500, "2030-12-31": 0, "2040-01-01": 0,
	} {
		if got := assetCreditLeft(10000, day("2026-01-01"), day(sold)); got != want {
			t.Errorf("sold %s: %d left, want %d", sold, got, want)
		}
	}
}

func TestAssetSaleGSTReachesTheReturn(t *testing.T) {
	w := newAssetGSTWorld(t)
	today := BusinessToday()
	before, err := GetGSTReturnSummary(w.tenant, today, today)
	if err != nil {
		t.Fatal(err)
	}
	drill0, err := gstReturnDrillDown(w.tenant, today, today)
	if err != nil {
		t.Fatal(err)
	}
	made := map[string]interface{}{"gst_amount": 18.0, "gst_rate": 18.0, "itc": itcEligible, "itc_date": today, "useful_life_years": 5.0, "capitalisation_date": today, "capitalised_paise": 10000.0}
	sell := func(proceeds float64, sale AssetSaleGST) (string, *AssetDisposal) {
		t.Helper()
		id := w.asset("Capitalised", made)
		p, err := PreviewAssetSale(w.tenant, id, proceeds, "", sale)
		if err != nil {
			t.Fatal(err)
		}
		d, err := DisposeAssetWithGST(w.tenant, id, "Sale", proceeds, "", sale)
		if err != nil {
			t.Fatal(err)
		}
		if p.GSTTotal != d.GSTTotal || p.GainLoss != d.GainLoss || len(p.Lines) != len(d.Lines) {
			t.Errorf("preview %+v, posted %+v", p, d)
		}
		w.wantBalanced(id)
		return id, d
	}

	// In state, tax on the price: 236 holds 36, more than the 17.10 of credit left.
	a, d := sell(236, AssetSaleGST{})
	w.wantGL(a, "2200", -1800)
	w.wantGL(a, "2201", -1800)
	w.wantGL(a, "4300", -10000)
	if d.TaxableValue != 200 || d.GainLoss != 100 || d.GSTFromCredit {
		t.Errorf("in state: %+v", d)
	}
	// Out of state, sold low: the credit left (95% of 18) is the tax.
	inv := "AS" + w.run
	if len(inv) > 16 {
		inv = inv[len(inv)-16:]
	}
	b, d := sell(59, AssetSaleGST{BuyerGSTIN: gstinFor("29AAPFU0939F1Z"), InvoiceNo: inv})
	w.wantGL(b, "2202", -1710)
	w.wantGL(b, "5300", 5810)
	if d.TaxableValue != 50 || d.IGST != 17.1 || !d.GSTFromCredit {
		t.Errorf("out of state: %+v", d)
	}
	// Nothing received: no sale, no tax.
	c, d := sell(0, AssetSaleGST{})
	w.wantGL(c, "2200", 0)
	if d.GSTTotal != 0 {
		t.Errorf("scrapped: %+v", d)
	}

	other := w.asset("Capitalised", made)
	for name, sale := range map[string]AssetSaleGST{
		"invoice needed":  {BuyerState: "Karnataka"},
		"invoice used":    {BuyerState: "Karnataka", InvoiceNo: strings.ToLower(inv)},
		"bad GSTIN":       {BuyerGSTIN: "29AAPFU0939F1ZA1"},
		"state and GSTIN": {BuyerGSTIN: gstinFor("29AAPFU0939F1Z"), BuyerState: "Maharashtra", InvoiceNo: "N1"},
		"rate":            {Rate: rupee(50)},
	} {
		_, err := DisposeAssetWithGST(w.tenant, other, "Sale", 118, "", sale)
		wantTagCode(t, name, err, assetGSTCode)
	}
	w.wantGL(other, "1400", 0)

	after, err := GetGSTReturnSummary(w.tenant, today, today)
	if err != nil {
		t.Fatal(err)
	}
	if got := round2(after.TaxableValue - before.TaxableValue); got != 250 {
		t.Errorf("return's taxable value rose %v, want 250", got)
	}
	if got := round2(after.AssetSalesValue - before.AssetSalesValue); got != 250 {
		t.Errorf("asset sales on the return rose %v, want 250", got)
	}
	if got := round2(after.TotalTaxLiability - before.TotalTaxLiability); got != 53.1 {
		t.Errorf("tax on the return rose %v, want 53.1", got)
	}
	if after.TransactionCount-before.TransactionCount != 2 {
		t.Errorf("transactions rose %d, want 2", after.TransactionCount-before.TransactionCount)
	}
	drill1, err := gstReturnDrillDown(w.tenant, today, today)
	if err != nil {
		t.Fatal(err)
	}
	if len(drill1)-len(drill0) != 5 { // two CGST/SGST lines, one IGST, two values
		t.Errorf("details rose %d rows, want 5", len(drill1)-len(drill0))
	}

	ctx, err := newGSTR1Ctx(w.tenant)
	if err != nil {
		t.Fatal(err)
	}
	docs, err := gstr1AssetSales(ctx, today, today)
	if err != nil {
		t.Fatal(err)
	}
	section := map[string]string{}
	for _, doc := range docs {
		section[strings.TrimPrefix(doc.key, "Asset:")] = doc.section()
	}
	if section[a] != "b2cs" || section[b] != "b2b" || section[c] != "" {
		t.Errorf("GSTR-1 tables: %q %q %q", section[a], section[b], section[c])
	}
}

// Each step's audit row names the person who did it, never "system".
func TestAssetStepsNameTheirPerson(t *testing.T) {
	w := newAssetGSTWorld(t)
	id := w.asset("Draft", map[string]interface{}{})
	if err := CapitalizeAssetWithGST(w.tenant, id, 5, AssetGSTInput{Actor: "cap-" + w.run}); err != nil {
		t.Fatal(err)
	}
	if err := TransferAssetTo(w.tenant, id, w.loc, "", "", "move-"+w.run); err != nil {
		t.Fatal(err)
	}
	if _, err := DisposeAssetWithGST(w.tenant, id, "Scrap", 0, "", AssetSaleGST{Actor: "sell-" + w.run}); err != nil {
		t.Fatal(err)
	}
	schema, err := db.GetTenantSchema(w.tenant)
	if err != nil {
		t.Fatal(err)
	}
	for _, who := range []string{"cap-", "move-", "sell-"} {
		var n int
		if err := db.DB.QueryRow(`SELECT count(*) FROM `+schema+`.audit_logs WHERE entity_type = 'Asset' AND entity_id = $1 AND user_id = $2`, id, who+w.run).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n == 0 {
			t.Errorf("no audit row names %s%s", who, w.run)
		}
	}
}
