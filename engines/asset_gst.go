// GST on fixed assets (646.15): the input credit when one is bought and
// capitalised, and the output tax or credit returned when one is sold.

package engines

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
	"wholeops_erp/db"
)

// Item 646.15: GST on fixed assets.
//
// On the way in, each asset is Eligible (its GST is input credit in 1500) or
// Blocked (its GST is part of its cost). Section 16(3) of the CGST Act allows
// the credit only when income-tax depreciation is not claimed on that GST.
//
// On the way out, section 18(6) asks for the higher of the tax on the sale
// value and the credit taken less 5% for every quarter or part of one since
// the bill (Rule 40(2)). What was received includes the tax.

const (
	assetGSTCode = "ASSET-1743"

	assetOutputCGST = "2200"
	assetOutputSGST = "2201"
	assetOutputIGST = "2202"
	assetInputGST   = "1500"

	maxAssetGSTRate = 40
)

func assetGSTRefused(sub, format string, args ...interface{}) error {
	return &ValidationError{Code: assetGSTCode, SubFor: sub, Message: fmt.Sprintf(format, args...)}
}

// AssetGSTInput is what the capitalise panel sends. A nil or blank value keeps
// what the asset has from its receipt or its record.
type AssetGSTInput struct {
	ITC             string   `json:"itc"`
	Amount          *float64 `json:"gst_amount"`
	Rate            *float64 `json:"gst_rate"`
	Date            string   `json:"itc_date"`
	TaxDepreciation string   `json:"tax_depreciation_on_gst"`
	Actor           string   `json:"-"` // who capitalises, for the audit row
}

// assetGSTOption reads a fixed-list value whatever its case.
func assetGSTOption(sub, v string, options ...string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", nil
	}
	for _, o := range options {
		if strings.EqualFold(o, v) {
			return o, nil
		}
	}
	return "", assetGSTRefused(sub, "%s is %s.", sub, strings.Join(options, " or "))
}

func finiteBetween(v, low, high float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= low && v <= high
}

// applyAssetGST stamps the asset's GST and gives the cost it is capitalised at
// with the entry lines beside the base Dr 1400 / Cr clearing. A bill whose
// credit was blocked left its GST in 2100; any other bill put it in 1500
// (gst_in_bill, set at receipt).
func applyAssetGST(data map[string]interface{}, costPaise int64, in AssetGSTInput) (int64, map[string]int64, map[string]int64, error) {
	amount := numFromInterface(data["gst_amount"])
	if in.Amount != nil {
		amount = *in.Amount
	}
	if !finiteBetween(amount, 0, PaiseToRupees(costPaise)) {
		return 0, nil, nil, assetGSTRefused("GST", "GST must be zero or more, and not above the cost.")
	}
	gst := RupeesToPaise(amount)
	if gst == 0 {
		for _, k := range []string{"gst_amount", "gst_rate", "itc", "itc_date", "tax_depreciation_on_gst", "gst_in_bill"} {
			delete(data, k)
		}
		return costPaise, nil, nil, nil
	}
	itc, err := assetGSTOption("GST credit", firstNonEmpty(in.ITC, strField(data, "itc"), itcEligible), itcEligible, itcBlocked)
	if err != nil {
		return 0, nil, nil, err
	}
	taxDep, err := assetGSTOption("Tax depreciation on GST", firstNonEmpty(in.TaxDepreciation, strField(data, "tax_depreciation_on_gst"), "No"), "Yes", "No")
	if err != nil {
		return 0, nil, nil, err
	}
	if itc == itcEligible && taxDep == "Yes" {
		return 0, nil, nil, assetGSTRefused("GST credit", "GST can be claimed as credit or depreciated for income tax, not both. Choose Blocked, or No for tax depreciation.")
	}
	rate := numFromInterface(data["gst_rate"])
	if in.Rate != nil {
		rate = *in.Rate
	}
	if rate == 0 && costPaise > 0 { // not given: what the amount works out to
		if r := math.Round(float64(gst)*10000/float64(costPaise)) / 100; r <= maxAssetGSTRate {
			rate = r
		}
	}
	if !finiteBetween(rate, 0, maxAssetGSTRate) {
		return 0, nil, nil, assetGSTRefused("GST %", "GST %% must be between 0 and %d.", maxAssetGSTRate)
	}
	date := firstNonEmpty(strings.TrimSpace(in.Date), strField(data, "itc_date"), strField(data, "acquisition_date"), strField(data, "capitalisation_date"), BusinessToday())
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return 0, nil, nil, assetGSTRefused("GST credit from", "Use a date like 2026-11-04.")
	}
	data["gst_amount"], data["gst_rate"], data["itc"], data["itc_date"], data["tax_depreciation_on_gst"] = PaiseToRupees(gst), rate, itc, date, taxDep

	billedBlocked := strField(data, "gst_in_bill") == itcBlocked
	switch {
	case itc == itcBlocked && billedBlocked:
		return costPaise + gst, map[string]int64{assetAccFixed: gst}, map[string]int64{AccountAPSuspense: gst}, nil
	case itc == itcBlocked:
		return costPaise + gst, map[string]int64{assetAccFixed: gst}, map[string]int64{assetInputGST: gst}, nil
	case billedBlocked:
		return costPaise, map[string]int64{assetInputGST: gst}, map[string]int64{AccountAPSuspense: gst}, nil
	}
	return costPaise, nil, nil, nil
}

