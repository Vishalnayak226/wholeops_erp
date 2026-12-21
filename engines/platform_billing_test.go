package engines

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"wholeops_erp/db"
)

// platformBillingTestGSTIN makes a real-shaped GSTIN with a right check digit.
func platformBillingTestGSTIN(t *testing.T, first14 string) string {
	t.Helper()
	for _, c := range gstinChars {
		if g := first14 + string(c); ValidGSTINChecksum(g) {
			return g
		}
	}
	t.Fatalf("no check digit for %s", first14)
	return ""
}

// platformBillingFixture gives the test its own number series and client name,
// and puts the operator's saved details back afterwards.
func platformBillingFixture(t *testing.T) (PlatformBillingProfile, string) {
	t.Helper()
	db.InitDB(testConnStr())
	var before []byte
	_ = db.DB.QueryRow(`SELECT data FROM public.platform_billing_profile WHERE id = 1`).Scan(&before)
	tag := strings.ToUpper(fmt.Sprintf("%03x", time.Now().UnixNano()%0xfff))
	client := "Billing Test " + tag + fmt.Sprint(time.Now().UnixNano())
	p := PlatformBillingProfile{Name: "Owner Software", Address: "12 MG Road\nBengaluru", State: "Karnataka", BillPrefix: "B" + tag, ReceiptPrefix: "R" + tag}
	t.Cleanup(func() {
		_, _ = db.DB.Exec(`DELETE FROM public.platform_bill_payments WHERE bill_id IN (SELECT id FROM public.platform_bills WHERE client_name = $1)`, client)
		_, _ = db.DB.Exec(`DELETE FROM public.platform_bills WHERE client_name = $1`, client)
		_, _ = db.DB.Exec(`DELETE FROM public.platform_bill_counters WHERE series IN ($1, $2)`, p.BillPrefix, p.ReceiptPrefix)
		if before == nil {
			_, _ = db.DB.Exec(`DELETE FROM public.platform_billing_profile WHERE id = 1`)
		} else {
			_, _ = db.DB.Exec(`UPDATE public.platform_billing_profile SET data = $1 WHERE id = 1`, string(before))
		}
	})
	saved, err := SavePlatformBillingProfile(p, "default", "billing-test")
	if err != nil {
		t.Fatalf("save details: %v", err)
	}
	return saved, client
}

func platformBillingRefused(t *testing.T, what string, err error, words string) {
	t.Helper()
	var v *ValidationError
	if !errors.As(err, &v) || v.Code != "SAAS-1770" || !strings.Contains(v.Message, words) {
		t.Fatalf("%s: got %v, want a SAAS-1770 refusal saying %q", what, err, words)
	}
}

