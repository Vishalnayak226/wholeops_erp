package engines

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"wholeops_erp/db"
)

// 556.5: a rule the user writes fills a property on every item, keeps what a
// person typed, never goes round in a circle, and can be undone.

type vrWorld struct {
	t              *testing.T
	tenant, schema string
	insert         func(id, doctype, status string, data map[string]interface{})
}

func vrSetup(t *testing.T) vrWorld {
	tenant, schema, insert := stage135Tenant(t)
	w := vrWorld{t, tenant, schema, insert}
	w.ownersAreUsers()
	for code, label := range map[string]string{"vr_band": "Price band", "vr_fit": "Fit for", "vr_full": "Full line"} {
		insert(code, "ProductAttributeDef", "Active", map[string]interface{}{"code": code, "label": label, "value_type": "Text"})
	}
	w.item("VR-RING", "Rings", 400)
	w.item("VR-NECK", "Necklaces", 1500)
	w.item("VR-TYPED", "Rings", 900)
	return w
}

// ownersAreUsers adds the rule the first client's database has and a newer
// client's has not: created_by names one of its users.
func (w vrWorld) ownersAreUsers() {
	w.t.Helper()
	for _, id := range []string{"system", "owner", "second", "asha", "import"} {
		w.exec(`INSERT INTO $S.users (id, username, password_hash, email, role, status) VALUES ($1::text, $1::text, '-', $1::text || '@example.com', 'Super Admin', 'Inactive') ON CONFLICT DO NOTHING`, id)
	}
	w.exec(`ALTER TABLE $S.documents ADD CONSTRAINT documents_created_by_fkey FOREIGN KEY (created_by) REFERENCES $S.users(id)`)
}

func (w vrWorld) item(code, category string, mrp float64) {
	w.insert(code, "Item", "Active", map[string]interface{}{"code": code, "name": strings.ToLower(code), "category": category, "mrp": mrp, "sale_price": mrp, "hsn_code": "7113", "tax_treatment": "Taxable", "gst_rate": 3.0})
}

func (w vrWorld) typed(item, property, value string) {
	id := attributeValueID(item, property, "", "")
	w.insert(id, "ProductAttributeValue", "Active", map[string]interface{}{"id": id, "code": id, "item": item, "attribute": property, "value": value, "status": "Active"})
}

func (w vrWorld) save(r ValueRule) *ValueRule {
	w.t.Helper()
	saved, err := SaveValueRule(w.tenant, "owner", "Super Admin", r)
	if err != nil {
		w.t.Fatalf("save %q: %v", r.Name, err)
	}
	return saved
}

// run does what the job does, without the queue.
func (w vrWorld) run(jobID string, payload map[string]interface{}) ValueRuleRun {
	w.t.Helper()
	p := map[string]interface{}{"tenant_id": w.tenant, "user_id": "owner", "role": "Super Admin"}
	for k, v := range payload {
		p[k] = v
	}
	out, err := runValueRuleJob(context.Background(), w.schema, Job{ID: jobID, Payload: p})
	if err != nil {
		w.t.Fatal(err)
	}
	n := func(k string) int { f, _ := out[k].(float64); return int(f) }
	run := ValueRuleRun{Items: n("items"), Changed: n("changed"), Kept: n("kept"), Failed: n("failed")}
	for _, p := range out["problems"].([]interface{}) {
		m := p.(map[string]interface{})
		run.Problems = append(run.Problems, ValueRuleFailed{Item: strField(m, "item"), Rule: strField(m, "rule"), Reason: strField(m, "reason")})
	}
	return run
}

func (w vrWorld) value(item, property string) string {
	w.t.Helper()
	var v string
	_ = db.DB.QueryRow(`SELECT data->>'value' FROM `+w.schema+`.documents WHERE id = $1`, attributeValueID(item, property, "", "")).Scan(&v)
	return v
}

