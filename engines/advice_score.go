// engines: advice that is scored - what the ERP suggested, whether people took
// it, and whether it turned out right.

package engines

import (
	"fmt"
	"strings"
	"time"

	"wholeops_erp/db"

	"github.com/lib/pq"
)

// Item 647.6 (ask 647, smarter ERP), the redistribution outcome (323.26) for
// every kind of advice. Nothing new is stored for advice that already keeps its
// answer; only the save warnings needed a table (unusual_warnings.go).
//
//	kind                 taken              right when
//	Buy, Transfer, Make  converted          half of it sold there within 60 days
//	                     refused            the item ran out there within 60 days
//	Markdown             scheduled          it sold faster than the same number of days before
//	                     cancelled          nothing sold in the 60 days after
//	Repeated correction  the record fixed   nobody corrected it again for 30 days
//	Save warning         went back          they did not save the same thing minutes later
//	                     saved anyway       never: the value was meant
//
// Right and wrong are about the advice, not the person: refusing a reorder for
// an item that then sold out means the advice was right. Too early is said
// until the days have passed.
//
// Advice people keep turning down, or that keeps being wrong, is shown less and
// never hidden without a word: reorder lines go last with the count (adviceDoubts),
// a cancelled markdown item is left out of the next drafts and counted there, a
// warning needs a value further out, a correction left alone leaves the list.

// AdviceScoreReportID is the report's id.
const AdviceScoreReportID = "advice-score"

const (
	adviceDays      = 180 // how far back the report looks
	adviceProofDays = 60  // how long advice has to prove itself
	adviceFixDays   = 30  // a corrected record that stays quiet this long is fixed
	adviceMaxRows   = 50000

	adviceDoubtLines  = 3 // a reorder line turned down or wrong this often goes last
	adviceDoubtPlans  = 2 // a markdown item cancelled this often is left out
	adviceDoubtWindow = 180

	adviceTaken   = "Taken"
	adviceIgnored = "Ignored"
	adviceWaiting = "Waiting"

	adviceRight    = "Right"
	adviceWrong    = "Wrong"
	adviceTooEarly = "Too early"
)

// adviceCase is one suggestion a person was shown.
type adviceCase struct {
	Kind, Day, Doctype, ID, What string
	Answer, Result               string
	Decided                      string // the day it was answered

	sku, location, action string   // a reorder line
	items, stores         []string // a markdown plan
}

func init() {
	reportQuestions[AdviceScoreReportID] = reportQuestion{"Is the ERP's advice taken, and is it right?",
		"Reorders, transfers, markdowns, repeated corrections and save warnings: how many were shown, taken and ignored, and how many turned out right."}
	RegisterReport(ReportDefinition{ID: AdviceScoreReportID, Label: "Advice score", Category: "Admin", StoreKey: "-",
		Params: []ReportParam{{Key: "from", Label: "Shown from (blank: last 180 days)", Type: "date"}, {Key: "to", Label: "To", Type: "date"}},
		Columns: []ReportColumn{{Key: "advice", Label: "Advice"}, {Key: "shown", Label: "Shown", Total: true}, {Key: "waiting", Label: "Waiting", Total: true},
			{Key: "taken", Label: "Taken", Total: true}, {Key: "ignored", Label: "Ignored", Total: true}, {Key: "right", Label: "Right", Total: true},
			{Key: "wrong", Label: "Wrong", Total: true}, {Key: "early", Label: "Too early", Total: true}, {Key: "right_pct", Label: "Right %"},
			{Key: "less", Label: "Shown less"}},
		Run: adviceScoreReport, HasDrillDown: true, DrillDown: adviceScoreCases})
}

func adviceWindow(p map[string]string) (string, string, error) {
	if err := reportDates(p, "from", "to"); err != nil {
		return "", "", err
	}
	from, to := strings.TrimSpace(p["from"]), firstNonEmpty(strings.TrimSpace(p["to"]), BusinessToday())
	if from == "" {
		from = dayPlus(to, -adviceDays)
	}
	return from, to, nil
}

