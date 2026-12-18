// engines: a stock count on one sheet - start it with its items, save every quantity together, post what is approved.

package engines

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/lib/pq"
	"wholeops_erp/db"
)

// Item 562.6: a count was one form per item, then one reason and one Post per
// difference. The sheet keeps the same CycleCountLine records, blind (the
// book quantity stays hidden until the lines are compared), the same recount
// and approval rules; it only does them for the whole session at once.

// maxCountSheetLines is the most items one press puts on a sheet.
const maxCountSheetLines = 500

// StartCountSheet adds a line with no quantity for each item to a session -
// a new one when session is blank. An item already on it is left alone.
func StartCountSheet(tenantID, session, location string, skus []string, userID string) (string, int, error) {
	location = strings.TrimSpace(location)
	if location == "" {
		return "", 0, &ValidationError{Code: "GLOBAL-0001", Message: "choose the location to count"}
	}
	seen := map[string]bool{}
	var want []string
	for _, s := range skus {
		if s = strings.TrimSpace(s); s != "" && !seen[s] {
			seen[s] = true
			want = append(want, s)
		}
	}
	if len(want) == 0 {
		return "", 0, &ValidationError{Code: "GLOBAL-0001", Message: "choose the items to count"}
	}
	if len(want) > maxCountSheetLines {
		return "", 0, &ValidationError{Code: "GLOBAL-0002", Message: fmt.Sprintf("a sheet holds up to %d items - start another for the rest", maxCountSheetLines)}
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return "", 0, err
	}
	if session = strings.TrimSpace(session); session == "" {
		session = NewDocIDCompact("CC")
	}
	tx, err := db.DB.Begin()
	if err != nil {
		return "", 0, err
	}
	defer tx.Rollback()
	if err := SetAuditActorTx(tx, userID); err != nil {
		return "", 0, err
	}
	known, err := scanStringSet(tx.Query(fmt.Sprintf(`SELECT data->>'code' FROM %s.documents
		WHERE doctype = 'Item' AND deleted_at IS NULL AND data->>'code' = ANY($1)`, schema), pq.Array(want)))
	if err != nil {
		return "", 0, err
	}
	onSheet, err := scanStringSet(tx.Query(fmt.Sprintf(`SELECT data->>'sku' FROM %s.documents
		WHERE doctype = 'CycleCountLine' AND deleted_at IS NULL AND data->>'count_session' = $1 AND data->>'location' = $2`, schema), session, location))
	if err != nil {
		return "", 0, err
	}
	var ids, rows []string
	for _, sku := range want {
		if !known[sku] {
			return "", 0, &ValidationError{Code: "GLOBAL-0002", Message: fmt.Sprintf("item %s was not found", sku)}
		}
		if onSheet[sku] {
			continue
		}
		id := NewDocIDCompact("CCL")
		b, err := json.Marshal(map[string]interface{}{"id": id, "code": id, "count_session": session, "location": location, "sku": sku, "status": "Draft"})
		if err != nil {
			return "", 0, err
		}
		ids, rows = append(ids, id), append(rows, string(b))
	}
	if len(ids) > 0 {
		if _, err := tx.Exec(fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, data, status, created_by)
			SELECT u.id, 'CycleCountLine', u.data::jsonb, 'Draft', $3 FROM unnest($1::text[], $2::text[]) WITH ORDINALITY AS u(id, data, ord) ORDER BY u.ord`, schema),
			pq.Array(ids), pq.Array(rows), userID); err != nil {
			return "", 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return "", 0, err
	}
	LogAuditEvent(tenantID, userID, "WMS_COUNT_STARTED", "SUCCESS", fmt.Sprintf("Count %s at %s: %d item(s)", session, location, len(ids)))
	return session, len(ids), nil
}

// CountedLine is a quantity typed on the sheet.
type CountedLine struct {
	LineID string  `json:"line_id"`
	Qty    float64 `json:"qty"`
}

// SaveCountSheet keeps the typed quantities and compares the counted lines
// with the book (ReconcileCycleCountDetailed). reason, when given, goes on
// every difference that has none, so the approved ones post by themselves.
func SaveCountSheet(tenantID, session string, counts []CountedLine, reason, userID, role string) (CycleCountReconcileResult, error) {
	var none CycleCountReconcileResult
	if reason = strings.TrimSpace(reason); reason != "" {
		if err := requireActiveReasonCode(tenantID, reason, "Cycle Count Variance"); err != nil {
			return none, err
		}
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return none, err
	}
	sort.Slice(counts, func(i, j int) bool { return counts[i].LineID < counts[j].LineID })
	ids, qtys := make([]string, len(counts)), make([]float64, len(counts))
	for i, c := range counts {
		if c.Qty < 0 {
			return none, &ValidationError{Code: "GLOBAL-0014", SubFor: "Quantity", Message: "a counted quantity cannot be below zero"}
		}
		ids[i], qtys[i] = c.LineID, c.Qty
	}
	if len(counts) > 0 {
		tx, err := db.DB.Begin()
		if err != nil {
			return none, err
		}
		defer tx.Rollback()
		if err := SetAuditActorTx(tx, userID); err != nil {
			return none, err
		}
		if _, err := tx.Exec(fmt.Sprintf(`UPDATE %s.documents d SET data = d.data || jsonb_build_object('counted_qty', u.qty, 'counted_by', $4::text), updated_at = CURRENT_TIMESTAMP
			FROM unnest($1::text[], $2::float8[]) AS u(id, qty)
			WHERE d.id = u.id AND d.doctype = 'CycleCountLine' AND d.deleted_at IS NULL AND d.status = 'Draft' AND d.data->>'count_session' = $3`, schema),
			pq.Array(ids), pq.Array(qtys), session, userID); err != nil {
			return none, err
		}
		if err := tx.Commit(); err != nil {
			return none, err
		}
	}
	res, err := ReconcileCycleCountDetailed(tenantID, session, userID, role)
	if err != nil {
		return res, err
	}
	if reason != "" {
		if _, err := SetCountReasonForAll(tenantID, session, reason, userID); err != nil {
			return res, err
		}
	}
	return res, nil
}

// SetCountReasonForAll puts one reason on every difference of a session that
// has none yet.
func SetCountReasonForAll(tenantID, session, reason, userID string) (int, error) {
	if err := requireActiveReasonCode(tenantID, reason, "Cycle Count Variance"); err != nil {
		return 0, err
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return 0, err
	}
	res, err := execAsActor(userID, fmt.Sprintf(`UPDATE %s.documents
		SET data = data || jsonb_build_object('variance_reason_code', $1::text), updated_at = CURRENT_TIMESTAMP
		WHERE doctype = 'CycleCountLine' AND deleted_at IS NULL AND data->>'count_session' = $2 AND status IN ('Pending Approval', 'Approved')
		  AND COALESCE(data->>'variance_reason_code', '') = ''`, schema), reason, session)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	LogAuditEvent(tenantID, userID, "WMS_VARIANCE_REASON_SET", "SUCCESS", fmt.Sprintf("Set variance reason %s on %d line(s) of count %s", reason, n, session))
	return int(n), nil
}

// PostApprovedCounts posts every approved difference of a session.
func PostApprovedCounts(ctx context.Context, tenantID, session, userID string) (*BulkOutcome, error) {
	lines, err := CycleCountSessionLines(tenantID, session)
	if err != nil {
		return nil, err
	}
	out := NewBulkOutcome()
	for taskAt, l := range lines {
		TaskProgress(taskAt, len(lines))
		if l.Status != "Approved" {
			continue
		}
		if out.Stop(ctx, len(lines)-taskAt, l.ID) {
			break
		}
		what, line := firstNonEmpty(l.ItemName, l.Sku), BulkRef{"CycleCountLine", l.ID}
		if l.ReasonCode == "" {
			out.Skip(what, "Choose a reason", line)
			continue
		}
		out.did(what, line, PostCycleCountAdjustment(tenantID, l.ID, userID))
	}
	return out, nil
}
