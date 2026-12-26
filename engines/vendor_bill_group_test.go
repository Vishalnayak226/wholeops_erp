package engines

import (
	"errors"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"wholeops_erp/db"
)

// Item 646.10: one supplier invoice over several POs and receipts. Each part is
// matched to its own PO and receipt, no receipt is billed twice, and one vendor's
// bill number stands once.

const vbVendor, vbStore = "VEND-64610", "WH-64610"

// vbSeed is a vendor with a trading receipt of 10 TEE at 100 and a Company use
// receipt of 5 BAG at 200, both at 5% GST: 1,050 each. The first is Approved,
// as the app saves a plain receipt; the second Received, as older records are.
func vbSeed(t *testing.T) (string, string) {
	t.Helper()
	tenantID, schema, insert := stage135Tenant(t)
	insert(vbStore, "Location", "Active", map[string]interface{}{"code": vbStore, "name": "Store 646.10", "type": "Warehouse"})
	insert(vbVendor, "Vendor", "Active", map[string]interface{}{"code": vbVendor, "name": "Vendor 646.10"})
	for _, x := range []struct {
		sku, kind, po, grn, status string
		qty, rate                  float64
	}{{"TEE", "", "PO-VB-1", "GRN-VB-1", "Approved", 10, 100}, {"BAG", poKindCompanyUse, "PO-VB-2", "GRN-VB-2", "Received", 5, 200}} {
		insert(x.sku, "Item", "Active", map[string]interface{}{"code": x.sku, "name": x.sku + " name", "gst_rate": 5.0})
		insert(x.po, "PurchaseOrder", "Approved", map[string]interface{}{"code": x.po, "vendor": vbVendor, "po_kind": x.kind, "gst_mode": GSTModeExclusive,
			"total_amount": 1000, "grand_total": 1050, "items": s13521aLines(map[string]interface{}{"sku": x.sku, "qty": x.qty, "rate": x.rate})})
		insert(x.grn, "GRN", x.status, map[string]interface{}{"code": x.grn, "vendor": vbVendor, "po_id": x.po, "po_kind": x.kind, "location": vbStore,
			"received_items": s13521aLines(map[string]interface{}{"sku": x.sku, "qty": x.qty, "invoice_rate": x.rate, "gst_rate": 5.0})})
	}
	return tenantID, schema
}

func vbBill(number string, total float64, receipts ...VendorBillReceiptInput) VendorBillGroupInput {
	return VendorBillGroupInput{Vendor: vbVendor, Number: number, Date: "2026-12-01", Total: total, Receipts: receipts}
}

func vbRec(grn, sku string, qty, rate float64) VendorBillReceiptInput {
	return VendorBillReceiptInput{GRNID: grn, Lines: []VendorBillLineInput{{SKU: sku, Qty: qty, Rate: rate}}}
}

func vbRefused(t *testing.T, what, code string, err error) {
	t.Helper()
	var ve *ValidationError
	if !errors.As(err, &ve) || ve.Code != code {
		t.Fatalf("%s: got %v, want %s", what, err, code)
	}
}

func vbCount(t *testing.T, schema, where string) (n int) {
	t.Helper()
	if err := db.DB.QueryRow("SELECT count(*) FROM " + schema + ".documents WHERE doctype = 'VendorInvoice' AND " + where).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return
}

