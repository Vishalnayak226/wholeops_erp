// engines: repeated corrections - the same correction made again and again, and
// the one setting or master change that ends it.

package engines

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"wholeops_erp/db"

	"github.com/lib/pq"
)

// Item 647.5 (ask 647, smarter ERP). People correct what the ERP filled in: the
// due date of one vendor's bills, the rate of one item, the quantity it told
// them to order. Each correction is right and each is lost. This reads them back
// from the audit trail and the planner's reviewed lines, and where the same
// correction was made on enough documents it names the one place to fix.
//
// Only fields the ERP fills from a master are read (correctionRules), so every
// row has a fix that really ends it. Nothing is changed here: a person opens
// the record and decides. Corrections by jobs are not counted, nor cancelled
// documents, and a document counts once however often it was edited. The day of
// a fix is the day the record was last saved, the nearest thing kept.

// RepeatedCorrectionsReportID is the report's id.
const RepeatedCorrectionsReportID = "repeated-corrections"

const (
	correctionMinCases = 4
	correctionDays     = 90
	correctionMaxRows  = 50000

	// A row nobody acts on for this long needs twice the documents to stay.
	correctionQuietDays = 60

	correctionToDo  = "To do"
	correctionFixed = "Fixed"
	correctionLeft  = "Left alone"
)

// correctionRule is one field people correct, and the master that fills it.
type correctionRule struct {
	Doctype string
	Field   string // a header field, or the field of a line when Lines is set
	Lines   string
	What    string // "Bill due date"
	Party   string // Vendor or Customer
	Refs    []string
	Dates   []string // the date a corrected due date is counted from
}

var correctionRules = []correctionRule{
	{Doctype: "VendorInvoice", Field: "due_date", What: "Bill due date", Party: "Vendor", Refs: []string{"vendor_id", "vendor"}, Dates: []string{"invoice_date", "vendor_invoice_date"}},
	{Doctype: "SalesInvoice", Field: "due_date", What: "Invoice due date", Party: "Customer", Refs: []string{"customer_id", "customer"}, Dates: []string{"invoice_date"}},
	{Doctype: "SalesInvoice", Field: "payment_term", What: "Invoice payment term", Party: "Customer", Refs: []string{"customer_id", "customer"}},
	{Doctype: "SalesOrder", Field: "payment_term", What: "Order payment term", Party: "Customer", Refs: []string{"customer_id"}},
	{Doctype: "PurchaseOrder", Field: "rate", Lines: "items", What: "Order rate", Party: "Vendor", Refs: []string{"vendor", "vendor_id"}},
}

const correctionOrderQty = "Suggested quantity"

// correctionCase is one document's correction.
type correctionCase struct {
	Doctype, ID, Who, Day string
	Old, New              string
	dir                   string  // later, earlier, up, down, or the new value itself
	num                   float64 // days from the document date, the new rate or the new quantity
}

// repeatedCorrection is one correction seen on enough documents.
type repeatedCorrection struct {
	What, Party, PartyDoctype, PartyID, Item, Store string
	Dir                                             string
	Cases                                           []correctionCase
	Opposite                                        int
	Usual, Do                                       string
	FixDoctype, FixID, FixName                      string
	Shown                                           string // the day it had enough cases
	FixedOn                                         string // "" while it is still to do
	After                                           int    // the cases after the fix
}

