// Checks that a typed percentage, price or day count outside its range is refused (675.7), and
// that every field the ranges name is a real number field, so a renamed one is noticed.
package engines

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"wholeops_erp/db"
)

func TestTypedNumbersStayInRange(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID, schema := uniqueLifecycleTenant(t)
	defer dropLifecycleTenant(tenantID, schema)
	if _, err := ProvisionTenantSchema(tenantID, schema, "0.1.0-test"); err != nil {
		t.Fatalf("ProvisionTenantSchema: %v", err)
	}
	for _, c := range []struct {
		doctype, field string
		value          interface{}
		want           string
	}{
		{"HSNCode", "gst_rate", "-1", "must be from 0 to 100"},
		{"HSNCode", "gst_rate", "1e15", "must be from 0 to 100"},
		{"HSNCode", "gst_rate", "18", ""},
		{"HSNCode", "gst_rate", "0", ""},
		{"Offer", "discount_pct", "500", "must be from 0 to 100"},
		{"Offer", "min_qty", "-10", "cannot be below 0"},
		{"DebitNote", "amount", "-90", "cannot be below 0"},
		{"PaymentTerm", "net_days", "1e15", "can be at most 36500"},
		{"PaymentTerm", "net_days", "45", ""},
		{"SalesOrderLine", "qty", -1, "cannot be below 0"},
		{"SalesOrderLine", "unit_price", 0.0, ""},
		{"VendorQuote", "freight_amount", "1e15", "can be at most 10000000000000"},
		{"CompetitorPrice", "discount_pct", "-4", ""}, // dearer than the usual price
		{"ChargeCode", "markup_pct", "250", ""},       // a markup may pass 100
		{"StockLedgerEntry", "qty", "-5", ""},         // signed by nature
		{"Style", "cold_chain_temp", "-18", ""},       // so is a temperature
	} {
		err := checkNumberRange(c.doctype, FieldMeta{Fieldname: c.field, Label: "Box"}, c.value)
		switch {
		case c.want == "" && err != nil:
			t.Errorf("%s.%s = %v was refused: %v", c.doctype, c.field, c.value, err)
		case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
			t.Errorf("%s.%s = %v: %v, want %q", c.doctype, c.field, c.value, err, c.want)
		}
	}

	// The save itself refuses it, whatever shape the number came in.
	for _, value := range []interface{}{-1.0, "-1", 101.0} {
		err := ValidateDocument(tenantID, "HSNCode", map[string]interface{}{"code": "6109", "hsn": "6109", "status": "Active", "description": "T-shirts", "gst_rate": value})
		if err == nil || !strings.Contains(err.Error(), "must be from 0 to 100") {
			t.Errorf("an HSN code saved a GST rate of %v: %v", value, err)
		}
	}
	good := map[string]interface{}{"code": "6109", "hsn": "6109", "status": "Active", "description": "T-shirts", "gst_rate": 5.0}
	if err := ValidateDocument(tenantID, "HSNCode", good); err != nil {
		t.Errorf("a good HSN code was refused: %v", err)
	}
	if err := ValidateDocument(tenantID, "HSNCode", map[string]interface{}{"code": "6109", "hsn": "6109", "status": "Active", "description": map[string]interface{}{"a": 1.0}, "gst_rate": 5.0}); err == nil || !strings.Contains(err.Error(), "single value") {
		t.Errorf("a description took an object: %v", err)
	}

	// Every name in the tables is a number field somewhere. The table is read rather than the
	// form, which leaves out a field whose setting is off (an item's pack units).
	numbers, names := map[string]bool{}, map[string]bool{}
	rows, err := dbQuery("SELECT doctype_name, fieldname FROM tenant_default.doctype_fields WHERE fieldtype IN ('Number','Currency')")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var doctype, name string
		if err := rows.Scan(&doctype, &name); err != nil {
			t.Fatal(err)
		}
		numbers[doctype+"."+name], names[name] = true, true
	}
	// An industry profile adds fields only to the client that picks it, so they are read from the
	// profile files. One labelled (%) is a share of a whole and needs the 0 to 100 range.
	profiles, err := filepath.Glob("../public/profiles/*.json")
	if err != nil || len(profiles) == 0 {
		t.Fatalf("no industry profiles found: %v", err)
	}
	for _, path := range profiles {
		var profile struct {
			Overrides []struct {
				Name   string
				Fields []FieldMeta
			} `json:"doctype_overrides"`
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &profile); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		for _, d := range profile.Overrides {
			for _, f := range d.Fields {
				if f.Fieldtype != "Number" && f.Fieldtype != "Currency" {
					continue
				}
				numbers[d.Name+"."+f.Fieldname], names[f.Fieldname] = true, true
				if strings.Contains(f.Label, "(%)") && !percentFields[f.Fieldname] {
					t.Errorf("%s: %s %q is a percentage with no 0 to 100 range", filepath.Base(path), d.Name, f.Fieldname)
				}
			}
		}
	}
	for doctype, fields := range typedNumberRanges {
		for name := range fields {
			if !numbers[doctype+"."+name] {
				t.Errorf("%s has no number field %q", doctype, name)
			}
		}
	}
	for name := range percentFields {
		if !names[name] {
			t.Errorf("no record type has a number field %q", name)
		}
	}
}