// addPaise adds more's amounts into m.
func addPaise(m, more map[string]int64) {
	for k, v := range more {
		m[k] += v
	}
}

// assetGSTAtReceipt is one unit's GST on the purchase order that bought it:
// the amount, the rate and whether the bill's credit is blocked.
func assetGSTAtReceipt(tenantID, poID, sku string) (amount, rate float64, itc string) {
	if poID == "" || sku == "" {
		return 0, 0, ""
	}
	po, _, err := fetchDocData(tenantID, "PurchaseOrder", poID)
	if err != nil {
		return 0, 0, ""
	}
	preview, err := PreviewPurchaseOrder(tenantID, po)
	if err != nil {
		return 0, 0, ""
	}
	itc = itcEligible
	split := GetSettingBool(tenantID, SettingITC)
	qty, tax := 0, 0.0
	for _, l := range preview.Lines {
		if l.SKU != sku || l.Error != "" {
			continue
		}
		qty += l.Qty + l.FreeQty
		tax += l.TaxAmount
		rate = l.GSTRate
		if split && l.ITC == itcBlocked {
			itc = itcBlocked
		}
	}
	if qty <= 0 || tax <= 0 {
		return 0, 0, ""
	}
	return round2(tax / float64(qty)), rate, itc
}

// cwipGST is the GST claimed as credit on the bills charged to a CWIP asset,
// and the date of the last of them.
func cwipGST(q assetRowQuerier, schema, assetID string) (paise int64, date string, err error) {
	err = q.QueryRow(fmt.Sprintf(`SELECT COALESCE(SUM((l->>'tax_paise')::bigint), 0),
		COALESCE(MAX(COALESCE(NULLIF(d.data->>'invoice_date', ''), to_char(d.created_at, 'YYYY-MM-DD'))), '')
		FROM %s.documents d,
		     jsonb_array_elements(CASE WHEN jsonb_typeof(d.data->'expense_lines') = 'array' THEN d.data->'expense_lines' ELSE '[]'::jsonb END) l
		WHERE d.doctype = 'VendorInvoice' AND d.deleted_at IS NULL AND d.status <> 'Cancelled'
		  AND d.data->>'expense_posted' = 'Yes' AND NOT COALESCE((l->>'blocked')::boolean, false) AND l->>'cwip_asset' = $1`, schema), assetID).Scan(&paise, &date)
	return paise, date, err
}

// CWIPClaimedGST is cwipGST for the capitalise panel, in rupees.
func CWIPClaimedGST(tenantID, assetID string) (float64, string, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return 0, "", err
	}
	paise, date, err := cwipGST(db.DB, schema, assetID)
	return PaiseToRupees(paise), date, err
}

// assetRowQuerier is db.DB or a transaction.
type assetRowQuerier interface {
	QueryRow(query string, args ...interface{}) *sql.Row
}

// AssetSaleGST is the tax side of a disposal. A nil rate takes the rate the
// asset was bought at.
type AssetSaleGST struct {
	Rate       *float64 `json:"gst_rate"`
	BuyerGSTIN string   `json:"buyer_gstin"`
	BuyerState string   `json:"buyer_state"`
	InvoiceNo  string   `json:"invoice_no"`
	Actor      string   `json:"-"` // who disposes, for the audit row
}

// assetSaleTax is the output tax a disposal posts, in paise. Taxable is zero
// when the sale carries no GST.
type assetSaleTax struct {
	Rate                         float64
	Taxable, OnValue, Floor      int64
	CGST, SGST, IGST             int64
	POS, BuyerGSTIN, InvoiceNo   string
	Interstate, FromCreditOnBill bool
}

func (t assetSaleTax) total() int64 { return t.CGST + t.SGST + t.IGST }

func (t assetSaleTax) credits() map[string]int64 {
	return map[string]int64{assetOutputCGST: t.CGST, assetOutputSGST: t.SGST, assetOutputIGST: t.IGST}
}

