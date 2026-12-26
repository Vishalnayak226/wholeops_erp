// server: many till bills from one Excel file, billed one after another.

package server

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/lib/pq"

	"wholeops_erp/db"
	"wholeops_erp/engines"
)

// Ask 625: POS > Bulk Billing. A store downloads a template, fills 1 to 1,000
// bills (one row per item) and uploads it. The check reads every bill and
// changes nothing; Bill then makes them one after another, some seconds apart,
// so each has its own real time. Nothing here prices or posts a sale: every
// bill is the till's own POST /api/v1/checkout replayed as the uploader
// (swCaller), so price, GST, offers, stock, approval, bill number and accounts
// are the till's.
//
// The template carries its own number, and a bill's cart number is made from
// that and its Bill No. The same file uploaded again therefore finds the bills
// it already made; a new day's bills need a newly downloaded template.
//
// A run is kept as an ImportJob (engines.PosBulkBillsDoctype) with its file,
// so one that was stopped or cut off is checked again and finished from there.

const (
	pbMaxBills   = 1000
	pbMinGap     = 1
	pbMaxGap     = 60
	pbDefaultGap = 2
	// pbCheckKept is how long a checked file waits to be billed.
	pbCheckKept = 30 * time.Minute
	// pbStuckAfter: a cart still Processing this long after its last write was
	// cut off with the server; the sale's transaction posted nothing.
	pbStuckAfter = 5 * time.Minute
	// pbRowsBelow is how far down the template's drop-downs reach.
	pbRowsBelow = 5000
)

// ---------------------------------------------------------------- types

type pbLine struct {
	row     int
	barcode string
	qty     int
	sku     string
	tracked bool
}

type pbBill struct {
	no, phone, name, payment, ref, discText, remarks, salesman string
	discPct, discAmt                                           float64
	lines                                                      []*pbLine
	probs                                                      []string
	customerID                                                 string
	tender                                                     engines.TenderDef
	salesmanID                                                 string
	stuck                                                      bool // a cart cut off mid-sale, to be freed first
	quoteVersion                                               string
	out                                                        *pbBillOut
}

func (b *pbBill) fail(format string, args ...interface{}) {
	b.probs = append(b.probs, fmt.Sprintf(format, args...))
}

// The states of a bill, as the screen names them.
const (
	pbReady    = "ready"    // checked, not billed yet
	pbProblem  = "problem"  // left out
	pbAlready  = "already"  // billed by an earlier upload of this file
	pbBilled   = "billed"   // billed by this run
	pbApproval = "approval" // waiting for a manager
	pbFailed   = "failed"   // refused at checkout
)

type pbBillOut struct {
	No         string  `json:"no"`
	Row        int     `json:"row"`
	Cart       string  `json:"cart"`
	Customer   string  `json:"customer,omitempty"`
	Payment    string  `json:"payment,omitempty"`
	Qty        int     `json:"qty"`
	Total      float64 `json:"total"`
	State      string  `json:"state"`
	BillNumber string  `json:"bill_number,omitempty"`
	BilledAt   string  `json:"billed_at,omitempty"` // RFC 3339
	Message    string  `json:"message,omitempty"`
}

type pbTotals struct {
	Bills        int     `json:"bills"`
	Ready        int     `json:"ready"`
	Problems     int     `json:"problems"`
	Already      int     `json:"already"`
	Billed       int     `json:"billed"`
	Approval     int     `json:"approval"`
	Failed       int     `json:"failed"`
	NewCustomers int     `json:"new_customers"`
	BelowCost    int     `json:"below_cost"`
	ReadyAmount  float64 `json:"ready_amount"`
	BilledAmount float64 `json:"billed_amount"`
}

// pbJob is one check or one billing run while it is alive in this server.
type pbJob struct {
	mu       sync.Mutex
	c        *swCaller
	userID   string
	store    string
	fileName string
	file     []byte
	started  time.Time
	bills    []*pbBill
	totals   pbTotals // NewCustomers and BelowCost; the rest is counted
	done     int
	finished bool
	err      string
	stop     chan struct{}
	stopOnce sync.Once
}

var (
	pbChecks  sync.Map // check id -> *pbJob
	pbRuns    sync.Map // run id -> *pbJob
	pbByStore sync.Map // tenant|store -> run id: one run at a store at a time
)

// view is a consistent copy of a checked job's bills, for a response or for
// storing. Not for a check still running: ask progress first.
func (j *pbJob) view() (bills []pbBillOut, t pbTotals, done int) {
	j.mu.Lock()
	defer j.mu.Unlock()
	t = pbTotals{Bills: len(j.bills), NewCustomers: j.totals.NewCustomers, BelowCost: j.totals.BelowCost}
	bills = make([]pbBillOut, 0, len(j.bills))
	for _, b := range j.bills {
		bills = append(bills, *b.out)
		switch b.out.State {
		case pbReady:
			t.Ready++
			t.ReadyAmount = bsRound(t.ReadyAmount + b.out.Total)
		case pbProblem:
			t.Problems++
		case pbAlready:
			t.Already++
		case pbBilled:
			t.Billed++
			t.BilledAmount = bsRound(t.BilledAmount + b.out.Total)
		case pbApproval:
			t.Approval++
		case pbFailed:
			t.Failed++
		}
	}
	return bills, t, j.done
}

// progress is safe to ask while the check is still filling its bills in.
func (j *pbJob) progress() (done, total int, finished bool, errText string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.done, len(j.bills), j.finished, j.err
}

func (j *pbJob) set(f func()) {
	j.mu.Lock()
	f()
	j.mu.Unlock()
}

// ---------------------------------------------------------------- read

func pbHeaderWords() map[string][]string {
	return map[string][]string{"start here": {"Template No"}, "bills": {"Bill No", "Barcode"}}
}

