// Asset counts (646.13): staff scan the tags of one place without being told
// what is expected. A count that does not match is counted again, and what
// still differs is decided one by one before the count closes. A count posts
// no money: an asset found to be lost is disposed on its own screen.

package engines

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"wholeops_erp/db"
)

const (
	AssetCountDoctype     = "AssetCount"
	AssetCountScanDoctype = "AssetCountScan"

	countCounting      = "Counting"
	countSecond        = "Second count"
	countInvestigating = "Investigating"
	countClosed        = "Closed"
	countCancelled     = "Cancelled"

	findMissing   = "Missing"
	findFound     = "Found"
	findDuplicate = "Duplicate"

	findingOpen    = "Open"
	findingCleared = "Cleared" // the second count settled it
	findingDecided = "Decided"

	outcomeFoundHere = "Found here"
	outcomeMoved     = "Moved"
	outcomeLost      = "Lost"
	outcomeMovedHere = "Moved here"
	outcomeSentBack  = "Sent back"
	outcomeMistake   = "Scanned by mistake"
	outcomeToAdd     = "Asset to add"
	outcomeLabelOff  = "Second label removed"

	// countRepeatSeconds: the same person scanning the same tag again this soon
	// is one scan the reader sent twice, not a second label.
	countRepeatSeconds = 3
)

// AssetCountFinding is one difference between the scans and the register.
type AssetCountFinding struct {
	Key        string   `json:"key"`
	Asset      string   `json:"asset"` // empty when the code is not on the register
	Code       string   `json:"code"`
	Tag        string   `json:"tag"`
	Name       string   `json:"name"`
	Kind       string   `json:"kind"`
	State      string   `json:"state"`
	Outcome    string   `json:"outcome"`
	Note       string   `json:"note"`
	ToLocation string   `json:"to_location"`
	DecidedBy  string   `json:"decided_by"`
	DecidedAt  string   `json:"decided_at"`
	Outcomes   []string `json:"outcomes,omitempty"` // the choices, only in the answer
}

// AssetCountScanRow is one scan as its counter sees it.
type AssetCountScanRow struct {
	Asset string `json:"asset"`
	Code  string `json:"code"`
	Name  string `json:"name"`
	By    string `json:"by"`
	Round int    `json:"round"`
	Known bool   `json:"known"`
	Again bool   `json:"again"` // scanned before in this round
}

// AssetCountView is a count as its screen shows it. While people count, it
// never says how many assets are expected.
type AssetCountView struct {
	ID        string              `json:"id"`
	Code      string              `json:"code"`
	Location  string              `json:"location"`
	Status    string              `json:"status"`
	StartedBy string              `json:"started_by"`
	StartedAt string              `json:"started_at"`
	Reason    string              `json:"reason"`
	Open      int                 `json:"open"` // differences not settled yet
	Scans     []AssetCountScanRow `json:"scans,omitempty"`
	Findings  []AssetCountFinding `json:"findings,omitempty"`
}

func countErr(code, format string, args ...interface{}) error {
	return &ValidationError{Code: code, Message: fmt.Sprintf(format, args...)}
}

// countFindings reads a count's differences.
func countFindings(data map[string]interface{}) []AssetCountFinding {
	out := []AssetCountFinding{}
	raw, err := json.Marshal(data["findings"])
	if err == nil {
		err = json.Unmarshal(raw, &out)
	}
	if err != nil {
		log.Printf("[ASSETS] unreadable findings on a count: %v", err)
	}
	return out
}

func openFindings(findings []AssetCountFinding) int {
	n := 0
	for _, f := range findings {
		if f.State == findingOpen {
			n++
		}
	}
	return n
}

// lockCount takes a count for writing and refuses one that is not at a step
// the action belongs to.
func lockCount(tx *sql.Tx, schema, id string, steps ...string) (map[string]interface{}, string, error) {
	data, status, err := lockDocTx(tx, schema, AssetCountDoctype, id)
	if err != nil {
		return nil, "", countErr("ASSET-1740", "This count was not found.")
	}
	return data, status, countAtStep(status, steps...)
}

