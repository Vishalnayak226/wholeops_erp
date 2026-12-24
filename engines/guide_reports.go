// engines: the two Guide reports - what to improve, and how much each area is covered (item 648.6).

package engines

import (
	"fmt"
	"sort"
	"strings"

	"wholeops_erp/db"
)

func init() {
	RegisterReport(ReportDefinition{
		ID: "guide-to-improve", Label: "Guide: What To Improve", Category: "Admin",
		Columns: []ReportColumn{
			{Key: "kind", Label: "What"}, {Key: "subject", Label: "Where"}, {Key: "module", Label: "Module"},
			{Key: "owner", Label: "Owner"}, {Key: "times", Label: "Times"}, {Key: "people", Label: "People"}, {Key: "last_seen", Label: "Last"},
		},
		Params: []ReportParam{{Key: "from", Label: "From", Type: "date"}, {Key: "to", Label: "To", Type: "date"}},
		Run:    guideToImprove,
	})
	RegisterReport(ReportDefinition{
		ID: "guide-coverage", Label: "Guide: Coverage By Module", Category: "Admin",
		Columns: []ReportColumn{
			{Key: "module", Label: "Module"}, {Key: "records", Label: "Records"}, {Key: "explained", Label: "With Reasons"},
			{Key: "guides", Label: "Live Guides"}, {Key: "practice", Label: "With Practice"},
			{Key: "finished", Label: "Finished"}, {Key: "left", Label: "Left"}, {Key: "still_needed", Label: "No Guide Yet"},
		},
		Params: []ReportParam{{Key: "role", Label: "Role", Type: "text"}},
		Run:    guideCoverage,
	})
}

func guideToImprove(tenantID string, params map[string]string) ([]map[string]interface{}, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	tours, err := GuideTours()
	if err != nil {
		return nil, err
	}
	byID := map[string]GuideTour{}
	for _, t := range tours {
		byID["tour:"+t.ID] = t
	}
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT kind, target, step, CASE WHEN kind = 'gap' THEN detail ELSE '' END, screen,
		       count(*), count(DISTINCT user_id), to_char(max(created_at), 'YYYY-MM-DD')
		FROM %s.guide_signals
		WHERE kind IN ('gap', 'drop', 'failed', 'corrected')
		  AND ($1 = '' OR created_at >= NULLIF($1, '')::date) AND ($2 = '' OR created_at < NULLIF($2, '')::date + 1)
		GROUP BY 1, 2, 3, 4, 5 ORDER BY 7 DESC, 6 DESC, 8 DESC LIMIT 500`, schema), params["from"], params["to"])
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	what := map[string]string{"gap": "Not understood", "drop": "Guide left", "failed": "Did not work", "corrected": "Wrong choice"}
	out := []map[string]interface{}{}
	for rows.Next() {
		var kind, target, step, detail, screen, last string
		var times, people int
		if err := rows.Scan(&kind, &target, &step, &detail, &screen, &times, &people, &last); err != nil {
			return nil, err
		}
		subject, module, owner := target, "", ""
		if t, ok := byID[target]; ok {
			subject, module, owner = t.Title, t.Module, t.Owner
			for i, s := range t.Steps {
				if s.ID == step {
					subject = fmt.Sprintf("%s, step %d: %s", t.Title, i+1, s.Do)
				}
			}
		} else {
			if kind == "gap" {
				subject = detail
			}
			module, owner = guideOwner(tours, screen)
		}
		out = append(out, map[string]interface{}{"kind": what[kind], "subject": subject, "module": module, "owner": owner,
			"times": times, "people": people, "last_seen": last})
	}
	return out, rows.Err()
}

// guideOwner names who looks after a screen: the owner of the guide that
// starts there, or else the administrator, with the screen itself as the place.
func guideOwner(tours []GuideTour, screen string) (module, owner string) {
	for _, t := range tours {
		if screen != "" && (t.Menu == screen || t.Doctype == screen) {
			return t.Module, t.Owner
		}
	}
	return screen, "Administrator"
}

func guideCoverage(tenantID string, params map[string]string) ([]map[string]interface{}, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	tours, err := GuideTours()
	if err != nil {
		return nil, err
	}
	type area struct {
		records, explained, guides, practice, done, left int
		need                                             []string
	}
	areas := map[string]*area{}
	at := func(m string) *area {
		if areas[m] == nil {
			areas[m] = &area{}
		}
		return areas[m]
	}
	guided, module := map[string]bool{}, map[string]string{}
	for _, t := range tours {
		guided[t.Doctype] = true
	}
	role := strings.TrimSpace(params["role"])
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT m.name, m.module, COALESCE(m.document_type, '') FROM %[1]s.doctype_meta m
		WHERE $1 = '' OR EXISTS (SELECT 1 FROM %[1]s.role_permissions p WHERE p.doctype_name = m.name AND p.role = $1 AND p.allow_read)
		ORDER BY m.name`, schema), role)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var name, mod, kind string
		if err := rows.Scan(&name, &mod, &kind); err != nil {
			return nil, err
		}
		module[name] = mod
		a := at(mod)
		a.records++
		if guideExplainers[name] != nil {
			a.explained++
		}
		if kind != "Master" && !guided[name] {
			a.need = append(a.need, name)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	outcome := map[string][2]int{}
	sig, err := db.DB.Query(fmt.Sprintf(`SELECT target, count(*) FILTER (WHERE kind = 'done'), count(*) FILTER (WHERE kind = 'drop')
		FROM %s.guide_signals WHERE target LIKE 'tour:%%' AND ($1 = '' OR role = $1) GROUP BY target`, schema), role)
	if err != nil {
		return nil, err
	}
	defer sig.Close()
	for sig.Next() {
		var target string
		var n [2]int
		if err := sig.Scan(&target, &n[0], &n[1]); err != nil {
			return nil, err
		}
		outcome[target] = n
	}
	if err := sig.Err(); err != nil {
		return nil, err
	}
	for _, t := range tours {
		m := module[t.Doctype]
		if m == "" {
			if role != "" && t.Doctype != "" {
				continue // this role cannot open it
			}
			m = map[string]string{"Stock": "Inventory", "Buying": "Procurement"}[t.Module]
			if m == "" {
				m = t.Module
			}
		}
		a := at(m)
		a.guides++
		if t.Practice != nil {
			a.practice++
		}
		n := outcome["tour:"+t.ID]
		a.done += n[0]
		a.left += n[1]
	}
	names := make([]string, 0, len(areas))
	for m := range areas {
		names = append(names, m)
	}
	sort.Strings(names)
	out := make([]map[string]interface{}, 0, len(names))
	for _, m := range names {
		a := areas[m]
		need := firstFew(a.need, 8)
		out = append(out, map[string]interface{}{"module": m, "records": a.records, "explained": a.explained, "guides": a.guides,
			"practice": a.practice, "finished": a.done, "left": a.left, "still_needed": need})
	}
	return out, nil
}