// pbCart is the cart number of one bill: always the same for the same template
// and Bill No.
func pbCart(store, templateNo, billNo string) string {
	sum := sha256.Sum256([]byte(templateNo + "|" + swNorm(billNo)))
	return fmt.Sprintf("POS-%s-B%s", store, strings.ToUpper(hex.EncodeToString(sum[:8])))
}

// pbRead reads the filled template: its store and its bills in file order.
func pbRead(file []byte) (store string, bills []*pbBill, err error) {
	tables, _, err := swParse(file, pbHeaderWords())
	if err != nil {
		return "", nil, err
	}
	sheet, start := tables["bills"], tables["start here"]
	if sheet == nil || !sheet.has("Bill No") || !sheet.has("Barcode") || start == nil || len(start.rows) == 0 {
		return "", nil, errors.New("this is not the Bulk Billing template - download it from this page and fill it in")
	}
	templateNo := start.get(start.rows[0], "Template No")
	store = start.get(start.rows[0], "Store")
	if templateNo == "" || store == "" {
		return "", nil, errors.New("the Start Here sheet has lost its Template No or Store - download the template again")
	}
	byNo := map[string]*pbBill{}
	for _, r := range sheet.rows {
		no, barcode, qtyText := sheet.get(r, "Bill No"), sheet.get(r, "Barcode"), sheet.get(r, "Qty")
		if no == "" && barcode == "" && qtyText == "" {
			continue
		}
		b := byNo[swNorm(no)]
		if b == nil {
			b = &pbBill{no: no, out: &pbBillOut{No: no, Row: r.Num, State: pbReady}}
			if no == "" {
				b.fail("row %d: no Bill No", r.Num)
			} else {
				b.out.Cart = pbCart(store, templateNo, no)
			}
			byNo[swNorm(no)] = b
			bills = append(bills, b)
		}
		for _, f := range []struct {
			head string
			to   *string
		}{{"Customer Phone", &b.phone}, {"Customer Name", &b.name}, {"Payment", &b.payment}, {"Payment Ref", &b.ref},
			{"Discount", &b.discText}, {"Remarks", &b.remarks}, {"Salesman", &b.salesman}} {
			v := sheet.get(r, f.head)
			switch {
			case v == "" || v == *f.to:
			case *f.to == "":
				*f.to = v
			default:
				b.fail("row %d: %s differs from the bill's other rows", r.Num, f.head)
			}
		}
		qty := 1
		if qtyText != "" {
			q, qErr := bpWhole(qtyText, "Qty")
			if qErr != nil || q <= 0 {
				b.fail("row %d: Qty %q is not a whole number above 0", r.Num, qtyText)
				continue
			}
			qty = q
		}
		if barcode == "" {
			b.fail("row %d: no Barcode", r.Num)
			continue
		}
		b.lines = append(b.lines, &pbLine{row: r.Num, barcode: barcode, qty: qty})
		b.out.Qty += qty
	}
	if len(bills) == 0 {
		return "", nil, errors.New("the Bills sheet has no rows")
	}
	if len(bills) > pbMaxBills {
		return "", nil, fmt.Errorf("%d bills - one file takes %d, so split it", len(bills), pbMaxBills)
	}
	for _, b := range bills {
		if s := strings.TrimSpace(b.discText); s != "" {
			f, dErr := swNumber(s)
			switch {
			case dErr != nil || f < 0 || (strings.HasSuffix(s, "%") && f > 100):
				b.fail("Discount %q is not an amount (50) or a percentage (10%%)", s)
			case strings.HasSuffix(s, "%"):
				b.discPct = f
			default:
				b.discAmt = f
			}
		}
	}
	return store, bills, nil
}

// ---------------------------------------------------------------- check

// check fills every bill's outcome. It writes nothing. Names, tenders and
// items are read once each; a bill's total is the till's own quote.
func (j *pbJob) check() error {
	tenant := j.c.tenantID
	tenders, err := engines.StoreTenders(tenant, j.store)
	if err != nil {
		return err
	}
	if len(tenders) == 0 {
		return errors.New("this store takes no payment type yet")
	}
	salesmen, salesmanMode, err := engines.StoreSalesmen(tenant, j.store)
	if err != nil {
		return err
	}
	made, err := pbExisting(tenant, j.bills)
	if err != nil {
		return err
	}
	items := map[string]*pbLine{}
	newNames := map[string]string{} // phone -> name typed for a new customer
	mayAddCustomer, err := checkPermission(tenant, j.c.role, "Customer", "create")
	if err != nil {
		return err
	}
	reasonAbove := engines.GetSettingFloat(tenant, engines.SettingDiscountReasonAbove)
	belowCostRule := engines.BelowCostRule(tenant)

	for _, b := range j.bills {
		if m, ok := made[b.out.Cart]; ok && b.out.Cart != "" {
			if !j.applyExisting(b, m) {
				continue
			}
		}
		for _, l := range b.lines {
			known, seen := items[l.barcode]
			if !seen {
				known = &pbLine{}
				if item, code, iErr := engines.ResolveUploadedItem(tenant, l.barcode); iErr == nil && item != nil {
					known.barcode = code
					known.sku = firstNonEmptyStr(swText(item.Data["code"]), item.ID)
					policy, _, found := engines.ItemPolicyForSKU(tenant, known.sku)
					known.tracked = found && policy.Tracked()
				}
				items[l.barcode] = known
			}
			if known.sku == "" {
				b.fail("row %d: no item has the barcode %q", l.row, l.barcode)
				continue
			}
			l.sku, l.barcode, l.tracked = known.sku, known.barcode, known.tracked
		}
		b.resolvePayment(tenders)
		b.resolveSalesman(salesmen, salesmanMode)
		j.resolveCustomer(b, newNames, mayAddCustomer)
	}

	// Stock is shared by the whole file: the bills take it in file order.
	left, err := pbStock(tenant, j.store, j.bills)
	if err != nil {
		return err
	}
	for i, b := range j.bills {
		if b.out.State == pbReady && len(b.probs) == 0 {
			b.takeStock(left)
		}
		if b.out.State == pbReady && len(b.probs) == 0 {
			j.quoteBill(b, reasonAbove, belowCostRule)
		}
		j.set(func() {
			if len(b.probs) > 0 {
				b.out.State, b.out.Message = pbProblem, strings.Join(b.probs, "; ")
			}
			j.done = i + 1
		})
	}
	// The customers this file will add: one per new phone of a bill to be made.
	adds := map[string]bool{}
	for _, b := range j.bills {
		if b.out.State == pbReady && b.phone != "" && b.customerID == "" {
			adds[b.phone] = true
		}
	}
	j.set(func() { j.totals.NewCustomers = len(adds) })
	return nil
}

