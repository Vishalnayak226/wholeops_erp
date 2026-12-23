// engines: prints a sticker run from a GRN or a transfer order.

package engines

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"wholeops_erp/db"

	"github.com/lib/pq"
)

// Stage 52: printing a sticker run from an actual transaction (a GRN or a
// Transfer Order) instead of a clerk scanning SKUs by hand. The contract
// deliberately stops at "SKU + qty (+ batch/expiry when the source line
// carries one)" - everything else a label needs (name, category, HSN, which
// template applies) is resolved per-SKU by resolveAndLogSticker exactly as
// the manual-scan flow already does, so a document-driven print and a
// manual print produce identical label data for the same SKU.

// ErrUnsupportedStickerSource is returned by ResolveDocumentStickerLines for
// any sourceDoctype not in its switch. Adding a new source (PurchaseOrder,
// SalesOrder, ...) is one more case there, not a redesign.
var ErrUnsupportedStickerSource = errors.New("unsupported sticker source doctype")

// DocStickerLine is one line to print, after a source document's own line
// shape has been normalized. BatchNo/ExpiryDate are blank for a source
// (Transfer Order) or item that doesn't carry them.
type DocStickerLine struct {
	SKU        string
	Qty        int
	BatchNo    string
	ExpiryDate string
	TemplateID string // chosen for this print (Stage 70), "" = the rules decide
	PieceCode  string // Stage 146.3.2: one piece of a receipt; its code is the label barcode
	// 639.3: an MRP change prints the stock on hand store by store; each line
	// is one item at one store (code and name), so a selection names it.
	Store     string
	StoreName string
}

// ResolveDocumentStickerLines normalizes sourceDoctype's line-item shape into
// the SKU+qty (+batch) pairs a sticker run needs.
func ResolveDocumentStickerLines(tenantID, sourceDoctype, sourceDocID string) ([]DocStickerLine, error) {
	switch sourceDoctype {
	case "GRN":
		return resolveGRNStickerLines(tenantID, sourceDocID)
	case "TransferOrder":
		return resolveTransferOrderStickerLines(tenantID, sourceDocID)
	case "SalesOrder":
		return resolveSalesOrderStickerLines(tenantID, sourceDocID)
	case MRPChangeDoctype:
		return resolveMRPChangeStickerLines(tenantID, sourceDocID)
	default:
		// Stage 127.5 (user, 2026-10-21: "any new taxn should load properly
		// in print"): any other transaction whose lines carry items.
		if DoctypeIsTransaction(tenantID, sourceDoctype) {
			return resolveGenericStickerLines(tenantID, sourceDoctype, sourceDocID)
		}
		return nil, fmt.Errorf("%w: %q is not a transaction", ErrUnsupportedStickerSource, sourceDoctype)
	}
}

// resolveGenericStickerLines reads any transaction's item lines - its line
// table, else items / lines / received_items / return_items - one sticker per
// unit, lots kept apart like a GRN's.
func resolveGenericStickerLines(tenantID, doctype, id string) ([]DocStickerLine, error) {
	data, status, err := fetchDocData(tenantID, doctype, id)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no %s is numbered %q - pick one from the list under the box", humanizeDoctype(doctype), id)
	}
	if err != nil {
		return nil, fmt.Errorf("could not load %s %s: %v", doctype, id, err)
	}
	if status == "Cancelled" {
		return nil, fmt.Errorf("%s %s is cancelled", humanizeDoctype(doctype), id)
	}
	names := []string{}
	if fields, err := GetDocTypeMeta(tenantID, doctype); err == nil {
		for _, f := range fields {
			if f.Fieldtype == "JSONTable" {
				names = append(names, f.Fieldname)
			}
		}
	}
	names = append(names, "items", "lines", "received_items", "return_items")
	type key struct{ sku, batch string }
	byLine := map[key]*DocStickerLine{}
	var order []key
	for _, name := range names {
		for _, l := range genericLineList(data[name]) {
			sku := genericLineSKU(l)
			qty := int(numFromInterface(firstPresent(l, "accepted_qty", "qty", "quantity", "return_qty", "received_qty", "issued_qty")))
			if sku == "" || qty <= 0 {
				continue
			}
			k := key{sku, strField(l, "batch_no")}
			if existing, ok := byLine[k]; ok {
				existing.Qty += qty
				continue
			}
			byLine[k] = &DocStickerLine{SKU: sku, Qty: qty, BatchNo: k.batch, ExpiryDate: strField(l, "expiry_date")}
			order = append(order, k)
		}
		if len(order) > 0 {
			break
		}
	}
	lines := make([]DocStickerLine, 0, len(order))
	for _, k := range order {
		lines = append(lines, *byLine[k])
	}
	return lines, nil
}

