// Tests for keeping the answer to "Save anyway?" (647.6): only the person who
// was asked can answer, and an extension token cannot.

package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"wholeops_erp/db"
	"wholeops_erp/engines"
)

func TestUnusualAnswerIsTheAskedPersons(t *testing.T) {
	db.InitDB(testConnStr())
	schema, err := db.GetTenantSchema("default")
	if err != nil {
		t.Fatal(err)
	}
	const user = "u-647-6-answer"
	clean := func() { _, _ = db.DB.Exec("DELETE FROM "+schema+".unusual_warnings WHERE user_id = $1", user) }
	clean()
	defer clean()
	ask, err := engines.RecordUnusualWarnings("default", user, "GRN", "", []engines.UnusualValue{{Field: "qty"}})
	if err != nil {
		t.Fatal(err)
	}
	post := func(as, purpose, body string) int {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/unusual-values/answer", strings.NewReader(body))
		req.Header.Set("Resolved-Tenant-ID", "default")
		req.Header.Set("Resolved-Role", "Cashier")
		req.Header.Set("Resolved-User-ID", as)
		req.Header.Set("Resolved-Purpose", purpose)
		w := httptest.NewRecorder()
		handleDocUnusualAnswer(w, req)
		return w.Code
	}
	kept := func() string {
		var a string
		if err := db.DB.QueryRow("SELECT answer FROM "+schema+".unusual_warnings WHERE ask_id = $1", ask).Scan(&a); err != nil {
			t.Fatal(err)
		}
		return a
	}
	saved := `{"asked":"` + ask + `","saved":true}`
	if got := post(user, "extension", saved); got != http.StatusForbidden {
		t.Errorf("an extension token: %d", got)
	}
	if got := post(user, "", `{"saved":true}`); got != http.StatusUnprocessableEntity {
		t.Errorf("no ask: %d", got)
	}
	if got := post("someone-else", "", saved); got != http.StatusOK || kept() != "" {
		t.Errorf("another person's answer: %d, kept %q", got, kept())
	}
	if got := post(user, "", saved); got != http.StatusOK || kept() != "Saved" {
		t.Errorf("the asked person's answer: %d, kept %q", got, kept())
	}
}
