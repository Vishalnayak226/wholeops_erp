// engines: the platform operator's own bills to clients, with payments and receipts.

package engines

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"wholeops_erp/db"
)

// Items 626.1-626.3 (ask 626, the owner: "I want a billing panel only for me.
// I will charge client from that or give receipt. Ex - ERP, cloud cost and AI
// image cost"). A bill is typed like a till bill: a client, charges, amounts,
// save. The client can be one on this ERP or anyone else.
//
// It is the operator's book, not a client's, so it lives in public beside the
// Razorpay subscription invoices (saas_invoice_gst.go) and shares their GST
// rules: the place of supply (IGST Act s.12(2)), the CGST / SGST / IGST split
// (CalculateGST) and the financial year. A bill is a document of its own; it
// never changes a client's access or plan.
//
// GST follows the seller's GSTIN on the day of the bill:
//   - none: the bill is an "Invoice" and carries no tax. Someone who is not
//     registered may not collect GST (CGST Act s.32).
//   - set: a "Tax Invoice" with a SAC and a rate on each line (CGST Rule 46),
//     or a "Bill of Supply" when no line carries tax (Rule 49).
//
// A saved bill is never edited: it is cancelled with a reason, keeping its
// number, and copied to a new one. Bill and receipt numbers come from a
// counter inside the same transaction, so a refused save leaves no gap.

const (
	platformBillPageSize = 50
	platformBillMaxLines = 50
	// platformSubscriptionSeries is nextSaaSInvoiceNo's prefix; a bill series
	// may not reuse it.
	platformSubscriptionSeries = "SA"
)

// PlatformPaymentModes are the ways a client pays. TDS is the tax a business
// client keeps back and deposits for the operator, so it settles the bill too.
var PlatformPaymentModes = []string{"UPI", "Bank transfer", "Cash", "Card", "Cheque", "TDS deducted"}

var (
	platformSeriesPattern = regexp.MustCompile(`^[A-Z0-9]{1,4}$`)
	platformSACPattern    = regexp.MustCompile(`^[0-9]{4,8}$`)
)

// PlatformBillingProfile is the operator's own business as a bill prints it.
type PlatformBillingProfile struct {
	Name          string `json:"name"`
	Address       string `json:"address"`
	State         string `json:"state"`
	GSTIN         string `json:"gstin"`
	PAN           string `json:"pan"`
	Phone         string `json:"phone"`
	Email         string `json:"email"`
	BankName      string `json:"bank_name"`
	BankAccount   string `json:"bank_account"`
	BankIFSC      string `json:"bank_ifsc"`
	UPI           string `json:"upi"`
	Terms         string `json:"terms"`
	BillPrefix    string `json:"bill_prefix"`
	ReceiptPrefix string `json:"receipt_prefix"`
	DueDays       int    `json:"due_days"`
}

