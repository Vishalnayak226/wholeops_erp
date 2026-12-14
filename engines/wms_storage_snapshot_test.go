package engines

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"wholeops_erp/db"
)

// TestStorageSnapshotJobLetsStorageBeBilled (540.1): before this job nothing
// took the daily stock count, so Capture storage charges found 0 snapshot days
// and billed a 3PL client nothing. The day's job counts the client's stock once
// (a second run that day adds nothing), the period then has a snapshot day, and
// the storage charge is captured. A stopped job ends without counting.
func TestStorageSnapshotJobLetsStorageBeBilled(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID := "default"
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		t.Fatal(err)
	}
	for _, doctype := range []string{"StorageBillingRate", "CapturedCharge", "StorageBalanceSnapshot"} {
		if _, err := db.DB.Exec("INSERT INTO "+schema+".doctype_meta (name, module, module_key, document_type) VALUES ($1,'Inventory','inventory','Master') ON CONFLICT (name) DO NOTHING", doctype); err != nil {
			t.Fatalf("register test doctype %s: %v", doctype, err)
		}
	}
	suffix := NewDocIDCompact("540")
	owner, location, bin, item, rateCode := "OWNER-"+suffix, "WH-"+suffix, "BIN-"+suffix, "SKU-"+suffix, "SR-"+suffix
	today := BusinessToday()
	t.Cleanup(func() {
		// The package's tests share the local database: remove only this run's namespace.
		_, _ = db.DB.Exec("DELETE FROM "+schema+".bin_stock WHERE bin_code = $1", bin)
		_, _ = db.DB.Exec("DELETE FROM "+schema+".documents WHERE data->>'owner_id' = $1 OR id IN ($2, $3)", owner, "DOC-"+rateCode, "DOC-"+bin)
	})
	seed := func(doctype, id string, data map[string]interface{}) {
		payload, _ := json.Marshal(data)
		if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1,$2,$3,'Active','system')`, schema), id, doctype, payload); err != nil {
			t.Fatalf("seed %s: %v", doctype, err)
		}
	}
	seed("StorageBillingRate", "DOC-"+rateCode, map[string]interface{}{"code": rateCode, "owner_id": owner, "location_code": location, "storage_rate_per_unit_per_day": 2.0, "handling_rate_per_task": 0.0})
	seed("Bin", "DOC-"+bin, map[string]interface{}{"bin_code": bin, "location": location, "owner_id": owner, "bin_type": "PickFace", "capacity": 100})
	if _, err := db.DB.Exec("INSERT INTO "+schema+".bin_stock (bin_code, sku, location_code, condition, qty) VALUES ($1,$2,$3,'Good',10)", bin, item, location); err != nil {
		t.Fatalf("seed bin stock: %v", err)
	}
	snapshots := func() int {
		var n int
		if err := db.DB.QueryRow("SELECT count(*) FROM "+schema+".documents WHERE doctype = 'StorageBalanceSnapshot' AND data->>'owner_id' = $1 AND data->>'snapshot_date' = $2", owner, today).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	stopped, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := runStorageSnapshotJob(stopped, schema, Job{}); err == nil || snapshots() != 0 {
		t.Fatalf("a stopped job must end without counting: err=%v snapshots=%d", err, snapshots())
	}

	if rows, err := GetStorageBillingV2(tenantID, owner, today, today); err != nil || len(rows) != 1 || rows[0].SnapshotDays != 0 {
		t.Fatalf("before the job: rows=%+v err=%v; want one rate with no snapshot day", rows, err)
	}
	res, err := runStorageSnapshotJob(context.Background(), schema, Job{})
	if err != nil || res["date"] != today {
		t.Fatalf("snapshot job = %v, %v", res, err)
	}
	// The day's count is the stock row plus the all-item rate's zero marker
	// (CaptureStorageBalanceSnapshot); billing sums them per day.
	first := snapshots()
	if first == 0 {
		t.Fatal("the job counted nothing for a client with stock and an active rate")
	}
	if _, err := runStorageSnapshotJob(context.Background(), schema, Job{}); err != nil || snapshots() != first {
		t.Fatalf("a second run the same day must add nothing: err=%v snapshots=%d, first run %d", err, snapshots(), first)
	}
	rows, err := GetStorageBillingV2(tenantID, owner, today, today)
	if err != nil || len(rows) != 1 || rows[0].SnapshotDays != 1 || rows[0].TotalAmount != 20 {
		t.Fatalf("after the job: rows=%+v err=%v; want 1 snapshot day, 10 units x 2.00 = 20", rows, err)
	}
	if rv, err := BillingReview(tenantID, owner, today, today); err != nil || rv.StorageToBill != 20 {
		t.Fatalf("review before capture: %+v, %v; want 20 still to capture", rv, err)
	}
	if n, err := CaptureStorageCharges(tenantID, owner, today, today, "system"); err != nil || n != 1 {
		t.Fatalf("storage charges captured = %d, %v; want 1", n, err)
	}
	// 540.3: once captured, the period's storage is no longer "still to capture".
	rv, err := BillingReview(tenantID, owner, today, today)
	if err != nil {
		t.Fatal(err)
	}
	if rv.StorageToBill != 0 || rv.Captured != 20 {
		t.Fatalf("review after capture: still to capture %v, captured %v; want 0 and 20", rv.StorageToBill, rv.Captured)
	}
}

// TestStorageSnapshotCountsADedicatedWarehouse (540.1): with mixed ownership
// off, the first owner putaway dedicates the warehouse to that client and later
// putaways record no owner slice - the warehouse says whose it is. The daily
// count followed only slices and bin owners, so that client's stock counted 0
// and its storage billed nothing; it now follows the warehouse's owner too.
func TestStorageSnapshotCountsADedicatedWarehouse(t *testing.T) {
	db.InitDB(testConnStr())
	tenantID := "default"
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		t.Fatal(err)
	}
	for _, doctype := range []string{"StorageBillingRate", "StorageBalanceSnapshot"} {
		if _, err := db.DB.Exec("INSERT INTO "+schema+".doctype_meta (name, module, module_key, document_type) VALUES ($1,'Inventory','inventory','Master') ON CONFLICT (name) DO NOTHING", doctype); err != nil {
			t.Fatalf("register test doctype %s: %v", doctype, err)
		}
	}
	suffix := NewDocIDCompact("540")
	owner, location, bin, item, rateCode := "OWNER-"+suffix, "WH-"+suffix, "BIN-"+suffix, "SKU-"+suffix, "SR-"+suffix
	today := BusinessToday()
	t.Cleanup(func() {
		_, _ = db.DB.Exec("DELETE FROM "+schema+".bin_stock WHERE bin_code = $1", bin)
		_, _ = db.DB.Exec("DELETE FROM "+schema+".warehouse_owner WHERE location_code = $1", location)
		_, _ = db.DB.Exec("DELETE FROM "+schema+".documents WHERE data->>'owner_id' = $1 OR id IN ($2, $3)", owner, "DOC-"+rateCode, "DOC-"+bin)
	})
	rate, _ := json.Marshal(map[string]interface{}{"code": rateCode, "owner_id": owner, "location_code": location, "storage_rate_per_unit_per_day": 2.0, "handling_rate_per_task": 0.0})
	binDoc, _ := json.Marshal(map[string]interface{}{"bin_code": bin, "location": location, "bin_type": "PickFace", "capacity": 100}) // no owner on the bin
	for _, s := range []struct {
		q    string
		args []interface{}
	}{
		{fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1,'StorageBillingRate',$2,'Active','system')`, schema), []interface{}{"DOC-" + rateCode, rate}},
		{fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1,'Bin',$2,'Active','system')`, schema), []interface{}{"DOC-" + bin, binDoc}},
		{"INSERT INTO " + schema + ".warehouse_owner (location_code, owner_id, assigned_by, note) VALUES ($1,$2,'system','test')", []interface{}{location, owner}},
		{"INSERT INTO " + schema + ".bin_stock (bin_code, sku, location_code, condition, qty) VALUES ($1,$2,$3,'Good',7)", []interface{}{bin, item, location}},
	} {
		if _, err := db.DB.Exec(s.q, s.args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	if _, err := CaptureStorageBalanceSnapshot(tenantID, today, "system"); err != nil {
		t.Fatal(err)
	}
	rows, err := GetStorageBillingV2(tenantID, owner, today, today)
	if err != nil || len(rows) != 1 || rows[0].SnapshotDays != 1 || rows[0].TotalAmount != 14 {
		t.Fatalf("dedicated warehouse: rows=%+v err=%v; want 7 units x 2.00 = 14 for the warehouse's owner", rows, err)
	}
}
