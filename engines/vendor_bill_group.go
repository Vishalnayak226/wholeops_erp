// vendor_bill_group.go: one supplier tax invoice that covers several purchase
// orders and goods receipts, trading and Company use together (item 646.10).
//
// The invoice is kept as one VendorInvoice per receipt - its parts - with the
// same vendor, number and date and one bill_group key. A bill's grn_id and
// po_id therefore still name one receipt and one PO for every reader: the
// 3-way match, input credit, payables, purchase returns and reports all work a
// part at a time, and the screens and the GST match show the parts as one bill.
package engines

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"wholeops_erp/db"
)

// vendorBillGroupKey names one supplier invoice. It is made from the vendor and
// the number, so receipts entered on different days land in the same group.
func vendorBillGroupKey(vendor, number string) string {
	return "VBG:" + strings.TrimSpace(vendor) + ":" + strings.ToLower(strings.TrimSpace(number))
}

// VendorOpenLine is one item of a receipt with units still to be billed.
type VendorOpenLine struct {
	SKU     string  `json:"sku"`
	Name    string  `json:"name"`
	OpenQty float64 `json:"open_qty"`
	Rate    float64 `json:"rate"` // before GST, as the receipt booked it
}

// VendorOpenReceipt is a posted receipt of the vendor with something to bill.
type VendorOpenReceipt struct {
	GRNID    string           `json:"grn_id"`
	Code     string           `json:"code"`
	POID     string           `json:"po_id"`
	Type     string           `json:"type"`
	Location string           `json:"location"`
	Date     string           `json:"date"`
	TaxRatio float64          `json:"tax_ratio"` // incl. GST over before GST
	Charge   float64          `json:"charge"`    // the vendor's freight and other charges still to bill, incl. GST
	Lines    []VendorOpenLine `json:"lines"`
	Note     string           `json:"note,omitempty"` // why it cannot go on this page
}

// VendorBillLineInput is one item billed against one receipt.
type VendorBillLineInput struct {
	SKU  string  `json:"sku"`
	Qty  float64 `json:"qty"`
	Rate float64 `json:"rate"`
}

// VendorBillReceiptInput is what the bill covers of one receipt.
type VendorBillReceiptInput struct {
	GRNID string                `json:"grn_id"`
	Lines []VendorBillLineInput `json:"lines"`
}

// VendorBillGroupInput is one supplier invoice as it was typed.
type VendorBillGroupInput struct {
	Vendor   string                   `json:"vendor_id"`
	Number   string                   `json:"invoice_number"`
	Date     string                   `json:"invoice_date"`
	Total    float64                  `json:"invoice_amount"`
	Receipts []VendorBillReceiptInput `json:"receipts"`
}

// VendorBillPart is one receipt's share of the bill after matching or paying.
type VendorBillPart struct {
	ID      string   `json:"id"`
	POID    string   `json:"po_id"`
	GRNID   string   `json:"grn_id"`
	Amount  float64  `json:"amount"`
	Status  string   `json:"status"`
	Reasons []string `json:"reasons,omitempty"`
	Owner   string   `json:"hold_owner,omitempty"`
}

// VendorBillGroup is the whole bill.
type VendorBillGroup struct {
	Group   string           `json:"bill_group"`
	Number  string           `json:"invoice_number"`
	Total   float64          `json:"invoice_amount"`
	Matched bool             `json:"matched"`
	Parts   []VendorBillPart `json:"parts"`
}

const vendorOpenReceiptLimit = 200

// grnPostedStatuses are the statuses of a goods receipt whose stock has come in.
// The app saves a plain receipt as Approved; the others come from uploads and
// older records. Every reader that asks "is this receipt posted?" uses these.
var grnPostedStatuses = []string{"Approved", "Posted", "Completed", "Received"}

const grnPostedStatusSQL = `'Approved', 'Posted', 'Completed', 'Received'`

func vendorBillRefusal(code, field, format string, args ...interface{}) error {
	return &ValidationError{Code: code, SubFor: field, Message: fmt.Sprintf(format, args...)}
}