// PlatformBillClient is who a bill is for. TenantID is set for a client on
// this ERP.
type PlatformBillClient struct {
	TenantID string `json:"tenant_id"`
	Name     string `json:"name"`
	Address  string `json:"address"`
	State    string `json:"state"`
	GSTIN    string `json:"gstin"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
}

// PlatformBillLine is one charge. Rate is before GST; the amounts are worked
// out here, never taken from the caller.
type PlatformBillLine struct {
	Description string  `json:"description"`
	SAC         string  `json:"sac"`
	Qty         float64 `json:"qty"`
	Rate        float64 `json:"rate"`
	GSTRate     float64 `json:"gst_rate"`
	Amount      float64 `json:"amount"`
	CGST        float64 `json:"cgst"`
	SGST        float64 `json:"sgst"`
	IGST        float64 `json:"igst"`
}

// PlatformPaymentInput is money received against a bill.
type PlatformPaymentInput struct {
	PaidOn    string  `json:"paid_on"`
	Amount    float64 `json:"amount"`
	Mode      string  `json:"mode"`
	Reference string  `json:"reference"`
}

// PlatformBillInput is a bill as the operator types it. Payment is set when
// the client has paid already.
type PlatformBillInput struct {
	BillDate string                `json:"bill_date"`
	DueDate  string                `json:"due_date"`
	Client   PlatformBillClient    `json:"client"`
	Lines    []PlatformBillLine    `json:"lines"`
	Notes    string                `json:"notes"`
	Payment  *PlatformPaymentInput `json:"payment"`
}

// PlatformBillPayment is one receipt.
type PlatformBillPayment struct {
	ID           int64   `json:"id"`
	ReceiptNo    string  `json:"receipt_no"`
	PaidOn       string  `json:"paid_on"`
	Amount       float64 `json:"amount"`
	AmountWords  string  `json:"amount_in_words"`
	Mode         string  `json:"mode"`
	Reference    string  `json:"reference"`
	Status       string  `json:"status"`
	CancelReason string  `json:"cancel_reason"`
}

// PlatformBill is a saved bill. State is what the list shows: Unpaid, Overdue,
// Part paid, Paid or Cancelled.
type PlatformBill struct {
	ID            int64                  `json:"id"`
	BillNo        string                 `json:"bill_no"`
	BillDate      string                 `json:"bill_date"`
	DueDate       string                 `json:"due_date"`
	Title         string                 `json:"title"`
	ClientName    string                 `json:"client_name"`
	Client        PlatformBillClient     `json:"client"`
	Seller        PlatformBillingProfile `json:"seller"`
	Lines         []PlatformBillLine     `json:"lines"`
	PlaceOfSupply string                 `json:"place_of_supply"`
	Interstate    bool                   `json:"interstate"`
	Taxable       float64                `json:"taxable"`
	CGST          float64                `json:"cgst"`
	SGST          float64                `json:"sgst"`
	IGST          float64                `json:"igst"`
	Total         float64                `json:"total"`
	AmountWords   string                 `json:"amount_in_words"`
	Paid          float64                `json:"paid"`
	Balance       float64                `json:"balance"`
	State         string                 `json:"state"`
	Notes         string                 `json:"notes"`
	CancelReason  string                 `json:"cancel_reason"`
	Payments      []PlatformBillPayment  `json:"payments"`
}

// PlatformBillRow is one line of the list.
type PlatformBillRow struct {
	ID         int64   `json:"id"`
	BillNo     string  `json:"bill_no"`
	BillDate   string  `json:"bill_date"`
	DueDate    string  `json:"due_date"`
	ClientName string  `json:"client_name"`
	Total      float64 `json:"total"`
	Balance    float64 `json:"balance"`
	State      string  `json:"state"`
}

// PlatformBillPage is one page of the list. Due is what every matching bill
// still owes, not only this page's.
type PlatformBillPage struct {
	Rows  []PlatformBillRow `json:"rows"`
	Total int               `json:"total"`
	Due   float64           `json:"due"`
}

func platformBillFail(format string, args ...interface{}) error {
	return &ValidationError{Code: "SAAS-1770", Message: fmt.Sprintf(format, args...)}
}

// cleanPlatformText trims a value and refuses one longer than its box.
func cleanPlatformText(label string, v *string, max int) error {
	*v = strings.TrimSpace(*v)
	if utf8.RuneCountInString(*v) > max {
		return platformBillFail("%s is longer than %d characters.", label, max)
	}
	return nil
}

// checkPlatformGSTIN normalises a GSTIN and refuses one that is not real. A
// blank one is fine: an unregistered business has none.
func checkPlatformGSTIN(whose string, gstin *string) error {
	*gstin = strings.ToUpper(strings.TrimSpace(*gstin))
	if *gstin == "" {
		return nil
	}
	if !gstinPattern.MatchString(*gstin) || !ValidGSTINChecksum(*gstin) || StateCodeFromGSTIN(*gstin) == "" {
		return platformBillFail("%s GSTIN %s is not valid. Check it, or leave it blank.", whose, *gstin)
	}
	return nil
}

// checkPlatformState keeps the state's full name. A GSTIN carries its own
// state, so it decides.
func checkPlatformState(whose string, state *string, gstin string) error {
	if c := StateCodeFromGSTIN(gstin); c != "" {
		*state = indianStateNames[c]
		return nil
	}
	*state = strings.TrimSpace(*state)
	if *state == "" {
		return nil
	}
	c := StateCodeFromName(*state)
	if c == "" {
		return platformBillFail("%s State %q is not an Indian state.", whose, *state)
	}
	*state = indianStateNames[c]
	return nil
}

// GetPlatformBillingProfile reads the operator's details, with the number
// series filled in before they are first saved.
func GetPlatformBillingProfile() (PlatformBillingProfile, error) {
	return readPlatformBillingProfile(db.DB)
}

func readPlatformBillingProfile(q interface {
	QueryRow(string, ...interface{}) *sql.Row
}) (PlatformBillingProfile, error) {
	var p PlatformBillingProfile
	var raw []byte
	err := q.QueryRow(`SELECT data FROM public.platform_billing_profile WHERE id = 1`).Scan(&raw)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return p, err
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &p); err != nil {
			return p, err
		}
	}
	if p.BillPrefix == "" {
		p.BillPrefix = "INV"
	}
	if p.ReceiptPrefix == "" {
		p.ReceiptPrefix = "RCT"
	}
	return p, nil
}

// SavePlatformBillingProfile checks and keeps the operator's details. Bills
// already saved keep the details they were made with.
func SavePlatformBillingProfile(p PlatformBillingProfile, actorTenant, actor string) (PlatformBillingProfile, error) {
	for _, f := range []struct {
		label string
		v     *string
		max   int
	}{
		{"Business name", &p.Name, 200}, {"Address", &p.Address, 500}, {"Phone", &p.Phone, 40}, {"Email", &p.Email, 200},
		{"Bank", &p.BankName, 100}, {"Account no.", &p.BankAccount, 40}, {"UPI ID", &p.UPI, 100}, {"Terms", &p.Terms, 500},
	} {
		if err := cleanPlatformText(f.label, f.v, f.max); err != nil {
			return p, err
		}
	}
	if p.Name == "" {
		return p, platformBillFail("Enter your business name.")
	}
	if err := checkPlatformGSTIN("Your", &p.GSTIN); err != nil {
		return p, err
	}
	if err := checkPlatformState("Your", &p.State, p.GSTIN); err != nil {
		return p, err
	}
	p.PAN = strings.ToUpper(strings.TrimSpace(p.PAN))
	if p.PAN != "" && !panPattern.MatchString(p.PAN) {
		return p, platformBillFail("PAN %s is not valid. It is 5 letters, 4 digits and a letter.", p.PAN)
	}
	p.BankIFSC = strings.ToUpper(strings.TrimSpace(p.BankIFSC))
	if p.BankIFSC != "" && !ifscPattern.MatchString(p.BankIFSC) {
		return p, platformBillFail("IFSC %s is not valid.", p.BankIFSC)
	}
	if p.Email != "" && !emailPattern.MatchString(p.Email) {
		return p, platformBillFail("Email %s is not valid.", p.Email)
	}
	p.BillPrefix = strings.ToUpper(strings.TrimSpace(p.BillPrefix))
	p.ReceiptPrefix = strings.ToUpper(strings.TrimSpace(p.ReceiptPrefix))
	if p.BillPrefix == "" {
		p.BillPrefix = "INV"
	}
	if p.ReceiptPrefix == "" {
		p.ReceiptPrefix = "RCT"
	}
	if !platformSeriesPattern.MatchString(p.BillPrefix) || !platformSeriesPattern.MatchString(p.ReceiptPrefix) {
		return p, platformBillFail("A number prefix is 1 to 4 letters or digits.")
	}
	if p.BillPrefix == p.ReceiptPrefix {
		return p, platformBillFail("Bills and receipts need different prefixes.")
	}
	if p.BillPrefix == platformSubscriptionSeries || p.ReceiptPrefix == platformSubscriptionSeries {
		return p, platformBillFail("%s is the subscription invoices' prefix. Pick another.", platformSubscriptionSeries)
	}
	if p.DueDays < 0 || p.DueDays > 365 {
		return p, platformBillFail("Due days is 0 to 365.")
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return p, err
	}
	if _, err := db.DB.Exec(`INSERT INTO public.platform_billing_profile (id, data, updated_by, updated_at) VALUES (1, $1, $2, now())
		ON CONFLICT (id) DO UPDATE SET data = EXCLUDED.data, updated_by = EXCLUDED.updated_by, updated_at = now()`, string(raw), actor); err != nil {
		return p, err
	}
	LogAuditEvent(actorTenant, actor, "CLIENT_BILLING", "DETAILS_SAVED", "Own billing details saved")
	return p, nil
}

// PlatformBillClients is what the client box suggests: everyone billed before,
// with the details of their last bill, then the ERP's other clients.
func PlatformBillClients() ([]PlatformBillClient, error) {
	rows, err := db.DB.Query(`SELECT DISTINCT ON (lower(client_name)) client FROM public.platform_bills ORDER BY lower(client_name), id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PlatformBillClient{}
	billed := map[string]bool{}
	for rows.Next() {
		var raw []byte
		var c PlatformBillClient
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, &c); err != nil {
			return nil, err
		}
		out = append(out, c)
		billed["tenant:"+c.TenantID] = true
		billed["name:"+strings.ToLower(c.Name)] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	tenants, err := PlatformTenants()
	if err != nil {
		return nil, err
	}
	for _, t := range tenants {
		if IsPlatformTenant(t.TenantID) || t.Status == "purged" || billed["tenant:"+t.TenantID] || billed["name:"+strings.ToLower(t.Name)] {
			continue
		}
		out = append(out, PlatformBillClient{TenantID: t.TenantID, Name: t.Name})
	}
	return out, nil
}

