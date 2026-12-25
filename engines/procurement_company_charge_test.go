package engines

import (
	"encoding/json"
	"testing"
	"wholeops_erp/db"
)

// TestCompanyBuyingChargesTheDepartment is item 646.4: a Company use PO takes
// its requisition's department; its receipt, bill and asset take the PO's; and
// their postings carry that department's cost centre, while a Goods receipt
// and a sale keep the store's.
func TestCompanyBuyingChargesTheDepartment(t *testing.T) {
	db.InitDB(testConnStr())
	const tenantID = "default"
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		t.Fatalf("schema: %v", err)
	}
	const p = "TEST6464-"
	var made []string
	cleanup := func() {
		db.DB.Exec("DELETE FROM "+schema+".documents WHERE id LIKE $1", p+"%")
		for _, id := range made {
			db.DB.Exec("DELETE FROM "+schema+".documents WHERE id = $1", id)
		}
	}
	cleanup()
	defer func() { cleanup() }()
	insert := func(doctype, id, status string, data map[string]interface{}) {
		t.Helper()
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec("INSERT INTO "+schema+".documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, $4, 'system')", id, doctype, raw, status); err != nil {
			t.Fatalf("insert %s: %v", id, err)
		}
	}
	insert("CostCenter", p+"CCS", "Active", map[string]interface{}{"code": p + "CCS", "name": "Store cc"})
	insert("CostCenter", p+"CCD", "Active", map[string]interface{}{"code": p + "CCD", "name": "Dept cc"})
	insert("Location", p+"LOC", "Active", map[string]interface{}{"code": p + "LOC", "name": "T", "cost_center": p + "CCS"})
	insert("Department", p+"IT", "Active", map[string]interface{}{"code": p + "IT", "name": p + "IT dept", "cost_center": p + "CCD"})
	insert("Department", p+"HR", "Active", map[string]interface{}{"code": p + "HR", "name": p + "HR dept"})
	insert("PurchaseOrder", p+"CPO", "Approved", map[string]interface{}{"code": p + "CPO", "po_number": p + "CPO", "po_kind": poKindCompanyUse, "department": p + "IT", "vendor": "V"})
	insert("PurchaseOrder", p+"GPO", "Approved", map[string]interface{}{"code": p + "GPO", "po_number": p + "GPO"})

	t.Run("receipt, return and bill take the PO's department", func(t *testing.T) {
		for _, doctype := range []string{"GRN", "PurchaseReturn", "VendorInvoice"} {
			doc := map[string]interface{}{"po_id": p + "CPO"}
			if err := validateKindDocument(tenantID, doctype, doc); err != nil || strField(doc, "department") != p+"IT" {
				t.Errorf("%s department %q err %v, want %s", doctype, strField(doc, "department"), err, p+"IT")
			}
		}
		doc := map[string]interface{}{"po_id": p + "GPO"}
		if _ = validateKindDocument(tenantID, "GRN", doc); doc["department"] != nil {
			t.Errorf("a Goods receipt was given department %v", doc["department"])
		}
	})

	t.Run("a draft PO stores the department's id and refuses an unknown one", func(t *testing.T) {
		po := map[string]interface{}{"po_kind": poKindCompanyUse, "status": "Draft", "department": p + "IT dept"}
		if err := preparePODepartment(tenantID, po); err != nil || strField(po, "department") != p+"IT" {
			t.Errorf("department %q err %v", strField(po, "department"), err)
		}
		po["department"] = p + "NONE"
		if err := preparePODepartment(tenantID, po); err == nil {
			t.Error("an unknown department was accepted")
		}
	})

	t.Run("Convert carries the requisition's department", func(t *testing.T) {
		insert("PurchaseRequisition", p+"CPR", "Approved", map[string]interface{}{"code": p + "CPR", "description": "Laptop", "quantity": 1, "total_amount": 100, "po_kind": poKindCompanyUse, "department": p + "IT", "status": "Approved"})
		id, err := ConvertRequisitionToOrder(tenantID, p+"CPR", "PurchaseOrder", "HQ", "26-27", "system")
		if err != nil {
			t.Fatal(err)
		}
		made = append(made, id)
		po, _, err := fetchDocData(tenantID, "PurchaseOrder", id)
		if err != nil || strField(po, "department") != p+"IT" {
			t.Errorf("PO department %q err %v", strField(po, "department"), err)
		}
	})

	t.Run("the receipt's asset belongs to the PO's department", func(t *testing.T) {
		insert("GRN", p+"CGRN", "Submitted", map[string]interface{}{"code": p + "CGRN", "po_id": p + "CPO", "po_kind": poKindCompanyUse, "department": p + "IT", "location": p + "LOC"})
		ids, err := createAssetsFromReceipt(tenantID, schema, p+"CGRN", p+"LOC", "system", []assetReceiptLine{{SKU: p + "SKU", Accepted: 1}})
		made = append(made, ids...)
		if err != nil || len(ids) != 1 {
			t.Fatalf("assets %v err %v", ids, err)
		}
		a, _, _ := fetchDocData(tenantID, "Asset", ids[0])
		if strField(a, "department") != p+"IT" || strField(a, "vendor") != "V" {
			t.Errorf("asset department %q vendor %q", strField(a, "department"), strField(a, "vendor"))
		}
	})

	t.Run("postings carry the department's cost centre", func(t *testing.T) {
		loc := func(extra map[string]interface{}) map[string]interface{} {
			extra["location"] = p + "LOC"
			return extra
		}
		insert("Asset", p+"A1", "Draft", loc(map[string]interface{}{"department": p + "IT"}))
		insert("Asset", p+"A2", "Draft", loc(map[string]interface{}{"department": p + "HR"}))
		insert("Asset", p+"A3", "Draft", loc(map[string]interface{}{}))
		insert("GRN", p+"GGRN", "Submitted", loc(map[string]interface{}{"department": p + "IT"}))
		insert("VendorInvoice", p+"BILL", "Submitted", map[string]interface{}{"po_kind": poKindCompanyUse, "department": p + "IT", "grn_id": p + "CGRN"})
		insert("POSCart", p+"CART", "Completed", loc(map[string]interface{}{"department": p + "IT"}))
		tx, err := db.DB.Begin()
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		if err := db.SetSearchPath(tx, schema); err != nil {
			t.Fatal(err)
		}
		for id, want := range map[string]string{
			"A1": "CCD", "CGRN": "CCD", "BILL": "CCD", // the department's
			"A2": "CCS", "A3": "CCS", // a department with none, or no department: the store's
			"GGRN": "CCS", "CART": "CCS", // trading never moves
		} {
			if got := postingDimensionsTx(tx, schema, p+id).CostCenter; got != p+want {
				t.Errorf("%s cost centre %q, want %q", id, got, p+want)
			}
		}
	})
}
