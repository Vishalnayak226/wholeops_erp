package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// 620.3: the digital copy opens without a login, is never cached, takes GET
// only, and a bad link says nothing but that it is not valid.
func TestBillCopyIsPublicAndRefusesABadLink(t *testing.T) {
	call := func(method string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/api/v1/pos/bill-copy/public?t=a.b.c", nil)
		req.RemoteAddr = "203.0.113.62:4000"
		rec := httptest.NewRecorder()
		apiMiddleware(handleBillCopyPublic)(rec, req)
		return rec
	}
	rec := call(http.MethodGet)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "This link is not valid or has expired.") {
		t.Errorf("bad link: %d %s", rec.Code, rec.Body)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control %q", rec.Header().Get("Cache-Control"))
	}
	if rec := call(http.MethodPost); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST: %d", rec.Code)
	}
}
