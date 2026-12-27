// engines: uploads lines into a transaction from a barcode and quantity file.

package engines

import (
	"errors"
	"fmt"
	"strings"

	"wholeops_erp/db"

	"github.com/lib/pq"
)

// Stage 85.E8 (77.14): lines uploaded into a transaction from a template
// (Barcode, Qty). The screen parses the file; this says which item each
// code is - by item code, id or barcode - so a row that matches nothing is
// listed back to the user, never silently dropped.

// ResolvedLineCode is one uploaded code and the item it is, if any. A purchase
// order's upload (Design Number, Combination, Qty) checks the row's design
// against DesignNumber: the item's design's number, else its code, else the
// item's own design reference.
type ResolvedLineCode struct {
	Code         string `json:"code"`
	SKU          string `json:"sku"`
	Name         string `json:"name"`
	Found        bool   `json:"found"`
	Design       string `json:"design,omitempty"`
	DesignNumber string `json:"design_number,omitempty"`
	Company      bool   `json:"company,omitempty"` // a company item (672.2): only a Company use PO takes it
}

// lostZeroCodes is what an all-digit code may have been before Excel dropped
// its leading zeros (ask 625). A cell that is not text, or a CSV opened in
// Excel, turns 0200000004798 into 200000004798, and every barcode the ERP
// issues starts with a zero. Only for a code that matched nothing as it is.
func lostZeroCodes(code string) []string {
	if len(code) < 6 || strings.Trim(code, "0123456789") != "" {
		return nil
	}
	var out []string
	for _, width := range []int{13, 12, 8, 14} { // EAN-13, UPC, EAN-8, carton
		if len(code) < width {
			out = append(out, strings.Repeat("0", width-len(code))+code)
		}
	}
	return out
}

// ResolveUploadedItem is ResolveItemBySKU for a code read from an Excel or CSV
// file, which may have lost its leading zeros. It also returns the code as the
// item has it.
func ResolveUploadedItem(tenantID, code string) (*ResolvedItem, string, error) {
	item, err := ResolveItemBySKU(tenantID, code)
	if tag := AssetTagRefusal(err); tag != nil {
		return nil, code, tag // 646.12
	}
	if !errors.Is(err, ErrItemNotFound) {
		return item, code, err
	}
	for _, c := range lostZeroCodes(code) {
		if it, e := ResolveItemBySKU(tenantID, c); e == nil {
			return it, c, nil
		}
	}
	return nil, code, err
}

// ResolveLineCodes maps codes to items, in the order given (at most 2000).
func ResolveLineCodes(tenantID string, codes []string) ([]ResolvedLineCode, error) {
	if len(codes) > 2000 {
		return nil, &ValidationError{Code: "GLOBAL-0002", Message: "Upload at most 2000 lines at a time."}
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	clean := make([]string, 0, len(codes))
	for _, c := range codes {
		if c = strings.TrimSpace(c); c != "" {
			clean = append(append(clean, c), lostZeroCodes(c)...)
		}
	}
	found := map[string]ResolvedLineCode{}
	if len(clean) > 0 {
		rows, err := db.DB.Query(fmt.Sprintf(`
			SELECT i.id, COALESCE(NULLIF(i.data->>'code', ''), i.id), COALESCE(i.data->>'barcode', ''), COALESCE(i.data->>'name', ''),
			       COALESCE(f.id, f.ref, ''), COALESCE(NULLIF(f.data->>'design_number', ''), NULLIF(f.data->>'code', ''), f.ref, ''),
			       i.doctype <> 'Item'
			  FROM %[1]s.documents i
			  LEFT JOIN LATERAL (
			       SELECT r.ref, d.id, d.data
			         FROM (SELECT COALESCE(NULLIF(i.data->>'family', ''), NULLIF(i.data->>'parent_product_code', '')) AS ref) r
			         LEFT JOIN %[1]s.documents d ON r.ref IS NOT NULL AND d.doctype = 'ProductFamily' AND d.deleted_at IS NULL
			              AND (d.id = r.ref OR d.data->>'code' = r.ref)
			        ORDER BY (d.id = r.ref) DESC NULLS LAST
			        LIMIT 1) f ON true
			 WHERE i.doctype IN ('Item', $2) AND i.deleted_at IS NULL
			   AND (i.id = ANY($1) OR i.data->>'code' = ANY($1) OR i.data->>'barcode' = ANY($1))
			 ORDER BY i.doctype <> 'Item'`, schema), pq.Array(clean), CompanyItemDoctype)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var id, code, barcode, name, design, designNo string
			var company bool
			if err := rows.Scan(&id, &code, &barcode, &name, &design, &designNo, &company); err != nil {
				return nil, err
			}
			r := ResolvedLineCode{SKU: code, Name: name, Found: true, Design: design, DesignNumber: designNo, Company: company}
			for _, k := range []string{id, code, barcode} {
				if k != "" {
					if _, taken := found[k]; !taken {
						found[k] = r
					}
				}
			}
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	out := make([]ResolvedLineCode, 0, len(codes))
	for _, raw := range codes {
		c := strings.TrimSpace(raw)
		r, ok := found[c]
		for _, z := range lostZeroCodes(c) {
			if ok {
				break
			}
			r, ok = found[z]
		}
		r.Code = raw
		out = append(out, r)
	}
	return out, nil
}
