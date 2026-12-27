package server

import (
	"encoding/json"
	"net/http"
	"testing"

	"wholeops_erp/db"
	"wholeops_erp/engines"
)

// TestADeliveryUpdateSaysWhatIsWrong (675.4): a delivery status for a booking
// that is not there, an unknown status and a step out of order used to answer
// 503 "the courier link may be down". Each is the caller's to correct, so each
// is refused with its reason, and a real step still goes through.
func TestADeliveryUpdateSaysWhatIsWrong(t *testing.T) {
	db.InitDB(testConnStr())
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/marketplace/logistics/tracking", apiMiddleware(handleShipmentTracking))
	admin := seedGeneratedCaseUsers(t)[engines.RoleAdmin]
	booking := "S6754-LB-" + contractUniqueID()
	stage4934SeedDoc(t, booking, "LogisticsBooking", "HO", map[string]interface{}{"location_code": "HO", "carrier": "S6754"})
	if _, err := db.DB.Exec(`UPDATE tenant_default.documents SET status = 'Booked' WHERE id = $1`, booking); err != nil {
		t.Fatal(err)
	}
	ip := mfaTestIP()
	send := func(id, status string) (int, string, string) {
		rec := doRequestFromIP(t, mux.ServeHTTP, http.MethodPost, "/api/v1/marketplace/logistics/tracking", admin,
			map[string]interface{}{"booking_id": id, "status": status}, ip)
		out := map[string]interface{}{}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		code, _ := out["code"].(string)
		return rec.Code, code, rec.Body.String()
	}
	if status, code, body := send("S6754-NOT-THERE", "Delivered"); status != http.StatusNotFound || code != "GLOBAL-0004" {
		t.Errorf("a booking that is not there: %d %s, want 404 GLOBAL-0004", status, body)
	}
	if status, code, body := send(booking, "Lost"); status != http.StatusUnprocessableEntity || code != "GLOBAL-0002" {
		t.Errorf("an unknown status: %d %s, want 422 GLOBAL-0002", status, body)
	}
	if status, code, body := send(booking, "Delivered"); status != http.StatusUnprocessableEntity || code != "GLOBAL-0002" {
		t.Errorf("a booking delivered before it left: %d %s, want 422 GLOBAL-0002", status, body)
	}
	if _, err := db.DB.Exec(`UPDATE tenant_default.documents SET status = 'Handed Over' WHERE id = $1`, booking); err != nil {
		t.Fatal(err)
	}
	if status, _, body := send(booking, "In-Transit"); status != http.StatusOK {
		t.Errorf("a parcel handed over and now in transit: %d %s, want 200", status, body)
	}
}