// Ask 626: with no GSTIN a bill is a plain Invoice with no tax, whatever the
// caller sends; payments settle it, each with its own receipt.
func TestPlatformBillWithoutGSTINAndItsReceipts(t *testing.T) {
	p, client := platformBillingFixture(t)
	in := PlatformBillInput{Client: PlatformBillClient{Name: client}, Lines: []PlatformBillLine{
		{Description: "ERP subscription", SAC: "997331", Qty: 1, Rate: 10000, GSTRate: 18, Amount: 1},
		{Description: "AI images", Qty: 120, Rate: 5.25},
	}}
	b, err := CreatePlatformBill(in, "default", "billing-test")
	if err != nil {
		t.Fatal(err)
	}
	fy := indianFiscalYear(time.Now())[2:]
	if b.BillNo != p.BillPrefix+"/"+fy+"/0001" || len(b.BillNo) > 16 {
		t.Fatalf("bill number %q", b.BillNo)
	}
	if b.Title != "Invoice" || b.Total != 10630 || b.CGST+b.SGST+b.IGST != 0 || b.Lines[0].SAC != "" || b.Lines[0].Amount != 10000 || b.State != "Unpaid" {
		t.Fatalf("unregistered bill: %+v", b)
	}
	if b.AmountWords != "Rupees Ten Thousand Six Hundred Thirty Only" {
		t.Fatalf("words %q", b.AmountWords)
	}
	if b, err = AddPlatformBillPayment(b.ID, PlatformPaymentInput{Amount: 630, Mode: "UPI", Reference: "U1"}, "default", "billing-test"); err != nil {
		t.Fatal(err)
	}
	if b.State != "Part paid" || b.Balance != 10000 || b.Payments[0].ReceiptNo != p.ReceiptPrefix+"/"+fy+"/0001" {
		t.Fatalf("part paid: %+v", b)
	}
	_, err = AddPlatformBillPayment(b.ID, PlatformPaymentInput{Amount: 10000.01, Mode: "Cash"}, "default", "billing-test")
	platformBillingRefused(t, "over the balance", err, "is due on this bill")
	_, err = AddPlatformBillPayment(b.ID, PlatformPaymentInput{Amount: 1, Mode: "Barter"}, "default", "billing-test")
	platformBillingRefused(t, "unknown mode", err, "how the client paid")
	// The refused receipts took no number.
	if b, err = AddPlatformBillPayment(b.ID, PlatformPaymentInput{Amount: 10000, Mode: "Bank transfer"}, "default", "billing-test"); err != nil {
		t.Fatal(err)
	}
	if b.State != "Paid" || b.Balance != 0 || !strings.HasSuffix(b.Payments[1].ReceiptNo, "/0002") {
		t.Fatalf("paid: %+v", b)
	}
	_, err = AddPlatformBillPayment(b.ID, PlatformPaymentInput{Amount: 1, Mode: "Cash"}, "default", "billing-test")
	platformBillingRefused(t, "already paid", err, "paid in full")

	// A receipt taken back makes its amount due again; a cancelled bill takes
	// its receipts with it and keeps its number.
	if b, err = CancelPlatformBillPayment(b.Payments[1].ID, "bounced", "default", "billing-test"); err != nil || b.Balance != 10000 || b.State != "Part paid" {
		t.Fatalf("cancel receipt: %v %+v", err, b)
	}
	_, err = CancelPlatformBillPayment(b.Payments[1].ID, "again", "default", "billing-test")
	platformBillingRefused(t, "receipt cancelled twice", err, "already cancelled")
	_, err = CancelPlatformBill(b.ID, "  ", "default", "billing-test")
	platformBillingRefused(t, "no reason", err, "why")
	if b, err = CancelPlatformBill(b.ID, "wrong client", "default", "billing-test"); err != nil {
		t.Fatal(err)
	}
	if b.State != "Cancelled" || b.Balance != 0 || b.Payments[0].Status != "cancelled" {
		t.Fatalf("cancelled: %+v", b)
	}
	_, err = AddPlatformBillPayment(b.ID, PlatformPaymentInput{Amount: 1, Mode: "Cash"}, "default", "billing-test")
	platformBillingRefused(t, "pay a cancelled bill", err, "is cancelled")

	// Paid on the spot, like a till bill; a refused payment saves nothing.
	in.Payment = &PlatformPaymentInput{Amount: 99999, Mode: "UPI"}
	_, err = CreatePlatformBill(in, "default", "billing-test")
	platformBillingRefused(t, "too much at the save", err, "is due on this bill")
	in.Payment.Amount = 10630
	b, err = CreatePlatformBill(in, "default", "billing-test")
	if err != nil || b.State != "Paid" || !strings.HasSuffix(b.BillNo, "/0002") || len(b.Payments) != 1 {
		t.Fatalf("paid at the save (a refused save must not use a number): %v %+v", err, b)
	}

	page, err := ListPlatformBills("", client, 0)
	if err != nil || page.Total != 2 || len(page.Rows) != 2 || page.Rows[0].BillNo != b.BillNo || page.Due != 0 {
		t.Fatalf("list: %v %+v", err, page)
	}
	if page, err = ListPlatformBills("cancelled", client, 0); err != nil || page.Total != 1 || page.Rows[0].State != "Cancelled" {
		t.Fatalf("cancelled view: %v %+v", err, page)
	}
	if page, err = ListPlatformBills("due", client, 0); err != nil || page.Total != 0 || len(page.Rows) != 0 {
		t.Fatalf("due view: %v %+v", err, page)
	}
	clients, err := PlatformBillClients()
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, c := range clients {
		if c.Name == client {
			found++
		}
	}
	if found != 1 {
		t.Fatalf("the billed client is suggested %d times, want once", found)
	}
}

