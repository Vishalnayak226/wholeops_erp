// engines: Settings > Data Healer > Own Design No - fills each design's own_design_no (the number
// the client gave it before the ERP) from the client's Excel map, with a preview first.

package engines

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode"

	"wholeops_erp/db"
)

// Item 604.3 (ask 604). A row names its design by ERP Design No, Combination
// ID or barcode (an old barcode still in the register counts). Nothing is
// guessed: a row whose columns name different designs, a design given two
// numbers and a number given to two designs are listed and left alone.

// OwnDesignLine is one design the file gives a number.
type OwnDesignLine struct {
	Design   string `json:"design"` // the design's record id
	DesignNo string `json:"design_no"`
	Name     string `json:"name"`
	Current  string `json:"current"`
	Proposed string `json:"proposed"`
}

// OwnDesignProblem is one row or number the file leaves unclear.
type OwnDesignProblem struct {
	Row    int    `json:"row"`
	OwnNo  string `json:"own_no"`
	Reason string `json:"reason"`
}

// OwnDesignPreview is what the file would change, or did.
type OwnDesignPreview struct {
	Rows     int                `json:"rows"`
	Changes  []OwnDesignLine    `json:"changes"`
	Same     int                `json:"same"` // designs that already carry their number
	Problems []OwnDesignProblem `json:"problems"`
}

const ownDesignMaxLen = 60

type ownDesignRow struct {
	row  int
	own  string
	keys map[string][]string // "design", "combination", "barcode" -> values
}

func ownDesignErr(code, msg string) error { return &ValidationError{Code: code, Message: msg} }

// ownDesignColumns reads the columns' meaning off a header row. "Design No"
// alone is the client's own number only when no column says so outright.
func ownDesignColumns(header []string) (own int, keys map[int]string) {
	own, keys = -1, map[int]string{}
	plain := -1
	for i, h := range header {
		h = strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				return unicode.ToLower(r)
			}
			return -1
		}, h)
		switch {
		case h == "yourdesignno" || h == "owndesignno" || h == "yourdesignnumber" || h == "owndesignnumber":
			own = i
		case h == "erpdesignno" || h == "designcode" || h == "erpdesignnumber":
			keys[i] = "design"
		case h == "erpcombinationid" || h == "combinationid" || h == "sku":
			keys[i] = "combination"
		case strings.HasPrefix(h, "barcode") || strings.HasPrefix(h, "oldbarcode"):
			keys[i] = "barcode"
		case h == "designno" || h == "designnumber":
			plain = i
		}
	}
	if own < 0 {
		own = plain
	} else if plain >= 0 {
		keys[plain] = "design"
	}
	return own, keys
}

// readOwnDesignFile takes the first sheet that has the columns.
func readOwnDesignFile(file []byte) ([]ownDesignRow, error) {
	sheets, err := ReadXLSX(file)
	if err != nil {
		return nil, ownDesignErr("MASTER-1710", "The file is not an Excel (.xlsx) file.")
	}
	for _, sh := range sheets {
		for h := 0; h < len(sh.Rows) && h < 10; h++ {
			own, keys := ownDesignColumns(sh.Rows[h])
			if own < 0 || len(keys) == 0 {
				continue
			}
			out := []ownDesignRow{}
			for i, cells := range sh.Rows[h+1:] {
				at := func(c int) string {
					if c < len(cells) {
						return strings.TrimSpace(cells[c])
					}
					return ""
				}
				r := ownDesignRow{row: h + i + 2, own: at(own), keys: map[string][]string{}}
				if n := h + 1 + i; n < len(sh.RowNumbers) {
					r.row = sh.RowNumbers[n]
				}
				for c, kind := range keys {
					if v := at(c); v != "" {
						r.keys[kind] = append(r.keys[kind], v)
					}
				}
				if r.own != "" {
					out = append(out, r)
				}
			}
			if len(out) == 0 {
				return nil, ownDesignErr("MASTER-1711", "The file has no own design numbers.")
			}
			return out, nil
		}
	}
	return nil, ownDesignErr("MASTER-1711", "The file needs a column Your Design No and one of ERP Design No, ERP Combination ID or Barcode.")
}

type ownDesignQuerier interface {
	Query(query string, args ...interface{}) (*sql.Rows, error)
}

type ownDesignMaster struct{ id, no, name, own string }

// ownDesignLookup is every way a row can name a design, lower case -> the
// design ids it means.
type ownDesignLookup struct {
	designs map[string]ownDesignMaster
	by      map[string]map[string]map[string]bool // kind -> key -> design ids
}

