package engines

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"wholeops_erp/db"
)

// TestCompanyUsePO is item 618.1: a Company use PO takes Fixed Asset items and
// items whose stock carries no value, and refuses stock; a Goods PO (blank type
// included) refuses a Fixed Asset item; only a new or Draft PO is checked; the
// check runs inside ValidateTransactionalRules, the point every PO save passes;
// the type is fixed once the PO has gone for approval; and a Company use PO
// draws its number from the CPO series.
func TestCompanyUsePO(t *testing.T) {
	db.InitDB(testConnStr())
	const tenantID = "default"
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		t.Fatalf("schema: %v", err)
	}
	const (
		assetSKU   = "TEST618-LAPTOP"
		expenseSKU = "TEST618-PANTRY"
		stockSKU   = "TEST618-SHIRT"
		vendor     = "TEST618-V"
		store      = "TEST618-HO"
	)
	cleanup := func() {
		for _, id := range []string{assetSKU, expenseSKU, stockSKU, vendor, store} {
			db.DB.Exec("DELETE FROM "+schema+".documents WHERE id = $1", id)
		}
	}
	cleanup()
	defer cleanup()
	insertAs := func(doctype, id string, data map[string]interface{}) {
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec("INSERT INTO "+schema+".documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, 'Active', 'system')", id, doctype, raw); err != nil {
			t.Fatalf("insert %s: %v", id, err)
		}
	}
	insert := func(id string, data map[string]interface{}) { insertAs("Item", id, data) }
	insertAs("Vendor", vendor, map[string]interface{}{"code": vendor, "name": "Test 618 Vendor", "state": "Karnataka", "status": "Active"})
	// Its own store with a State: on a fresh database the seeded HO has none, and
	// RequirePOStoreState refuses the PO before the type rule is reached (0.54.0's run).
	insertAs("Location", store, map[string]interface{}{"code": store, "name": "Test 618 store", "type": "Store", "state": "Karnataka", "status": "Active"})
	insert(assetSKU, map[string]interface{}{"code": assetSKU, "name": "Office Laptop", "hsn_code": "8471", "gst_rate": 18.0, "item_type": ItemTypeFixedAsset})
	insert(expenseSKU, map[string]interface{}{"code": expenseSKU, "name": "Pantry Tea", "hsn_code": "0902", "gst_rate": 5.0, "stock_tracking": StockNotTracked})
	insert(stockSKU, map[string]interface{}{"code": stockSKU, "name": "Shirt", "hsn_code": "6205", "gst_rate": 5.0, "sale_price": 999.0})

	po := func(kind string, skus ...string) map[string]interface{} {
		lines := make([]map[string]interface{}, len(skus))
		for i, s := range skus {
			lines[i] = map[string]interface{}{"sku": s, "qty": 1, "rate": 100.0}
		}
		raw, _ := json.Marshal(lines)
		out := map[string]interface{}{"vendor": vendor, "items": string(raw)}
		if kind != "" {
			out["po_kind"] = kind
		}
		return out
	}
	refused := func(err error) bool {
		var ve *ValidationError
		return errors.As(err, &ve) && ve.Code == codePOKindLine
	}

	for _, c := range []struct {
		name, kind string
		skus       []string
		refuse     bool
	}{
		{"Company use takes a laptop and pantry tea", poKindCompanyUse, []string{assetSKU, expenseSKU}, false},
		{"Company use refuses a stock item", poKindCompanyUse, []string{assetSKU, stockSKU}, true},
		{"Company use in another case is still Company use", "company USE", []string{stockSKU}, true},
		{"Goods refuses a Fixed Asset item", poKindGoods, []string{stockSKU, assetSKU}, true},
		{"a PO with no type is Goods", "", []string{assetSKU}, true},
		{"Goods takes stock and pantry tea", "", []string{stockSKU, expenseSKU}, false},
		{"Service is left to the service rules", poKindService, []string{assetSKU, stockSKU}, false},
		{"an unknown item is left to the PO's own checks", poKindCompanyUse, []string{"TEST618-NOPE"}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			err := validatePOKindLines(tenantID, "", po(c.kind, c.skus...))
			if refused(err) != c.refuse {
				t.Errorf("refuse = %v, want %v (err %v)", refused(err), c.refuse, err)
			}
			if c.refuse {
				if err := validatePOKindLines(tenantID, "Draft", po(c.kind, c.skus...)); !refused(err) {
					t.Errorf("a Draft is checked too, got %v", err)
				}
				if err := validatePOKindLines(tenantID, "Approved", po(c.kind, c.skus...)); err != nil {
					t.Errorf("an approved PO raised before the rule keeps moving, got %v", err)
				}
			}
		})
	}

	t.Run("every PO save runs the check", func(t *testing.T) {
		// ValidateDocument is the shared exit the form, the API, an import and
		// the engines that build a PO all pass, so a whole PO is checked there.
		whole := func(kind, status string, skus ...string) map[string]interface{} {
			d := po(kind, skus...)
			for k, v := range map[string]interface{}{"code": "TEST618-PO", "po_number": "TEST618-PO", "vendor": vendor, "vendor_id": vendor,
				"location": store, "target_warehouse": store, "total_amount": 100.0, "status": status} {
				d[k] = v
			}
			return d
		}
		if err := ValidateDocument(tenantID, "PurchaseOrder", whole(poKindCompanyUse, "Draft", stockSKU)); !refused(err) {
			t.Errorf("a Draft Company use PO with a stock line must be refused with %s, got %v", codePOKindLine, err)
		}
		if err := ValidateDocument(tenantID, "PurchaseOrder", whole("", "", assetSKU)); !refused(err) {
			t.Errorf("a new Goods PO with a laptop must be refused with %s, got %v", codePOKindLine, err)
		}
		if err := ValidateDocument(tenantID, "PurchaseOrder", whole(poKindCompanyUse, "Draft", assetSKU, expenseSKU)); refused(err) {
			t.Errorf("a Company use PO with a laptop and pantry tea must pass the type rule, got %v", err)
		}
		if err := ValidateDocument(tenantID, "PurchaseOrder", whole("", "Approved", assetSKU)); refused(err) {
			t.Errorf("an approved PO raised before the rule keeps moving, got %v", err)
		}
	})

	t.Run("the type is fixed once the PO has gone for approval", func(t *testing.T) {
		if err := validatePOKind("Approved", po(poKindGoods), po(poKindCompanyUse)); err == nil {
			t.Error("Goods -> Company use after approval must be refused")
		}
		if err := validatePOKind("Approved", po(""), po(poKindGoods)); err != nil {
			t.Errorf("blank and Goods are the same type, got %v", err)
		}
		if err := validatePOKind("Draft", po(poKindGoods), po(poKindCompanyUse)); err != nil {
			t.Errorf("a Draft may change type, got %v", err)
		}
	})

	t.Run("a Company use PO draws the CPO series", func(t *testing.T) {
		s := documentNumberSeriesByDoctype["PurchaseOrder"]
		for kind, want := range map[string]string{"": "PO", poKindGoods: "PO", poKindService: "PO", poKindCompanyUse: "CPO", "company use": "CPO"} {
			if got := s.keyFor(po(kind)); got != want {
				t.Errorf("po_kind %q draws %s, want %s", kind, got, want)
			}
			if got := poSeriesKey(kind); got != want {
				t.Errorf("poSeriesKey(%q) = %s, want %s", kind, got, want)
			}
		}
		if got := documentNumberSeriesByDoctype["GRN"].keyFor(po(poKindCompanyUse)); got != "CGRN" { // 646.3
			t.Errorf("a Company use receipt draws %s, want CGRN", got)
		}
		if got := documentNumberSeriesByDoctype["RFQ"].keyFor(po(poKindCompanyUse)); got != "RFQ" {
			t.Errorf("a doctype with no kind series keeps its own, got %s", got)
		}
	})
}

