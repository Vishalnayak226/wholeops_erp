// engines: the answer of one press over many records - what was done, and what was left with its reason.

package engines

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"sync"
	"time"

	"wholeops_erp/db"
)

// BulkOutcome (ask 562) is what a "do all of them" press gives back: how many
// went through, and each record that did not with the words its own single
// action refused it with. One refused record never stops the rest.
//
// 578.4: every record is accounted for. A request may work for 55 seconds
// (request_envelope.go), and its user may lose the line; either way the press
// stops between two records and says how many it did not reach (Left) and which
// comes next (Next), so the screen goes on from there. The outcome is also kept
// on the press's Progress row (task_runs.go), where it can be read again after
// a lost answer, on any device.
type BulkOutcome struct {
	Done    int        `json:"done"`
	Skipped []BulkSkip `json:"skipped"`
	Left    int        `json:"left,omitempty"`
	Next    string     `json:"next,omitempty"`
}

// BulkSkip is one record a press left alone, and why. Doctype and ID name the
// record that puts it right, where there is one (578.3).
type BulkSkip struct {
	What    string `json:"what"`
	Why     string `json:"why"`
	Doctype string `json:"doctype,omitempty"`
	ID      string `json:"id,omitempty"`
}

// BulkRef is the record that puts a refused one right.
type BulkRef struct{ Doctype, ID string }

// Skip keeps a record that was left alone, with its reason.
func (o *BulkOutcome) Skip(what, why string, fix BulkRef) {
	o.Skipped = append(o.Skipped, BulkSkip{What: what, Why: why, Doctype: fix.Doctype, ID: fix.ID})
}

// did counts a record done, or keeps the reason it was not.
func (o *BulkOutcome) did(what string, fix BulkRef, err error) {
	if err != nil {
		o.Skip(what, err.Error(), fix)
		return
	}
	o.Done++
}

// bulkStopEarly is how long before the request's deadline a press stops, so
// its answer still reaches the screen.
const bulkStopEarly = 3 * time.Second

// Stop is asked before each record: true when the time is up or the user is
// gone. It then keeps how many were not reached and the one to go on from.
func (o *BulkOutcome) Stop(ctx context.Context, left int, next string) bool {
	if ctx.Err() == nil {
		if by, ok := ctx.Deadline(); !ok || time.Until(by) > bulkStopEarly {
			return false
		}
	}
	o.Left, o.Next = left, next
	return true
}

// NewBulkOutcome starts an outcome and has the request's Progress row keep it.
func NewBulkOutcome() *BulkOutcome {
	o := &BulkOutcome{Skipped: []BulkSkip{}}
	o.Track()
	return o
}

// Track has the request's Progress row keep this outcome, for one that is part
// of a larger answer.
func (o *BulkOutcome) Track() { trackTaskOutcome(o) }

// bulkFrom is where a press that goes on starts: the place of the record named
// next, or 0 when there is none or it is no longer listed.
func bulkFrom(n int, next string, id func(i int) string) int {
	if next != "" {
		for i := 0; i < n; i++ {
			if id(i) == next {
				return i
			}
		}
	}
	return 0
}

// oneAtATimeWait is how long a press waits for the same one already running
// before it is told so.
var oneAtATimeWait = 10 * time.Second

const oneAtATimeLook = 200 * time.Millisecond

// heldKeys are the keys this process is working under. Each holds one pool
// connection for its lock while its work needs others, so at most a quarter of
// the pool is ever held this way (578.11).
var heldKeys = struct {
	sync.Mutex
	m map[string]bool
}{m: map[string]bool{}}

// OneAtATime runs fn while this client's key is held, so two people pressing
// the same "do all" together never both do it: the second waits, then finds
// the work done. A press that waits holds no connection, and waits ten seconds
// at most: any number of them never keep the till from the database.
func OneAtATime(ctx context.Context, tenantID, key string, fn func() error) error {
	lock := tenantID + ":" + key
	for giveUp := time.Now().Add(oneAtATimeWait); ; {
		conn, err := holdKey(ctx, lock)
		if err != nil {
			return err
		}
		if conn != nil {
			defer releaseKey(conn, lock)
			return fn()
		}
		if time.Now().After(giveUp) {
			return &ValidationError{Code: "GLOBAL-1775", Message: "this is already running - see Progress, then try again"}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(oneAtATimeLook):
		}
	}
}

// holdKey takes the key, or returns nil when it is taken or enough are held.
func holdKey(ctx context.Context, lock string) (*sql.Conn, error) {
	most := max(1, db.DB.Stats().MaxOpenConnections/4)
	heldKeys.Lock()
	if heldKeys.m[lock] || len(heldKeys.m) >= most {
		heldKeys.Unlock()
		return nil, nil
	}
	heldKeys.m[lock] = true
	heldKeys.Unlock()
	letGo := func() {
		heldKeys.Lock()
		delete(heldKeys.m, lock)
		heldKeys.Unlock()
	}
	conn, err := db.DB.Conn(ctx)
	if err != nil {
		letGo()
		return nil, err
	}
	var got bool // another server process may hold it
	if err := conn.QueryRowContext(ctx, `SELECT pg_try_advisory_lock(hashtext($1))`, lock).Scan(&got); err != nil || !got {
		_ = conn.Close()
		letGo()
		return nil, err
	}
	return conn, nil
}

func releaseKey(conn *sql.Conn, lock string) {
	if _, err := conn.ExecContext(context.Background(), `SELECT pg_advisory_unlock(hashtext($1))`, lock); err != nil {
		// Not known to be unlocked: the session ends, and the lock with it.
		_ = conn.Raw(func(interface{}) error { return driver.ErrBadConn })
	}
	_ = conn.Close()
	heldKeys.Lock()
	delete(heldKeys.m, lock)
	heldKeys.Unlock()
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