// assetCreditLeft is the input credit still to be returned when an asset is
// sold on day: 5% off for every quarter or part of one since from (Rule 40(2)).
func assetCreditLeft(credit int64, from, day time.Time) int64 {
	quarters := int64(1)
	for quarters < 20 && !from.AddDate(0, int(3*quarters), 0).After(day) {
		quarters++
	}
	return (credit*(100-5*quarters) + 50) / 100
}

// assetSaleGST works the tax out. strict is the posting call, which also needs
// the invoice number; the preview shows figures while the form is being filled.
func assetSaleGST(q assetRowQuerier, tenantID, schema, assetID string, data map[string]interface{}, proceeds int64, in AssetSaleGST, strict bool) (assetSaleTax, error) {
	var t assetSaleTax
	bought := numFromInterface(data["gst_rate"])
	t.Rate = bought
	if in.Rate != nil {
		t.Rate = *in.Rate
	}
	if !finiteBetween(t.Rate, 0, maxAssetGSTRate) {
		return t, assetGSTRefused("GST %", "GST %% must be between 0 and %d.", maxAssetGSTRate)
	}
	if proceeds <= 0 {
		return t, nil
	}
	t.OnValue = int64(math.Round(float64(proceeds) * t.Rate / (100 + t.Rate)))
	if credit := RupeesToPaise(numFromInterface(data["gst_amount"])); credit > 0 && strField(data, "itc") == itcEligible {
		from, err := time.Parse("2006-01-02", firstNonEmpty(strField(data, "itc_date"), strField(data, "acquisition_date"), strField(data, "capitalisation_date")))
		if err == nil {
			today, _ := time.Parse("2006-01-02", BusinessToday())
			t.Floor = assetCreditLeft(credit, from, today)
		}
	}
	tax := t.OnValue
	if t.Floor > tax {
		tax, t.FromCreditOnBill = t.Floor, true
	}
	if tax == 0 {
		return t, nil // no GST on this sale
	}
	t.Taxable = proceeds - t.OnValue
	if t.Rate == 0 {
		t.Rate = bought // the return still names the rate the credit was taken at
	}

	t.BuyerGSTIN = strings.ToUpper(strings.TrimSpace(in.BuyerGSTIN))
	if t.BuyerGSTIN != "" && (!gstinPattern.MatchString(t.BuyerGSTIN) || !ValidGSTINChecksum(t.BuyerGSTIN)) {
		return t, assetGSTRefused("Buyer GSTIN", "That buyer GSTIN is not valid.")
	}
	store, err := LocationStateCode(tenantID, strField(data, "location"))
	if err != nil {
		store = ""
	}
	t.POS = StateCodeFromGSTIN(t.BuyerGSTIN)
	if state := strings.TrimSpace(in.BuyerState); state != "" {
		code := stateCodeIn(state)
		if code == "" {
			return t, assetGSTRefused("Buyer's state", "That state is not known.")
		}
		if t.POS != "" && t.POS != code {
			return t, assetGSTRefused("Buyer's state", "The buyer's state does not match the GSTIN.")
		}
		t.POS = code
	}
	t.POS = firstNonEmpty(t.POS, store)
	t.Interstate = store != "" && t.POS != store
	if t.Interstate {
		t.IGST = tax
	} else {
		t.CGST = tax / 2
		t.SGST = tax - t.CGST
	}

	t.InvoiceNo = strings.TrimSpace(in.InvoiceNo)
	if len(t.InvoiceNo) > 16 {
		return t, assetGSTRefused("Invoice no.", "The invoice number can be 16 characters at most.")
	}
	if t.InvoiceNo == "" {
		if strict && (t.BuyerGSTIN != "" || t.Interstate) {
			return t, assetGSTRefused("Invoice no.", "Enter the invoice number: this sale goes on the GST return by invoice.")
		}
		return t, nil
	}
	var used bool
	if err := q.QueryRow(fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %s.documents WHERE deleted_at IS NULL AND id <> $2 AND
		((doctype = 'SalesInvoice' AND (LOWER(id) = LOWER($1) OR LOWER(data->>'invoice_number') = LOWER($1)))
		 OR (doctype = 'Asset' AND LOWER(data->>'disposal_invoice_no') = LOWER($1))))`, schema), t.InvoiceNo, assetID).Scan(&used); err != nil {
		return t, err
	}
	if used {
		return t, assetGSTRefused("Invoice no.", "Invoice %s is already used.", t.InvoiceNo)
	}
	return t, nil
}

// lockAssetInvoiceNo makes two sales with one invoice number wait for each other.
func lockAssetInvoiceNo(tx *sql.Tx, schema, no string) error {
	if no = strings.ToLower(strings.TrimSpace(no)); no == "" {
		return nil
	}
	_, err := tx.Exec(`SELECT pg_advisory_xact_lock(hashtext($1))`, schema+":asset-sale-invoice:"+no)
	return err
}

// stamp keeps the sale's tax on the asset for the GST return.
func (t assetSaleTax) stamp(data map[string]interface{}) {
	if t.total() == 0 {
		return
	}
	data["disposal_gst_rate"], data["disposal_taxable_value"] = t.Rate, PaiseToRupees(t.Taxable)
	data["disposal_cgst"], data["disposal_sgst"], data["disposal_igst"] = PaiseToRupees(t.CGST), PaiseToRupees(t.SGST), PaiseToRupees(t.IGST)
	for k, v := range map[string]string{"disposal_buyer_gstin": t.BuyerGSTIN, "disposal_buyer_state": t.POS, "disposal_invoice_no": t.InvoiceNo} {
		if v != "" {
			data[k] = v
		}
	}
}

// show puts the tax on a disposal's answer.
func (t assetSaleTax) show(d *AssetDisposal) {
	d.GSTRate, d.TaxableValue, d.GSTTotal = t.Rate, PaiseToRupees(t.Taxable), PaiseToRupees(t.total())
	d.CGST, d.SGST, d.IGST = PaiseToRupees(t.CGST), PaiseToRupees(t.SGST), PaiseToRupees(t.IGST)
	d.GSTFromCredit = t.FromCreditOnBill
}

// assetSale is one asset sold with GST, for every GST return reader.
type assetSale struct {
	ID, Date, Location, ItemCode, Name string
	BuyerGSTIN, POS, InvoiceNo         string
	Rate                               float64
	Taxable, CGST, SGST, IGST, Value   int64
}

// assetSalesBetween lists the assets sold with GST from start to end.
func assetSalesBetween(schema, start, end string) ([]assetSale, error) {
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT id, data FROM %s.documents
		WHERE doctype = 'Asset' AND status = 'Disposed' AND deleted_at IS NULL
		  AND data ? 'disposal_taxable_value' AND data->>'disposal_date' BETWEEN $1 AND $2
		ORDER BY data->>'disposal_date', id`, schema), start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []assetSale
	for rows.Next() {
		var id string
		var raw []byte
		if err := rows.Scan(&id, &raw); err != nil {
			return nil, err
		}
		var d map[string]interface{}
		if err := json.Unmarshal(raw, &d); err != nil {
			return nil, fmt.Errorf("asset %s: %w", id, err)
		}
		paise := func(k string) int64 { return RupeesToPaise(numFromInterface(d[k])) }
		out = append(out, assetSale{ID: id, Date: strField(d, "disposal_date"), Location: strField(d, "location"), ItemCode: strField(d, "item_code"),
			Name: firstNonEmpty(strField(d, "category"), strField(d, "code"), id), BuyerGSTIN: strField(d, "disposal_buyer_gstin"),
			POS: strField(d, "disposal_buyer_state"), InvoiceNo: strField(d, "disposal_invoice_no"), Rate: numFromInterface(d["disposal_gst_rate"]),
			Taxable: paise("disposal_taxable_value"), CGST: paise("disposal_cgst"), SGST: paise("disposal_sgst"), IGST: paise("disposal_igst"),
			Value: paise("disposal_proceeds")})
	}
	return out, rows.Err()
}