func TestVendorBillGroupMatchesEachReceiptToItsOwnPO(t *testing.T) {
	tenantID, schema := vbSeed(t)
	all := SessionScope{Role: RoleSuperAdmin}
	open, err := ListOpenReceiptsForVendor(tenantID, vbVendor, all)
	if err != nil || len(open) != 2 {
		t.Fatalf("open receipts: %+v %v", open, err)
	}
	for _, r := range open {
		if len(r.Lines) != 1 || r.Note != "" || r.TaxRatio < 1.0499 || r.TaxRatio > 1.0501 {
			t.Fatalf("open receipt is wrong: %+v", r)
		}
	}
	if open[1].Type != poKindCompanyUse || open[0].Type == poKindCompanyUse {
		t.Fatalf("types: %q and %q", open[0].Type, open[1].Type)
	}
	if other, err := ListOpenReceiptsForVendor(tenantID, vbVendor, SessionScope{Role: "Store Manager", LocationCode: "ELSEWHERE"}); err != nil || len(other) != 0 {
		t.Fatalf("another store sees %+v %v", other, err)
	}
	_, err = CreateVendorBillGroup(tenantID, "system", SessionScope{Role: "Store Manager", LocationCode: "ELSEWHERE"}, vbBill("B-1", 1050, vbRec("GRN-VB-1", "TEE", 10, 100)))
	vbRefused(t, "another store's receipt", "GLOBAL-0011", err)

	both := []VendorBillReceiptInput{vbRec("GRN-VB-2", "BAG", 5, 200), vbRec("GRN-VB-1", "TEE", 10, 100)}
	_, err = CreateVendorBillGroup(tenantID, "system", all, vbBill("B-1", 2500, both...))
	vbRefused(t, "a total the lines do not make", "VENDOR-0315", err)
	_, err = CreateVendorBillGroup(tenantID, "system", all, vbBill("B-1", 2100, both[0], both[0]))
	vbRefused(t, "the same receipt twice", "VENDOR-0313", err)
	_, err = CreateVendorBillGroup(tenantID, "system", all, vbBill("B-1", 2100, both[0], vbRec("GRN-VB-1", "BAG", 5, 200)))
	vbRefused(t, "an item the receipt never had", "VENDOR-0314", err)
	if n := vbCount(t, schema, "true"); n != 0 {
		t.Fatalf("%d parts left behind by refused bills", n)
	}

	g, err := CreateVendorBillGroup(tenantID, "system", all, vbBill(" B-1 ", 2100, both...))
	if err != nil {
		t.Fatal(err)
	}
	if !g.Matched || len(g.Parts) != 2 || g.Total != 2100 || g.Number != "B-1" {
		t.Fatalf("bill: %+v", g)
	}
	for _, p := range g.Parts {
		if p.Status != "Matched" || p.Amount != 1050 || strings.TrimPrefix(p.POID, "PO") != strings.TrimPrefix(p.GRNID, "GRN") {
			t.Fatalf("part: %+v", p)
		}
	}
	if n := vbCount(t, schema, "data->>'po_kind' = 'Company use' AND data->>'po_id' = 'PO-VB-2'"); n != 1 {
		t.Fatalf("the Company use part does not carry its PO's type (%d)", n)
	}
	if open, err = ListOpenReceiptsForVendor(tenantID, vbVendor, all); err != nil || len(open) != 0 {
		t.Fatalf("billed receipts are still open: %+v %v", open, err)
	}
	_, err = CreateVendorBillGroup(tenantID, "system", all, vbBill("b-1", 1050, both[1]))
	vbRefused(t, "the number again", "VENDOR-0316", err)
	_, err = CreateVendorBillGroup(tenantID, "system", all, vbBill("B-2", 1050, both[1]))
	vbRefused(t, "a billed receipt", "VENDOR-0314", err)

	paid, amount, err := PayVendorBillGroup(tenantID, "system", g.Group)
	if err != nil || amount != 2100 {
		t.Fatalf("pay: %v %v", amount, err)
	}
	for _, p := range paid.Parts {
		if p.Status != "Paid" {
			t.Fatalf("part not paid: %+v", p)
		}
	}
	if _, amount, err = PayVendorBillGroup(tenantID, "system", g.Group); err != nil || amount != 0 {
		t.Fatalf("a second payment: %v %v", amount, err)
	}
	var dr, cr int64
	if err := db.DB.QueryRow("SELECT COALESCE(SUM(debit),0), COALESCE(SUM(credit),0) FROM "+schema+".gl_postings").Scan(&dr, &cr); err != nil || dr != cr || dr == 0 {
		t.Fatalf("ledger: %d / %d %v", dr, cr, err)
	}
}

func TestVendorBillGroupHoldsExcessAndNamesTheOwner(t *testing.T) {
	tenantID, schema := vbSeed(t)
	all := SessionScope{Role: RoleSuperAdmin}
	// 12 billed where 10 came: that part waits, the other stands.
	g, err := CreateVendorBillGroup(tenantID, "system", all, vbBill("X-1", 2310, vbRec("GRN-VB-1", "TEE", 12, 100), vbRec("GRN-VB-2", "BAG", 5, 200)))
	if err != nil {
		t.Fatal(err)
	}
	if g.Matched {
		t.Fatalf("excess was matched: %+v", g)
	}
	for _, p := range g.Parts {
		if p.GRNID == "GRN-VB-1" && (p.Status != "MismatchHold" || p.Owner == "" || len(p.Reasons) == 0) {
			t.Fatalf("held part: %+v", p)
		}
		if p.GRNID == "GRN-VB-2" && p.Status != "Matched" {
			t.Fatalf("the good part: %+v", p)
		}
	}
	_, _, err = PayVendorBillGroup(tenantID, "system", g.Group)
	vbRefused(t, "paying a held bill", "VENDOR-0317", err)
	if n := vbCount(t, schema, "status = 'Paid'"); n != 0 {
		t.Fatal("part of a held bill was paid")
	}
	// A held bill still claims its receipt.
	_, err = CreateVendorBillGroup(tenantID, "system", all, vbBill("X-2", 1050, vbRec("GRN-VB-1", "TEE", 10, 100)))
	vbRefused(t, "a receipt on a held bill", "VENDOR-0314", err)
}