// Ask 626, "now my GST will be empty but I will add gradually": the day the
// GSTIN is saved new bills carry GST, and a bill already given stays as it was.
func TestPlatformBillOnceGSTINIsAdded(t *testing.T) {
	p, client := platformBillingFixture(t)
	line := PlatformBillLine{Description: "ERP subscription", SAC: "997331", Qty: 1, Rate: 999.99, GSTRate: 18}
	bill := func(c PlatformBillClient, lines ...PlatformBillLine) (*PlatformBill, error) {
		c.Name = client
		return CreatePlatformBill(PlatformBillInput{Client: c, Lines: lines}, "default", "billing-test")
	}
	old, err := bill(PlatformBillClient{State: "Karnataka"}, line)
	if err != nil {
		t.Fatal(err)
	}

	p.GSTIN = "29AAPFU0939F1Z0"
	_, err = SavePlatformBillingProfile(p, "default", "billing-test")
	platformBillingRefused(t, "wrong check digit", err, "not valid")
	p.GSTIN = platformBillingTestGSTIN(t, "29AAPFU0939F1Z")
	p.State = ""
	if p, err = SavePlatformBillingProfile(p, "default", "billing-test"); err != nil || p.State != "Karnataka" {
		t.Fatalf("GSTIN saved: %v %+v", err, p)
	}

	same, err := bill(PlatformBillClient{State: "karnataka"}, line)
	if err != nil {
		t.Fatal(err)
	}
	if same.Title != "Tax Invoice" || same.Interstate || same.CGST != 90 || same.SGST != 90 || same.IGST != 0 || same.Total != 1179.99 || same.PlaceOfSupply != "Karnataka (29)" {
		t.Fatalf("same state: %+v", same)
	}
	other, err := bill(PlatformBillClient{GSTIN: platformBillingTestGSTIN(t, "27AAPFU0939F1Z")}, line)
	if err != nil {
		t.Fatal(err)
	}
	if !other.Interstate || other.IGST != 180 || other.CGST != 0 || other.Client.State != "Maharashtra" {
		t.Fatalf("other state: %+v", other)
	}
	line.GSTRate = 0
	if exempt, err := bill(PlatformBillClient{}, line); err != nil || exempt.Title != "Bill of Supply" || exempt.PlaceOfSupply != "Karnataka (29)" {
		t.Fatalf("no tax: %v %+v", err, exempt)
	}
	line.SAC = ""
	_, err = bill(PlatformBillClient{}, line)
	platformBillingRefused(t, "no SAC", err, "SAC")

	if again, err := GetPlatformBill(old.ID); err != nil || again.Title != "Invoice" || again.Seller.GSTIN != "" || again.Total != 999.99 {
		t.Fatalf("a bill already given changed: %v %+v", err, again)
	}
}

