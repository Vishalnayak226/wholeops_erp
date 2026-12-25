package engines

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
	"wholeops_erp/db"
)

// 660.7: a CSV import and a bulk edit are held to the same list as the plain
// save: a file cannot make a supplier bill Matched, a loan Active or an asset
// Capitalised, nor create a record only its own screen makes.
func TestHandWrittenStatusIsRefused(t *testing.T) {
	db.InitDB(testConnStr())
	sfx := fmt.Sprint(time.Now().UnixNano())
	for doctype, status := range map[string]string{"VendorInvoice": "Matched", "POSCart": "Paid", "EmployeeLoan": "Active",
		"SalesInvoice": "Paid", "Asset": "Capitalised", "SubcontractOrder": "Received"} {
		rules := importWriteRules{}
		res := &ImportResult{}
		tx, err := db.DB.Begin()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(`SET LOCAL search_path TO tenant_default, public`); err != nil {
			t.Fatal(err)
		}
		kept := screenImportWrites(tx, "default", doctype, rules, []importWrite{
			{id: "HWS-A-" + sfx, rowNumber: 2, status: status, data: `{}`},
			{id: "HWS-B-" + sfx, rowNumber: 3, status: "Draft", data: `{}`}}, res)
		tx.Rollback()
		if len(kept) != 1 || kept[0].rowNumber != 3 || len(res.Errors) != 1 {
			t.Errorf("%s %s: kept %d rows, errors %+v; want only the Draft row kept", doctype, status, len(kept), res.Errors)
		}
		if err := handWrittenStatusError(doctype, status, status); err != nil {
			t.Errorf("%s: writing back its own status was refused: %v", doctype, err)
		}
	}
	for _, doctype := range []string{"ReturnRequest", "RefundRequest", "StockMove", "VendorAdvance"} {
		if _, err := BulkImportCSV("default", doctype, strings.NewReader("id,status\nHWS-"+sfx+",Approved\n"), "system", RoleSuperAdmin, false); err == nil {
			t.Errorf("%s was imported", doctype)
		}
	}

	// The bulk edit, on a stored record.
	id := "HWS-LOAN-" + sfx
	if _, err := db.DB.Exec(`INSERT INTO tenant_default.documents (id, doctype, data, status, created_by)
		SELECT $1, 'EmployeeLoan', '{"status":"Draft"}', 'Draft', (SELECT id FROM tenant_default.users LIMIT 1)`, id); err != nil {
		t.Fatal(err)
	}
	defer db.DB.Exec(`DELETE FROM tenant_default.documents WHERE id = $1`, id)
	_ = updateDocumentsEach("default", "EmployeeLoan", map[string]map[string]interface{}{id: {"status": "Active"}}, "admin", RoleSuperAdmin, "", nil)
	var status string
	if err := db.DB.QueryRow(`SELECT status FROM tenant_default.documents WHERE id = $1`, id).Scan(&status); err != nil || status != "Draft" {
		t.Errorf("after a bulk edit to Active the loan is %q (%v), want Draft", status, err)
	}
}

// Every status on the list is one its record type really has, so a misspelt
// line cannot leave a hole open unnoticed.
func TestActionOnlyStatusesExist(t *testing.T) {
	db.InitDB(testConnStr())
	for doctype, statuses := range ActionOnlyStatuses {
		fields, err := GetDocTypeMeta("default", doctype)
		if err != nil {
			t.Errorf("%s: %v", doctype, err)
			continue
		}
		for _, f := range fields {
			if f.Fieldname != "status" || strings.TrimSpace(f.Options) == "" {
				continue
			}
			for _, s := range statuses {
				if !strings.Contains(","+strings.ReplaceAll(f.Options, ", ", ",")+",", ","+s+",") {
					t.Errorf("%s has no status %q (it has %s)", doctype, s, f.Options)
				}
			}
		}
	}
}

// 660.8: every way an earlier return's quantity may be stored counts, one odd
// line does not hide the others, and a negative line gives nothing back.
func TestEarlierReturnsAlwaysCount(t *testing.T) {
	for raw, want := range map[string]int{
		`[{"sku":"A","qty":2}]`:                            2,
		`[{"sku":"A","qty":"2"}]`:                          2,
		`[{"sku":"A","qty":2.0},{"sku":"A","qty":1}]`:      3,
		`[{"sku":"A","qty":1.5}]`:                          2,
		`[{"sku":"A","qty":3},{"sku":"A","qty":-3}]`:       3,
		`[{"sku":"A","qty":1},{"sku":"B","qty":"broken"}]`: 1,
		`"[{\"sku\":\"A\",\"qty\":2}]"`:                    2,
		`null`:                                             0,
		`{}`:                                               0,
	} {
		totals := map[string]int{}
		addReturnedLines(raw, totals)
		if totals["A"] != want {
			t.Errorf("%s counts %d, want %d", raw, totals["A"], want)
		}
	}
}

// 660.1: an empty form is refused with the "mandatory value missing" code.
func TestBlankSavesAreRefused(t *testing.T) {
	var ve *ValidationError
	if err := SaveDocType("default", " ", "Setup", "Master"); !errors.As(err, &ve) || ve.Code != "GLOBAL-0001" {
		t.Errorf("a record type with no name: %v", err)
	}
	ve = nil
	if err := SaveChannelCredentialBy("default", "S660CH", map[string]string{"api_key": " "}, "admin", nil); !errors.As(err, &ve) || ve.Code != "GLOBAL-0001" {
		t.Errorf("a credential with every box blank: %v", err)
	}
}
