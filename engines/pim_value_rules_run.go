// engines: runs PIM value rules over items, for one press or after a change.

package engines

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"wholeops_erp/db"

	"github.com/lib/pq"
)

// A run takes the items in batches, works every rule out in memory, and
// writes only what differs, one transaction a batch. An item one rule cannot
// do is named with the reason and the rest go on.

const (
	valueRuleJob   = "pim_value_rules"
	ruleBatch      = 500
	ruleItemBatch  = 100 // item documents saved together
	ruleProblemCap = 200

	// ruleActor is who the history names when a rule runs by itself.
	ruleActor = "Value rule"
)

func init() {
	RegisterJobHandler(valueRuleJob, runValueRuleJob)
	SetJobMaxRuntime(valueRuleJob, 2*time.Hour)
	RegisterUserTask(valueRuleJob, "Fill values", "pim")
	changeReaders = append(changeReaders, changeReader{name: "pim_value_rules", wants: ruleReaderWants, take: runRulesOnChanges})
}

// ValueRuleRun is what a run did.
type ValueRuleRun struct {
	Items    int               `json:"items"`
	Changed  int               `json:"changed"` // values written
	Kept     int               `json:"kept"`    // typed values left alone
	Failed   int               `json:"failed"`
	Problems []ValueRuleFailed `json:"problems"`

	changedBy, failedBy map[string]int // the same, by rule
}

func newValueRuleRun() *ValueRuleRun {
	return &ValueRuleRun{Problems: []ValueRuleFailed{}, changedBy: map[string]int{}, failedBy: map[string]int{}}
}

// ValueRuleFailed is one item a rule could not do.
type ValueRuleFailed struct {
	Item   string `json:"item"`
	Rule   string `json:"rule"`
	Reason string `json:"reason"`
}

func (run *ValueRuleRun) fail(item string, r *compiledRule, reason string) {
	run.Failed++
	run.failedBy[r.Code]++
	if len(run.Problems) < ruleProblemCap {
		run.Problems = append(run.Problems, ValueRuleFailed{Item: item, Rule: r.Name, Reason: reason})
	}
}

// StartValueRuleRun queues a run over every item: one rule, or all active
// ones when code is empty.
func StartValueRuleRun(ctx context.Context, tenantID, userID, role, code string) (string, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return "", err
	}
	rules, problems, err := runnableRules(tenantID, schema, code, false)
	if err != nil {
		return "", err
	}
	if len(rules) == 0 {
		if len(problems) > 0 {
			return "", &ValidationError{Code: "GLOBAL-0019", Message: problems[0].Reason}
		}
		return "", &ValidationError{Code: "GLOBAL-0019", Message: "there is no active rule to run"}
	}
	for _, r := range rules {
		if err := ruleMayWrite(tenantID, schema, role, r); err != nil {
			return "", err
		}
	}
	label := "Fill values: all rules"
	if code != "" {
		label = "Fill values: " + rules[0].Name
	}
	id, err := EnqueueUserTask(ctx, tenantID, valueRuleJob, label, map[string]interface{}{"rule": code, "user_id": userID, "role": role}, "")
	if err == nil {
		WakeJobRunner(schema)
	}
	return id, err
}

// StartValueRuleUndo queues putting back what a rule replaced. A rule that
// runs by itself is turned off first, or it would fill the values again.
func StartValueRuleUndo(ctx context.Context, tenantID, userID, role, code string) (string, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return "", err
	}
	r, err := undoableRule(tenantID, schema, code)
	if err != nil {
		return "", err
	}
	if err := ruleMayWrite(tenantID, schema, role, r); err != nil {
		return "", err
	}
	if r.RunMode == RuleOnChange && r.Status != "Inactive" {
		if _, err := execAsActor(userID, fmt.Sprintf(`UPDATE %s.documents SET data = data || '{"status":"Inactive"}'::jsonb, status = 'Inactive', updated_at = CURRENT_TIMESTAMP
			WHERE id = $1 AND doctype = $2`, schema), code, PIMValueRuleDoctype); err != nil {
			return "", err
		}
	}
	id, err := EnqueueUserTask(ctx, tenantID, valueRuleJob, "Undo: "+r.Name, map[string]interface{}{"rule": code, "user_id": userID, "role": role, "undo": true}, "")
	if err == nil {
		WakeJobRunner(schema)
	}
	return id, err
}

