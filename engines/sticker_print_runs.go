// engines: keeps how far a long sticker run got, so it resumes where it stopped and never prints
// twice on its own.

package engines

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"wholeops_erp/db"
)

// Ask 639.4 (owner, 2026-12-23: "if i resume it resume from the stopped one
// ... not redoing again from beginning ... should not again print 100000
// continuously unless user has requested again"). The browser sends a long
// run to PrintBridge in parts and tells the server after each part how many
// labels have gone out. done only ever grows. A run left below its total -
// the user's Stop, a failed part, a closed browser - is Unfinished: Sticker
// Printing lists it with Resume and Discard, and only the user's Resume sends
// it again, from the next label. A finished or discarded run is never listed.
// Nothing here prints: the server keeps the count and the request to resend.

// StickerRun is one long run as Sticker Printing lists it.
type StickerRun struct {
	RequestKey  string          `json:"request_key"`
	Title       string          `json:"title"`
	PrinterCode string          `json:"printer_code"`
	Request     json.RawMessage `json:"request"`
	Total       int             `json:"total"`
	Done        int             `json:"done"`
	Status      string          `json:"status"`
	UpdatedAt   string          `json:"updated_at"`
}

// StickerRunProgress is what the browser reports: on the first part the
// request it sent (kept for Resume), after every part the labels gone out.
type StickerRunProgress struct {
	RequestKey  string          `json:"request_key"`
	Title       string          `json:"title"`
	PrinterCode string          `json:"printer_code"`
	Request     json.RawMessage `json:"request"`
	Total       int             `json:"total"`
	Done        int             `json:"done"`
}

const (
	stickerRunPrinting  = "Printing"
	stickerRunDone      = "Done"
	stickerRunDiscarded = "Discarded"
	// stickerRunListDays is how long an Unfinished run stays on the list.
	stickerRunListDays = 14
)

// SaveStickerRunProgress records a run's progress for the user who prints
// it. The count never goes back, a run reaching its total is Done, and a
// discarded run stays discarded.
func SaveStickerRunProgress(tenantID, userID string, p StickerRunProgress) (StickerRun, error) {
	var out StickerRun
	key := strings.TrimSpace(p.RequestKey)
	if key == "" || len(key) > 80 {
		return out, &ValidationError{Code: "GLOBAL-0002", SubFor: "Run", Message: "the run has no print key"}
	}
	if p.Total <= 0 || p.Done < 0 || p.Done > p.Total {
		return out, &ValidationError{Code: "GLOBAL-0002", SubFor: "Run", Message: fmt.Sprintf("%d of %d labels is not a run's progress", p.Done, p.Total)}
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return out, err
	}
	body := p.Request
	if len(body) == 0 || !json.Valid(body) {
		body = json.RawMessage(`{}`)
	}
	title := strings.TrimSpace(p.Title)
	if len(title) > 200 {
		title = title[:200]
	}
	printer := strings.TrimSpace(p.PrinterCode)
	if len(printer) > 100 {
		printer = printer[:100]
	}
	var raw []byte
	var updated time.Time
	err = db.DB.QueryRow(fmt.Sprintf(`
		INSERT INTO %[1]s.sticker_print_runs AS r (request_key, printed_by, title, printer_code, request_body, total_labels, done_labels, status)
		VALUES ($1, $2, $3, $4, $5::jsonb, $6, $7, CASE WHEN $7::int >= $6::int THEN $8 ELSE $9 END)
		ON CONFLICT (request_key) DO UPDATE SET
		       done_labels = GREATEST(r.done_labels, EXCLUDED.done_labels),
		       status = CASE WHEN r.status = $10 THEN r.status
		                     WHEN GREATEST(r.done_labels, EXCLUDED.done_labels) >= r.total_labels THEN $8 ELSE $9 END,
		       updated_at = CURRENT_TIMESTAMP
		 WHERE r.printed_by = EXCLUDED.printed_by
		RETURNING request_key, title, printer_code, request_body, total_labels, done_labels, status, updated_at`, schema),
		key, userID, title, printer, string(body), p.Total, p.Done, stickerRunDone, stickerRunPrinting, stickerRunDiscarded).
		Scan(&out.RequestKey, &out.Title, &out.PrinterCode, &raw, &out.Total, &out.Done, &out.Status, &updated)
	if err == sql.ErrNoRows {
		return out, &ValidationError{Code: "GLOBAL-0011", SubFor: "Run", Message: "this run was started by someone else"}
	}
	if err != nil {
		return out, err
	}
	out.Request, out.UpdatedAt = raw, updated.Format(time.RFC3339)
	return out, nil
}

// OpenStickerRuns lists the user's Unfinished runs of the last two weeks,
// newest first.
func OpenStickerRuns(tenantID, userID string) ([]StickerRun, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT request_key, title, printer_code, request_body, total_labels, done_labels, status, updated_at
		  FROM %s.sticker_print_runs
		 WHERE printed_by = $1 AND status = $2 AND done_labels < total_labels
		   AND updated_at > CURRENT_TIMESTAMP - make_interval(days => $3)
		 ORDER BY updated_at DESC LIMIT 20`, schema), userID, stickerRunPrinting, stickerRunListDays)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []StickerRun{}
	for rows.Next() {
		var r StickerRun
		var raw []byte
		var updated time.Time
		if err := rows.Scan(&r.RequestKey, &r.Title, &r.PrinterCode, &raw, &r.Total, &r.Done, &r.Status, &updated); err != nil {
			return nil, err
		}
		r.Request, r.UpdatedAt = raw, updated.Format(time.RFC3339)
		out = append(out, r)
	}
	return out, rows.Err()
}

// DiscardStickerRun takes an Unfinished run off the list for good; what is
// left of it is never printed unless the user prints it again.
func DiscardStickerRun(tenantID, userID, key string) error {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	res, err := db.DB.Exec(fmt.Sprintf(`UPDATE %s.sticker_print_runs SET status = $1, updated_at = CURRENT_TIMESTAMP
		WHERE request_key = $2 AND printed_by = $3 AND status = $4`, schema), stickerRunDiscarded, strings.TrimSpace(key), userID, stickerRunPrinting)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return &ValidationError{Code: "GLOBAL-0004", SubFor: "Run", Message: "no unfinished run of yours has that key"}
	}
	return nil
}
