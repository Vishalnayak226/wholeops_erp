// server: the referral code routes (ask 683) - list or search customers and
// their codes, give one to a customer or a bill, give them in bulk, and send
// them by SMS or WhatsApp. The rules are in engines/crm_referral_codes.go.

package server

import (
	"net/http"
	"strconv"

	"wholeops_erp/engines"
)

func handleCRMReferralCodes(w http.ResponseWriter, r *http.Request) {
	tenantID, role, q := r.Header.Get("Resolved-Tenant-ID"), r.Header.Get("Resolved-Role"), r.URL.Query()
	if !crmMethod(w, r, http.MethodGet, http.MethodPost) || !crmAllow(w, r, "Customer", "read") {
		return
	}
	if r.Method == http.MethodGet {
		page, _ := strconv.Atoi(q.Get("page"))
		size, _ := strconv.Atoi(q.Get("page_size"))
		list, err := engines.ListReferralCodes(tenantID, role, q.Get("q"), page, size)
		if err != nil {
			crmFail(w, r, err)
			return
		}
		crmOK(w, list)
		return
	}
	var req struct {
		CustomerID string `json:"customer_id"`
		Bill       string `json:"bill"`
		Bulk       bool   `json:"bulk"`       // every customer of the segment who has none
		SegmentID  string `json:"segment_id"` // blank = everyone
	}
	if !crmDecode(w, r, &req) {
		return
	}
	if req.Bulk {
		if !crmAllow(w, r, "Customer", "update") {
			return
		}
		made, err := engines.MakeReferralCodes(tenantID, req.SegmentID)
		if err != nil {
			crmFail(w, r, err)
			return
		}
		crmOK(w, map[string]int{"made": made})
		return
	}
	row, err := engines.GiveReferralCode(tenantID, role, req.CustomerID, req.Bill)
	if err != nil {
		crmFail(w, r, err)
		return
	}
	crmOK(w, row)
}

func handleCRMReferralCodesSend(w http.ResponseWriter, r *http.Request) {
	tenantID, role := r.Header.Get("Resolved-Tenant-ID"), r.Header.Get("Resolved-Role")
	if !crmMethod(w, r, http.MethodGet, http.MethodPost) || !crmAllow(w, r, "Customer", "read") {
		return
	}
	if r.Method == http.MethodGet {
		o, err := engines.ReferralSendChoices(tenantID, role, r.URL.Query().Get("segment_id"))
		if err != nil {
			crmFail(w, r, err)
			return
		}
		crmOK(w, o)
		return
	}
	if !crmAllow(w, r, "Campaign", "update") {
		return
	}
	var req struct {
		SegmentID string                     `json:"segment_id"`
		Sends     []engines.ReferralSendPick `json:"sends"`
	}
	if !crmDecode(w, r, &req) {
		return
	}
	sent, err := engines.SendReferralCodes(tenantID, req.SegmentID, req.Sends, crmActor(r), role)
	if err != nil {
		crmFail(w, r, err)
		return
	}
	crmOK(w, map[string]interface{}{"campaigns": sent})
}