func (c repeatedCorrection) key() string {
	parts := []string{c.What}
	for _, s := range []string{c.Party, c.Item, c.Store} {
		if s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(append(parts, c.Dir), " · ")
}

func (c repeatedCorrection) people() int {
	who := map[string]bool{}
	for _, k := range c.Cases {
		who[k.Who] = true
	}
	return len(who)
}

func (c repeatedCorrection) state() string {
	if c.FixedOn != "" {
		return correctionFixed
	}
	since, err := time.Parse("2006-01-02", c.Shown)
	if err == nil && len(c.Cases) < 2*correctionMinCases && since.AddDate(0, 0, correctionQuietDays).Format("2006-01-02") <= BusinessToday() {
		return correctionLeft
	}
	return correctionToDo
}

func init() {
	reportQuestions[RepeatedCorrectionsReportID] = reportQuestion{"What do people keep correcting, and what ends it?",
		"The same correction made on four or more documents - a due date, a payment term, a rate, a suggested quantity - with the one record to change."}
	RegisterReport(ReportDefinition{ID: RepeatedCorrectionsReportID, Label: "Repeated corrections", Category: "Admin", StoreKey: "-",
		Params: []ReportParam{{Key: "from", Label: "From (blank: last 90 days)", Type: "date"}, {Key: "to", Label: "To", Type: "date"},
			{Key: "show", Label: "Show", Type: "select", Options: strings.Join([]string{correctionToDo, correctionFixed, correctionLeft, "All"}, ",")}},
		Columns: []ReportColumn{{Key: "correction", Label: "Correction"}, {Key: "what", Label: "Field"}, {Key: "party", Label: "Vendor, customer or store"},
			{Key: "item", Label: "Item"}, {Key: "cases", Label: "Documents"}, {Key: "opposite", Label: "Other way"}, {Key: "people", Label: "People"},
			{Key: "usual", Label: "Usual change"}, {Key: "last", Label: "Last"}, {Key: "fix", Label: "Fix in", Type: "doclink"}, {Key: "do", Label: "Change"},
			{Key: "state", Label: "Status"}},
		Run: repeatedCorrectionsReport, HasDrillDown: true, DrillDown: repeatedCorrectionCases})
}

func correctionWindow(p map[string]string) (string, string, error) {
	if err := reportDates(p, "from", "to"); err != nil {
		return "", "", err
	}
	from, to := strings.TrimSpace(p["from"]), strings.TrimSpace(p["to"])
	if to == "" {
		to = BusinessToday()
	}
	if from == "" {
		end, err := time.Parse("2006-01-02", to)
		if err != nil {
			return "", "", err
		}
		from = end.AddDate(0, 0, -correctionDays).Format("2006-01-02")
	}
	return from, to, nil
}

func repeatedCorrectionsReport(tenantID string, p map[string]string) ([]map[string]interface{}, error) {
	from, to, err := correctionWindow(p)
	if err != nil {
		return nil, err
	}
	found, err := repeatedCorrections(tenantID, from, to)
	if err != nil {
		return nil, err
	}
	show := firstNonEmpty(strings.TrimSpace(p["show"]), correctionToDo)
	if show != correctionToDo && show != correctionFixed && show != correctionLeft && show != "All" {
		return nil, &ValidationError{Code: "GLOBAL-0002", SubFor: "show", Message: fmt.Sprintf("%q is not one of the choices", show)}
	}
	out := []map[string]interface{}{}
	for _, c := range found {
		if show != "All" && c.state() != show {
			continue
		}
		out = append(out, map[string]interface{}{"correction": c.key(), "what": c.What, "party": firstNonEmpty(c.Party, c.Store), "item": c.Item,
			"cases": len(c.Cases), "opposite": c.Opposite, "people": c.people(), "usual": c.Usual, "last": c.Cases[len(c.Cases)-1].Day,
			"fix": c.FixName, "fix_doctype": c.FixDoctype, "fix_id": c.FixID, "do": c.Do, "state": c.state()})
	}
	return out, nil
}

func repeatedCorrectionCases(tenantID, rowKey string, p map[string]string) ([]map[string]interface{}, error) {
	from, to, err := correctionWindow(p)
	if err != nil {
		return nil, err
	}
	found, err := repeatedCorrections(tenantID, from, to)
	if err != nil {
		return nil, err
	}
	out := []map[string]interface{}{}
	for _, c := range found {
		if c.key() != rowKey {
			continue
		}
		for i := len(c.Cases) - 1; i >= 0; i-- {
			k := c.Cases[i]
			out = append(out, map[string]interface{}{"date": k.Day, "record": k.ID, "record_doctype": k.Doctype, "record_id": k.ID,
				"old": k.Old, "new": k.New, "who": k.Who})
		}
	}
	return out, nil
}

// repeatedCorrections is every correction made the same way on enough documents
// between two days, the most repeated first.
func repeatedCorrections(tenantID, from, to string) ([]repeatedCorrection, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	groups := map[string][]correctionCase{}
	if err := correctionEdits(schema, from, to, groups); err != nil {
		return nil, err
	}
	if err := correctionQuantities(schema, from, to, groups); err != nil {
		return nil, err
	}
	out := []repeatedCorrection{}
	for _, key := range sortedStringKeys(groups) {
		cases, opposite := sameWay(groups[key])
		if len(cases) < correctionMinCases || opposite*4 > len(cases) {
			continue
		}
		part := strings.Split(key, "\x1f") // what, party ref, item
		c := repeatedCorrection{What: part[0], Item: part[2], Dir: cases[0].dir, Cases: cases, Opposite: opposite, Shown: cases[correctionMinCases-1].Day}
		if c.What == correctionOrderQty {
			c.Store = part[1]
			err = proposeReorderFix(schema, &c)
		} else {
			err = proposePartyFix(tenantID, schema, part[1], &c)
		}
		if err != nil {
			return nil, err
		}
		if c.FixedOn != "" {
			for _, k := range cases {
				if k.Day > c.FixedOn {
					c.After++
				}
			}
		}
		out = append(out, c)
	}
	sort.SliceStable(out, func(i, j int) bool { return len(out[i].Cases) > len(out[j].Cases) })
	return out, nil
}

// sameWay keeps the cases of the commonest direction, oldest first, and counts
// the rest.
func sameWay(all []correctionCase) ([]correctionCase, int) {
	n := map[string]int{}
	best := ""
	for _, c := range all {
		n[c.dir]++
	}
	for _, d := range sortedStringKeys(n) {
		if best == "" || n[d] > n[best] {
			best = d
		}
	}
	keep := []correctionCase{}
	for _, c := range all {
		if c.dir == best {
			keep = append(keep, c)
		}
	}
	sort.SliceStable(keep, func(i, j int) bool { return keep[i].Day < keep[j].Day })
	return keep, len(all) - len(keep)
}

type correctionEdit struct {
	doctype, id, who, day string
	fields                map[string]auditFieldChange
}

// correctionEdits reads the edits people made to the fields in correctionRules
// and adds one case a document (the first old value to the last new one).
func correctionEdits(schema, from, to string, groups map[string][]correctionCase) error {
	actions, fields := []string{}, []string{}
	seen := map[string]bool{}
	for _, r := range correctionRules {
		f := r.Field
		if r.Lines != "" {
			f = r.Lines
		}
		if a := "UPDATE_" + r.Doctype; !seen[a] {
			seen[a] = true
			actions = append(actions, a)
		}
		if like := `%"` + f + `": {%`; !seen[like] {
			seen[like] = true
			fields = append(fields, like)
		}
	}
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT substring(a.action from 8), COALESCE(a.entity_id, ''), COALESCE(NULLIF(u.username, ''), a.user_id),
		       public.erp_local_date(a.created_at)::text, a.details
		  FROM %[1]s.audit_logs a LEFT JOIN %[1]s.users u ON u.id = a.user_id
		 WHERE a.action = ANY($1) AND a.details LIKE 'Fields changed: %%' AND a.details LIKE ANY($2)
		   AND a.created_at >= public.erp_day_start($3::date) AND a.created_at < public.erp_day_start($4::date + 1)
		   AND COALESCE(a.user_id, '') NOT IN ('', 'system') AND a.user_id NOT LIKE 'system:%%'
		 ORDER BY a.created_at, a.seq LIMIT %[2]d`, schema, correctionMaxRows+1), pq.Array(actions), pq.Array(fields), from, to)
	if err != nil {
		return err
	}
	defer rows.Close()
	var edits []correctionEdit
	ids := map[string]bool{}
	n := 0
	for rows.Next() {
		var e correctionEdit
		var details string
		if err := rows.Scan(&e.doctype, &e.id, &e.who, &e.day, &details); err != nil {
			return err
		}
		if n++; n > correctionMaxRows {
			return reportReadStopped(correctionMaxRows)
		}
		id, changes := parseAuditFieldChanges(details)
		if e.id = firstNonEmpty(e.id, id); e.id == "" {
			continue
		}
		e.fields = map[string]auditFieldChange{}
		for _, ch := range changes {
			e.fields[ch.Field] = ch
		}
		edits = append(edits, e)
		ids[e.id] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	docs, err := correctionDocs(schema, sortedStringKeys(ids))
	if err != nil {
		return err
	}
	type net struct {
		first, last, who, day string
	}
	for _, r := range correctionRules {
		// One document and item: its first old value and its last new one.
		nets, order := map[string]*net{}, []string{}
		add := func(id, sku, old, now string, e correctionEdit) {
			k := id + "\x1f" + sku
			if nets[k] == nil {
				nets[k] = &net{first: old}
				order = append(order, k)
			}
			nets[k].last, nets[k].who, nets[k].day = now, e.who, e.day
		}
		for _, e := range edits {
			if e.doctype != r.Doctype || docs[e.id] == nil {
				continue
			}
			if r.Lines == "" {
				if ch, ok := e.fields[r.Field]; ok {
					add(e.id, "", ch.Old, ch.New, e)
				}
				continue
			}
			ch, ok := e.fields[r.Lines]
			if !ok {
				continue
			}
			was, now := lineValues(ch.Old, r.Field), lineValues(ch.New, r.Field)
			for _, sku := range sortedStringKeys(now) {
				if old, had := was[sku]; had && old != now[sku] {
					add(e.id, sku, money(old), money(now[sku]), e)
				}
			}
		}
		for _, k := range order {
			part := strings.SplitN(k, "\x1f", 2)
			doc := docs[part[0]]
			ref := ""
			for _, f := range r.Refs {
				if ref == "" {
					ref = strings.TrimSpace(strField(doc, f))
				}
			}
			c, ok := correctionOf(r, doc, nets[k].first, nets[k].last)
			if ref == "" || !ok {
				continue
			}
			c.Doctype, c.ID, c.Who, c.Day = r.Doctype, part[0], nets[k].who, nets[k].day
			g := r.What + "\x1f" + ref + "\x1f" + part[1]
			groups[g] = append(groups[g], c)
		}
	}
	return nil
}

// correctionOf turns a document's net change into a case, or says it is none:
// a value first filled in or put back is not a correction.
func correctionOf(r correctionRule, doc map[string]interface{}, old, now string) (correctionCase, bool) {
	c := correctionCase{Old: auditTrailValue(old), New: auditTrailValue(now)}
	was, is := strings.TrimSpace(old), strings.TrimSpace(now)
	if is == "" || was == is {
		return c, false
	}
	switch {
	case r.Lines != "":
		a, b := unusualNum(was), unusualNum(is)
		if a <= 0 || b <= 0 {
			return c, false
		}
		c.dir, c.num = "up", b
		if b < a {
			c.dir = "down"
		}
	case len(r.Dates) > 0:
		a, okA := correctionDay(was)
		b, okB := correctionDay(is)
		if !okA || !okB || a.Equal(b) {
			return c, false
		}
		c.dir, c.num = "later", -1
		if b.Before(a) {
			c.dir = "earlier"
		}
		for _, f := range r.Dates {
			if on, ok := correctionDay(strField(doc, f)); ok {
				c.num = math.Round(b.Sub(on).Hours() / 24)
				break
			}
		}
	default:
		c.dir = is
	}
	return c, true
}

func correctionDay(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if len(s) > 10 {
		s = s[:10]
	}
	t, err := time.Parse("2006-01-02", s)
	return t, err == nil
}

// lineValues is a line list's value by item. An item on two lines is left out:
// which line was corrected cannot be told.
func lineValues(v, field string) map[string]float64 {
	lines, err := reqLinesOf(v)
	out := map[string]float64{}
	if err != nil {
		return out
	}
	twice := map[string]bool{}
	for _, l := range lines {
		sku := strings.TrimSpace(strField(l, "sku"))
		if _, had := out[sku]; had || sku == "" {
			twice[sku] = true
			continue
		}
		out[sku] = numFromInterface(l[field])
	}
	for sku := range twice {
		delete(out, sku)
	}
	return out
}

// correctionDocs is the live, not cancelled documents among ids.
func correctionDocs(schema string, ids []string) (map[string]map[string]interface{}, error) {
	out := map[string]map[string]interface{}{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT id, data FROM %s.documents
		WHERE id = ANY($1) AND deleted_at IS NULL AND status <> 'Cancelled'`, schema), pq.Array(ids))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var raw []byte
		if err := rows.Scan(&id, &raw); err != nil {
			return nil, err
		}
		d := map[string]interface{}{}
		if json.Unmarshal(raw, &d) == nil {
			out[id] = d
		}
	}
	return out, rows.Err()
}

