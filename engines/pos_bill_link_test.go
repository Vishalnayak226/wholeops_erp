package engines

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"wholeops_erp/db"
)

// 620.3: the QR's link opens one bill, for its days only, with nothing about
// the customer; a changed link, another client's, an ended one and a switched
// off QR are all the same refusal.
func TestBillQROpensTheDigitalCopy(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID := "default"
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		t.Fatalf("schema: %v", err)
	}
	ids := []string{"T620-STORE", "T620-CUST", "T620-ITEM", "T620-CART", "T620-OLD", "T620-OPEN"}
	clean := func() {
		for _, id := range ids {
			db.DB.Exec("DELETE FROM "+schema+".documents WHERE id = $1", id)
		}
	}
	clean()
	t.Cleanup(clean)
	for _, key := range []string{SettingBillQR, SettingBillQRDays, "crm.public_link_base"} {
		key, was := key, GetSettingString(tenantID, key)
		t.Cleanup(func() { _ = SetSetting(tenantID, key, was, "admin") })
	}
	set := func(key, v string) {
		t.Helper()
		if err := SetSetting(tenantID, key, v, "admin"); err != nil {
			t.Fatalf("set %s: %v", key, err)
		}
	}
	put := func(id, doctype, status string, data map[string]interface{}) {
		t.Helper()
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec("INSERT INTO "+schema+".documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, $4, 'system')", id, doctype, raw, status); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
	}
	put("T620-STORE", "Location", "Active", map[string]interface{}{"code": "T620-STORE", "name": "T620 Shop", "type": "Store"})
	put("T620-CUST", "Customer", "Active", map[string]interface{}{"name": "Private Person", "phone": "8000000620", "address": "9 Secret Lane"})
	put("T620-ITEM", "Item", "Active", map[string]interface{}{"code": "T620-ITEM", "name": "T620 Ring", "hsn_code": "7117", "gst_rate": 3})
	cart := map[string]interface{}{"location": "T620-STORE", "customer_id": "T620-CUST", "payment_mode": "Cash", "bill_number": "T620B1", "cashier": "cashier620",
		"remarks": "T620 private remark", "gst_breakdown": map[string]interface{}{"interstate": false},
		"allocation": []map[string]interface{}{{"sku": "T620-ITEM", "tenders": map[string]interface{}{"Cash": 103000}}},
		"items":      []map[string]interface{}{{"sku": "T620-ITEM", "qty": 2, "sale_price": 515, "net_total": 1030}}}
	put("T620-CART", "POSCart", "Paid", cart)
	put("T620-OLD", "POSCart", "Paid", cart)
	put("T620-OPEN", "POSCart", "Draft", cart)
	if _, err := db.DB.Exec("UPDATE " + schema + ".documents SET created_at = created_at - interval '200 days', updated_by = 'system' WHERE id = 'T620-OLD'"); err != nil {
		t.Fatal(err)
	}
	link := func(id string) string {
		t.Helper()
		d, err := BuildPrintDocument(tenantID, PrintTxnPOSTaxInvoice, id, "", false)
		if err != nil {
			t.Fatalf("build %s: %v", id, err)
		}
		AddBillLink(tenantID, &d)
		return strField(d.Fields, "bill_link")
	}

	set("crm.public_link_base", "https://erp.example.com")
	set(SettingBillQRDays, "90")
	set(SettingBillQR, "false")
	if l := link("T620-CART"); l != "" {
		t.Fatalf("the QR is off, yet a link printed: %s", l)
	}
	set(SettingBillQR, "true")
	l := link("T620-CART")
	tok, ok := strings.CutPrefix(l, "https://erp.example.com/p/bill.html?t=")
	if !ok || len(l) > 150 {
		t.Fatalf("link %q", l)
	}
	if l := link("T620-OLD"); l != "" {
		t.Errorf("a bill older than the days still prints a link: %s", l)
	}

	v, err := PublicBillView(tenantID, tok)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if v.Number != "T620B1" || v.Total != 1030 || len(v.Lines) != 1 || v.Lines[0] != (PublicBillLine{"T620 Ring", 2, 1030}) || v.Cancelled {
		t.Errorf("copy: %+v", v)
	}
	if len(v.Tax) != 1 || v.Tax[0].Tax != 30 || len(v.Tenders) != 1 || v.Tenders[0] != (PublicBillTender{"Cash", 1030}) {
		t.Errorf("tax %+v tenders %+v", v.Tax, v.Tenders)
	}
	raw, _ := json.Marshal(v)
	for _, secret := range []string{"Private Person", "8000000620", "0620\"", "Secret Lane", "T620-CUST", "cashier620", "private remark"} {
		if strings.Contains(string(raw), secret) {
			t.Errorf("the public copy shows %q: %s", secret, raw)
		}
	}

	refused := func(name, tenant, tk string) {
		t.Helper()
		if _, err := PublicBillView(tenant, tk); lcCode(err) != "POSOFF-0885" {
			t.Errorf("%s: want POSOFF-0885, got %v", name, err)
		}
	}
	end := time.Now().Add(time.Hour).Unix()
	p, open := strings.Split(tok, "."), billLinkToken(tenantID, "T620-OPEN", end)
	refused("empty", tenantID, "")
	refused("garbage", tenantID, "a.b.c")
	refused("cut", tenantID, tok[:len(tok)-2])
	refused("no signature", tenantID, p[0]+"."+p[1]+".")
	refused("another bill's id", tenantID, strings.Split(open, ".")[0]+"."+p[1]+"."+p[2])
	refused("a later end", tenantID, p[0]+".zzzzzz."+p[2])
	refused("ended", tenantID, billLinkToken(tenantID, "T620-CART", time.Now().Add(-time.Minute).Unix()))
	refused("another client's", tenantID, billLinkToken("other", "T620-CART", end))
	refused("a bill not paid", tenantID, open)
	refused("no such bill", tenantID, billLinkToken(tenantID, "T620-NONE", end))

	if _, err := db.DB.Exec("UPDATE " + schema + ".documents SET data = data || '{\"bill_cancelled\": true}', updated_by = 'system' WHERE id = 'T620-CART'"); err != nil {
		t.Fatal(err)
	}
	if v, err := PublicBillView(tenantID, tok); err != nil || !v.Cancelled {
		t.Errorf("a cancelled bill must say so: %+v %v", v, err)
	}
	set(SettingBillQR, "false")
	refused("the QR switched off", tenantID, tok)
}
