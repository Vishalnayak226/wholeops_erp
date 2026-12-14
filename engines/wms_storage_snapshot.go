// WMS storage snapshot: the hourly scheduler and job that take each 3PL client's
// daily stock count, so storage can be billed (item 540.1).

package engines

import (
	"context"
	"fmt"
	"log"
	"time"

	"wholeops_erp/db"
)

// Item 540.1 (ask 540): a 3PL client's storage is billed on one stock count per
// day (CaptureStorageBalanceSnapshot), and Capture storage charges skips a rate
// with no snapshot day. Nothing took that count: the guide said the system
// writes it, but only an unused API route did. This hourly scheduler queues one
// snapshot job per WMS client per business day (the key carries the day, so the
// hourly tick queues it once); the job counts only for a client with an active
// storage billing rate, so a warehouse with no 3PL clients writes nothing.

// StorageSnapshotJobType is the async job the daily snapshot scheduler queues.
const StorageSnapshotJobType = "wms_storage_snapshot"

func init() {
	RegisterJobHandler(StorageSnapshotJobType, runStorageSnapshotJob)
}

func runStorageSnapshotJob(ctx context.Context, schema string, job Job) (map[string]interface{}, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	tenantID := schemaToTenantID(schema)
	if tenantID == "" {
		return nil, fmt.Errorf("no tenant for schema %s", schema)
	}
	day := BusinessToday()
	billed, err := hasActiveStorageBillingRate(schema)
	if err != nil {
		return nil, err
	}
	if !billed {
		return map[string]interface{}{"date": day, "captured": 0, "skipped": "no active storage billing rate"}, nil
	}
	captured, err := CaptureStorageBalanceSnapshot(tenantID, day, "system")
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"date": day, "captured": captured}, nil
}

func hasActiveStorageBillingRate(schema string) (bool, error) {
	var ok bool
	err := db.DB.QueryRow(fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %s.documents
		WHERE doctype = 'StorageBillingRate' AND status = 'Active' AND deleted_at IS NULL)`, schema)).Scan(&ok)
	return ok, err
}

// StartStorageSnapshotScheduler queues the day's storage snapshot job for every
// tenant with WMS switched on.
func StartStorageSnapshotScheduler(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if !IsSchedulerLeader() { // 134.7: one server runs each sweep
					continue
				}
				if db.DB == nil {
					continue
				}
				schemas, err := sweepTenantSchemas("wms")
				if err != nil {
					log.Printf("[WMS-STORAGE-SNAPSHOT] cannot list tenant schemas: %v", err)
					continue
				}
				day := BusinessToday()
				for _, schema := range schemas {
					tenantID := schemaToTenantID(schema)
					if tenantID == "" {
						continue
					}
					if _, err := EnqueueJobContext(SystemJobContext("wms-storage-snapshot"), tenantID, StorageSnapshotJobType, nil,
						fmt.Sprintf("wms-storage-snapshot:%s:%s", tenantID, day)); err != nil {
						log.Printf("[WMS-STORAGE-SNAPSHOT] %s: could not enqueue: %v", schema, err)
					}
				}
			}
		}
	}()
}