func TestPlatformBillRefusals(t *testing.T) {
	p, client := platformBillingFixture(t)
	ok := PlatformBillLine{Description: "Cloud hosting", Qty: 1, Rate: 100}
	tomorrow := time.Now().In(istZone).AddDate(0, 0, 1).Format("2006-01-02")
	for what, c := range map[string]struct {
		in    PlatformBillInput
		words string
	}{
		"no client":    {PlatformBillInput{Lines: []PlatformBillLine{ok}}, "client's name"},
		"no lines":     {PlatformBillInput{Client: PlatformBillClient{Name: client}}, "at least one charge"},
		"no text":      {PlatformBillInput{Client: PlatformBillClient{Name: client}, Lines: []PlatformBillLine{{Qty: 1, Rate: 1}}}, "description"},
		"zero bill":    {PlatformBillInput{Client: PlatformBillClient{Name: client}, Lines: []PlatformBillLine{{Description: "x", Qty: 1}}}, "Type an amount"},
		"minus amount": {PlatformBillInput{Client: PlatformBillClient{Name: client}, Lines: []PlatformBillLine{{Description: "x", Qty: 1, Rate: -5}}}, "0 or more"},
		"no quantity":  {PlatformBillInput{Client: PlatformBillClient{Name: client}, Lines: []PlatformBillLine{{Description: "x", Qty: 0.0001, Rate: 5}}}, "quantity"},
		"client GSTIN": {PlatformBillInput{Client: PlatformBillClient{Name: client, GSTIN: "29ABC"}, Lines: []PlatformBillLine{ok}}, "not valid"},
		"client state": {PlatformBillInput{Client: PlatformBillClient{Name: client, State: "Atlantis"}, Lines: []PlatformBillLine{ok}}, "not an Indian state"},
		"future bill":  {PlatformBillInput{BillDate: tomorrow, Client: PlatformBillClient{Name: client}, Lines: []PlatformBillLine{ok}}, "future"},
		"due before":   {PlatformBillInput{DueDate: "2020-01-01", Client: PlatformBillClient{Name: client}, Lines: []PlatformBillLine{ok}}, "before the bill date"},
	} {
		_, err := CreatePlatformBill(c.in, "default", "billing-test")
		platformBillingRefused(t, what, err, c.words)
	}
	_, err := GetPlatformBill(-1)
	platformBillingRefused(t, "unknown bill", err, "does not exist")
	for what, change := range map[string]func(*PlatformBillingProfile){
		"no name":             func(p *PlatformBillingProfile) { p.Name = " " },
		"same prefix":         func(p *PlatformBillingProfile) { p.ReceiptPrefix = p.BillPrefix },
		"subscription prefix": func(p *PlatformBillingProfile) { p.BillPrefix = "sa" },
		"long prefix":         func(p *PlatformBillingProfile) { p.BillPrefix = "ABCDE" },
		"bad PAN":             func(p *PlatformBillingProfile) { p.PAN = "123" },
	} {
		bad := p
		change(&bad)
		if _, err := SavePlatformBillingProfile(bad, "default", "billing-test"); err == nil {
			t.Errorf("details with %s were saved", what)
		}
	}
}

// Two payments at once never take more than the bill, and bills saved at once
// each get their own number with none skipped.
func TestPlatformBillingAtTheSameTime(t *testing.T) {
	_, client := platformBillingFixture(t)
	in := PlatformBillInput{Client: PlatformBillClient{Name: client}, Lines: []PlatformBillLine{{Description: "ERP", Qty: 1, Rate: 100}}}
	const n = 6
	ids := make([]int64, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c := in
			c.Lines = append([]PlatformBillLine{}, in.Lines...)
			b, err := CreatePlatformBill(c, "default", "billing-test")
			if err != nil {
				t.Errorf("bill %d: %v", i, err)
				return
			}
			ids[i] = b.ID
		}(i)
	}
	wg.Wait()
	page, err := ListPlatformBills("due", client, 0)
	if err != nil || page.Total != n || page.Due != n*100 {
		t.Fatalf("%v: %+v", err, page)
	}
	seen := map[string]bool{}
	for _, r := range page.Rows {
		seen[r.BillNo[len(r.BillNo)-4:]] = true
	}
	for i := 1; i <= n; i++ {
		if !seen[fmt.Sprintf("%04d", i)] {
			t.Errorf("number %04d is missing", i)
		}
	}
	var paid int64
	var mu sync.Mutex
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := AddPlatformBillPayment(ids[0], PlatformPaymentInput{Amount: 60, Mode: "UPI"}, "default", "billing-test"); err == nil {
				mu.Lock()
				paid++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if paid != 1 {
		t.Fatalf("%d payments of 60 were taken on a bill of 100, want 1", paid)
	}
}