// resolveVendorRef returns the vendor's record id and every name a document may
// hold it by (its id and its code).
func resolveVendorRef(schema, ref string) (string, []string, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", nil, vendorBillRefusal("VENDOR-0313", "Vendor", "pick the vendor")
	}
	var id, code string
	err := db.DB.QueryRow(fmt.Sprintf(`SELECT id, COALESCE(data->>'code', '') FROM %s.documents
		WHERE doctype = 'Vendor' AND deleted_at IS NULL AND (id = $1 OR data->>'code' = $1) ORDER BY (id = $1) DESC LIMIT 1`, schema), ref).Scan(&id, &code)
	if err == sql.ErrNoRows {
		return "", nil, vendorBillRefusal("VENDOR-0313", "Vendor", "vendor %s was not found", ref)
	}
	if err != nil {
		return "", nil, err
	}
	names := []string{id}
	if code != "" && code != id {
		names = append(names, code)
	}
	return id, names, nil
}

func inList(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

// waitingBillUnits is what Draft and held bills of a receipt already claim: the
// match counts only standing bills, so without this one receipt could be put on
// two bills that are both still waiting.
func waitingBillUnits(tx *sql.Tx, schema, grnID string) (map[string]float64, bool, error) {
	rows, err := tx.Query(fmt.Sprintf(`SELECT data FROM %s.documents WHERE doctype = 'VendorInvoice' AND deleted_at IS NULL
		AND status IN ('Draft', 'MismatchHold') AND data->>'grn_id' = $1`, schema), grnID)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	units, whole := map[string]float64{}, false
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, false, err
		}
		var d map[string]interface{}
		if err := json.Unmarshal(raw, &d); err != nil {
			return nil, false, err
		}
		lines := vendorBillLines(d)
		whole = whole || len(lines) == 0
		for _, l := range lines {
			units[l.SKU] += l.Qty
		}
	}
	return units, whole, rows.Err()
}

// openReceiptTx works out what of one receipt is still to be billed.
func openReceiptTx(tx *sql.Tx, tenantID, schema, grnID string, grn map[string]interface{}) (VendorOpenReceipt, error) {
	r := VendorOpenReceipt{GRNID: grnID, Code: firstNonEmpty(strField(grn, "code"), grnID), Type: normalPOKind(strField(grn, "po_kind")),
		Location: strField(grn, "location"), TaxRatio: 1, Lines: []VendorOpenLine{}}
	if ids := GRNPOIDs(grn); len(ids) > 0 {
		r.POID = ids[0]
	}
	if r.POID == "" {
		r.Note = "No PO"
		return r, nil
	}
	billing, err := readGRNBilling(tx, schema, r.POID, grnID)
	if err != nil {
		return r, err
	}
	switch {
	case documentFXPosition(tenantID, billing.POData, "total_amount").Foreign:
		r.Note = "Foreign currency"
		return r, nil
	case billing.RateDataMissing:
		r.Note = "No PO rate"
		return r, nil
	}
	r.TaxRatio = math.Max(billing.TaxRatio, 1)
	returned, err := postedPurchaseReturnAcceptedQty(tx, schema, grnID)
	if err != nil {
		return r, err
	}
	standing, err := billsElsewhereTx(tx, tenantID, schema, "", grnID, "", 1)
	if err != nil {
		return r, err
	}
	waiting, whole, err := waitingBillUnits(tx, schema, grnID)
	if err != nil {
		return r, err
	}
	if whole {
		return r, nil
	}
	for _, b := range grnCostBases(tenantID, schema, grnID, grnLineMaps(grn)) {
		open := math.Round((standing.openUnits(b.sku, b.qty-returned[b.sku])-waiting[b.sku])*1000) / 1000
		if open <= 0 || b.qty <= 0 {
			continue
		}
		r.Lines = append(r.Lines, VendorOpenLine{SKU: b.sku, OpenQty: open, Rate: math.Round(float64(b.value)/b.qty*100) / 10000})
	}
	if len(r.Lines) > 0 {
		charge, err := vendorChargeForBillTx(tx, schema, grnID, "")
		if err != nil {
			return r, err
		}
		r.Charge = PaiseToRupees(charge.Gross)
	}
	return r, nil
}

// receiptCannotBeGrouped is why a receipt is never offered: one received in
// steps raises its own bill, and memo goods are billed when they sell.
func receiptCannotBeGrouped(tenantID, grnID string, grn map[string]interface{}) bool {
	return IsGRNStepFlow(grn) || strField(grn, "vendor_bill_id") != "" || isMemoReceipt(tenantID, grnID, grn)
}

