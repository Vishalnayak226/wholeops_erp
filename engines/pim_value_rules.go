// engines: PIM value rules - formulas people write to fill item properties.

package engines

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"wholeops_erp/db"
	"wholeops_erp/internal/formula"

	"github.com/lib/pq"
)

// 556.5 (owner, 2026-12-16): an item has about ten properties in the ERP and
// fifty to a hundred in PIM. A value rule works one of them out from the
// others:
//
//	Fills      property "Gift tag"
//	Formula    IF category = "Rings" AND weight > 5 THEN "Statement" ELSE "Everyday"
//	Only for   brand = "Aurum"
//
// A rule fills a PIM property, a few fields of the item itself (its name,
// prices, weight), or the website text. Codes, tax, cost and stock are never
// filled by a rule.
//
// This file says what a rule may read and fill, and saves one.
// pim_value_rules_run.go runs them.

const (
	PIMValueRuleDoctype = "PIMValueRule"

	RuleFillEmpty = "Fill empty"
	RuleReplace   = "Replace"

	RuleOnChange = "On every change"
	RuleByHand   = "Only when run"

	ruleWaiting = "Pending Approval"

	// The three kinds of place a rule fills.
	rulePropertyTarget = "property"
	ruleItemTarget     = "item"
	ruleContentTarget  = "content"

	ruleContentLanguage = "en"

	// pimNamePrefix names a property whose code is also an item field's name:
	// color is the item's, pim.color the property (573.6).
	pimNamePrefix = "pim."
)

// ruleItemFields are the item's own fields a rule may fill.
var ruleItemFields = []string{"name", "item_alias", "category", "product_type", "weight", "volume", "sale_price", "mrp", "floor_price", "country_of_origin"}

// ruleContentFields is the website text a rule may fill.
var ruleContentFields = []string{"title", "short_desc", "long_desc", "seo_title", "tags"}

// ValueRule is one rule.
type ValueRule struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	Target     string `json:"target"` // property:<code>, item:<field>, content:<field>
	Formula    string `json:"formula"`
	Condition  string `json:"condition"`
	WriteMode  string `json:"write_mode"`
	RunMode    string `json:"run_mode"`
	Sequence   int    `json:"sequence"`
	Status     string `json:"status"`
	ApprovedBy string `json:"approved_by,omitempty"`
	LastRunAt  string `json:"last_run_at,omitempty"`
	LastResult string `json:"last_result,omitempty"`
	// TargetLabel is the target as people call it; only read.
	TargetLabel string `json:"target_label,omitempty"`
	// MayApprove is whether the person asking may approve it; only read.
	MayApprove bool `json:"may_approve,omitempty"`
	// Undoable is how many values the rule holds now that Undo would put back;
	// only read.
	Undoable  int    `json:"undoable,omitempty"`
	CreatedBy string `json:"-"`
}

// RuleField is one value a formula can read, or a rule can fill.
type RuleField struct {
	Name   string `json:"name"`  // as it is written in a formula
	Label  string `json:"label"` // as people call it
	Group  string `json:"group"`
	Type   string `json:"type"`
	Target string `json:"target,omitempty"` // set when a rule may fill it
	source ruleSource
}

// ruleSource is where a name's value is read.
type ruleSource struct{ kind, key string }

// RuleProblem is one thing wrong with a rule, and where it is.
type RuleProblem struct {
	Part    string `json:"part"` // name, target, formula or condition
	Message string `json:"message"`
	Offset  int    `json:"offset"`
	Length  int    `json:"length"`
}

func (p *RuleProblem) Error() string { return p.Message }

func ruleProblem(part string, err error) *RuleProblem {
	var fe *formula.Error
	if errors.As(err, &fe) {
		return &RuleProblem{Part: part, Message: fe.Message, Offset: fe.Offset, Length: fe.Length}
	}
	return &RuleProblem{Part: part, Message: err.Error()}
}

// ruleCatalog is what one role's rules may read and fill.
type ruleCatalog struct {
	fields  []RuleField
	byName  map[string]ruleSource // lower case
	names   []string
	targets map[string]RuleField
}

// add files a field under its name; the first one with a name keeps it, so an
// item's own field always wins.
func (c *ruleCatalog) add(f RuleField) {
	k := strings.ToLower(f.Name)
	if _, taken := c.byName[k]; taken || f.Name == "" {
		return
	}
	c.byName[k] = f.source
	c.names = append(c.names, f.Name)
	c.fields = append(c.fields, f)
	if f.Target != "" {
		c.targets[f.Target] = f
	}
}

