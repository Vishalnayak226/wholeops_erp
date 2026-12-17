// engines: the answer of one press over many records - what was done, and what was left with its reason.

package engines

import (
	"context"
	"database/sql"

	"wholeops_erp/db"
)

// BulkOutcome (ask 562) is what a "do all of them" press gives back: how many
// went through, and each record that did not with the words its own single
// action refused it with. One refused record never stops the rest.
type BulkOutcome struct {
	Done    int        `json:"done"`
	Skipped []BulkSkip `json:"skipped"`
}

// BulkSkip is one record a press left alone, and why.
type BulkSkip struct {
	What string `json:"what"`
	Why  string `json:"why"`
}

func (o *BulkOutcome) skip(what, why string) {
	o.Skipped = append(o.Skipped, BulkSkip{What: what, Why: why})
}

// did counts a record done, or keeps the reason it was not.
func (o *BulkOutcome) did(what string, err error) {
	if err != nil {
		o.skip(what, err.Error())
		return
	}
	o.Done++
}

func newBulkOutcome() *BulkOutcome { return &BulkOutcome{Skipped: []BulkSkip{}} }

// OneAtATime runs fn while this client's key is held, so two people pressing
// the same "do all" together never both do it: the second waits, then finds
// the work done.
func OneAtATime(ctx context.Context, tenantID, key string, fn func() error) error {
	conn, err := db.DB.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	lock := tenantID + ":" + key
	if _, err := conn.ExecContext(ctx, `SELECT pg_advisory_lock(hashtext($1))`, lock); err != nil {
		return err
	}
	defer conn.ExecContext(context.Background(), `SELECT pg_advisory_unlock(hashtext($1))`, lock)
	return fn()
}

// scanStringSet reads a one-column result as a set.
func scanStringSet(rows *sql.Rows, err error) (map[string]bool, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out[v] = true
	}
	return out, rows.Err()
}