// resolveSalesOrderStickerLines (Stage 52.7): a sales order keeps its lines
// as SalesOrderLine records, not in its own data, so the generic reader finds
// none. One sticker per ordered unit; cancelled and returned lines are left
// out, and two lines of one SKU print as one.
func resolveSalesOrderStickerLines(tenantID, orderID string) ([]DocStickerLine, error) {
	data, status, err := fetchDocData(tenantID, "SalesOrder", orderID)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no %s is numbered %q - pick one from the list under the box", humanizeDoctype("SalesOrder"), orderID)
	}
	if err != nil {
		return nil, fmt.Errorf("could not load SalesOrder %s: %v", orderID, err)
	}
	if status == "Cancelled" {
		return nil, fmt.Errorf("%s %s is cancelled", humanizeDoctype("SalesOrder"), orderID)
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	code := strField(data, "code")
	if code == "" {
		code = orderID
	}
	// length(id), id: SO-1-L2 before SO-1-L10, the order the lines were entered.
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT data, COALESCE(status, '') FROM %s.documents
		 WHERE doctype = 'SalesOrderLine' AND deleted_at IS NULL AND data->>'order_id' IN ($1, $2)
		 ORDER BY length(id), id`, schema), orderID, code)
	if err != nil {
		return nil, fmt.Errorf("could not load the lines of SalesOrder %s: %v", orderID, err)
	}
	defer rows.Close()
	byLine := map[string]*DocStickerLine{}
	var order []string
	for rows.Next() {
		var raw, lineStatus string
		if err := rows.Scan(&raw, &lineStatus); err != nil {
			return nil, err
		}
		l := map[string]interface{}{}
		if json.Unmarshal([]byte(raw), &l) != nil {
			continue
		}
		if st := strField(l, "line_status"); st == "Cancelled" || st == "Returned" || lineStatus == "Cancelled" {
			continue
		}
		sku, qty := strField(l, "sku"), int(numFromInterface(l["qty"]))
		if sku == "" || qty <= 0 {
			continue
		}
		if existing, ok := byLine[sku]; ok {
			existing.Qty += qty
			continue
		}
		byLine[sku] = &DocStickerLine{SKU: sku, Qty: qty}
		order = append(order, sku)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	lines := make([]DocStickerLine, 0, len(order))
	for _, sku := range order {
		lines = append(lines, *byLine[sku])
	}
	return lines, nil
}

// resolveGRNStickerLines prints against accepted_qty (qty minus the
// rejected/damaged split, or an explicit accepted_qty override) - the same
// derivation PostGRNReceiptWithQC uses to decide what actually lands in
// available stock (engines/transactional_validation.go's
// grnReceivedLine.derivedAcceptedQty). A rejected/damaged line contributes
// zero stickers: there's nothing sellable/shelvable to label.
//
// Two GRN lines for the same SKU are merged only when they share the same
// batch/lot (or neither has one) - a batch-tracked item received across two
// lots keeps its lots separate on the printed stickers rather than losing
// which units belong to which lot.
func resolveGRNStickerLines(tenantID, grnID string) ([]DocStickerLine, error) {
	data, status, err := fetchDocData(tenantID, "GRN", grnID)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no goods receipt is numbered %q - pick one from the list under the box", grnID)
	}
	if err != nil {
		return nil, fmt.Errorf("could not load GRN %s: %v", grnID, err)
	}
	if status == "Cancelled" {
		return nil, fmt.Errorf("GRN %s is cancelled", grnID)
	}
	raw, _ := data["received_items"].(string)
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var received []grnReceivedLine
	if err := json.Unmarshal([]byte(raw), &received); err != nil {
		return nil, fmt.Errorf("could not parse GRN %s received_items: %v", grnID, err)
	}

	type key struct{ sku, batch string }
	byLine := map[key]*DocStickerLine{}
	var order []key
	grnStore, _ := data["location"].(string)
	var pieces []DocStickerLine
	for _, l := range received {
		accepted := int(l.derivedAcceptedQty())
		if accepted <= 0 {
			continue
		}
		// Stage 146.3.2: a receipt that gave its pieces codes prints one label per
		// piece, each with its own code. The codes are the ones stored on the line
		// at posting; nothing is minted here, so a reprint is the same labels.
		if len(l.SerialNumbers) > 0 && PieceCodesOn(tenantID, l.Sku, grnStore) {
			n := 0
			for _, code := range l.SerialNumbers {
				if code = strings.TrimSpace(code); code != "" && n < accepted {
					pieces = append(pieces, DocStickerLine{SKU: l.Sku, Qty: 1, BatchNo: l.BatchNo, ExpiryDate: l.ExpiryDate, PieceCode: code})
					n++
				}
			}
			accepted -= n
			if accepted <= 0 {
				continue
			}
		}
		k := key{sku: l.Sku, batch: l.BatchNo}
		if existing, ok := byLine[k]; ok {
			existing.Qty += accepted
			continue
		}
		byLine[k] = &DocStickerLine{SKU: l.Sku, Qty: accepted, BatchNo: l.BatchNo, ExpiryDate: l.ExpiryDate}
		order = append(order, k)
	}
	lines := make([]DocStickerLine, 0, len(order))
	for _, k := range order {
		lines = append(lines, *byLine[k])
	}
	return append(lines, pieces...), nil
}

// resolveTransferOrderStickerLines uses the same parseTransferItems the
// Dispatch/Receive flows already validate against (engines/transfer_orders.go),
// so a sticker run can never see a shape those flows would have rejected.
func resolveTransferOrderStickerLines(tenantID, transferOrderID string) ([]DocStickerLine, error) {
	data, status, err := fetchDocData(tenantID, "TransferOrder", transferOrderID)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no transfer order is numbered %q - pick one from the list under the box", transferOrderID)
	}
	if err != nil {
		return nil, fmt.Errorf("could not load Transfer Order %s: %v", transferOrderID, err)
	}
	if status == "Cancelled" {
		return nil, fmt.Errorf("Transfer Order %s is cancelled", transferOrderID)
	}
	raw, _ := data["items"].(string)
	items, err := parseTransferItems(raw)
	if err != nil {
		return nil, fmt.Errorf("could not parse Transfer Order %s items: %v", transferOrderID, err)
	}
	lines := make([]DocStickerLine, 0, len(items))
	for _, it := range items {
		lines = append(lines, DocStickerLine{SKU: it.Sku, Qty: it.Qty})
	}
	return lines, nil
}

// StickerLineSelection identifies one line of a document's sticker run.
//
// A document's lines are unique by SKU *and* batch (ResolveDocumentStickerLines
// merges two receipt lines only when they share a lot), so a selection keyed on
// SKU alone cannot address a SKU that arrived on two lots - picking either row
// would print both. BatchNo disambiguates: empty means "every line of this SKU"
// (which is what a SKU-only caller, e.g. the manual scan flow or an older API
// client, still gets), a value means that one lot's line only.
//
// Copies overrides the line's default copy count (its accepted/transfer qty);
// zero or less means "use the line's own quantity".
//
// TemplateID (Stage 70) prints the line with that template instead of the one
// the rules pick - a StickerTemplate id, or StickerTemplateStandard for the
// built-in label; blank leaves it to the rules.
type StickerLineSelection struct {
	SKU        string `json:"sku"`
	BatchNo    string `json:"batch_no"`
	Copies     int    `json:"copies"`
	TemplateID string `json:"template_id,omitempty"`
	Store      string `json:"store,omitempty"` // 639.3: the store of an MRP change line
}

// SKUSelections adapts a plain SKU list to []StickerLineSelection, carrying
// the pre-Stage-52.8 per-SKU copy overrides. Both of the HTTP handlers accept
// the older `skus`/`copies_override` shape as well as the newer per-line one,
// so this is what keeps every existing caller behaving exactly as before.
func SKUSelections(skus []string, copyOverrides map[string]int) []StickerLineSelection {
	selections := make([]StickerLineSelection, 0, len(skus))
	for _, sku := range skus {
		selections = append(selections, StickerLineSelection{SKU: sku, Copies: copyOverrides[sku]})
	}
	return selections
}

// matchStickerLine reports whether sel addresses line, and how many copies it
// asks for. A selection with no BatchNo matches every lot of its SKU.
func matchStickerLine(sel StickerLineSelection, line DocStickerLine) bool {
	return sel.SKU == line.SKU && (sel.BatchNo == "" || sel.BatchNo == line.BatchNo) && (sel.Store == "" || sel.Store == line.Store)
}

// filterStickerLines keeps only the lines addressed by selections, and applies
// each selection's copy count to the line it matched. An empty selection means
// "every line" - this is what makes printing the whole document and printing
// one line the same code path, just a different selection size.
func filterStickerLines(lines []DocStickerLine, selections []StickerLineSelection) []DocStickerLine {
	if len(selections) == 0 {
		return lines
	}
	filtered := make([]DocStickerLine, 0, len(lines))
	for _, l := range lines {
		for _, sel := range selections {
			if !matchStickerLine(sel, l) {
				continue
			}
			if sel.Copies > 0 {
				l.Qty = sel.Copies
			}
			l.TemplateID = strings.TrimSpace(sel.TemplateID)
			filtered = append(filtered, l)
			break // one line prints once even if two selections name it
		}
	}
	return filtered
}

// PrintStickersForDocument resolves sourceDoctype/sourceDocID's line items,
// prints (and logs) one sticker per line via the same resolveAndLogSticker
// PrintStickers uses, and returns the labels sorted by resolved category so
// same-category labels come off the printer contiguously - each category's
// own StickerTemplate still renders its own label, this only orders the
// batch so a mixed-category GRN prints as separable stacks per category.
//
// selections narrows the run to just those lines (nil/empty = every line -
// "print the whole GRN"; one selection - "print this one line"), and carries
// each line's copy count, e.g. after the user edits the review table. See
// StickerLineSelection for why a line is addressed by SKU *and* batch.
func PrintStickersForDocument(tenantID, sourceDoctype, sourceDocID, printerCode, printedBy, reprintReason string, selections []StickerLineSelection, opts ...StickerPrintOptions) ([]StickerLabel, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	if reprintReason, err = normalizeReprintReason(tenantID, reprintReason); err != nil { // Stage 74.1.1
		return nil, err
	}
	if err := checkPrinterActive(schema, printerCode); err != nil {
		return nil, err
	}

	lines, err := ResolveDocumentStickerLines(tenantID, sourceDoctype, sourceDocID)
	if err != nil {
		return nil, err
	}
	lines = filterStickerLines(lines, selections)
	if len(lines) == 0 {
		return nil, fmt.Errorf("no stickerable lines found on %s %s", sourceDoctype, sourceDocID)
	}

	labels := make([]StickerLabel, 0, len(lines))
	for lineIndex, line := range lines {
		// filterStickerLines has already applied the selection's own copy count
		// to line.Qty, so a line reaching here always carries its final count.
		copies := line.Qty
		if copies <= 0 {
			copies = 1
		}
		label, err := stickerLabel(opts, tenantID, schema, line.SKU, copies, printerCode, printedBy, reprintReason, sourceDoctype, sourceDocID, line.BatchNo, line.ExpiryDate, line.TemplateID, lineIndex, line.PieceCode)
		if err != nil {
			return nil, err
		}
		label.Qty = copies
		label.Store = line.Store
		labels = append(labels, label)
	}

	// 639.3: an MRP change's run stays store by store, in the order its lines
	// came; within a store, and on every other document, category stacks.
	storeAt, names := map[string]int{}, map[string]string{}
	for _, l := range lines {
		if _, ok := storeAt[l.Store]; !ok {
			storeAt[l.Store] = len(storeAt)
		}
		names[l.Store] = firstNonEmpty(l.StoreName, l.Store)
	}
	sort.SliceStable(labels, func(i, j int) bool {
		if a, b := storeAt[labels[i].Store], storeAt[labels[j].Store]; a != b {
			return a < b
		}
		return strings.ToLower(labels[i].Category) < strings.ToLower(labels[j].Category)
	})
	if stickerStoreSeparators(opts) {
		labels = withStoreSeparators(labels, names)
	}
	return labels, nil
}

// withStoreSeparators puts before each store's stickers a label with the
// store's name and then a blank label (639.3, owner: "next sticker will show
// which store name it belongs to than space/empty and next stores 5
// sticker"). Both take the size of the sticker that follows them.
func withStoreSeparators(labels []StickerLabel, names map[string]string) []StickerLabel {
	out := make([]StickerLabel, 0, len(labels)+2*len(names))
	prev := ""
	for i, l := range labels {
		if l.Store != "" && (i == 0 || l.Store != prev) {
			size := StickerLabel{Store: l.Store, Qty: 1, TemplateID: l.TemplateID, TemplateName: l.TemplateName,
				TemplateElements: l.TemplateElements, LabelWidthMM: l.LabelWidthMM, LabelHeightMM: l.LabelHeightMM}
			sep, blank := size, size
			sep.Kind, sep.Name = "store", firstNonEmpty(names[l.Store], l.Store)
			blank.Kind = "blank"
			out = append(out, sep, blank)
		}
		prev = l.Store
		out = append(out, l)
	}
	return out
}

// resolveMRPChangeStickerLines (639.3) is an applied MRP change's items as
// they sit on the shelves: one line per item per store with stock on hand,
// store after store (by name), the change's own item order within a store.
func resolveMRPChangeStickerLines(tenantID, id string) ([]DocStickerLine, error) {
	data, status, err := fetchDocData(tenantID, MRPChangeDoctype, id)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no MRP change is numbered %q - pick one from the list under the box", id)
	}
	if err != nil {
		return nil, fmt.Errorf("could not load MRP change %s: %v", id, err)
	}
	if status != "Applied" {
		return nil, fmt.Errorf("MRP change %s is %s - its stickers print once it applies", firstNonEmpty(strField(data, "code"), id), firstNonEmpty(status, "not applied"))
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	// A stock row names its item by code or, on older stock, by id.
	codeOf, rank, keys := map[string]string{}, map[string]int{}, []string{}
	for _, l := range jsonLines(data["items"]) {
		code := firstNonEmpty(strField(l, "sku"), strField(l, "item_id"))
		if code == "" {
			continue
		}
		if _, ok := rank[code]; !ok {
			rank[code] = len(rank)
		}
		for _, k := range []string{code, strField(l, "item_id")} {
			if k != "" {
				codeOf[k] = code
				keys = append(keys, k)
			}
		}
	}
	if len(keys) == 0 {
		return nil, nil
	}
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT ia.location_code, COALESCE(MAX(NULLIF(l.data->>'name', '')), ia.location_code), ia.sku, SUM(ia.on_hand)::int
		  FROM %[1]s.inventory_availability ia
		  LEFT JOIN %[1]s.documents l ON l.doctype = 'Location' AND l.deleted_at IS NULL AND (l.id = ia.location_code OR l.data->>'code' = ia.location_code)
		 WHERE ia.sku = ANY($1)
		 GROUP BY ia.location_code, ia.sku
		HAVING SUM(ia.on_hand) > 0`, schema), pq.Array(keys))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type stock struct {
		store, name, code string
		qty               int
	}
	var all []stock
	for rows.Next() {
		var s stock
		var sku string
		if err := rows.Scan(&s.store, &s.name, &sku, &s.qty); err != nil {
			return nil, err
		}
		s.code = codeOf[sku]
		all = append(all, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// One line per item per store, even when its stock sits under its code and its id.
	merged := map[string]*stock{}
	var order []*stock
	for i := range all {
		k := all[i].store + "\x00" + all[i].code
		if m, ok := merged[k]; ok {
			m.qty += all[i].qty
			continue
		}
		merged[k] = &all[i]
		order = append(order, &all[i])
	}
	sort.SliceStable(order, func(i, j int) bool {
		a, b := order[i], order[j]
		if a.name != b.name {
			return strings.ToLower(a.name) < strings.ToLower(b.name)
		}
		if a.store != b.store {
			return a.store < b.store
		}
		return rank[a.code] < rank[b.code]
	})
	out := make([]DocStickerLine, 0, len(order))
	for _, s := range order {
		out = append(out, DocStickerLine{SKU: s.code, Qty: s.qty, Store: s.store, StoreName: s.name})
	}
	return out, nil
}

// StickerPreviewLine is one line of the pre-print review table - read-only,
// no sticker_print_log write, so a user can reopen/recompute the preview
// (e.g. after editing copy counts) as many times as they like before
// actually committing to a print.
type StickerPreviewLine struct {
	SKU          string `json:"sku"`
	Code         string `json:"code,omitempty"`      // ask 363.2: the Combination ID
	DesignNo     string `json:"design_no,omitempty"` // ask 363.2: its design's Design No
	Name         string `json:"name"`
	Category     string `json:"category"`
	ProductType  string `json:"product_type,omitempty"` // Stage 119.5: the Print screen can keep a pick as this type's rule
	Qty          int    `json:"qty"`
	Barcode      string `json:"barcode,omitempty"` // Stage 111.2: a scan finds its line by this or the SKU
	BatchNo      string `json:"batch_no,omitempty"`
	ExpiryDate   string `json:"expiry_date,omitempty"`
	TemplateID   string `json:"template_id,omitempty"`
	TemplateName string `json:"template_name"`
	TemplateRule string `json:"template_rule"` // which rule picked it (Stage 70)
	// Ask 393.1: the MRP the sticker prints - the lot's own MRP from its
	// receipt, else the item's (as resolveStickerLabel). 0 = none set.
	MRP float64 `json:"mrp,omitempty"`
	// 639.3: the store an MRP change line counts, its code and name.
	Store     string `json:"store,omitempty"`
	StoreName string `json:"store_name,omitempty"`
}

// PreviewDocumentStickerLines is ResolveDocumentStickerLines plus the Item
// and StickerTemplate lookups the review table needs to show a user, before
// they've committed to printing anything, which category/template each line
// will actually use.
func PreviewDocumentStickerLines(tenantID, sourceDoctype, sourceDocID string) ([]StickerPreviewLine, error) {
	lines, err := ResolveDocumentStickerLines(tenantID, sourceDoctype, sourceDocID)
	if err != nil {
		return nil, err
	}
	preview := make([]StickerPreviewLine, 0, len(lines))
	for _, line := range lines {
		p := StickerPreviewLine{SKU: line.SKU, Qty: line.Qty, BatchNo: line.BatchNo, ExpiryDate: line.ExpiryDate, TemplateName: "Standard label", Store: line.Store, StoreName: line.StoreName}
		var item map[string]interface{}
		if resolved, err := ResolveItemBySKU(tenantID, line.SKU); err == nil {
			item = resolved.Data
			if v, ok := item["name"].(string); ok {
				p.Name = v
			}
			if v, ok := item["barcode"].(string); ok {
				p.Barcode = v
			}
			if v, ok := item["category"].(string); ok {
				p.Category = v
			}
			p.ProductType = pimString(item["product_type"])
			p.MRP = numFromInterface(item["mrp"])
			code, _ := item["code"].(string)
			if b, _ := GetBatch(tenantID, firstNonEmpty(code, line.SKU), line.BatchNo); b != nil && b.MRP > 0 {
				p.MRP = b.MRP
			}
		}
		tmpl, rule, err := ResolveStickerTemplateForItem(tenantID, item, p.Category)
		if err == nil && tmpl != nil {
			p.TemplateID, p.TemplateName = tmpl.ID, tmpl.Name
		}
		p.TemplateRule = rule
		preview = append(preview, p)
	}
	// Ask 363.2: each line's Combination ID and Design No, in one read.
	skus := make([]string, len(preview))
	for i, p := range preview {
		skus[i] = p.SKU
	}
	if schema, err := db.GetTenantSchema(tenantID); err == nil && len(skus) > 0 {
		if info, err := loadStockItems(tenantID, schema, skus); err == nil {
			for i := range preview {
				if it, ok := info[preview[i].SKU]; ok && it.Code != "" {
					preview[i].Code, preview[i].DesignNo = it.Code, it.DesignNo
				}
			}
		}
	}
	return preview, nil
}

// StickerSourceDoc is one row of the sticker screen's Document list (134.1b):
// number, date, store and status - enough to pick what to label, and nothing
// a role printing stickers without the receipt's own read permission should
// not see.
type StickerSourceDoc struct {
	ID       string `json:"id"`
	Number   string `json:"number,omitempty"` // 639.3: its printed number when the id is not (an MRP change)
	Date     string `json:"posting_date,omitempty"`
	Location string `json:"location,omitempty"`
	Status   string `json:"status"`
}

// SearchStickerSourceDocs lists a sticker source's documents whose number
// contains q, newest first, within the session's scope (a store's staff see
// their store's receipts). Cancelled documents print nothing and are left out.
func SearchStickerSourceDocs(tenantID, doctype, q string, limit int, session SessionScope) ([]StickerSourceDoc, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 50 {
		limit = 50
	}
	where := "doctype = $1 AND deleted_at IS NULL AND COALESCE(status, '') <> 'Cancelled'"
	args := []interface{}{doctype}
	if q = strings.TrimSpace(q); q != "" {
		args = append(args, "%"+strings.ToLower(q)+"%")
		where += fmt.Sprintf(" AND (LOWER(id) LIKE $%d OR LOWER(COALESCE(data->>'code', '')) LIKE $%[1]d)", len(args))
	}
	// The document API's own list scope, so this list never shows a row the
	// session's store could not see there.
	if constraints, known := ScopeConstraints(doctype, session); known {
		for _, c := range constraints {
			cond, cargs := c.ListCondition(len(args) + 1)
			where += " AND " + cond
			args = append(args, cargs...)
		}
	} else if !HasFullAccess(session.Role) {
		args = append(args, session.LocationCode)
		where += fmt.Sprintf(" AND (COALESCE(data->>'location', data->>'location_code') = $%d OR COALESCE(data->>'location', data->>'location_code') IS NULL)", len(args))
	}
	args = append(args, limit)
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT id, COALESCE(data->>'code', ''), COALESCE(data->>'posting_date', data->>'date', data->>'effective_date', ''), COALESCE(data->>'location', data->>'location_code', ''), COALESCE(status, '')
		  FROM %s.documents WHERE %s
		 ORDER BY updated_at DESC NULLS LAST, id DESC LIMIT $%d`, schema, where, len(args)), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []StickerSourceDoc{}
	for rows.Next() {
		var d StickerSourceDoc
		if err := rows.Scan(&d.ID, &d.Number, &d.Date, &d.Location, &d.Status); err != nil {
			return nil, err
		}
		if d.Number == d.ID {
			d.Number = ""
		}
		out = append(out, d)
	}
	return out, rows.Err()
}