// loadRuleCatalog reads the fields a role may use; a field hidden from the
// role is not there, so a rule cannot be used to read it.
func loadRuleCatalog(tenantID, role string) (*ruleCatalog, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	c := &ruleCatalog{byName: map[string]ruleSource{}, targets: map[string]RuleField{}}

	fields, err := GetDocTypeMeta(tenantID, "Item")
	if err != nil {
		return nil, err
	}
	if fields, err = FilterFieldMetaForRole(tenantID, role, "Item", fields); err != nil {
		return nil, err
	}
	for _, f := range fields {
		if f.Fieldtype == "JSONTable" || f.Fieldtype == "JSONMap" || f.Fieldtype == "JSON" {
			continue
		}
		rf := RuleField{Name: f.Fieldname, Label: f.Label, Group: "Item", Type: f.Fieldtype, source: ruleSource{ruleItemTarget, f.Fieldname}}
		if containsString(ruleItemFields, f.Fieldname) {
			rf.Target = ruleItemTarget + ":" + f.Fieldname
		}
		c.add(rf)
	}

	hiddenValues, err := HiddenFieldsForRole(tenantID, role, "ProductAttributeValue")
	if err != nil {
		return nil, err
	}
	if !containsString(hiddenValues, "value") {
		rows, err := db.DB.Query(fmt.Sprintf(`
			SELECT id, COALESCE(data->>'label', ''), COALESCE(data->>'value_type', '') FROM %s.documents
			 WHERE doctype = 'ProductAttributeDef' AND deleted_at IS NULL AND status <> 'Inactive' ORDER BY 2, 1`, schema))
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var code, label, kind string
			if err := rows.Scan(&code, &label, &kind); err != nil {
				rows.Close()
				return nil, err
			}
			name := code
			if _, taken := c.byName[strings.ToLower(code)]; taken { // the item has a field of this name
				name = pimNamePrefix + code
			}
			c.add(RuleField{Name: name, Label: firstNonEmpty(label, code), Group: "Property", Type: firstNonEmpty(kind, "Data"),
				Target: rulePropertyTarget + ":" + code, source: ruleSource{rulePropertyTarget, code}})
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}

	if m, err := GetDesignMatrix(tenantID); err == nil {
		for _, a := range m.Attributes {
			c.add(RuleField{Name: a.Code, Label: firstNonEmpty(a.Label, a.Code), Group: "Design", Type: "Data", source: ruleSource{"design", strings.ToLower(a.Code)}})
		}
	}

	texts, err := GetDocTypeMeta(tenantID, "ProductContent")
	if err != nil {
		return nil, err
	}
	if texts, err = FilterFieldMetaForRole(tenantID, role, "ProductContent", texts); err != nil {
		return nil, err
	}
	for _, f := range texts {
		if containsString(ruleContentFields, f.Fieldname) {
			c.add(RuleField{Name: f.Fieldname, Label: f.Label, Group: "Website text", Type: f.Fieldtype,
				Target: ruleContentTarget + ":" + f.Fieldname, source: ruleSource{ruleContentTarget, f.Fieldname}})
		}
	}

	c.learnLabels()
	return c, nil
}

// learnLabels lets a name also be written as its label: [Metal purity]. Names
// win.
func (c *ruleCatalog) learnLabels() {
	for _, f := range c.fields {
		if k := strings.ToLower(f.Label); k != "" {
			if _, taken := c.byName[k]; !taken {
				c.byName[k] = f.source
				c.names = append(c.names, f.Label)
			}
		}
	}
}

// RuleHelp is everything the rule page needs to help someone write a rule.
type RuleHelp struct {
	Fields    []RuleField        `json:"fields"`
	Functions []formula.Function `json:"functions"`
	Examples  []RuleExample      `json:"examples"`
}

// RuleExample is a ready rule to start from.
type RuleExample struct {
	Title     string `json:"title"`
	Formula   string `json:"formula"`
	Condition string `json:"condition,omitempty"`
}

var ruleExamples = []RuleExample{
	{Title: "A value by category", Formula: `IF category = "Rings" THEN "Finger" ELSE "Neck"`},
	{Title: "A selling title", Formula: `title(join(" ", product_type, name))`},
	{Title: "Short code to full word", Formula: `switch(product_type, "SS", "Stainless Steel", "GP", "Gold Plated", product_type)`},
	{Title: "Price 10% down, ending in 9", Formula: `roundup(mrp * 0.9, 10) - 1`},
	{Title: "Weight with its unit", Formula: `decimals(weight, 2) & " g"`, Condition: `weight > 0`},
	{Title: "Price band", Formula: `CASE WHEN mrp < 500 THEN "Under 500" WHEN mrp < 2000 THEN "500 to 2000" ELSE "Above 2000" END`},
}

// ValueRuleHelp lists the fields, functions and examples for a role.
func ValueRuleHelp(tenantID, role string) (*RuleHelp, error) {
	c, err := loadRuleCatalog(tenantID, role)
	if err != nil {
		return nil, err
	}
	return &RuleHelp{Fields: c.fields, Functions: formula.Functions(), Examples: ruleExamples}, nil
}

// compiledRule is a rule ready to run.
type compiledRule struct {
	ValueRule
	kind, key string // the target, split
	number    bool   // the target holds a number
	formula   *formula.Formula
	only      *formula.Formula // nil: every item
	sources   map[string]ruleSource
	readsOwn  bool // the formula reads what it fills
}