func (b *pbBill) resolvePayment(tenders []engines.TenderDef) {
	b.tender = tenders[0]
	if b.payment != "" {
		found := false
		for _, t := range tenders {
			if strings.EqualFold(t.Name, b.payment) {
				b.tender, found = t, true
				break
			}
		}
		if !found {
			names := make([]string, 0, len(tenders))
			for _, t := range tenders {
				names = append(names, t.Name)
			}
			b.fail("Payment %q is not taken here - use %s", b.payment, strings.Join(names, ", "))
		}
	}
	b.out.Payment = b.tender.Name
}

func (b *pbBill) resolveSalesman(salesmen []engines.SalesmanDef, mode string) {
	if mode == "Off" {
		return
	}
	if b.salesman == "" {
		if len(salesmen) > 0 && salesmen[0].IsDefault {
			b.salesmanID = salesmen[0].ID
		} else if mode == "Mandatory" {
			b.fail("no Salesman")
		}
		return
	}
	for _, s := range salesmen {
		if strings.EqualFold(s.Name, b.salesman) || strings.EqualFold(s.ID, b.salesman) {
			b.salesmanID = s.ID
			return
		}
	}
	b.fail("Salesman %q is not at this store", b.salesman)
}

// resolveCustomer finds the bill's customer by phone. A phone not on file is a
// new customer and needs a name; no phone is the store's walk-in customer.
func (j *pbJob) resolveCustomer(b *pbBill, newNames map[string]string, mayAdd bool) {
	if b.phone == "" {
		if b.name != "" {
			b.fail("Customer Name without a Customer Phone")
		}
		b.out.Customer = "Walk-in"
		return
	}
	ref, found, national, err := engines.LookupCustomerByPhone(j.c.tenantID, b.phone)
	if err != nil {
		b.fail("Customer Phone %q: %s", b.phone, err.Error())
		return
	}
	b.phone = national
	if found {
		b.customerID, b.out.Customer = ref.ID, ref.Name
		return
	}
	if !mayAdd {
		b.fail("%s is a new customer and your role may not add one", national)
		return
	}
	if b.name == "" {
		b.name = newNames[national]
	}
	if b.name == "" {
		b.fail("%s is a new customer - add the Customer Name", national)
		return
	}
	if _, seen := newNames[national]; !seen {
		newNames[national] = b.name
	}
	b.out.Customer = b.name
}

// takeStock takes the bill's pieces from what is left at the store, or says
// which item is short and takes none.
func (b *pbBill) takeStock(left map[string]int) {
	need := map[string]int{}
	for _, l := range b.lines {
		if l.tracked {
			need[l.sku] += l.qty
		}
	}
	for sku, n := range need {
		if left[sku] < n {
			b.fail("%s: %d needed, %d left in stock", sku, n, max(0, left[sku]))
		}
	}
	if len(b.probs) > 0 {
		return
	}
	for sku, n := range need {
		left[sku] -= n
	}
}

// quoteBill prices the bill the way checkout will and says what checkout would
// refuse or send for approval.
func (j *pbJob) quoteBill(b *pbBill, reasonAbove float64, belowCostRule string) {
	tenant := j.c.tenantID
	lines := make([]engines.QuoteLineRequest, 0, len(b.lines))
	for _, it := range b.items() {
		lines = append(lines, engines.QuoteLineRequest{Sku: it.Sku, Qty: it.Qty, Barcode: it.Barcode})
	}
	quote, err := engines.ResolvePOSQuote(tenant, engines.QuoteRequest{CartNumber: b.out.Cart, Location: j.store, CustomerID: b.customerID,
		Lines: lines, ManualDiscountPct: b.discPct, ManualDiscountAmount: b.discAmt, PaidBy: engines.POSPaidBy(b.tender.Kind, b.tender.Name)})
	if err != nil {
		b.fail("%s", err.Error())
		return
	}
	cash := 0.0
	if strings.EqualFold(b.tender.Kind, "Cash") {
		cash = quote.AmountDue
	}
	if err := engines.CheckHighValue(tenant, engines.HighValueSale{CustomerID: b.customerID, Total: quote.Total, Cash: cash, CartNumber: b.out.Cart}); err != nil {
		b.fail("%s", err.Error())
		return
	}
	notes := []string{}
	share := engines.ManualDiscountShare(quote)
	approver := ""
	if pct := math.Max(share, math.Max(quote.ManualDiscountPct, engines.ManualDiscountTotalPct(quote))); pct > 0 {
		if approver, err = engines.RequiredApproverRoleForAmount(tenant, "POSCart", pct); err != nil {
			b.fail("%s", err.Error())
			return
		}
	}
	belowCost := false
	for _, l := range quote.Lines {
		belowCost = belowCost || l.BelowCost
	}
	switch {
	case approver != "":
		notes = append(notes, "Discount goes to "+approver)
	case share > 0 && share > reasonAbove && b.remarks == "":
		b.fail("a %.2f%% discount needs its reason in Remarks", share)
		return
	}
	if belowCost {
		notes = append(notes, "Below cost")
	}
	if b.tender.NeedsReference && b.ref == "" {
		notes = append(notes, "No payment reference")
	}
	j.set(func() {
		b.quoteVersion = quote.Version
		b.out.Total = quote.AmountDue
		b.out.Message = strings.Join(notes, " · ")
		if belowCost && belowCostRule == engines.BelowCostWarn {
			j.totals.BelowCost++
		}
	})
}

