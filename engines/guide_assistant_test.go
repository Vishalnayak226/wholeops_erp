// Checks Guide's reasons, live guides, client words and learning (ask 648).

package engines

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"wholeops_erp/db"
)

func guideSchema(t *testing.T) string {
	t.Helper()
	spInitDB()
	schema, err := db.GetTenantSchema("default")
	if err != nil {
		t.Fatal(err)
	}
	clean := func() {
		for _, q := range []string{
			`DELETE FROM %s.documents WHERE id LIKE 'TEST648%%'`,
			`DELETE FROM %s.guide_signals WHERE user_id LIKE 'test648%%'`,
			`DELETE FROM %s.guide_progress WHERE user_id LIKE 'test648%%'`,
			`DELETE FROM %s.accounting_periods WHERE created_by = 'test648'`,
		} {
			if _, err := db.DB.Exec(fmt.Sprintf(q, schema)); err != nil {
				t.Fatal(err)
			}
		}
	}
	clean()
	t.Cleanup(clean)
	return schema
}

func guideDoc(t *testing.T, schema, id, doctype, status string, data map[string]interface{}) {
	t.Helper()
	b, _ := json.Marshal(data)
	if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, $4, $5)`, schema),
		id, doctype, string(b), status, "admin"); err != nil {
		t.Fatal(err)
	}
}

func guideReason(w *GuideWhy, code string) *GuideReason {
	for i := range w.Reasons {
		if w.Reasons[i].Code == code {
			return &w.Reasons[i]
		}
	}
	return nil
}

func TestGuideExplainsARecordFromItsOwnRules(t *testing.T) {
	schema := guideSchema(t)
	who := SessionScope{Role: RoleSuperAdmin, UserID: "admin", LocationCode: "HO"}
	why := func(doctype, id string) *GuideWhy {
		t.Helper()
		w, err := ExplainRecord("default", doctype, id, who)
		if err != nil {
			t.Fatalf("%s %s: %v", doctype, id, err)
		}
		if w.Summary == "" {
			t.Errorf("%s %s: no summary", doctype, id)
		}
		for _, r := range w.Reasons {
			if strings.HasSuffix(r.Text, "..") || r.Text == "." || r.Code == "" {
				t.Errorf("%s %s: badly worded reason %+v", doctype, id, r)
			}
		}
		return w
	}

	if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.accounting_periods (period_name, start_date, end_date, status, created_by)
		VALUES ('TEST648', '1998-04-01', '1998-04-30', 'Closed', 'test648')`, schema)); err != nil {
		t.Fatal(err)
	}
	balanced := `[{"account_code":"5100","debit":10},{"account_code":"1100","credit":10}]`
	guideDoc(t, schema, "TEST648-JV1", "JournalVoucher", "Draft", map[string]interface{}{"voucher_number": "TEST648/0001", "voucher_date": "1998-04-10", "lines": balanced, "total_amount": 10})
	guideDoc(t, schema, "TEST648-JV2", "JournalVoucher", "Draft", map[string]interface{}{"voucher_date": BusinessToday(),
		"lines": `[{"account_code":"5100","debit":10},{"account_code":"1100","credit":9}]`, "total_amount": 10})
	guideDoc(t, schema, "TEST648-JV3", "JournalVoucher", "Posted", map[string]interface{}{"voucher_date": "1998-04-10", "lines": balanced, "total_amount": 10})
	if w := why("JournalVoucher", "TEST648-JV1"); guideReason(w, "period-closed") == nil || guideReason(w, "lines") != nil {
		t.Errorf("a balanced voucher in a closed period: %+v", w.Reasons)
	} else if w.Number != "TEST648/0001" {
		t.Errorf("a voucher is named by its printed number, not its id: %q", w.Number)
	}
	if w := why("JournalVoucher", "TEST648-JV2"); guideReason(w, "lines") == nil || guideReason(w, "period-closed") != nil || w.Number != "" {
		t.Errorf("an unbalanced voucher dated today: %+v", w.Reasons)
	}
	if w := why("JournalVoucher", "TEST648-JV3"); len(w.Reasons) != 0 || !strings.Contains(w.Summary, "posted") {
		t.Errorf("a posted voucher has nothing in its way: %+v", w)
	}

	guideDoc(t, schema, "TEST648-SO1", "SalesOrder", "On Hold", map[string]interface{}{"order_status": "On Hold", "hold_reason": HoldFraudRisk})
	if r := guideReason(why("SalesOrder", "TEST648-SO1"), "hold"); r == nil || r.Fix == "" || r.Menu == "" {
		t.Errorf("an order on hold needs a reason, a fix and a place: %+v", r)
	}
	guideDoc(t, schema, "TEST648-VI1", "VendorInvoice", "MismatchHold", map[string]interface{}{
		"match_details": map[string]interface{}{"reasons": []string{"Price is 12, the order says 10."}}})
	if r := guideReason(why("VendorInvoice", "TEST648-VI1"), "mismatch"); r == nil || r.Text != "Price is 12, the order says 10." {
		t.Errorf("a mismatch is told in the matcher's own words: %+v", r)
	}
	guideDoc(t, schema, "TEST648-RR1", "ReturnRequest", "Approved", map[string]interface{}{})
	if guideReason(why("ReturnRequest", "TEST648-RR1"), "goods-due") == nil {
		t.Error("an approved return still waits for its goods")
	}
	guideDoc(t, schema, "TEST648-INV1", "SalesInvoice", "Active", map[string]interface{}{})
	why("SalesInvoice", "TEST648-INV1")
	guideDoc(t, schema, "TEST648-PO1", "PurchaseOrder", "Approved", map[string]interface{}{})
	if guideReason(why("PurchaseOrder", "TEST648-PO1"), "no-lines") == nil {
		t.Error("an order with no lines cannot be received")
	}
	guideDoc(t, schema, "TEST648-IT1", "Item", "Inactive", map[string]interface{}{"code": "TEST648-IT1"})
	if guideReason(why("Item", "TEST648-IT1"), "inactive") == nil {
		t.Error("an inactive item cannot be published")
	}
	if _, err := ExplainRecord("default", "SalesInvoice", "TEST648-NONE", who); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("a missing record: %v", err)
	}
	if w, err := ExplainMyLeave("default", SessionScope{UserID: "test648-nobody"}); err != nil || guideReason(w, "no-employee") == nil {
		t.Errorf("a login with no employee cannot apply: %+v %v", w, err)
	}
}