// ListOpenReceiptsForVendor is the vendor's posted receipts with units still to
// be billed, oldest first, inside the user's store.
func ListOpenReceiptsForVendor(tenantID, vendor string, scope SessionScope) ([]VendorOpenReceipt, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	_, names, err := resolveVendorRef(schema, vendor)
	if err != nil {
		return nil, err
	}
	tx, err := db.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.Query(fmt.Sprintf(`
		SELECT g.id, g.data, public.erp_local_date(g.created_at)::text FROM %[1]s.documents g
		LEFT JOIN %[1]s.documents p ON p.doctype = 'PurchaseOrder' AND p.id = g.data->>'po_id'
		WHERE g.doctype = 'GRN' AND g.deleted_at IS NULL AND g.status IN (`+grnPostedStatusSQL+`)
		  AND COALESCE(g.data->>'flow', '') <> 'steps' AND COALESCE(g.data->>'vendor_bill_id', '') = ''
		  AND COALESCE(NULLIF(g.data->>'vendor', ''), NULLIF(p.data->>'vendor', ''), p.data->>'vendor_id') IN ($1, $2)
		  AND NOT EXISTS (SELECT 1 FROM %[1]s.documents v WHERE v.doctype = 'VendorInvoice' AND v.deleted_at IS NULL
			AND v.status NOT IN ('Cancelled', 'Rejected') AND v.data->>'grn_id' = g.id AND COALESCE(v.data->>'bill_lines', '') IN ('', '[]'))
		ORDER BY g.created_at, g.id`, schema), names[0], names[len(names)-1])
	if err != nil {
		return nil, err
	}
	type found struct {
		id, date string
		grn      map[string]interface{}
	}
	var all []found
	for rows.Next() {
		var f found
		var raw []byte
		if err := rows.Scan(&f.id, &raw, &f.date); err != nil {
			rows.Close()
			return nil, err
		}
		if json.Unmarshal(raw, &f.grn) == nil && LocationOutOfScope("GRN", scope, f.grn) == "" {
			all = append(all, f)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := []VendorOpenReceipt{}
	var skus []string
	for _, f := range all {
		if len(out) == vendorOpenReceiptLimit {
			break
		}
		if receiptCannotBeGrouped(tenantID, f.id, f.grn) {
			continue
		}
		r, err := openReceiptTx(tx, tenantID, schema, f.id, f.grn)
		if err != nil {
			return nil, err
		}
		if len(r.Lines) == 0 && r.Note == "" {
			continue
		}
		r.Date = f.date
		for _, l := range r.Lines {
			skus = append(skus, l.SKU)
		}
		out = append(out, r)
	}
	labels := itemNames(schema, skus)
	for i := range out {
		for j := range out[i].Lines {
			out[i].Lines[j].Name = labels[out[i].Lines[j].SKU]
		}
	}
	return out, nil
}

// vendorNumberTakenTx names the record that already holds this invoice number of
// the vendor: a bill, or a receipt keyed with it.
func vendorNumberTakenTx(tx *sql.Tx, schema string, vendorNames []string, number string) (string, error) {
	var other string
	err := tx.QueryRow(fmt.Sprintf(`
		SELECT ref FROM (
			SELECT 'vendor bill ' || id AS ref FROM %[1]s.documents
			 WHERE doctype = 'VendorInvoice' AND deleted_at IS NULL AND status <> 'Cancelled'
			   AND data->>'vendor_id' IN ($1, $2) AND lower(trim(data->>'invoice_number')) = lower($3)
			UNION ALL
			SELECT 'goods receipt ' || COALESCE(data->>'code', id) FROM %[1]s.documents
			 WHERE doctype = 'GRN' AND deleted_at IS NULL AND status <> 'Cancelled' AND data->>'flow' = 'steps'
			   AND data->>'vendor' IN ($1, $2) AND lower(trim(data->>'vendor_invoice_no')) = lower($3)) x LIMIT 1`, schema),
		vendorNames[0], vendorNames[len(vendorNames)-1], number).Scan(&other)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return other, err
}

// CreateVendorBillGroup books one supplier invoice over the receipts it covers
// and matches every part to its own PO and receipt. All parts are made, or none.
func CreateVendorBillGroup(tenantID, userID string, scope SessionScope, in VendorBillGroupInput) (*VendorBillGroup, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	number := strings.TrimSpace(in.Number)
	if number == "" {
		return nil, vendorBillRefusal("VENDOR-0313", "Bill No", "enter the bill number")
	}
	if _, derr := time.Parse("2006-01-02", in.Date); derr != nil {
		return nil, vendorBillRefusal("VENDOR-0313", "Bill Date", "enter the bill date")
	}
	if !(in.Total > 0) || math.IsInf(in.Total, 0) {
		return nil, vendorBillRefusal("VENDOR-0313", "Bill Total", "enter the bill total (incl. GST)")
	}
	if len(in.Receipts) == 0 {
		return nil, vendorBillRefusal("VENDOR-0313", "Receipts", "tick at least one receipt")
	}
	vendor, names, err := resolveVendorRef(schema, in.Vendor)
	if err != nil {
		return nil, err
	}
	receipts := append([]VendorBillReceiptInput{}, in.Receipts...)
	sort.Slice(receipts, func(i, j int) bool { return receipts[i].GRNID < receipts[j].GRNID }) // one lock order
	group := vendorBillGroupKey(vendor, number)

	tx, err := db.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	// Two users entering the same bill at once: the second waits, then is refused.
	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, schema+group); err != nil {
		return nil, err
	}
	if other, err := vendorNumberTakenTx(tx, schema, names, number); err != nil {
		return nil, err
	} else if other != "" {
		return nil, vendorBillRefusal("VENDOR-0316", "Bill No", "bill %s of this vendor is already entered on %s", number, other)
	}

	type part struct {
		id    string
		doc   map[string]interface{}
		store string
		paise int64
	}
	var parts []part
	var sum int64
	for i, rec := range receipts {
		if i > 0 && receipts[i-1].GRNID == rec.GRNID {
			return nil, vendorBillRefusal("VENDOR-0313", "Receipts", "receipt %s is on the bill twice", rec.GRNID)
		}
		var raw []byte
		var status, poVendor string
		err := tx.QueryRow(fmt.Sprintf(`SELECT data, status FROM %s.documents WHERE doctype = 'GRN' AND deleted_at IS NULL AND id = $1 FOR UPDATE`, schema), rec.GRNID).Scan(&raw, &status)
		if err == sql.ErrNoRows {
			return nil, vendorBillRefusal("VENDOR-0314", "Receipts", "receipt %s was not found", rec.GRNID)
		}
		if err != nil {
			return nil, err
		}
		// Matching moves a bill from waiting to standing. Hold the receipt's bills
		// still, or one could be in neither count below and its units billed twice.
		if _, err := tx.Exec(fmt.Sprintf(`SELECT id FROM %s.documents WHERE doctype = 'VendorInvoice' AND data->>'grn_id' = $1 ORDER BY id FOR SHARE`, schema), rec.GRNID); err != nil {
			return nil, err
		}
		var grn map[string]interface{}
		if err := json.Unmarshal(raw, &grn); err != nil {
			return nil, err
		}
		code := firstNonEmpty(strField(grn, "code"), rec.GRNID)
		if named := LocationOutOfScope("GRN", scope, grn); named != "" {
			return nil, &ValidationError{Code: "GLOBAL-0011", Message: LocationOutOfScopeMessage(named, scope.LocationCode)}
		}
		if !inList(grnPostedStatuses, status) || receiptCannotBeGrouped(tenantID, rec.GRNID, grn) {
			return nil, vendorBillRefusal("VENDOR-0314", "Receipts", "receipt %s cannot be billed here", code)
		}
		open, err := openReceiptTx(tx, tenantID, schema, rec.GRNID, grn)
		if err != nil {
			return nil, err
		}
		if open.Note != "" || len(open.Lines) == 0 {
			return nil, vendorBillRefusal("VENDOR-0314", "Receipts", "receipt %s has nothing left to bill", code)
		}
		if poVendor = strField(grn, "vendor"); poVendor == "" {
			if po, _, perr := fetchDocData(tenantID, "PurchaseOrder", open.POID); perr == nil {
				poVendor = firstNonEmpty(strField(po, "vendor"), strField(po, "vendor_id"))
			}
		}
		if !inList(names, poVendor) {
			return nil, vendorBillRefusal("VENDOR-0314", "Receipts", "receipt %s is of another vendor", code)
		}
		left := map[string]float64{}
		for _, l := range open.Lines {
			left[l.SKU] = l.OpenQty
		}
		var lines []billLine
		var net float64
		for _, l := range rec.Lines {
			sku := strings.TrimSpace(l.SKU)
			if l.Qty == 0 {
				continue
			}
			if !(l.Qty > 0) || !(l.Rate >= 0) || math.IsInf(l.Qty, 0) || math.IsInf(l.Rate, 0) {
				return nil, vendorBillRefusal("VENDOR-0313", "Lines", "%s on receipt %s needs a quantity and a rate", sku, code)
			}
			// More than the receipt has left is kept and held by the match, so the
			// vendor's excess is on record; an item the receipt never had is not.
			if _, ok := left[sku]; !ok {
				return nil, vendorBillRefusal("VENDOR-0314", "Lines", "%s has nothing left to bill on receipt %s", sku, code)
			}
			lines = append(lines, billLine{SKU: sku, Qty: l.Qty, Rate: l.Rate})
			net += l.Qty * l.Rate
		}
		if len(lines) == 0 {
			return nil, vendorBillRefusal("VENDOR-0313", "Lines", "receipt %s has no quantity on this bill", code)
		}
		paise := int64(math.Round(net*open.TaxRatio*100)) + RupeesToPaise(open.Charge)
		if paise <= 0 {
			return nil, vendorBillRefusal("VENDOR-0313", "Lines", "receipt %s has no value on this bill", code)
		}
		rawLines, _ := json.Marshal(lines)
		id := NewDocID("VI")
		doc := map[string]interface{}{
			"code": id, "invoice_number": number, "vendor_id": vendor, "po_id": open.POID, "grn_id": rec.GRNID,
			"invoice_date": in.Date, "financial_year": documentFinancialYear(time.Now()), "bill_lines": string(rawLines),
			"bill_group": group, "payment_basis_exact": true, "status": "Draft", "source_doctype": "GRN", "source_doc_id": rec.GRNID,
		}
		accepted := firstNonEmpty(strField(grn, "received_at"), strField(grn, "received_date"))
		if len(accepted) > 10 {
			accepted = accepted[:10]
		}
		if due := VendorBillDueDate(tenantID, open.POID, vendor, in.Date, accepted); due != "" {
			doc["due_date"] = due
		}
		parts = append(parts, part{id: id, doc: doc, store: strField(grn, "location"), paise: paise})
		sum += paise
	}
	total := RupeesToPaise(in.Total)
	if diff := total - sum; diff > 100 || diff < -100 {
		return nil, vendorBillRefusal("VENDOR-0315", "Bill Total", "the lines add up to %.2f incl. GST, the bill says %.2f", PaiseToRupees(sum), in.Total)
	}
	parts[len(parts)-1].paise += total - sum
	for _, p := range parts {
		p.doc["invoice_amount"] = PaiseToRupees(p.paise)
		issueNumberInto(p.doc, tenantID, "VendorInvoice", p.id, "", p.store)
		p.doc["invoice_number"] = number // the vendor's own number, whatever the series does
		b, _ := json.Marshal(p.doc)
		if _, err := tx.Exec(fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1, 'VendorInvoice', $2, 'Draft', $3)`, schema), p.id, b, userID); err != nil {
			return nil, fmt.Errorf("the vendor bill could not be made: %v", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	LogAuditEvent(tenantID, userID, "CREATE_VENDOR_BILL_GROUP", "SUCCESS",
		fmt.Sprintf("Vendor bill %s of %s made over %d receipts for %.2f", number, vendor, len(parts), in.Total))
	return MatchVendorBillGroup(tenantID, userID, group)
}

// readVendorBillGroup reads a bill's live parts, oldest first.
func readVendorBillGroup(tenantID, group string) (*VendorBillGroup, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	out := &VendorBillGroup{Group: strings.TrimSpace(group), Matched: true, Parts: []VendorBillPart{}}
	if out.Group == "" {
		return nil, vendorBillRefusal("VENDOR-0313", "Bill", "name the bill")
	}
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT id, data, status FROM %s.documents WHERE doctype = 'VendorInvoice' AND deleted_at IS NULL
		AND status NOT IN ('Cancelled', 'Rejected') AND data->>'bill_group' = $1 ORDER BY created_at, id`, schema), out.Group)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p VendorBillPart
		var raw []byte
		if err := rows.Scan(&p.ID, &raw, &p.Status); err != nil {
			return nil, err
		}
		var d map[string]interface{}
		if err := json.Unmarshal(raw, &d); err != nil {
			return nil, err
		}
		p.POID, p.GRNID, p.Amount, p.Owner = strField(d, "po_id"), strField(d, "grn_id"), numFromInterface(d["invoice_amount"]), strField(d, "hold_owner")
		if p.Status == "MismatchHold" {
			if m, ok := d["match_details"].(map[string]interface{}); ok {
				if list, ok := m["reasons"].([]interface{}); ok {
					for _, r := range list {
						p.Reasons = append(p.Reasons, fmt.Sprint(r))
					}
				}
			}
		}
		out.Number = strField(d, "invoice_number")
		out.Total = round2(out.Total + p.Amount)
		if p.Status == "Draft" || p.Status == "MismatchHold" {
			out.Matched = false
		}
		out.Parts = append(out.Parts, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out.Parts) == 0 {
		return nil, vendorBillRefusal("VENDOR-0313", "Bill", "this bill was not found")
	}
	return out, nil
}

