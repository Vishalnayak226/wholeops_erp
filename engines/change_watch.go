// engines: reads the records that changed since it last looked, and hands them
// to whoever acts on changes.

package engines

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"wholeops_erp/db"

	"github.com/lib/pq"
)

// A value rule (556.5) runs when an item changes, and a workflow (556.6) when
// a record reaches a status. Records change on screens, by import, from a
// channel and through the API, so both read what changed instead of being
// called from each of those doors.
//
// Once a minute, for each reader that has something to do, the audit log says
// which records changed since it last stopped: the database writes every change
// there itself, also one that forgets to stamp updated_at. The reader starts
// two minutes before it stopped, because a transaction that was still open
// then shows its changes late, with the time it started. It therefore sees
// some changes twice and must not mind.

const (
	changeWatchOverlap = 2 * time.Minute
	changeWatchPage    = 500
)

// changedDoc is one record that changed.
type changedDoc struct {
	ID, Doctype, Status string
	Data                map[string]interface{}
	CreatedAt           time.Time
	Deleted             bool
}

// changeReader acts on changed records.
type changeReader struct {
	name string
	// wants is the record types it has a use for now; none means it is not
	// read for, and starts from that moment when it next has one.
	wants func(schema string) ([]string, error)
	take  func(ctx context.Context, tenantID, schema string, changes []changedDoc) error
	// finish, when set, runs after every look, also one that found nothing.
	finish func(ctx context.Context, tenantID, schema string) error
}

var changeReaders []changeReader

// everyMinute is the rest of a minute's work for one client: what is due by
// the clock rather than by a change.
var everyMinute []func(ctx context.Context, tenantID, schema string) error

// StartChangeWatcher reads changes for every client, once every interval.
func StartChangeWatcher(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if !IsSchedulerLeader() || db.DB == nil {
					continue
				}
				schemas, err := sweepTenantSchemas()
				if err != nil {
					log.Printf("[CHANGES] could not list clients: %v", err)
					continue
				}
				for _, schema := range schemas {
					if ctx.Err() != nil {
						return
					}
					watchChanges(ctx, schema)
				}
			}
		}
	}()
}

// watchChanges gives each reader of one client what changed for it. One
// reader's failure is logged and does not stop the others; it reads the same
// changes again next time.
func watchChanges(ctx context.Context, schema string) {
	tenantID, err := tenantIDForSchema(schema)
	if err != nil {
		return
	}
	for _, r := range changeReaders {
		if err := readChangesFor(ctx, tenantID, schema, r); err != nil {
			log.Printf("[CHANGES] %s: %s: %v", schema, r.name, err)
		}
	}
	for _, due := range everyMinute {
		if err := due(ctx, tenantID, schema); err != nil {
			log.Printf("[CHANGES] %s: %v", schema, err)
		}
	}
}

func readChangesFor(ctx context.Context, tenantID, schema string, r changeReader) error {
	doctypes, err := r.wants(schema)
	if err != nil {
		return err
	}
	if len(doctypes) == 0 {
		_, err := db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.change_cursors WHERE name = $1`, schema), r.name)
		return err
	}
	// The database's own clock throughout: it is what stamps the log.
	var from, to time.Time
	if err := db.DB.QueryRow(fmt.Sprintf(`
		INSERT INTO %s.change_cursors AS c (name, at) VALUES ($1, LOCALTIMESTAMP)
		ON CONFLICT (name) DO UPDATE SET at = c.at
		RETURNING at, LOCALTIMESTAMP`, schema), r.name).Scan(&from, &to); err != nil {
		return err
	}
	var ids []string
	err = scanRows(db.DB, fmt.Sprintf(`
		SELECT DISTINCT entity_id FROM %s.audit_logs
		 WHERE created_at >= $1 AND created_at <= $2 AND entity_type = ANY($3) AND entity_id IS NOT NULL ORDER BY 1`, schema), func(scan func(...interface{}) error) error {
		var id string
		err := scan(&id)
		ids = append(ids, id)
		return err
	}, from.Add(-changeWatchOverlap), to, pq.Array(doctypes))
	if err != nil {
		return err
	}
	for start := 0; start < len(ids); start += changeWatchPage {
		page, err := changedDocs(schema, doctypes, ids[start:min(start+changeWatchPage, len(ids))])
		if err != nil {
			return err
		}
		if err := r.take(ctx, tenantID, schema, page); err != nil {
			return err
		}
	}
	if r.finish != nil {
		if err := r.finish(ctx, tenantID, schema); err != nil {
			return err
		}
	}
	_, err = db.DB.Exec(fmt.Sprintf(`UPDATE %s.change_cursors SET at = $2 WHERE name = $1`, schema), r.name, to)
	return err
}

// changedDocs reads records as they are now; a deleted one says so.
func changedDocs(schema string, doctypes, ids []string) ([]changedDoc, error) {
	var out []changedDoc
	err := scanRows(db.DB, fmt.Sprintf(`
		SELECT id, doctype, COALESCE(status, ''), data, COALESCE(created_at, 'epoch'), deleted_at IS NOT NULL FROM %s.documents
		 WHERE id = ANY($1) AND doctype = ANY($2) ORDER BY id`, schema), func(scan func(...interface{}) error) error {
		var d changedDoc
		var raw []byte
		if err := scan(&d.ID, &d.Doctype, &d.Status, &raw, &d.CreatedAt, &d.Deleted); err != nil {
			return err
		}
		if json.Unmarshal(raw, &d.Data) != nil || d.Data == nil {
			d.Data = map[string]interface{}{}
		}
		out = append(out, d)
		return nil
	}, pq.Array(ids), pq.Array(doctypes))
	return out, err
}

// ownerSQL is the user a record made without anybody at the screen belongs to.
// created_by must name one of the client's users, and "Workflow" or "Value
// rule" is not one: then it is the 'system' user, else the client's
// administrator. Who really made it is in the audit log.
func ownerSQL(schema, param string) string {
	return fmt.Sprintf(`COALESCE((SELECT id FROM %[1]s.users WHERE id = %[2]s::text),
		(SELECT id FROM %[1]s.users ORDER BY (id = 'system') DESC, (role IN ('Super Admin', 'HR/Admin')) DESC, created_at LIMIT 1), %[2]s::text)`, schema, param)
}
