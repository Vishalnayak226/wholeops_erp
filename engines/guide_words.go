// engines: a business's own words for Guide, with their role, store and dates (item 648.9).

package engines

import (
	"encoding/json"
	"fmt"
	"strings"

	"wholeops_erp/db"
)

// GuideWordDoctype holds what this business says and what it means to Guide:
// "maal aaya" means "receive goods". Guide reads the meaning as if it had been
// typed, so a word can stand for a screen, a job or a guide, and never gives a
// right the person does not have.
const GuideWordDoctype = "GuideWord"

func guidePhrase(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

// GuideWordsFor gives the words that hold today for this person. The order is
// fixed: a word for the store and the role, then the store's, the role's,
// everyone's.
func GuideWordsFor(tenantID, role, location string) (map[string]string, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT data FROM %s.documents
		WHERE doctype = $1 AND deleted_at IS NULL AND COALESCE(data->>'status', 'Active') = 'Active'
		ORDER BY id LIMIT 2000`, schema), GuideWordDoctype)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	today := BusinessToday()
	out, rank := map[string]string{}, map[string]int{}
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var d map[string]interface{}
		if json.Unmarshal(raw, &d) != nil {
			continue
		}
		phrase, means := guidePhrase(strField(d, "phrase")), strField(d, "means")
		from, to, forRole, store := strField(d, "from_date"), strField(d, "to_date"), strField(d, "role"), strField(d, "location")
		if phrase == "" || means == "" || from != "" && from > today || to != "" && to < today ||
			forRole != "" && CanonicalRole(forRole) != CanonicalRole(role) || store != "" && store != location {
			continue
		}
		r := 1
		if forRole != "" {
			r++
		}
		if store != "" {
			r += 2
		}
		if r > rank[phrase] {
			rank[phrase], out[phrase] = r, means
		}
	}
	return out, rows.Err()
}

// validateGuideWordRules refuses a word that would mean two things to one
// person on one day, or that hides something Guide already knows by that name.
func validateGuideWordRules(tenantID, docID string, payload map[string]interface{}) error {
	phrase, means := guidePhrase(strField(payload, "phrase")), guidePhrase(strField(payload, "means"))
	bad := func(format string, a ...interface{}) error {
		return &ValidationError{SubFor: "Guide word", Message: fmt.Sprintf(format, a...)}
	}
	if len([]rune(phrase)) < 2 || len([]rune(phrase)) > 60 {
		return bad("The words must be 2 to 60 letters.")
	}
	if phrase == means {
		return bad("The words and what they mean are the same.")
	}
	from, to := strField(payload, "from_date"), strField(payload, "to_date")
	if from != "" && to != "" && to < from {
		return bad("The To date is before the From date.")
	}
	tours, err := GuideTours()
	if err != nil {
		return err
	}
	for _, t := range tours {
		if guidePhrase(t.Title) == phrase {
			return bad("Guide already knows %q.", t.Title)
		}
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	var known string
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT COALESCE(max(name), '') FROM %s.doctype_meta WHERE lower(name) = replace($1, ' ', '')`, schema), phrase).Scan(&known); err != nil {
		return err
	}
	if known != "" {
		return bad("Guide already knows %q.", known)
	}
	if s := strField(payload, "status"); s != "" && s != "Active" {
		return nil
	}
	var other string
	if err := db.DB.QueryRow(fmt.Sprintf(`
		SELECT COALESCE(max(data->>'means'), '') FROM %s.documents
		WHERE doctype = $1 AND deleted_at IS NULL AND id <> $2 AND COALESCE(data->>'status', 'Active') = 'Active'
		  AND lower(regexp_replace(btrim(data->>'phrase'), '\s+', ' ', 'g')) = $3
		  AND COALESCE(data->>'role', '') = $4 AND COALESCE(data->>'location', '') = $5
		  AND ($6 = '' OR COALESCE(data->>'to_date', '') = '' OR data->>'to_date' >= $6)
		  AND ($7 = '' OR COALESCE(data->>'from_date', '') = '' OR data->>'from_date' <= $7)`, schema),
		GuideWordDoctype, docID, phrase, strField(payload, "role"), strField(payload, "location"), from, to).Scan(&other); err != nil {
		return err
	}
	if other != "" {
		return bad("These words already mean %q.", other)
	}
	return nil
}
