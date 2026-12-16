package engines

import (
	"testing"

	"wholeops_erp/db"
)

// 556.8: a store's day end lists what is open there and nothing of another
// store's, says what is clear, and never calls clear what it could not read.
func TestDayEndListsOneStoresOpenWork(t *testing.T) {
	tenant, schema, insert := stage135Tenant(t)
	all := func(string) bool { return true }

	day, err := LoadDayEnd(tenant, "S1", all)
	if err != nil || len(day.Open) != 0 || len(day.Failed) != 0 || len(day.Clear) == 0 {
		t.Fatalf("an empty store is all clear: %+v %v", day, err)
	}
	clear := len(day.Clear)

	insert("SO-1", "SalesOrder", "Released", map[string]interface{}{"code": "SO/S1/2627/001"})
	insert("SO-9", "SalesOrder", "Reserved", map[string]interface{}{"code": "SO/S1/2627/009"})
	insert("SO-9-L1", "SalesOrderLine", "Reserved", map[string]interface{}{"order_id": "SO-9", "location_code": "S1"})
	insert("SO-9-L2", "SalesOrderLine", "Reserved", map[string]interface{}{"order_id": "SO-9", "location_code": "S1"})
	insert("FT-1", "FulfillmentTask", "Pending", map[string]interface{}{"order_id": "SO-1", "location_code": "S1"})
	insert("FT-2", "FulfillmentTask", "Picking", map[string]interface{}{"order_id": "SO-1", "location_code": "S1"}) // the same order
	insert("FT-3", "FulfillmentTask", "Packed", map[string]interface{}{"order_id": "SO-2", "location_code": "S1"})
	insert("FT-4", "FulfillmentTask", "Dispatched", map[string]interface{}{"order_id": "SO-3", "location_code": "S1"})
	insert("TR-1", "TransferOrder", "Approved", map[string]interface{}{"transfer_number": "TO/1", "from_warehouse": "S1", "to_warehouse": "S2"})
	insert("TR-2", "TransferOrder", "Dispatched", map[string]interface{}{"transfer_number": "TO/2", "from_warehouse": "S2", "to_warehouse": "S1"})
	insert("GRN-1", "GRN", "Pending", map[string]interface{}{"code": "GRN-1", "location": "S1"})
	insert("GRN-2", "GRN", "Approved", map[string]interface{}{"code": "GRN-2", "location": "S1"})
	insert("HB-1", "POSHeldBill", "Held", map[string]interface{}{"location": "S1", "customer_name": "Asha"})
	insert("PS-1", "POSSession", "Open", map[string]interface{}{"location": "S1", "cashier": "ravi"})
	insert("PS-2", "POSSession", "Closed", map[string]interface{}{"location": "S1", "cashier": "mira"})
	insert("INV-1", "SalesInvoice", "Draft", map[string]interface{}{"invoice_number": "INV/1", "location": "S1"})
	if _, err := db.DB.Exec(`INSERT INTO ` + schema + `.inventory_availability (sku, location_code, on_hand, available, reserved) VALUES ('RING', 'S1', -2, -2, 0), ('RING', 'S2', 5, 5, 0)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.DB.Exec(`UPDATE ` + schema + `.documents SET created_at = now() - interval '3 days' WHERE id = 'PS-1'`); err != nil {
		t.Fatal(err)
	}

	day, err = LoadDayEnd(tenant, "S1", all)
	if err != nil || len(day.Failed) != 0 {
		t.Fatalf("%+v %v", day, err)
	}
	want := map[string]string{"accept": "SO/S1/2627/009", "orders": "SO/S1/2627/001", "parcels": "SO-2", "send": "TO/1", "receive": "TO/2", "receipts": "GRN-1", "held": "Asha", "tills": "ravi", "invoices": "INV/1", "negative": "RING (-2)"}
	for _, l := range day.Open {
		if want[l.Key] != l.Refs || l.Count != 1 {
			t.Errorf("%s: %d, %q, want 1, %q", l.Key, l.Count, l.Refs, want[l.Key])
		}
		if l.Late != (l.Key == "tills") {
			t.Errorf("%s late = %v", l.Key, l.Late)
		}
		delete(want, l.Key)
	}
	if len(want) != 0 || len(day.Open)+len(day.Clear) != clear {
		t.Errorf("not listed: %v; %d open + %d clear, want %d", want, len(day.Open), len(day.Clear), clear)
	}

	// The other store's own transfer has left and the one for it has not: nothing there.
	if other, err := LoadDayEnd(tenant, "S2", all); err != nil || len(other.Open) != 0 {
		t.Errorf("the other store's day: %+v %v", other, err)
	}
	none, err := LoadDayEnd(tenant, "S1", func(string) bool { return false })
	if err != nil || len(none.Open)+len(none.Clear) != 0 {
		t.Errorf("a role that may read nothing sees nothing: %+v %v", none, err)
	}
	if _, err := LoadDayEnd(tenant, " ", all); err == nil {
		t.Error("no store was accepted")
	}
}