func (w vrWorld) field(id, field string) string {
	w.t.Helper()
	var v string
	_ = db.DB.QueryRow(`SELECT COALESCE(data->>$2, '') FROM `+w.schema+`.documents WHERE id = $1`, id, field).Scan(&v)
	return v
}

func (w vrWorld) exec(q string, args ...interface{}) {
	w.t.Helper()
	if _, err := db.DB.Exec(strings.ReplaceAll(q, "$S", w.schema), args...); err != nil {
		w.t.Fatal(err)
	}
}

func (w vrWorld) want(what, got, want string) {
	w.t.Helper()
	if got != want {
		w.t.Errorf("%s = %q, want %q", what, got, want)
	}
}

func TestValueRuleFillsKeepsTypedAndUndoes(t *testing.T) {
	w := vrSetup(t)
	w.typed("VR-TYPED", "vr_band", "My own words")
	rule := w.save(ValueRule{Name: "Band", Target: "property:vr_band", Formula: `IF mrp < 1000 THEN "Under 1000" ELSE "1000 and up"`, Condition: `category = "Rings"`})
	w.want("label", rule.TargetLabel, "Price band")

	check, err := CheckValueRule(w.tenant, "Super Admin", *rule, "")
	if err != nil || check.Problem != nil || check.Matched != 2 {
		t.Fatalf("the preview should find the two rings: %+v %v", check, err)
	}
	w.want("nothing is written by a preview", w.value("VR-RING", "vr_band"), "")

	run := w.run("j1", map[string]interface{}{"rule": rule.Code})
	if run.Items != 3 || run.Changed != 1 || run.Kept != 1 || run.Failed != 0 {
		t.Fatalf("first run: %+v", run)
	}
	w.want("filled", w.value("VR-RING", "vr_band"), "Under 1000")
	w.want("not a ring", w.value("VR-NECK", "vr_band"), "")
	w.want("typed value stays", w.value("VR-TYPED", "vr_band"), "My own words")

	if run := w.run("j2", map[string]interface{}{"rule": rule.Code}); run.Changed != 0 {
		t.Errorf("a second run should write nothing: %+v", run)
	}

	// Its own value follows the item; it is taken back when the rule no longer
	// covers the item.
	w.exec(`UPDATE $S.documents SET data = data || '{"mrp":2000}' WHERE id = 'VR-RING'`)
	w.run("j3", map[string]interface{}{"rule": rule.Code})
	w.want("follows the price", w.value("VR-RING", "vr_band"), "1000 and up")
	w.exec(`UPDATE $S.documents SET data = data || '{"category":"Pendants"}' WHERE id = 'VR-RING'`)
	w.run("j4", map[string]interface{}{"rule": rule.Code})
	w.want("taken back", w.value("VR-RING", "vr_band"), "")
	w.exec(`UPDATE $S.documents SET data = data || '{"category":"Rings"}' WHERE id = 'VR-RING'`)
	w.run("j5", map[string]interface{}{"rule": rule.Code})

	// Replace writes over the typed one; Undo brings it back and turns the rule off.
	rule.WriteMode = RuleReplace
	rule = w.save(*rule)
	w.run("j6", map[string]interface{}{"rule": rule.Code})
	w.want("replaced", w.value("VR-TYPED", "vr_band"), "Under 1000")
	if _, err := StartValueRuleUndo(context.Background(), w.tenant, "owner", "Super Admin", rule.Code); err != nil {
		t.Fatal(err)
	}
	rules, err := ListValueRules(w.tenant, "Super Admin", "owner")
	if err != nil || len(rules) != 1 || rules[0].Status != "Inactive" || rules[0].Undoable != 2 {
		t.Fatalf("after Undo the rule is off and 2 values wait to go back: %+v %v", rules, err)
	}
	if run := w.run("j7", map[string]interface{}{"rule": rule.Code, "undo": true}); run.Changed != 2 || run.Failed != 0 {
		t.Fatalf("undo: %+v", run)
	}
	w.want("typed value back", w.value("VR-TYPED", "vr_band"), "My own words")
	w.want("empty again", w.value("VR-RING", "vr_band"), "")
}