func TestVendorBillGroupPartBillingAndRace(t *testing.T) {
	tenantID, schema := vbSeed(t)
	all := SessionScope{Role: RoleSuperAdmin}
	if _, err := CreateVendorBillGroup(tenantID, "system", all, vbBill("P-1", 420, vbRec("GRN-VB-1", "TEE", 4, 100))); err != nil {
		t.Fatal(err)
	}
	open, err := ListOpenReceiptsForVendor(tenantID, vbVendor, all)
	if err != nil || len(open) != 2 || open[0].Lines[0].OpenQty != 6 {
		t.Fatalf("6 should be left: %+v %v", open, err)
	}
	// Six users: half type one bill, half bill the same receipt under other numbers.
	var won int32
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		number := "R-1"
		if i%2 == 1 {
			number = "R-" + string(rune('A'+i))
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := CreateVendorBillGroup(tenantID, "system", all, vbBill(number, 630, vbRec("GRN-VB-1", "TEE", 6, 100))); err == nil {
				atomic.AddInt32(&won, 1)
			}
		}()
	}
	wg.Wait()
	if n := vbCount(t, schema, "status <> 'Cancelled' AND data->>'grn_id' = 'GRN-VB-1'"); won != 1 || n != 2 {
		t.Fatalf("%d winners, %d bills on the receipt; want 1 and 2", won, n)
	}
}

// A plain bill still cannot repeat a number, and a step receipt whose bill
// covers more than itself joins the others.
func TestVendorBillGroupKeepsPlainBillsHonest(t *testing.T) {
	tenantID, schema, insert := stage135Tenant(t)
	bill := func(id, group, grn string) error {
		_, err := db.DB.Exec("INSERT INTO "+schema+".documents (id, doctype, data, status, created_by) VALUES ($1, 'VendorInvoice', jsonb_strip_nulls(jsonb_build_object('vendor_id', 'V9', 'invoice_number', 'N-1', 'financial_year', '2026-27', 'bill_group', NULLIF($2::text, ''), 'grn_id', $3::text)), 'Draft', 'system')", id, group, grn)
		return err
	}
	if err := bill("VB-A", "", "G1"); err != nil {
		t.Fatal(err)
	}
	if err := bill("VB-B", "", "G2"); err == nil {
		t.Fatal("two plain bills hold one number")
	}
	key := vendorBillGroupKey("V9", "N-1")
	if err := bill("VB-C", key, "G2"); err != nil {
		t.Fatalf("a group part: %v", err)
	}
	if err := bill("VB-D", key, "G2"); err == nil {
		t.Fatal("one receipt sits twice on one bill")
	}

	v := s13521aStepGRN(t, tenantID, insert, "GRN-VB-S", "S-1", 2100)
	if _, err := db.DB.Exec("UPDATE " + schema + ".documents SET data = data || '{\"bill_shared\":\"Yes\"}', updated_by = 'system' WHERE id = 'GRN-VB-S'"); err != nil {
		t.Fatal(err)
	}
	for _, c := range v.Children {
		if _, err := PostGRNChildStep(tenantID, "system", "", "GRN-VB-S", c.Key, GRNPostInput{}); err != nil {
			t.Fatal(err)
		}
	}
	if n := vbCount(t, schema, "data->>'grn_id' = 'GRN-VB-S' AND data->>'bill_group' = '"+vendorBillGroupKey("VEND-13521A", "S-1")+"'"); n != 1 {
		t.Fatalf("%d step bills in the group, want 1", n)
	}
}

// The "not billed" report counts the receipts the app saves (Approved), and
// leaves out drafts, billed receipts and memo goods.
func TestReceiptsNotBilledListsApprovedReceipts(t *testing.T) {
	tenantID, schema := vbSeed(t)
	if err := SetSetting(tenantID, SettingGRNUnbilledDays, "3", "system"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB.Exec("UPDATE " + schema + ".documents SET created_at = NOW() - interval '10 days', updated_by = 'system' WHERE doctype = 'GRN'"); err != nil {
		t.Fatal(err)
	}
	listed := func(what string, want ...string) {
		t.Helper()
		rows, err := grnNotBilledReport(tenantID, nil)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, r := range rows {
			got = append(got, r["grn"].(string))
		}
		sort.Strings(got)
		if strings.Join(got, ",") != strings.Join(want, ",") {
			t.Fatalf("%s: %v, want %v", what, got, want)
		}
	}
	listed("both open", "GRN-VB-1", "GRN-VB-2")
	if _, err := db.DB.Exec("UPDATE " + schema + ".documents SET status = 'Draft', updated_by = 'system' WHERE id = 'GRN-VB-2'"); err != nil {
		t.Fatal(err)
	}
	listed("a draft", "GRN-VB-1")
	if _, err := db.DB.Exec("UPDATE " + schema + ".documents SET data = data || '{\"memo_stock\":\"Yes\"}', updated_by = 'system' WHERE id = 'GRN-VB-1'"); err != nil {
		t.Fatal(err)
	}
	if err := SetModuleEntitlement(tenantID, ModuleMemoStock, true, "system"); err != nil {
		t.Fatal(err)
	}
	listed("memo goods")
}

// The list used in SQL and the one used in Go are the same statuses.
func TestPostedReceiptStatusesAgree(t *testing.T) {
	if got := "'" + strings.Join(grnPostedStatuses, "', '") + "'"; got != grnPostedStatusSQL {
		t.Fatalf("SQL list %s, Go list %s", grnPostedStatusSQL, got)
	}
}
