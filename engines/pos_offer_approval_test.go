package engines

import (
	"fmt"
	"testing"

	"wholeops_erp/db"
)

// TestOfferApproval (663.6): with approval on, a new offer and new terms on a
// live one give nothing at the till until someone approves them.
func TestOfferApproval(t *testing.T) {
	f := newOfferFixture(t, "T663APP-")

	// The terms an approval watches are the form's fields, all of them.
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT fieldname FROM %s.doctype_fields WHERE doctype_name = 'Offer'`, f.schema))
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	watched := map[string]bool{"name": true, "status": true}
	for _, w := range offerTermFields {
		watched[w.key] = true
	}
	for rows.Next() {
		var field string
		if err := rows.Scan(&field); err != nil {
			t.Fatal(err)
		}
		if !watched[field] {
			t.Errorf("a change to the offer's %q would not go for approval: add it to offerTermFields", field)
		}
	}

	if got := offerTermsChange(map[string]interface{}{"discount_pct": 10.0, "coupon_code": "010", "max_uses": nil, "scope": "Bill"},
		map[string]interface{}{"discount_pct": "10", "coupon_code": "10", "max_uses": 5.0, "scope": "Bill"}); got != "Coupon code 010 → 10 · Uses in total - → 5" {
		t.Errorf("change = %q", got)
	}

	terms := func(pct float64, status string) map[string]interface{} {
		return map[string]interface{}{"name": "Ten", "offer_type": offerTypePercentage, "scope": offerScopeBill, "discount_pct": pct, "status": status}
	}
	if submit, err := PrepareTermsSave("default", "Offer", true, "", nil, terms(10, "Active")); submit || err != nil {
		t.Errorf("approval off: %v %v", submit, err)
	}
	if err := SetSetting("default", SettingOfferApproval, "true", "test"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = SetSetting("default", SettingOfferApproval, "false", "test")
		db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.approval_rules WHERE doctype = 'Offer'`, f.schema))
	})
	if _, err := PrepareTermsSave("default", "Offer", true, "", nil, terms(10, "Active")); err == nil {
		t.Error("approval on with no Offer rule: want an error that says so")
	}
	if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.approval_rules (doctype, min_amount, required_role) VALUES ('Offer', 0, $1)`, f.schema), RoleStoreManager); err != nil {
		t.Fatal(err)
	}

	for _, c := range []struct {
		name, prior, to string
		pct             float64
		submit, refused bool
		status          string
	}{
		{name: "new terms on a live offer", prior: "Active", to: "Active", pct: 20, submit: true, status: "Draft"},
		{name: "new terms on one switched off", prior: "Inactive", to: "Inactive", pct: 20, submit: true, status: "Draft"},
		{name: "switched off, same terms", prior: "Active", to: "Inactive", pct: 10, status: "Inactive"},
		{name: "switched on again, same terms", prior: "Inactive", to: "Active", pct: 10, status: "Active"},
		{name: "a draft made Active by hand", prior: "Draft", to: "Active", pct: 10, submit: true, status: "Draft"},
		{name: "a waiting offer made Active by hand", prior: "Pending Approval", to: "Active", pct: 10, refused: true},
		{name: "a waiting offer changed", prior: "Pending Approval", to: "Pending Approval", pct: 20, refused: true},
	} {
		next := terms(c.pct, c.to)
		submit, err := PrepareTermsSave("default", "Offer", false, c.prior, terms(10, c.prior), next)
		if (err != nil) != c.refused || submit != c.submit || (!c.refused && next["status"] != c.status) {
			t.Errorf("%s: submit %v, status %v, err %v", c.name, submit, next["status"], err)
		}
	}

	imported := terms(10, "Active")
	if err := offerApproval.imported("default", true, nil, imported); err != nil || imported["status"] != "Draft" {
		t.Errorf("an imported offer waits: %v %v", err, imported["status"])
	}
	if err := offerApproval.imported("default", false, terms(10, "Active"), terms(20, "Active")); err == nil {
		t.Error("a file cannot change a live offer's terms")
	}

	// The whole way round: saved as Draft, sent, approved, given at the till.
	bill := OfferEvaluationInput{Lines: []OfferCartLine{{Sku: "ANY", Qty: 1, SalePrice: 1000}}}
	f.add("O1", "Offer", "Draft", terms(10, "Draft"))
	if err := SubmitForApproval("default", "Offer", f.p+"O1", "maker", RoleCashier); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if e := f.price(bill); len(e.Applied) != 0 {
		t.Errorf("an offer waiting for approval gave %+v", e.Applied)
	}
	offerApproval.decided("default", f.p+"O1", "Approved", "checker")
	if e := f.price(bill); e.TotalDiscount != 100 {
		t.Errorf("after approval the till gives %v, want 100", e.TotalDiscount)
	}
	offerApproval.decided("default", f.p+"O1", "Rejected", "checker")
	if e := f.price(bill); len(e.Applied) != 0 {
		t.Errorf("a rejected offer gave %+v", e.Applied)
	}
}