func TestValueRuleChangesPricesOnce(t *testing.T) {
	w := vrSetup(t)
	up := ValueRule{Name: "10% up", Target: "item:mrp", Formula: `round(mrp * 1.1, 0)`, WriteMode: RuleReplace, RunMode: RuleOnChange}
	if _, err := SaveValueRule(w.tenant, "owner", "Super Admin", up); err == nil || !strings.Contains(err.Error(), "again every time") {
		t.Fatalf("a price rule that feeds itself must not run by itself: %v", err)
	}
	up.RunMode = RuleByHand
	rule := w.save(up)

	// The same job picked up again after a stop raises nothing twice.
	var job string
	if err := db.DB.QueryRow(`INSERT INTO ` + w.schema + `.async_jobs (id, job_type, payload, status) VALUES ('vr-price-job', 'pim_value_rules', '{}', 'Running') RETURNING id`).Scan(&job); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		w.run(job, map[string]interface{}{"rule": rule.Code})
		w.want(fmt.Sprintf("run %d of one job", i+1), w.field("VR-RING", "mrp"), "440")
	}
	// Pressing Run again is a new job, and a second rise.
	w.exec(`UPDATE $S.async_jobs SET id = 'vr-old-job'`)
	w.run("", map[string]interface{}{"rule": rule.Code})
	w.want("a second press", w.field("VR-RING", "mrp"), "484")
	w.run("", map[string]interface{}{"rule": rule.Code, "undo": true})
	w.want("undo takes back the last press", w.field("VR-RING", "mrp"), "440")
	// "All rules" never repeats a one-time change.
	if rules, _, err := runnableRules(w.tenant, w.schema, "", false); err != nil || len(rules) != 0 {
		t.Errorf("run all would repeat a one-time rule: %v %v", rules, err)
	}

	// A price someone changed after the run is theirs: Undo leaves it.
	w.run("", map[string]interface{}{"rule": rule.Code})
	w.exec(`UPDATE $S.documents SET data = data || '{"mrp":777}' WHERE id = 'VR-RING'`)
	if run := w.run("", map[string]interface{}{"rule": rule.Code, "undo": true}); run.Kept != 1 {
		t.Errorf("one price was changed since: %+v", run)
	}
	w.want("their own price", w.field("VR-RING", "mrp"), "777")

	// A wrong result names its item and the rest go on.
	bad := w.save(ValueRule{Name: "Below zero", Target: "item:sale_price", Formula: `sale_price - 1000`, WriteMode: RuleReplace, RunMode: RuleByHand})
	if run := w.run("", map[string]interface{}{"rule": bad.Code}); run.Failed != 2 || run.Changed != 1 || !strings.Contains(run.Problems[0].Reason, "less than zero") {
		t.Errorf("two items would go below zero: %+v", run)
	}
	w.want("the good one is done", w.field("VR-NECK", "sale_price"), "500")
}

func TestValueRulesInOrderAndNeverInACircle(t *testing.T) {
	w := vrSetup(t)
	// Written in the wrong order on purpose: Full line reads what Fit for fills.
	w.save(ValueRule{Name: "Full line", Target: "property:vr_full", Formula: `[Fit for] & " / " & category`, Sequence: 1})
	fit := w.save(ValueRule{Name: "Fit", Target: "property:vr_fit", Formula: `switch(category, "Rings", "Finger", "Neck")`, Sequence: 2})
	w.run("", nil)
	w.want("the second reads the first in one run", w.value("VR-RING", "vr_full"), "Finger / Rings")

	_, err := SaveValueRule(w.tenant, "owner", "Super Admin", ValueRule{Code: fit.Code, Name: "Fit", Target: "property:vr_fit", Formula: `vr_full & "!"`})
	if err == nil || !strings.Contains(err.Error(), "change each other for ever") {
		t.Errorf("two rules feeding each other must be refused: %v", err)
	}
	if _, err := SaveValueRule(w.tenant, "owner", "Super Admin", ValueRule{Code: fit.Code, Name: "Fit", Target: "property:vr_fit", Formula: `vr_full & "!"`, RunMode: RuleByHand}); err != nil {
		t.Errorf("by hand it is the person's own choice: %v", err)
	}
}

