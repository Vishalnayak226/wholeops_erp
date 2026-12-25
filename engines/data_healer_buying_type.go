// engines: the buying type heal - stamps Company use and the department on receipts, returns and
// bills made before they carried their purchase order's type.

package engines

import "fmt"

// The buying type heal (646.5). Since 646.3 a receipt, return or bill takes
// its PO's type as it is saved. One made earlier from a Company use PO (they
// exist since 0.54.0) has none, so the trading reports would count it. Run
// heal stamps the type, and the PO's department where it has one (646.4). It
// changes no value and posts nothing.

const healBuyingType = "buying-type"

// buyingTypeHealFrom is every such document with its PO. A return may name
// only its receipt, so its PO is found through that.
func buyingTypeHealFrom(schema string) string {
	return fmt.Sprintf(`FROM (
		SELECT d.id, d.doctype, d.data, COALESCE(NULLIF(d.data->>'po_id', ''), g.data->>'po_id') AS po_ref
		  FROM %[1]s.documents d
		  LEFT JOIN %[1]s.documents g ON g.doctype = 'GRN' AND d.doctype <> 'GRN' AND g.id = d.data->>'grn_id'
		 WHERE d.doctype IN ('GRN', 'PurchaseReturn', 'VendorInvoice') AND d.deleted_at IS NULL
		   AND COALESCE(BTRIM(d.data->>'po_kind'), '') = '') x
		JOIN %[1]s.documents p ON p.doctype = 'PurchaseOrder' AND p.id = x.po_ref AND %[2]s`, schema, companyUseSQL("p.data"))
}

func buyingTypeHeal() healDef {
	return healDef{
		ID: healBuyingType, Item: "646.5", Title: "Company use receipts and bills", FieldLabel: "Type",
		Doctypes: []string{"GRN", "PurchaseReturn", "VendorInvoice"},
		ReadOnly: true,
		count: func(q healQuerier, schema string) (int, error) {
			var n int
			err := q.QueryRow(`SELECT COUNT(*) ` + buyingTypeHealFrom(schema)).Scan(&n)
			return n, err
		},
		records: buyingTypeHealRecords,
		check: func(r HealRecord, typed string) error {
			return &ValidationError{Code: "GLOBAL-0002", SubFor: "Type", Message: "This heal takes no typed value."}
		},
		apply: applyBuyingTypeHeal,
	}
}

func buyingTypeHealRecords(q healQuerier, schema string, limit int) ([]HealRecord, error) {
	query := `SELECT x.doctype, x.id, COALESCE(NULLIF(x.data->>'code', ''), x.id), COALESCE(NULLIF(p.data->>'po_number', ''), p.id) ` +
		buyingTypeHealFrom(schema) + ` ORDER BY x.doctype, x.id`
	if limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", limit)
	}
	rows, err := q.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HealRecord
	for rows.Next() {
		var doctype, id, code, po string
		if err := rows.Scan(&doctype, &id, &code, &po); err != nil {
			return nil, err
		}
		out = append(out, HealRecord{Doctype: doctype, ID: id, Label: code + " · " + po, Current: "—", Proposed: poKindCompanyUse})
	}
	return out, rows.Err()
}

func applyBuyingTypeHeal(q healQuerier, schema string, typed map[string]string) (fixed, typedUsed int, err error) {
	res, err := q.Exec(fmt.Sprintf(`UPDATE %s.documents d
		SET data = d.data || jsonb_build_object('po_kind', $1::text)
		           || CASE WHEN COALESCE(h.department, '') = '' THEN '{}'::jsonb ELSE jsonb_build_object('department', h.department) END,
		    updated_by = COALESCE(NULLIF(current_setting('erp.actor', true), ''), d.updated_by),
		    updated_at = CURRENT_TIMESTAMP, version = d.version + 1
		FROM (SELECT x.id, x.doctype, p.data->>'department' AS department `, schema)+buyingTypeHealFrom(schema)+`) h
		WHERE d.id = h.id AND d.doctype = h.doctype`, poKindCompanyUse)
	if err != nil {
		return 0, 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), 0, nil
}
