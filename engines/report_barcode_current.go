// engines: the barcode every report shows - the item's own barcode today, so
// a report, its export and the item's tag all carry the same code (614.1).

package engines

import (
	"database/sql"
	"fmt"
)

// Ask 614: when the 368.3 heal shortened minn's barcodes it kept each old
// 13-digit code in the Item Barcode register (kind Additional) so a tag
// already on the shelf still scans. Reports went on showing those codes - a
// line saved before the heal holds the old code, and Current Stock Barcode
// Detail listed the register itself - so a VLOOKUP of a report against the
// item's barcode found nothing. Every report's Barcode column now goes
// through catBarcode, and the register reports leave the old codes out.

// catBarcode is the barcode a report shows for a row whose record holds code:
// the item's own barcode today. code stays when it is a receipt-date barcode
// (57.7: it names one arrival of the item on purpose), when the row has no
// item, and when the item has no barcode. Anything else - the old code the
// heal kept, a barcode changed by hand on the item, a vendor's code scanned
// at the till - is a code the item no longer carries, so the row shows the
// item's barcode.
func catBarcode(r *catRow, code string) interface{} {
	current := ""
	if r.sku() != "" {
		current = catStr(r.item()["barcode"])
	}
	if code == "" || current == "" || code == current || catDatedBarcode(r, code) {
		return firstNonEmpty(code, current)
	}
	return current
}

// catDatedBarcode reports whether code is a receipt-date barcode, read once
// per report run. A failed read leaves the set empty: the row then shows the
// item's barcode, which still scans as the item.
func catDatedBarcode(r *catRow, code string) bool {
	if r.lk == nil {
		return false
	}
	set, ok := r.lk.extra["datedbarcodes"].(map[string]bool)
	if !ok {
		var err error
		if set, err = catDatedBarcodes(r.lk.schema); err != nil {
			set = map[string]bool{}
		}
		r.lk.extra["datedbarcodes"] = set
	}
	return set[code]
}

// catDatedBarcodes is every receipt-date barcode of a client.
func catDatedBarcodes(schema string) (map[string]bool, error) {
	rows, err := dbQuery(fmt.Sprintf(`SELECT data->>'code' FROM %s.documents
		WHERE doctype = 'ItemBarcode' AND deleted_at IS NULL AND data->>'kind' = 'Dated'`, schema))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	set := map[string]bool{}
	for rows.Next() {
		var c sql.NullString
		if rows.Scan(&c) == nil && c.Valid {
			set[c.String] = true
		}
	}
	return set, rows.Err()
}

// catRetiredBarcodeWhere keeps the register's old codes (the heal's kind
// Additional) out of a report that lists the register: they are a second
// name for an item, not a barcode a receipt gave a unit.
const catRetiredBarcodeWhere = `COALESCE(data->>'kind', '') <> 'Additional'`

// catItemBarcodeStock is today's stock as barcodes for every item that has no
// receipt-date barcode (614.2): one row per store, stock location and item in
// stock, under the item's own barcode, with the item's last goods receipt at
// that store for its GRN, PO, vendor and price. An item with receipt-date
// barcodes is listed by those, from the register (catBarcodes).
var catItemBarcodeStock = &catSource{Label: "Barcode", Rows: itemBarcodeStockRows, SKU: "sku", Qty: "on_hand",
	Cols: itemBarcodeStockCols()}

func itemBarcodeStockCols() map[string]catFn {
	cols := map[string]catFn{}
	for h, f := range invCols {
		cols[h] = f
	}
	for _, h := range []string{"PO No", "GRN No", "Vendor Name", "Vendor Code", "Purchase Price", "Landed Cost", "Margin Amount", "Margin %"} {
		cols[h] = barcodeCols[h]
	}
	cols["Cost Value"] = func(r *catRow) interface{} { return invOwnQty(r) * catItemCost(r) }
	return cols
}

func itemBarcodeStockRows(tenantID, schema string, p map[string]string) ([]*catRow, error) {
	rows, err := invLocationRows(tenantID, schema, p)
	if err != nil || len(rows) == 0 {
		return rows, err
	}
	dated := map[string]bool{}
	q, err := dbQuery(fmt.Sprintf(`SELECT DISTINCT data->>'item' FROM %s.documents
		WHERE doctype = 'ItemBarcode' AND deleted_at IS NULL AND status = 'Active' AND data->>'kind' = 'Dated'`, schema))
	if err != nil {
		return nil, err
	}
	for q.Next() {
		var id sql.NullString
		if q.Scan(&id) == nil && id.Valid {
			dated[id.String] = true
		}
	}
	q.Close()
	if err := q.Err(); err != nil {
		return nil, err
	}
	lastGRN := map[string]string{}
	g, err := dbQuery(fmt.Sprintf(`SELECT DISTINCT ON (data->>'warehouse_id', data->>'item_id')
			COALESCE(data->>'warehouse_id', ''), COALESCE(data->>'item_id', ''), COALESCE(data->>'voucher_id', '')
		FROM %s.documents WHERE doctype = 'StockLedgerEntry' AND deleted_at IS NULL AND data->>'voucher_type' = 'GRN'
		ORDER BY data->>'warehouse_id', data->>'item_id', created_at DESC`, schema))
	if err != nil {
		return nil, err
	}
	for g.Next() {
		var store, sku, grn string
		if g.Scan(&store, &sku, &grn) == nil {
			lastGRN[store+"/"+sku] = grn
		}
	}
	g.Close()
	if err := g.Err(); err != nil {
		return nil, err
	}
	out := rows[:0]
	for _, r := range rows {
		if r.hn("on_hand") <= 0 || dated[r.hs("sku")] {
			continue
		}
		r.H["grn"] = lastGRN[r.hs("location")+"/"+r.hs("sku")]
		out = append(out, r)
	}
	return out, nil
}