func TestValueRuleRefusals(t *testing.T) {
	w := vrSetup(t)
	save := func(role string, r ValueRule) error {
		_, err := SaveValueRule(w.tenant, "someone", role, r)
		return err
	}
	for _, c := range []struct {
		name, role, says string
		rule             ValueRule
	}{
		{"unknown name", "Super Admin", "Did you mean category?", ValueRule{Name: "x", Target: "property:vr_band", Formula: `categry`}},
		{"no name", "Super Admin", "Name the rule", ValueRule{Target: "property:vr_band", Formula: `category`}},
		{"a tax field", "Super Admin", "Choose what this rule fills", ValueRule{Name: "x", Target: "item:gst_rate", Formula: `18`}},
		{"a code", "Super Admin", "Choose what this rule fills", ValueRule{Name: "x", Target: "item:code", Formula: `"A"`}},
		{"an unclosed text", "Super Admin", "not closed", ValueRule{Name: "x", Target: "property:vr_band", Formula: `"Rings`}},
		{"a role that may not change it", "Cashier", "may not change", ValueRule{Name: "x", Target: "property:vr_band", Formula: `category`}},
	} {
		if err := save(c.role, c.rule); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: want %q, got %v", c.name, c.says, err)
		}
	}

	// A field hidden from a role is not there for its rules either.
	w.exec(`INSERT INTO $S.field_permissions (role, doctype_name, fieldname, allow_read, allow_write) VALUES ('Store Manager', 'Item', 'standard_cost', FALSE, FALSE)`)
	hidden := ValueRule{Name: "peek", Target: "property:vr_band", Formula: `standard_cost`}
	if check, err := CheckValueRule(w.tenant, "Store Manager", hidden, ""); err != nil || check.Problem == nil || len(check.Rows) != 0 {
		t.Errorf("a hidden cost was read through a rule: %+v %v", check, err)
	}
	if err := save("Store Manager", hidden); err == nil {
		t.Error("a rule on a hidden cost was saved")
	}
	// The general document save is not a way around any of this.
	if err := ValidateDocument(w.tenant, PIMValueRuleDoctype, map[string]interface{}{"code": "X", "name": "x", "target": "item:gst_rate", "formula": "18", "write_mode": RuleReplace, "run_mode": RuleOnChange, "status": "Active"}); err == nil {
		t.Error("the general save took a rule")
	}
}