// undoableRule reads a rule whose formula no longer matters.
func undoableRule(tenantID, schema, code string) (*compiledRule, error) {
	all, err := readValueRules(schema, false)
	if err != nil {
		return nil, err
	}
	catalog, err := loadRuleCatalog(tenantID, "Super Admin")
	if err != nil {
		return nil, err
	}
	for _, r := range all {
		if r.Code != code {
			continue
		}
		r.Formula, r.Condition = `""`, ""
		c, problem := compileRule(catalog, r)
		if problem != nil {
			return nil, problem
		}
		return c, nil
	}
	return nil, &ValidationError{Code: "GLOBAL-0004", Message: "this rule no longer exists"}
}

// undoRule puts back what the rule's last run replaced, unless someone has
// changed the value since.
func undoRule(ctx context.Context, schema, tenantID, userID, role, code, jobID string) (*ValueRuleRun, error) {
	r, err := undoableRule(tenantID, schema, code)
	if err != nil {
		return nil, err
	}
	var total int
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT count(*) FROM %s.pim_rule_values WHERE rule = $1 AND target = $2`, schema), code, r.Target).Scan(&total); err != nil {
		return nil, err
	}
	run := newValueRuleRun()
	for last := ""; ; {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		var ids []string
		err := scanRows(db.DB, fmt.Sprintf(`SELECT item_code FROM %s.pim_rule_values WHERE rule = $1 AND target = $2 AND item_code > $3 ORDER BY item_code LIMIT %d`, schema, ruleBatch), func(scan func(...interface{}) error) error {
			var id string
			err := scan(&id)
			ids = append(ids, id)
			return err
		}, code, r.Target, last)
		if err != nil {
			return nil, err
		}
		if len(ids) == 0 {
			break
		}
		world, err := loadRuleItems(tenantID, schema, ids, []*compiledRule{r})
		if err != nil {
			return nil, err
		}
		w := ruleWrites{world: world, run: run, userID: userID, role: role, undo: true}
		for _, it := range world.items {
			run.Items++
			mark, held := it.written[r.Target], it.now(r)
			if !sameRuleValue(held, mark.value) {
				run.Kept++
				continue
			}
			it.put(r, mark.before)
			w.add(ruleWrite{it: it, r: r, value: mark.before, before: held, differs: !sameRuleValue(held, mark.before)})
		}
		if err := w.save(); err != nil {
			return nil, err
		}
		last = ids[len(ids)-1]
		_ = ReportJobProgress(schema, jobID, int64(run.Items), int64(total))
	}
	return run, nil
}

// runnableRules compiles the rules that may run. A rule a person presses Run
// on may be one that only runs by hand; a change runs only the others.
func runnableRules(tenantID, schema, code string, onChange bool) ([]*compiledRule, []ValueRuleFailed, error) {
	all, err := readValueRules(schema, true)
	if err != nil || len(all) == 0 {
		return nil, nil, err
	}
	// What each rule may read was settled when it was saved, by its writer.
	catalog, err := loadRuleCatalog(tenantID, "Super Admin")
	if err != nil {
		return nil, nil, err
	}
	gated, err := IsApprovalGated(tenantID, "ProductContent")
	if err != nil {
		return nil, nil, err
	}
	var out []*compiledRule
	var problems []ValueRuleFailed
	for _, r := range all {
		if code != "" && r.Code != code {
			continue
		}
		if code == "" && r.RunMode == RuleByHand {
			continue // "all rules" never repeats a one-time change
		}
		if onChange && r.RunMode != RuleOnChange {
			continue
		}
		compiled, problem := compileRule(catalog, r)
		if problem != nil { // a property it uses was deleted or switched off
			problems = append(problems, ValueRuleFailed{Rule: r.Name, Reason: fmt.Sprintf("%s: %s", r.Name, problem.Message)})
			continue
		}
		if compiled.kind == ruleContentTarget && gated && r.ApprovedBy == "" {
			problems = append(problems, ValueRuleFailed{Rule: r.Name, Reason: r.Name + " waits for approval"})
			continue
		}
		out = append(out, compiled)
	}
	out, _ = orderRules(out)
	return out, problems, nil
}

func runValueRuleJob(ctx context.Context, schema string, job Job) (map[string]interface{}, error) {
	tenantID, userID, role, code := strField(job.Payload, "tenant_id"), strField(job.Payload, "user_id"), strField(job.Payload, "role"), strField(job.Payload, "rule")
	if undo, _ := job.Payload["undo"].(bool); undo {
		run, err := undoRule(ctx, schema, tenantID, userID, role, code, job.ID)
		if err != nil {
			return nil, err
		}
		LogAuditEvent(tenantID, userID, "PIM_VALUE_RULE_UNDONE", "SUCCESS", fmt.Sprintf("%s: %d values put back, %d changed since", code, run.Changed, run.Kept))
		return run.result(), nil
	}
	rules, problems, err := runnableRules(tenantID, schema, code, false)
	if err != nil {
		return nil, err
	}
	run := newValueRuleRun()
	run.Problems, run.Failed = append(run.Problems, problems...), len(problems)
	var total int
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT count(*) FROM %s.documents WHERE doctype = 'Item' AND deleted_at IS NULL AND status <> 'Inactive'`, schema)).Scan(&total); err != nil {
		return nil, err
	}
	for last := ""; ; {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		var ids []string
		err := scanRows(db.DB, fmt.Sprintf(`SELECT id FROM %s.documents WHERE doctype = 'Item' AND deleted_at IS NULL AND status <> 'Inactive' AND id > $1 ORDER BY id LIMIT %d`, schema, ruleBatch), func(scan func(...interface{}) error) error {
			var id string
			err := scan(&id)
			ids = append(ids, id)
			return err
		}, last)
		if err != nil {
			return nil, err
		}
		if len(ids) == 0 {
			break
		}
		if err := runRulesOn(tenantID, schema, userID, role, rules, ids, job.ID, run); err != nil {
			return nil, err
		}
		last = ids[len(ids)-1]
		_ = ReportJobProgress(schema, job.ID, int64(run.Items), int64(total))
	}
	noteRuleRun(schema, userID, rules, run)
	LogAuditEvent(tenantID, userID, "PIM_VALUE_RULES_RUN", "SUCCESS", fmt.Sprintf("%d items, %d values written, %d failed", run.Items, run.Changed, run.Failed))
	return run.result(), nil
}

