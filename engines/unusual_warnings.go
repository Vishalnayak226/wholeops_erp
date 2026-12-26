// engines: what people answered to "Save anyway?", and which warnings are
// shown less because of it.

package engines

import (
	"fmt"
	"strings"

	"wholeops_erp/db"

	"github.com/lib/pq"
)

// Item 647.6 (ask 647). A warning everyone saves past teaches people to press
// Save without reading, so the answers are kept: one row per doctype and field
// a person was asked about (never the value), and the answer. A field with
// enough answers, nearly all "save", then needs a value twice as far out, and a
// journal account is not asked about at all. The answers age out after
// unusualQuietDays, so a quiet warning comes back and is judged again.
//
// Two warnings are never quieted, because they guard money and the person they
// ask gains by their silence: a bill or claim entered twice, and a till
// discount.

const (
	unusualQuietDays    = 90
	unusualQuietAnswers = 20
	unusualQuietShare   = 0.9
	unusualQuietBand    = 2 // a quiet field warns only this much further out

	unusualSaved   = "Saved"
	unusualStopped = "Stopped"

	SettingUnusualWarningDays = "platform.unusual_warning_days"
)

func init() {
	RegisterSetting(SettingDefinition{Key: SettingUnusualWarningDays, Module: "Platform",
		Label: "Keep answers to save warnings", Type: SettingTypeInt, Default: "400", Unit: "days",
		Min: settingBound(0), Max: settingBound(3650),
		Description: "What people answered to \"Save anyway?\". Older answers are deleted every hour. 0 keeps everything (a hold)."})
}

// RecordUnusualWarnings keeps that a person was asked, one row per field, and
// returns the ask to answer.
func RecordUnusualWarnings(tenantID, userID, doctype, documentID string, warnings []UnusualValue) (string, error) {
	seen := map[string]bool{}
	var fields []string
	for _, w := range warnings {
		if w.Field != "" && !seen[w.Field] {
			seen[w.Field] = true
			fields = append(fields, w.Field)
		}
	}
	if len(fields) == 0 || userID == "" {
		return "", nil
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return "", err
	}
	ask := NewDocID("UW")
	_, err = db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.unusual_warnings (ask_id, doctype, field, document_id, user_id)
		SELECT $1, $2, f, left($3, 255), $4 FROM unnest($5::text[]) f`, schema), ask, doctype, documentID, userID, pq.Array(fields))
	if err != nil {
		return "", err
	}
	return ask, nil
}

// AnswerUnusualWarnings keeps the answer: only the person who was asked, once,
// within a day.
func AnswerUnusualWarnings(tenantID, userID, ask string, saved bool) error {
	ask = strings.TrimSpace(ask)
	if ask == "" || userID == "" {
		return nil
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	answer := unusualStopped
	if saved {
		answer = unusualSaved
	}
	_, err = db.DB.Exec(fmt.Sprintf(`UPDATE %s.unusual_warnings SET answer = $1, answered_at = CURRENT_TIMESTAMP
		 WHERE ask_id = $2 AND user_id = $3 AND answer = '' AND shown_at >= CURRENT_TIMESTAMP - interval '1 day'`, schema), answer, ask, userID)
	return err
}

// quietUnusual is the "doctype field" pairs people nearly always save past.
// doctype "" reads them all.
func quietUnusual(schema, doctype string) (map[string]bool, error) {
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT doctype, field FROM %s.unusual_warnings
		 WHERE ($1 = '' OR doctype = $1) AND answer <> '' AND shown_at >= CURRENT_TIMESTAMP - make_interval(days => $2)
		   AND field NOT IN ('amount', 'discount_pct')
		 GROUP BY doctype, field
		HAVING count(*) >= $3 AND count(*) FILTER (WHERE answer = $4) >= count(*) * $5::numeric`, schema),
		doctype, unusualQuietDays, unusualQuietAnswers, unusualSaved, unusualQuietShare)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var d, f string
		if err := rows.Scan(&d, &f); err != nil {
			return nil, err
		}
		out[d+" "+f] = true
	}
	return out, rows.Err()
}