// dayPlus moves a YYYY-MM-DD day by n days; a day it cannot read stays as is.
func dayPlus(day string, n int) string {
	t, err := time.Parse("2006-01-02", day)
	if err != nil {
		return day
	}
	return t.AddDate(0, 0, n).Format("2006-01-02")
}

func adviceScoreReport(tenantID string, p map[string]string) ([]map[string]interface{}, error) {
	from, to, err := adviceWindow(p)
	if err != nil {
		return nil, err
	}
	cases, err := allAdvice(tenantID, from, to)
	if err != nil {
		return nil, err
	}
	less, err := adviceShownLess(tenantID, cases)
	if err != nil {
		return nil, err
	}
	n := map[string]map[string]int{}
	var kinds []string
	for _, c := range cases {
		if n[c.Kind] == nil {
			n[c.Kind] = map[string]int{}
			kinds = append(kinds, c.Kind)
		}
		n[c.Kind]["shown"]++
		n[c.Kind][c.Answer]++
		n[c.Kind][c.Result]++
	}
	out := []map[string]interface{}{}
	for _, k := range kinds {
		v, pct := n[k], ""
		if judged := v[adviceRight] + v[adviceWrong]; judged > 0 {
			pct = fmt.Sprintf("%.0f%%", float64(v[adviceRight])/float64(judged)*100)
		}
		out = append(out, map[string]interface{}{"advice": k, "shown": v["shown"], "waiting": v[adviceWaiting], "taken": v[adviceTaken], "ignored": v[adviceIgnored],
			"right": v[adviceRight], "wrong": v[adviceWrong], "early": v[adviceTooEarly], "right_pct": pct, "less": less[k]})
	}
	return out, nil
}

func adviceScoreCases(tenantID, rowKey string, p map[string]string) ([]map[string]interface{}, error) {
	from, to, err := adviceWindow(p)
	if err != nil {
		return nil, err
	}
	cases, err := allAdvice(tenantID, from, to)
	if err != nil {
		return nil, err
	}
	out := []map[string]interface{}{}
	for i := len(cases) - 1; i >= 0; i-- { // newest first
		c := cases[i]
		if c.Kind == rowKey {
			out = append(out, map[string]interface{}{"date": c.Day, "advice": c.What, "record": c.ID, "record_doctype": c.Doctype, "record_id": c.ID,
				"answer": c.Answer, "answered": c.Decided, "result": c.Result})
		}
	}
	return out, nil
}

// allAdvice is every suggestion first shown between two days, kind by kind.
func allAdvice(tenantID, from, to string) ([]adviceCase, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	out, err := supplyAdvice(schema, from, to, nil)
	if err != nil {
		return nil, err
	}
	for _, read := range []func() ([]adviceCase, error){
		func() ([]adviceCase, error) { return markdownAdvice(schema, from, to) },
		func() ([]adviceCase, error) { return correctionAdvice(tenantID, from, to) },
		func() ([]adviceCase, error) { return warningAdvice(schema, from, to) },
	} {
		more, err := read()
		if err != nil {
			return nil, err
		}
		out = append(out, more...)
	}
	return out, nil
}

var supplyAdviceKinds = map[string]string{ProposalPurchase: "Buy", ProposalTransfer: "Transfer", ProposalProduction: "Make"}

