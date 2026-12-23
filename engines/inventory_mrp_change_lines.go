// engines: the lines of a new MRP change, from an uploaded file (by Design, Combination ID or
// barcode) or from any stock document.

package engines

import (
	"fmt"
	"strings"
	"wholeops_erp/db"

	"github.com/lib/pq"
)

// Ask 639.1 / 639.2 (owner, 2026-12-23: "mrp change can happen in bulk upload
// of design, combination id or barcode ... or i may load by any transaction").
// DraftMRPChangeLines turns either into the lines the New MRP change page
// shows - each item once, with its current MRP, sale price and stock on hand -
// and writes nothing: CreateMRPChange checks and saves them as before.

// MRPChangeUploadRow is one row of an uploaded file: the code in the column
// the user chose and its New MRP (0 when the file left it blank).
type MRPChangeUploadRow struct {
	Code   string  `json:"code"`
	NewMRP float64 `json:"new_mrp"`
}

// MRPChangeLinesInput is an upload (By and Rows) or a document (SourceDoctype
// and SourceID).
type MRPChangeLinesInput struct {
	By            string               `json:"by"` // design | combination | barcode
	Rows          []MRPChangeUploadRow `json:"rows"`
	SourceDoctype string               `json:"source_doctype"`
	SourceID      string               `json:"source_id"`
}

// MRPChangeLineDraft is one item for the page's lines.
type MRPChangeLineDraft struct {
	SKU       string  `json:"sku"`
	Name      string  `json:"name"`
	MRP       float64 `json:"mrp"`
	SalePrice float64 `json:"sale_price"`
	NewMRP    float64 `json:"new_mrp,omitempty"`
	OnHand    int     `json:"on_hand"`
	From      string  `json:"from,omitempty"` // the design or code of the row it came from
}

// MRPChangeLinesResult is the lines in file or document order, and each
// uploaded code that matched nothing.
type MRPChangeLinesResult struct {
	Lines   []MRPChangeLineDraft `json:"lines"`
	Missing []string             `json:"missing"`
}

const mrpChangeUploadMax = 2000