func TestGuideToursAreComplete(t *testing.T) {
	tours, err := GuideTours()
	if err != nil {
		t.Fatal(err)
	}
	ids, practised := map[string]bool{}, 0
	for _, g := range tours {
		if ids[g.ID] {
			t.Errorf("%s is there twice", g.ID)
		}
		ids[g.ID] = true
	}
	for _, g := range tours {
		if g.Version < 1 || g.Title == "" || g.Module == "" || g.Owner == "" || g.Purpose == "" || g.Before == "" || g.Result == "" || g.Recover == "" ||
			(g.Needs != "read" && g.Needs != "create") || !guideKeyRe.MatchString("tour:"+g.ID) {
			t.Errorf("%s: something is missing", g.ID)
		}
		for _, r := range g.Related {
			if !ids[r] {
				t.Errorf("%s: related guide %s does not exist", g.ID, r)
			}
		}
		if g.Replaced != "" && !ids[g.Replaced] {
			t.Errorf("%s: replaced by %s, which does not exist", g.ID, g.Replaced)
		}
		steps := map[string]bool{}
		for _, s := range g.Steps {
			d := s.Done
			if s.ID == "" || steps[s.ID] || s.Do == "" || s.At.CSS+s.At.Button+s.At.Row+s.At.RowCSS == "" ||
				d.See+d.Filled+d.Enabled+d.Write == "" && len(d.Status) == 0 {
				t.Errorf("%s step %q: needs its own id, what to do, where it is and what proves it", g.ID, s.ID)
			}
			steps[s.ID] = true
			if d.Write != "" {
				if _, err := regexp.Compile(d.Write); err != nil {
					t.Errorf("%s step %s: %v", g.ID, s.ID, err)
				}
			}
		}
		if g.Practice != nil {
			practised++
			for _, task := range g.Practice.Tasks {
				right := 0
				for _, c := range task.Choices {
					if c.OK {
						right++
					}
					if c.Why == "" {
						t.Errorf("%s: %q does not say why", g.ID, c.Text)
					}
				}
				if right != 1 {
					t.Errorf("%s: %q has %d right answers", g.ID, task.Ask, right)
				}
			}
		}
	}
	if len(tours) < 10 || practised < 4 {
		t.Errorf("%d guides, %d with practice", len(tours), practised)
	}
}