// gstr1AssetSales is those sales as GSTR-1 documents.
func gstr1AssetSales(c *gstr1Ctx, start, end string) ([]gstr1Doc, error) {
	sales, err := assetSalesBetween(c.schema, start, end)
	if err != nil {
		return nil, err
	}
	var docs []gstr1Doc
	for _, s := range sales {
		day, err := time.Parse("2006-01-02", s.Date)
		if err != nil {
			return nil, fmt.Errorf("asset %s disposal date: %w", s.ID, err)
		}
		it := gstr1Item{rate: s.Rate, txval: s.Taxable, c: s.CGST, s: s.SGST, i: s.IGST, val: s.Taxable + s.CGST + s.SGST + s.IGST,
			qty: 1, desc: s.Name, uqc: "NOS"}
		if s.ItemCode != "" {
			it.hsn = c.item(s.ItemCode).tax.HSNCode
		}
		docs = append(docs, gstr1Doc{key: "Asset:" + s.ID, gstin: strings.ToUpper(c.store(s.Location).GSTIN), num: strings.ToUpper(s.InvoiceNo),
			date: gstr1Date(day), val: s.Value, pos: s.POS, ctin: s.BuyerGSTIN, interstate: s.IGST > 0, items: []gstr1Item{it}})
	}
	return docs, nil
}