// correctionQuantities adds the planned lines whose quantity a planner changed.
func correctionQuantities(schema, from, to string, groups map[string][]correctionCase) error {
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT * FROM (
			SELECT p.id, COALESCE(p.data->>'location', ''), COALESCE(p.data->>'sku', ''),
			       COALESCE(NULLIF(p.data->>'original_qty', ''), NULLIF(p.data->>'suggested_qty', ''), '0')::float8 AS was,
			       COALESCE(NULLIF(p.data->>'approved_qty', ''), '0')::float8 AS now,
			       COALESCE(NULLIF(u.username, ''), p.data->>'reviewed_by', ''),
			       public.erp_local_date((p.data->>'reviewed_at')::timestamptz::timestamp)::text AS day
			  FROM %[1]s.documents p LEFT JOIN %[1]s.users u ON u.id = p.data->>'reviewed_by'
			 WHERE p.doctype = 'SupplyProposal' AND p.deleted_at IS NULL AND p.data->>'overridden' = 'true'
			   AND COALESCE(p.data->>'reviewed_at', '') ~ '^\d{4}-\d{2}-\d{2}T'
		) x WHERE was > 0 AND now > 0 AND was <> now AND day >= $1 AND day <= $2 ORDER BY day, 1 LIMIT %[2]d`, schema, correctionMaxRows), from, to)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, loc, sku string
		var was, now float64
		c := correctionCase{Doctype: "SupplyProposal", dir: "up"}
		if err := rows.Scan(&id, &loc, &sku, &was, &now, &c.Who, &c.Day); err != nil {
			return err
		}
		c.ID, c.Old, c.New, c.num = id, unusualQtyText(was), unusualQtyText(now), now
		if now < was {
			c.dir = "down"
		}
		g := correctionOrderQty + "\x1f" + loc + "\x1f" + sku
		groups[g] = append(groups[g], c)
	}
	return rows.Err()
}

func correctionMedian(cases []correctionCase) float64 {
	v := []float64{}
	for _, c := range cases {
		if c.num >= 0 {
			v = append(v, c.num)
		}
	}
	if len(v) == 0 {
		return -1
	}
	sort.Float64s(v)
	return v[(len(v)-1)/2]
}

// proposePartyFix names the vendor or customer change that ends it, and says
// when it is already made.
func proposePartyFix(tenantID, schema, ref string, c *repeatedCorrection) error {
	rule := correctionRule{}
	for _, r := range correctionRules {
		if r.What == c.What {
			rule = r
		}
	}
	c.PartyDoctype, c.PartyID, c.Party = rule.Party, ref, ref
	var raw []byte
	var changed string
	err := db.DB.QueryRow(fmt.Sprintf(`SELECT id, data, public.erp_local_date(COALESCE(updated_at, created_at)::timestamp)::text FROM %s.documents
		WHERE doctype = $1 AND deleted_at IS NULL AND (id = $2 OR data->>'code' = $2)
		ORDER BY CASE WHEN id = $2 THEN 0 ELSE 1 END LIMIT 1`, schema), rule.Party, ref).Scan(&c.PartyID, &raw, &changed)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	party := map[string]interface{}{}
	_ = json.Unmarshal(raw, &party)
	c.Party = firstNonEmpty(strField(party, "name"), ref)
	c.FixDoctype, c.FixID, c.FixName = rule.Party, c.PartyID, c.Party
	usual := correctionMedian(c.Cases)
	switch {
	case rule.Lines != "":
		c.Usual = fmt.Sprintf("%s, to %s", c.Dir, money(usual))
		c.Do = "Price agreement at " + money(usual)
		today := BusinessToday()
		for _, a := range loadVendorAgreementRows(tenantID, ref) {
			if a.SKU != c.Item || (a.from() != "" && a.from() > today) || (a.to() != "" && a.to() < today) || math.Abs(a.Price-usual) > usual/100 {
				continue
			}
			id, _, _ := strings.Cut(a.RuleID, "#")
			c.FixDoctype, c.FixID, c.FixName, c.FixedOn = "PriceListVersion", id, id, firstNonEmpty(a.from(), changed)
			break
		}
	case len(rule.Dates) > 0:
		if usual < 0 {
			c.Usual, c.Do = c.Dir, "Payment term"
			return nil
		}
		c.Usual = fmt.Sprintf("%s, to %.0f days", c.Dir, usual)
		term, days, err := paymentTermOfDays(schema, usual, strField(party, "payment_term"))
		if err != nil {
			return err
		}
		c.Do = fmt.Sprintf("Payment term of %.0f days", usual)
		if term != "" {
			c.Do = "Payment term: " + term
		}
		if days {
			c.FixedOn = changed
		}
	default:
		c.Usual, c.Do = "to "+c.Dir, "Payment term: "+c.Dir
		if strings.EqualFold(strField(party, "payment_term"), c.Dir) {
			c.FixedOn = changed
		}
	}
	return nil
}

// paymentTermOfDays is the active term of that many days ("" when none), and
// whether the party already has it.
func paymentTermOfDays(schema string, days float64, now string) (string, bool, error) {
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT COALESCE(NULLIF(data->>'code', ''), id), COALESCE(NULLIF(data->>'name', ''), id), data->>'net_days'
		FROM %s.documents WHERE doctype = 'PaymentTerm' AND deleted_at IS NULL AND status = 'Active'
		  AND COALESCE(data->>'end_of_month', '') <> 'Yes' ORDER BY id`, schema))
	if err != nil {
		return "", false, err
	}
	defer rows.Close()
	name := ""
	for rows.Next() {
		var code, label string
		var net sql.NullString
		if err := rows.Scan(&code, &label, &net); err != nil {
			return "", false, err
		}
		if !net.Valid || unusualNum(net.String) != days {
			continue
		}
		if now != "" && strings.EqualFold(code, now) {
			return label, true, rows.Err()
		}
		if name == "" {
			name = label
		}
	}
	return name, false, rows.Err()
}

