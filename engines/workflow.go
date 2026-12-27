// engines: workflows - when a record reaches a point, if it fits, do this.

package engines

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"wholeops_erp/db"
	"wholeops_erp/internal/formula"

	"github.com/lib/pq"
)

// One list of workflows for every module (556.6):
//
//	When   a record reaches a value, is added, or on a schedule
//	If     a formula over its fields (internal/formula), or every record
//	Do     make a task, send an email, call a web address, leave a file on an
//	       SFTP server, publish items to a channel
//	With   a message, and for an email or SFTP a file
//
// This file says what a workflow may be and saves one. workflow_run.go finds
// the records and does the work; workflow_send.go is SFTP and the channels.

const (
	WorkflowDoctype     = "Workflow"
	WorkflowTaskDoctype = "WorkflowTask"

	WhenReaches  = "Reaches"
	WhenAdded    = "Is added"
	WhenSchedule = "On a schedule"

	DoTask    = "Make a task"
	DoEmail   = "Send an email"
	DoCall    = "Call a web address"
	DoSFTP    = "Send by SFTP"
	DoPublish = "Publish to a channel"

	FileNone     = ""
	FileList     = "List"
	FileTemplate = "Template"

	workflowEveryDay   = "Every day"
	workflowMonthStart = "1st of the month"

	// workflowGroups is the one name that is not a field: the product groups
	// an item is in.
	workflowGroups = "product_groups"
)

var workflowDays = []string{workflowEveryDay, "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday", workflowMonthStart}

// workflowItemField is where a record of another type names its item.
var workflowItemField = map[string]string{"Item": "id", "PIMWorkflowRun": "item_code", "ProductContent": "product_id", "ProductAttributeValue": "item", "ProductMedia": "product_id"}

// Workflow is one workflow.
type Workflow struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	Doctype string `json:"doctype"`
	When    string `json:"when"`
	Field   string `json:"field"` // Reaches, and optionally a schedule: the field and its value
	Value   string `json:"value"`
	Day     string `json:"day"`
	Time    string `json:"time"` // 09:00, in the business's own time
	If      string `json:"if"`

	Do      string   `json:"do"`
	Each    bool     `json:"each"` // one for each record, else one for all
	Role    string   `json:"role"`
	To      string   `json:"to"`
	Subject string   `json:"subject"`
	Message string   `json:"message"`
	File    string   `json:"file"`
	Columns []string `json:"columns"`
	// Template and Format are a PIM export template and its csv or xlsx.
	Template  string `json:"template"`
	Format    string `json:"format"`
	URL       string `json:"url"`
	Secret    string `json:"secret,omitempty"` // written, never read back
	HasSecret bool   `json:"has_secret,omitempty"`
	Channel   string `json:"channel"` // publish: which website or marketplace

	// An SFTP server (556.13). The password and key arrive typed, and are kept
	// only sealed, in Login; HostKey is the server's identity, seen when the
	// workflow was switched on.
	Host       string `json:"host"`
	Port       int    `json:"port"`
	User       string `json:"user"`
	Folder     string `json:"folder"`
	Password   string `json:"password,omitempty"`
	PrivateKey string `json:"private_key,omitempty"`
	Login      string `json:"login,omitempty"`
	HasLogin   bool   `json:"has_login,omitempty"`
	HostKey    string `json:"host_key,omitempty"`

	Status     string `json:"status"`
	LastRunAt  string `json:"last_run_at,omitempty"`
	LastResult string `json:"last_result,omitempty"`
	NextRunAt  string `json:"next_run_at,omitempty"`

	startedAt string // the database's clock when it was switched on
}

// compiledWorkflow is a workflow ready to run.
type compiledWorkflow struct {
	Workflow
	only                 *formula.Formula // nil: every record
	to, subject, message []messagePart
	sources              map[string]ruleSource
	labels               map[string]string // column -> its label
	started              time.Time
}

// messagePart is plain text, or a formula that was in {braces}.
type messagePart struct {
	text string
	f    *formula.Formula
	at   int // where the formula starts in the text
}

// parseMessage reads a text with {names} and {formulas} in it.
func parseMessage(part, src string) ([]messagePart, *RuleProblem) {
	var out []messagePart
	runes := []rune(src)
	for at := 0; at < len(runes); {
		open := indexRune(runes, at, '{')
		if open < 0 {
			return append(out, messagePart{text: string(runes[at:])}), nil
		}
		if open > at {
			out = append(out, messagePart{text: string(runes[at:open])})
		}
		end := indexRune(runes, open, '}')
		if end < 0 {
			return nil, &RuleProblem{Part: part, Message: "This is not closed: add }.", Offset: open, Length: len(runes) - open}
		}
		f, err := formula.Parse(string(runes[open+1 : end]))
		if err != nil {
			p := ruleProblem(part, err)
			p.Offset += open + 1
			return nil, p
		}
		out = append(out, messagePart{f: f, at: open + 1})
		at = end + 1
	}
	return out, nil
}