func countAtStep(status string, steps ...string) error {
	for _, s := range steps {
		if s == status {
			return nil
		}
	}
	return countErr("ASSET-1740", "This count is %s.", strings.ToLower(status))
}

// StartAssetCount opens a count for a place, one at a time per place.
func StartAssetCount(tenantID, location, username, userID string) (string, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(location) == "" {
		return "", countErr("ASSET-1741", "Choose the location.")
	}
	if location, err = ResolveLocationReference(tenantID, location); err != nil {
		return "", err
	}
	open := func(q interface {
		QueryRow(string, ...interface{}) *sql.Row
	}) error {
		var code string
		err := q.QueryRow(fmt.Sprintf(`SELECT COALESCE(NULLIF(data->>'code', ''), id) FROM %s.documents WHERE doctype = $1 AND deleted_at IS NULL
			AND data->>'location' = $2 AND status IN ($3, $4, $5) LIMIT 1`, schema), AssetCountDoctype, location, countCounting, countSecond, countInvestigating).Scan(&code)
		if err == sql.ErrNoRows {
			return nil
		}
		if err != nil {
			return err
		}
		return countErr("ASSET-1736", "Count %s is still open here.", code)
	}
	if err := open(db.DB); err != nil { // before a number is used up
		return "", err
	}
	id := NewDocID("AC")
	data := map[string]interface{}{"location": location, "started_by": username, "status": countCounting}
	issueNumberInto(data, tenantID, AssetCountDoctype, id, "", location)
	raw, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	tx, err := db.DB.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock(hashtext($1))`, schema+":asset-count:"+location); err != nil {
		return "", err
	}
	if err := open(tx); err != nil {
		return "", err
	}
	if _, err := tx.Exec(fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, $4, %s)`,
		schema, ownerSQL(schema, "$5")), id, AssetCountDoctype, raw, countCounting, userID); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	LogAuditEvent(tenantID, username, "ASSET_COUNT_START", "SUCCESS", fmt.Sprintf("Count %s started at %s", id, location))
	return id, nil
}

// countedAsset finds the asset a scanned code stands for. No asset is no
// error: the code is recorded as something found that is not on the register.
func countedAsset(tenantID, code string) (*AssetLookupRow, error) {
	rows, err := AssetLookup(tenantID, code)
	if err != nil {
		return nil, err
	}
	var best []AssetLookupRow
	bestRank := 9
	for _, row := range rows {
		if row.Kind != "asset" {
			return nil, countErr("ASSET-1738", "%s is an item's code. Scan the asset tag.", code)
		}
		rank := 2 // its serial number, which two makers may share
		switch {
		case row.TagNo == cleanTag(code) || row.OldTag:
			rank = 0
		case row.ID == code || row.Code == code:
			rank = 1
		}
		if rank < bestRank {
			best, bestRank = nil, rank
		}
		if rank == bestRank {
			best = append(best, row)
		}
	}
	if len(best) > 1 {
		return nil, countErr("ASSET-1739", "%d assets have %s. Scan the asset tag.", len(best), code)
	}
	if len(best) == 1 {
		return &best[0], nil
	}
	return nil, nil
}

func assetIsLive(status string) bool { return status != "Disposed" && status != "Cancelled" }