func TestValueRuleWebsiteTextIsApprovedOnce(t *testing.T) {
	w := vrSetup(t)
	w.exec(`INSERT INTO $S.approval_rules (doctype, min_amount, required_role) SELECT 'ProductContent', 0, 'Super Admin' WHERE NOT EXISTS (SELECT 1 FROM $S.approval_rules WHERE doctype = 'ProductContent')`)
	content := func(item, status, title string) {
		id := ruleContentID(item)
		w.insert(id, "ProductContent", status, map[string]interface{}{"id": id, "code": id, "product_id": item, "language": "en", "title": title, "owner": "asha", "status": status})
	}
	content("VR-NECK", "Draft", "Being written")
	content("VR-TYPED", "Pending Approval", "Waiting")

	rule, err := SaveValueRule(w.tenant, "asha", "Store Manager", ValueRule{Name: "Title", Target: "content:title", Formula: `title(name)`, WriteMode: RuleReplace})
	if err != nil {
		t.Fatal(err)
	}
	w.want("a store manager's rule waits", rule.Status, "Pending Approval")
	if _, err := StartValueRuleRun(context.Background(), w.tenant, "asha", "Store Manager", rule.Code); err == nil {
		t.Error("a waiting rule ran")
	}
	if err := ApproveValueRule(w.tenant, "asha", "Store Manager", rule.Code); err == nil {
		t.Error("the writer approved their own rule")
	}
	if err := ApproveValueRule(w.tenant, "owner", "Super Admin", rule.Code); err != nil {
		t.Fatal(err)
	}
	run := w.run("", map[string]interface{}{"rule": rule.Code})
	if run.Changed != 2 || run.Failed != 1 || run.Problems[0].Item != "VR-TYPED" {
		t.Fatalf("one text waits for its approver, the rest are written: %+v", run)
	}
	state := func(item string) string {
		var s string
		_ = db.DB.QueryRow(`SELECT status || ': ' || (data->>'title') FROM `+w.schema+`.documents WHERE id = $1`, ruleContentID(item)).Scan(&s)
		return s
	}
	w.want("new text is approved with the rule", state("VR-RING"), "Approved: Vr-Ring")
	w.want("a draft stays a draft", state("VR-NECK"), "Draft: Vr-Neck")
	w.want("one waiting is not touched", state("VR-TYPED"), "Pending Approval: Waiting")
	var versions int
	if err := db.DB.QueryRow(`SELECT count(*) FROM `+w.schema+`.product_content_versions WHERE content_id = $1`, ruleContentID("VR-RING")).Scan(&versions); err != nil || versions != 1 {
		t.Errorf("an approved text keeps its version: %d %v", versions, err)
	}

	// A changed rule waits again.
	rule.Formula = `upper(name)`
	if rule, err = SaveValueRule(w.tenant, "asha", "Store Manager", *rule); err != nil || rule.Status != "Pending Approval" {
		t.Errorf("a changed rule needs a new approval: %+v %v", rule, err)
	}

	// Any other web text first: the item keeps the name its page shows now.
	w.item("VR-BARE", "Rings", 700)
	seo := w.save(ValueRule{Name: "SEO", Target: "content:seo_title", Formula: `title(name) & " online"`})
	if err := ApproveValueRule(w.tenant, "second", "Super Admin", seo.Code); err != nil {
		t.Fatal(err)
	}
	if run := w.run("", map[string]interface{}{"rule": seo.Code}); run.Failed != 1 { // VR-TYPED still waits
		t.Fatalf("an item with no web text: %+v", run)
	}
	w.want("its title", state("VR-BARE"), "Approved: vr-bare")
	w.want("its SEO title", w.field(ruleContentID("VR-BARE"), "seo_title"), "Vr-Bare online")
}

func TestValueRulesRunWhenAnItemChanges(t *testing.T) {
	w := vrSetup(t)
	w.save(ValueRule{Name: "Fit", Target: "property:vr_fit", Formula: `switch(category, "Rings", "Finger", "Neck")`})
	w.save(ValueRule{Name: "Sale", Target: "item:sale_price", Formula: `mrp - 50`, WriteMode: RuleReplace})
	var reader changeReader
	for _, r := range changeReaders {
		if r.name == "pim_value_rules" {
			reader = r
		}
	}
	look := func() {
		t.Helper()
		if err := readChangesFor(context.Background(), w.tenant, w.schema, reader); err != nil {
			t.Fatal(err)
		}
	}
	look()
	w.want("filled by itself", w.value("VR-RING", "vr_fit"), "Finger")
	w.want("price by itself", w.field("VR-RING", "sale_price"), "350")

	// Its own writes settle: nothing is written again.
	stamp := func() (s string) {
		_ = db.DB.QueryRow(`SELECT count(*)::text FROM ` + w.schema + `.audit_logs WHERE entity_type IN ('Item', 'ProductAttributeValue')`).Scan(&s)
		return
	}
	before := stamp()
	look()
	look()
	w.want("settled", stamp(), before)

	// A new item, an item changed on any screen, and a typed value.
	w.item("VR-NEW", "Necklaces", 800)
	w.exec(`UPDATE $S.documents SET data = data || '{"category":"Necklaces","mrp":500}' WHERE id = 'VR-RING'`)
	w.exec(`UPDATE $S.documents SET data = data || '{"value":"Both"}' WHERE id = $1`, attributeValueID("VR-TYPED", "vr_fit", "", ""))
	look()
	w.want("a new item", w.value("VR-NEW", "vr_fit"), "Neck")
	w.want("a changed item", w.value("VR-RING", "vr_fit"), "Neck")
	w.want("its price", w.field("VR-RING", "sale_price"), "450")
	w.want("typed over the rule", w.value("VR-TYPED", "vr_fit"), "Both")

	// With every rule off nothing is read for this client.
	w.exec(`UPDATE $S.documents SET status = 'Inactive' WHERE doctype = 'PIMValueRule'`)
	look()
	var cursors int
	if _ = db.DB.QueryRow(`SELECT count(*) FROM ` + w.schema + `.change_cursors`).Scan(&cursors); cursors != 0 {
		t.Error("the reader kept its place with nothing to read for")
	}
}