func indexRune(runes []rune, from int, r rune) int {
	for i := from; i < len(runes); i++ {
		if runes[i] == r {
			return i
		}
	}
	return -1
}

func anyFormula(parts []messagePart) bool {
	for _, p := range parts {
		if p.f != nil {
			return true
		}
	}
	return false
}

// workflowMayUse is whether a record type can have workflows at all: types
// that hold secrets, sign-ins or the workflows themselves cannot.
func workflowMayUse(doctype string) bool {
	return doctype != "" && doctype != WorkflowTaskDoctype && APIDoctypeClass(doctype) != APIDoctypeNever
}

// loadWorkflowCatalog is what a role's workflow on one record type may read.
func loadWorkflowCatalog(tenantID, role, doctype string) (*ruleCatalog, error) {
	c := &ruleCatalog{byName: map[string]ruleSource{}, targets: map[string]RuleField{}}
	add := func(dt, group, kind string) error {
		fields, err := GetDocTypeMeta(tenantID, dt)
		if err != nil {
			return err
		}
		if fields, err = FilterFieldMetaForRole(tenantID, role, dt, fields); err != nil {
			return err
		}
		for _, f := range fields {
			if f.Fieldtype == "JSONTable" || f.Fieldtype == "JSONMap" || f.Fieldtype == "JSON" {
				continue
			}
			c.add(RuleField{Name: f.Fieldname, Label: f.Label, Group: group, Type: f.Fieldtype, source: ruleSource{kind, f.Fieldname}})
		}
		return nil
	}
	c.add(RuleField{Name: "id", Label: "Number", Group: "Record", Type: "Data", source: ruleSource{"doc", "id"}})
	if err := add(doctype, "Record", "doc"); err != nil {
		return nil, err
	}
	c.add(RuleField{Name: "status", Label: "Status", Group: "Record", Type: "Data", source: ruleSource{"doc", "status"}})
	if _, ok := workflowItemField[doctype]; ok {
		c.add(RuleField{Name: workflowGroups, Label: "Product groups", Group: "Record", Type: "Data", source: ruleSource{"groups", ""}})
		if doctype != "Item" {
			if ok, err := RoleMayOnDoctype(tenantID, role, "Item", "read"); err != nil {
				return nil, err
			} else if ok {
				if err := add("Item", "Item", "item"); err != nil {
					return nil, err
				}
			}
		}
	}
	c.learnLabels()
	return c, nil
}

