package server

import (
	"net/http"
	"strings"
	"testing"

	"wholeops_erp/db"
)

// Item 647.3: the approval drawer's rows follow the order's own read rule.
func TestApprovalImpactFollowsTheOrderReadRule(t *testing.T) {
	db.InitDB(testConnStr())
	const po = "T6473-SRV-PO"
	db.DB.Exec(`DELETE FROM tenant_default.documents WHERE id = $1`, po)
	defer db.DB.Exec(`DELETE FROM tenant_default.documents WHERE id = $1`, po)
	if _, err := db.DB.Exec(`INSERT INTO tenant_default.documents (id, doctype, data, status, created_by)
		VALUES ($1, 'PurchaseOrder', $2, 'Pending Approval', 'admin')`, po,
		`{"status":"Pending Approval","vendor":"T6473-V","total_amount":750,"items":"[{\"sku\":\"T6473-SKU\",\"qty\":5,\"rate\":150}]"}`); err != nil {
		t.Fatalf("seed order: %v", err)
	}
	admin, cleanupA := seedStage47User(t, "Super Admin", "HO")
	defer cleanupA()
	noRead, cleanupB := seedStage47User(t, "Employee Self-Service", "HO")
	defer cleanupB()

	handler := apiMiddleware(handleApprovalImpact)
	path := "/api/v1/approval/impact?doctype=PurchaseOrder&document_id="
	rec := doRequest(t, handler, http.MethodGet, path+po, stage47Token(admin, "Super Admin", "HO"), nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Bank and cash") || !strings.Contains(rec.Body.String(), "No deliveries yet") {
		t.Fatalf("admin: status %d (%s)", rec.Code, rec.Body.String())
	}
	if rec := doRequest(t, handler, http.MethodGet, path+po, stage47Token(noRead, "Employee Self-Service", "HO"), nil); rec.Code != http.StatusForbidden {
		t.Errorf("a role that cannot read orders: status %d", rec.Code)
	}
	if rec := doRequest(t, handler, http.MethodGet, path+"T6473-NOPE", stage47Token(admin, "Super Admin", "HO"), nil); rec.Code != http.StatusForbidden {
		t.Errorf("a missing order: status %d", rec.Code)
	}
}
