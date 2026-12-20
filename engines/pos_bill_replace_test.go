package engines

import (
	"encoding/json"
	"errors"
	"testing"

	"wholeops_erp/db"
)

// Ask 595 (595.3, 595.5): who may edit a sale bill follows Settings > Point of
// Sale (blank keeps 476.2's rule; a Cashier listed edits only their own till's
// bills; an admin always may), Edit bill puts the remarks right with a reason
// and a repeat changes nothing, and Bill again links a cancelled bill to the
// paid bill that replaced it exactly once, never a bill that is not cancelled.
func TestPOSBillEditRolesRemarksAndReplace(t *testing.T) {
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
	const loc, session = "STORE-BE", "SESS-BE"
	insert(loc, "Location", "Active", map[string]interface{}{"code": loc, "name": "Store BE", "type": "Store", "sellable": "Yes"})
	insert("SHIRT", "Item", "Active", map[string]interface{}{"code": "SHIRT", "name": "SHIRT", "sale_price": 1000.0, "hsn_code": "6109", "tax_treatment": "Taxable", "gst_rate": 5.0})
	insert(session, "POSSession", "Open", map[string]interface{}{"cashier": "cashier1", "location": loc, "opening_cash": 0.0, "status": "Open"})
	if _, err := PostInventoryLedger(tenantID, loc, []interface{}{map[string]interface{}{"sku": "SHIRT", "qty": 10.0}}, false); err != nil {
		t.Fatal(err)
	}
	sell := func(cart string, extra map[string]interface{}) {
		t.Helper()
		q, err := ResolvePOSQuote(tenantID, QuoteRequest{Location: loc, Lines: []QuoteLineRequest{{Sku: "SHIRT", Qty: 1}}})
		if err != nil {
			t.Fatalf("quote %s: %v", cart, err)
		}
		data := map[string]interface{}{"location": loc, "payment_mode": "Cash", "pos_session": session, "cashier": "cashier1",
			"items": POSCartItemsFromQuote(q), "gst_breakdown": q.GSTBreakdown, "remarks": "gift wrap", "manual_discount_pct": 5.0}
		for k, v := range extra {
			data[k] = v
		}
		insert(cart, "POSCart", "Processing", data)
		if _, _, err := FinalizePOSCheckout(tenantID, cart, ""); err != nil {
			t.Fatalf("finalize %s: %v", cart, err)
		}
	}
	bill := func(cart string) map[string]interface{} {
		t.Helper()
		data, _, err := fetchDocData(tenantID, "POSCart", cart)
		if err != nil || data == nil {
			t.Fatalf("bill %s: %v", cart, err)
		}
		return data
	}
	code := func(err error) string {
		var ve *ValidationError
		if errors.As(err, &ve) {
			return ve.Code
		}
		return ""
	}
	can := func(role, user, cart string) bool {
		t.Helper()
		st, err := POSBillCorrectionStateFor(tenantID, role, user, cart)
		if err != nil {
			t.Fatalf("state %s/%s: %v", role, user, err)
		}
		return st.Can
	}

	const a = "CART-BE-A"
	sell(a, nil)

	// Roles: blank is 476.2's rule.
	for _, c := range []struct {
		role, user string
		want       bool
	}{{RoleCashier, "cashier1", true}, {RoleCashier, "cashier2", false}, {RoleStoreManager, "sm1", true}, {"Accountant", "acc1", false}, {RoleSuperAdmin, "root", true}} {
		if got := can(c.role, c.user, a); got != c.want {
			t.Fatalf("blank setting: %s %s may edit = %v, want %v", c.role, c.user, got, c.want)
		}
	}
	// Store Manager only: the till's own cashier may not.
	if err := SetSetting(tenantID, SettingPOSBillEditSaleRoles, "Store Manager", "test"); err != nil {
		t.Fatal(err)
	}
	if can(RoleCashier, "cashier1", a) || !can(RoleStoreManager, "sm1", a) || !can(RoleSuperAdmin, "root", a) {
		t.Fatal("Store Manager only: the cashier must be refused, the manager and an admin allowed")
	}
	// A Cashier listed edits only their own till's bills; another role listed edits any.
	if err := SetSetting(tenantID, SettingPOSBillEditSaleRoles, "Cashier, Accountant", "test"); err != nil {
		t.Fatal(err)
	}
	if !can(RoleCashier, "cashier1", a) || can(RoleCashier, "cashier2", a) || !can("Accountant", "acc1", a) || can(RoleStoreManager, "sm1", a) {
		t.Fatal("Cashier, Accountant: own cashier and Accountant allowed, another cashier and the Store Manager refused")
	}
	_, err := CorrectPOSBill(tenantID, RoleCashier, "cashier2", a, POSBillCorrection{PaymentMode: "Cash", Remarks: billEditStr("x"), Reason: "x"})
	if code(err) != "GLOBAL-0011" {
		t.Fatalf("another till's cashier must be refused with GLOBAL-0011, got %v", err)
	}
	if err := SetSetting(tenantID, SettingPOSBillEditSaleRoles, "", "test"); err != nil {
		t.Fatal(err)
	}

	// Remarks: a reason is needed, the change is recorded, a repeat changes nothing.
	if _, err := CorrectPOSBill(tenantID, RoleCashier, "cashier1", a, POSBillCorrection{PaymentMode: "Cash", Remarks: billEditStr("gift wrap, blue paper")}); code(err) != BillCorrectCode {
		t.Fatalf("a remarks change without a reason must be refused, got %v", err)
	}
	out, err := CorrectPOSBill(tenantID, RoleCashier, "cashier1", a, POSBillCorrection{PaymentMode: "Cash", Remarks: billEditStr("gift wrap, blue paper"), Reason: "typed wrong"})
	if err != nil || len(out.Changed) != 1 || out.Changed[0] != "remarks" || out.Remarks != "gift wrap, blue paper" {
		t.Fatalf("remarks correction: %v %+v", err, out)
	}
	if got := strField(bill(a), "remarks"); got != "gift wrap, blue paper" {
		t.Fatalf("bill remarks = %q", got)
	}
	again, err := CorrectPOSBill(tenantID, RoleCashier, "cashier1", a, POSBillCorrection{PaymentMode: "Cash", Remarks: billEditStr("gift wrap, blue paper"), Reason: "again"})
	if err != nil || !again.Replayed || len(billCorrections(bill(a))) != 1 {
		t.Fatalf("a repeat must change nothing: %v %+v, corrections %d", err, again, len(billCorrections(bill(a))))
	}
	// nil remarks leave them as they are.
	if out, err := CorrectPOSBill(tenantID, RoleCashier, "cashier1", a, POSBillCorrection{PaymentMode: "Cash"}); err != nil || !out.Replayed {
		t.Fatalf("no remarks sent must change nothing: %v %+v", err, out)
	}

	// Bill again: a bill not cancelled is never replaced.
	const b, c, d = "CART-BE-B", "CART-BE-C", "CART-BE-D"
	sell(b, map[string]interface{}{"replaces_bill": a})
	if err := LinkReplacementBill(tenantID, "cashier1", b); code(err) != BillCorrectCode {
		t.Fatalf("a bill that is not cancelled must not be replaced, got %v", err)
	}
	if strField(bill(a), "replaced_by") != "" {
		t.Fatal("the refused link must leave the old bill as it was")
	}
	// Cancelled: linked both ways, once.
	exec(`UPDATE `+schemaName+`.documents SET data = data || '{"bill_cancelled": true}'::jsonb WHERE doctype = 'POSCart' AND id = $1`, a)
	st, err := POSBillCorrectionStateFor(tenantID, RoleStoreManager, "sm1", a)
	if err != nil || !st.Cancelled || st.Can || len(st.Lines) != 1 || st.Lines[0].SKU != "SHIRT" || st.Remarks != "gift wrap, blue paper" || st.DiscountPct != 5 {
		t.Fatalf("cancelled bill state for Bill again: %v %+v", err, st)
	}
	if err := LinkReplacementBill(tenantID, "cashier1", b); err != nil {
		t.Fatalf("link: %v", err)
	}
	if strField(bill(a), "replaced_by") != b || strField(bill(b), "replaces_bill") != a || strField(bill(b), "replaces_bill_no") == "" {
		t.Fatalf("link both ways: old %v / new %v", bill(a)["replaced_by"], bill(b)["replaces_bill_no"])
	}
	if err := LinkReplacementBill(tenantID, "cashier1", b); err != nil {
		t.Fatalf("a repeat of the link must change nothing: %v", err)
	}
	sell(c, map[string]interface{}{"replaces_bill": a})
	if err := LinkReplacementBill(tenantID, "cashier1", c); code(err) != BillCorrectCode {
		t.Fatalf("a bill billed again already must not be replaced twice, got %v", err)
	}
	if strField(bill(a), "replaced_by") != b {
		t.Fatal("the second replacement must not move the link")
	}
	// A sale that names no bill is left alone.
	sell(d, nil)
	if err := LinkReplacementBill(tenantID, "cashier1", d); err != nil {
		t.Fatalf("a sale naming no bill: %v", err)
	}
}

func billEditStr(s string) *string { return &s }