var workflowTime = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// compileWorkflow checks a workflow against what its role may read.
func compileWorkflow(c *ruleCatalog, w Workflow) (*compiledWorkflow, *RuleProblem) {
	out := &compiledWorkflow{Workflow: w, sources: map[string]ruleSource{}, labels: map[string]string{}}
	say := func(part, msg string) (*compiledWorkflow, *RuleProblem) {
		return nil, &RuleProblem{Part: part, Message: msg}
	}
	// First, so a half-typed condition is told while other boxes are still empty.
	if strings.TrimSpace(w.If) != "" {
		f, err := formula.Parse(w.If)
		if err != nil {
			return nil, ruleProblem("if", err)
		}
		if p := learnNames(c, "if", f, out.sources); p != nil {
			return nil, p
		}
		out.only = f
	}
	needsField := w.When == WhenReaches || (w.When == WhenSchedule && w.Field != "")
	switch w.When {
	case WhenReaches, WhenAdded:
	case WhenSchedule:
		if !containsString(workflowDays, w.Day) {
			return say("day", "Choose the day.")
		}
		if !workflowTime.MatchString(w.Time) {
			return say("time", "Write the time as 09:00.")
		}
	default:
		return say("when", "Choose when it starts.")
	}
	if needsField {
		if s, ok := c.byName[strings.ToLower(w.Field)]; !ok || s.kind != "doc" {
			return say("field", "Choose what reaches a value.")
		}
		if strings.TrimSpace(w.Value) == "" {
			return say("value", "Choose the value.")
		}
	}
	for _, t := range []struct {
		part, src string
		into      *[]messagePart
	}{{"to", w.To, &out.to}, {"subject", w.Subject, &out.subject}, {"message", w.Message, &out.message}} {
		if t.part == "to" && w.Do != DoEmail {
			continue
		}
		parts, p := parseMessage(t.part, t.src)
		if p != nil {
			return nil, p
		}
		for _, m := range parts {
			if m.f == nil {
				continue
			}
			if p := learnNames(c, t.part, m.f, out.sources); p != nil {
				p.Offset += m.at
				return nil, p
			}
		}
		*t.into = parts
	}
	switch w.Do {
	case DoTask:
		if strings.TrimSpace(w.Role) == "" {
			return say("role", "Choose who gets the task.")
		}
		if strings.TrimSpace(w.Subject) == "" {
			return say("subject", "Write what to do.")
		}
	case DoEmail:
		if strings.TrimSpace(w.To) == "" {
			return say("to", "Write who gets the email.")
		}
		if anyFormula(out.to) {
			if !w.Each {
				return say("to", "An address from the record needs one email for each record.")
			}
		} else if _, err := MailRecipients(w.To); err != nil {
			return say("to", err.Error())
		}
		if strings.TrimSpace(w.Subject) == "" {
			return say("subject", "Write the subject.")
		}
	case DoCall:
		u, err := url.Parse(strings.TrimSpace(w.URL))
		if err != nil || u.Host == "" || u.Scheme != "https" || u.User != nil {
			return say("url", "Write the whole address, starting with https://.")
		}
	case DoSFTP:
		if p := w.sftpProblem(); p != nil {
			return nil, p
		}
	case DoPublish:
		if _, ok := workflowItemField[w.Doctype]; !ok {
			return say("do", "Only items go to a channel.")
		}
		if strings.TrimSpace(w.Channel) == "" {
			return say("channel", "Choose the channel.")
		}
	default:
		return say("do", "Choose what it does.")
	}
	if (w.Do == DoEmail || w.Do == DoSFTP) && w.File != FileNone {
		if w.Each {
			return say("file", "A file goes once for all the records.")
		}
		if w.File != FileList && w.File != FileTemplate {
			return say("file", "Choose the file.")
		}
		if w.File == FileTemplate {
			if _, ok := workflowItemField[w.Doctype]; !ok {
				return say("file", "An export template is for items.")
			}
			if strings.TrimSpace(w.Template) == "" {
				return say("template", "Choose the template.")
			}
		}
	}
	for _, col := range w.Columns {
		if _, ok := c.byName[strings.ToLower(col)]; !ok {
			return say("columns", fmt.Sprintf("There is no “%s”.", truncateRunes(col, 40)))
		}
	}
	for _, f := range c.fields {
		out.labels[f.Name] = f.Label
	}
	if w.startedAt != "" {
		out.started, _ = time.Parse("2006-01-02 15:04:05.999999", w.startedAt)
	}
	return out, nil
}

// columnsOrAll is the columns asked for, or every field of the record itself.
func (w *Workflow) columnsOrAll(c *ruleCatalog) []string {
	if len(w.Columns) > 0 {
		return w.Columns
	}
	var all []string
	for _, f := range c.fields {
		if f.source.kind == "doc" {
			all = append(all, f.Name)
		}
	}
	return all
}

// trigger is what decides which records a workflow is for; when it changes,
// the workflow starts from now again.
func (w Workflow) trigger() string {
	return strings.Join([]string{w.Doctype, w.When, w.Field, w.Value, w.If}, "\x00")
}

func workflowFromData(id, status string, d map[string]interface{}) Workflow {
	raw, _ := json.Marshal(d)
	var w Workflow
	_ = json.Unmarshal(raw, &w)
	w.Code, w.Status = id, firstNonEmpty(status, w.Status)
	w.startedAt = strField(d, "started_at")
	w.HasSecret, w.HasLogin = w.Secret != "", w.Login != ""
	return w
}

func readWorkflows(schema string, activeOnly bool) ([]Workflow, error) {
	q := fmt.Sprintf(`SELECT id, COALESCE(status, ''), data FROM %s.documents WHERE doctype = $1 AND deleted_at IS NULL`, schema)
	if activeOnly {
		q += ` AND status = 'Active'`
	}
	out := []Workflow{}
	err := scanRows(db.DB, q+` ORDER BY created_at, id`, func(scan func(...interface{}) error) error {
		var id, status string
		var raw []byte
		if err := scan(&id, &status, &raw); err != nil {
			return err
		}
		var d map[string]interface{}
		if json.Unmarshal(raw, &d) == nil {
			out = append(out, workflowFromData(id, status, d))
		}
		return nil
	}, WorkflowDoctype)
	return out, err
}

// ListWorkflows is every workflow, without its signing key or its login.
func ListWorkflows(tenantID string) ([]Workflow, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	all, err := readWorkflows(schema, false)
	for i := range all {
		all[i].Secret, all[i].Login = "", ""
	}
	return all, err
}

