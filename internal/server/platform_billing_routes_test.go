package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"wholeops_erp/db"
	"wholeops_erp/engines"
)

// Ask 626, "a billing panel only for me": every Client bills route refuses
// anyone who is not a platform operator, a Super Admin of the same client and
// another client's top user included.
func TestPlatformBillingIsForTheOperatorOnly(t *testing.T) {
	db.InitDB(testConnStr())
	t.Setenv("ERP_PLATFORM_OPERATORS", "default:ops")
	routes := map[string]http.HandlerFunc{
		"GET profile":            handlePlatformBillingProfile,
		"POST profile":           handleSavePlatformBillingProfile,
		"GET clients":            handlePlatformBillClients,
		"GET clients/default":    handlePlatformBillClient,
		"GET bills":              handlePlatformBills,
		"GET bills/1":            handlePlatformBill,
		"POST bills":             handleCreatePlatformBill,
		"POST bills/1/payments":  handleAddPlatformBillPayment,
		"POST bills/1/cancel":    handleCancelPlatformBill,
		"POST payments/1/cancel": handleCancelPlatformBillPayment,
	}
	call := func(route, tenant, user, role, body string) *httptest.ResponseRecorder {
		method, path, _ := strings.Cut(route, " ")
		r := httptest.NewRequest(method, "/api/v1/platform/billing/"+path, strings.NewReader(body))
		r.SetPathValue("tenant", "default")
		r.SetPathValue("id", "0")
		r.Header.Set("Resolved-Tenant-ID", tenant)
		r.Header.Set("Resolved-Username", user)
		r.Header.Set("Resolved-Role", role)
		rec := httptest.NewRecorder()
		routes[route](rec, r)
		return rec
	}
	for route := range routes {
		for who, c := range map[string][3]string{
			"another Super Admin": {"default", "someone", engines.RoleSuperAdmin},
			"a client's admin":    {"minn", "ops", engines.RoleSuperAdmin},
			"the wrong role":      {"default", "ops", "Admin"},
		} {
			if rec := call(route, c[0], c[1], c[2], `{}`); rec.Code != http.StatusForbidden {
				t.Errorf("%s by %s: status %d, want 403", route, who, rec.Code)
			}
		}
	}
	for _, route := range []string{"GET profile", "GET clients", "GET bills"} {
		if rec := call(route, "default", "ops", engines.RoleSuperAdmin, ""); rec.Code != http.StatusOK {
			t.Errorf("%s by the operator: status %d body %s", route, rec.Code, rec.Body.String())
		}
	}
	if rec := call("GET bills/1", "default", "ops", engines.RoleSuperAdmin, ""); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "SAAS-1770") {
		t.Errorf("a bill that does not exist: status %d body %s", rec.Code, rec.Body.String())
	}
	if rec := call("POST bills", "default", "ops", engines.RoleSuperAdmin, `{"lines":`); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("a cut-off body: status %d", rec.Code)
	}
}
