// Handlers for Process orders, Manifest all and the labels of many parcels in one PDF (556.2, 556.3).

package server

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"wholeops_erp/engines"
)

// handleOMSProcessOrders queues the ticked orders; the Progress list follows the job.
func handleOMSProcessOrders(w http.ResponseWriter, r *http.Request) {
	var req struct {
		OrderIDs []string `json:"order_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Invalid payload")
		return
	}
	jobID, count, err := engines.StartOrderProcess(r.Context(), r.Header.Get("Resolved-Tenant-ID"), r.Header.Get("Resolved-User-ID"), req.OrderIDs)
	if err != nil {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, err.Error())
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"job_id": jobID, "orders": count})
}

// handleOMSManifestAll makes every manifest that is ready at the user's stores.
func handleOMSManifestAll(w http.ResponseWriter, r *http.Request) {
	tenantID := r.Header.Get("Resolved-Tenant-ID")
	access, err := engines.UserStoreAccess(tenantID, r.Header.Get("Resolved-User-ID"))
	if err != nil {
		writeAPIErrorGeneric(w, r, http.StatusInternalServerError, "Failed to resolve the access scope for this session")
		return
	}
	made, unlabelled, err := engines.MakeAllManifests(tenantID, access)
	if err != nil {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, err.Error())
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"manifests": made, "unlabelled": unlabelled})
}

// handleOMSLabelsPDF is the labels of the named bookings, a page each. A
// booking left out (its courier prints its own label, or it has none yet) is
// named in X-Labels-Left so the screen can say so.
func handleOMSLabelsPDF(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BookingIDs []string `json:"booking_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.BookingIDs) == 0 || len(req.BookingIDs) > 500 {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Field 'booking_ids' must hold 1 to 500 bookings")
		return
	}
	if !requireRecordsInScope(w, r, "LogisticsBooking", req.BookingIDs, "print labels") {
		return
	}
	pdf, own, failed := engines.GenerateShippingLabelsPDF(r.Header.Get("Resolved-Tenant-ID"), req.BookingIDs)
	left := append([]string{}, own...)
	why := ""
	for id, msg := range failed {
		left = append(left, id)
		why = msg
	}
	if len(pdf) == 0 {
		if why == "" {
			why = "These parcels carry the marketplace's own label - print it on Make manifest."
		}
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, why)
		return
	}
	w.Header().Set("X-Labels-Left", strings.Join(left, ","))
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", attachmentDisposition("shipping-labels.pdf"))
	w.Header().Set("Content-Length", strconv.Itoa(len(pdf)))
	_, _ = w.Write(pdf)
}