// MatchVendorBillGroup matches every part that is still waiting, each to its own
// PO and receipt. A part that does not agree is held; the others stand.
func MatchVendorBillGroup(tenantID, userID, group string) (*VendorBillGroup, error) {
	g, err := readVendorBillGroup(tenantID, group)
	if err != nil {
		return nil, err
	}
	for _, p := range g.Parts {
		if p.Status != "Draft" && p.Status != "MismatchHold" {
			continue
		}
		if _, err := MatchVendorInvoiceAs(tenantID, userID, p.ID, "", "", 0); err != nil {
			return nil, fmt.Errorf("the bill is saved, but receipt %s could not be matched: %w", p.GRNID, err)
		}
	}
	return readVendorBillGroup(tenantID, group)
}

// PayVendorBillGroup pays what is open on every part. Nothing is paid while a
// part is held. A part already paid is passed over, so a retry finishes a
// payment that stopped half way and never pays twice.
func PayVendorBillGroup(tenantID, userID, group string, opts ...SettlementOptions) (*VendorBillGroup, float64, error) {
	g, err := readVendorBillGroup(tenantID, group)
	if err != nil {
		return nil, 0, err
	}
	for _, p := range g.Parts {
		if p.Status != "Matched" && p.Status != "Paid" {
			return nil, 0, vendorBillRefusal("VENDOR-0317", "Bill", "receipt %s on this bill is %s", p.GRNID, vendorPartState(p.Status))
		}
	}
	var paid float64
	for _, p := range g.Parts {
		if p.Status == "Paid" {
			continue
		}
		res, err := PayVendorInvoiceAmount(tenantID, p.ID, userID, 0, "", opts...)
		if err != nil {
			if paid > 0 {
				return nil, paid, fmt.Errorf("%.2f was paid, then receipt %s stopped it (pay again to finish): %w", paid, p.GRNID, err)
			}
			return nil, 0, err
		}
		paid = round2(paid + res.Amount)
	}
	g, err = readVendorBillGroup(tenantID, group)
	return g, paid, err
}