// compileRule reads a rule against what its role may use.
func compileRule(c *ruleCatalog, r ValueRule) (*compiledRule, *RuleProblem) {
	out := &compiledRule{ValueRule: r, sources: map[string]ruleSource{}}
	target, ok := c.targets[r.Target]
	if !ok {
		return nil, &RuleProblem{Part: "target", Message: "Choose what this rule fills."}
	}
	out.kind, out.key, _ = strings.Cut(r.Target, ":")
	out.TargetLabel = target.Label
	out.number = target.Type == "Number" || target.Type == "Currency"
	var err error
	if out.formula, err = formula.Parse(r.Formula); err != nil {
		return nil, ruleProblem("formula", err)
	}
	if p := learnNames(c, "formula", out.formula, out.sources); p != nil {
		return nil, p
	}
	for _, n := range out.formula.Names() {
		if s := out.sources[strings.ToLower(n.Name)]; s.kind == out.kind && s.key == out.key {
			out.readsOwn = true
		}
	}
	if strings.TrimSpace(r.Condition) != "" {
		if out.only, err = formula.Parse(r.Condition); err != nil {
			return nil, ruleProblem("condition", err)
		}
		if p := learnNames(c, "condition", out.only, out.sources); p != nil {
			return nil, p
		}
	}
	return out, nil
}

// learnNames finds where each name in a formula is read, into sources.
func learnNames(c *ruleCatalog, part string, f *formula.Formula, sources map[string]ruleSource) *RuleProblem {
	for _, n := range f.Names() {
		k := strings.ToLower(n.Name)
		s, ok := c.byName[k]
		if !ok {
			msg := fmt.Sprintf("There is no property “%s”.", truncateRunes(n.Name, 40))
			if near := formula.Nearest(n.Name, c.names); near != "" {
				msg += fmt.Sprintf(" Did you mean %s?", writtenName(near))
			} else {
				msg += " If it is a text, put it in \"quotes\"."
			}
			return &RuleProblem{Part: part, Message: msg, Offset: n.Offset, Length: n.Length}
		}
		sources[k] = s
	}
	return nil
}

// writtenName is a field's name as a formula writes it.
func writtenName(name string) string {
	if strings.ContainsAny(name, " -/()%.") {
		return "[" + name + "]"
	}
	return name
}

func ruleFromData(id, status string, d map[string]interface{}) ValueRule {
	return ValueRule{
		Code: firstNonEmpty(strField(d, "code"), id), Name: strField(d, "name"), Target: strField(d, "target"), Formula: strField(d, "formula"),
		Condition: strField(d, "condition"), WriteMode: strField(d, "write_mode"), RunMode: strField(d, "run_mode"), Sequence: int(numFromInterface(d["sequence"])),
		Status: status, ApprovedBy: strField(d, "approved_by"), LastRunAt: strField(d, "last_run_at"), LastResult: strField(d, "last_result"), CreatedBy: strField(d, "written_by"),
	}
}

// readValueRules reads the rules in the order they run.
func readValueRules(schema string, activeOnly bool) ([]ValueRule, error) {
	q := fmt.Sprintf(`SELECT id, COALESCE(status, ''), data FROM %s.documents WHERE doctype = $1 AND deleted_at IS NULL`, schema)
	if activeOnly {
		q += ` AND status = 'Active'`
	}
	rows, err := db.DB.Query(q, PIMValueRuleDoctype)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ValueRule{}
	for rows.Next() {
		var id, status string
		var raw []byte
		if err := rows.Scan(&id, &status, &raw); err != nil {
			return nil, err
		}
		var d map[string]interface{}
		if json.Unmarshal(raw, &d) == nil {
			out = append(out, ruleFromData(id, status, d))
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Sequence != out[j].Sequence {
			return out[i].Sequence < out[j].Sequence
		}
		return out[i].Code < out[j].Code
	})
	return out, rows.Err()
}

// ListValueRules is every rule, in the order they run.
func ListValueRules(tenantID, role, userID string) ([]ValueRule, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	rules, err := readValueRules(schema, false)
	if err != nil {
		return nil, err
	}
	c, err := loadRuleCatalog(tenantID, role)
	if err != nil {
		return nil, err
	}
	held := map[string]int{}
	err = scanRows(db.DB, fmt.Sprintf(`SELECT rule, count(*) FROM %s.pim_rule_values WHERE value <> before GROUP BY rule`, schema), func(scan func(...interface{}) error) error {
		var code string
		var n int
		err := scan(&code, &n)
		held[code] = n
		return err
	})
	if err != nil {
		return nil, err
	}
	for i := range rules {
		rules[i].Undoable = held[rules[i].Code]
		rules[i].TargetLabel = firstNonEmpty(c.targets[rules[i].Target].Label, rules[i].Target)
		if rules[i].Status == ruleWaiting {
			rules[i].MayApprove = mayApproveRule(tenantID, role, userID, rules[i]) == nil
		}
	}
	return rules, nil
}