// supplyAdvice reads the reorder, transfer and production lines created between
// two days; skus nil = every item. A line a later run no longer needed was
// never answered by a person, so it is not advice that was ignored.
func supplyAdvice(schema, from, to string, skus []string) ([]adviceCase, error) {
	rows, err := db.DB.Query(fmt.Sprintf(`
		WITH locs AS (
			SELECT id, COALESCE(NULLIF(data->>'code', ''), id) AS code FROM %[1]s.documents WHERE doctype = 'Location' AND deleted_at IS NULL
		), m AS (
			SELECT p.id, COALESCE(p.data->>'action', '') AS action, COALESCE(p.status, '') AS st, COALESCE(p.data->>'sku', '') AS sku,
			       COALESCE(p.data->>'location', '') AS loc, public.erp_local_date(p.created_at) AS shown,
			       CASE WHEN p.status IN ('Converted', 'Rejected', 'Excluded') AND COALESCE(p.data->>'decided_at', '') ~ '^\d{4}-\d{2}-\d{2}T'
			            THEN ((p.data->>'decided_at')::timestamptz AT TIME ZONE public.erp_business_tz())::date END AS d,
			       COALESCE(p.data->>'approved_qty', '') AS approved, COALESCE(p.data->>'suggested_qty', '') AS suggested
			  FROM %[1]s.documents p
			 WHERE p.doctype = 'SupplyProposal' AND p.deleted_at IS NULL AND COALESCE(p.data->>'reason', '') NOT LIKE 'Not needed in run%%'
			   AND public.erp_local_date(p.created_at) BETWEEN $1::date AND $2::date
			   AND ($3::text[] IS NULL OR p.data->>'sku' = ANY($3::text[]))
			 ORDER BY p.created_at, p.id LIMIT %[2]d
		), j AS (
			SELECT m.*, COALESCE(l.id, m.loc) AS lid, COALESCE(l.code, m.loc) AS lcode
			  FROM m LEFT JOIN LATERAL (SELECT id, code FROM locs WHERE id = m.loc OR code = m.loc ORDER BY id = m.loc DESC LIMIT 1) l ON TRUE
		)
		SELECT j.id, j.action, j.st, j.sku, j.lcode, j.shown::text, COALESCE(j.d::text, ''), j.approved, j.suggested,
		       CASE WHEN j.st = 'Converted' AND j.d IS NOT NULL THEN
		         (SELECT COALESCE(SUM(x.sales), 0) FROM %[1]s.planning_demand_daily x
		           WHERE x.sku = j.sku AND x.location_code IN (j.lid, j.lcode) AND x.day >= j.d AND x.day < j.d + %[3]d) ELSE 0 END::float8,
		       CASE WHEN j.st <> 'Converted' AND j.d IS NOT NULL THEN
		         (SELECT CASE WHEN bool_or(COALESCE(x.available, 0) <= 0) THEN 'out' ELSE 'in' END FROM %[1]s.inventory_daily_position x
		           WHERE x.sku = j.sku AND x.location_code IN (j.lid, j.lcode) AND x.day > j.d AND x.day <= j.d + %[3]d HAVING count(*) > 0) END,
		       COALESCE(j.d + %[3]d <= (SELECT max(day) FROM %[1]s.planning_demand_daily), FALSE)
		  FROM j ORDER BY j.shown, j.id`, schema, adviceMaxRows+1, adviceProofDays), from, to, pq.Array(skus))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byKind := map[string][]adviceCase{}
	read := 0
	for rows.Next() {
		var c adviceCase
		var st, approved, suggested string
		var sold float64
		var stock *string
		var proven bool
		if err := rows.Scan(&c.ID, &c.action, &st, &c.sku, &c.location, &c.Day, &c.Decided, &approved, &suggested, &sold, &stock, &proven); err != nil {
			return nil, err
		}
		if read++; read > adviceMaxRows {
			return nil, reportReadStopped(adviceMaxRows)
		}
		if c.Kind = supplyAdviceKinds[c.action]; c.Kind == "" {
			c.Kind = supplyAdviceKinds[ProposalPurchase] // an old line without its action was a reorder
		}
		qty := unusualNum(approved)
		if qty <= 0 {
			qty = unusualNum(suggested)
		}
		c.Doctype, c.What = "SupplyProposal", fmt.Sprintf("%s · %s · %s", c.sku, c.location, unusualQtyText(qty))
		switch st {
		case ProposalConverted:
			c.Answer, c.Result = adviceTaken, adviceTooEarly
			if qty > 0 && sold*2 >= qty {
				c.Result = adviceRight
			} else if proven {
				c.Result = adviceWrong
			}
		case ProposalRejected, ProposalExcluded:
			c.Answer, c.Result = adviceIgnored, adviceTooEarly
			switch {
			case stock != nil && *stock == "out":
				c.Result = adviceRight
			case proven && stock != nil:
				c.Result = adviceWrong
			case proven:
				c.Result = "" // no stock history there: nobody can say
			}
		default:
			c.Answer = adviceWaiting
		}
		byKind[c.Kind] = append(byKind[c.Kind], c)
	}
	var out []adviceCase
	for _, a := range []string{ProposalPurchase, ProposalTransfer, ProposalProduction} {
		out = append(out, byKind[supplyAdviceKinds[a]]...)
	}
	return out, rows.Err()
}