func vendorPartState(status string) string {
	switch status {
	case "MismatchHold":
		return "on hold"
	case "Draft":
		return "not matched yet"
	}
	return "waiting for approval"
}

// billHoldOwnerTx is who should clear a held bill: the person who raised its PO.
func billHoldOwnerTx(tx *sql.Tx, schema, poID string) string {
	var owner string
	_ = tx.QueryRow(fmt.Sprintf(`SELECT COALESCE(u.username, d.created_by, '') FROM %[1]s.documents d
		LEFT JOIN %[1]s.users u ON u.id = d.created_by WHERE d.doctype = 'PurchaseOrder' AND d.id = $1`, schema), poID).Scan(&owner)
	return owner
}

// stampSharedBillGroup joins a step receipt's own bill to the others of the same
// supplier invoice, when the receipt says the bill covers more than itself.
func stampSharedBillGroup(tenantID, userID string, grn, bill map[string]interface{}) error {
	vendor, number := strField(grn, "vendor"), strField(grn, "vendor_invoice_no")
	if strField(grn, "bill_shared") != "Yes" || vendor == "" || number == "" {
		return nil
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	key := vendorBillGroupKey(vendor, number)
	bill["bill_group"] = key
	_, err = db.DB.Exec(fmt.Sprintf(`UPDATE %s.documents SET data = data || jsonb_build_object('bill_group', $1::text), updated_by = $2, updated_at = CURRENT_TIMESTAMP
		WHERE doctype = 'VendorInvoice' AND deleted_at IS NULL AND status <> 'Cancelled' AND data->>'vendor_id' = $3
		  AND lower(trim(data->>'invoice_number')) = lower(trim($4)) AND COALESCE(data->>'grn_id', '') <> '' AND COALESCE(data->>'bill_group', '') = ''`, schema),
		key, userID, vendor, number)
	return err
}