// SaveValueRule saves a new rule (no code) or a changed one. It is the only
// door: the general document save refuses a rule, because what a rule may
// read and fill depends on who writes it.
func SaveValueRule(tenantID, userID, role string, r ValueRule) (*ValueRule, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	r.Name, r.Target, r.Code = strings.TrimSpace(r.Name), strings.TrimSpace(r.Target), strings.TrimSpace(r.Code)
	r.WriteMode, r.RunMode = firstNonEmpty(r.WriteMode, RuleFillEmpty), firstNonEmpty(r.RunMode, RuleOnChange)
	if r.Name == "" {
		return nil, &RuleProblem{Part: "name", Message: "Name the rule."}
	}
	if len([]rune(r.Name)) > 120 {
		return nil, &RuleProblem{Part: "name", Message: "The name can be at most 120 characters."}
	}
	if (r.WriteMode != RuleFillEmpty && r.WriteMode != RuleReplace) || (r.RunMode != RuleOnChange && r.RunMode != RuleByHand) {
		return nil, &RuleProblem{Part: "target", Message: "Choose how the rule writes and when it runs."}
	}
	compiled, problem := checkRule(tenantID, schema, role, r)
	if problem != nil {
		return nil, problem
	}
	if err := ruleMayWrite(tenantID, schema, role, compiled); err != nil {
		return nil, err
	}
	if compiled.readsOwn && r.RunMode == RuleOnChange {
		if problem := ruleSettles(tenantID, schema, compiled); problem != nil {
			return nil, problem
		}
	}

	if r.RunMode == RuleOnChange && r.Status != "Inactive" {
		if problem := ruleCircle(tenantID, schema, compiled); problem != nil {
			return nil, problem
		}
	}

	// Website text that needs an approval gets it on the rule, once, instead
	// of on every one of twenty thousand texts.
	status := "Active"
	if r.Status == "Inactive" {
		status = "Inactive"
	}
	approvedBy := ""
	if compiled.kind == ruleContentTarget {
		gated, err := IsApprovalGated(tenantID, "ProductContent")
		if err != nil {
			return nil, err
		}
		if gated {
			r.CreatedBy = userID
			if mayApproveRule(tenantID, role, userID, r) == nil {
				approvedBy = userID
			} else if status == "Active" {
				status = ruleWaiting
			}
		}
	}

	changes := map[string]interface{}{"name": r.Name, "target": r.Target, "formula": r.Formula, "condition": strings.TrimSpace(r.Condition), "write_mode": r.WriteMode,
		"run_mode": r.RunMode, "sequence": r.Sequence, "status": status, "approved_by": approvedBy, "written_by": userID}
	tx, err := db.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := SetAuditActorTx(tx, userID); err != nil {
		return nil, err
	}
	if r.Code == "" {
		r.Code = NewDocID("VR")
		changes["code"] = r.Code
		body, _ := json.Marshal(changes)
		if _, err := tx.Exec(fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, $4, $5)`, schema),
			r.Code, PIMValueRuleDoctype, body, status, userID); err != nil {
			return nil, err
		}
	} else {
		body, _ := json.Marshal(changes)
		res, err := tx.Exec(fmt.Sprintf(`UPDATE %s.documents SET data = data || $3::jsonb, status = $4, updated_at = CURRENT_TIMESTAMP
			WHERE id = $1 AND doctype = $2 AND deleted_at IS NULL`, schema), r.Code, PIMValueRuleDoctype, string(body), status)
		if err != nil {
			return nil, err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil, &ValidationError{Code: "GLOBAL-0004", Message: "this rule no longer exists"}
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	LogAuditEvent(tenantID, userID, "PIM_VALUE_RULE_SAVED", "SUCCESS", fmt.Sprintf("%s %q fills %s", r.Code, r.Name, r.Target))
	r.Status, r.ApprovedBy, r.TargetLabel, r.Condition = status, approvedBy, compiled.TargetLabel, strings.TrimSpace(r.Condition)
	return &r, nil
}

// feeds is whether one rule fills what another reads.
func (r *compiledRule) feeds(other *compiledRule) bool {
	for _, s := range other.sources {
		if s.kind == r.kind && s.key == r.key {
			return true
		}
	}
	return false
}

// orderRules puts a rule after the ones that fill what it reads, so nobody
// has to think about the order. Rules that don't touch each other keep theirs.
// When they go round in a circle it returns the ones in it.
func orderRules(rules []*compiledRule) (ordered, circle []*compiledRule) {
	waiting := append([]*compiledRule(nil), rules...)
	for len(waiting) > 0 {
		next := -1
		for i, r := range waiting {
			free := true
			for _, other := range waiting {
				if other != r && other.Target != r.Target && other.feeds(r) {
					free = false
					break
				}
			}
			if free {
				next = i
				break
			}
		}
		if next < 0 {
			return append(ordered, waiting...), waiting
		}
		ordered = append(ordered, waiting[next])
		waiting = append(waiting[:next:next], waiting[next+1:]...)
	}
	return ordered, nil
}

// ruleCircle refuses a rule that, with others that run on every change, fills
// what they read and reads what they fill: they would change the item for ever.
func ruleCircle(tenantID, schema string, r *compiledRule) *RuleProblem {
	all, err := readValueRules(schema, true)
	if err != nil {
		return &RuleProblem{Part: "formula", Message: err.Error()}
	}
	catalog, err := loadRuleCatalog(tenantID, "Super Admin")
	if err != nil {
		return &RuleProblem{Part: "formula", Message: err.Error()}
	}
	rules := []*compiledRule{r}
	for _, other := range all {
		if other.RunMode != RuleOnChange || other.Code == r.Code {
			continue
		}
		if c, problem := compileRule(catalog, other); problem == nil {
			rules = append(rules, c)
		}
	}
	_, circle := orderRules(rules)
	for _, other := range circle {
		if other != r && other.feeds(r) {
			return &RuleProblem{Part: "formula", Message: fmt.Sprintf("“%s” fills %s from what this rule fills, so the two would change each other for ever.", other.Name, other.TargetLabel)}
		}
	}
	return nil
}

// checkRule reads a rule as one role may write it.
func checkRule(tenantID, schema, role string, r ValueRule) (*compiledRule, *RuleProblem) {
	c, err := loadRuleCatalog(tenantID, role)
	if err != nil {
		return nil, &RuleProblem{Part: "target", Message: err.Error()}
	}
	compiled, problem := compileRule(c, r)
	if problem != nil {
		return nil, problem
	}
	if compiled.kind == rulePropertyTarget {
		if _, regulated := attributeDefExtras(schema, compiled.key); regulated && GetSettingBool(tenantID, SettingHoldRegulatedAttributeChanges) {
			return nil, &RuleProblem{Part: "target", Message: fmt.Sprintf("Every change of %s is approved by a person, so a rule cannot fill it.", compiled.TargetLabel)}
		}
	}
	return compiled, nil
}

// ruleMayWrite is whether the role could fill the target by hand.
func ruleMayWrite(tenantID, schema, role string, r *compiledRule) error {
	doctype, field := "ProductAttributeValue", "value"
	switch r.kind {
	case ruleItemTarget:
		doctype, field = "Item", r.key
	case ruleContentTarget:
		doctype, field = "ProductContent", r.key
	}
	ok, err := RoleMayOnDoctype(tenantID, role, doctype, "update")
	if err == nil && ok {
		err = RejectRestrictedFieldWrites(tenantID, role, doctype, map[string]interface{}{field: ""})
	}
	if err != nil || !ok {
		return &RuleProblem{Part: "target", Message: fmt.Sprintf("Your role may not change %s.", r.TargetLabel)}
	}
	return nil
}

// mayApproveRule is nil when this person may approve a rule that fills
// website text: the role that approves the text itself, and not the rule's own
// writer unless the business lets people approve their own.
func mayApproveRule(tenantID, role, userID string, r ValueRule) error {
	needed, err := requiredApproverRole(tenantID, "ProductContent", 0)
	if err != nil {
		return err
	}
	if role != needed && !HasFullAccess(role) {
		return &ValidationError{Code: "GLOBAL-0011", Message: fmt.Sprintf("a %s approves this rule", needed)}
	}
	if r.CreatedBy == userID && !SubmitterMayDecideOwn(tenantID, "ProductContent", role) {
		return &ValidationError{Code: "GLOBAL-0011", Message: "another person approves a rule you wrote"}
	}
	return nil
}

// ApproveValueRule lets a waiting rule run.
func ApproveValueRule(tenantID, userID, role, code string) error {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	d, status, err := fetchDocData(tenantID, PIMValueRuleDoctype, code)
	if err != nil {
		return &ValidationError{Code: "GLOBAL-0004", Message: "this rule no longer exists"}
	}
	if status != ruleWaiting {
		return &ValidationError{Code: "GLOBAL-0019", Message: "this rule is not waiting for approval"}
	}
	if err := mayApproveRule(tenantID, role, userID, ruleFromData(code, status, d)); err != nil {
		return err
	}
	// Only the rule that was read: a change after it was opened waits again.
	body, _ := json.Marshal(map[string]interface{}{"status": "Active", "approved_by": userID, "approved_at": time.Now().UTC().Format(time.RFC3339)})
	res, err := execAsActor(userID, fmt.Sprintf(`UPDATE %s.documents SET data = data || $2::jsonb, status = 'Active', updated_at = CURRENT_TIMESTAMP
		WHERE id = $1 AND doctype = $3 AND status = $4 AND data->>'formula' = $5`, schema), code, string(body), PIMValueRuleDoctype, ruleWaiting, strField(d, "formula"))
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return &ValidationError{Code: "GLOBAL-0019", Message: "this rule changed while you were looking at it - open it again"}
	}
	if err := logApprovalAction(tenantID, PIMValueRuleDoctype, code, "Approved", userID, role, 0, strField(d, "name")); err != nil {
		return err
	}
	return nil
}

// RuleCheck is what the rule page shows while a rule is being written.
type RuleCheck struct {
	Problem *RuleProblem  `json:"problem,omitempty"`
	Rows    []RulePreview `json:"rows"`
	Looked  int           `json:"looked"` // items read for the preview
	Matched int           `json:"matched"`
}

// RulePreview is the rule on one real item.
type RulePreview struct {
	Item  string `json:"item"`
	Name  string `json:"name"`
	Now   string `json:"now"`
	Value string `json:"value"`
	Note  string `json:"note,omitempty"`
}

const (
	rulePreviewRows  = 8
	rulePreviewItems = 300 // the items changed last
)

// CheckValueRule tries a rule on real items without writing anything. item is
// one item to try it on; empty tries the ones changed last.
func CheckValueRule(tenantID, role string, r ValueRule, item string) (*RuleCheck, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	out := &RuleCheck{Rows: []RulePreview{}}
	r.WriteMode = firstNonEmpty(r.WriteMode, RuleFillEmpty)
	compiled, problem := checkRule(tenantID, schema, role, r)
	if problem != nil {
		out.Problem = problem
		return out, nil
	}
	if compiled.readsOwn && r.RunMode == RuleOnChange {
		if problem := ruleSettles(tenantID, schema, compiled); problem != nil {
			out.Problem = problem
			return out, nil
		}
	}
	if r.RunMode == RuleOnChange {
		if problem := ruleCircle(tenantID, schema, compiled); problem != nil {
			out.Problem = problem
			return out, nil
		}
	}
	ids, err := recentItemIDs(schema, strings.TrimSpace(item), rulePreviewItems)
	if err != nil {
		return nil, err
	}
	out.Looked = len(ids)
	world, err := loadRuleItems(tenantID, schema, ids, []*compiledRule{compiled})
	if err != nil {
		return nil, err
	}
	for _, it := range world.items {
		res := world.apply(it, compiled)
		if res.notItsItem {
			continue
		}
		out.Matched++
		if len(out.Rows) < rulePreviewRows {
			row := RulePreview{Item: it.id, Name: strField(it.item, "name"), Now: res.before, Value: res.value, Note: res.problem}
			if row.Note == "" && res.kept {
				row.Note = "Typed value stays"
			}
			out.Rows = append(out.Rows, row)
		}
	}
	return out, nil
}

// ruleSettles refuses a rule that reads what it fills and would give another
// value each time, like mrp * 1.1 on every change: it would never stop.
func ruleSettles(tenantID, schema string, r *compiledRule) *RuleProblem {
	ids, err := recentItemIDs(schema, "", 50)
	if err != nil {
		return &RuleProblem{Part: "formula", Message: err.Error()}
	}
	world, err := loadRuleItems(tenantID, schema, ids, []*compiledRule{r})
	if err != nil {
		return &RuleProblem{Part: "formula", Message: err.Error()}
	}
	for _, it := range world.items {
		if v, err := world.valueOf(it, r); err == nil && v != "" && !world.settled(it, r, v) {
			return &RuleProblem{Part: "formula", Message: fmt.Sprintf("This rule changes %s from its own value, so it would change it again every time. Choose “%s”.", r.TargetLabel, RuleByHand)}
		}
	}
	return nil
}

func recentItemIDs(schema, only string, limit int) ([]string, error) {
	q, args := fmt.Sprintf(`SELECT id FROM %s.documents WHERE doctype = 'Item' AND deleted_at IS NULL AND status <> 'Inactive' ORDER BY updated_at DESC LIMIT %d`, schema, limit), []interface{}{}
	if only != "" {
		q, args = fmt.Sprintf(`SELECT id FROM %s.documents WHERE doctype = 'Item' AND deleted_at IS NULL AND (id = $1 OR data->>'code' = $1 OR data->>'barcode' = $1) LIMIT 1`, schema), []interface{}{only}
	}
	rows, err := db.DB.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// ---- the items a rule works on ----------------------------------------------

// ruleItem is one item with every value its rules read.
type ruleItem struct {
	id       string
	item     map[string]interface{}
	props    map[string]string
	design   map[string]string // lower-case code
	content  map[string]interface{}
	contents string                // the content's status, "" when there is none
	written  map[string]ruleMarker // target -> what a rule last wrote
}

type ruleMarker struct{ rule, value, before string }

// ruleWorld is a batch of items, read in a handful of queries.
type ruleWorld struct {
	tenantID, schema string
	items            []*ruleItem
	checked          map[string]checkedValue // property and value, already checked against its type
}

type checkedValue struct {
	value string
	err   error
}

func loadRuleItems(tenantID, schema string, ids []string, rules []*compiledRule) (*ruleWorld, error) {
	w := &ruleWorld{tenantID: tenantID, schema: schema, checked: map[string]checkedValue{}}
	byID := map[string]*ruleItem{}
	err := scanRows(db.DB, fmt.Sprintf(`SELECT id, data FROM %s.documents WHERE doctype = 'Item' AND deleted_at IS NULL AND id = ANY($1) ORDER BY id`, schema), func(scan func(...interface{}) error) error {
		var raw []byte
		it := &ruleItem{props: map[string]string{}, design: map[string]string{}, content: map[string]interface{}{}, written: map[string]ruleMarker{}}
		if err := scan(&it.id, &raw); err != nil {
			return err
		}
		if json.Unmarshal(raw, &it.item) == nil && strField(it.item, "merged_into") == "" {
			w.items = append(w.items, it)
			byID[it.id] = it
		}
		return nil
	}, pq.Array(ids))
	if err != nil || len(w.items) == 0 {
		return w, err
	}

	props, fields, design, content := map[string]bool{}, map[string]bool{}, false, false
	for _, r := range rules {
		for _, s := range r.sources {
			switch s.kind {
			case rulePropertyTarget:
				props[s.key] = true
			case ruleItemTarget:
				fields[strings.ToLower(s.key)] = true
			case "design":
				design = true
			case ruleContentTarget:
				content = true
			}
		}
		props[r.key] = props[r.key] || r.kind == rulePropertyTarget
		content = content || r.kind == ruleContentTarget
	}
	// Colour or size may be a property in PIM and an option of the design too:
	// the item's own option answers while the property is empty (573.1).
	if !design && len(props)+len(fields) > 0 {
		if m, err := GetDesignMatrix(tenantID); err == nil {
			for _, a := range m.Attributes {
				for p, used := range props {
					design = design || used && strings.EqualFold(p, a.Code)
				}
				design = design || fields[strings.ToLower(a.Code)]
			}
		}
	}

	// Each property's own value, then its design's where the business lets a
	// variant use it.
	if len(props) > 0 {
		fallback := GetSettingBool(tenantID, SettingDesignValuesFallback)
		var keys []string
		type place struct{ item, prop string }
		owner := map[string]place{}
		fromDesign := map[string][]place{}
		for _, it := range w.items {
			parent := ""
			if fallback {
				parent = strField(it.item, "parent_product_code")
			}
			for p, used := range props {
				if !used {
					continue
				}
				k := attributeValueID(it.id, p, "", "")
				owner[k] = place{it.id, p}
				keys = append(keys, k)
				if parent != "" && parent != it.id {
					dk := attributeValueID(parent, p, "", "")
					fromDesign[dk] = append(fromDesign[dk], place{it.id, p})
					keys = append(keys, dk)
				}
			}
		}
		designValues := map[place]string{}
		err := scanRows(db.DB, fmt.Sprintf(`SELECT id, COALESCE(data->>'value', '') FROM %s.documents WHERE id = ANY($1) AND doctype = 'ProductAttributeValue' AND deleted_at IS NULL`, schema), func(scan func(...interface{}) error) error {
			var id, v string
			if err := scan(&id, &v); err != nil {
				return err
			}
			if p, ok := owner[id]; ok {
				byID[p.item].props[p.prop] = v
			}
			for _, p := range fromDesign[id] {
				designValues[p] = v
			}
			return nil
		}, pq.Array(keys))
		if err != nil {
			return nil, err
		}
		for p, v := range designValues {
			// Read by a formula, but not taken for the variant's own value.
			if strings.TrimSpace(byID[p.item].props[p.prop]) == "" {
				byID[p.item].design["\x00"+p.prop] = v
			}
		}
	}

	if design {
		designs, err := designOptionsOf(schema, w.items)
		if err != nil {
			return nil, err
		}
		for _, it := range w.items {
			for k, v := range ItemAttributeValues(tenantID, it.item, designs) {
				it.design[strings.ToLower(k)] = v
			}
		}
	}

	if content {
		keys := make([]string, len(w.items))
		for i, it := range w.items {
			keys[i] = ruleContentID(it.id)
		}
		err := scanRows(db.DB, fmt.Sprintf(`SELECT id, COALESCE(status, ''), data FROM %s.documents WHERE id = ANY($1) AND doctype = 'ProductContent' AND deleted_at IS NULL`, schema), func(scan func(...interface{}) error) error {
			var id, status string
			var raw []byte
			if err := scan(&id, &status, &raw); err != nil {
				return err
			}
			if it := byID[strings.TrimSuffix(id, "::"+ruleContentLanguage)]; it != nil && json.Unmarshal(raw, &it.content) == nil {
				it.contents = status
			}
			return nil
		}, pq.Array(keys))
		if err != nil {
			return nil, err
		}
	}

	targets := make([]string, 0, len(rules))
	for _, r := range rules {
		targets = append(targets, r.Target)
	}
	err = scanRows(db.DB, fmt.Sprintf(`SELECT item_code, target, rule, value, before FROM %s.pim_rule_values WHERE item_code = ANY($1) AND target = ANY($2)`, schema), func(scan func(...interface{}) error) error {
		var id, target string
		var m ruleMarker
		if err := scan(&id, &target, &m.rule, &m.value, &m.before); err != nil {
			return err
		}
		if it := byID[id]; it != nil {
			it.written[target] = m
		}
		return nil
	}, pq.Array(ids), pq.Array(targets))
	return w, err
}

// designOptionsOf is each design's own options, for the designs of these items,
// in one query.
func designOptionsOf(schema string, items []*ruleItem) (map[string]map[string]string, error) {
	out := map[string]map[string]string{}
	var ids []string
	for _, it := range items {
		if fam := firstNonEmpty(strField(it.item, "family"), strField(it.item, "parent_product_code")); fam != "" && out[fam] == nil {
			out[fam] = map[string]string{}
			ids = append(ids, fam)
		}
	}
	if len(ids) == 0 {
		return out, nil
	}
	err := scanRows(db.DB, fmt.Sprintf(`SELECT id, COALESCE(data->>'code', ''), COALESCE(data->>'design_attributes', '') FROM %s.documents
		 WHERE doctype = 'ProductFamily' AND deleted_at IS NULL AND (id = ANY($1) OR data->>'code' = ANY($1))`, schema), func(scan func(...interface{}) error) error {
		var id, code, options string
		if err := scan(&id, &code, &options); err != nil {
			return err
		}
		out[id] = parseOptionPairs(options)
		if code != id && out[code] != nil && len(out[code]) == 0 {
			out[code] = out[id]
		}
		return nil
	}, pq.Array(ids))
	return out, err
}

func ruleContentID(item string) string { return item + "::" + ruleContentLanguage }

// scanRows runs a query and gives each row to f.
func scanRows(q healQuerier, query string, f func(scan func(...interface{}) error) error, args ...interface{}) error {
	rows, err := q.Query(query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := f(rows.Scan); err != nil {
			return err
		}
	}
	return rows.Err()
}

// read is the value of one source on one item.
func (it *ruleItem) read(s ruleSource) formula.Value {
	switch s.kind {
	case ruleItemTarget:
		v := formula.ValueOf(it.item[s.key])
		if strings.TrimSpace(v.String()) == "" { // its colour may be kept as the item's option
			if own := it.design[strings.ToLower(s.key)]; own != "" {
				return formula.TextValue(own)
			}
		}
		return v
	case rulePropertyTarget:
		if v := it.props[s.key]; strings.TrimSpace(v) != "" {
			return formula.TextValue(v)
		}
		if v := it.design["\x00"+s.key]; strings.TrimSpace(v) != "" {
			return formula.TextValue(v)
		}
		return formula.TextValue(it.design[strings.ToLower(s.key)])
	case ruleContentTarget:
		return formula.ValueOf(it.content[s.key])
	}
	return formula.TextValue(it.design[s.key])
}

// now is what the target holds, as text.
func (it *ruleItem) now(r *compiledRule) string {
	if r.kind == rulePropertyTarget { // its own value, not its design's
		return strings.TrimSpace(it.props[r.key])
	}
	return strings.TrimSpace(it.read(ruleSource{r.kind, r.key}).String())
}

// put changes the item in memory, so a later rule reads what this one wrote.
func (it *ruleItem) put(r *compiledRule, value string) {
	switch r.kind {
	case rulePropertyTarget:
		it.props[r.key] = value
	case ruleItemTarget:
		it.item[r.key] = r.stored(value)
	case ruleContentTarget:
		it.content[r.key] = value
	}
	it.written[r.Target] = ruleMarker{rule: r.Code, value: value}
}

// stored is the value as the document holds it: a number field, a number.
func (r *compiledRule) stored(value string) interface{} {
	if r.kind == ruleItemTarget && r.number {
		if value == "" {
			return nil
		}
		return formulaNumber(value)
	}
	return value
}

// valueOf works the rule out for an item: "" when it is not for this item or
// gives nothing.
func (w *ruleWorld) valueOf(it *ruleItem, r *compiledRule) (string, error) {
	get := func(name string) formula.Value { return it.read(r.sources[strings.ToLower(name)]) }
	if r.only != nil {
		v, err := r.only.Run(get)
		if err != nil || !v.Truth() {
			return "", err
		}
	}
	v, err := r.formula.Run(get)
	if err != nil {
		return "", err
	}
	value := strings.TrimSpace(v.String())
	if value == "" {
		return "", nil
	}
	if r.kind == ruleItemTarget && r.number {
		n, ok := parityNumber(value)
		if !ok {
			return "", fmt.Errorf("%q is not a number", truncateRunes(value, 40))
		}
		if n < 0 {
			return "", fmt.Errorf("%s cannot be less than zero", r.TargetLabel)
		}
		return formula.NumberValue(round2(n)).String(), nil
	}
	if r.kind == rulePropertyTarget {
		k := r.key + "\x00" + value
		c, ok := w.checked[k]
		if !ok {
			c.value, c.err = CheckAttributeValue(w.tenantID, r.key, value)
			w.checked[k] = c
		}
		return strings.TrimSpace(c.value), c.err
	}
	return value, nil
}

func formulaNumber(value string) float64 {
	n, _ := parityNumber(value)
	return n
}

// settled is whether the rule gives the same value again once it is written.
func (w *ruleWorld) settled(it *ruleItem, r *compiledRule, value string) bool {
	if !r.readsOwn {
		return true
	}
	// Try it on the item, then put the item back as it was.
	var before interface{}
	switch r.kind {
	case rulePropertyTarget:
		before = it.props[r.key]
	case ruleItemTarget:
		before = it.item[r.key]
	case ruleContentTarget:
		before = it.content[r.key]
	}
	marker, had := it.written[r.Target]
	it.put(r, value)
	again, err := w.valueOf(it, r)
	switch r.kind {
	case rulePropertyTarget:
		it.props[r.key], _ = before.(string)
	case ruleItemTarget:
		it.item[r.key] = before
	case ruleContentTarget:
		it.content[r.key] = before
	}
	if delete(it.written, r.Target); had {
		it.written[r.Target] = marker
	}
	return err != nil || again == "" || sameRuleValue(again, value)
}

func sameRuleValue(a, b string) bool {
	if a == b {
		return true
	}
	x, okA := parityNumber(a)
	y, okB := parityNumber(b)
	return okA && okB && x == y
}

// ruleOutcome is one rule on one item.
type ruleOutcome struct {
	notItsItem    bool // not for this item, and nothing of the rule's to take back
	before, value string
	changes, kept bool
	problem       string
}

// apply works out what a rule does to an item. It does not change the item.
func (w *ruleWorld) apply(it *ruleItem, r *compiledRule) ruleOutcome {
	out := ruleOutcome{before: it.now(r)}
	mark, wrote := it.written[r.Target]
	own := wrote && mark.rule == r.Code && r.Code != "" && sameRuleValue(mark.value, out.before)
	value, err := w.valueOf(it, r)
	if err != nil {
		out.problem = err.Error()
		return out
	}
	out.value = value
	switch {
	case value == "":
		// The rule has nothing for this item: a property it filled before is
		// taken back, what anyone else wrote stays. An item's price or name, or
		// the website text, is never blanked.
		out.notItsItem = !own || out.before == "" || r.kind != rulePropertyTarget
		out.changes = !out.notItsItem
	case sameRuleValue(value, out.before):
	case out.before == "", own, r.WriteMode == RuleReplace:
		if r.RunMode == RuleOnChange && !w.settled(it, r, value) {
			out.problem = "it would change again each time - run this rule by hand"
			return out
		}
		out.changes = true
	default:
		out.kept = true
	}
	return out
}