// markdownAdvice reads the plans drafted from aged stock between two days.
func markdownAdvice(schema, from, to string) ([]adviceCase, error) {
	rows, err := db.DB.Query(fmt.Sprintf(`
		WITH locs AS (
			SELECT id, COALESCE(NULLIF(data->>'code', ''), id) AS code FROM %[1]s.documents WHERE doctype = 'Location' AND deleted_at IS NULL
		), m AS (
			SELECT p.id, COALESCE(p.data->>'name', p.id) AS name, COALESCE(NULLIF(p.data->>'status', ''), p.status) AS st,
			       regexp_split_to_array(btrim(COALESCE(p.data->>'items', '')), '\s*,\s*') AS items,
			       regexp_split_to_array(btrim(COALESCE(p.data->>'stores', '')), '\s*,\s*') AS stores,
			       public.erp_local_date(p.created_at) AS shown, public.erp_local_date(COALESCE(p.updated_at, p.created_at)::timestamp) AS changed,
			       CASE WHEN p.data->>'start_date' ~ '^\d{4}-\d{2}-\d{2}$' THEN (p.data->>'start_date')::date END AS s,
			       CASE WHEN p.data->>'end_date' ~ '^\d{4}-\d{2}-\d{2}$' THEN (p.data->>'end_date')::date END AS e
			  FROM %[1]s.documents p
			 WHERE p.doctype = 'MarkdownPlan' AND p.deleted_at IS NULL AND p.data->>'source' = $3
			   AND public.erp_local_date(p.created_at) BETWEEN $1::date AND $2::date
			 ORDER BY p.created_at, p.id LIMIT %[2]d
		), w AS (
			SELECT m.*, CASE WHEN st = 'Cancelled' THEN changed + 1 ELSE s END AS a, CASE WHEN st = 'Cancelled' THEN changed + %[3]d ELSE e END AS b
			  FROM m
		)
		SELECT w.id, w.name, w.st, w.items, ARRAY(SELECT code FROM locs WHERE id = ANY(w.stores) OR code = ANY(w.stores)),
		       w.shown::text, w.changed::text,
		       COALESCE((SELECT SUM(x.sales) FROM %[1]s.planning_demand_daily x WHERE x.day BETWEEN w.a AND w.b AND x.sku = ANY(w.items)
		           AND (w.stores = ARRAY[''] OR x.location_code = ANY(w.stores) OR x.location_code IN (SELECT unnest(ARRAY[id, code]) FROM locs WHERE id = ANY(w.stores) OR code = ANY(w.stores)))), 0)::float8,
		       COALESCE((SELECT SUM(x.sales) FROM %[1]s.planning_demand_daily x WHERE x.day >= w.a - (w.b - w.a + 1) AND x.day < w.a AND x.sku = ANY(w.items)
		           AND (w.stores = ARRAY[''] OR x.location_code = ANY(w.stores) OR x.location_code IN (SELECT unnest(ARRAY[id, code]) FROM locs WHERE id = ANY(w.stores) OR code = ANY(w.stores)))), 0)::float8,
		       COALESCE(w.b <= (SELECT max(day) FROM %[1]s.planning_demand_daily), FALSE)
		  FROM w ORDER BY w.shown, w.id`, schema, adviceMaxRows+1, adviceProofDays), from, to, AgedMarkdownSource)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []adviceCase
	for rows.Next() {
		c := adviceCase{Kind: "Markdown", Doctype: "MarkdownPlan"}
		var st, changed string
		var during, before float64
		var proven bool
		if err := rows.Scan(&c.ID, &c.What, &st, pq.Array(&c.items), pq.Array(&c.stores), &c.Day, &changed, &during, &before, &proven); err != nil {
			return nil, err
		}
		switch st {
		case MarkdownDraft:
			c.Answer = adviceWaiting
		case MarkdownCancelled:
			c.Answer, c.Decided, c.Result = adviceIgnored, changed, adviceTooEarly
			if during > 0 {
				c.Result = adviceWrong // it sold without the markdown
			} else if proven {
				c.Result = adviceRight
			}
		default:
			c.Answer, c.Decided, c.Result = adviceTaken, changed, adviceTooEarly
			if proven && during > before {
				c.Result = adviceRight
			} else if proven {
				c.Result = adviceWrong
			}
		}
		out = append(out, c)
	}
	if len(out) > adviceMaxRows {
		return nil, reportReadStopped(adviceMaxRows)
	}
	return out, rows.Err()
}

