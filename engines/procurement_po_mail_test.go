package engines

import (
	"encoding/json"
	"strings"
	"testing"
	"wholeops_erp/db"
)

// TestApprovedPOMailsItself is item 619.2: with the setting on, approving a PO
// (the approval engine's decision hooks) queues one email.send to the vendor's
// email with the PO's number, lines, delivery date and total, and stamps the PO
// sent; with the setting off nothing is queued; a vendor with no email gets no
// mail and the PO is not stamped.
func TestApprovedPOMailsItself(t *testing.T) {
	db.InitDB(testConnStr())
	const tenantID = "default"
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		t.Fatalf("schema: %v", err)
	}
	const (
		sku     = "TEST619-ITEM"
		vendor  = "TEST619-VENDOR"
		mute    = "TEST619-VENDOR-NOMAIL"
		loc     = "TEST619-LOC"
		poID    = "TEST619-PO"
		poMute  = "TEST619-PO-NOMAIL"
		email   = "orders-619@example.test"
		deliver = "2027-01-15"
	)
	wasOn := GetSettingBool(tenantID, SettingPOMailOnApproval)
	ids := []string{sku, vendor, mute, loc, poID, poMute}
	cleanup := func() {
		for _, id := range ids {
			db.DB.Exec("DELETE FROM "+schema+".documents WHERE id = $1", id)
		}
		db.DB.Exec("DELETE FROM "+schema+".vendor_po_links WHERE po_id IN ($1, $2)", poID, poMute)
		db.DB.Exec("DELETE FROM " + schema + ".integration_event_outbox WHERE event_name = 'email.send' AND payload->>'subject' LIKE '%TEST619%'")
	}
	cleanup()
	defer func() {
		cleanup()
		SetSetting(tenantID, SettingPOMailOnApproval, map[bool]string{true: "true", false: "false"}[wasOn], "system")
	}()
	insert := func(id, doctype, status string, data map[string]interface{}) {
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec("INSERT INTO "+schema+".documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, $4, 'system')", id, doctype, raw, status); err != nil {
			t.Fatalf("insert %s: %v", id, err)
		}
	}
	insert(sku, "Item", "Active", map[string]interface{}{"code": sku, "name": "Test Kurta", "hsn_code": "6211", "gst_rate": 5.0, "tax_treatment": "Taxable"})
	insert(vendor, "Vendor", "Active", map[string]interface{}{"code": vendor, "name": "Mail Vendor", "state": "Karnataka", "contact_email": email})
	insert(mute, "Vendor", "Active", map[string]interface{}{"code": mute, "name": "No Mail Vendor", "state": "Karnataka"})
	insert(loc, "Location", "Active", map[string]interface{}{"code": loc, "name": "Test 619 Store", "type": "Store", "state": "Karnataka"})
	po := func(id, number, v string) {
		insert(id, "PurchaseOrder", "Approved", map[string]interface{}{"po_number": number, "code": number, "vendor": v, "vendor_id": v,
			"location": loc, "target_warehouse": loc, "gst_mode": GSTModeExclusive, "expected_delivery_date": deliver, "status": "Approved",
			"items": itemsJSON(map[string]interface{}{"sku": sku, "qty": 12, "rate": 350.0})})
	}
	po(poID, "PO-TEST619-1", vendor)
	po(poMute, "PO-TEST619-2", mute)

	queued := func(number string) []map[string]interface{} {
		t.Helper()
		rows, err := db.DB.Query("SELECT payload FROM "+schema+".integration_event_outbox WHERE event_name = 'email.send' AND payload->>'subject' LIKE $1", "%"+number+"%")
		if err != nil {
			t.Fatalf("outbox: %v", err)
		}
		defer rows.Close()
		var out []map[string]interface{}
		for rows.Next() {
			var raw []byte
			if rows.Scan(&raw) == nil {
				var m map[string]interface{}
				json.Unmarshal(raw, &m)
				out = append(out, m)
			}
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("outbox rows: %v", err)
		}
		return out
	}
	sent := func(id string) string {
		var at string
		db.DB.QueryRow("SELECT COALESCE(data->>'sent_to_vendor_at', '') FROM "+schema+".documents WHERE id = $1", id).Scan(&at)
		return at
	}

	t.Run("off, an approval sends nothing", func(t *testing.T) {
		if err := SetSetting(tenantID, SettingPOMailOnApproval, "false", "system"); err != nil {
			t.Fatalf("setting: %v", err)
		}
		runApprovalDecisionHooks(tenantID, "PurchaseOrder", poID, "Approved", "system")
		if got := queued("PO-TEST619-1"); len(got) != 0 {
			t.Fatalf("setting off: %d mails queued", len(got))
		}
	})

	t.Run("on, the approval mails the vendor its PO", func(t *testing.T) {
		if err := SetSetting(tenantID, SettingPOMailOnApproval, "true", "system"); err != nil {
			t.Fatalf("setting: %v", err)
		}
		runApprovalDecisionHooks(tenantID, "PurchaseOrder", poID, "Approved", "system")
		got := queued("PO-TEST619-1")
		if len(got) != 1 {
			t.Fatalf("want 1 mail, got %d", len(got))
		}
		body, _ := got[0]["body"].(string)
		if got[0]["to"] != email {
			t.Errorf("to = %v, want %s", got[0]["to"], email)
		}
		for _, want := range []string{"PO-TEST619-1", "Test Kurta", "12 ", "350.00", "Deliver by: " + deliver, "Total: "} {
			if !strings.Contains(body, want) {
				t.Errorf("the mail lacks %q:\n%s", want, body)
			}
		}
		if sent(poID) == "" {
			t.Error("the PO must be stamped sent, as Send to Vendor stamps it")
		}
	})

	t.Run("a rejection sends nothing", func(t *testing.T) {
		before := len(queued("PO-TEST619-1"))
		runApprovalDecisionHooks(tenantID, "PurchaseOrder", poID, "Rejected", "system")
		if len(queued("PO-TEST619-1")) != before {
			t.Error("a rejected PO must not be mailed")
		}
	})

	t.Run("a vendor with no email gets nothing and the PO is not stamped", func(t *testing.T) {
		if err := MailApprovedPO(tenantID, poMute, "system"); err != nil {
			t.Fatalf("no email is not an error: %v", err)
		}
		if got := queued("PO-TEST619-2"); len(got) != 0 {
			t.Errorf("%d mails queued for a vendor with no email", len(got))
		}
		if sent(poMute) != "" {
			t.Error("a PO that was not mailed must not be stamped sent")
		}
	})
}