type pbItem struct {
	Sku     string `json:"sku"`
	Qty     int    `json:"qty"`
	Barcode string `json:"barcode,omitempty"`
	Scanned string `json:"scanned,omitempty"`
}

// items is the bill's lines as checkout takes them: one per item and barcode.
func (b *pbBill) items() []pbItem {
	at := map[string]int{}
	out := []pbItem{}
	for _, l := range b.lines {
		key := l.sku + "|" + l.barcode
		if i, ok := at[key]; ok {
			out[i].Qty += l.qty
			continue
		}
		at[key] = len(out)
		it := pbItem{Sku: l.sku, Qty: l.qty}
		if !strings.EqualFold(l.sku, l.barcode) {
			it.Barcode = l.barcode
		}
		out = append(out, it)
	}
	return out
}

func pbStock(tenant, store string, bills []*pbBill) (map[string]int, error) {
	seen := map[string]bool{}
	var skus []string
	for _, b := range bills {
		for _, l := range b.lines {
			if l.tracked && !seen[l.sku] {
				seen[l.sku] = true
				skus = append(skus, l.sku)
			}
		}
	}
	left := make(map[string]int, len(skus))
	for len(skus) > 0 {
		n := min(len(skus), engines.MaxATSBatch)
		part, err := engines.AvailableToSellMany(tenant, skus[:n], store)
		if err != nil {
			return nil, err
		}
		for sku, qty := range part {
			left[sku] = qty
		}
		skus = skus[n:]
	}
	return left, nil
}

// ---------------------------------------------------------------- what a file already made

type pbMade struct {
	status, billNumber string
	total              float64
	at, updated        time.Time
}