// correctionAdvice scores the Repeated corrections rows (647.5).
func correctionAdvice(tenantID, from, to string) ([]adviceCase, error) {
	found, err := repeatedCorrections(tenantID, from, to)
	if err != nil {
		return nil, err
	}
	var out []adviceCase
	for _, r := range found {
		c := adviceCase{Kind: "Repeated correction", Day: r.Shown, Doctype: r.FixDoctype, ID: r.FixID, What: r.key(), Answer: adviceWaiting}
		switch r.state() {
		case correctionFixed:
			c.Answer, c.Decided, c.Result = adviceTaken, r.FixedOn, adviceTooEarly
			if r.After > 0 {
				c.Result = adviceWrong
			} else if dayPlus(r.FixedOn, adviceFixDays) <= BusinessToday() {
				c.Result = adviceRight
			}
		case correctionLeft:
			c.Answer = adviceIgnored
		}
		out = append(out, c)
	}
	return out, nil
}

// warningKind names a save warning on the report.
func warningKind(doctype, field string) string {
	return "Warning · " + TaskDoctypeName(doctype) + " · " + strings.ReplaceAll(strings.TrimSuffix(field, "_pct"), "_", " ")
}

// warningAdvice reads what people answered to "Save anyway?". A question left
// unanswered for a day was never seen (the save does not wait for a slow
// check), so it is not counted.
func warningAdvice(schema, from, to string) ([]adviceCase, error) {
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT w.doctype, w.field, w.document_id, w.answer, (w.shown_at AT TIME ZONE public.erp_business_tz())::date::text,
		       w.answer = $3 AND EXISTS (SELECT 1 FROM %[1]s.unusual_warnings n
		         WHERE n.doctype = w.doctype AND n.field = w.field AND n.user_id = w.user_id AND n.answer = $4
		           AND n.shown_at > w.shown_at AND n.shown_at <= w.shown_at + interval '30 minutes')
		  FROM %[1]s.unusual_warnings w
		 WHERE (w.answer <> '' OR w.shown_at >= CURRENT_TIMESTAMP - interval '1 day')
		   AND (w.shown_at AT TIME ZONE public.erp_business_tz())::date BETWEEN $1::date AND $2::date
		 ORDER BY w.doctype, w.field, w.shown_at, w.id LIMIT %[2]d`, schema, adviceMaxRows+1), from, to, unusualStopped, unusualSaved)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []adviceCase
	for rows.Next() {
		var c adviceCase
		var field, answer string
		var after bool
		if err := rows.Scan(&c.Doctype, &field, &c.ID, &answer, &c.Day, &after); err != nil {
			return nil, err
		}
		c.Kind = warningKind(c.Doctype, field)
		c.What = c.Kind
		switch {
		case answer == "":
			c.Answer = adviceWaiting
		case answer == unusualSaved || after:
			c.Answer, c.Decided, c.Result = adviceIgnored, c.Day, adviceWrong
			if after {
				c.Answer = adviceTaken
			}
		default:
			c.Answer, c.Decided, c.Result = adviceTaken, c.Day, adviceRight
		}
		out = append(out, c)
	}
	if len(out) > adviceMaxRows {
		return nil, reportReadStopped(adviceMaxRows)
	}
	return out, rows.Err()
}

// adviceShownLess says, for each kind, what is held back now.
func adviceShownLess(tenantID string, cases []adviceCase) (map[string]string, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	quiet, err := quietUnusual(schema, "")
	if err != nil {
		return nil, err
	}
	for k := range quiet {
		d, f, _ := strings.Cut(k, " ")
		out[warningKind(d, f)] = "Yes"
	}
	left, skus := 0, map[string]bool{}
	for _, c := range cases {
		if c.Doctype == "SupplyProposal" && c.Answer == adviceWaiting {
			skus[c.sku] = true
		}
		if c.Kind == "Repeated correction" && c.Answer == adviceIgnored {
			left++
		}
	}
	if left > 0 {
		out["Repeated correction"] = fmt.Sprintf("%d off the list", left)
	}
	doubts, err := adviceDoubts(schema, sortedStringKeys(skus))
	if err != nil {
		return nil, err
	}
	last := map[string]int{}
	for _, c := range cases {
		if c.Doctype == "SupplyProposal" && c.Answer == adviceWaiting && doubts[adviceKey(c.location, c.sku, c.action)] >= adviceDoubtLines {
			last[c.Kind]++
		}
	}
	for k, n := range last {
		out[k] = fmt.Sprintf("%d put last", n)
	}
	plans, err := markdownDoubts(schema)
	if err != nil {
		return nil, err
	}
	if len(plans) > 0 {
		out["Markdown"] = fmt.Sprintf("%d left out", len(plans))
	}
	return out, nil
}

func adviceKey(location, sku, action string) string {
	return strings.ToLower(location) + "\x1f" + sku + "\x1f" + action
}

// adviceDoubts counts, for each location (by code), item and action, how often
// the reorder advice was turned down or proved wrong since it was last taken
// and not wrong. A refusal of an item that then ran out is no doubt about the
// advice.
func adviceDoubts(schema string, skus []string) (map[string]int, error) {
	out := map[string]int{}
	if len(skus) == 0 {
		return out, nil
	}
	today := BusinessToday()
	cases, err := supplyAdvice(schema, dayPlus(today, -adviceDoubtWindow-adviceProofDays), today, skus)
	if err != nil {
		return nil, err
	}
	for _, c := range cases { // oldest first within each action
		k := adviceKey(c.location, c.sku, c.action)
		switch {
		case c.Answer == adviceTaken && c.Result != adviceWrong:
			out[k] = 0
		case c.Answer == adviceTaken, c.Answer == adviceIgnored && c.Result != adviceRight:
			out[k]++
		}
	}
	return out, nil
}

// markDoubts fills Doubts on open proposals and says which to list last. A
// failed lookup leaves the list as it was: the count is a hint.
func markDoubts(schema string, props []*SupplyProposal) {
	skus := map[string]bool{}
	for _, p := range props {
		if p.Status == ProposalOpen || p.Status == ProposalReviewed {
			skus[p.Sku] = true
		}
	}
	doubts, err := adviceDoubts(schema, sortedStringKeys(skus))
	if err != nil || len(doubts) == 0 {
		return
	}
	stores, err := agedStoreDirectory(schema)
	if err != nil {
		return
	}
	for _, p := range props {
		if p.Status != ProposalOpen && p.Status != ProposalReviewed {
			continue
		}
		code := p.Location
		if st, ok := stores[strings.ToLower(p.Location)]; ok {
			code = st.code
		}
		if n := doubts[adviceKey(code, p.Sku, p.Action)]; n >= adviceDoubtLines {
			p.Doubts = n
		}
	}
}

// markdownDoubts is the store (by code) and item pairs whose drafts were
// cancelled often enough to leave out of the next ones, until the cancellations
// are older than adviceDoubtWindow. A cancelled plan whose items then sold
// nothing was good advice and does not count.
func markdownDoubts(schema string) (map[string]bool, error) {
	today := BusinessToday()
	cases, err := markdownAdvice(schema, dayPlus(today, -adviceDoubtWindow), today)
	if err != nil {
		return nil, err
	}
	n := map[string]int{}
	for _, c := range cases {
		for _, store := range c.stores {
			for _, sku := range c.items {
				k := adviceKey(store, sku, "")
				switch {
				case c.Answer == adviceTaken:
					n[k] = 0
				case c.Answer == adviceIgnored && c.Result != adviceRight:
					n[k]++
				}
			}
		}
	}
	out := map[string]bool{}
	for k, v := range n {
		if v >= adviceDoubtPlans {
			out[k] = true
		}
	}
	return out, nil
}
