package server

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"wholeops_erp/db"
	"wholeops_erp/engines"
)

// Ask 625: POS > Bulk Billing. The template reads back; rows and their
// problems read as typed; one upload makes one till bill per Bill No, each at
// its own second, with stock taken once; the same file again bills nothing;
// a stopped run is finished from where it stopped; and a closed till, another
// user's check and a role that may not bill are refused.

var pbTestHead = []string{"Bill No *", "Barcode *", "Qty", "Customer Phone", "Customer Name", "Payment", "Payment Ref", "Discount", "Remarks"}

func pbTestBook(t *testing.T, templateNo, store string, rows ...[]string) []byte {
	t.Helper()
	sheet := func(name string, rows [][]string) engines.XLSXSheet {
		s := engines.XLSXSheet{Name: name}
		for _, r := range rows {
			var cells []engines.XLSXCell
			for _, c := range r {
				cells = append(cells, swT(c))
			}
			s.Rows = append(s.Rows, cells)
		}
		return s
	}
	file, err := engines.WriteXLSXBook([]engines.XLSXSheet{
		sheet("Start Here", [][]string{{"Bulk Billing"}, {"Template No", "Store"}, {templateNo, store}}),
		sheet("Bills", append([][]string{pbTestHead, {"# yours: 1, 2, 3 ..."}}, rows...)),
	})
	if err != nil {
		t.Fatal(err)
	}
	return file
}

func TestBulkBillsReadsRowsAsTyped(t *testing.T) {
	store, bills, err := pbRead(pbTestBook(t, "BB1", "S1",
		[]string{"1", "890123", "2", "9876543210", "Anita", "UPI", "UTR1", "10%", "Festival"},
		[]string{"1", "890124", ""},
		[]string{"2", "890125", "1.5"},
		[]string{"3", "", "1"},
		[]string{"", "890126", "1"},
		[]string{"4", "890127", "1", "", "", "Cash", "", "abc"},
		[]string{"4", "890128", "1", "", "", "Card"},
		[]string{"", "", ""},
	))
	if err != nil {
		t.Fatal(err)
	}
	if store != "S1" || len(bills) != 5 {
		t.Fatalf("read store %q and %d bills, want S1 and 5", store, len(bills))
	}
	b := bills[0]
	if len(b.probs) != 0 || len(b.lines) != 2 || b.lines[1].qty != 1 || b.discPct != 10 || b.phone != "9876543210" || b.payment != "UPI" || b.out.Qty != 3 {
		t.Fatalf("bill 1 read wrong: %+v", b)
	}
	for i, want := range map[int]string{1: "not a whole number", 2: "no Barcode", 3: "no Bill No", 4: "Payment differs"} {
		if got := strings.Join(bills[i].probs, "; "); !strings.Contains(got, want) {
			t.Errorf("bill %d should say %q, said %q", i+1, want, got)
		}
	}
	if got := strings.Join(bills[4].probs, "; "); !strings.Contains(got, `Discount "abc"`) {
		t.Errorf("bill 4 should refuse its discount, said %q", got)
	}
	// The same bill of the same template is always the same cart; another
	// template's bill 1 is another sale.
	if pbCart("S1", "BB1", "1") != b.out.Cart || pbCart("S1", "BB2", "1") == b.out.Cart {
		t.Error("the cart number must follow the template and the Bill No")
	}

	rows := make([][]string, pbMaxBills+1)
	for i := range rows {
		rows[i] = []string{fmt.Sprint(i + 1), "890123"}
	}
	if _, bills, err := pbRead(pbTestBook(t, "BB1", "S1", rows[:pbMaxBills]...)); err != nil || len(bills) != pbMaxBills {
		t.Fatalf("%d bills should read, got %d (%v)", pbMaxBills, len(bills), err)
	}
	if _, _, err := pbRead(pbTestBook(t, "BB1", "S1", rows...)); err == nil {
		t.Errorf("%d bills in one file should be refused", len(rows))
	}
	if _, _, err := pbRead(pbTestBook(t, "", "S1", rows[0])); err == nil {
		t.Error("a file with no Template No should be refused")
	}
}