// pbExisting is the carts this file's bills already have, by cart number.
func pbExisting(tenant string, bills []*pbBill) (map[string]pbMade, error) {
	schema, err := db.GetTenantSchema(tenant)
	if err != nil {
		return nil, err
	}
	carts := make([]string, 0, len(bills))
	for _, b := range bills {
		carts = append(carts, b.out.Cart)
	}
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT id, status, COALESCE(data->>'bill_number', ''), COALESCE((data->>'amount_paid')::numeric, 0)::float8,
		       created_at::timestamptz, COALESCE(updated_at, created_at)::timestamptz
		  FROM %s.documents WHERE doctype = 'POSCart' AND id = ANY($1)`, schema), pq.Array(carts))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]pbMade{}
	for rows.Next() {
		var id string
		var m pbMade
		if err := rows.Scan(&id, &m.status, &m.billNumber, &m.total, &m.at, &m.updated); err != nil {
			return nil, err
		}
		out[id] = m
	}
	return out, rows.Err()
}

// applyExisting marks a bill the file already made. It reports whether the
// bill is still to be billed: a sale that failed, or one cut off half way
// (nothing of it posted), is tried again.
func (j *pbJob) applyExisting(b *pbBill, m pbMade) bool {
	switch m.status {
	case "Failed":
		return true
	case "Processing":
		if time.Since(m.updated) > pbStuckAfter {
			b.stuck = true
			return true
		}
		b.fail("being billed right now - upload again in a few minutes")
		return false
	}
	j.set(func() {
		b.probs = nil
		b.out.Total, b.out.BilledAt = m.total, m.at.UTC().Format(time.RFC3339)
		if m.status == "Pending Approval" {
			b.out.State, b.out.Message = pbApproval, "Waiting for approval"
			return
		}
		b.out.State, b.out.BillNumber = pbAlready, firstNonEmptyStr(m.billNumber, b.out.Cart)
		if m.status != "Paid" {
			b.out.Message = m.status
		}
	})
	return false
}

// pbFreeStuck lets a cart that was cut off mid-sale be billed again.
func pbFreeStuck(tenant, userID, cart string) error {
	schema, err := db.GetTenantSchema(tenant)
	if err != nil {
		return err
	}
	_, err = db.DB.Exec(fmt.Sprintf(`UPDATE %s.documents SET status = 'Failed', updated_by = $2, updated_at = CURRENT_TIMESTAMP
		WHERE doctype = 'POSCart' AND id = $1 AND status = 'Processing' AND COALESCE(updated_at, created_at) < CURRENT_TIMESTAMP - make_interval(secs => $3)`, schema),
		cart, userID, pbStuckAfter.Seconds())
	return err
}

// ---------------------------------------------------------------- bill

// errPBTillClosed ends a run: every later bill would be refused the same way.
var errPBTillClosed = errors.New("the till is closed - open it, then continue")

// billAll bills every ready bill, each at least gap after the one before it was
// made: adding a customer first can make a bill slow, and the next still waits.
// save is called now and then so the list and the Progress page can follow.
func (j *pbJob) billAll(gap time.Duration, belowCostOK bool, save func()) (stopped string) {
	var last, saved time.Time
	newCustomers := map[string]string{} // phone -> id made in this run
	for i, b := range j.bills {
		if b.out.State == pbReady {
			if !last.IsZero() {
				select {
				case <-j.stop:
					return "Stopped"
				case <-time.After(time.Until(last.Add(gap))):
				}
			}
			select {
			case <-j.stop:
				return "Stopped"
			default:
			}
			err := j.billOne(b, belowCostOK, newCustomers)
			if errors.Is(err, errPBTillClosed) {
				return err.Error()
			}
			if err != nil {
				j.set(func() { b.out.State, b.out.Message = pbFailed, err.Error() })
			} else {
				last = time.Now() // from the bill made, so two never share a second
			}
		}
		j.set(func() { j.done = i + 1 })
		if time.Since(saved) > 20*time.Second {
			save()
			saved = time.Now()
		}
	}
	return ""
}

// billOne makes one bill through the till's checkout.
func (j *pbJob) billOne(b *pbBill, belowCostOK bool, newCustomers map[string]string) error {
	if b.phone != "" && b.customerID == "" {
		id, ok := newCustomers[b.phone]
		if !ok {
			var err error
			if id, err = j.makeCustomer(b); err != nil {
				return err
			}
			newCustomers[b.phone] = id
		}
		b.customerID = id
	}
	if b.stuck {
		if err := pbFreeStuck(j.c.tenantID, j.userID, b.out.Cart); err != nil {
			return err
		}
	}
	body := map[string]interface{}{
		"cart_number": b.out.Cart, "location": j.store, "payment_mode": b.tender.Kind, "payment_tender": b.tender.Name,
		"payment_reference": b.ref, "customer_id": b.customerID, "discount_pct": b.discPct, "manual_discount_pct": b.discPct,
		"manual_discount_amount": b.discAmt, "discount_reason": b.remarks, "remarks": b.remarks, "salesman_id": b.salesmanID,
		"below_cost_ok": belowCostOK, "quote_version": b.quoteVersion, "items": b.items(),
	}
	var status int
	var res struct {
		Status     string  `json:"status"`
		Code       string  `json:"code"`
		BillNumber string  `json:"bill_number"`
		AmountDue  float64 `json:"amount_due"`
		Quote      struct {
			AmountDue float64 `json:"amount_due"`
		} `json:"quote"`
	}
	var raw []byte
	for try := 0; ; try++ {
		status, raw = j.c.call("POST /api/v1/checkout", http.MethodPost, "/api/v1/checkout", nil, body, handleCheckout)
		res.Status, res.Code, res.BillNumber = "", "", ""
		_ = json.Unmarshal(raw, &res)
		if status != http.StatusConflict || try == 3 {
			break
		}
		if res.Status == "price_changed" {
			// The version also moves with things that cost the customer nothing
			// (a customer just added); only a different amount stops the bill.
			if math.Abs(res.Quote.AmountDue-b.out.Total) >= 0.005 {
				return fmt.Errorf("the price changed from %.2f to %.2f - upload the file again to bill it", b.out.Total, res.Quote.AmountDue)
			}
			body["accept_price_change"] = true
			continue
		}
		time.Sleep(time.Second) // another till was selling the same item
	}
	if status >= 200 && status < 300 && res.Status == "pending_approval" {
		j.set(func() { b.out.State, b.out.Message = pbApproval, "Waiting for approval" })
		return nil
	}
	if status < 200 || status >= 300 {
		if res.Code == "POSOFF-0238" {
			return errPBTillClosed
		}
		// A reply lost to a time-out may still have posted the sale.
		if made, err := pbExisting(j.c.tenantID, []*pbBill{b}); err != nil || made[b.out.Cart].status != "Paid" {
			return errors.New(swMessage(status, raw))
		}
	}
	made, err := pbExisting(j.c.tenantID, []*pbBill{b})
	if err != nil {
		return err
	}
	m := made[b.out.Cart]
	j.set(func() {
		b.out.State = pbBilled
		b.out.BillNumber = firstNonEmptyStr(res.BillNumber, m.billNumber, b.out.Cart)
		b.out.BilledAt = m.at.UTC().Format(time.RFC3339)
		if m.total > 0 {
			b.out.Total = m.total
		}
	})
	return nil
}

// makeCustomer adds the bill's new customer the way the till's form does.
func (j *pbJob) makeCustomer(b *pbBill) (string, error) {
	if ref, found, _, err := engines.LookupCustomerByPhone(j.c.tenantID, b.phone); err == nil && found {
		return ref.ID, nil
	}
	status, raw := j.c.call("/api/v1/doc/{doctype}", http.MethodPost, "/api/v1/doc/"+url.PathEscape("Customer"), map[string]string{"doctype": "Customer"},
		map[string]interface{}{"name": b.name, "phone": b.phone, "status": "Active", "_made_at": "till", "_made_at_store": j.store}, handleGenericDoc)
	if status < 200 || status >= 300 {
		return "", fmt.Errorf("customer %s was not added: %s", b.phone, swMessage(status, raw))
	}
	saved := map[string]interface{}{}
	_ = json.Unmarshal(raw, &saved)
	id := firstNonEmptyStr(swText(saved["id"]), swText(saved["code"]))
	if id == "" {
		return "", fmt.Errorf("customer %s was not added", b.phone)
	}
	return id, nil
}

// ---------------------------------------------------------------- handlers

// pbAllowed is the rule that shows a role the till (menu-pos): it reads POS
// bills or sessions. The till asks no more of a sale than that, an open session
// and the store, and every bill here meets those at checkout.
func pbAllowed(w http.ResponseWriter, r *http.Request) bool {
	for _, doctype := range []string{"POSCart", "POSSession"} {
		if ok, err := checkPermission(r.Header.Get("Resolved-Tenant-ID"), r.Header.Get("Resolved-Role"), doctype, "read"); err == nil && ok {
			return true
		}
	}
	writeAPIErrorGeneric(w, r, http.StatusForbidden, "You do not have permission to bill")
	return false
}

// pbMayUse reports whether the caller works at the store of a run they name.
func pbMayUse(r *http.Request, store string) bool {
	access, err := engines.UserStoreAccess(r.Header.Get("Resolved-Tenant-ID"), r.Header.Get("Resolved-User-ID"))
	return err == nil && engines.ValidateUserMayWorkAt(access, store) == nil
}

// handlePOSBulkBillsTemplate - GET /api/v1/pos/bulk-bills/template?store=
func handlePOSBulkBillsTemplate(w http.ResponseWriter, r *http.Request) {
	store := strings.TrimSpace(r.URL.Query().Get("store"))
	if !pbAllowed(w, r) || !pbStoreOK(w, r, store) {
		return
	}
	file, err := pbTemplate(r.Header.Get("Resolved-Tenant-ID"), store)
	if err != nil {
		writeEngineError(w, r, err, http.StatusInternalServerError)
		return
	}
	swWriteXLSX(w, "bulk-billing-"+store+".xlsx", file)
}

func pbStoreOK(w http.ResponseWriter, r *http.Request, store string) bool {
	if store == "" {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Choose the store first.")
		return false
	}
	if err := engines.ValidatePOSSellableLocation(r.Header.Get("Resolved-Tenant-ID"), store); err != nil {
		writeEngineError(w, r, err, http.StatusUnprocessableEntity)
		return false
	}
	return requireStoreAccess(w, r, store)
}

// handlePOSBulkBillsCheck - POST /api/v1/pos/bulk-bills/check (the filled
// template). It answers at once with the check's id; the screen follows it.
func handlePOSBulkBillsCheck(w http.ResponseWriter, r *http.Request) {
	if !pbAllowed(w, r) {
		return
	}
	file, name, ok := swReadUpload(w, r)
	if ok {
		pbStartCheck(w, r, file, name)
	}
}

// handlePOSBulkBillsCheckRun - POST /api/v1/pos/bulk-bills/{id}/check: a run
// that was stopped or cut off, checked again from its stored file.
func handlePOSBulkBillsCheckRun(w http.ResponseWriter, r *http.Request) {
	if !pbAllowed(w, r) {
		return
	}
	name, file, err := engines.GetWorkbookRunFile(r.Header.Get("Resolved-Tenant-ID"), engines.PosBulkBillsDoctype, r.PathValue("id"))
	if err != nil {
		writeAPIErrorGeneric(w, r, http.StatusNotFound, "This file is no longer kept. Upload it again.")
		return
	}
	pbStartCheck(w, r, file, name)
}

func pbStartCheck(w http.ResponseWriter, r *http.Request, file []byte, name string) {
	store, bills, err := pbRead(file)
	if err != nil {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if !pbStoreOK(w, r, store) {
		return
	}
	j := &pbJob{c: newSWCaller(r), userID: r.Header.Get("Resolved-User-ID"), store: store, fileName: name, file: file, bills: bills, started: time.Now()}
	// One checked file a user at a time, and none kept past its time.
	pbChecks.Range(func(k, v interface{}) bool {
		if o := v.(*pbJob); time.Since(o.started) > pbCheckKept || (o.userID == j.userID && o.c.tenantID == j.c.tenantID) {
			pbChecks.Delete(k)
		}
		return true
	})
	id := engines.NewDocIDCompact("PBC")
	pbChecks.Store(id, j)
	go func() {
		defer func() {
			p := recover()
			j.set(func() {
				j.finished = true
				if p != nil {
					j.err = fmt.Sprint("internal error: ", p)
				}
			})
		}()
		if err := j.check(); err != nil {
			j.set(func() { j.err = err.Error() })
		}
	}()
	_ = json.NewEncoder(w).Encode(map[string]string{"check_id": id})
}

func pbOwnCheck(r *http.Request, id string) *pbJob {
	v, ok := pbChecks.Load(id)
	if !ok {
		return nil
	}
	j := v.(*pbJob)
	if j.c.tenantID != r.Header.Get("Resolved-Tenant-ID") || j.userID != r.Header.Get("Resolved-User-ID") || time.Since(j.started) > pbCheckKept {
		return nil
	}
	return j
}

const pbCheckGone = "This check has ended. Upload the file again."

// handlePOSBulkBillsCheckStatus - GET /api/v1/pos/bulk-bills/check/{id}
func handlePOSBulkBillsCheckStatus(w http.ResponseWriter, r *http.Request) {
	j := pbOwnCheck(r, r.PathValue("id"))
	if j == nil {
		writeAPIErrorGeneric(w, r, http.StatusNotFound, pbCheckGone)
		return
	}
	done, total, finished, errText := j.progress()
	out := map[string]interface{}{"file_name": j.fileName, "store": j.store, "done": done, "total": total, "finished": finished, "error": errText}
	if finished && errText == "" {
		out["bills"], out["totals"], _ = j.view()
	}
	_ = json.NewEncoder(w).Encode(out)
}

// handlePOSBulkBillsStart - POST /api/v1/pos/bulk-bills {check_id,
// gap_seconds, print, below_cost_ok}: bills what the check found ready.
func handlePOSBulkBillsStart(w http.ResponseWriter, r *http.Request) {
	if !pbAllowed(w, r) {
		return
	}
	var req struct {
		CheckID     string `json:"check_id"`
		GapSeconds  int    `json:"gap_seconds"`
		Print       bool   `json:"print"`
		BelowCostOK bool   `json:"below_cost_ok"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, "Invalid request")
		return
	}
	if req.GapSeconds == 0 {
		req.GapSeconds = pbDefaultGap
	}
	if req.GapSeconds < pbMinGap || req.GapSeconds > pbMaxGap {
		writeAPIErrorGeneric(w, r, http.StatusUnprocessableEntity, fmt.Sprintf("Seconds between bills is %d to %d.", pbMinGap, pbMaxGap))
		return
	}
	j := pbOwnCheck(r, req.CheckID)
	if j == nil {
		writeAPIErrorGeneric(w, r, http.StatusConflict, pbCheckGone)
		return
	}
	if !requireStoreAccess(w, r, j.store) {
		return
	}
	_, _, finished, errText := j.progress()
	var totals pbTotals
	if finished && errText == "" {
		_, totals, _ = j.view()
	}
	if totals.Ready == 0 {
		writeAPIErrorGeneric(w, r, http.StatusConflict, "There is nothing to bill yet.")
		return
	}
	tenant, username := j.c.tenantID, r.Header.Get("Resolved-Username")
	session, err := engines.SessionForSale(tenant, j.store, username, j.userID)
	if err != nil {
		writeAPIErrorGeneric(w, r, http.StatusInternalServerError, "Failed to check cashier session")
		return
	}
	if session == "" {
		writeAPIError(w, r, "POSOFF-0238", "")
		return
	}
	storeKey := tenant + "|" + j.store
	if _, busy := pbByStore.LoadOrStore(storeKey, req.CheckID); busy {
		writeAPIErrorGeneric(w, r, http.StatusConflict, "This store is already bulk billing. Wait for it, or stop it.")
		return
	}
	// The check becomes the run, so a second press finds no check to start.
	if _, there := pbChecks.LoadAndDelete(req.CheckID); !there {
		pbByStore.Delete(storeKey)
		writeAPIErrorGeneric(w, r, http.StatusConflict, pbCheckGone)
		return
	}
	runID, err := engines.CreateWorkbookRun(tenant, engines.PosBulkBillsDoctype, j.userID, j.fileName, j.file)
	if err != nil {
		pbByStore.Delete(storeKey)
		writeAPIErrorGeneric(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	j.file = nil
	j.stop = make(chan struct{})
	j.set(func() { j.done, j.finished, j.started = 0, false, time.Now() })
	pbRuns.Store(runID, j)
	put := func(fields map[string]interface{}) {
		if err := engines.UpdateWorkbookRun(tenant, engines.PosBulkBillsDoctype, runID, fields); err != nil {
			engines.LogSystemError(tenant, "", "ERROR", r.URL.Path, fmt.Sprintf("bulk billing run %s not saved: %v", runID, err), "")
		}
	}
	put(map[string]interface{}{"store": j.store, "by": username, "gap_seconds": req.GapSeconds, "print": req.Print, "totals": totals, "progress_total": totals.Bills})
	go func() {
		defer func() {
			p := recover()
			j.set(func() { j.finished = true })
			if p != nil {
				put(map[string]interface{}{"status": "Failed", "message": fmt.Sprint("internal error: ", p)})
			}
			pbRuns.Delete(runID)
			pbByStore.Delete(storeKey)
		}()
		stopped := j.billAll(time.Duration(req.GapSeconds)*time.Second, req.BelowCostOK, func() {
			_, t, done := j.view()
			put(map[string]interface{}{"totals": t, "progress_done": done})
		})
		bills, t, done := j.view()
		status, message := "Completed", ""
		if t.Failed+t.Problems > 0 {
			status = "Completed with errors"
		}
		if stopped != "" {
			status, message = "Stopped", stopped
		}
		put(map[string]interface{}{"status": status, "message": message, "bills": bills, "totals": t, "progress_done": done,
			"total_rows": t.Bills, "success_rows": t.Billed + t.Already + t.Approval, "failed_rows": t.Failed + t.Problems,
			"finished_at": time.Now().UTC().Format(time.RFC3339)})
		engines.LogAuditEvent(tenant, username, "POS_BULK_BILLS", "BILLED",
			fmt.Sprintf("%s at %s: %d billed (%.2f), %d waiting for approval, %d failed, %d with problems (run %s, %s)", j.fileName, j.store, t.Billed, t.BilledAmount, t.Approval, t.Failed, t.Problems, runID, status))
	}()
	_ = json.NewEncoder(w).Encode(map[string]string{"run_id": runID})
}

// pbLiveRun puts what the run is doing now over what was last saved of it.
func pbLiveRun(run map[string]interface{}, withBills bool) {
	if run["status"] != "Running" && run["status"] != "Interrupted" {
		return
	}
	v, ok := pbRuns.Load(swText(run["id"]))
	if !ok {
		run["status"], run["message"] = "Interrupted", "The server restarted. Continue bills the rest."
		return
	}
	bills, totals, done := v.(*pbJob).view()
	run["status"], run["message"], run["totals"], run["progress_done"] = "Running", "", totals, done
	if withBills {
		// The screen polls this: the last few made, and every one refused.
		recent := []pbBillOut{}
		for i := min(done, len(bills)) - 1; i >= 0 && len(recent) < 50; i-- {
			if bills[i].State == pbBilled || bills[i].State == pbApproval || bills[i].State == pbFailed {
				recent = append(recent, bills[i])
			}
		}
		run["bills"] = recent
	}
}

// handlePOSBulkBillsRuns - GET /api/v1/pos/bulk-bills: past runs at the
// caller's stores, newest first.
func handlePOSBulkBillsRuns(w http.ResponseWriter, r *http.Request) {
	if !pbAllowed(w, r) {
		return
	}
	tenant := r.Header.Get("Resolved-Tenant-ID")
	access, err := engines.UserStoreAccess(tenant, r.Header.Get("Resolved-User-ID"))
	if err != nil {
		writeAPIErrorGeneric(w, r, http.StatusServiceUnavailable, "Unable to verify your stores - please retry shortly")
		return
	}
	runs, err := engines.ListWorkbookRuns(tenant, engines.PosBulkBillsDoctype, 100)
	if err != nil {
		writeAPIErrorGeneric(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	out := []map[string]interface{}{}
	for _, run := range runs {
		if engines.ValidateUserMayWorkAt(access, swText(run["store"])) != nil {
			continue
		}
		pbLiveRun(run, false)
		delete(run, "bills")
		out = append(out, run)
	}
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"runs": out})
}

// handlePOSBulkBillsRun - GET /api/v1/pos/bulk-bills/{id}
func handlePOSBulkBillsRun(w http.ResponseWriter, r *http.Request) {
	if !pbAllowed(w, r) {
		return
	}
	run, err := engines.GetWorkbookRun(r.Header.Get("Resolved-Tenant-ID"), engines.PosBulkBillsDoctype, r.PathValue("id"))
	if err != nil || !pbMayUse(r, swText(run["store"])) {
		writeAPIErrorGeneric(w, r, http.StatusNotFound, "Bulk billing run not found")
		return
	}
	pbLiveRun(run, true)
	_ = json.NewEncoder(w).Encode(run)
}

// handlePOSBulkBillsStop - POST /api/v1/pos/bulk-bills/{id}/stop: ends the run
// after the bill it is on.
func handlePOSBulkBillsStop(w http.ResponseWriter, r *http.Request) {
	if !pbAllowed(w, r) {
		return
	}
	v, ok := pbRuns.Load(r.PathValue("id"))
	if !ok || v.(*pbJob).c.tenantID != r.Header.Get("Resolved-Tenant-ID") || !pbMayUse(r, v.(*pbJob).store) {
		writeAPIErrorGeneric(w, r, http.StatusNotFound, "This run is not billing now.")
		return
	}
	j := v.(*pbJob)
	j.stopOnce.Do(func() { close(j.stop) })
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "stopping"})
}