// PlatformBillClientDetails fills a client on this ERP from its own Legal
// Entity, the same details its subscription invoice prints.
func PlatformBillClientDetails(tenantID string) PlatformBillClient {
	p := saasRecipient(tenantID)
	return PlatformBillClient{TenantID: tenantID, Name: p.Name, Address: p.Address, GSTIN: p.GSTIN, State: indianStateNames[p.State]}
}

// platformBillDate reads a date box; blank is today.
func platformBillDate(label, v string) (time.Time, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		v = BusinessToday()
	}
	t, err := time.ParseInLocation("2006-01-02", v, istZone)
	if err != nil {
		return t, platformBillFail("%s is not a valid date.", label)
	}
	return t, nil
}

func platformPastDate(label, v string) (time.Time, error) {
	t, err := platformBillDate(label, v)
	if err == nil && t.Format("2006-01-02") > BusinessToday() {
		return t, platformBillFail("%s cannot be in the future.", label)
	}
	return t, err
}

// nextPlatformNo takes the next number of a series, such as INV/26-27/0001. At
// most 16 characters (CGST Rule 46) up to 99,999 bills in a year.
func nextPlatformNo(tx *sql.Tx, series string, on time.Time) (string, error) {
	fy := indianFiscalYear(on)
	var n int64
	if err := tx.QueryRow(`INSERT INTO public.platform_bill_counters (series, fiscal_year, last_no) VALUES ($1, $2, 1)
		ON CONFLICT (series, fiscal_year) DO UPDATE SET last_no = public.platform_bill_counters.last_no + 1 RETURNING last_no`, series, fy).Scan(&n); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s/%s/%04d", series, fy[2:], n), nil
}

