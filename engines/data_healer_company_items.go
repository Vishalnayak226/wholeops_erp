// engines: the company item heal - moves the items a company buys for itself
// out of the item master into the Company item master (672.6).

package engines

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/lib/pq"
)

// Before 672.1 a laptop or a chair was an Item of a Fixed Asset type, and
// stationery an Item that keeps no stock. Company use purchases now pick from
// the Company item master alone, so this heal moves the old ones there, each
// under the code it already has: every order, receipt, bill and asset that
// names it still does.
//
//   - An Item of a Fixed Asset type becomes a company item of kind Asset. Its
//     life is the one last given to an asset of it. With none, it arrives with
//     no life and its new assets wait in Draft until somebody fills one in.
//   - An Item bought on a Company use order that keeps no stock and is not sold
//     becomes a company item of kind Used up, with its expense account.
//
// Anything that holds stock or can be sold is left where it is. The Item as it
// was stays in the audit trail.

const healCompanyItems = "company-items"

func companyItemsHeal() healDef {
	return healDef{
		ID: healCompanyItems, Item: "672.6", Title: "Company items in the item master", FieldLabel: "Becomes",
		ReadOnly: true,
		count: func(q healQuerier, schema string) (int, error) {
			moves, err := companyItemMoves(q, schema)
			return len(moves), err
		},
		records: companyItemHealRecords,
		check: func(HealRecord, string) error {
			return &ValidationError{Code: "GLOBAL-0002", SubFor: "Becomes", Message: "This heal takes no typed value."}
		},
		apply: applyCompanyItemsHeal,
	}
}

// companyItemMove is one Item the heal moves, and the company item it becomes.
type companyItemMove struct {
	id, label, was string
	data           map[string]interface{}
}

// becomes is the move in a few words: "Asset · 5 years".
func (m companyItemMove) becomes() string {
	kind := strField(m.data, "kind")
	if kind != companyKindAsset {
		return kind
	}
	if life := numFromInterface(m.data["useful_life_years"]); life > 0 {
		return fmt.Sprintf("%s · %s years", kind, strconv.FormatFloat(life, 'f', -1, 64))
	}
	return kind + " · no life yet"
}