// DraftMRPChangeLines resolves an upload or a document into MRP change lines.
func DraftMRPChangeLines(tenantID string, in MRPChangeLinesInput) (*MRPChangeLinesResult, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	out := &MRPChangeLinesResult{Lines: []MRPChangeLineDraft{}, Missing: []string{}}
	type pick struct {
		sku, from string
		mrp       float64
	}
	var picks []pick
	if doctype := strings.TrimSpace(in.SourceDoctype); doctype != "" {
		id := strings.TrimSpace(in.SourceID)
		if id == "" {
			return nil, &ValidationError{Code: "GLOBAL-0001", SubFor: "Document", Message: "enter the document's number"}
		}
		if doctype == MRPChangeDoctype {
			return nil, &ValidationError{Code: "GLOBAL-0003", SubFor: "Document", Message: "pick a stock document, not an MRP change"}
		}
		docID := documentIDByNumber(schema, doctype, id)
		lines, err := ResolveDocumentStickerLines(tenantID, doctype, docID)
		if err != nil {
			return nil, &ValidationError{Code: "GLOBAL-0004", SubFor: "Document", Message: err.Error()}
		}
		for _, l := range lines {
			picks = append(picks, pick{sku: l.SKU})
		}
	} else {
		kept := in.Rows[:0:0] // a row with no code (a blank line, a note) is not an item
		for _, r := range in.Rows {
			if strings.TrimSpace(r.Code) != "" {
				kept = append(kept, r)
			}
		}
		in.Rows = kept
		if len(in.Rows) == 0 {
			return nil, &ValidationError{Code: "GLOBAL-0001", SubFor: "File", Message: "the file has no rows"}
		}
		if len(in.Rows) > mrpChangeUploadMax {
			return nil, &ValidationError{Code: "GLOBAL-0002", SubFor: "File", Message: fmt.Sprintf("upload at most %d rows at a time", mrpChangeUploadMax)}
		}
		switch strings.ToLower(strings.TrimSpace(in.By)) {
		case "design":
			byDesign, err := designItems(schema, in.Rows)
			if err != nil {
				return nil, err
			}
			for _, r := range in.Rows {
				code := strings.TrimSpace(r.Code)
				skus := byDesign[strings.ToLower(code)]
				if len(skus) == 0 {
					out.Missing = append(out.Missing, code)
				}
				for _, s := range skus {
					picks = append(picks, pick{sku: s, from: code, mrp: r.NewMRP})
				}
			}
		case "combination", "barcode":
			codes := make([]string, len(in.Rows))
			for i, r := range in.Rows {
				codes[i] = r.Code
			}
			resolved, err := ResolveLineCodes(tenantID, codes)
			if err != nil {
				return nil, err
			}
			for i, r := range resolved {
				sku := r.SKU
				if !r.Found { // a receipt-date barcode (57.7) is in the ItemBarcode register
					if it, _, e := ResolveUploadedItem(tenantID, strings.TrimSpace(in.Rows[i].Code)); e == nil && it != nil {
						sku = firstNonEmpty(strField(it.Data, "code"), it.ID)
					}
				}
				if sku == "" {
					out.Missing = append(out.Missing, strings.TrimSpace(in.Rows[i].Code))
					continue
				}
				picks = append(picks, pick{sku: sku, from: strings.TrimSpace(in.Rows[i].Code), mrp: in.Rows[i].NewMRP})
			}
		default:
			return nil, &ValidationError{Code: "GLOBAL-0002", SubFor: "By", Message: "choose Design, Combination ID or Barcode"}
		}
	}

	// Each item once, in order; a later row of the same item sets its MRP.
	order := []string{}
	byKey := map[string]*pick{}
	for i := range picks {
		p := picks[i]
		if p.sku == "" {
			continue
		}
		if prev, ok := byKey[p.sku]; ok {
			if p.mrp > 0 {
				prev.mrp = p.mrp
			}
			continue
		}
		order = append(order, p.sku)
		byKey[p.sku] = &p
	}
	if len(order) == 0 {
		return out, nil
	}
	items := map[string]map[string]interface{}{}
	if err := eachDocData(fmt.Sprintf(`SELECT id, data::text FROM %s.documents
		WHERE doctype = 'Item' AND deleted_at IS NULL AND (id = ANY($1) OR data->>'code' = ANY($1))`, schema), order,
		func(id string, d map[string]interface{}) {
			items[id] = d
			if c := strField(d, "code"); c != "" {
				items[c] = d
			}
		}); err != nil {
		return nil, err
	}
	onHand := map[string]int{}
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT sku, COALESCE(SUM(on_hand), 0)::int FROM %s.inventory_availability WHERE sku = ANY($1) GROUP BY sku`, schema), pq.Array(order))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var sku string
		var n int
		if err := rows.Scan(&sku, &n); err != nil {
			return nil, err
		}
		onHand[sku] = n
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, sku := range order {
		d := items[sku]
		if d == nil {
			out.Missing = append(out.Missing, sku)
			continue
		}
		p := byKey[sku]
		out.Lines = append(out.Lines, MRPChangeLineDraft{SKU: firstNonEmpty(strField(d, "code"), sku), Name: strField(d, "name"),
			MRP: numFromInterface(d["mrp"]), SalePrice: numFromInterface(d["sale_price"]), NewMRP: round2(p.mrp), OnHand: onHand[sku], From: p.from})
	}
	return out, nil
}

// designItems maps each uploaded design (its id, code or Design Number, in
// lower case) to the codes of its combinations, in code order.
func designItems(schema string, rows []MRPChangeUploadRow) (map[string][]string, error) {
	want := []string{}
	for _, r := range rows {
		if c := strings.TrimSpace(r.Code); c != "" {
			want = append(want, strings.ToLower(c))
		}
	}
	out := map[string][]string{}
	if len(want) == 0 {
		return out, nil
	}
	q, err := db.DB.Query(fmt.Sprintf(`
		SELECT LOWER(f.id), LOWER(COALESCE(f.data->>'code', '')), LOWER(COALESCE(f.data->>'design_number', '')), COALESCE(NULLIF(i.data->>'code', ''), i.id)
		  FROM %[1]s.documents f
		  JOIN %[1]s.documents i ON i.doctype = 'Item' AND i.deleted_at IS NULL
		   AND COALESCE(NULLIF(i.data->>'family', ''), i.data->>'parent_product_code') IN (f.id, f.data->>'code')
		 WHERE f.doctype = 'ProductFamily' AND f.deleted_at IS NULL
		   AND (LOWER(f.id) = ANY($1) OR LOWER(f.data->>'code') = ANY($1) OR LOWER(f.data->>'design_number') = ANY($1))
		 ORDER BY 4`, schema), pq.Array(want))
	if err != nil {
		return nil, err
	}
	defer q.Close()
	for q.Next() {
		var id, code, number, sku string
		if err := q.Scan(&id, &code, &number, &sku); err != nil {
			return nil, err
		}
		for _, k := range []string{id, code, number} {
			if k != "" && !containsString(out[k], sku) {
				out[k] = append(out[k], sku)
			}
		}
	}
	return out, q.Err()
}

// documentIDByNumber is the id of the document of doctype whose id or printed
// number (data.code, as DocumentNumber reads it) is text; text itself when
// none is, so the reader's own "not found" names what was typed.
func documentIDByNumber(schema, doctype, text string) string {
	var id string
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT id FROM %s.documents WHERE doctype = $1 AND deleted_at IS NULL AND (id = $2 OR data->>'code' = $2)
		ORDER BY (id = $2) DESC LIMIT 1`, schema), doctype, text).Scan(&id); err != nil || id == "" {
		return text
	}
	return id
}
