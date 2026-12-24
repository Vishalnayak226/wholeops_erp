// engines: what Guide learns from outcomes, and each person's place in its live guides (items 648.4, 648.5).

package engines

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"wholeops_erp/db"
)

// Guide learns by counting, never by a model. A choice that worked moves up
// for the person who made it, in the role they hold now; when enough people in
// one role finish the same thing it moves up a little for that role. Learning
// only reorders what a person may already see. It never changes a rule, a
// right or a word.
//
// What was typed is never stored. The one exception is words Guide could not
// read, kept with names, numbers and addresses taken out (redactGap) so the
// owner of that area can see what is missing.

// GuideSignal is one outcome sent by the browser.
type GuideSignal struct {
	Kind    string `json:"kind"`
	Target  string `json:"target"`
	Step    string `json:"step"`
	Screen  string `json:"screen"`
	Detail  string `json:"detail"`
	Version int    `json:"version"`
}

var guideSignalKinds = map[string]bool{
	"used": true, "done": true, "failed": true, "corrected": true,
	"gap": true, "drop": true, "practice": true,
}

var guideTargetRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 _.:/&()-]{0,79}$`)

// GuideProgressKeys: a guide in progress, the first-week list, their choices.
var guideKeyRe = regexp.MustCompile(`^(week|prefs|tour:[a-z0-9.-]{1,60})$`)

const guideSignalsPerRequest = 20

func guideLearns(tenantID, schema, userID string) (bool, error) {
	if !GetSettingBool(tenantID, "platform.guide_learning") {
		return false, nil
	}
	var off bool
	err := db.DB.QueryRow(fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %s.guide_progress
		WHERE user_id = $1 AND key = 'prefs' AND data->>'learn' = 'false')`, schema), userID).Scan(&off)
	return !off, err
}

// RecordGuideSignals keeps the outcomes and reports how many. Nothing is kept
// when the client or the person has learning off.
func RecordGuideSignals(tenantID, userID, role string, list []GuideSignal) (int, error) {
	if len(list) > guideSignalsPerRequest {
		return 0, &ValidationError{SubFor: "Guide", Message: "Too many at once."}
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return 0, err
	}
	if on, err := guideLearns(tenantID, schema, userID); err != nil || !on {
		return 0, err
	}
	n := 0
	for _, s := range list {
		s.Detail = strings.TrimSpace(s.Detail)
		if !guideSignalKinds[s.Kind] {
			return n, &ValidationError{SubFor: "Guide", Message: "Unknown outcome."}
		}
		if s.Kind == "gap" {
			s.Target = ""
			if s.Detail = redactGap(schema, s.Detail); s.Detail == "" {
				continue
			}
		} else {
			s.Detail = ""
			if !guideTargetRe.MatchString(s.Target) {
				continue
			}
		}
		if !guideTargetRe.MatchString(s.Screen) {
			s.Screen = ""
		}
		if !guideTargetRe.MatchString(s.Step) || len(s.Step) > 60 {
			s.Step = ""
		}
		if s.Version < 0 || s.Version > 1_000_000 {
			s.Version = 0
		}
		if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.guide_signals
			(user_id, role, kind, target, step, screen, detail, version) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, schema),
			userID, CanonicalRole(role), s.Kind, s.Target, s.Step, s.Screen, s.Detail, s.Version); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// guidePlainWords are ordinary words of a question, kept as they are.
var guidePlainWords = func() map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.Fields(`a an the i my me we our you it this that these those is are was be been do does did
		can could should would will not no and or of on in at to for from by with without into out up down off over under
		how what when where which who why show open find make create new add edit change update delete remove cancel close
		get give take put set see look list all any some every last first next today yesterday tomorrow week month year
		day time date price cost amount total qty quantity stock item items order orders bill bills sale sales return
		returns customer customers vendor vendors supplier suppliers store stores report reports print send pay payment
		payments receive transfer approve approval reject post posted voucher ledger account accounts tax gst discount
		offer coupon points loyalty leave salary attendance employee employees user users role roles product products
		photo photos channel publish barcode sticker stickers label warehouse bin pick pack ship courier invoice invoices
		purchase request draft pending open closed wrong right blocked stuck failed error problem help need want please
		many much more less than between before after same other`) {
		out[w] = true
	}
	return out
}()

