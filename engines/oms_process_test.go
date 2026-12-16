package engines

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"wholeops_erp/db"
)

// 556.2 / 556.3: Process takes many orders from Pending to a billed parcel
// with its courier's AWB in one run, an order that cannot go on is named and
// left alone, a second run changes nothing, and one press makes the manifest.

const (
	opLoc = "TEST-556-STORE"
	opSKU = "TEST-556-SKU"
)

func opFixture(t *testing.T) string {
	t.Helper()
	spInitDB()
	schema, err := db.GetTenantSchema("default")
	if err != nil {
		t.Fatal(err)
	}
	var ready bool
	if err := db.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM ` + schema + `.doctype_meta WHERE name = 'OMSBill')`).Scan(&ready); err != nil || !ready {
		t.Skip("the OMS bill migration has not been applied to this database")
	}
	clean := func() {
		for _, q := range []string{
			`DELETE FROM %s.documents WHERE doctype = 'ShippingPackage' AND data->>'location_code' LIKE 'TEST-556%%'`,
			`DELETE FROM %s.documents WHERE doctype = 'LogisticsBooking' AND data->>'order_id' IN (SELECT id FROM %[1]s.documents WHERE doctype = 'SalesOrder' AND data->>'customer_name' = 'Test 556')`,
			`DELETE FROM %s.documents WHERE doctype IN ('FulfillmentTask', 'SalesOrderLine', 'OMSBill') AND COALESCE(data->>'order_id', data->>'sales_order_id') IN (SELECT id FROM %[1]s.documents WHERE doctype = 'SalesOrder' AND data->>'customer_name' = 'Test 556')`,
			`DELETE FROM %s.documents WHERE doctype = 'Manifest' AND data->>'location_code' LIKE 'TEST-556%%'`,
			`DELETE FROM %s.documents WHERE doctype = 'CourierServiceArea' AND id LIKE 'TEST-556%%'`,
			`DELETE FROM %s.documents WHERE doctype = 'SalesOrder' AND data->>'customer_name' = 'Test 556'`,
			`DELETE FROM %s.documents WHERE id LIKE 'TEST-556%%'`,
			`DELETE FROM %s.inventory_reservation WHERE sku LIKE 'TEST-556%%'`,
			`DELETE FROM %s.inventory_availability WHERE sku LIKE 'TEST-556%%'`,
		} {
			_, _ = db.DB.Exec(fmt.Sprintf(q, schema))
		}
	}
	clean()
	t.Cleanup(clean)
	put := func(id, doctype, status string, data map[string]interface{}) {
		t.Helper()
		data["code"] = id
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec(`INSERT INTO `+schema+`.documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, $4, 'system')`, id, doctype, raw, status); err != nil {
			t.Fatalf("%s %s: %v", doctype, id, err)
		}
	}
	put(opLoc, "Location", "Active", map[string]interface{}{"name": "Test 556 store", "type": "Store", "state": "Karnataka"})
	put(opSKU, "Item", "Active", map[string]interface{}{"item_name": "Test 556 ring", "hsn_code": "7117", "gst_rate": 3.0, "tax_treatment": "Taxable", "sale_price": 100.0})
	if _, err := db.DB.Exec(`INSERT INTO `+schema+`.inventory_availability (sku, location_code, on_hand, available) VALUES ($1, $2, 100, 100)`, opSKU, opLoc); err != nil {
		t.Fatal(err)
	}
	return schema
}

func opOrder(t *testing.T, schema string, n int, payment string) string {
	t.Helper()
	id := fmt.Sprintf("TEST-556-SO-%02d", n)
	put := func(id, doctype, status string, data map[string]interface{}) {
		t.Helper()
		data["code"] = id
		raw, _ := json.Marshal(data)
		if _, err := db.DB.Exec(`INSERT INTO `+schema+`.documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, $4, 'system')`, id, doctype, raw, status); err != nil {
			t.Fatalf("%s %s: %v", doctype, id, err)
		}
	}
	put(id, "SalesOrder", "Reserved", map[string]interface{}{
		"customer_name": "Test 556", "customer_phone": "9876543210", "shipping_address": "12 Test Road, Indiranagar, Bengaluru 560001", "shipping_state": "Karnataka",
		"payment_status": payment, "order_status": "Reserved", "total_amount": 200.0, "acceptance_status": AcceptancePending,
	})
	if _, err := CreateReservation("default", opSKU, opLoc, 2, "Online", 0, ReservationAttribution{OrderID: id, LineID: id + "-L1"}); err != nil {
		t.Fatalf("reserve %s: %v", id, err)
	}
	put(id+"-L1", "SalesOrderLine", "Reserved", map[string]interface{}{"order_id": id, "sku": opSKU, "qty": 2, "unit_price": 100.0, "location_code": opLoc, "line_status": "Reserved"})
	return id
}

func TestProcessOrdersToLabelAndManifest(t *testing.T) {
	schema := opFixture(t)
	fake, base := newFakeDelhivery(t)
	orig := delhiveryBaseURL
	delhiveryBaseURL = base
	var hadKeys bool
	hadKeys, _ = HasChannelCredential("default", courierCredentialCode("delhivery"))
	if hadKeys {
		t.Skip("this database has real Delhivery keys saved")
	}
	if err := SaveCourierCredential("default", "delhivery", map[string]string{"api_token": "test-only", "pickup_name": "WH-556"}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		delhiveryBaseURL = orig
		resetBreaker("courier:delhivery")
		_, _ = db.DB.Exec(`DELETE FROM `+schema+`.channel_credentials WHERE channel_code = $1`, courierCredentialCode("delhivery"))
	})
	if _, err := db.DB.Exec(`INSERT INTO `+schema+`.documents (id, doctype, data, status, created_by) VALUES ('TEST-556-CSA', 'CourierServiceArea', $1, 'Active', 'system')`,
		`{"code": "TEST-556-CSA", "courier": "Delhivery", "pincode_prefix": "560", "priority": 1, "status": "Active"}`); err != nil {
		t.Fatal(err)
	}

	ids := []string{}
	for i := 1; i <= 20; i++ {
		pay := "Confirmed"
		if i%2 == 0 {
			pay = "COD"
		}
		ids = append(ids, opOrder(t, schema, i, pay))
	}
	// One of the twenty went on hold: it alone must stay.
	held := ids[7]
	if _, err := db.DB.Exec(`UPDATE `+schema+`.documents SET status = 'On Hold', data = data || '{"order_status": "On Hold", "hold_reason": "FRAUD_RISK"}'::jsonb WHERE id = $1`, held); err != nil {
		t.Fatal(err)
	}

	last := 0
	parcels, left := ProcessOrders(context.Background(), "default", "tester", StoreAccess{All: true}, ids, func(done int) { last = done })
	if len(left) != 1 || !strings.Contains(left[held], "on hold") {
		t.Fatalf("left = %v, want only %s on hold", left, held)
	}
	if len(parcels) != 19 || last != 20 {
		t.Fatalf("%d parcels, progress %d, want 19 and 20", len(parcels), last)
	}
	var bookings []string
	for _, p := range parcels {
		if p.BillNumber == "" || p.BookingID == "" || !strings.HasPrefix(p.AWB, "FAKE-AWB-") || p.Note != "" {
			t.Fatalf("parcel %+v: want a bill and Delhivery's own AWB", p)
		}
		bookings = append(bookings, p.BookingID)
	}
	if n := fake.creates.Load(); n != 19 {
		t.Errorf("Delhivery was asked %d times, want 19", n)
	}

	// Again: same bills, same bookings, nothing sent twice.
	again, _ := ProcessOrders(context.Background(), "default", "tester", StoreAccess{All: true}, ids, nil)
	if len(again) != 19 || fake.creates.Load() != 19 {
		t.Fatalf("second run: %d parcels, %d sends", len(again), fake.creates.Load())
	}
	for i := range again {
		if again[i].BillID != parcels[i].BillID || again[i].BookingID != parcels[i].BookingID {
			t.Fatalf("second run gave %+v, first %+v", again[i], parcels[i])
		}
	}

	// No label yet, so no manifest; then the labels, then one manifest of 19.
	made, waiting, err := MakeAllManifests("default", StoreAccess{Stores: map[string]bool{opLoc: true}})
	if err != nil || len(made) != 0 || waiting != 19 {
		t.Fatalf("before the labels: %+v, %d waiting, %v", made, waiting, err)
	}
	pdf, own, failed := GenerateShippingLabelsPDF("default", bookings)
	if len(own) != 0 || len(failed) != 0 || strings.Count(string(pdf), "/Type /Page ") != 19 {
		t.Fatalf("labels: %d pages, own %v, failed %v", strings.Count(string(pdf), "/Type /Page "), own, failed)
	}
	for _, want := range []string{"Test 556", "12 Test Road", "Ph: 9876543210", "PREPAID", "COD - collect Rs 200.00"} {
		if !strings.Contains(string(pdf), want) {
			t.Errorf("the labels do not say %q", want)
		}
	}
	if made, _, err = MakeAllManifests("default", StoreAccess{Stores: map[string]bool{"TEST-556-OTHER": true}}); err != nil || len(made) != 0 {
		t.Fatalf("another store's user made %+v (%v)", made, err)
	}
	made, waiting, err = MakeAllManifests("default", StoreAccess{Stores: map[string]bool{opLoc: true}})
	if err != nil || len(made) != 1 || made[0].Parcels != 19 || waiting != 0 {
		t.Fatalf("manifests = %+v, %d waiting, %v", made, waiting, err)
	}
}

// A user who works elsewhere cannot process an order, and it is not accepted.
func TestProcessKeepsToTheUsersStores(t *testing.T) {
	schema := opFixture(t)
	id := opOrder(t, schema, 1, "Confirmed")
	_, left := ProcessOrders(context.Background(), "default", "tester", StoreAccess{Home: "TEST-556-OTHER"}, []string{id}, nil)
	if left[id] == "" {
		t.Fatal("an order of another store was processed")
	}
	if _, order, err := fetchSalesOrder("default", id); err != nil || strField(order, "order_status") != "Reserved" {
		t.Fatalf("the refused order is now %s (%v)", strField(order, "order_status"), err)
	}
}

// Shiprocket gives an AWB only to a shipment it holds, so the order is made
// there first, once, and kept for a retry.
func TestShiprocketShipmentIsMadeBeforeItsAWB(t *testing.T) {
	var creates, assigns atomic.Int32
	var sent map[string]interface{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/orders/create/adhoc"):
			creates.Add(1)
			_ = json.NewDecoder(r.Body).Decode(&sent)
			_, _ = w.Write([]byte(`{"order_id": 1, "shipment_id": 778899, "status": "NEW"}`))
		case strings.HasSuffix(r.URL.Path, "/courier/assign/awb"):
			if assigns.Add(1) == 1 {
				_, _ = w.Write([]byte(`{"awb_assign_status": 0, "response": {"data": {}}}`))
				return
			}
			_, _ = w.Write([]byte(`{"awb_assign_status": 1, "response": {"data": {"awb_code": "SR-556"}}}`))
		default: // the lookup a retry makes first: it has none yet
			_, _ = w.Write([]byte(`{"data": {"id": 778899, "awb": ""}}`))
		}
	}))
	defer srv.Close()
	schema := opFixture(t)
	if had, _ := HasChannelCredential("default", courierCredentialCode("shiprocket")); had {
		t.Skip("this database has real Shiprocket keys saved")
	}
	orig := shiprocketBaseURL
	shiprocketBaseURL = srv.URL
	t.Cleanup(func() {
		shiprocketBaseURL = orig
		resetBreaker("courier:shiprocket")
		_, _ = db.DB.Exec(`DELETE FROM `+schema+`.channel_credentials WHERE channel_code = $1`, courierCredentialCode("shiprocket"))
	})
	if err := SaveCourierCredential("default", "shiprocket", map[string]string{"access_token": "test-only", "pickup_location": "Primary"}); err != nil {
		t.Fatal(err)
	}
	id := opOrder(t, schema, 1, "COD")
	if _, err := db.DB.Exec(`INSERT INTO `+schema+`.documents (id, doctype, data, status, created_by) VALUES ('TEST-556-BK', 'LogisticsBooking', $1, 'AWB Assigned', 'system')`,
		fmt.Sprintf(`{"code": "TEST-556-BK", "order_id": %q, "carrier": "Shiprocket", "destination_pincode": "560001", "awb_number": "LOCAL"}`, id)); err != nil {
		t.Fatal(err)
	}
	if err := SendBookingToCourier(context.Background(), "default", "TEST-556-BK"); err == nil {
		t.Fatal("Shiprocket gave no AWB and the send passed")
	}
	_, data, _, _ := fetchLogisticsBooking("default", "TEST-556-BK")
	if courierDataString(data, "remote_shipment_id") != "778899" || courierDataString(data, "courier_send_error") == "" {
		t.Fatalf("booking after the refusal: %v", data)
	}
	if err := SendBookingToCourier(context.Background(), "default", "TEST-556-BK"); err != nil {
		t.Fatalf("send again: %v", err)
	}
	_, data, _, _ = fetchLogisticsBooking("default", "TEST-556-BK")
	if courierDataString(data, "awb_number") != "SR-556" || courierDataString(data, "courier_send_error") != "" || creates.Load() != 1 {
		t.Fatalf("after send again: awb %s, error %q, %d shipments made", courierDataString(data, "awb_number"), courierDataString(data, "courier_send_error"), creates.Load())
	}
	if sent["payment_method"] != "COD" || sent["billing_pincode"] != "560001" || sent["order_id"] != "TEST-556-BK" {
		t.Errorf("sent %v", sent)
	}
}
