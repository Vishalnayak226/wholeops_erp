package engines

import (
	"encoding/json"
	"strings"
	"testing"
	"wholeops_erp/db"
)

// TestCompanyUseSeries is item 646.3: a Company use purchase is numbered in its
// own series end to end (requisition CPR, receipt CGRN, return CPRT; the PO's
// CPO is 618.1's test), a receipt, return or bill takes its PO's type - also
// through the receipt when a return names only the GRN - and a Goods purchase
// keeps the trading series with no type stamped.
func TestCompanyUseSeries(t *testing.T) {
	db.InitDB(testConnStr())
	const tenantID = "default"
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		t.Fatalf("schema: %v", err)
	}
	const (
		companyPO = "TEST646-CPO"
		goodsPO   = "TEST646-GPO"
		companyGR = "TEST646-CGRN"
	)
	cleanup := func() {
		for _, id := range []string{companyPO, goodsPO, companyGR} {
			db.DB.Exec("DELETE FROM "+schema+".documents WHERE id = $1", id)
		}
	}
	cleanup()
	defer cleanup()
	insert := func(doctype, id string, data map[string]interface{}) {
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec("INSERT INTO "+schema+".documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, 'Draft', 'system')", id, doctype, raw); err != nil {
			t.Fatalf("insert %s: %v", id, err)
		}
	}
	insert("PurchaseOrder", companyPO, map[string]interface{}{"code": companyPO, "po_number": companyPO, "po_kind": poKindCompanyUse})
	insert("PurchaseOrder", goodsPO, map[string]interface{}{"code": goodsPO, "po_number": goodsPO})
	insert("GRN", companyGR, map[string]interface{}{"code": companyGR, "po_id": companyPO})

	t.Run("each purchase series has its Company use twin", func(t *testing.T) {
		for base, twin := range map[string]string{"PR": "CPR", "PO": "CPO", "GRN": "CGRN", "PRT": "CPRT"} {
			if got := companyUseSeriesKey(base, poKindCompanyUse); got != twin {
				t.Errorf("Company use %s draws %q, want %q", base, got, twin)
			}
			if got := companyUseSeriesKey(base, ""); got != base {
				t.Errorf("a Goods %s draws %q, want %q", base, got, base)
			}
		}
	})

	t.Run("a receipt, return or bill takes its PO's type", func(t *testing.T) {
		cases := []struct {
			doctype string
			doc     map[string]interface{}
			want    string
		}{
			{"GRN", map[string]interface{}{"po_id": companyPO}, poKindCompanyUse},
			{"GRN", map[string]interface{}{"po_id": goodsPO, "po_kind": poKindCompanyUse}, ""}, // a stale stamp is cleared
			{"PurchaseReturn", map[string]interface{}{"grn_id": companyGR}, poKindCompanyUse},  // through the receipt
			{"VendorInvoice", map[string]interface{}{"po_id": companyPO}, poKindCompanyUse},
			{"VendorInvoice", map[string]interface{}{"grn_id": companyGR}, poKindCompanyUse},
			{"GRN", map[string]interface{}{"vendor": "x"}, ""}, // no PO: left alone
		}
		for _, c := range cases {
			if err := validateKindDocument(tenantID, c.doctype, c.doc); err != nil {
				t.Fatalf("%s %v: %v", c.doctype, c.doc, err)
			}
			if got := strField(c.doc, "po_kind"); got != c.want {
				t.Errorf("%s %v: type %q, want %q", c.doctype, c.doc, got, c.want)
			}
		}
	})

	t.Run("receipts, returns and requisitions draw from their type's series", func(t *testing.T) {
		draw := func(doctype string, payload map[string]interface{}) string {
			t.Helper()
			d, err := DrawDocumentNumber(tenantID, "HQ", doctype, true, payload)
			if err != nil {
				t.Fatalf("%s number: %v", doctype, err)
			}
			if d != nil {
				defer d.Release()
			}
			return strField(payload, "code")
		}
		if code := draw("GRN", map[string]interface{}{"po_id": companyPO}); !strings.HasPrefix(code, "CGRN") {
			t.Errorf("a Company use PO's receipt is numbered %q, want the CGRN series", code)
		}
		if code := draw("GRN", map[string]interface{}{"po_id": goodsPO}); code == "" || strings.HasPrefix(code, "CGRN") {
			t.Errorf("a Goods PO's receipt is numbered %q, want the GRN series", code)
		}
		if code := draw("PurchaseReturn", map[string]interface{}{"grn_id": companyGR}); !strings.HasPrefix(code, "CPRT") {
			t.Errorf("a return on a Company use receipt is numbered %q, want the CPRT series", code)
		}
		engineMade := map[string]interface{}{"grn_id": companyGR}
		issueNumberInto(engineMade, tenantID, "PurchaseReturn", "TEST646-INTERNAL", "HQ")
		if code := strField(engineMade, "code"); !strings.HasPrefix(code, "CPRT") {
			t.Errorf("an engine-made return on a Company use receipt is numbered %q, want the CPRT series", code)
		}
		req := map[string]interface{}{"description": "Office chairs", "quantity": 2, "total_amount": 5000.0, "po_kind": poKindCompanyUse}
		d, err := DrawPurchaseRequisition(tenantID, "HQ", true, req)
		if err != nil {
			t.Fatalf("requisition number: %v", err)
		}
		if d != nil {
			defer d.Release()
		}
		if code := strField(req, "code"); !strings.HasPrefix(code, "CPR") {
			t.Errorf("a Company use requisition is numbered %q, want the CPR series", code)
		}
	})
}
