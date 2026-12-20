// engines: links a cancelled till bill to the bill that replaced it.

package engines

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"wholeops_erp/db"
)

// Ask 595 (595.5, "wrong % or tender etc."): a wrong discount changes a
// printed tax invoice's total, GST and points, so it is never edited in place.
// Fix items or discount on Sales History cancels the bill through the
// ordinary cancel (130.9; a Store Manager's waits for 346.9's approval), and
// Bill again puts the cancelled bill's items, customer, coupons, bill
// discount, remarks and salesman on an empty till as a new sale. The new sale
// names the bill it replaces; once it is paid, the two are linked here - the
// old bill says what replaced it, so it is billed again only once.

// BillAgainLine is one line of a cancelled bill, for Bill again.
type BillAgainLine struct {
	SKU   string  `json:"sku"`
	Name  string  `json:"name,omitempty"`
	Qty   float64 `json:"qty"`
	Price float64 `json:"price"`
}

// BillAgain is what Sales History and the till read to fix a bill.
type BillAgain struct {
	Cancelled      bool             `json:"cancelled,omitempty"`
	Replaces       string           `json:"replaces,omitempty"`
	ReplacesNo     string           `json:"replaces_no,omitempty"`
	ReplacedBy     string           `json:"replaced_by,omitempty"`
	ReplacedByNo   string           `json:"replaced_by_no,omitempty"`
	CustomerID     string           `json:"customer_id,omitempty"`
	CouponCodes    []string         `json:"coupon_codes,omitempty"`
	DiscountPct    float64          `json:"discount_pct,omitempty"`
	DiscountAmount float64          `json:"discount_amount,omitempty"`
	Lines          []BillAgainLine  `json:"lines,omitempty"`
	Cancel         *BillCancelState `json:"cancel,omitempty"`
}

func billAgainFor(tenantID, role, id string, data map[string]interface{}) BillAgain {
	out := BillAgain{Cancelled: truthy(data["bill_cancelled"]),
		Replaces: strField(data, "replaces_bill"), ReplacesNo: strField(data, "replaces_bill_no"),
		ReplacedBy: strField(data, "replaced_by"), ReplacedByNo: strField(data, "replaced_by_no"),
		CustomerID: strField(data, "customer_id"), DiscountPct: numFromInterface(data["manual_discount_pct"]),
		DiscountAmount: numFromInterface(data["manual_discount_amount"])}
	if codes, ok := data["coupon_codes"].([]interface{}); ok {
		for _, c := range codes {
			if s, ok := c.(string); ok && strings.TrimSpace(s) != "" {
				out.CouponCodes = append(out.CouponCodes, strings.TrimSpace(s))
			}
		}
	}
	if items, ok := data["items"].([]interface{}); ok {
		for _, it := range items {
			if m, ok := it.(map[string]interface{}); ok && strField(m, "sku") != "" {
				out.Lines = append(out.Lines, BillAgainLine{SKU: strField(m, "sku"), Name: strField(m, "name"),
					Qty: numFromInterface(m["qty"]), Price: numFromInterface(m["sale_price"])})
			}
		}
	}
	if !out.Cancelled {
		out.Cancel = BillCancelStateFor(tenantID, role, id)
	}
	return out
}

// LinkReplacementBill links the paid till bill newID to the cancelled bill it
// names as replacing (replaces_bill, stored from the sale's request): the old
// bill says what replaced it. A bill naming none is left alone; one that is
// not cancelled, was billed again already, or is at another store is not
// linked - the error says why, and the new sale stands as it is.
func LinkReplacementBill(tenantID, user, newID string) error {
	newID = strings.TrimSpace(newID)
	if newID == "" {
		return nil
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	tx, err := db.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := SetAuditActorTx(tx, user); err != nil {
		return err
	}
	read := func(id, lock string) (string, map[string]interface{}, error) {
		var status string
		var raw []byte
		if err := tx.QueryRow(fmt.Sprintf(`SELECT COALESCE(status, ''), data FROM %s.documents
			WHERE doctype = 'POSCart' AND id = $1 AND deleted_at IS NULL%s`, schema, lock), id).Scan(&status, &raw); err != nil {
			if err == sql.ErrNoRows {
				return "", nil, &ValidationError{Code: BillCorrectCode, SubFor: id, Message: fmt.Sprintf("no till bill %s was found", id)}
			}
			return "", nil, err
		}
		data := map[string]interface{}{}
		return status, data, json.Unmarshal(raw, &data)
	}
	newStatus, cur, err := read(newID, "")
	if err != nil {
		return err
	}
	oldID := strings.TrimSpace(strField(cur, "replaces_bill"))
	if oldID == "" || oldID == newID || strField(cur, "replaces_bill_no") != "" {
		return nil
	}
	_, old, err := read(oldID, " FOR UPDATE")
	if err != nil {
		return err
	}
	oldNo, newNo := firstNonEmpty(strField(old, "bill_number"), oldID), firstNonEmpty(strField(cur, "bill_number"), newID)
	switch {
	case !truthy(old["bill_cancelled"]):
		return &ValidationError{Code: BillCorrectCode, SubFor: oldID, Message: fmt.Sprintf("bill %s is not cancelled, so %s does not replace it", oldNo, newNo)}
	case strField(old, "replaced_by") != "":
		return &ValidationError{Code: BillCorrectCode, SubFor: oldID, Message: fmt.Sprintf("bill %s was billed again already as %s", oldNo, firstNonEmpty(strField(old, "replaced_by_no"), strField(old, "replaced_by")))}
	case newStatus != "Paid":
		return &ValidationError{Code: BillCorrectCode, SubFor: newID, Message: fmt.Sprintf("bill %s is not paid", newNo)}
	case !strings.EqualFold(strField(old, "location"), strField(cur, "location")):
		return &ValidationError{Code: BillCorrectCode, SubFor: newID, Message: fmt.Sprintf("bill %s is at another store than %s", newNo, oldNo)}
	}
	for _, u := range []struct {
		id    string
		patch map[string]interface{}
	}{{oldID, map[string]interface{}{"replaced_by": newID, "replaced_by_no": newNo}},
		{newID, map[string]interface{}{"replaces_bill": oldID, "replaces_bill_no": oldNo}}} {
		stamp, err := json.Marshal(u.patch)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(fmt.Sprintf(`UPDATE %s.documents SET data = data || $2::jsonb, updated_at = CURRENT_TIMESTAMP
			WHERE doctype = 'POSCart' AND id = $1`, schema), u.id, string(stamp)); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	LogAuditEvent(tenantID, user, "POS_BILL_REPLACED", "SUCCESS", fmt.Sprintf("Bill %s (%s) billed again as %s (%s)", oldNo, oldID, newNo, newID))
	return nil
}