// ---------------------------------------------------------------- template

// pbTemplate builds the blank template for one store: its payment types and
// salesmen in drop-downs, and a Template No no other download has.
func pbTemplate(tenant, store string) ([]byte, error) {
	tenders, err := engines.StoreTenders(tenant, store)
	if err != nil {
		return nil, err
	}
	salesmen, mode, err := engines.StoreSalesmen(tenant, store)
	if err != nil {
		return nil, err
	}
	names, first := pbOptions(len(tenders), func(i int) string { return tenders[i].Name }), "Cash"
	if len(tenders) > 0 {
		first = tenders[0].Name
	}
	start := engines.XLSXSheet{Name: "Start Here", ColWidths: []float64{26, 90}, Rows: [][]engines.XLSXCell{
		{swBold("Bulk Billing")},
		{swHeadC("Template No"), swHeadC("Store")},
		{swT(engines.NewDocIDCompact("BB")), swT(store)},
		{},
		{swBold("How it works")},
		{swT("1"), swT(fmt.Sprintf("Fill the Bills sheet: one row per item. Rows with the same Bill No are one bill. Up to %d bills.", pbMaxBills))},
		{swT("2"), swT("Fill the customer, payment, discount and remarks once, on the bill's first row.")},
		{swT("3"), swT("Prices, offers and GST come from Wholeops, as at the till.")},
		{swT("4"), swT("Upload it on POS > Bulk Billing. Every bill is checked first; nothing is billed until you press Bill.")},
		{swT("5"), swT("The same file uploaded again never bills twice. For new bills, download a new template.")},
		{},
		{swT(""), swT("Keep this sheet: the upload needs the Template No and Store above.")},
	}}
	cols := []swCol{
		{Head: "Bill No *", Hint: "yours: 1, 2, 3 ...", Width: 16},
		{Head: "Barcode *", Hint: "or the item code", Width: 20},
		{Head: "Qty", Hint: "blank = 1", Width: 10},
		{Head: "Customer Phone", Hint: "blank = walk-in", Width: 18},
		{Head: "Customer Name", Hint: "only for a new number", Width: 24},
		{Head: "Payment", Hint: "blank = " + first, Width: 16},
		{Head: "Payment Ref", Hint: "card slip or UTR", Width: 20},
		{Head: "Discount", Hint: "on the bill: 50 or 10%", Width: 20},
		{Head: "Remarks", Hint: "printed on the bill", Width: 28},
	}
	if mode != "Off" {
		cols = append(cols, swCol{Head: "Salesman", Hint: "pick from the list", Width: 22})
	}
	bills := swTableSheet(cols, nil)
	bills.Name = "Bills"
	list := func(col int, options []string) {
		if len(options) > 0 {
			bills.Validations = append(bills.Validations, engines.XLSXListValidation{Col: col, FromRow: 2, ToRow: 2 + pbRowsBelow, Options: options})
		}
	}
	list(5, names)
	if mode != "Off" {
		list(9, pbOptions(len(salesmen), func(i int) string { return salesmen[i].Name }))
	}
	example := engines.XLSXSheet{Name: "Example", ColWidths: []float64{16, 20, 10, 18, 24, 16, 20, 20, 28}, Rows: [][]engines.XLSXCell{
		{swBold("Three bills")},
		{swHeadC("Bill No *"), swHeadC("Barcode *"), swHeadC("Qty"), swHeadC("Customer Phone"), swHeadC("Customer Name"), swHeadC("Payment"), swHeadC("Payment Ref"), swHeadC("Discount"), swHeadC("Remarks")},
		{swNum(1), swT("8901234567890"), swNum(2), swT("9876543210"), swT("Anita Rao"), swT(first), swT(""), swT("10%"), swT("Festival")},
		{swNum(1), swT("8901234567891"), swNum(1)},
		{swNum(2), swT("8901234567890"), swNum(1)},
		{swNum(3), swT("8901234567892"), swNum(1), swT(""), swT(""), swT(first), swT(""), swNum(50), swT("Old stock")},
	}}
	return engines.WriteXLSXBook([]engines.XLSXSheet{start, bills, example})
}

// pbOptions is a drop-down's list, or none when it is over the 255 characters
// Excel takes in a cell list, or a name has the comma that separates them.
func pbOptions(n int, name func(int) string) []string {
	out := make([]string, 0, n)
	size := 0
	for i := 0; i < n; i++ {
		s := name(i)
		if strings.Contains(s, ",") {
			return nil
		}
		size += len(s) + 1
		out = append(out, s)
	}
	if size > 250 {
		return nil
	}
	return out
}
