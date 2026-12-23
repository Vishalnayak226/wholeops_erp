// engines: the MRP-change heal - gives the stock's batches the MRP of a change applied before
// MRP Change reached them.

package engines

import (
	"fmt"
)

// The MRP-change heal (638.2). Until 638.1 an applied MRP Change set only the
// item master's MRP; the batches the stock came in on kept their receipt's
// MRP, and the till charges a batch's MRP (94.6), so the stock went on selling
// at the old one (minn, 2026-12-23: I01105 changed 1299 -> 1499 still billed
// 1299). The heal lists each batch received before the item's latest applied
// change whose MRP differs from it, and Run heal gives it the change's MRP.
// It skips an item whose MRP has moved on since (a goods receipt correction or
// a later change set it), and a batch received after the change, which
// printed its own MRP.

const healMRPBatches = "mrp-change-batches"

// mrpBatchesHealSQL is every batch the heal would reprice, with the MRP it
// gets: %[1]s is the schema. An MRP is compared only when it is a plain number.
const mrpBatchesHealSQL = `
	WITH changes AS (
	  SELECT DISTINCT ON (l->>'item_id')
	         d.id AS change_id, l->>'item_id' AS item_id, COALESCE(NULLIF(l->>'sku', ''), l->>'item_id') AS sku,
	         round((l->>'new_mrp')::numeric, 2) AS new_mrp,
	         COALESCE(NULLIF(d.data->>'applied_at', '')::timestamptz, d.updated_at) AS applied_at
	    FROM %[1]s.documents d, jsonb_array_elements((d.data->>'items')::jsonb) l
	   WHERE d.doctype = 'MRPChange' AND d.status = 'Applied' AND d.deleted_at IS NULL
	     AND COALESCE(l->>'item_id', '') <> '' AND COALESCE(l->>'new_mrp', '') ~ '^[0-9]+([.][0-9]+)?$'
	   ORDER BY l->>'item_id', COALESCE(NULLIF(d.data->>'applied_at', '')::timestamptz, d.updated_at) DESC
	)
	SELECT b.id, COALESCE(b.data->>'item', ''), COALESCE(b.data->>'batch_no', ''), b.data->>'mrp', c.new_mrp::text, c.change_id
	  FROM changes c
	  JOIN %[1]s.documents i ON i.doctype = 'Item' AND i.id = c.item_id AND i.deleted_at IS NULL
	  JOIN %[1]s.documents b ON b.doctype = 'Batch' AND b.deleted_at IS NULL AND b.data->>'item' IN (c.item_id, c.sku)
	 WHERE CASE WHEN i.data->>'mrp' ~ '^[0-9]+([.][0-9]+)?$' THEN round((i.data->>'mrp')::numeric, 2) END = c.new_mrp
	   AND COALESCE(b.data->>'mrp', '') <> ''
	   AND CASE WHEN b.data->>'mrp' ~ '^[0-9]+([.][0-9]+)?$' THEN round((b.data->>'mrp')::numeric, 2) END IS DISTINCT FROM c.new_mrp
	   AND b.created_at <= c.applied_at
	 ORDER BY b.id`

func mrpBatchesHeal() healDef {
	return healDef{
		ID: healMRPBatches, Item: "638.2", Title: "MRP changes reach the stock", FieldLabel: "MRP becomes",
		Doctypes: []string{"Batch"},
		ReadOnly: true,
		count: func(q healQuerier, schema string) (int, error) {
			var n int
			err := q.QueryRow(fmt.Sprintf(`SELECT COUNT(*) FROM (`+mrpBatchesHealSQL+`) x`, schema)).Scan(&n)
			return n, err
		},
		records: func(q healQuerier, schema string, limit int) ([]HealRecord, error) {
			rows, err := q.Query(fmt.Sprintf(mrpBatchesHealSQL+` LIMIT $1`, schema), limit)
			if err != nil {
				return nil, err
			}
			defer rows.Close()
			out := []HealRecord{}
			for rows.Next() {
				var id, item, batch, cur, next, change string
				if err := rows.Scan(&id, &item, &batch, &cur, &next, &change); err != nil {
					return nil, err
				}
				out = append(out, HealRecord{Doctype: "Batch", ID: id, Label: item + " · " + batch + " · " + change, Current: cur, Proposed: next})
			}
			return out, rows.Err()
		},
		check: func(r HealRecord, typed string) error {
			return &ValidationError{Code: "GLOBAL-0002", SubFor: "MRP becomes", Message: "This heal takes no typed value."}
		},
		apply: func(q healQuerier, schema string, typed map[string]string) (int, int, error) {
			res, err := q.Exec(fmt.Sprintf(`WITH todo AS (`+mrpBatchesHealSQL+`)
				UPDATE %[1]s.documents b SET data = jsonb_set(b.data, '{mrp}', to_jsonb(t.new_mrp::numeric)), updated_at = CURRENT_TIMESTAMP,
				       updated_by = COALESCE(NULLIF(current_setting('erp.actor', true), ''), b.updated_by)
				  FROM todo t WHERE b.id = t.id`, schema))
			if err != nil {
				return 0, 0, err
			}
			n, _ := res.RowsAffected()
			return int(n), 0, nil
		},
	}
}
