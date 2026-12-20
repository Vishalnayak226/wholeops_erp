// engines: corrects a processed till return's refund tender and remarks.

package engines

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"wholeops_erp/db"
)

// Ask 595 (595.4, "edit required if did mistake. role wise both sale &
// return"): Edit bill on a till return. The cashier keyed the refund as Card
// where the customer was paid back in cash, or the other way round. While the
// till at the store the goods came back to is still open, the roles Settings >
// Point of Sale > Till bills: who may edit a return bill names (blank: that
// till's cashier, a Store Manager or an admin) split the money paid back again
// across Cash, Card and UPI, same total, with a reason. One journal moves the
// difference between the clearing accounts, and the till's expected cash reads
// the new split (sessionCashRefunds nets the cash account). A gift card's or
// points' share stays as it was; a refund given as store credit or exchange
// credit, or set against a credit invoice, is not changed here. The return's
// remarks are put right the same way. The whole correction is one transaction
// under the refund's row lock.

// POSReturnCorrection is the money paid back as it should have been, by kind
// (Cash, Card, UPI), and the return's remarks (nil leaves them). Reason says why.
type POSReturnCorrection struct {
	Parts   []BillCorrectionPart `json:"parts"`
	Remarks *string              `json:"remarks,omitempty"`
	Reason  string               `json:"reason"`
}

// ReturnCorrectionState is what Edit bill opens on for a return.
type ReturnCorrectionState struct {
	ID          string               `json:"id"`
	ReturnNo    string               `json:"return_no"`
	RefundID    string               `json:"refund_id,omitempty"`
	Store       string               `json:"store"`
	MoneyBack   float64              `json:"money_back"`
	Parts       []BillCorrectionPart `json:"parts"`
	Remarks     string               `json:"remarks"`
	Corrections int                  `json:"corrections"`
	Can         bool                 `json:"can"`
	Why         string               `json:"why,omitempty"`
}

// ReturnCorrectionResult says what a return correction changed.
type ReturnCorrectionResult struct {
	ID       string               `json:"id"`
	ReturnNo string               `json:"return_no"`
	Changed  []string             `json:"changed"`
	Parts    []BillCorrectionPart `json:"parts"`
	Remarks  string               `json:"remarks"`
	Replayed bool                 `json:"replayed,omitempty"`
}

// tillReturn is a till return with the refund that paid it back.
type tillReturn struct {
	data       map[string]interface{}
	refundID   string
	status     string
	refund     map[string]interface{}
	refundedAt time.Time
}