func (l *ownDesignLookup) add(kind, key, design string) {
	key = strings.ToLower(strings.TrimSpace(key))
	if key == "" || design == "" {
		return
	}
	if l.by[kind][key] == nil {
		l.by[kind][key] = map[string]bool{}
	}
	l.by[kind][key][design] = true
}

func (l *ownDesignLookup) find(kind string, keys []string) map[string]bool {
	out := map[string]bool{}
	for _, k := range keys {
		for d := range l.by[kind][strings.ToLower(k)] {
			out[d] = true
		}
	}
	return out
}

// eachRow4 runs a read of four text columns.
func eachRow4(q ownDesignQuerier, query string, fn func(a, b, c, d string)) error {
	rows, err := q.Query(query)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var a, b, c, d string
		if err := rows.Scan(&a, &b, &c, &d); err != nil {
			return err
		}
		fn(a, b, c, d)
	}
	return rows.Err()
}

func loadOwnDesignLookup(q ownDesignQuerier, schema string) (*ownDesignLookup, error) {
	l := &ownDesignLookup{designs: map[string]ownDesignMaster{}, by: map[string]map[string]map[string]bool{
		"design": {}, "combination": {}, "barcode": {}, "ref": {}}}
	if err := eachRow4(q, fmt.Sprintf(`SELECT id, COALESCE(NULLIF(data->>'design_number', ''), NULLIF(data->>'code', ''), id),
		COALESCE(data->>'name', ''), COALESCE(data->>'own_design_no', '') FROM %s.documents
		WHERE doctype = 'ProductFamily' AND deleted_at IS NULL`, schema), func(id, no, name, own string) {
		l.designs[id] = ownDesignMaster{id, no, name, own}
		l.add("design", no, id)
		l.add("design", id, id)
		l.add("ref", id, id)
	}); err != nil {
		return nil, err
	}
	if err := eachRow4(q, fmt.Sprintf(`SELECT id, COALESCE(data->>'code', ''), '', '' FROM %s.documents
		WHERE doctype = 'ProductFamily' AND deleted_at IS NULL`, schema), func(id, code, _, _ string) {
		l.add("ref", code, id)
		l.add("design", code, id)
	}); err != nil {
		return nil, err
	}
	itemDesign := map[string]string{}
	if err := eachRow4(q, fmt.Sprintf(`SELECT id, COALESCE(data->>'code', ''), COALESCE(data->>'barcode', ''),
		COALESCE(NULLIF(data->>'family', ''), data->>'parent_product_code', '') FROM %s.documents
		WHERE doctype = 'Item' AND deleted_at IS NULL`, schema), func(id, code, barcode, ref string) {
		for d := range l.by["ref"][strings.ToLower(ref)] {
			itemDesign[id] = d
			l.add("combination", id, d)
			l.add("combination", code, d)
			l.add("barcode", barcode, d)
		}
	}); err != nil {
		return nil, err
	}
	// Retired and dated barcodes still name their item.
	err := eachRow4(q, fmt.Sprintf(`SELECT id, COALESCE(data->>'code', ''), COALESCE(data->>'item', ''), '' FROM %s.documents
		WHERE doctype = 'ItemBarcode' AND deleted_at IS NULL AND status = 'Active'`, schema), func(id, code, item, _ string) {
		l.add("barcode", firstNonEmpty(code, id), itemDesign[item])
	})
	return l, err
}

