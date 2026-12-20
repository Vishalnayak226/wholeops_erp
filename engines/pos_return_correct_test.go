package engines

import (
	"encoding/json"
	"errors"
	"testing"

	"wholeops_erp/db"
)

// Ask 595 (595.4): Edit bill on a till return. A refund keyed as Card that
// went back in cash moves between the clearing accounts by the difference
// only, the till's expected cash follows (and comes back when it is moved
// back), the total paid back never changes, a repeat changes nothing, the
// remarks are put right with a reason, and a refund given as store credit, on
// a closed till, or by a cashier of another till is refused.
func TestPOSReturnCorrection(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID, schemaName := uniqueLifecycleTenant(t)
	defer dropLifecycleTenant(tenantID, schemaName)
	if _, err := ProvisionTenantSchema(tenantID, schemaName, "0.1.0-test"); err != nil {
		t.Fatalf("ProvisionTenantSchema: %v", err)
	}
	exec := func(q string, args ...interface{}) {
		t.Helper()
		if _, err := db.DB.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	insert := func(id, doctype, status string, data map[string]interface{}) {
		t.Helper()
		raw, _ := json.Marshal(data)
		exec("INSERT INTO "+schemaName+".documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, $4, 'u-c1')", id, doctype, raw, status)
	}
	const loc, session = "STORE-RC", "SESS-RC"
	insert(loc, "Location", "Active", map[string]interface{}{"code": loc, "name": "Store RC", "type": "Store", "sellable": "Yes"})
	insert(session, "POSSession", "Open", map[string]interface{}{"cashier": "cashier1", "location": loc, "opening_cash": 1000.0, "status": "Open"})
	// A processed return of 500 paid back by Card, as the refund posts it.
	refund := func(ret, rf string, data map[string]interface{}) {
		t.Helper()
		insert(ret, "ReturnRequest", "Completed", map[string]interface{}{"code": ret, "return_location": loc, "original_order_id": "CART-X"})
		base := map[string]interface{}{"code": rf, "return_request_id": ret, "amount": 500.0, "refund_method": RefundMethodOriginalPayment,
			"tenders": map[string]int64{"Card": 50000}, "status": "Processed"}
		for k, v := range data {
			base[k] = v
		}
		insert(rf, "RefundRequest", "Processed", base)
		if err := PostDoubleEntry(tenantID, "RefundRequest", rf, map[string]int64{"4100": 50000}, map[string]int64{"1101": 50000}, "", "RefundRequest:"+rf+":REFUND"); err != nil {
			t.Fatal(err)
		}
	}
	net := func(rf, acct string) int64 {
		var dr, cr int64
		_ = db.DB.QueryRow(`SELECT COALESCE(SUM(debit),0), COALESCE(SUM(credit),0) FROM `+schemaName+`.gl_postings WHERE document_type = 'RefundRequest' AND document_id = $1 AND account_code = $2`,
			rf, acct).Scan(&dr, &cr)
		return cr - dr
	}
	drawer := func() float64 {
		t.Helper()
		v, err := expectedCashForSession(tenantID, session, 1000)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	code := func(err error) string {
		var ve *ValidationError
		if errors.As(err, &ve) {
			return ve.Code
		}
		return ""
	}
	const ret, rf = "RET-RC-1", "RF-RC-1"
	refund(ret, rf, nil)

	st, err := POSReturnCorrectionStateFor(tenantID, RoleCashier, "cashier1", ret)
	if err != nil || !st.Can || len(st.Parts) != 1 || st.Parts[0].Mode != "Card" || st.MoneyBack != 500 || st.RefundID != rf {
		t.Fatalf("state: %v %+v", err, st)
	}
	if st, _ := POSReturnCorrectionStateFor(tenantID, RoleCashier, "cashier2", ret); st == nil || st.Can {
		t.Fatal("another till's cashier must not edit the return")
	}
	if st, _ := POSReturnCorrectionStateFor(tenantID, RoleStoreManager, "sm1", ret); st == nil || !st.Can {
		t.Fatal("a Store Manager may edit the return")
	}

	before := drawer()
	// The parts must add up to what was paid back.
	if _, err := CorrectPOSReturn(tenantID, RoleCashier, "cashier1", ret, POSReturnCorrection{Parts: []BillCorrectionPart{{Mode: "Cash", Amount: 400}}, Reason: "x"}); code(err) != BillCorrectCode {
		t.Fatalf("parts short of the refund must be refused, got %v", err)
	}
	if _, err := CorrectPOSReturn(tenantID, RoleCashier, "cashier1", ret, POSReturnCorrection{Parts: []BillCorrectionPart{{Mode: "Cash", Amount: 500}}}); code(err) != BillCorrectCode {
		t.Fatalf("a change without a reason must be refused, got %v", err)
	}
	out, err := CorrectPOSReturn(tenantID, RoleCashier, "cashier1", ret, POSReturnCorrection{Parts: []BillCorrectionPart{{Mode: "Cash", Amount: 500}}, Reason: "paid back in cash"})
	if err != nil || len(out.Changed) != 1 || out.Changed[0] != "payment" {
		t.Fatalf("correct to cash: %v %+v", err, out)
	}
	if net(rf, "1101") != 0 || net(rf, "1100") != 50000 {
		t.Fatalf("clearing after Card -> Cash: card %d, cash %d", net(rf, "1101"), net(rf, "1100"))
	}
	if got := drawer(); got != before-500 {
		t.Fatalf("the till's expected cash must drop by the 500 paid back: %.2f -> %.2f", before, got)
	}
	again, err := CorrectPOSReturn(tenantID, RoleCashier, "cashier1", ret, POSReturnCorrection{Parts: []BillCorrectionPart{{Mode: "Cash", Amount: 500}}, Reason: "again"})
	if err != nil || !again.Replayed || net(rf, "1100") != 50000 {
		t.Fatalf("a repeat must change nothing: %v %+v", err, again)
	}
	// Moved back to card and UPI: the drawer's cash comes back (net of the debit).
	if _, err := CorrectPOSReturn(tenantID, RoleStoreManager, "sm1", ret, POSReturnCorrection{Parts: []BillCorrectionPart{{Mode: "Card", Amount: 300}, {Mode: "UPI", Amount: 200}}, Reason: "it was card and UPI after all"}); err != nil {
		t.Fatalf("correct to card + UPI: %v", err)
	}
	if net(rf, "1100") != 0 || net(rf, "1101") != 30000 || net(rf, "1102") != 20000 {
		t.Fatalf("clearing after Cash -> Card + UPI: cash %d card %d upi %d", net(rf, "1100"), net(rf, "1101"), net(rf, "1102"))
	}
	if got := drawer(); got != before {
		t.Fatalf("the till's expected cash must come back: %.2f -> %.2f", before, got)
	}
	// Remarks only.
	out, err = CorrectPOSReturn(tenantID, RoleCashier, "cashier1", ret, POSReturnCorrection{Parts: []BillCorrectionPart{{Mode: "Card", Amount: 300}, {Mode: "UPI", Amount: 200}}, Remarks: billEditStr("size exchange next week"), Reason: "note"})
	if err != nil || len(out.Changed) != 1 || out.Changed[0] != "remarks" {
		t.Fatalf("remarks: %v %+v", err, out)
	}
	if st, _ := POSReturnCorrectionStateFor(tenantID, RoleCashier, "cashier1", ret); st == nil || st.Remarks != "size exchange next week" || st.Corrections != 3 {
		t.Fatalf("state after the corrections: %+v", st)
	}

	// Store credit stays as it is.
	refund("RET-RC-2", "RF-RC-2", map[string]interface{}{"refund_method": RefundMethodStoreCredit, "store_credit_id": "SC-1"})
	if st, _ := POSReturnCorrectionStateFor(tenantID, RoleStoreManager, "sm1", "RET-RC-2"); st == nil || st.Can {
		t.Fatal("a refund given as store credit must not be edited")
	}
	// A closed till's refunds are final.
	exec(`UPDATE `+schemaName+`.documents SET status = 'Closed' WHERE doctype = 'POSSession' AND id = $1`, session)
	if _, err := CorrectPOSReturn(tenantID, RoleStoreManager, "sm1", ret, POSReturnCorrection{Parts: []BillCorrectionPart{{Mode: "Cash", Amount: 500}}, Reason: "late"}); code(err) != BillCorrectCode {
		t.Fatalf("a closed till's refund must be refused, got %v", err)
	}
}