// loadReturnForCorrection reads a return and its newest refund, the refund
// locked for the correction when lock is set.
func loadReturnForCorrection(q billRowQuerier, schema, id string, lock bool) (*tillReturn, error) {
	var raw []byte
	err := q.QueryRow(fmt.Sprintf(`SELECT data FROM %s.documents WHERE doctype = 'ReturnRequest' AND id = $1 AND deleted_at IS NULL`, schema), id).Scan(&raw)
	if err == sql.ErrNoRows {
		return nil, &ValidationError{Code: BillCorrectCode, SubFor: id, Message: fmt.Sprintf("no return %s was found", id)}
	}
	if err != nil {
		return nil, err
	}
	rt := &tillReturn{data: map[string]interface{}{}, refund: map[string]interface{}{}}
	if err := json.Unmarshal(raw, &rt.data); err != nil {
		return nil, err
	}
	forUpdate := ""
	if lock {
		forUpdate = " FOR UPDATE"
	}
	var refundRaw []byte
	err = q.QueryRow(fmt.Sprintf(`SELECT id, COALESCE(status, ''), data, updated_at FROM %s.documents
		WHERE doctype = 'RefundRequest' AND deleted_at IS NULL AND data->>'return_request_id' = $1
		ORDER BY created_at DESC LIMIT 1%s`, schema, forUpdate), id).Scan(&rt.refundID, &rt.status, &refundRaw, &rt.refundedAt)
	if err == sql.ErrNoRows {
		return rt, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(refundRaw, &rt.refund); err != nil {
		return nil, err
	}
	return rt, nil
}

// refundMoneyByKind is the money a refund paid back by kind (Cash, Card, UPI),
// in paise. ok is false when part of it went somewhere this does not correct.
func refundMoneyByKind(refund map[string]interface{}) (map[string]int64, bool) {
	out := map[string]int64{}
	tenders := paiseMapFrom(refund["tenders"])
	if len(tenders) == 0 {
		method := strField(refund, "refund_method")
		if !isPOSMoneyMode(method) {
			return out, false
		}
		if p := RupeesToPaise(numFromInterface(refund["amount"])); p > 0 {
			out[method] = p
		}
		return out, true
	}
	for k, v := range tenders {
		switch {
		case v == 0 || k == TenderGiftCard || k == TenderLoyaltyPoints:
		case isPOSMoneyMode(k):
			out[k] += v
		default:
			return out, false
		}
	}
	return out, true
}

func refundParts(byKind map[string]int64) []BillCorrectionPart {
	parts := []BillCorrectionPart{}
	for _, k := range posMoneyModes {
		if p := byKind[k]; p > 0 {
			parts = append(parts, BillCorrectionPart{Mode: k, Amount: PaiseToRupees(p)})
		}
	}
	return parts
}

// returnCorrectionRefusal is why the return cannot be corrected by this user
// ("" when it can), the code to refuse it with, and the open till it counts on.
func returnCorrectionRefusal(q billRowQuerier, tenantID, schema, role, user, id string, rt *tillReturn) (string, string, string, error) {
	ret := firstNonEmpty(strField(rt.data, "code"), id)
	method := strField(rt.refund, "refund_method")
	switch {
	case rt.refundID == "" || rt.status != "Processed":
		return BillCorrectCode, fmt.Sprintf("return %s has no money paid back yet", ret), "", nil
	case method == RefundMethodStoreCredit || strField(rt.refund, "store_credit_id") != "":
		return BillCorrectCode, fmt.Sprintf("return %s was paid back as store credit, which stays as it is", ret), "", nil
	case method == RefundMethodExchangeCredit:
		return BillCorrectCode, fmt.Sprintf("return %s went to an exchange, which stays as it is", ret), "", nil
	case numFromInterface(rt.refund["applied_to_invoice"]) > 0:
		return BillCorrectCode, fmt.Sprintf("return %s was set against a credit invoice, which stays as it is", ret), "", nil
	}
	if _, ok := refundMoneyByKind(rt.refund); !ok {
		return BillCorrectCode, fmt.Sprintf("return %s was paid back in a way that is not corrected here", ret), "", nil
	}
	// The till open at the store the goods came back to - the one the refund
	// counted on when it paid cash (73.2.7), else any open till there that
	// opened before the refund. Read FOR SHARE inside the correction, as for a
	// sale (481.1a), so a close counting the cash waits or comes first.
	lock := ""
	if _, inTx := q.(*sql.Tx); inTx {
		lock = " FOR SHARE OF s"
	}
	store := firstNonEmpty(strField(rt.data, "collected_at"), strField(rt.data, "return_location"))
	var session, cashier string
	var opened time.Time
	err := q.QueryRow(fmt.Sprintf(`SELECT s.id, COALESCE(s.data->>'cashier', ''), s.created_at FROM %s.documents s
		WHERE s.doctype = 'POSSession' AND s.status = 'Open' AND s.data->>'location' = $1 AND ($2 = '' OR s.id = $2)
		ORDER BY s.created_at LIMIT 1%s`, schema, lock), store, strField(rt.refund, "pos_session")).Scan(&session, &cashier, &opened)
	if err != nil && err != sql.ErrNoRows {
		return "", "", "", err
	}
	if session == "" || (strField(rt.refund, "pos_session") == "" && rt.refundedAt.Before(opened)) {
		return BillCorrectCode, fmt.Sprintf("the till return %s was paid back on is closed, so its refund is final", ret), "", nil
	}
	if !posBillEditAllowed(tenantID, SettingPOSBillEditReturnRoles, role, user, cashier) {
		return "GLOBAL-0011", fmt.Sprintf("you may not edit return %s - Settings > Point of Sale > Till bills: who may edit a return bill", ret), "", nil
	}
	return "", "", session, nil
}

// POSReturnCorrectionStateFor is what Edit bill shows for a till return: the
// money paid back by kind, its remarks, and whether this user may correct it.
func POSReturnCorrectionStateFor(tenantID, role, user, id string) (*ReturnCorrectionState, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	id = strings.TrimSpace(id)
	rt, err := loadReturnForCorrection(db.DB, schema, id, false)
	if err != nil {
		return nil, err
	}
	byKind, _ := refundMoneyByKind(rt.refund)
	var back int64
	for _, p := range byKind {
		back += p
	}
	corrections, _ := rt.refund["corrections"].([]interface{})
	st := &ReturnCorrectionState{ID: id, ReturnNo: firstNonEmpty(strField(rt.data, "code"), id), RefundID: rt.refundID,
		Store:     firstNonEmpty(strField(rt.data, "collected_at"), strField(rt.data, "return_location")),
		MoneyBack: PaiseToRupees(back), Parts: refundParts(byKind), Remarks: strField(rt.data, "remarks"), Corrections: len(corrections)}
	_, why, _, err := returnCorrectionRefusal(db.DB, tenantID, schema, role, user, id, rt)
	if err != nil {
		return nil, err
	}
	st.Can, st.Why = why == "", why
	return st, nil
}

// CorrectPOSReturn puts right how a till return's money was paid back, and its
// remarks, while the till is still open. A repeat changes nothing.
func CorrectPOSReturn(tenantID, role, user, id string, req POSReturnCorrection) (*ReturnCorrectionResult, error) {
	id = strings.TrimSpace(id)
	reason := strings.TrimSpace(req.Reason)
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	tx, err := db.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := SetAuditActorTx(tx, user); err != nil {
		return nil, err
	}
	if err := db.SetSearchPath(tx, schema); err != nil {
		return nil, err
	}
	rt, err := loadReturnForCorrection(tx, schema, id, true)
	if err != nil {
		return nil, err
	}
	code, why, session, err := returnCorrectionRefusal(tx, tenantID, schema, role, user, id, rt)
	if err != nil {
		return nil, err
	}
	if why != "" {
		return nil, &ValidationError{Code: code, SubFor: id, Message: why}
	}
	ret := firstNonEmpty(strField(rt.data, "code"), id)
	oldByKind, _ := refundMoneyByKind(rt.refund)
	var back int64
	for _, p := range oldByKind {
		back += p
	}
	newByKind := map[string]int64{}
	var sum int64
	for _, p := range req.Parts {
		mode := strings.TrimSpace(p.Mode)
		paise := RupeesToPaise(p.Amount)
		if paise == 0 {
			continue
		}
		if !isPOSMoneyMode(mode) || paise < 0 {
			return nil, &ValidationError{Code: "POSOFF-0605", Message: fmt.Sprintf("%q is not a way the till pays back (Cash, Card or UPI)", mode)}
		}
		newByKind[mode] += paise
		sum += paise
	}
	if sum != back {
		return nil, &ValidationError{Code: BillCorrectCode, SubFor: "parts", Message: fmt.Sprintf("return %s paid back %.2f - the parts add up to %.2f", ret, PaiseToRupees(back), PaiseToRupees(sum))}
	}
	oldParts, newParts := refundParts(oldByKind), refundParts(newByKind)
	moneyMoved := !sameBillParts(oldParts, newParts)
	oldRemarks := strField(rt.data, "remarks")
	newRemarks := oldRemarks
	if req.Remarks != nil {
		newRemarks = strings.TrimSpace(*req.Remarks)
	}
	remarksChanged := newRemarks != oldRemarks
	if !moneyMoved && !remarksChanged {
		return &ReturnCorrectionResult{ID: id, ReturnNo: ret, Changed: []string{}, Parts: oldParts, Remarks: oldRemarks, Replayed: true}, nil
	}
	if reason == "" {
		return nil, &ValidationError{Code: BillCorrectCode, SubFor: "reason", Message: fmt.Sprintf("say why return %s is being corrected", ret)}
	}

	corrections, _ := rt.refund["corrections"].([]interface{})
	seq := len(corrections) + 1
	changed := []string{}
	entry := map[string]interface{}{"at": time.Now().Format(time.RFC3339), "by": user, "reason": reason}
	refundPatch := map[string]interface{}{}
	if moneyMoved {
		// Paid back is a credit on the clearing account: more by a kind is a
		// further credit there, less is a debit back.
		debits, credits := map[string]int64{}, map[string]int64{}
		for _, k := range posMoneyModes {
			acct := paymentModeClearingAccount(k)
			if d := newByKind[k] - oldByKind[k]; d > 0 {
				credits[acct] += d
			} else if d < 0 {
				debits[acct] += -d
			}
		}
		if err := PostDoubleEntryTx(tx, tenantID, schema, "RefundRequest", rt.refundID, debits, credits, "",
			fmt.Sprintf("RefundRequest:%s:CORRECT:%d", rt.refundID, seq)); err != nil {
			return nil, fmt.Errorf("refund correction posting failed: %v", err)
		}
		tenders := map[string]int64{}
		for k, v := range paiseMapFrom(rt.refund["tenders"]) {
			if !isPOSMoneyMode(k) {
				tenders[k] = v
			}
		}
		for k, v := range newByKind {
			tenders[k] = v
		}
		refundPatch["tenders"] = tenders
		// Cash now paid back counts on the till open at the store (73.2.7).
		if newByKind["Cash"] > 0 && strField(rt.refund, "pos_session") == "" {
			refundPatch["pos_session"] = session
		}
		entry["payment_from"], entry["payment_to"] = oldParts, newParts
		changed = append(changed, "payment")
	}
	if remarksChanged {
		entry["remarks_from"], entry["remarks_to"] = oldRemarks, newRemarks
		changed = append(changed, "remarks")
		stamp, err := json.Marshal(map[string]interface{}{"remarks": newRemarks})
		if err != nil {
			return nil, err
		}
		if _, err := tx.Exec(fmt.Sprintf(`UPDATE %s.documents SET data = data || $2::jsonb, updated_at = CURRENT_TIMESTAMP
			WHERE doctype = 'ReturnRequest' AND id = $1`, schema), id, string(stamp)); err != nil {
			return nil, err
		}
	}
	entry["changed"] = changed
	refundPatch["corrections"] = append(corrections, entry)
	stamp, err := json.Marshal(refundPatch)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(fmt.Sprintf(`UPDATE %s.documents SET data = data || $2::jsonb, updated_at = CURRENT_TIMESTAMP
		WHERE doctype = 'RefundRequest' AND id = $1`, schema), rt.refundID, string(stamp)); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	what := []string{}
	if moneyMoved {
		what = append(what, fmt.Sprintf("paid back %s -> %s", describeBillParts(oldParts), describeBillParts(newParts)))
	}
	if remarksChanged {
		what = append(what, fmt.Sprintf("remarks %q -> %q", oldRemarks, newRemarks))
	}
	LogAuditEvent(tenantID, user, "POS_RETURN_CORRECTED", "SUCCESS", fmt.Sprintf("Return %s (%s) corrected: %s. Reason: %s", ret, id, strings.Join(what, "; "), reason))
	return &ReturnCorrectionResult{ID: id, ReturnNo: ret, Changed: changed, Parts: newParts, Remarks: newRemarks}, nil
}