// pbCall drives one request through the middleware, as the screen does.
func pbCall(t *testing.T, h http.HandlerFunc, method, path, token, id string, body interface{}, file []byte) (int, map[string]interface{}, []byte) {
	t.Helper()
	var buf bytes.Buffer
	ctype := "application/json"
	if file != nil {
		mw := multipart.NewWriter(&buf)
		part, _ := mw.CreateFormFile("file", "bills.xlsx")
		_, _ = part.Write(file)
		_ = mw.Close()
		ctype = mw.FormDataContentType()
	} else if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", ctype)
	if id != "" {
		req.SetPathValue("id", id)
	}
	rec := httptest.NewRecorder()
	apiMiddleware(h)(rec, req)
	out := map[string]interface{}{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out, rec.Body.Bytes()
}

// pbCheckFile uploads a file and waits for its check.
func pbCheckFile(t *testing.T, token string, file []byte) (string, map[string]interface{}) {
	t.Helper()
	code, out, _ := pbCall(t, handlePOSBulkBillsCheck, http.MethodPost, "/api/v1/pos/bulk-bills/check", token, "", nil, file)
	if code != http.StatusOK {
		t.Fatalf("check refused: %d %v", code, out)
	}
	return pbWaitCheck(t, token, swText(out["check_id"]))
}

func pbWaitCheck(t *testing.T, token, id string) (string, map[string]interface{}) {
	t.Helper()
	for end := time.Now().Add(30 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		code, out, _ := pbCall(t, handlePOSBulkBillsCheckStatus, http.MethodGet, "/api/v1/pos/bulk-bills/check/"+id, token, id, nil, nil)
		if code != http.StatusOK || swText(out["error"]) != "" {
			t.Fatalf("check failed: %d %v", code, out)
		}
		if out["finished"] == true {
			return id, out
		}
	}
	t.Fatal("the check did not finish")
	return "", nil
}

func pbWaitRun(t *testing.T, token, id string, until func(run map[string]interface{}) bool) map[string]interface{} {
	t.Helper()
	for end := time.Now().Add(30 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		code, run, _ := pbCall(t, handlePOSBulkBillsRun, http.MethodGet, "/api/v1/pos/bulk-bills/"+id, token, id, nil, nil)
		if code != http.StatusOK {
			t.Fatalf("run not readable: %d %v", code, run)
		}
		if until(run) {
			return run
		}
	}
	t.Fatal("the run did not get there")
	return nil
}

func pbTotal(out map[string]interface{}, key string) int {
	t, _ := out["totals"].(map[string]interface{})
	n, _ := t[key].(float64)
	return int(n)
}

func pbBillOf(out map[string]interface{}, no string) map[string]interface{} {
	bills, _ := out["bills"].([]interface{})
	for _, b := range bills {
		if m, _ := b.(map[string]interface{}); m != nil && swText(m["no"]) == no {
			return m
		}
	}
	return map[string]interface{}{}
}

// pbCleanup removes what a file's bills left behind.
func pbCleanup(t *testing.T, f *posPricingFixture, templateNo, phone string, nos ...string) {
	t.Cleanup(func() {
		for _, no := range nos {
			db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.documents WHERE id = $1 AND doctype = 'POSCart'`, f.schema), pbCart(f.location, templateNo, no))
		}
		db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.documents WHERE doctype = 'ImportJob' AND data->>'doctype_name' = $1 AND data->>'store' = $2`, f.schema), engines.PosBulkBillsDoctype, f.location)
		db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.documents WHERE doctype = 'Customer' AND (data->>'walk_in_store' = $1 OR data->>'phone' = $2)`, f.schema), f.location, phone)
	})
}

// pbOpenTill opens a till at the fixture store for a user, and returns their token.
func pbOpenTill(t *testing.T, f *posPricingFixture, userID, token string) string {
	t.Helper()
	id := "PBSESS-" + userID
	data, _ := json.Marshal(map[string]interface{}{"location": f.location, "cashier": userID, "status": "Open"})
	if _, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1, 'POSSession', $2, 'Open', $3)`, f.schema), id, data, userID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.DB.Exec(fmt.Sprintf(`DELETE FROM %s.documents WHERE id = $1 AND doctype = 'POSSession'`, f.schema), id)
	})
	return token
}

