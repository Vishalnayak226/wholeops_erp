// Checks that one bad value cannot break a report for everyone (660.2): every
// field a query casts is guarded, and the guard refuses or tidies bad values.
package engines

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var castInSQL = regexp.MustCompile(`(?i)data(?:::jsonb)?\s*->>\s*'(\w+)'\s*(?:,\s*'[^']*'\s*)?\)*\s*(?:,\s*'[^']*'\s*\))?\s*::\s*(numeric|int\w*|bigint|date|timestamp\w*|bool\w*|float\w*|double)`)

// castNotAField are matches that are not a stored record field.
var castNotAField = map[string]string{
	"item": "a line inside a list, matched across a join",
}

// TestEveryCastFieldIsGuarded reads the SQL in engines and internal/server.
func TestEveryCastFieldIsGuarded(t *testing.T) {
	found := 0
	for _, dir := range []string{".", "../internal/server"} {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no source files in %s: %v", dir, err)
		}
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			src, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range castInSQL.FindAllSubmatch(src, -1) {
				found++
				name := string(m[1])
				if castFields[name] == "" && castNotAField[name] == "" {
					t.Errorf("%s casts %q to %s; add it to castFields in field_cast_guard.go, or one bad value stops that query for everyone", file, name, m[2])
				}
			}
		}
	}
	if found < 200 {
		t.Fatalf("only %d casts found; the pattern no longer matches the SQL", found)
	}
}

func TestGuardStoredShapes(t *testing.T) {
	fields := []FieldMeta{
		{Fieldname: "code", Label: "Code", Fieldtype: "Data"},
		{Fieldname: "barcode", Label: "Barcode", Fieldtype: "Data"},
		{Fieldname: "vendor_id", Label: "Vendor", Fieldtype: "Link"},
		{Fieldname: "fee", Label: "Fee", Fieldtype: "Currency"},
		{Fieldname: "priority", Label: "Priority", Fieldtype: "Select"},
		{Fieldname: "notes", Label: "Notes", Fieldtype: "Data"},
	}
	refused := map[string]map[string]interface{}{
		"text in an undeclared number":  {"grand_total": "lots"},
		"hex in an undeclared number":   {"qty": "0x10"},
		"list in an undeclared number":  {"amount": []interface{}{1.0}},
		"text in an undeclared date":    {"due_date": "soon"},
		"impossible date":               {"txn_date": "2026-13-45"},
		"impossible time":               {"due_at": "2026-12-01T99:00"},
		"text in an undeclared boolean": {"applied": "maybe"},
		"object as a barcode":           {"barcode": map[string]interface{}{"a": 1.0}},
		"list as a link":                {"vendor_id": []interface{}{"V1"}},
	}
	for name, doc := range refused {
		if err := guardStoredShapes("Test", fields, doc); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	doc := map[string]interface{}{
		"code": 8901234567890.0, "fee": " ", "amount": "", "qty": "12.5", "grand_total": 10.0, "applied": true,
		"due_at": "2026-12-01T10:20:30.5Z", "txn_date": "2026-12-01", "priority": "High", "notes": []interface{}{"x"}, "other": "free",
	}
	if err := guardStoredShapes("Test", fields, doc); err != nil {
		t.Fatalf("ordinary values refused: %v", err)
	}
	if doc["code"] != "8901234567890" || doc["fee"] != nil || doc["amount"] != nil || doc["priority"] != "High" {
		t.Errorf("not tidied: %v", doc)
	}
	if id, err := applyMasterIDCodeInvariant(true, map[string]interface{}{"code": 8901234567890.0}, func() (bool, error) { return true, nil }); err != nil || id != "8901234567890" {
		t.Errorf("a numeric code made the id %q (%v)", id, err)
	}
	if err := guardStoredShapes("ProductMedia", []FieldMeta{{Fieldname: "expiry_date", Label: "Expires", Fieldtype: "Data"}}, map[string]interface{}{"expiry_date": "never"}); err == nil {
		t.Error("a declared text field that a report casts was accepted")
	}
}