// companyItemMoves lists the Items to move, in code order.
func companyItemMoves(q healQuerier, schema string) ([]companyItemMove, error) {
	tenantID := schemaToTenantID(schema)
	if tenantID == "" {
		return nil, fmt.Errorf("the client for %s was not found", schema)
	}
	types, err := healStrings(q, fmt.Sprintf(`SELECT DISTINCT COALESCE(data->>'item_type', '') FROM %s.documents
		WHERE doctype = 'Item' AND deleted_at IS NULL`, schema))
	if err != nil {
		return nil, err
	}
	assetTypes := []string{}
	for _, t := range types {
		if ItemTypeRulesFor(tenantID, strings.TrimSpace(t)).FixedAsset {
			assetTypes = append(assetTypes, t)
		}
	}
	bought, err := companyUseLineCodes(q, schema)
	if err != nil || len(assetTypes)+len(bought) == 0 {
		return nil, err
	}
	lives, err := companyAssetLives(q, schema)
	if err != nil {
		return nil, err
	}

	rows, err := q.Query(fmt.Sprintf(`
		SELECT i.id, i.data::text FROM %[1]s.documents i
		 WHERE i.doctype = 'Item' AND i.deleted_at IS NULL
		   AND (COALESCE(i.data->>'item_type', '') = ANY($1) OR i.data->>'code' = ANY($2) OR i.id = ANY($2))
		   AND NOT EXISTS (SELECT 1 FROM %[1]s.documents c WHERE c.doctype = $3 AND c.deleted_at IS NULL
		                    AND LOWER(c.data->>'code') = LOWER(i.data->>'code'))
		 ORDER BY i.data->>'code', i.id`, schema), pq.Array(assetTypes), pq.Array(bought), CompanyItemDoctype)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []companyItemMove
	for rows.Next() {
		var id, raw string
		if err := rows.Scan(&id, &raw); err != nil {
			return nil, err
		}
		var item map[string]interface{}
		if err := json.Unmarshal([]byte(raw), &item); err != nil {
			return nil, fmt.Errorf("item %s: %w", id, err)
		}
		code := firstNonEmpty(strings.TrimSpace(strField(item, "code")), id)
		name := firstNonEmpty(strField(item, "name"), strField(item, "item_name"), code)
		m := companyItemMove{id: id, label: code + " · " + name, was: ItemTypeName(item), data: map[string]interface{}{
			"code": code, "name": name, "status": "Active"}}
		if s := strField(item, "status"); s != "" && !strings.EqualFold(s, "Active") {
			m.data["status"] = "Inactive"
		}
		for _, f := range []string{"category", "uom", "hsn_code", "tax_treatment", "gst_rate"} {
			if v, ok := item[f]; ok && v != nil && fmt.Sprint(v) != "" {
				m.data[f] = v
			}
		}
		policy := ItemPolicyFor(tenantID, item)
		switch {
		case IsFixedAssetItem(tenantID, item):
			m.data["kind"], m.data["value_change"] = companyKindAsset, valueLoses
			if life := lives[code]; life > 0 {
				m.data["useful_life_years"] = life
			}
		case !policy.Tracked() && policy.Sellability == SellNot:
			m.data["kind"] = companyKindUsedUp
			if policy.ExpenseAccount != "" {
				m.data["expense_account_code"] = policy.ExpenseAccount
			}
		default:
			continue // it holds stock or is sold: a selling item, whoever bought it
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// companyUseLineCodes is every item code on a Company use order or requisition.
func companyUseLineCodes(q healQuerier, schema string) ([]string, error) {
	lines, err := healStrings(q, fmt.Sprintf(`SELECT d.data->>'items' FROM %s.documents d
		WHERE d.doctype IN ('PurchaseOrder', 'PurchaseRequisition') AND d.deleted_at IS NULL
		  AND COALESCE(d.data->>'items', '') <> '' AND %s`, schema, companyUseSQL("d.data")))
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, raw := range lines {
		parsed, err := parsePOLineMaps(raw)
		if err != nil {
			continue // a line list nobody can read names no item
		}
		for _, l := range parsed {
			if sku := strings.TrimSpace(strField(l, "sku")); sku != "" {
				seen[sku] = true
			}
		}
	}
	out := make([]string, 0, len(seen))
	for sku := range seen {
		out = append(out, sku)
	}
	sort.Strings(out)
	return out, nil
}

// companyAssetLives is the life, in years, last given to an asset of each item.
func companyAssetLives(q healQuerier, schema string) (map[string]float64, error) {
	rows, err := q.Query(fmt.Sprintf(`
		SELECT DISTINCT ON (data->>'item_code') data->>'item_code', data->>'useful_life_years' FROM %s.documents
		 WHERE doctype = 'Asset' AND deleted_at IS NULL AND COALESCE(data->>'item_code', '') <> ''
		   AND COALESCE(data->>'useful_life_years', '') NOT IN ('', '0')
		 ORDER BY data->>'item_code', created_at DESC, id DESC`, schema))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]float64{}
	for rows.Next() {
		var code, life string
		if err := rows.Scan(&code, &life); err != nil {
			return nil, err
		}
		if n, err := strconv.ParseFloat(life, 64); err == nil && n > 0 && n <= 100 {
			out[code] = n
		}
	}
	return out, rows.Err()
}

// healStrings runs a query of one text column.
func healStrings(q healQuerier, query string) ([]string, error) {
	rows, err := q.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func companyItemHealRecords(q healQuerier, schema string, limit int) ([]HealRecord, error) {
	moves, err := companyItemMoves(q, schema)
	if err != nil {
		return nil, err
	}
	if limit > 0 && len(moves) > limit {
		moves = moves[:limit]
	}
	out := make([]HealRecord, 0, len(moves))
	for _, m := range moves {
		out = append(out, HealRecord{Doctype: "Item", ID: m.id, Label: m.label, Current: m.was, Proposed: m.becomes()})
	}
	return out, nil
}

func applyCompanyItemsHeal(q healQuerier, schema string, typed map[string]string) (fixed, typedUsed int, err error) {
	moves, err := companyItemMoves(q, schema)
	if err != nil {
		return 0, 0, err
	}
	for _, m := range moves {
		body, err := json.Marshal(m.data)
		if err != nil {
			return 0, 0, err
		}
		res, err := q.Exec(fmt.Sprintf(`
			UPDATE %s.documents SET doctype = $1, data = $2,
			       updated_by = COALESCE(NULLIF(current_setting('erp.actor', true), ''), updated_by),
			       updated_at = CURRENT_TIMESTAMP, version = version + 1
			 WHERE doctype = 'Item' AND id = $3 AND deleted_at IS NULL`, schema), CompanyItemDoctype, body, m.id)
		if err != nil {
			return 0, 0, fmt.Errorf("item %s: %w", m.label, err)
		}
		if n, _ := res.RowsAffected(); n > 0 {
			fixed++
		}
	}
	return fixed, 0, nil
}