// ScanAssetCount records one scan of the round being counted.
func ScanAssetCount(tenantID, countID, code, username, userID string) (*AssetCountScanRow, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, countErr("ASSET-1741", "Scan a tag.")
	}
	asset, err := countedAsset(tenantID, code)
	if err != nil {
		return nil, err
	}
	tx, err := db.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	// Shared: many people scan at once, and nobody scans while it is finished.
	var status, location string
	err = tx.QueryRow(fmt.Sprintf(`SELECT status, COALESCE(data->>'location', '') FROM %s.documents
		WHERE doctype = $1 AND id = $2 AND deleted_at IS NULL FOR SHARE`, schema), AssetCountDoctype, countID).Scan(&status, &location)
	if err == sql.ErrNoRows {
		return nil, countErr("ASSET-1740", "This count was not found.")
	}
	if err != nil {
		return nil, err
	}
	if err := countAtStep(status, countCounting, countSecond); err != nil {
		return nil, err
	}
	row := &AssetCountScanRow{Code: code, By: username, Round: 1}
	if status == countSecond {
		row.Round = 2
	}
	here, key := false, "code:"+cleanTag(code)
	if asset != nil {
		var state, at string
		if err := tx.QueryRow(fmt.Sprintf(`SELECT status, COALESCE(data->>'location', '') FROM %s.documents WHERE doctype = 'Asset' AND id = $1`, schema), asset.ID).Scan(&state, &at); err != nil {
			return nil, err
		}
		here, key = assetIsLive(state) && at == location, asset.ID
		row.Asset, row.Known, row.Name = asset.ID, true, asset.Name
		row.Code = firstNonEmpty(asset.TagNo, asset.Code)
	}
	var seen, justNow bool
	if err := tx.QueryRow(fmt.Sprintf(`SELECT COUNT(*) > 0, COALESCE(BOOL_OR(data->>'by' = $5 AND created_at > CURRENT_TIMESTAMP - make_interval(secs => $6)), FALSE)
		FROM %s.documents WHERE doctype = $1 AND data->>'count' = $2 AND data->>'round' = $3 AND data->>'key' = $4 AND deleted_at IS NULL`, schema),
		AssetCountScanDoctype, countID, fmt.Sprint(row.Round), key, username, countRepeatSeconds).Scan(&seen, &justNow); err != nil {
		return nil, err
	}
	row.Again = seen
	if justNow {
		return row, nil
	}
	raw, err := json.Marshal(map[string]interface{}{"count": countID, "location": location, "key": key, "asset": row.Asset, "code": row.Code,
		"name": row.Name, "round": row.Round, "here": here, "again": seen, "by": username, "status": "Recorded"})
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, 'Recorded', %s)`,
		schema, ownerSQL(schema, "$4")), NewDocIDCompact("ACS"), AssetCountScanDoctype, raw, userID); err != nil {
		return nil, err
	}
	return row, tx.Commit()
}

type countScan struct {
	Key, Asset, Code, By string
	Round                int
	Here                 bool
}

func countScansTx(tx *sql.Tx, schema, countID string) ([]countScan, error) {
	rows, err := tx.Query(fmt.Sprintf(`SELECT data->>'key', COALESCE(data->>'asset', ''), COALESCE(data->>'code', ''), COALESCE(data->>'by', ''),
		data->>'round' = '2', data->>'here' = 'true' FROM %s.documents
		WHERE doctype = $1 AND data->>'count' = $2 AND deleted_at IS NULL ORDER BY created_at, id`, schema), AssetCountScanDoctype, countID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []countScan
	for rows.Next() {
		s, second := countScan{Round: 1}, false
		if err := rows.Scan(&s.Key, &s.Asset, &s.Code, &s.By, &second, &s.Here); err != nil {
			return nil, err
		}
		if second {
			s.Round = 2
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

type countAsset struct {
	ID, Code, Tag, Name string
	Here, Expected      bool
}

// countAssetsTx reads the assets at the place and every scanned one. Expected
// means it was already there when the count began: one made or moved in since
// is not missing.
func countAssetsTx(tx *sql.Tx, schema, countID, location string) (map[string]countAsset, error) {
	rows, err := tx.Query(fmt.Sprintf(`
		SELECT a.id, COALESCE(NULLIF(a.data->>'code', ''), a.id), COALESCE(a.data->>'tag_no', ''),
		       COALESCE(NULLIF(a.data->>'category', ''), a.data->>'item_code', ''),
		       a.status NOT IN ('Disposed', 'Cancelled') AND COALESCE(a.data->>'location', '') = $2,
		       a.created_at <= c.created_at AND COALESCE(a.data->>'located_at', '') <= to_char(c.created_at, $5::text)
		  FROM %s.documents a JOIN %s.documents c ON c.doctype = $3 AND c.id = $1
		 WHERE a.doctype = 'Asset' AND a.deleted_at IS NULL
		   AND (a.data->>'location' = $2 OR a.id IN (SELECT s.data->>'asset' FROM %s.documents s WHERE s.doctype = $4 AND s.data->>'count' = $1))`,
		schema, schema, schema), countID, location, AssetCountDoctype, AssetCountScanDoctype, assetLocatedFormat)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]countAsset{}
	for rows.Next() {
		var a countAsset
		var before bool
		if err := rows.Scan(&a.ID, &a.Code, &a.Tag, &a.Name, &a.Here, &before); err != nil {
			return nil, err
		}
		a.Expected = a.Here && before
		out[a.ID] = a
	}
	return out, rows.Err()
}

// compareCount works out the differences of a finished round. In the second
// round it settles the first round's differences and adds what is new.
func compareCount(round int, prior []AssetCountFinding, assets map[string]countAsset, scans []countScan) []AssetCountFinding {
	type tally struct {
		n    int
		here bool
		scan countScan
	}
	seen := map[string]*tally{}
	for _, s := range scans {
		if s.Round != round {
			continue
		}
		t := seen[s.Key]
		if t == nil {
			t = &tally{scan: s}
			seen[s.Key] = t
		}
		t.n++
		t.here = t.here || s.Here
	}
	findings := append([]AssetCountFinding{}, prior...)
	at := map[string]int{}
	for i := range findings {
		f := &findings[i]
		at[f.Key] = i
		t := seen[strings.TrimPrefix(f.Key, f.Kind+":")]
		a := assets[f.Asset]
		switch f.Kind {
		case findMissing:
			if t != nil || !a.Expected {
				f.State = findingCleared
			}
		case findDuplicate:
			if t != nil && t.n == 1 {
				f.State = findingCleared
			}
		case findFound:
			if a.Here {
				f.State = findingCleared
			}
		}
	}
	add := func(kind, key, asset, code string) {
		f := AssetCountFinding{Key: kind + ":" + key, Asset: asset, Code: code, Kind: kind, State: findingOpen}
		if a, ok := assets[asset]; ok {
			f.Code, f.Tag, f.Name = a.Code, a.Tag, a.Name
		}
		if i, ok := at[f.Key]; ok {
			findings[i] = f // seen again in this round
			return
		}
		findings = append(findings, f)
	}
	if round == 1 {
		for id, a := range assets {
			if a.Expected && seen[id] == nil {
				add(findMissing, id, id, a.Code)
			}
		}
	}
	for key, t := range seen {
		if t.scan.Asset != "" && t.n > 1 {
			add(findDuplicate, key, t.scan.Asset, t.scan.Code)
		}
		if !t.here && !assets[t.scan.Asset].Here {
			add(findFound, key, t.scan.Asset, t.scan.Code)
		}
	}
	sort.SliceStable(findings, func(i, j int) bool { return findings[i].Key < findings[j].Key })
	return findings
}

// FinishAssetCount ends the round being counted: the count closes when all of
// it matches, else goes to a second count, and from there to an investigation.
func FinishAssetCount(tenantID, countID, username string) (string, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return "", err
	}
	tx, err := db.DB.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	data, status, err := lockCount(tx, schema, countID, countCounting, countSecond)
	if err != nil {
		return "", err
	}
	assets, err := countAssetsTx(tx, schema, countID, strField(data, "location"))
	if err != nil {
		return "", err
	}
	scans, err := countScansTx(tx, schema, countID)
	if err != nil {
		return "", err
	}
	round, next := 1, countSecond
	if status == countSecond {
		round, next = 2, countInvestigating
	}
	findings := compareCount(round, countFindings(data), assets, scans)
	open := openFindings(findings)
	if open == 0 {
		next = countClosed
	}
	data["findings"] = findings
	if err := SetAuditActorTx(tx, username); err != nil {
		return "", err
	}
	if err := writeDocTx(tx, schema, AssetCountDoctype, countID, data, next); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	LogAuditEvent(tenantID, username, "ASSET_COUNT_FINISH", "SUCCESS", fmt.Sprintf("Count %s: round %d finished, %d differences, now %s", countID, round, open, next))
	return next, nil
}

// countOutcomes are the answers a difference can be given.
func countOutcomes(f AssetCountFinding, live bool) []string {
	switch {
	case f.Kind == findMissing:
		return []string{outcomeFoundHere, outcomeMoved, outcomeLost}
	case f.Kind == findDuplicate:
		return []string{outcomeLabelOff, outcomeMistake}
	case live:
		return []string{outcomeMovedHere, outcomeSentBack, outcomeMistake}
	}
	return []string{outcomeToAdd, outcomeSentBack, outcomeMistake}
}

// DecideAssetCount settles one difference of an investigation. The count
// closes with the last one.
func DecideAssetCount(tenantID, countID, key, outcome, note, toLocation, username string) (string, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return "", err
	}
	note = strings.TrimSpace(note)
	if toLocation, err = ResolveLocationReference(tenantID, toLocation); err != nil {
		return "", err
	}
	tx, err := db.DB.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	data, _, err := lockCount(tx, schema, countID, countInvestigating)
	if err != nil {
		return "", err
	}
	location := strField(data, "location")
	findings := countFindings(data)
	var f *AssetCountFinding
	for i := range findings {
		if findings[i].Key == key && findings[i].State == findingOpen {
			f = &findings[i]
		}
	}
	if f == nil {
		return "", countErr("ASSET-1741", "This difference is already decided.")
	}
	live := false
	if f.Asset != "" {
		if err := tx.QueryRow(fmt.Sprintf(`SELECT status NOT IN ('Disposed', 'Cancelled') AND deleted_at IS NULL FROM %s.documents WHERE doctype = 'Asset' AND id = $1`, schema), f.Asset).Scan(&live); err != nil && err != sql.ErrNoRows {
			return "", err
		}
	}
	allowed := false
	for _, o := range countOutcomes(*f, live) {
		allowed = allowed || o == outcome
	}
	if !allowed {
		return "", countErr("ASSET-1741", "Choose what happened to %s.", firstNonEmpty(f.Tag, f.Code))
	}
	moveTo := ""
	switch outcome {
	case outcomeMoved:
		if toLocation == "" || toLocation == location {
			return "", countErr("ASSET-1741", "Choose the place it moved to.")
		}
		moveTo = toLocation
	case outcomeMovedHere:
		moveTo = location
	case outcomeLost:
		if note == "" {
			return "", countErr("ASSET-1741", "Say how it was lost.")
		}
		scans, err := countScansTx(tx, schema, countID)
		if err != nil {
			return "", err
		}
		counted := strings.EqualFold(strField(data, "started_by"), username)
		for _, s := range scans {
			counted = counted || strings.EqualFold(s.By, username)
		}
		if counted {
			return "", countErr("ASSET-1742", "Someone who did not count must confirm a loss.")
		}
	}
	if err := SetAuditActorTx(tx, username); err != nil {
		return "", err
	}
	if moveTo != "" {
		if _, err := moveAssetTx(tx, schema, f.Asset, assetMove{Location: moveTo, KeepCustodian: true, AnyLive: true, Actor: username}); err != nil {
			return "", err
		}
	}
	f.State, f.Outcome, f.Note, f.ToLocation = findingDecided, outcome, note, moveTo
	f.DecidedBy, f.DecidedAt = username, time.Now().UTC().Format(time.RFC3339)
	data["findings"] = findings
	next := countInvestigating
	if openFindings(findings) == 0 {
		next = countClosed
	}
	if err := writeDocTx(tx, schema, AssetCountDoctype, countID, data, next); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	LogAuditEvent(tenantID, username, "ASSET_COUNT_DECIDE", "SUCCESS", fmt.Sprintf("Count %s: %s %s is %s. %s", countID, f.Kind, f.Code, outcome, note))
	return next, nil
}

// CancelAssetCount drops a count begun by mistake. One under investigation
// has differences to answer for, so it cannot be dropped.
func CancelAssetCount(tenantID, countID, reason, username string) error {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	if reason = strings.TrimSpace(reason); reason == "" {
		return countErr("ASSET-1741", "Say why it is cancelled.")
	}
	tx, err := db.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	data, _, err := lockCount(tx, schema, countID, countCounting, countSecond)
	if err != nil {
		return err
	}
	data["reason"], data["cancelled_by"] = reason, username
	if err := SetAuditActorTx(tx, username); err != nil {
		return err
	}
	if err := writeDocTx(tx, schema, AssetCountDoctype, countID, data, countCancelled); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	LogAuditEvent(tenantID, username, "ASSET_COUNT_CANCEL", "SUCCESS", fmt.Sprintf("Count %s cancelled: %s", countID, reason))
	return nil
}

func assetCountView(id, status, startedAt string, data map[string]interface{}) AssetCountView {
	return AssetCountView{ID: id, Code: firstNonEmpty(strField(data, "code"), id), Location: strField(data, "location"), Status: status,
		StartedBy: strField(data, "started_by"), StartedAt: startedAt, Reason: strField(data, "reason"), Open: openFindings(countFindings(data))}
}

// AssetCounts lists counts, newest first. visible is the session's own rule
// for which stores it may see.
func AssetCounts(tenantID string, visible func(map[string]interface{}) bool) ([]AssetCountView, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT id, status, to_char(created_at, 'YYYY-MM-DD HH24:MI'), data FROM %s.documents
		WHERE doctype = $1 AND deleted_at IS NULL ORDER BY created_at DESC, id DESC LIMIT 500`, schema), AssetCountDoctype)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AssetCountView{}
	for rows.Next() {
		var id, status, at, raw string
		if err := rows.Scan(&id, &status, &at, &raw); err != nil {
			return nil, err
		}
		data := map[string]interface{}{}
		if err := json.Unmarshal([]byte(raw), &data); err != nil {
			log.Printf("[ASSETS] corrupt AssetCount %s: %v", id, err)
			continue
		}
		if visible == nil || visible(data) {
			out = append(out, assetCountView(id, status, at, data))
		}
	}
	return out, rows.Err()
}