// ownDesignPlan matches the rows and sorts them into changes, designs that
// already have their number, and problems.
func ownDesignPlan(rows []ownDesignRow, l *ownDesignLookup) OwnDesignPreview {
	out := OwnDesignPreview{Rows: len(rows), Changes: []OwnDesignLine{}, Problems: []OwnDesignProblem{}}
	type claim struct {
		own string
		row int
	}
	claims := map[string][]claim{}        // design -> the numbers given
	users := map[string]map[string]bool{} // own number -> designs
	for id, d := range l.designs {
		if d.own != "" {
			k := strings.ToLower(d.own)
			if users[k] == nil {
				users[k] = map[string]bool{}
			}
			users[k][id] = true
		}
	}
	problem := func(r int, own, why string) {
		out.Problems = append(out.Problems, OwnDesignProblem{Row: r, OwnNo: own, Reason: why})
	}
	for _, r := range rows {
		if len([]rune(r.own)) > ownDesignMaxLen {
			problem(r.row, string([]rune(r.own)[:ownDesignMaxLen]), "Too long")
			continue
		}
		var hit map[string]bool
		clash := false
		for _, kind := range []string{"design", "combination", "barcode"} {
			f := l.find(kind, r.keys[kind])
			if len(f) == 0 {
				continue
			}
			if hit == nil {
				hit = f
				continue
			}
			both := map[string]bool{}
			for d := range f {
				if hit[d] {
					both[d] = true
				}
			}
			clash = clash || len(both) == 0
			hit = both
		}
		switch {
		case clash:
			problem(r.row, r.own, "Its columns name different designs")
		case len(hit) == 0:
			problem(r.row, r.own, "No such design")
		case len(hit) > 1:
			problem(r.row, r.own, "Names more than one design")
		default:
			for d := range hit {
				claims[d] = append(claims[d], claim{r.own, r.row})
				k := strings.ToLower(r.own)
				if users[k] == nil {
					users[k] = map[string]bool{}
				}
				users[k][d] = true
			}
		}
	}
	for id, cs := range claims {
		d, own := l.designs[id], cs[0].own
		why := ""
		for _, c := range cs {
			if !strings.EqualFold(c.own, own) {
				why = "Design " + d.no + " has two numbers"
			}
		}
		if why == "" && len(users[strings.ToLower(own)]) > 1 {
			why = "One number on two designs, here " + d.no
		}
		switch {
		case why != "":
			told := map[string]bool{}
			for _, c := range cs {
				if k := strings.ToLower(c.own); !told[k] {
					told[k] = true
					problem(c.row, c.own, why)
				}
			}
		case d.own == own:
			out.Same++
		default:
			out.Changes = append(out.Changes, OwnDesignLine{Design: id, DesignNo: d.no, Name: d.name, Current: d.own, Proposed: own})
		}
	}
	sort.Slice(out.Changes, func(i, j int) bool { return out.Changes[i].Design < out.Changes[j].Design })
	sort.SliceStable(out.Problems, func(i, j int) bool {
		a, b := out.Problems[i], out.Problems[j]
		return a.Row < b.Row || a.Row == b.Row && a.OwnNo < b.OwnNo
	})
	return out
}

// OwnDesignPreviewFor reads the file and says what it would change.
func OwnDesignPreviewFor(tenantID string, file []byte) (OwnDesignPreview, error) {
	rows, err := readOwnDesignFile(file)
	if err != nil {
		return OwnDesignPreview{}, err
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return OwnDesignPreview{}, err
	}
	l, err := loadOwnDesignLookup(db.DB, schema)
	if err != nil {
		return OwnDesignPreview{}, err
	}
	return ownDesignPlan(rows, l), nil
}

// OwnDesignApply writes the numbers in one transaction and returns what it
// did. The same file again finds nothing to change.
func OwnDesignApply(tenantID string, file []byte, actor string) (OwnDesignPreview, error) {
	rows, err := readOwnDesignFile(file)
	if err != nil {
		return OwnDesignPreview{}, err
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return OwnDesignPreview{}, err
	}
	tx, err := db.DB.Begin()
	if err != nil {
		return OwnDesignPreview{}, err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock(hashtext($1))`, "own-design|"+schema); err != nil {
		return OwnDesignPreview{}, err
	}
	l, err := loadOwnDesignLookup(tx, schema)
	if err != nil {
		return OwnDesignPreview{}, err
	}
	out := ownDesignPlan(rows, l)
	for _, c := range out.Changes {
		patch, err := json.Marshal(map[string]string{"own_design_no": c.Proposed})
		if err != nil {
			return OwnDesignPreview{}, err
		}
		if _, err := tx.Exec(fmt.Sprintf(`UPDATE %s.documents SET data = data || $1::jsonb, version = COALESCE(version, 1) + 1,
			updated_by = $2, edit_reason = $3, updated_at = CURRENT_TIMESTAMP WHERE id = $4 AND doctype = 'ProductFamily'`, schema),
			string(patch), actor, "Own Design No from the client's file", c.Design); err != nil {
			return OwnDesignPreview{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return OwnDesignPreview{}, err
	}
	for _, c := range out.Changes {
		LogAuditEvent(tenantID, actor, "OWN_DESIGN_NO", "Success", fmt.Sprintf("doctype=ProductFamily id=%s old=%q new=%q", c.Design, c.Current, c.Proposed))
	}
	LogAuditEvent(tenantID, actor, "OWN_DESIGN_NO_RUN", "Success", fmt.Sprintf("rows=%d changed=%d same=%d problems=%d", out.Rows, len(out.Changes), out.Same, len(out.Problems)))
	return out, nil
}