// workflowWriter is nil when this person may have a workflow on this record
// type. A workflow sees every store's and every person's records, so its
// writer must too.
func workflowWriter(tenantID, userID, role, doctype string) error {
	if !workflowMayUse(doctype) {
		return &RuleProblem{Part: "doctype", Message: "Choose the record."}
	}
	ok, err := RoleReadsEveryRecord(tenantID, role, doctype)
	if err != nil {
		return err
	}
	if !ok {
		return &RuleProblem{Part: "doctype", Message: "Your role may not see these records."}
	}
	if HasFullAccess(role) {
		return nil
	}
	access, err := UserStoreAccess(tenantID, userID)
	if err != nil {
		return err
	}
	if !access.All {
		return &RuleProblem{Part: "doctype", Message: "A workflow reads every store's records, and you work at some of them."}
	}
	return nil
}

// SaveWorkflow saves a new workflow (no code) or a changed one. It is the
// only door, for the same reason as SaveValueRule.
func SaveWorkflow(tenantID, userID, role string, w Workflow) (*Workflow, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	for _, s := range []*string{&w.Code, &w.Name, &w.Field, &w.Value, &w.If, &w.Role, &w.To, &w.Subject, &w.URL, &w.Template, &w.Channel, &w.Host, &w.User, &w.Folder} {
		*s = strings.TrimSpace(*s)
	}
	if w.Name == "" {
		return nil, &RuleProblem{Part: "name", Message: "Name the workflow."}
	}
	if len([]rune(w.Name)) > 120 {
		return nil, &RuleProblem{Part: "name", Message: "The name can be at most 120 characters."}
	}
	if len(w.Message) > 8000 || len(w.Subject) > 300 || len(w.Secret) > 200 || len(w.Columns) > 200 || len(w.Host)+len(w.User)+len(w.Folder) > 1000 || len(w.Password) > 500 || len(w.PrivateKey) > 20000 {
		return nil, &RuleProblem{Part: "message", Message: "This text is too long."}
	}
	if w.Status != "Inactive" {
		w.Status = "Active"
	}
	if err := workflowWriter(tenantID, userID, role, w.Doctype); err != nil {
		return nil, err
	}
	c, err := loadWorkflowCatalog(tenantID, role, w.Doctype)
	if err != nil {
		return nil, err
	}
	if _, problem := compileWorkflow(c, w); problem != nil {
		return nil, problem
	}
	if w.Do == DoCall {
		if err := validateWebhookURL(w.URL); err != nil {
			return nil, &RuleProblem{Part: "url", Message: "This address cannot be used: " + err.Error()}
		}
	}
	if err := w.readyToSend(tenantID, schema, role); err != nil {
		return nil, err
	}
	// The columns are fixed now, by what their writer may see.
	w.Columns = w.columnsOrAll(c)

	tx, err := db.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err := SetAuditActorTx(tx, userID); err != nil {
		return nil, err
	}
	var old Workflow
	if w.Code != "" {
		var status string
		var raw []byte
		if err := tx.QueryRow(fmt.Sprintf(`SELECT COALESCE(status, ''), data FROM %s.documents WHERE id = $1 AND doctype = $2 AND deleted_at IS NULL FOR UPDATE`, schema), w.Code, WorkflowDoctype).Scan(&status, &raw); err != nil {
			return nil, &ValidationError{Code: "GLOBAL-0004", Message: "this workflow no longer exists"}
		}
		var d map[string]interface{}
		_ = json.Unmarshal(raw, &d)
		old = workflowFromData(w.Code, status, d)
		if w.Secret == "" {
			w.Secret = old.Secret // an empty box keeps the key on file
		}
	} else {
		w.Code = NewDocID("WF")
	}
	w.startedAt, w.LastRunAt, w.LastResult = old.startedAt, old.LastRunAt, old.LastResult
	w.NextRunAt = ""
	if w.Status == "Active" && w.When == WhenSchedule {
		w.NextRunAt = nextWorkflowRun(w.Day, w.Time, time.Now()).UTC().Format(workflowStamp)
	}
	if w.Status == "Active" && (old.Status != "Active" || old.trigger() != w.trigger()) {
		// What is already there stays as it is: a workflow acts on what
		// happens from now on.
		if err := tx.QueryRow(`SELECT to_char(LOCALTIMESTAMP, 'YYYY-MM-DD HH24:MI:SS.US')`).Scan(&w.startedAt); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(fmt.Sprintf(`DELETE FROM %s.workflow_records WHERE workflow = $1`, schema), w.Code); err != nil {
			return nil, err
		}
		if w.When == WhenReaches {
			if _, err := tx.Exec(fmt.Sprintf(`
				INSERT INTO %s.workflow_records (workflow, record_id, inside)
				SELECT $1, id, TRUE FROM %s.documents WHERE doctype = $2 AND deleted_at IS NULL AND `+workflowFieldSQL(w.Field)+` = $3`, schema, schema), w.Code, w.Doctype, w.Value); err != nil {
				return nil, err
			}
		}
	}
	body, err := json.Marshal(w)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(fmt.Sprintf(`
		INSERT INTO %s.documents AS d (id, doctype, data, status, created_by) VALUES ($1, $2, $3::jsonb || jsonb_build_object('started_at', $6::text), $4, $5)
		ON CONFLICT (id) DO UPDATE SET data = EXCLUDED.data, status = EXCLUDED.status, updated_at = CURRENT_TIMESTAMP WHERE d.doctype = $2`, schema),
		w.Code, WorkflowDoctype, string(body), w.Status, userID, w.startedAt); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	LogAuditEvent(tenantID, userID, "WORKFLOW_SAVED", "SUCCESS", fmt.Sprintf("%s %q: %s %s, %s", w.Code, w.Name, w.Doctype, w.When, w.Do))
	w.HasSecret, w.Secret = w.Secret != "", ""
	w.HasLogin, w.Login = w.Login != "", ""
	return &w, nil
}