// GetAssetCount is one count for its screen: while it is counted, only what
// this person scanned; after that, every difference.
func GetAssetCount(tenantID, countID, username string) (*AssetCountView, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	var status, at, raw string
	err = db.DB.QueryRow(fmt.Sprintf(`SELECT status, to_char(created_at, 'YYYY-MM-DD HH24:MI'), data FROM %s.documents
		WHERE doctype = $1 AND id = $2 AND deleted_at IS NULL`, schema), AssetCountDoctype, countID).Scan(&status, &at, &raw)
	if err == sql.ErrNoRows {
		return nil, countErr("ASSET-1740", "This count was not found.")
	}
	if err != nil {
		return nil, err
	}
	data := map[string]interface{}{}
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		return nil, err
	}
	view := assetCountView(countID, status, at, data)
	for _, f := range countFindings(data) {
		if status == countSecond && f.State != findingOpen {
			continue
		}
		if status == countInvestigating && f.State == findingOpen {
			live := false
			if f.Asset != "" {
				_, st, err := fetchDocData(tenantID, "Asset", f.Asset)
				live = err == nil && assetIsLive(st)
			}
			f.Outcomes = countOutcomes(f, live)
		}
		view.Findings = append(view.Findings, f)
	}
	round := map[string]string{countCounting: "1", countSecond: "2"}[status]
	if round == "" {
		return &view, nil
	}
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT data FROM %s.documents WHERE doctype = $1 AND data->>'count' = $2 AND data->>'round' = $3
		AND data->>'by' = $4 AND deleted_at IS NULL ORDER BY created_at DESC, id DESC`, schema), AssetCountScanDoctype, countID, round, username)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var b string
		var s AssetCountScanRow
		if err := rows.Scan(&b); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(b), &s); err != nil {
			return nil, err
		}
		s.Known = s.Asset != ""
		view.Scans = append(view.Scans, s)
	}
	return &view, rows.Err()
}

// assetUnderInvestigation refuses to dispose of an asset a count is still
// looking into, so a loss is never booked before it is confirmed.
func assetUnderInvestigation(schema, assetID string) error {
	var code string
	err := db.DB.QueryRow(fmt.Sprintf(`SELECT COALESCE(NULLIF(c.data->>'code', ''), c.id) FROM %s.documents c
		WHERE c.doctype = $1 AND c.deleted_at IS NULL AND c.status IN ($2, $3)
		  AND c.data->'findings' @> jsonb_build_array(jsonb_build_object('asset', $4::text, 'state', $5::text)) LIMIT 1`, schema),
		AssetCountDoctype, countSecond, countInvestigating, assetID, findingOpen).Scan(&code)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	return countErr("ASSET-1737", "Count %s is still looking into this asset.", code)
}

// AssetsHeldBy lists the assets in an employee's name, by the employee's id
// or code: what a leaver has to hand back.
func AssetsHeldBy(tenantID, employeeRef string) ([]AssetLookupRow, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	refs := []string{strings.ToLower(strings.TrimSpace(employeeRef))}
	if refs[0] == "" {
		return []AssetLookupRow{}, nil
	}
	id, emp, err := hrEmployeeByRef(schema, employeeRef)
	if err != nil {
		return nil, err
	}
	code := refs[0]
	if emp != nil {
		refs[0] = strings.ToLower(id)
		code = strings.ToLower(firstNonEmpty(strField(emp, "code"), id))
	}
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT id, status, COALESCE(NULLIF(data->>'code', ''), id), COALESCE(data->>'tag_no', ''),
		COALESCE(NULLIF(data->>'category', ''), data->>'item_code', ''), COALESCE(data->>'serial_number', ''), COALESCE(data->>'location', '')
		FROM %s.documents WHERE doctype = 'Asset' AND deleted_at IS NULL AND status NOT IN ('Disposed', 'Cancelled')
		AND LOWER(TRIM(data->>'custodian')) IN ($1, $2) ORDER BY id`, schema), refs[0], code)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AssetLookupRow{}
	for rows.Next() {
		row := AssetLookupRow{Kind: "asset", Custodian: employeeRef, Use: "Store equipment"}
		var status string
		if err := rows.Scan(&row.ID, &status, &row.Code, &row.TagNo, &row.Name, &row.Serial, &row.Location); err != nil {
			return nil, err
		}
		row.State = assetState(status)
		out = append(out, row)
	}
	return out, rows.Err()
}

// ExitAssets lists what the employee of an offboarding checklist still holds,
// for a session that may read that checklist.
func ExitAssets(tenantID, checklistID string, session SessionScope) ([]AssetLookupRow, error) {
	session, err := ResolveSessionScope(tenantID, onboardingDoctype, session)
	if err != nil {
		return nil, err
	}
	data, _, err := fetchDocData(tenantID, onboardingDoctype, checklistID)
	if err != nil {
		return nil, &ValidationError{Code: "HR-0531", Message: "no onboarding or offboarding checklist has this id"}
	}
	if constraints, known := ScopeConstraints(onboardingDoctype, session); known && DocumentMatchesScope(constraints, data) != "" {
		return nil, &ValidationError{Code: "GLOBAL-0011", Message: "this checklist is not yours to read"}
	}
	if strField(data, "checklist_type") != "Offboarding" {
		return []AssetLookupRow{}, nil
	}
	return AssetsHeldBy(tenantID, strField(data, "employee_id"))
}