func TestGuideWordsFollowStoreRoleAndDates(t *testing.T) {
	schema := guideSchema(t)
	word := func(id, means, role, store, from, to string) {
		guideDoc(t, schema, "TEST648-"+id, GuideWordDoctype, "Active", map[string]interface{}{"phrase": "Test648  Maal", "means": means,
			"role": role, "location": store, "from_date": from, "to_date": to, "status": "Active"})
	}
	word("W1", "everyone", "", "", "", "")
	word("W2", "cashier", RoleCashier, "", "", "")
	word("W3", "store", "", "S648", "", "")
	word("W4", "past", RoleCashier, "S648", "2001-01-01", "2001-02-01")
	for _, c := range []struct{ role, store, want string }{
		{RoleStoreManager, "HO", "everyone"}, {RoleCashier, "HO", "cashier"}, {RoleCashier, "S648", "store"}, {RoleStoreManager, "S648", "store"},
	} {
		got, err := GuideWordsFor("default", c.role, c.store)
		if err != nil || got["test648 maal"] != c.want {
			t.Errorf("%s at %s: %q, want %q (%v)", c.role, c.store, got["test648 maal"], c.want, err)
		}
	}
	try := func(phrase, means, role, from, to string) error {
		return validateGuideWordRules("default", "TEST648-NEW", map[string]interface{}{"phrase": phrase, "means": means, "role": role, "from_date": from, "to_date": to})
	}
	for name, err := range map[string]error{
		"the same words for the same people": try("test648 MAAL", "other", "", "", ""),
		"dates the wrong way round":          try("test648 b", "x y", "", "2026-02-02", "2026-02-01"),
		"a record type's own name":           try("purchase order", "sales order", "", "", ""),
		"a live guide's own name":            try("Return a sale", "sales order", "", "", ""),
		"the same words on both sides":       try("test648 b", "Test648 B", "", "", ""),
		"nothing":                            try(" ", "x", "", "", ""),
	} {
		var v *ValidationError
		if !errors.As(err, &v) {
			t.Errorf("%s must be refused, got %v", name, err)
		}
	}
	if err := try("test648 maal", "other", RoleStoreManager, "", ""); err != nil {
		t.Errorf("another role may have its own meaning: %v", err)
	}
	if err := validateGuideWordRules("default", "TEST648-W1", map[string]interface{}{"phrase": "test648 maal", "means": "z"}); err != nil {
		t.Errorf("a word may be saved again: %v", err)
	}
}