// result is the run as the job keeps it, for the screen.
func (run *ValueRuleRun) result() map[string]interface{} {
	out := map[string]interface{}{}
	body, _ := json.Marshal(run)
	_ = json.Unmarshal(body, &out)
	return out
}

// noteRuleRun puts the result on the rules, for the list.
func noteRuleRun(schema, actor string, rules []*compiledRule, run *ValueRuleRun) {
	var codes, results []string
	for _, r := range rules {
		text := fmt.Sprintf("%d filled", run.changedBy[r.Code])
		if n := run.failedBy[r.Code]; n > 0 {
			text += fmt.Sprintf(" · %d not done", n)
		}
		codes, results = append(codes, r.Code), append(results, text)
	}
	_, _ = execAsActor(actor, fmt.Sprintf(`
		UPDATE %s.documents d SET data = d.data || jsonb_build_object('last_run_at', $1::text, 'last_result', u.result)
		  FROM unnest($3::text[], $4::text[]) AS u(code, result) WHERE d.doctype = $2 AND d.id = u.code`, schema),
		time.Now().UTC().Format(time.RFC3339), PIMValueRuleDoctype, pq.Array(codes), pq.Array(results))
}

// ---- after a change ----------------------------------------------------------

func ruleReaderWants(schema string) ([]string, error) {
	var any bool
	err := db.DB.QueryRow(fmt.Sprintf(`SELECT EXISTS(SELECT 1 FROM %s.documents WHERE doctype = $1 AND deleted_at IS NULL AND status = 'Active' AND data->>'run_mode' = $2)`, schema),
		PIMValueRuleDoctype, RuleOnChange).Scan(&any)
	if err != nil || !any {
		return nil, err
	}
	return []string{"Item", "ProductAttributeValue", "ProductContent", "ProductFamily"}, nil
}