// The owner's number is 20,000 items. The suite runs 2,000; set
// VALUE_RULE_ITEMS=20000 for the whole size.
func TestValueRulesOverACatalogue(t *testing.T) {
	w := vrSetup(t)
	n, _ := strconv.Atoi(os.Getenv("VALUE_RULE_ITEMS"))
	if n == 0 {
		n = 2000
	}
	w.exec(`INSERT INTO $S.documents (id, doctype, status, created_by, data)
		SELECT 'VRC-' || lpad(g::text, 6, '0'), 'Item', 'Active', 'system', jsonb_build_object('code', 'VRC-' || lpad(g::text, 6, '0'), 'name', 'piece ' || g,
		       'category', CASE WHEN g % 2 = 0 THEN 'Rings' ELSE 'Necklaces' END, 'mrp', 100 + g, 'sale_price', 100 + g, 'hsn_code', '7113', 'tax_treatment', 'Taxable', 'gst_rate', 3)
		  FROM generate_series(1, $1::int) g`, n)
	prop := w.save(ValueRule{Name: "Fit", Target: "property:vr_fit", Formula: `switch(category, "Rings", "Finger", "Neck")`})
	text := w.save(ValueRule{Name: "Title", Target: "content:title", Formula: `title(name) & " for " & vr_fit`})
	// Website text needs a second person's yes, once, on the rule.
	if err := ApproveValueRule(w.tenant, "second", "Super Admin", text.Code); err != nil {
		t.Fatal(err)
	}
	price := w.save(ValueRule{Name: "MRP", Target: "item:mrp", Formula: `roundup(mrp * 1.05, 10) - 1`, WriteMode: RuleReplace, RunMode: RuleByHand})
	for _, r := range []*ValueRule{prop, text, price} {
		start := time.Now()
		run := w.run("", map[string]interface{}{"rule": r.Code})
		took := time.Since(start)
		t.Logf("%-6s %d items in %s (%.0f a second)", r.Name, run.Items, took.Round(time.Millisecond), float64(run.Items)/took.Seconds())
		if run.Failed != 0 || run.Changed < n {
			t.Fatalf("%s: %+v", r.Name, run)
		}
	}
	w.want("title", w.field(ruleContentID("VRC-000002"), "title"), "Piece 2 for Finger")
	w.want("price", w.field("VRC-000002", "mrp"), "109")
	start := time.Now()
	if run := w.run("", map[string]interface{}{"rule": price.Code, "undo": true}); run.Changed < n || run.Failed != 0 {
		t.Fatalf("undo: %+v", run)
	}
	t.Logf("undo   in %s", time.Since(start).Round(time.Millisecond))
	w.want("price back", w.field("VRC-000002", "mrp"), "102")
}