// An order from any channel, screen or API with a quantity or price below 0 is refused before
// anything is saved (675.9).
func TestAnOrderLineBelowZeroIsRefused(t *testing.T) {
	tenantID, schema, _ := stage140Tenant(t)
	for _, line := range []SalesOrderLineInput{
		{SKU: "TEE675", Qty: -1, UnitPrice: 100}, {SKU: "TEE675", Qty: 1, UnitPrice: -100},
		{SKU: "TEE675", Qty: 2_000_000_000, UnitPrice: 100}, {SKU: "TEE675", Qty: 1, UnitPrice: 1e15},
	} {
		var refusal *ValidationError
		_, err := ImportUnicommerceSalesOrder(tenantID, "UC-675", "ST675", []SalesOrderLineInput{line})
		if !errors.As(err, &refusal) || refusal.Code != "GLOBAL-0002" || !strings.Contains(err.Error(), "TEE675") {
			t.Errorf("%d at %v: %v, want a plain refusal naming the item", line.Qty, line.UnitPrice, err)
		}
	}
	var saved int
	if err := db.DB.QueryRow("SELECT COUNT(*) FROM " + schema + ".documents WHERE doctype IN ('SalesOrder','SalesOrderLine')").Scan(&saved); err != nil || saved != 0 {
		t.Errorf("%d order records were saved, %v", saved, err)
	}
}

// A report filter is typed text, not a search pattern or a promise that the place exists (675.8).
func TestReportFiltersTakeAnyText(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID, schema := uniqueLifecycleTenant(t)
	defer dropLifecycleTenant(tenantID, schema)
	if _, err := ProvisionTenantSchema(tenantID, schema, "0.1.0-test"); err != nil {
		t.Fatalf("ProvisionTenantSchema: %v", err)
	}
	for _, text := range []string{"%_\\", "\\", "%", "'", "no such thing"} {
		if rows, err := postSaleEditReport(tenantID, map[string]string{"document_id": text}); err != nil || len(rows) != 0 {
			t.Errorf("post-sale edits for %q: %d rows, %v", text, len(rows), err)
		}
		if _, _, err := auditTrailPage(tenantID, map[string]string{"record": text}, ReportPage{Limit: 10}); err != nil {
			t.Errorf("audit trail for %q: %v", text, err)
		}
		var refusal *ValidationError
		if _, err := PlanningKPIs(tenantID, text, 30); !errors.As(err, &refusal) || refusal.Code != "GLOBAL-0002" {
			t.Errorf("planning KPIs for %q: %v, want a plain refusal", text, err)
		}
	}
	if _, _, err := ListEInvoiceRecords(tenantID, EInvoiceFilter{Tab: "all", Offset: -5}); err != nil {
		t.Errorf("e-invoice list before its first row: %v", err)
	}
}