// runRulesOnChanges runs the rules on the items behind a page of changes.
func runRulesOnChanges(ctx context.Context, tenantID, schema string, changes []changedDoc) error {
	rules, _, err := runnableRules(tenantID, schema, "", true)
	if err != nil || len(rules) == 0 {
		return err
	}
	var ids, parents, written []string
	seen := map[string]bool{}
	want := func(id string) {
		if id != "" && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	for _, c := range changes {
		switch c.Doctype {
		case "Item":
			want(c.ID)
			parents = append(parents, c.ID)
		case "ProductFamily":
			parents = append(parents, c.ID)
		default:
			written = append(written, c.ID)
		}
	}
	// A value a rule just wrote is not a change to act on again.
	own := map[string]bool{}
	if len(written) > 0 {
		err := scanRows(db.DB, fmt.Sprintf(`
			SELECT d.id FROM %s.documents d JOIN %s.pim_rule_values v
			    ON v.item_code = COALESCE(d.data->>'item', d.data->>'product_id')
			   AND v.target = 'property:' || (d.data->>'attribute') AND v.value = COALESCE(d.data->>'value', '')
			 WHERE d.id = ANY($1)`, schema, schema), func(scan func(...interface{}) error) error {
			var id string
			err := scan(&id)
			own[id] = true
			return err
		}, pq.Array(written))
		if err != nil {
			return err
		}
	}
	for _, c := range changes {
		if (c.Doctype == "ProductAttributeValue" || c.Doctype == "ProductContent") && !own[c.ID] {
			item := firstNonEmpty(strField(c.Data, "item"), strField(c.Data, "product_id"))
			want(item)
			parents = append(parents, item)
		}
	}
	// A variant may read its design's values, so a changed design is read again
	// on each of its variants.
	if len(parents) > 0 {
		err := scanRows(db.DB, fmt.Sprintf(`SELECT id FROM %s.documents WHERE doctype = 'Item' AND deleted_at IS NULL AND (data->>'family' = ANY($1) OR data->>'parent_product_code' = ANY($1))`, schema), func(scan func(...interface{}) error) error {
			var id string
			err := scan(&id)
			want(id)
			return err
		}, pq.Array(parents))
		if err != nil {
			return err
		}
	}
	run := newValueRuleRun()
	for start := 0; start < len(ids); start += ruleBatch {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := runRulesOn(tenantID, schema, ruleActor, "Super Admin", rules, ids[start:min(start+ruleBatch, len(ids))], "", run); err != nil {
			return err
		}
	}
	return nil
}

// ---- one batch ---------------------------------------------------------------

// runRulesOn runs the rules, in order, on a batch of items. A run picked up
// again after a stop names its job: what that job already wrote is left alone,
// so "10% up" is never done twice.
func runRulesOn(tenantID, schema, userID, role string, rules []*compiledRule, ids []string, jobID string, run *ValueRuleRun) error {
	world, err := loadRuleItems(tenantID, schema, ids, rules)
	if err != nil {
		return err
	}
	done := map[string]bool{}
	if jobID != "" {
		err := scanRows(db.DB, fmt.Sprintf(`
			SELECT item_code, target, rule FROM %s.pim_rule_values
			 WHERE item_code = ANY($1) AND written_at >= (SELECT created_at FROM %s.async_jobs WHERE id = $2)`, schema, schema), func(scan func(...interface{}) error) error {
			var item, target, rule string
			err := scan(&item, &target, &rule)
			done[item+"\x00"+target+"\x00"+rule] = true
			return err
		}, pq.Array(ids), jobID)
		if err != nil {
			return err
		}
	}
	w := ruleWrites{world: world, run: run, userID: userID, role: role}
	for _, it := range world.items {
		run.Items++
		started := map[string]string{} // target -> what it held before any rule
		marks := map[string]ruleMarker{}
		last := map[string]*compiledRule{}
		for _, r := range rules {
			if r.RunMode == RuleByHand && done[it.id+"\x00"+r.Target+"\x00"+r.Code] {
				continue
			}
			res := world.apply(it, r)
			if res.problem != "" {
				run.fail(it.id, r, res.problem)
				continue
			}
			if res.kept {
				run.Kept++
			}
			if !res.changes {
				continue
			}
			if _, seen := started[r.Target]; !seen {
				started[r.Target], marks[r.Target] = res.before, it.written[r.Target]
			}
			it.put(r, res.value)
			last[r.Target] = r
		}
		for target, r := range last {
			value, before := it.written[target].value, started[target]
			x := ruleWrite{it: it, r: r, value: value, before: before, differs: !sameRuleValue(value, before)}
			// A rule that keeps itself up to date remembers what was there
			// before it first wrote, not its own last value.
			if m := marks[target]; r.RunMode == RuleOnChange && m.rule == r.Code && sameRuleValue(m.value, before) {
				x.before = m.before
			}
			w.add(x)
		}
	}
	return w.save()
}

// ruleWrite is one value to write.
type ruleWrite struct {
	it      *ruleItem
	r       *compiledRule
	value   string
	before  string // what Undo puts back
	differs bool   // false: only who wrote it changed
}

type ruleWrites struct {
	world        *ruleWorld
	run          *ValueRuleRun
	userID, role string
	values       []ruleWrite
	contents     map[string][]ruleWrite
	items        map[string][]ruleWrite
	order        []string
	undo         bool // putting back: the rule no longer holds these values
}

func (w *ruleWrites) add(x ruleWrite) {
	it := x.it
	switch x.r.kind {
	case rulePropertyTarget:
		w.values = append(w.values, x)
	case ruleContentTarget:
		if w.contents == nil {
			w.contents = map[string][]ruleWrite{}
		}
		w.contents[it.id] = append(w.contents[it.id], x)
	case ruleItemTarget:
		if w.items == nil {
			w.items = map[string][]ruleWrite{}
		}
		if len(w.items[it.id]) == 0 {
			w.order = append(w.order, it.id)
		}
		w.items[it.id] = append(w.items[it.id], x)
	}
}

func (w *ruleWrites) save() error {
	if err := w.saveValues(); err != nil {
		return err
	}
	if err := w.saveContents(); err != nil {
		return err
	}
	return w.saveItems()
}

// count adds what was written to the run, once it is.
func (w *ruleWrites) count(written []ruleWrite, err error) error {
	if err != nil {
		return err
	}
	for _, x := range written {
		if x.differs {
			w.run.Changed++
			w.run.changedBy[x.r.Code]++
		}
	}
	return nil
}

// inTx runs f in one transaction named for the person, or the rule, writing.
func (w *ruleWrites) inTx(f func(tx *sql.Tx) error) error {
	tx, err := db.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := db.SetSearchPath(tx, w.world.schema); err != nil {
		return err
	}
	if err := SetAuditActorTx(tx, w.userID); err != nil {
		return err
	}
	if err := f(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// remember notes what the rules wrote, so it is told from a typed value.
func (w *ruleWrites) remember(tx *sql.Tx, written []ruleWrite) error {
	if len(written) == 0 {
		return nil
	}
	var items, targets, rules, values, before []string
	for _, x := range written {
		items, targets = append(items, x.it.id), append(targets, x.r.Target)
		rules, values, before = append(rules, x.r.Code), append(values, x.value), append(before, x.before)
	}
	if w.undo {
		_, err := tx.Exec(fmt.Sprintf(`DELETE FROM %s.pim_rule_values v USING unnest($1::text[], $2::text[]) AS u(item, target)
			WHERE v.item_code = u.item AND v.target = u.target`, w.world.schema), pq.Array(items), pq.Array(targets))
		return err
	}
	_, err := tx.Exec(fmt.Sprintf(`
		INSERT INTO %s.pim_rule_values (item_code, target, rule, value, before)
		SELECT * FROM unnest($1::text[], $2::text[], $3::text[], $4::text[], $5::text[])
		ON CONFLICT (item_code, target) DO UPDATE SET rule = EXCLUDED.rule, value = EXCLUDED.value, before = EXCLUDED.before, written_at = CURRENT_TIMESTAMP`, w.world.schema),
		pq.Array(items), pq.Array(targets), pq.Array(rules), pq.Array(values), pq.Array(before))
	return err
}

// saveValues writes the PIM properties of the batch together.
func (w *ruleWrites) saveValues() error {
	if len(w.values) == 0 {
		return nil
	}
	guarded := map[string]bool{} // a property with a steward: each write is checked
	var ok []ruleWrite
	var ids, bodies []string
	for _, x := range w.values {
		held, seen := guarded[x.r.key]
		if !seen {
			entry, err := loadStewardshipEntry(w.world.tenantID, x.r.key)
			if err != nil {
				return err
			}
			held = entry != nil
			guarded[x.r.key] = held
		}
		id := attributeValueID(x.it.id, x.r.key, "", "")
		doc := map[string]interface{}{"id": id, "code": id, "item": x.it.id, "attribute": x.r.key, "value": x.value, "status": "Active"}
		StampStewardshipSource("ProductAttributeValue", doc, "ERP", w.userID)
		if held {
			if err := StewardshipGuard(w.world.tenantID, doc); err != nil {
				w.run.fail(x.it.id, x.r, err.Error())
				continue
			}
		}
		if x.value == "" {
			if err := validateBlankedRequiredValue(w.world.tenantID, doc); err != nil {
				w.run.fail(x.it.id, x.r, err.Error())
				continue
			}
		}
		ok = append(ok, x)
		if !x.differs {
			continue
		}
		body, err := json.Marshal(doc)
		if err != nil {
			return err
		}
		ids, bodies = append(ids, id), append(bodies, string(body))
	}
	if len(ok) == 0 {
		return nil
	}
	return w.count(ok, w.inTx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(fmt.Sprintf(`
			INSERT INTO %s.documents AS d (id, doctype, data, status, created_by)
			SELECT u.id, 'ProductAttributeValue', u.body::jsonb, 'Active', %s FROM unnest($1::text[], $2::text[]) AS u(id, body)
			ON CONFLICT (id) DO UPDATE SET data = d.data || EXCLUDED.data, status = 'Active', deleted_at = NULL, updated_at = CURRENT_TIMESTAMP
			 WHERE d.doctype = 'ProductAttributeValue'`, w.world.schema, ownerSQL(w.world.schema, "$3")), pq.Array(ids), pq.Array(bodies), w.userID); err != nil {
			return err
		}
		return w.remember(tx, ok)
	}))
}

// saveContents writes the website text. The rule carries the approval, so a
// new or approved text stays approved; a draft someone is working on stays a
// draft, and one waiting for approval is left to its approver.
func (w *ruleWrites) saveContents() error {
	if len(w.contents) == 0 {
		return nil
	}
	var ok []ruleWrite
	var ids, bodies, states, approved []string
	for _, writes := range w.contents {
		it := writes[0].it
		if it.contents == "Pending Approval" {
			for _, x := range writes {
				w.run.fail(it.id, x.r, "its website text is waiting for approval")
			}
			continue
		}
		id := ruleContentID(it.id)
		status := firstNonEmpty(it.contents, "Approved")
		doc := map[string]interface{}{}
		for k, v := range it.content { // the rules' values are already in it
			doc[k] = v
		}
		doc["id"], doc["code"], doc["product_id"], doc["language"], doc["status"] = id, id, it.id, ruleContentLanguage, status
		if strField(doc, "owner") == "" {
			doc["owner"] = w.userID
		}
		// Website text cannot be saved without a title. An item that has none yet
		// keeps the name the website shows for it now.
		if it.contents == "" && strField(doc, "title") == "" {
			doc["title"] = strField(it.item, "name")
		}
		if err := ValidateDocument(w.world.tenantID, "ProductContent", doc); err != nil {
			for _, x := range writes {
				w.run.fail(it.id, x.r, err.Error())
			}
			continue
		}
		body, err := json.Marshal(doc)
		if err != nil {
			return err
		}
		ids, bodies, states = append(ids, id), append(bodies, string(body)), append(states, status)
		if status == "Approved" {
			approved = append(approved, id)
		}
		ok = append(ok, writes...)
	}
	if len(ids) == 0 {
		return nil
	}
	return w.count(ok, w.inTx(func(tx *sql.Tx) error {
		if _, err := tx.Exec(fmt.Sprintf(`
			INSERT INTO %s.documents AS d (id, doctype, data, status, created_by)
			SELECT u.id, 'ProductContent', u.body::jsonb, u.status, %s FROM unnest($1::text[], $2::text[], $3::text[]) AS u(id, body, status)
			ON CONFLICT (id) DO UPDATE SET data = d.data || EXCLUDED.data, status = EXCLUDED.status, deleted_at = NULL, updated_at = CURRENT_TIMESTAMP
			 WHERE d.doctype = 'ProductContent' AND d.status IS NOT DISTINCT FROM EXCLUDED.status`, w.world.schema, ownerSQL(w.world.schema, "$4")), pq.Array(ids), pq.Array(bodies), pq.Array(states), w.userID); err != nil {
			return err
		}
		if _, err := tx.Exec(fmt.Sprintf(`
			INSERT INTO %s.product_content_versions (content_id, version_no, data, status, saved_by)
			SELECT d.id, COALESCE((SELECT MAX(v.version_no) FROM %s.product_content_versions v WHERE v.content_id = d.id), 0) + 1, d.data, 'Approved', $2
			  FROM %s.documents d WHERE d.id = ANY($1)`, w.world.schema, w.world.schema, w.world.schema), pq.Array(approved), w.userID); err != nil {
			return err
		}
		return w.remember(tx, ok)
	}))
}

// saveItems writes the item's own fields through the same checks a person's
// save has. A batch one item spoils is saved item by item, so only that one is
// left out.
func (w *ruleWrites) saveItems() error {
	for start := 0; start < len(w.order); start += ruleItemBatch {
		ids := w.order[start:min(start+ruleItemBatch, len(w.order))]
		if w.saveItemBatch(ids) == nil {
			continue
		}
		for _, id := range ids {
			if err := w.saveItemBatch([]string{id}); err != nil {
				for _, x := range w.items[id] {
					w.run.fail(id, x.r, strings.TrimPrefix(err.Error(), fmt.Sprintf("document %q: ", id)))
				}
			}
		}
	}
	return nil
}

func (w *ruleWrites) saveItemBatch(ids []string) error {
	changes := map[string]map[string]interface{}{}
	var written []ruleWrite
	for _, id := range ids {
		for _, x := range w.items[id] {
			written = append(written, x)
			if x.differs {
				if changes[id] == nil {
					changes[id] = map[string]interface{}{}
				}
				changes[id][x.r.key] = x.r.stored(x.value)
			}
		}
	}
	remember := func(tx *sql.Tx) error { return w.remember(tx, written) }
	if len(changes) == 0 {
		return w.inTx(remember)
	}
	return w.count(written, updateDocumentsEach(w.world.tenantID, "Item", changes, w.userID, w.role, "Reset to Pending Approval after a value rule", remember))
}