// platformBillCalc is a bill's money, in paise.
type platformBillCalc struct {
	title, pos              string
	interstate              bool
	taxable, cgst, sgst, ig int64
}

func (c platformBillCalc) total() int64 { return c.taxable + c.cgst + c.sgst + c.ig }

// computePlatformBill checks the lines, works out each amount and its GST, and
// writes them back on the lines.
func computePlatformBill(seller PlatformBillingProfile, client PlatformBillClient, lines []PlatformBillLine) (platformBillCalc, error) {
	c := platformBillCalc{title: "Invoice"}
	registered := seller.GSTIN != ""
	if registered {
		sellerState := StateCodeFromGSTIN(seller.GSTIN)
		c.pos = saasPlaceOfSupply(saasParty{State: sellerState}, saasParty{GSTIN: client.GSTIN, State: StateCodeFromName(client.State)})
		c.interstate = c.pos != sellerState
	}
	if len(lines) == 0 {
		return c, platformBillFail("Add at least one charge.")
	}
	if len(lines) > platformBillMaxLines {
		return c, platformBillFail("A bill holds up to %d charges.", platformBillMaxLines)
	}
	for i := range lines {
		l := &lines[i]
		n := i + 1
		if err := cleanPlatformText(fmt.Sprintf("Charge %d", n), &l.Description, 300); err != nil {
			return c, err
		}
		l.SAC = strings.TrimSpace(l.SAC)
		switch {
		case l.Description == "":
			return c, platformBillFail("Charge %d needs a description.", n)
		case !(l.Qty > 0) || l.Qty > 1e6:
			return c, platformBillFail("Charge %d needs a quantity above 0.", n)
		case !(l.Rate >= 0) || l.Rate > 1e9:
			return c, platformBillFail("Charge %d needs an amount of 0 or more.", n)
		}
		l.Qty, l.Rate = math.Round(l.Qty*1000)/1000, round2(l.Rate)
		if l.Qty == 0 {
			return c, platformBillFail("Charge %d needs a quantity above 0.", n)
		}
		l.CGST, l.SGST, l.IGST = 0, 0, 0
		if !registered {
			l.SAC, l.GSTRate = "", 0
		} else {
			if !platformSACPattern.MatchString(l.SAC) {
				return c, platformBillFail("Charge %d needs a SAC of 4 to 8 digits.", n)
			}
			if !(l.GSTRate >= 0) || l.GSTRate > 40 {
				return c, platformBillFail("Charge %d has a GST rate that is not 0 to 40.", n)
			}
		}
		bd, err := CalculateGST(round2(l.Qty*l.Rate), l.GSTRate, c.interstate)
		if err != nil {
			return c, platformBillFail("Charge %d: %s", n, err.Error())
		}
		l.Amount, l.CGST, l.SGST, l.IGST = bd.TaxableAmount, bd.CGST, bd.SGST, bd.IGST
		c.taxable += paiseOf(l.Amount)
		c.cgst += paiseOf(l.CGST)
		c.sgst += paiseOf(l.SGST)
		c.ig += paiseOf(l.IGST)
	}
	if c.taxable <= 0 {
		return c, platformBillFail("Type an amount.")
	}
	if registered {
		c.title = "Tax Invoice"
		if c.total() == c.taxable {
			c.title = "Bill of Supply"
		}
	}
	return c, nil
}

