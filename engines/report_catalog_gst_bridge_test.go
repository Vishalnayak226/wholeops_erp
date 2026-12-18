package engines

import (
	"fmt"
	"strings"
	"testing"
	"time"
	"wholeops_erp/db"
)

// 578.8: the GST reports' control totals tie to the ledger for one store as
// for all, and the bridge names what takes the sales to the ledger's net: a
// return in the next month, a credit note, an invoice posted late, a cancelled
// one, and a credit note that carries no tax split.
func TestGSTControlsNameEveryDifference(t *testing.T) {
	db.InitDB(testConnStr())
	schema, err := db.GetTenantSchema("default")
	if err != nil {
		t.Fatal(err)
	}
	run := fmt.Sprintf("T578B-%x", time.Now().UnixNano())
	s1, s2 := run+"-S1", run+"-S2"
	clean := func() {
		_, _ = db.DB.Exec(`DELETE FROM `+schema+`.gl_postings WHERE document_id LIKE $1`, run+"%")
		_, _ = db.DB.Exec(`DELETE FROM `+schema+`.documents WHERE id LIKE $1`, run+"%")
	}
	t.Cleanup(clean)
	// Months no other test uses.
	doc := func(doctype, id, status, day, data string) {
		t.Helper()
		if _, err := db.DB.Exec(`INSERT INTO `+schema+`.documents (id, doctype, data, status, created_by, created_at) VALUES ($1, $2, $3::jsonb, $4, 'system', $5::timestamp)`,
			run+id, doctype, data, status, day+" 12:00"); err != nil {
			t.Fatal(err)
		}
	}
	post := func(doctype, id, day string, accounts map[string]int64) {
		t.Helper()
		for account, paise := range accounts {
			debit, credit := int64(0), paise
			if paise < 0 {
				debit, credit = -paise, 0
			}
			if _, err := db.DB.Exec(`INSERT INTO `+schema+`.gl_postings (account_code, debit, credit, document_type, document_id, created_at) VALUES ($1, $2, $3, $4, $5, $6::timestamp)`,
				account, debit, credit, doctype, run+id, day+" 12:00"); err != nil {
				t.Fatal(err)
			}
		}
	}
	invoice := func(id, store, status string, tax int) {
		doc("SalesInvoice", id, status, "2011-03-10", fmt.Sprintf(`{"location": "%s", "total_tax": %d}`, store, tax))
	}
	invoice("-A", s1, "Approved", 180)
	post("SalesInvoice", "-A", "2011-03-10", map[string]int64{"2200": 9000, "2201": 9000})
	invoice("-B", s2, "Paid", 100) // posted in the next month
	post("SalesInvoice", "-B", "2011-04-02", map[string]int64{"2202": 10000})
	invoice("-C", s1, "Cancelled", 40) // its posting still stands
	post("SalesInvoice", "-C", "2011-03-11", map[string]int64{"2202": 4000})
	doc("CreditNote", "-N1", "Posted", "2011-03-20", `{"sales_invoice_id": "`+run+`-A", "cgst": 9, "sgst": 9}`)
	post("CreditNote", "-N1", "2011-03-20", map[string]int64{"2200": -900, "2201": -900, "4150": -10000})
	doc("CreditNote", "-N2", "Posted", "2011-03-21", `{"sales_invoice_id": "`+run+`-A"}`)
	post("CreditNote", "-N2", "2011-03-21", map[string]int64{"4150": -5250})
	doc("ReturnRequest", "-R", "Received", "2011-04-05", `{"return_location": "`+s1+`"}`)
	post("ReturnRequest", "-R", "2011-04-05", map[string]int64{"2200": -4500, "2201": -4500})

	check := func(name string, params map[string]string, rowTax float64, tied bool, want ...string) {
		t.Helper()
		c, err := catGSTControls("tax")(("default"), params, []map[string]interface{}{{"tax": rowTax}})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var got []string
		for _, l := range c.Bridge {
			got = append(got, fmt.Sprintf("%s %.2f", l.Label, l.Amount))
		}
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("%s:\n%s\nwant\n%s", name, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
		if c.LedgerTotal == nil || c.Tied != tied {
			t.Errorf("%s: tied %v, ledger %v", name, c.Tied, c.LedgerTotal)
		}
	}
	march := func(store string) map[string]string {
		return map[string]string{"from": "2011-03-01", "to": "2011-03-31", "location": store}
	}
	check("every store in March", march(""), 280, true,
		"Sales in this report 280.00", "Credit notes -18.00", "Sales posted on other dates, or cancelled -60.00", "Net in the ledger 202.00",
		"Credit notes with no tax split (1), not counted 52.50")
	check("the first store", march(s1), 180, true,
		"Sales in this report 180.00", "Credit notes -18.00", "Sales posted on other dates, or cancelled 40.00", "Net in the ledger 202.00",
		"Credit notes with no tax split (1), not counted 52.50")
	check("the second store", march(s2), 100, true,
		"Sales in this report 100.00", "Sales posted on other dates, or cancelled -100.00", "Net in the ledger 0.00")
	check("the month the return came", map[string]string{"from": "2011-04-01", "to": "2011-04-30", "location": s1}, 0, true,
		"Sales in this report 0.00", "Returns -90.00", "Net in the ledger -90.00")

	// A bill whose posting never came is named, and the totals do not tie.
	if _, err := db.DB.Exec(`DELETE FROM `+schema+`.gl_postings WHERE document_id = $1`, run+"-B"); err != nil {
		t.Fatal(err)
	}
	check("an invoice never posted", march(s2), 100, false,
		"Sales in this report 100.00", "Not posted, or posted at another amount -100.00", "Net in the ledger 0.00")
}