// workflowFieldSQL is a record's field as SQL text. The name was checked
// against the record type's own fields.
func workflowFieldSQL(field string) string {
	if strings.EqualFold(field, "status") {
		return `COALESCE(NULLIF(status, ''), data->>'status')`
	}
	return `data->>` + pq.QuoteLiteral(field)
}

const workflowStamp = "2006-01-02T15:04:05Z"

// nextWorkflowRun is the next time a schedule falls due after a moment, in
// the business's own time.
func nextWorkflowRun(day, clock string, after time.Time) time.Time {
	at := after.In(BusinessLocation())
	var hh, mm int
	_, _ = fmt.Sscanf(clock, "%d:%d", &hh, &mm)
	for i := 0; i <= 32; i++ {
		t := time.Date(at.Year(), at.Month(), at.Day()+i, hh, mm, 0, 0, at.Location())
		if !t.After(after) {
			continue
		}
		if day == workflowEveryDay || day == t.Weekday().String() || (day == workflowMonthStart && t.Day() == 1) {
			return t
		}
	}
	return at.AddDate(0, 0, 1)
}

// ---- what the workflow page offers -------------------------------------------

// WorkflowHelp is everything the workflow page needs for one record type, or
// with none chosen the record types and the ready-made workflows.
type WorkflowHelp struct {
	Types     []WorkflowType      `json:"types,omitempty"`
	Ready     []ReadyWorkflow     `json:"ready,omitempty"`
	Days      []string            `json:"days,omitempty"`
	Roles     []string            `json:"roles,omitempty"`
	Fields    []RuleField         `json:"fields,omitempty"`
	Values    map[string][]string `json:"values,omitempty"` // field -> what it can reach
	Templates []WorkflowTemplate  `json:"templates,omitempty"`
	Channels  []WorkflowTemplate  `json:"channels,omitempty"`
	Functions []formula.Function  `json:"functions,omitempty"`
}

// WorkflowType is a record type a workflow can watch.
type WorkflowType struct {
	Doctype string `json:"doctype"`
	Module  string `json:"module"`
	Items   bool   `json:"items,omitempty"` // an export template can be its file
}