// CreatePlatformBill saves a bill and, when the client has paid, its receipt.
func CreatePlatformBill(in PlatformBillInput, actorTenant, actor string) (*PlatformBill, error) {
	billDate, err := platformPastDate("Bill date", in.BillDate)
	if err != nil {
		return nil, err
	}
	c := &in.Client
	for _, f := range []struct {
		label string
		v     *string
		max   int
	}{
		{"Client", &c.Name, 200}, {"Address", &c.Address, 500}, {"Phone", &c.Phone, 40}, {"Email", &c.Email, 200},
		{"Notes", &in.Notes, 500}, {"Client", &c.TenantID, 100},
	} {
		if err := cleanPlatformText(f.label, f.v, f.max); err != nil {
			return nil, err
		}
	}
	if c.Name == "" {
		return nil, platformBillFail("Type the client's name.")
	}
	if c.Email != "" && !emailPattern.MatchString(c.Email) {
		return nil, platformBillFail("Email %s is not valid.", c.Email)
	}
	if err := checkPlatformGSTIN("The client's", &c.GSTIN); err != nil {
		return nil, err
	}
	if err := checkPlatformState("The client's", &c.State, c.GSTIN); err != nil {
		return nil, err
	}

	tx, err := db.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	seller, err := readPlatformBillingProfile(tx)
	if err != nil {
		return nil, err
	}
	if seller.Name == "" {
		return nil, platformBillFail("Add your business name in My billing details first.")
	}
	calc, err := computePlatformBill(seller, *c, in.Lines)
	if err != nil {
		return nil, err
	}
	var due interface{}
	if strings.TrimSpace(in.DueDate) != "" {
		d, err := platformBillDate("Due date", in.DueDate)
		if err != nil {
			return nil, err
		}
		if d.Before(billDate) {
			return nil, platformBillFail("The due date is before the bill date.")
		}
		due = d.Format("2006-01-02")
	}
	sellerJSON, err := json.Marshal(seller)
	if err != nil {
		return nil, err
	}
	clientJSON, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	linesJSON, err := json.Marshal(in.Lines)
	if err != nil {
		return nil, err
	}
	billNo, err := nextPlatformNo(tx, seller.BillPrefix, billDate)
	if err != nil {
		return nil, err
	}
	var id int64
	if err := tx.QueryRow(`INSERT INTO public.platform_bills (bill_no, bill_date, due_date, title, tenant_id, client_name, client, seller, lines,
			place_of_supply, interstate, taxable_paise, cgst_paise, sgst_paise, igst_paise, total_paise, notes, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18) RETURNING id`,
		billNo, billDate.Format("2006-01-02"), due, calc.title, c.TenantID, c.Name, string(clientJSON), string(sellerJSON), string(linesJSON),
		calc.pos, calc.interstate, calc.taxable, calc.cgst, calc.sgst, calc.ig, calc.total(), in.Notes, actor).Scan(&id); err != nil {
		return nil, err
	}
	receiptNo := ""
	if in.Payment != nil {
		if receiptNo, err = addPlatformPaymentTx(tx, id, calc.total(), *in.Payment, actor); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	detail := fmt.Sprintf("%s to %s for %s", billNo, c.Name, FormatIndianCurrency(float64(calc.total())/100))
	if receiptNo != "" {
		detail += ", receipt " + receiptNo
	}
	LogAuditEvent(actorTenant, actor, "CLIENT_BILLING", "BILL_SAVED", detail)
	return GetPlatformBill(id)
}

// addPlatformPaymentTx writes one receipt for up to the balance.
func addPlatformPaymentTx(tx *sql.Tx, billID, balance int64, p PlatformPaymentInput, actor string) (string, error) {
	paidOn, err := platformPastDate("Payment date", p.PaidOn)
	if err != nil {
		return "", err
	}
	if err := cleanPlatformText("Reference", &p.Reference, 100); err != nil {
		return "", err
	}
	known := false
	for _, m := range PlatformPaymentModes {
		known = known || m == p.Mode
	}
	if !known {
		return "", platformBillFail("Pick how the client paid.")
	}
	if !(p.Amount > 0) || p.Amount > 1e11 || paiseOf(p.Amount) <= 0 {
		return "", platformBillFail("Type the amount received.")
	}
	amount := paiseOf(p.Amount)
	if amount > balance {
		return "", platformBillFail("Only %s is due on this bill.", FormatIndianCurrency(float64(balance)/100))
	}
	seller, err := readPlatformBillingProfile(tx)
	if err != nil {
		return "", err
	}
	no, err := nextPlatformNo(tx, seller.ReceiptPrefix, paidOn)
	if err != nil {
		return "", err
	}
	_, err = tx.Exec(`INSERT INTO public.platform_bill_payments (receipt_no, bill_id, paid_on, amount_paise, mode, reference, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`, no, billID, paidOn.Format("2006-01-02"), amount, p.Mode, p.Reference, actor)
	return no, err
}

// lockPlatformBill locks a live bill and returns its number and what it still
// owes. The lock makes two payments at once take turns.
func lockPlatformBill(tx *sql.Tx, id int64) (billNo string, balance int64, err error) {
	var status string
	var total, paid int64
	err = tx.QueryRow(`SELECT bill_no, status, total_paise FROM public.platform_bills WHERE id = $1 FOR UPDATE`, id).Scan(&billNo, &status, &total)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, platformBillFail("That bill does not exist.")
	}
	if err != nil {
		return "", 0, err
	}
	if status != "issued" {
		return "", 0, platformBillFail("%s is cancelled.", billNo)
	}
	if err = tx.QueryRow(`SELECT COALESCE(SUM(amount_paise), 0) FROM public.platform_bill_payments WHERE bill_id = $1 AND status = 'received'`, id).Scan(&paid); err != nil {
		return "", 0, err
	}
	return billNo, total - paid, nil
}

