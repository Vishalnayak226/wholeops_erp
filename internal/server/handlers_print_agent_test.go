package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"wholeops_erp/db"
)

// Item 678.2: a page that holds a bill's PDF asks how to print it without
// sending the file here and back. The answer is the same item with no data in
// it; a page opened before the change still sends the file and gets it back.
func TestADocumentTheBrowserHoldsIsNotSentBack(t *testing.T) {
	db.InitDB(testConnStr())
	const pdf = "JVBERi0xLjQK"
	cleanup := func() {
		_, _ = db.DB.Exec(`DELETE FROM tenant_default.documents WHERE doctype = 'Printer' AND data->>'os_printer_name' = 'TEST-678-A'`)
	}
	cleanup()
	defer cleanup()
	if _, err := db.DB.Exec(`INSERT INTO tenant_default.documents (id, doctype, data, status, created_by)
		VALUES ('TEST678-PRN', 'Printer', '{"code":"TEST678-PRN","name":"TEST-678-A","location":"TEST678","status":"Active","os_printer_name":"TEST-678-A",
			"print_role":"Bill","printer_language":"PDF","label_width_mm":80,"label_height_mm":200}', 'Active', 'admin')`); err != nil {
		t.Fatal(err)
	}

	type item struct {
		Type, Format, Flavor, Data string
		Options                    map[string]string
	}
	ask := func(extra string) (int, []item, string) {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, "/api/v1/print/agent/payload",
			strings.NewReader(`{"job_type":"Document","document_ref":"BILL-678","printer_code":"TEST678-PRN","copies":1,"doc_format":"pdf"`+extra+`}`))
		r.Header.Set("Resolved-Tenant-ID", "default")
		r.Header.Set("Resolved-User-ID", "admin")
		r.Header.Set("Resolved-Role", "Cashier")
		w := httptest.NewRecorder()
		handleAgentPrintPayload(w, r)
		var out struct{ Items []item }
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out.Items, w.Body.String()
	}

	code, sent, body := ask(`,"data_base64":"` + pdf + `"`)
	if code != http.StatusOK || len(sent) != 1 || sent[0].Data != pdf {
		t.Fatalf("a page that sends the file must get it back: %d %s", code, body)
	}
	code, held, body := ask(`,"data_held":true`)
	if code != http.StatusOK || len(held) != 1 || held[0].Data != "" {
		t.Fatalf("a page that holds the file must get an empty item: %d %s", code, body)
	}
	sent[0].Data = ""
	a, _ := json.Marshal(sent[0])
	b, _ := json.Marshal(held[0])
	if string(a) != string(b) {
		t.Errorf("the two answers must print alike:\nsent %s\nheld %s", a, b)
	}
	if held[0].Options["pageWidth"] == "" {
		t.Errorf("the printer's page size is missing: %s", b)
	}
	if code, _, body := ask(""); code != http.StatusUnprocessableEntity || !strings.Contains(body, "data_base64") {
		t.Errorf("no file and no claim to hold one must be refused: %d %s", code, body)
	}
}