func TestGuideLearnsOnlyWithinItsLimits(t *testing.T) {
	schema := guideSchema(t)
	guideDoc(t, schema, "TEST648-CUST", "Customer", "Active", map[string]interface{}{"name": "zorawarx Mehtaq"})
	me, role := "test648-me", RoleCashier
	keep := func(user, role string, s ...GuideSignal) int {
		t.Helper()
		n, err := RecordGuideSignals("default", user, role, s)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	mine := func(user, role string) *GuideMine {
		t.Helper()
		m, err := GuideMe("default", user, role)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	has := func(list []string, s string) bool {
		return strings.Contains("|"+strings.Join(list, "|")+"|", "|"+s+"|")
	}

	keep(me, role, GuideSignal{Kind: "used", Target: "Test648 a"}, GuideSignal{Kind: "done", Target: "Test648 b"},
		GuideSignal{Kind: "used", Target: "Test648 c"}, GuideSignal{Kind: "corrected", Target: "Test648 c"})
	m := mine(me, role)
	if len(m.Mine) != 2 || m.Mine[0] != "Test648 b" || m.Mine[1] != "Test648 a" {
		t.Errorf("finished first, a corrected choice out: %v", m.Mine)
	}
	if got := mine(me, RoleStoreManager).Mine; len(got) != 0 {
		t.Errorf("a new role starts afresh: %v", got)
	}

	// Words it could not read keep no name, number or address.
	keep(me, role, GuideSignal{Kind: "gap", Detail: "khata for zorawarx Mehtaq 9876543210 a@b.in INV/22-1 frobnicate"})
	var detail string
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT detail FROM %s.guide_signals WHERE user_id = $1 AND kind = 'gap'`, schema), me).Scan(&detail); err != nil {
		t.Fatal(err)
	}
	if detail != "khata for … # … frobnicate" {
		t.Errorf("kept %q", detail)
	}
	if keep(me, role, GuideSignal{Kind: "gap", Detail: "Zorawarx 98765"}) != 0 {
		t.Error("nothing but a name and a number is not worth keeping")
	}
	if keep(me, role, GuideSignal{Kind: "used", Target: "<script>"}) != 0 {
		t.Error("a target is a fixed id, not free text")
	}
	if _, err := RecordGuideSignals("default", me, role, []GuideSignal{{Kind: "sold", Target: "x"}}); err == nil {
		t.Error("an unknown outcome must be refused")
	}

	// Shared only after 20 finishes by 5 people, on the guide's current version.
	tours, _ := GuideTours()
	target, v := "tour:"+tours[0].ID, tours[0].Version
	done := func(version, users, each int) {
		for u := 0; u < users; u++ {
			for i := 0; i < each; i++ {
				keep(fmt.Sprintf("test648-u%d", u), "Test648 Role", GuideSignal{Kind: "done", Target: target, Version: version})
			}
		}
	}
	done(v+1, 5, 4)
	done(v, 4, 5)
	if has(mine(me, "Test648 Role").Shared, target) {
		t.Error("4 people, and another version's finishes, are not enough")
	}
	keep("test648-u9", "Test648 Role", GuideSignal{Kind: "done", Target: target, Version: v})
	if !has(mine(me, "Test648 Role").Shared, target) {
		t.Error("21 finishes by 5 people should be shared")
	}
	if has(mine(me, role).Shared, target) {
		t.Error("another role must not see it")
	}

	// Their own switch, their places and forgetting.
	if err := SaveGuideProgress("default", me, target, json.RawMessage(`{"step":"date","version":1}`)); err != nil {
		t.Fatal(err)
	}
	if err := SaveGuideProgress("default", me, "other", json.RawMessage(`{"a":1}`)); err == nil {
		t.Error("an unknown key must be refused")
	}
	if err := SaveGuideProgress("default", me, "week", json.RawMessage(`{"a":"`+strings.Repeat("x", 5000)+`"}`)); err == nil {
		t.Error("a place has a size limit")
	}
	if err := SaveGuideProgress("default", me, "prefs", json.RawMessage(`{"learn":false}`)); err != nil {
		t.Fatal(err)
	}
	if keep(me, role, GuideSignal{Kind: "used", Target: "Test648 a"}) != 0 {
		t.Error("with learning off nothing is kept")
	}
	if m := mine(me, role); m.Learn || len(m.Mine) != 0 || len(m.Progress) != 2 {
		t.Errorf("learning off: %+v", m)
	}
	if err := ForgetGuide("default", me); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT count(*) FROM %s.guide_signals WHERE user_id = $1`, schema), me).Scan(&left); err != nil || left != 0 {
		t.Errorf("%d outcomes left after forgetting (%v)", left, err)
	}
	if m := mine(me, role); m.Learn || len(m.Progress) != 1 {
		t.Errorf("forgetting keeps only the choice about learning: %+v", m)
	}

	// The two reports read what was kept.
	keep("test648-u1", "Test648 Role", GuideSignal{Kind: "drop", Target: target, Step: tours[0].Steps[1].ID, Version: v})
	rows, err := guideToImprove("default", map[string]string{})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range rows {
		found = found || r["kind"] == "Guide left" && r["owner"] == tours[0].Owner && strings.Contains(r["subject"].(string), "step 2")
	}
	if !found {
		t.Error("a guide left at step 2 should be listed with its owner")
	}
	cover, err := guideCoverage("default", map[string]string{})
	if err != nil {
		t.Fatal(err)
	}
	guides := 0
	for _, r := range cover {
		guides += r["guides"].(int)
	}
	if guides != len(tours) {
		t.Errorf("coverage counts %d guides of %d", guides, len(tours))
	}
}