// AddPlatformBillPayment records money received and gives it a receipt number.
func AddPlatformBillPayment(billID int64, p PlatformPaymentInput, actorTenant, actor string) (*PlatformBill, error) {
	tx, err := db.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	billNo, balance, err := lockPlatformBill(tx, billID)
	if err != nil {
		return nil, err
	}
	if balance <= 0 {
		return nil, platformBillFail("%s is paid in full.", billNo)
	}
	no, err := addPlatformPaymentTx(tx, billID, balance, p, actor)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	LogAuditEvent(actorTenant, actor, "CLIENT_BILLING", "RECEIPT_SAVED", fmt.Sprintf("%s for %s, %s by %s", no, billNo, FormatIndianCurrency(p.Amount), p.Mode))
	return GetPlatformBill(billID)
}

func platformCancelReason(reason string) (string, error) {
	if err := cleanPlatformText("Reason", &reason, 300); err != nil {
		return "", err
	}
	if reason == "" {
		return "", platformBillFail("Say why it is cancelled.")
	}
	return reason, nil
}

// CancelPlatformBill cancels a bill and its receipts. The numbers stay used.
func CancelPlatformBill(billID int64, reason, actorTenant, actor string) (*PlatformBill, error) {
	reason, err := platformCancelReason(reason)
	if err != nil {
		return nil, err
	}
	tx, err := db.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	billNo, _, err := lockPlatformBill(tx, billID)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(`UPDATE public.platform_bill_payments SET status = 'cancelled', cancel_reason = $2, cancelled_by = $3, cancelled_at = now()
		WHERE bill_id = $1 AND status = 'received'`, billID, "Bill cancelled: "+reason, actor); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(`UPDATE public.platform_bills SET status = 'cancelled', cancel_reason = $2, cancelled_by = $3, cancelled_at = now() WHERE id = $1`,
		billID, reason, actor); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	LogAuditEvent(actorTenant, actor, "CLIENT_BILLING", "BILL_CANCELLED", billNo+": "+reason)
	return GetPlatformBill(billID)
}