func pbStockLeft(t *testing.T, f *posPricingFixture) int {
	t.Helper()
	var n int
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT available FROM %s.inventory_availability WHERE sku = $1 AND location_code = $2`, f.schema), f.sku, f.location).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestBulkBillsBillsEachOnceAtItsOwnSecond(t *testing.T) {
	f := newPOSPricingFixture(t, 100)
	tpl, phone := "BBT"+f.suffix, "98"+fmt.Sprintf("%08d", time.Now().UnixNano()%1e8)
	pbCleanup(t, f, tpl, phone, "1", "2", "3", "4", "5")
	token := pbOpenTill(t, f, f.adminID, f.adminToken)

	// The downloaded template reads back with this store and no bills.
	code, _, raw := pbCall(t, handlePOSBulkBillsTemplate, http.MethodGet, "/api/v1/pos/bulk-bills/template?store="+f.location, token, "", nil, nil)
	if code != http.StatusOK {
		t.Fatalf("template refused: %d %s", code, raw)
	}
	if _, _, err := pbRead(raw); err == nil || !strings.Contains(err.Error(), "no rows") {
		t.Fatalf("the blank template should read as the template with no rows, got %v", err)
	}

	file := pbTestBook(t, tpl, f.location,
		[]string{"1", f.sku, "2"},
		[]string{"2", f.sku, "1", phone, "Bulk Buyer"},
		[]string{"3", f.sku, "1", phone},
		[]string{"4", "NO-SUCH-" + f.suffix, "1"},
		[]string{"5", f.sku, "497"}, // 500 on hand, 4 taken by the bills above
	)
	checkID, out := pbCheckFile(t, token, file)
	if pbTotal(out, "ready") != 3 || pbTotal(out, "problems") != 2 || pbTotal(out, "new_customers") != 1 {
		t.Fatalf("check: %v", out)
	}
	if m := swText(pbBillOf(out, "5")["message"]); !strings.Contains(m, "496 left") {
		t.Errorf("bill 5 should be short of stock, said %q", m)
	}
	if pbStockLeft(t, f) != 500 {
		t.Fatal("the check must change nothing")
	}

	// A role that may not add customers is told so by the check, not at billing.
	if may, err := checkPermission("default", "Cashier", "Customer", "create"); err == nil && !may {
		_, theirs := pbCheckFile(t, f.cashierToken, file)
		if m := swText(pbBillOf(theirs, "2")["message"]); !strings.Contains(m, "may not add one") {
			t.Errorf("bill 2 should say the role may not add a customer, said %q", m)
		}
	}

	// Someone else cannot bill this user's check.
	start := map[string]interface{}{"check_id": checkID, "gap_seconds": 1}
	if code, _, _ := pbCall(t, handlePOSBulkBillsStart, http.MethodPost, "/api/v1/pos/bulk-bills", f.cashierToken, "", start, nil); code != http.StatusConflict {
		t.Errorf("another user's check should be refused, got %d", code)
	}
	code, out, _ = pbCall(t, handlePOSBulkBillsStart, http.MethodPost, "/api/v1/pos/bulk-bills", token, "", start, nil)
	if code != http.StatusOK {
		t.Fatalf("billing did not start: %d %v", code, out)
	}
	runID := swText(out["run_id"])
	if code, _, _ := pbCall(t, handlePOSBulkBillsStart, http.MethodPost, "/api/v1/pos/bulk-bills", token, "", start, nil); code != http.StatusConflict {
		t.Errorf("a second press should start nothing, got %d", code)
	}
	run := pbWaitRun(t, token, runID, func(r map[string]interface{}) bool { return r["status"] != "Running" })
	if run["status"] != "Completed with errors" || pbTotal(run, "billed") != 3 || pbTotal(run, "problems") != 2 {
		t.Fatalf("run: %v", run)
	}
	if left := pbStockLeft(t, f); left != 496 {
		t.Errorf("stock left %d, want 496", left)
	}
	seconds, numbers := map[string]bool{}, map[string]bool{}
	var before time.Time // the bill before this one
	for _, no := range []string{"1", "2", "3"} {
		b := pbBillOf(run, no)
		seconds[swText(b["billed_at"])], numbers[swText(b["bill_number"])] = true, true
		var status string
		var at time.Time
		if err := db.DB.QueryRow(fmt.Sprintf(`SELECT status, created_at FROM %s.documents WHERE id = $1 AND doctype = 'POSCart'`, f.schema), pbCart(f.location, tpl, no)).Scan(&status, &at); err != nil || status != "Paid" {
			t.Errorf("bill %s is %q (%v), want Paid", no, status, err)
		}
		// Bill 1 also adds its customer; the next bill still comes a second after it.
		if gap := at.Sub(before); !before.IsZero() && gap < time.Second {
			t.Errorf("bill %s came %v after the one before it, want at least 1s", no, gap)
		}
		before = at
	}
	if len(seconds) != 3 || len(numbers) != 3 {
		t.Errorf("three bills need three times and three numbers, got %v and %v", seconds, numbers)
	}
	var customers int
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT COUNT(*) FROM %s.documents WHERE doctype = 'Customer' AND data->>'phone' = $1`, f.schema), phone).Scan(&customers); err != nil || customers != 1 {
		t.Errorf("the new customer of two bills was made %d times (%v)", customers, err)
	}

	// The same file again finds its bills and has nothing to bill.
	checkID, out = pbCheckFile(t, token, file)
	if pbTotal(out, "already") != 3 || pbTotal(out, "ready") != 0 {
		t.Fatalf("second upload: %v", out)
	}
	if code, _, _ := pbCall(t, handlePOSBulkBillsStart, http.MethodPost, "/api/v1/pos/bulk-bills", token, "", map[string]interface{}{"check_id": checkID}, nil); code != http.StatusConflict {
		t.Errorf("nothing to bill should be refused, got %d", code)
	}
	if left := pbStockLeft(t, f); left != 496 {
		t.Errorf("the second upload moved stock to %d", left)
	}
}