// proposeReorderFix names the item's reorder setting at the store.
func proposeReorderFix(schema string, c *repeatedCorrection) error {
	usual := correctionMedian(c.Cases)
	c.Usual = fmt.Sprintf("%s, to %s", c.Dir, unusualQtyText(usual))
	c.Do = "Lower the max stock or safety stock"
	field := "max_stock_qty"
	if c.Dir == "up" {
		c.Do, field = "Min order qty "+unusualQtyText(usual), "min_order_qty"
	}
	c.FixDoctype, c.FixName = "", "New reorder setting"
	var id, code, changed, set string
	err := db.DB.QueryRow(fmt.Sprintf(`
		SELECT r.id, COALESCE(NULLIF(r.data->>'code', ''), r.id), public.erp_local_date(COALESCE(r.updated_at, r.created_at)::timestamp)::text, COALESCE(r.data->>$3::text, '')
		  FROM %[1]s.documents r
		 WHERE r.doctype = 'ReorderPointConfig' AND r.deleted_at IS NULL AND r.status = 'Active' AND upper(r.data->>'item') = upper($1)
		   AND (r.data->>'location_code' = $2 OR r.data->>'location_code' IN (SELECT id FROM %[1]s.documents WHERE doctype = 'Location' AND data->>'code' = $2)
		        OR r.data->>'location_code' IN (SELECT data->>'code' FROM %[1]s.documents WHERE doctype = 'Location' AND id = $2))
		 ORDER BY r.id LIMIT 1`, schema), c.Item, c.Store, field).Scan(&id, &code, &changed, &set)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	c.FixDoctype, c.FixID, c.FixName = "ReorderPointConfig", id, code
	has := unusualNum(set)
	if (c.Dir == "up" && has >= usual) || (c.Dir == "down" && has > 0 && has <= usual) {
		c.FixedOn = changed
	}
	return nil
}