// redactGap keeps the shape of words Guide could not read and nothing that
// says who or how much: digits become #, e-mail addresses, codes and names
// become "…". A word it does not know is kept only when no customer, supplier
// or employee has it in their name; when that cannot be checked, it goes.
func redactGap(schema, text string) string {
	words := strings.Fields(text)
	if len(words) > 16 {
		words = words[:16]
	}
	var ask []string
	low := make([]string, len(words))
	for i, w := range words {
		bare := strings.TrimFunc(w, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
		l := strings.ToLower(bare)
		switch {
		case bare == "":
			low[i] = ""
		case !strings.ContainsFunc(bare, unicode.IsLetter):
			low[i] = "#"
		case strings.ContainsAny(w, "@#/\\_") || strings.ContainsFunc(bare, unicode.IsDigit):
			low[i] = "…"
		case guidePlainWords[l]:
			low[i] = l
		case i > 0 && unicode.IsUpper([]rune(bare)[0]):
			low[i] = "…"
		default:
			low[i] = l
			ask = append(ask, l)
		}
	}
	names, ok := map[string]bool{}, true
	if len(ask) > 0 {
		names, ok = guideNamesAmong(schema, ask)
	}
	asked := map[string]bool{}
	for _, w := range ask {
		asked[w] = true
	}
	out, real := []string{}, 0
	for _, w := range low {
		if w == "" {
			continue
		}
		if asked[w] && (!ok || names[w]) {
			w = "…"
		}
		if w != "…" && w != "#" {
			real++
		} else if len(out) > 0 && out[len(out)-1] == w {
			continue
		}
		out = append(out, w)
	}
	if real == 0 {
		return ""
	}
	s := []rune(strings.Join(out, " "))
	if len(s) > 200 {
		s = s[:200]
	}
	return string(s)
}

func guideNamesAmong(schema string, words []string) (map[string]bool, bool) {
	ctx, stop := context.WithTimeout(context.Background(), 2*time.Second)
	defer stop()
	rows, err := db.DB.QueryContext(ctx, fmt.Sprintf(`
		SELECT DISTINCT w FROM %s.documents d,
			LATERAL regexp_split_to_table(lower(concat_ws(' ', d.data->>'name', d.data->>'employee_name', d.data->>'vendor_name', d.data->>'customer_name')), '[^[:alpha:]]+') w
		WHERE d.doctype IN ('Customer', 'Vendor', 'Employee') AND w = ANY(string_to_array($1, ' '))`, schema), strings.Join(words, " "))
	if err != nil {
		return nil, false
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var w string
		if rows.Scan(&w) != nil {
			return nil, false
		}
		out[w] = true
	}
	return out, rows.Err() == nil
}

// GuideMine is what the browser needs to put a person's own habits first.
type GuideMine struct {
	Learn    bool                       `json:"learn"`    // their own choice
	Allowed  bool                       `json:"allowed"`  // the client's
	Mine     []string                   `json:"mine"`     // most useful first
	Shared   []string                   `json:"shared"`   // what works for their role
	Progress map[string]json.RawMessage `json:"progress"` // by key
}

// GuideMe reads it. A person who changed role starts afresh: only what they
// did in the role they hold now counts, and it fades by half every two weeks.
func GuideMe(tenantID, userID, role string) (*GuideMine, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	out := &GuideMine{Learn: true, Allowed: GetSettingBool(tenantID, "platform.guide_learning"),
		Mine: []string{}, Shared: []string{}, Progress: map[string]json.RawMessage{}}
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT key, data FROM %s.guide_progress WHERE user_id = $1`, schema), userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		var data []byte
		if err := rows.Scan(&key, &data); err != nil {
			return nil, err
		}
		out.Progress[key] = data
		if key == "prefs" {
			var p struct{ Learn *bool }
			if json.Unmarshal(data, &p) == nil && p.Learn != nil {
				out.Learn = *p.Learn
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if !out.Learn || !out.Allowed {
		return out, nil
	}
	role = CanonicalRole(role)
	if out.Mine, err = guideTargets(fmt.Sprintf(`
		SELECT target FROM %s.guide_signals
		WHERE user_id = $1 AND role = $2 AND kind IN ('used', 'done', 'failed', 'corrected') AND created_at > now() - interval '90 days'
		GROUP BY target
		HAVING sum(CASE kind WHEN 'done' THEN 2 WHEN 'used' THEN 1 ELSE -2 END * exp(-0.0495 * extract(epoch FROM now() - created_at) / 86400)) > 0.5
		ORDER BY sum(CASE kind WHEN 'done' THEN 2 WHEN 'used' THEN 1 ELSE -2 END * exp(-0.0495 * extract(epoch FROM now() - created_at) / 86400)) DESC, target
		LIMIT 12`, schema), userID, role); err != nil {
		return nil, err
	}
	shared, err := guideTargets(fmt.Sprintf(`
		SELECT target FROM (
			SELECT target, user_id, version FROM %s.guide_signals
			WHERE role = $1 AND kind = 'done' AND created_at > now() - interval '90 days'
			  AND (target NOT LIKE 'tour:%%' OR version = COALESCE(($4::jsonb->>target)::int, -1))) s
		GROUP BY target HAVING count(*) >= $2 AND count(DISTINCT user_id) >= $3
		ORDER BY count(*) DESC, target LIMIT 8`, schema),
		role, max(1, GetSettingInt(tenantID, "platform.guide_shared_uses")), max(1, GetSettingInt(tenantID, "platform.guide_shared_users")), guideVersions())
	if err != nil {
		return nil, err
	}
	out.Shared = shared
	return out, nil
}

func guideVersions() string {
	tours, _ := GuideTours()
	v := map[string]int{}
	for _, t := range tours {
		v["tour:"+t.ID] = t.Version
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func guideTargets(q string, args ...interface{}) ([]string, error) {
	rows, err := db.DB.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// SaveGuideProgress keeps a person's place; an empty value removes it.
func SaveGuideProgress(tenantID, userID, key string, data json.RawMessage) error {
	if !guideKeyRe.MatchString(key) {
		return &ValidationError{SubFor: "Guide", Message: "Unknown guide."}
	}
	if len(data) > 4096 {
		return &ValidationError{SubFor: "Guide", Message: "Too much to keep."}
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	var v map[string]interface{}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &v); err != nil {
			return &ValidationError{SubFor: "Guide", Message: "That could not be read."}
		}
	}
	if len(v) == 0 {
		_, err = db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.guide_progress WHERE user_id = $1 AND key = $2`, schema), userID, key)
		return err
	}
	_, err = db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.guide_progress (user_id, key, data) VALUES ($1, $2, $3::jsonb)
		ON CONFLICT (user_id, key) DO UPDATE SET data = EXCLUDED.data, updated_at = CURRENT_TIMESTAMP`, schema), userID, key, string(data))
	return err
}

// ForgetGuide removes what Guide learned from this person and their places in
// guides. Their choice about learning stays as it was.
func ForgetGuide(tenantID, userID string) error {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	if _, err := db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.guide_signals WHERE user_id = $1`, schema), userID); err != nil {
		return err
	}
	_, err = db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.guide_progress WHERE user_id = $1 AND key <> 'prefs'`, schema), userID)
	return err
}
