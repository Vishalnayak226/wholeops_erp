// engines: bulk edit of product documents, up to the set limit.

package engines

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"wholeops_erp/db"
)

// Stage 30.7: the "pim.max_bulk_edit_documents" setting (default still 100),
// shared by bulk edit here and BulkDecideApproval in approval.go.
func maxPIMBulkEditDocumentsFor(tenantID string) int {
	return GetSettingInt(tenantID, "pim.max_bulk_edit_documents")
}

// IsPIMBulkEditableDoctype keeps the PIM bulk-edit endpoint from becoming a
// back door to every generic doctype. Item is included because it is the PIM
// catalog's source of truth even though its legacy module assignment predates
// the PIM module; every other eligible type must belong to module_key=pim.
func IsPIMBulkEditableDoctype(tenantID, doctype string) (bool, error) {
	if doctype == "Item" {
		return true, nil
	}
	moduleKey, err := ModuleForDoctype(tenantID, doctype)
	if err != nil {
		return false, err
	}
	return moduleKey == "pim", nil
}

// BulkUpdateDocuments applies one editable field to a bounded selection of
// PIM documents as one database transaction. It merges the field into each
// existing document (rather than replacing its JSON body), validates every
// resulting record before writing any of them, and preserves the generic
// update path's re-approval-on-edit behavior for approved documents.
func BulkUpdateDocuments(tenantID, doctype string, ids []string, field string, value interface{}, editorUserID, editorRole string) ([]string, error) {
	if strings.TrimSpace(doctype) == "" {
		return nil, fmt.Errorf("doctype is required")
	}
	if field == "" || field == "id" || field == "code" {
		return nil, fmt.Errorf("field %q cannot be bulk edited", field)
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("select at least one document")
	}
	maxBulkDocs := maxPIMBulkEditDocumentsFor(tenantID)
	if len(ids) > maxBulkDocs {
		return nil, fmt.Errorf("bulk edit supports at most %d documents at a time", maxBulkDocs)
	}

	eligible, err := IsPIMBulkEditableDoctype(tenantID, doctype)
	if err != nil {
		return nil, err
	}
	if !eligible {
		return nil, fmt.Errorf("bulk edit is only available for PIM documents and Item")
	}

	fields, err := GetDocTypeMeta(tenantID, doctype)
	if err != nil {
		return nil, err
	}
	fieldExists := false
	for _, meta := range fields {
		if meta.Fieldname == field {
			fieldExists = true
			break
		}
	}
	if !fieldExists {
		return nil, fmt.Errorf("field %q is not defined for %s", field, doctype)
	}

	// Stage 36.7.6: the generic single-document update path already refuses
	// a field a role's field_permissions row marks not-writable
	// (RejectRestrictedFieldWrites, handlers_core_doc_engine.go); this bulk
	// path edits the same documents through a different door and had never
	// been taught the same restriction, so a role blocked from writing a
	// field one-at-a-time could still change it for a hundred documents at
	// once via Group Actions. One check up front (the field is the same for
	// every row in a bulk edit) rather than per-row inside the transaction.
	if err := RejectRestrictedFieldWrites(tenantID, editorRole, doctype, map[string]interface{}{field: value}); err != nil {
		return nil, err
	}

	seen := make(map[string]struct{}, len(ids))
	orderedIDs := make([]string, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			return nil, fmt.Errorf("document id cannot be empty")
		}
		if _, duplicate := seen[id]; duplicate {
			return nil, fmt.Errorf("duplicate document id %q", id)
		}
		seen[id] = struct{}{}
		orderedIDs = append(orderedIDs, id)
	}
	changes := make(map[string]map[string]interface{}, len(orderedIDs))
	for taskAt, id := range orderedIDs {
		TaskProgress(taskAt, len(orderedIDs))
		changes[id] = map[string]interface{}{field: value}
	}
	if err := updateDocumentsEach(tenantID, doctype, changes, editorUserID, editorRole, "Reset to Pending Approval after bulk edit", nil); err != nil {
		return nil, err
	}
	sort.Strings(orderedIDs)
	return orderedIDs, nil
}