// CancelPlatformBillPayment takes back one receipt, so its amount is due again.
func CancelPlatformBillPayment(paymentID int64, reason, actorTenant, actor string) (*PlatformBill, error) {
	reason, err := platformCancelReason(reason)
	if err != nil {
		return nil, err
	}
	tx, err := db.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var billID int64
	var receiptNo string
	err = tx.QueryRow(`SELECT bill_id, receipt_no FROM public.platform_bill_payments WHERE id = $1`, paymentID).Scan(&billID, &receiptNo)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, platformBillFail("That receipt does not exist.")
	}
	if err != nil {
		return nil, err
	}
	if _, _, err := lockPlatformBill(tx, billID); err != nil {
		return nil, err
	}
	res, err := tx.Exec(`UPDATE public.platform_bill_payments SET status = 'cancelled', cancel_reason = $2, cancelled_by = $3, cancelled_at = now()
		WHERE id = $1 AND status = 'received'`, paymentID, reason, actor)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, platformBillFail("%s is already cancelled.", receiptNo)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	LogAuditEvent(actorTenant, actor, "CLIENT_BILLING", "RECEIPT_CANCELLED", receiptNo+": "+reason)
	return GetPlatformBill(billID)
}

// platformBillState is the one word the list and the bill show.
func platformBillState(status, dueDate string, total, paid int64) string {
	switch {
	case status == "cancelled":
		return "Cancelled"
	case paid >= total:
		return "Paid"
	case dueDate != "" && dueDate < BusinessToday():
		return "Overdue"
	case paid > 0:
		return "Part paid"
	}
	return "Unpaid"
}