func TestBulkBillsStopAndContinue(t *testing.T) {
	f := newPOSPricingFixture(t, 100)
	tpl := "BBS" + f.suffix
	pbCleanup(t, f, tpl, "-", "1", "2", "3")
	file := pbTestBook(t, tpl, f.location, []string{"1", f.sku}, []string{"2", f.sku}, []string{"3", f.sku})

	// The supervisor's own till is not open, so nothing is billed for them.
	checkID, _ := pbCheckFile(t, f.superviserTok, file)
	if !engines.POSSessionAutoOpen("default") {
		code, out, _ := pbCall(t, handlePOSBulkBillsStart, http.MethodPost, "/api/v1/pos/bulk-bills", f.superviserTok, "", map[string]interface{}{"check_id": checkID}, nil)
		if code < 400 || swText(out["code"]) != "POSOFF-0238" {
			t.Errorf("a closed till should be refused with POSOFF-0238, got %d %v", code, out)
		}
	}

	checkID, _ = pbCheckFile(t, f.cashierToken, file)
	code, out, _ := pbCall(t, handlePOSBulkBillsStart, http.MethodPost, "/api/v1/pos/bulk-bills", f.cashierToken, "", map[string]interface{}{"check_id": checkID, "gap_seconds": 60}, nil)
	if code != http.StatusOK {
		t.Fatalf("billing did not start: %d %v", code, out)
	}
	runID := swText(out["run_id"])
	pbWaitRun(t, f.cashierToken, runID, func(r map[string]interface{}) bool { return pbTotal(r, "billed") == 1 })
	if code, out, _ := pbCall(t, handlePOSBulkBillsStop, http.MethodPost, "/api/v1/pos/bulk-bills/"+runID+"/stop", f.cashierToken, runID, map[string]string{}, nil); code != http.StatusOK {
		t.Fatalf("stop refused: %d %v", code, out)
	}
	run := pbWaitRun(t, f.cashierToken, runID, func(r map[string]interface{}) bool { return r["status"] != "Running" })
	if run["status"] != "Stopped" || pbTotal(run, "billed") != 1 || pbTotal(run, "ready") != 2 {
		t.Fatalf("stopped run: %v", run)
	}

	// Continue checks the stored file again and bills only the rest.
	code, out, _ = pbCall(t, handlePOSBulkBillsCheckRun, http.MethodPost, "/api/v1/pos/bulk-bills/"+runID+"/check", f.cashierToken, runID, map[string]string{}, nil)
	if code != http.StatusOK {
		t.Fatalf("continue refused: %d %v", code, out)
	}
	checkID, out = pbWaitCheck(t, f.cashierToken, swText(out["check_id"]))
	if pbTotal(out, "already") != 1 || pbTotal(out, "ready") != 2 {
		t.Fatalf("continue check: %v", out)
	}
	code, out, _ = pbCall(t, handlePOSBulkBillsStart, http.MethodPost, "/api/v1/pos/bulk-bills", f.cashierToken, "", map[string]interface{}{"check_id": checkID, "gap_seconds": 1}, nil)
	if code != http.StatusOK {
		t.Fatalf("continue did not start: %d %v", code, out)
	}
	run = pbWaitRun(t, f.cashierToken, swText(out["run_id"]), func(r map[string]interface{}) bool { return r["status"] != "Running" })
	if run["status"] != "Completed" || pbTotal(run, "billed") != 2 || pbStockLeft(t, f) != 497 {
		t.Fatalf("continued run (stock %d): %v", pbStockLeft(t, f), run)
	}
}

// Every template built by swTableSheet keeps a code as it is typed: Excel
// drops the leading zero every ERP barcode has unless its column is text.
func TestTemplatesKeepCodesAsTyped(t *testing.T) {
	book, err := engines.WriteXLSX(swTableSheet([]swCol{{Head: "Bill No *"}, {Head: "Barcode *"}, {Head: "Qty"}, {Head: "Customer Phone"}, {Head: "Payment Ref"}}, nil))
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(book), int64(len(book)))
	if err != nil {
		t.Fatal(err)
	}
	f, err := z.Open("xl/worksheets/sheet1.xml")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	sheet := string(raw)
	for col, text := range map[int]bool{1: true, 2: true, 3: false, 4: true, 5: true} {
		_, rest, _ := strings.Cut(sheet, fmt.Sprintf(`<col min="%d"`, col))
		tag, _, _ := strings.Cut(rest, "/>")
		if got := strings.Contains(tag, `style="13"`); got != text {
			t.Errorf("column %d is text: %v, want %v (%s)", col, got, text, tag)
		}
	}
}