// updateDocumentsEach gives each document its own new fields, all in one
// transaction: every document is checked before any is written, and an approved
// one goes back for approval when its type needs one. Bulk edit gives every
// document the same value; a value rule (556.5) gives each its own. alongside,
// when given, is saved or lost together with them.
func updateDocumentsEach(tenantID, doctype string, changes map[string]map[string]interface{}, editorUserID, editorRole, comment string, alongside func(tx *sql.Tx) error) error {
	orderedIDs := make([]string, 0, len(changes))
	variantChange := false
	for id, fields := range changes {
		orderedIDs = append(orderedIDs, id)
		for f := range fields {
			variantChange = variantChange || f == "parent_product_code" || f == "variant_option_values"
		}
	}
	sort.Strings(orderedIDs) // deterministic lock order prevents batch deadlocks

	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	isApprovalGated, err := IsApprovalGated(tenantID, doctype)
	if err != nil {
		return err
	}

	tx, err := db.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := db.SetSearchPath(tx, schema); err != nil {
		return err
	}
	if err := SetAuditActorTx(tx, editorUserID); err != nil {
		return err
	}

	type pendingUpdate struct {
		id          string
		data        map[string]interface{}
		priorStatus string
		newStatus   string
	}
	updates := make([]pendingUpdate, 0, len(orderedIDs))

	for _, id := range orderedIDs {
		var rawData, priorStatus string
		err := tx.QueryRow(fmt.Sprintf(`
			SELECT data, status FROM %s.documents
			WHERE doctype = $1 AND id = $2 FOR UPDATE`, schema), doctype, id).Scan(&rawData, &priorStatus)
		if err != nil {
			return fmt.Errorf("document %q not found: %v", id, err)
		}
		data := map[string]interface{}{}
		if err := json.Unmarshal([]byte(rawData), &data); err != nil {
			return fmt.Errorf("document %q has invalid stored data: %v", id, err)
		}
		for f, v := range changes[id] {
			data[f] = v
		}
		StampStewardshipSource(doctype, data, "ERP", editorUserID) // 47.13.4
		if err := ValidateDocument(tenantID, doctype, data); err != nil {
			return fmt.Errorf("document %q: %v", id, err)
		}

		newStatus := priorStatus
		if s, changed := changes[id]["status"]; changed && s != nil {
			newStatus = fmt.Sprintf("%v", s)
		}
		// Stage 49.3.5: field=status value=Approved used to approve every
		// selected record with no checker at all.
		if err := decidedStatusWriteError(isApprovalGated, priorStatus, newStatus); err != nil {
			return err
		}
		if err := handWrittenStatusError(doctype, priorStatus, newStatus); err != nil { // 660.7
			return err
		}
		if priorStatus == "Approved" && isApprovalGated {
			newStatus = "Pending Approval"
			data["status"] = newStatus
		}
		updates = append(updates, pendingUpdate{id: id, data: data, priorStatus: priorStatus, newStatus: newStatus})
	}

	// Variant uniqueness is normally checked on every Item save. A batch also
	// needs an in-memory check so two selected rows cannot be changed to the
	// same combination before either write is visible to the database query.
	if doctype == "Item" && variantChange {
		batchVariants := map[string]string{}
		for _, update := range updates {
			if err := ValidateItemVariantUniqueness(tenantID, update.id, update.data); err != nil {
				return err
			}
			parent, _ := update.data["parent_product_code"].(string)
			options, _ := update.data["variant_option_values"].(string)
			parent = strings.TrimSpace(parent)
			options = normalizeVariantOptions(options)
			if parent == "" || options == "" {
				continue
			}
			key := parent + "\x00" + options
			if existingID, duplicate := batchVariants[key]; duplicate {
				return fmt.Errorf("selected Items %q and %q would have the same variant combination under parent %q", existingID, update.id, parent)
			}
			batchVariants[key] = update.id
		}
	}

	// Extension hooks are part of the generic-save contract. Run every
	// before-save hook after all validation succeeds but before the transaction
	// writes, so a hook failure leaves the whole selected set unchanged.
	for _, update := range updates {
		if err := InvokeBeforeSaveHooks(tenantID, editorUserID, doctype, update.id, update.data); err != nil {
			return err
		}
	}

	for _, update := range updates {
		encoded, err := json.Marshal(update.data)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(fmt.Sprintf(`
			UPDATE %s.documents SET data = $1, status = $2, updated_at = CURRENT_TIMESTAMP
			WHERE doctype = $3 AND id = $4`, schema), encoded, update.newStatus, doctype, update.id); err != nil {
			if dup := DuplicateKeyRefusal(tenantID, doctype, err); dup != nil { // 140.14.1
				return dup
			}
			return err
		}
		if update.priorStatus == "Approved" && isApprovalGated {
			amount := DocumentBaseAmount(update.data)
			if _, err := tx.Exec(fmt.Sprintf(`
				INSERT INTO %s.approval_log (doctype, document_id, action, actor_user_id, actor_role, amount, comment)
				VALUES ($1, $2, 'Modified', $3, $4, $5, $6)`, schema), doctype, update.id, editorUserID, editorRole, amount, comment); err != nil {
				return err
			}
		}
	}
	if alongside != nil {
		if err := alongside(tx); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}

	for _, update := range updates {
		InvokeAfterSaveHooksAsync(tenantID, editorUserID, doctype, update.id, update.data)
	}
	return nil
}