// WorkflowTemplate is a PIM export template, or a channel.
type WorkflowTemplate struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// LoadWorkflowHelp reads it for one person.
func LoadWorkflowHelp(tenantID, userID, role, doctype string) (*WorkflowHelp, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	out := &WorkflowHelp{}
	if doctype == "" {
		out.Days = workflowDays
		out.Functions = formula.Functions()
		err := scanRows(db.DB, fmt.Sprintf(`SELECT name, COALESCE(module_key, '') FROM %s.doctype_meta ORDER BY name`, schema), func(scan func(...interface{}) error) error {
			var t WorkflowType
			if err := scan(&t.Doctype, &t.Module); err != nil {
				return err
			}
			t.Module = reachedModule(tenantID, t.Doctype, t.Module) // 669.3
			if workflowMayUse(t.Doctype) {
				_, t.Items = workflowItemField[t.Doctype]
				out.Types = append(out.Types, t)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		kept := out.Types[:0]
		modules := map[string]bool{}
		for _, t := range out.Types {
			ok, err := RoleReadsEveryRecord(tenantID, role, t.Doctype)
			if err != nil {
				return nil, err
			}
			if on, seen := modules[t.Module]; !seen {
				on, err = IsModuleEnabled(tenantID, t.Module)
				modules[t.Module] = on || err != nil || t.Module == ""
			} else if !on {
				continue
			}
			if ok && modules[t.Module] {
				kept = append(kept, t)
			}
		}
		out.Types = kept
		err = scanRows(db.DB, fmt.Sprintf(`SELECT DISTINCT role FROM %s.role_permissions ORDER BY 1`, schema), func(scan func(...interface{}) error) error {
			var r string
			err := scan(&r)
			out.Roles = append(out.Roles, r)
			return err
		})
		if err != nil {
			return nil, err
		}
		out.Ready = readyWorkflows(out.Types)
		return out, nil
	}

	if err := workflowWriter(tenantID, userID, role, doctype); err != nil {
		return nil, err
	}
	c, err := loadWorkflowCatalog(tenantID, role, doctype)
	if err != nil {
		return nil, err
	}
	out.Fields = c.fields
	if out.Values, err = workflowValues(tenantID, schema, doctype, c); err != nil {
		return nil, err
	}
	if _, ok := workflowItemField[doctype]; ok {
		err := scanRows(db.DB, fmt.Sprintf(`SELECT id, COALESCE(NULLIF(data->>'name', ''), id) FROM %s.documents WHERE doctype = 'PIMExportTemplate' AND deleted_at IS NULL AND COALESCE(status, '') <> 'Inactive' ORDER BY 2`, schema), func(scan func(...interface{}) error) error {
			var t WorkflowTemplate
			err := scan(&t.Code, &t.Name)
			out.Templates = append(out.Templates, t)
			return err
		})
		if err != nil {
			return nil, err
		}
		if out.Channels, err = workflowChannels(schema); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// workflowValues is what each field with a few set values can reach: its
// choices, and for a status whatever records hold now.
func workflowValues(tenantID, schema, doctype string, c *ruleCatalog) (map[string][]string, error) {
	fields, err := GetDocTypeMeta(tenantID, doctype)
	if err != nil {
		return nil, err
	}
	out := map[string][]string{}
	for _, f := range fields {
		if s, ok := c.byName[strings.ToLower(f.Fieldname)]; !ok || s.kind != "doc" {
			continue
		}
		if f.Fieldtype == "Select" {
			for _, o := range strings.Split(f.Options, ",") {
				if o = strings.TrimSpace(o); o != "" {
					out[f.Fieldname] = append(out[f.Fieldname], o)
				}
			}
		} else if strings.HasSuffix(f.Fieldname, "_stage") || strings.HasSuffix(f.Fieldname, "status") {
			out[f.Fieldname] = []string{}
		}
	}
	if _, ok := out["status"]; !ok {
		out["status"] = []string{}
	}
	for field, options := range out {
		if len(options) > 0 && field != "status" {
			continue
		}
		seen := map[string]bool{}
		for _, o := range options {
			seen[o] = true
		}
		err := scanRows(db.DB, fmt.Sprintf(`SELECT DISTINCT `+workflowFieldSQL(field)+` FROM %s.documents WHERE doctype = $1 AND deleted_at IS NULL LIMIT 60`, schema), func(scan func(...interface{}) error) error {
			var v *string
			if err := scan(&v); err != nil {
				return err
			}
			if v != nil && *v != "" && !seen[*v] {
				seen[*v] = true
				options = append(options, *v)
			}
			return nil
		}, doctype)
		if err != nil {
			return nil, err
		}
		out[field] = options
	}
	if doctype == "PIMWorkflowRun" { // every stage of every approval path, also one no item has reached
		defs, err := ListPIMWorkflowDefinitions(tenantID)
		if err != nil {
			return nil, err
		}
		stages := map[string]bool{}
		for _, d := range defs {
			for _, s := range d.Stages {
				stages[s.StageCode] = true
			}
		}
		for _, s := range out["current_stage"] {
			stages[s] = true
		}
		all := make([]string, 0, len(stages))
		for s := range stages {
			all = append(all, s)
		}
		sort.Strings(all)
		out["current_stage"] = all
	}
	return out, nil
}

// ReadyWorkflow is one suggested for a module the business uses.
type ReadyWorkflow struct {
	Module   string   `json:"module"`
	Workflow Workflow `json:"workflow"`
	// Open is set when something must still be chosen, so the page opens
	// instead of switching it on.
	Open bool `json:"open"`
}

// readyList is the workflows most businesses want, one to three a module
// (every module whose records move on by themselves, 556.18). Each is off
// until someone switches it on.
var readyList = []ReadyWorkflow{
	{Module: "oms", Workflow: Workflow{Name: "Order on hold", Doctype: "SalesOrder", When: WhenReaches, Field: "order_status", Value: "On Hold",
		Do: DoTask, Each: true, Role: "Store Manager", Subject: "Order {id} is on hold", Message: "{hold_reason}"}},
	{Module: "oms", Workflow: Workflow{Name: "Return asked for", Doctype: "ReturnRequest", When: WhenReaches, Field: "status", Value: "Requested",
		Do: DoTask, Each: true, Role: "Store Manager", Subject: "Decide return {id}", Message: "Order {original_order_id} {reason}"}},
	{Module: "procurement", Workflow: Workflow{Name: "PO approved, send to vendor", Doctype: "PurchaseOrder", When: WhenReaches, Field: "status", Value: "Approved",
		Do: DoTask, Each: true, Role: "Store Manager", Subject: "Send PO {first(po_number, id)} to {vendor}", Message: "Expected {expected_delivery_date}"}},
	{Module: "procurement", Workflow: Workflow{Name: "Vendor bills due this week", Doctype: "VendorInvoice", When: WhenSchedule, Field: "status", Value: "Approved", Day: "Monday", Time: "09:00",
		If: "due_date IS NOT EMPTY AND days(today(), due_date) <= 7", Do: DoEmail, File: FileList, Columns: []string{"invoice_number", "vendor_id", "invoice_amount", "due_date", "status"},
		Subject: "Vendor bills due this week", Message: "The bills to pay this week are attached."}, Open: true},
	{Module: "inventory", Workflow: Workflow{Name: "Transfers still on the way", Doctype: "TransferOrder", When: WhenSchedule, Field: "status", Value: "Dispatched", Day: workflowEveryDay, Time: "10:00",
		Do: DoTask, Role: "Store Manager", Subject: "Receive transfer {first(transfer_number, id)}", Message: "From {from_warehouse} to {to_warehouse}"}},
	{Module: "pim", Workflow: Workflow{Name: "Certified items to a marketplace", Doctype: "PIMWorkflowRun", When: WhenReaches, Field: "current_stage",
		Do: DoEmail, File: FileTemplate, Format: "xlsx", Subject: "New items", Message: "The new items are attached."}, Open: true},
	{Module: "manufacturing", Workflow: Workflow{Name: "Production done", Doctype: "ProductionOrder", When: WhenReaches, Field: "status", Value: "Completed",
		Do: DoTask, Each: true, Role: "Store Manager", Subject: "Bill or send production order {id}", Message: "{completed_qty} made at {location}"}},
	{Module: "hr", Workflow: Workflow{Name: "New joiner", Doctype: "Employee", When: WhenAdded,
		Do: DoTask, Each: true, Role: "HR/Admin", Subject: "Set up {name}", Message: "{designation} at {location}, from {date_of_joining}: ID card, bank details, login"}},
	{Module: "hr", Workflow: Workflow{Name: "Offer accepted", Doctype: "JobOffer", When: WhenReaches, Field: "status", Value: "Accepted",
		Do: DoTask, Each: true, Role: "HR/Admin", Subject: "Make the joiner for offer {id}", Message: "{applicant}, joining {joining_date}"}},
	{Module: "oms", Workflow: Workflow{Name: "Courier could not deliver", Doctype: "NDRCase", When: WhenReaches, Field: "status", Value: "Open",
		Do: DoTask, Each: true, Role: "Store Manager", Subject: "Call the customer: {first(code, id)}", Message: "{reason}"}},
	{Module: "pim", Workflow: Workflow{Name: "Certified items to a channel", Doctype: "PIMWorkflowRun", When: WhenReaches, Field: "current_stage", Do: DoPublish}, Open: true},
	{Module: "sales", Workflow: Workflow{Name: "Till closed with a difference", Doctype: "POSSession", When: WhenReaches, Field: "status", Value: "Closed", If: "variance IS NOT EMPTY AND variance <> 0",
		Do: DoTask, Each: true, Role: "Store Manager", Subject: "Till at {location} is off by {variance}", Message: "{cashier}: {variance_reason}"}},
	{Module: "sales", Workflow: Workflow{Name: "Customer bills past due", Doctype: "SalesInvoice", When: WhenSchedule, Field: "status", Value: "Approved", Day: "Monday", Time: "09:00",
		If: "due_date IS NOT EMPTY AND days(today(), due_date) < 0", Do: DoEmail, File: FileList, Columns: []string{"invoice_number", "customer", "total_amount", "due_date"},
		Subject: "Customer bills past due", Message: "The bills past their due date are attached."}, Open: true},
	{Module: "crm_loyalty", Workflow: Workflow{Name: "Quotations about to lapse", Doctype: "SalesQuotation", When: WhenSchedule, Field: "status", Value: "Approved", Day: workflowEveryDay, Time: "10:00",
		If: "valid_until IS NOT EMPTY AND days(today(), valid_until) <= 3", Do: DoTask, Role: "Store Manager", Subject: "Follow up quotation {id}", Message: "{customer}, valid until {valid_until}"}},
	{Module: "finance", Workflow: Workflow{Name: "Vendor payment approved", Doctype: "PaymentProposal", When: WhenReaches, Field: "status", Value: "Approved",
		Do: DoTask, Each: true, Role: "Accountant", Subject: "Pay proposal {first(proposal_number, id)}", Message: "Total {total_amount}"}},
	{Module: "finance", Workflow: Workflow{Name: "GST credit missing in 2B", Doctype: "Gstr2bLine", When: WhenReaches, Field: "status", Value: "In books not in 2B",
		Do: DoTask, Role: "Accountant", Subject: "Ask {supplier_name} to file bill {doc_number}", Message: "{supplier_name}: {doc_number}, GST {tax}"}},
	{Module: "expenses", Workflow: Workflow{Name: "Expense claim approved", Doctype: "ExpenseClaim", When: WhenReaches, Field: "status", Value: "Approved",
		Do: DoTask, Each: true, Role: "Accountant", Subject: "Pay claim {first(code, id)}", Message: "{employee_id}: {amount}, {purpose}"}},
	{Module: "quality", Workflow: Workflow{Name: "Goods to inspect", Doctype: "InspectionLot", When: WhenReaches, Field: "status", Value: "Pending",
		Do: DoTask, Each: true, Role: "Store Manager", Subject: "Inspect {sku}", Message: "{qty} from {vendor}, {reason}"}},
	{Module: "quality", Workflow: Workflow{Name: "Machine service due", Doctype: "MaintenanceOrder", When: WhenSchedule, Field: "status", Value: "Scheduled", Day: workflowEveryDay, Time: "08:00",
		If: "scheduled_date IS NOT EMPTY AND days(today(), scheduled_date) <= 0", Do: DoTask, Role: "Store Manager", Subject: "Service {asset}", Message: "{description}"}},
	{Module: "rfq", Workflow: Workflow{Name: "Vendor quotes to compare", Doctype: "RFQ", When: WhenSchedule, Field: "status", Value: "Sent", Day: workflowEveryDay, Time: "10:00",
		If: "response_due_date IS NOT EMPTY AND days(today(), response_due_date) < 0", Do: DoTask, Role: "Store Manager", Subject: "Compare quotes for {first(code, id)}", Message: "{description}"}},
	{Module: "master_data", Workflow: Workflow{Name: "Batches near expiry", Doctype: "Batch", When: WhenSchedule, Field: "status", Value: "Active", Day: "Monday", Time: "09:00",
		If: "expiry_date IS NOT EMPTY AND days(today(), expiry_date) <= 30", Do: DoEmail, File: FileList, Columns: []string{"batch_no", "item", "location", "expiry_date", "received_qty"},
		Subject: "Batches near expiry", Message: "The batches to sell first are attached."}, Open: true},
	{Module: "wms", Workflow: Workflow{Name: "Help asked on the floor", Doctype: "FloorAssistRequest", When: WhenReaches, Field: "status", Value: "Open",
		Do: DoTask, Each: true, Role: "Store Manager", Subject: "Help needed: {request}", Message: "Task {task}"}},
	{Module: "assets", Workflow: Workflow{Name: "New asset to tag", Doctype: "Asset", When: WhenReaches, Field: "status", Value: "Capitalised",
		Do: DoTask, Each: true, Role: "Store Manager", Subject: "Tag asset {first(code, id)}", Message: "{item_code} at {location}"}},
	{Module: "custom_orders", Workflow: Workflow{Name: "Custom order to make", Doctype: "CustomOrderQuote", When: WhenAdded,
		Do: DoTask, Each: true, Role: "Store Manager", Subject: "Make {description}", Message: "{customer_name}, order {order_id}"}},
	{Module: "service", Workflow: Workflow{Name: "Service contracts ending", Doctype: "ServiceContract", When: WhenSchedule, Field: "status", Value: "Active", Day: workflowMonthStart, Time: "09:00",
		If: "end_date IS NOT EMPTY AND days(today(), end_date) <= 31", Do: DoTask, Role: "Store Manager", Subject: "Renew the contract of {customer}", Message: "{customer}: ends {end_date}"}},
	{Module: "service", Workflow: Workflow{Name: "Urgent service ticket", Doctype: "ServiceTicket", When: WhenAdded, If: `priority IN ("High", "Urgent", "Critical")`,
		Do: DoTask, Each: true, Role: "Store Manager", Subject: "Urgent: {description}", Message: "Ticket {id}, {customer}"}},
}

func readyWorkflows(types []WorkflowType) []ReadyWorkflow {
	have := map[string]bool{}
	for _, t := range types {
		have[t.Doctype] = true
	}
	var out []ReadyWorkflow
	for _, r := range readyList {
		if have[r.Workflow.Doctype] {
			out = append(out, r)
		}
	}
	return out
}