// GetPlatformBill reads one bill with its receipts, oldest first.
func GetPlatformBill(id int64) (*PlatformBill, error) {
	var b PlatformBill
	var status, posCode string
	var client, seller, lines []byte
	var taxable, cgst, sgst, igst, total, paid int64
	err := db.DB.QueryRow(`SELECT id, bill_no, to_char(bill_date, 'YYYY-MM-DD'), COALESCE(to_char(due_date, 'YYYY-MM-DD'), ''), title, client_name, client, seller, lines,
			place_of_supply, interstate, taxable_paise, cgst_paise, sgst_paise, igst_paise, total_paise, notes, status, cancel_reason
		  FROM public.platform_bills WHERE id = $1`, id).
		Scan(&b.ID, &b.BillNo, &b.BillDate, &b.DueDate, &b.Title, &b.ClientName, &client, &seller, &lines,
			&posCode, &b.Interstate, &taxable, &cgst, &sgst, &igst, &total, &b.Notes, &status, &b.CancelReason)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, platformBillFail("That bill does not exist.")
	}
	if err != nil {
		return nil, err
	}
	for _, part := range []struct {
		raw []byte
		to  interface{}
	}{{client, &b.Client}, {seller, &b.Seller}, {lines, &b.Lines}} {
		if err := json.Unmarshal(part.raw, part.to); err != nil {
			return nil, err
		}
	}
	if posCode != "" {
		b.PlaceOfSupply = StateLabel(posCode)
	}
	rows, err := db.DB.Query(`SELECT id, receipt_no, to_char(paid_on, 'YYYY-MM-DD'), amount_paise, mode, reference, status, cancel_reason
		FROM public.platform_bill_payments WHERE bill_id = $1 ORDER BY id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	b.Payments = []PlatformBillPayment{}
	for rows.Next() {
		var p PlatformBillPayment
		var amount int64
		if err := rows.Scan(&p.ID, &p.ReceiptNo, &p.PaidOn, &amount, &p.Mode, &p.Reference, &p.Status, &p.CancelReason); err != nil {
			return nil, err
		}
		p.Amount = float64(amount) / 100
		p.AmountWords = AmountInWords(p.Amount)
		if p.Status == "received" {
			paid += amount
		}
		b.Payments = append(b.Payments, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	b.Taxable, b.CGST, b.SGST, b.IGST, b.Total = float64(taxable)/100, float64(cgst)/100, float64(sgst)/100, float64(igst)/100, float64(total)/100
	b.AmountWords = AmountInWords(b.Total)
	b.Paid = float64(paid) / 100
	if status == "issued" {
		b.Balance = float64(total-paid) / 100
	}
	b.State = platformBillState(status, b.DueDate, total, paid)
	return &b, nil
}

// ListPlatformBills is the list, newest first. view is "", "due", "paid" or
// "cancelled"; search matches the bill number or the client.
func ListPlatformBills(view, search string, offset int) (*PlatformBillPage, error) {
	if offset < 0 {
		offset = 0
	}
	like := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(strings.ToLower(strings.TrimSpace(search))) + "%"
	rows, err := db.DB.Query(`WITH b AS (
			SELECT b.id, b.bill_no, b.bill_date, b.due_date, b.client_name, b.status, b.total_paise,
				COALESCE((SELECT SUM(p.amount_paise) FROM public.platform_bill_payments p WHERE p.bill_id = b.id AND p.status = 'received'), 0)::bigint AS paid
			  FROM public.platform_bills b
			 WHERE lower(b.bill_no) LIKE $1 OR lower(b.client_name) LIKE $1),
		m AS (SELECT * FROM b WHERE $2 = ''
			OR ($2 = 'due' AND status = 'issued' AND paid < total_paise)
			OR ($2 = 'paid' AND status = 'issued' AND paid >= total_paise)
			OR ($2 = 'cancelled' AND status = 'cancelled')),
		s AS (SELECT count(*) AS n, COALESCE(SUM(total_paise - paid) FILTER (WHERE status = 'issued'), 0)::bigint AS due FROM m)
		SELECT s.n, s.due, m.id, m.bill_no, to_char(m.bill_date, 'YYYY-MM-DD'), COALESCE(to_char(m.due_date, 'YYYY-MM-DD'), ''), m.client_name, m.status, m.total_paise, m.paid
		  FROM s LEFT JOIN (SELECT * FROM m ORDER BY id DESC LIMIT $3 OFFSET $4) m ON TRUE ORDER BY m.id DESC`,
		like, view, platformBillPageSize, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	page := &PlatformBillPage{Rows: []PlatformBillRow{}}
	for rows.Next() {
		var due int64
		var id, total, paid sql.NullInt64
		var no, day, dueDay, name, status sql.NullString
		if err := rows.Scan(&page.Total, &due, &id, &no, &day, &dueDay, &name, &status, &total, &paid); err != nil {
			return nil, err
		}
		page.Due = float64(due) / 100
		if !id.Valid {
			continue
		}
		r := PlatformBillRow{ID: id.Int64, BillNo: no.String, BillDate: day.String, DueDate: dueDay.String, ClientName: name.String,
			Total: float64(total.Int64) / 100, State: platformBillState(status.String, dueDay.String, total.Int64, paid.Int64)}
		if status.String == "issued" {
			r.Balance = float64(total.Int64-paid.Int64) / 100
		}
		page.Rows = append(page.Rows, r)
	}
	return page, rows.Err()
}