// TestCompanyUseRequisition is item 618.2: a requisition carries the PO type,
// its lines follow the same rule, and Combine open requests makes one PO per
// store and type - a Company use PO numbered from CPO, a Goods PO from PO -
// never mixing the two on one PO.
func TestCompanyUseRequisition(t *testing.T) {
	f := newReqLinesFixture(t)
	const (
		vendor = "TEST618-RV"
		laptop = "TEST618-RLAPTOP"
		store  = "TEST14814-S1"
		stock  = "TEST14814-A"
	)
	f.insert(vendor, "Vendor", "Active", map[string]interface{}{"code": vendor, "name": "Laptop and Stock Vendor", "state": "Maharashtra"})
	f.insert(laptop, "Item", "Active", map[string]interface{}{"code": laptop, "name": "Office Laptop", "hsn_code": "8471", "gst_rate": 18.0,
		"tax_treatment": "Taxable", "standard_cost": 50000.0, "item_type": ItemTypeFixedAsset})
	request := func(id, kind string, lines ...map[string]interface{}) {
		raw, _ := json.Marshal(lines)
		f.insert(id, "PurchaseRequisition", "Approved", map[string]interface{}{"code": id, "description": "lines", "quantity": 1.0,
			"department": "Admin", "total_amount": 1.0, "items": string(raw), "po_kind": kind})
	}
	request("TEST618-RCU", poKindCompanyUse, reqLine(laptop, 2, store, vendor))
	request("TEST618-RG", "", reqLine(stock, 5, store, vendor))
	var pos []string
	defer func() { f.cleanup2(pos...) }()

	t.Run("a requisition's lines follow its type", func(t *testing.T) {
		for _, c := range []struct {
			kind, sku string
			refuse    bool
		}{{poKindCompanyUse, stock, true}, {poKindGoods, laptop, true}, {"", laptop, true}, {poKindCompanyUse, laptop, false}, {"", stock, false}} {
			raw, _ := json.Marshal([]map[string]interface{}{reqLine(c.sku, 1, store, vendor)})
			err := PrepareRequisitionLines("default", true, map[string]interface{}{"items": string(raw), "po_kind": c.kind})
			if got := lcCode(err) == codePOKindLine; got != c.refuse {
				t.Errorf("type %q with %s: refused = %v, want %v (%v)", c.kind, c.sku, got, c.refuse, err)
			}
		}
	})

	res, err := CombineRequisitionLines("default", "system", vendor, "")
	if err != nil {
		t.Fatalf("combine: %v", err)
	}
	for _, p := range res.Documents {
		pos = append(pos, p.POID)
	}
	if len(res.Documents) != 2 {
		t.Fatalf("one store, two types: want 2 POs, got %d (%v)", len(res.Documents), pos)
	}
	for _, p := range res.Documents {
		d, _, err := fetchDocData("default", "PurchaseOrder", p.POID)
		if err != nil {
			t.Fatalf("read %s: %v", p.POID, err)
		}
		lines, _ := parsePOLineMaps(strField(d, "items"))
		if len(lines) != 1 {
			t.Fatalf("%s: want 1 line, got %d - the two types were mixed", p.POID, len(lines))
		}
		switch sku := strField(lines[0], "sku"); sku {
		case laptop:
			if !POIsCompanyUse(d) || !strings.HasPrefix(p.POID, "CPO") {
				t.Errorf("the laptop's PO %s must be Company use from the CPO series (po_kind %q)", p.POID, strField(d, "po_kind"))
			}
		case stock:
			if POKindOf(d) != poKindGoods || !strings.HasPrefix(p.POID, "PO") {
				t.Errorf("the stock PO %s must be Goods from the PO series (po_kind %q)", p.POID, strField(d, "po_kind"))
			}
		default:
			t.Errorf("%s holds an unexpected line %s", p.POID, sku)
		}
	}
}
