package engines

import (
	"strings"
	"testing"

	"wholeops_erp/db"
)

// refusedWith is the code of a refusal, "" when there is none.
func refusedWith(err error) string {
	if ve, ok := err.(*ValidationError); ok {
		return ve.Code
	}
	return ""
}

func (e *crmTestEnv) referralCodes() int {
	e.t.Helper()
	return e.count(`SELECT COUNT(*) FROM {s}.crm_referral_codes`)
}

// 683.1, 683.2: one click gives a customer their one code, from the customer
// or from their bill; a walk-in, an erased record and a bill with no customer
// are refused, and nothing is written for them.
func TestReferralCodeFromACustomerOrABill(t *testing.T) {
	e := newCRMTestEnv(t)
	cust, phone := e.customer("Isha Bose", nil)
	bill := e.bill(cust, 900, 2, 1)

	byBill, err := GiveReferralCode(e.tenantID, "Admin", "", "b-"+strings.ToLower(bill))
	if err != nil {
		t.Fatalf("by bill number: %v", err)
	}
	if byBill.CustomerID != cust || byBill.Bill != "B-"+bill || !strings.HasPrefix(byBill.Code, "R") || byBill.Phone != phone {
		t.Fatalf("by bill number: %+v", byBill)
	}
	if byBill.Line != "Refer a friend: "+byBill.Code {
		t.Fatalf("the line the till prints: %q", byBill.Line)
	}
	for name, ask := range map[string][2]string{"cart number": {"", bill}, "customer": {cust, ""}} {
		again, err := GiveReferralCode(e.tenantID, "Admin", ask[0], ask[1])
		if err != nil || again.Code != byBill.Code {
			t.Fatalf("by %s: %+v %v, want the same code %s", name, again, err, byBill.Code)
		}
	}
	if old, err := CRMReferralCode(e.tenantID, cust); err != nil || old != byBill.Code {
		t.Fatalf("Customer 360 shows %q %v", old, err)
	}

	walkIn, _ := e.customer("Walk-in", map[string]interface{}{"walk_in": "Yes"})
	erased, _ := e.customer("Gone", map[string]interface{}{"anonymized_at": "2026-01-01"})
	for name, c := range map[string]struct{ customer, bill, code string }{
		"walk-in":               {walkIn, "", CRMCodeReferral},
		"walk-in's bill":        {"", e.bill(walkIn, 100, 1, 1), CRMCodeReferral},
		"erased":                {erased, "", CRMCodeErased},
		"bill with no name":     {"", e.bill("", 100, 1, 1), CRMCodeReferral},
		"nothing chosen":        {"", " ", CRMCodeReferral},
		"no such bill":          {"", "B-NONE", ""},
		"no such customer":      {"CUS-NONE", "", ""},
		"a bill not yet a bill": {"", e.unpaidBill(cust), ""},
	} {
		_, err := GiveReferralCode(e.tenantID, "Admin", c.customer, c.bill)
		if err == nil || (c.code != "" && refusedWith(err) != c.code) {
			t.Errorf("%s: %v, want a refusal %s", name, err, c.code)
		}
	}
	if n := e.referralCodes(); n != 1 {
		t.Fatalf("%d codes were made, want the one", n)
	}
}

// unpaidBill is a cart still at the till.
func (e *crmTestEnv) unpaidBill(customerID string) string {
	id := e.bill(customerID, 100, 0, 1)
	e.exec(`UPDATE {s}.documents SET status = 'Draft', updated_by = 'test' WHERE id = $1`, id)
	return id
}

// 683.1: the Codes page finds by bill, code, name or mobile, with or without
// a code; the bulk run gives only what is missing, to real customers only.
func TestReferralCodesPageAndBulk(t *testing.T) {
	e := newCRMTestEnv(t)
	a, phoneA := e.customer("Asha Rao", nil)
	b, _ := e.customer("Bina Shah", nil)
	walkIn, _ := e.customer("Walk-in", map[string]interface{}{"walk_in": "Yes"})
	e.customer("Gone", map[string]interface{}{"anonymized_at": "2026-01-01"})
	bill := e.bill(a, 500, 1, 1)
	blankBill := e.bill("", 500, 1, 1)
	find := func(q string) *ReferralCodeList {
		t.Helper()
		l, err := ListReferralCodes(e.tenantID, "Admin", q, 1, 50)
		if err != nil {
			t.Fatalf("find %q: %v", q, err)
		}
		return l
	}
	if l := find(""); l.Total != 0 || len(l.Rows) != 0 {
		t.Fatalf("no codes yet, listed %+v", l)
	}
	for _, q := range []string{"B-" + bill, bill, "asha", phoneA} {
		l := find(q)
		if len(l.Rows) != 1 || l.Rows[0].CustomerID != a || l.Rows[0].Code != "" {
			t.Fatalf("find %q: %+v", q, l.Rows)
		}
	}
	if n := e.referralCodes(); n != 0 {
		t.Fatalf("looking made %d codes", n)
	}
	if l := find("B-" + blankBill); len(l.Rows) != 0 || l.Note != "Bill B-"+blankBill+" has no customer." {
		t.Fatalf("a bill with no customer: %+v %q", l.Rows, l.Note)
	}

	code, err := CRMReferralCode(e.tenantID, a)
	if err != nil {
		t.Fatal(err)
	}
	if l := find(strings.ToLower(code)); len(l.Rows) != 1 || l.Rows[0].CustomerID != a || l.Rows[0].Code != code {
		t.Fatalf("find by code: %+v", l.Rows)
	}

	seg, err := SaveCRMSegment(e.tenantID, "", "Has a bill", "", CRMSegmentGroup{Op: "and", Rules: []CRMSegmentRule{{Field: "consent", Value: "SMS"}}}, "test")
	if err != nil {
		t.Fatal(err)
	}
	if made, err := MakeReferralCodes(e.tenantID, seg.ID); err != nil || made != 0 {
		t.Fatalf("a group with nobody in it made %d codes, %v", made, err)
	}
	if made, err := MakeReferralCodes(e.tenantID, ""); err != nil || made != 1 {
		t.Fatalf("the bulk run made %d codes, %v; want Bina's only", made, err)
	}
	if made, err := MakeReferralCodes(e.tenantID, ""); err != nil || made != 0 {
		t.Fatalf("a second run made %d codes, %v", made, err)
	}
	if n := e.count(`SELECT COUNT(*) FROM {s}.crm_referral_codes WHERE customer_id = $1`, walkIn); n != 0 {
		t.Fatal("the walk-in got a code")
	}
	if again, _ := CRMReferralCode(e.tenantID, a); again != code {
		t.Fatalf("the bulk run changed a code: %s became %s", code, again)
	}
	l := find("")
	if l.Total != 2 || len(l.Rows) != 2 {
		t.Fatalf("the list: %+v", l)
	}
	// An erased customer's code leaves the list and the bill.
	if err := AnonymizeCustomer(e.tenantID, b, "test", "asked"); err != nil {
		t.Fatal(err)
	}
	if l := find(""); l.Total != 1 {
		t.Fatalf("an erased customer is still listed: %+v", l.Rows)
	}
	if line := BillReferralLine(e.tenantID, b); line != "" {
		t.Fatalf("an erased customer's code still prints: %q", line)
	}
}

// 683.3: a code made after the first print shows on the next copy, in every
// layout; the setting hides it or gives every buyer one.
func TestReferralCodeOnTheNextBillCopy(t *testing.T) {
	e := newCRMTestEnv(t)
	insert := func(id, doctype string, data map[string]interface{}) {
		t.Helper()
		e.exec(`INSERT INTO {s}.documents (id, doctype, data, status, created_by) VALUES ($1, $2, $3, 'Active', 'test')`, id, doctype, crmJSON(data))
	}
	insert("ST-T", "Location", map[string]interface{}{"code": "ST-T", "name": "Test Shop", "type": "Store"})
	insert("SKU-T", "Item", map[string]interface{}{"code": "SKU-T", "name": "Test Ring", "hsn_code": "7117", "gst_rate": 3})
	cust, _ := e.customer("Isha Bose", nil)
	bill := e.bill(cust, 900, 0, 1)
	printed := func() string {
		t.Helper()
		fresh, err := BuildPrintDocument(e.tenantID, PrintTxnPOSTaxInvoice, bill, "", false)
		if err != nil {
			t.Fatalf("build: %v", err)
		}
		d, err := IssuedPrint(e.tenantID, fresh, "test")
		if err != nil {
			t.Fatalf("issue: %v", err)
		}
		return strField(d.Fields, "next_coupon")
	}
	receipt := func(language string) string {
		t.Helper()
		p, err := BuildReceiptPayload(e.tenantID, bill, AgentPrinter{Language: language, WidthMM: "80"})
		if err != nil {
			t.Fatalf("receipt %s: %v", language, err)
		}
		var all string
		for _, i := range p.Items {
			all += i.Data
		}
		return all
	}
	if got := printed(); got != "" {
		t.Fatalf("no code yet, printed %q", got)
	}
	if err := RecordDocumentPrint(e.tenantID, "test", DocumentPrint{Txn: PrintTxnPOSTaxInvoice, Doctype: "POSCart", DocID: bill, Number: "B-" + bill, Action: PrintActionPrint}); err != nil {
		t.Fatalf("record the first print: %v", err)
	}
	if n := e.count(`SELECT COUNT(*) FROM {s}.print_snapshots WHERE doc_id = $1`, bill); n != 1 {
		t.Fatalf("the bill was not frozen (%d copies)", n)
	}
	if n := e.referralCodes(); n != 0 {
		t.Fatal("printing made a code")
	}

	row, err := GiveReferralCode(e.tenantID, "Admin", "", bill)
	if err != nil {
		t.Fatal(err)
	}
	want := "Refer a friend: " + row.Code
	if got := printed(); got != want {
		t.Fatalf("the next copy prints %q, want %q", got, want)
	}
	for _, language := range []string{"ESC-POS", ""} {
		if body := receipt(language); !strings.Contains(body, want) {
			t.Errorf("receipt %q leaves the code off:\n%s", language, body)
		}
	}
	e.set(SettingReferralOnBill, referralOnBillOff)
	if got := printed(); got != "" {
		t.Fatalf("switched off, yet printed %q", got)
	}
	if body := receipt("ESC-POS"); strings.Contains(body, row.Code) {
		t.Fatal("switched off, yet on the receipt")
	}

	// Every customer: the paid sale makes the code; a walk-in has none.
	other, _ := e.customer("Jai Bose", nil)
	walkIn, _ := e.customer("Walk-in", map[string]interface{}{"walk_in": "Yes"})
	e.set(SettingReferralOnBill, referralOnBillHas)
	giveReferralCodeAfterSale(e.tenantID, other)
	if line := BillReferralLine(e.tenantID, other); line != "" {
		t.Fatalf("'when the customer has one' made one: %q", line)
	}
	e.set(SettingReferralOnBill, referralOnBillEvery)
	giveReferralCodeAfterSale(e.tenantID, other)
	giveReferralCodeAfterSale(e.tenantID, walkIn)
	giveReferralCodeAfterSale(e.tenantID, "")
	if line := BillReferralLine(e.tenantID, other); !strings.HasPrefix(line, "Refer a friend: R") {
		t.Fatalf("'every customer' printed %q", line)
	}
	if n := e.referralCodes(); n != 2 {
		t.Fatalf("%d codes, want two", n)
	}
	// Both lines: the coupon the bill earned, then the code.
	if text := billNextVisitText(e.tenantID, map[string]interface{}{"customer_id": other}); strings.Contains(text, "\n") {
		t.Fatalf("a bill with no coupon prints two lines: %q", text)
	}
}

// 683.4: Send makes one campaign a channel, checks every channel first, is
// refused twice over, waits for approval, and each message carries a code -
// made as it goes for a customer who had none.
func TestSendReferralCodes(t *testing.T) {
	e := newCRMTestEnv(t)
	e.strictOwners("maker", "checker")
	e.mockSender(CRMChannelSMS, "accept")
	e.template(CRMChannelSMS, CRMPurposeMarketing, "Hi, 10% off this weekend.")
	has, phoneHas := e.reachableCustomer("Asha Rao", CRMChannelSMS)
	fresh, phoneFresh := e.reachableCustomer("Bina Shah", CRMChannelSMS)
	e.customer("No consent", nil)
	e.allow(e.e164(phoneHas), e.e164(phoneFresh))
	code, err := CRMReferralCode(e.tenantID, has)
	if err != nil {
		t.Fatal(err)
	}

	o, err := ReferralSendChoices(e.tenantID, "Admin", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Channels) != 2 || o.Channels[0].Channel != CRMChannelSMS || len(o.Channels[0].Templates) != 0 || o.Channels[0].WillGet != 2 || o.Channels[0].NoConsent != 1 {
		t.Fatalf("before a message exists: %+v", o)
	}
	if !strings.Contains(o.Starter, "{{referral.code}}") {
		t.Fatalf("the starter message has no code: %s", o.Starter)
	}
	tpl := e.template(CRMChannelSMS, CRMPurposeMarketing, o.Starter)
	// The starter ends in the stop link: with no web address every message
	// would be held, so the page says it first and Send is refused.
	sms := ReferralSendPick{Channel: CRMChannelSMS, TemplateID: tpl}
	if o, err = ReferralSendChoices(e.tenantID, "Admin", ""); err != nil || !strings.Contains(strings.Join(o.Channels[0].Problems, " "), "Web address for customer links") {
		t.Fatalf("with no web address: %+v %v", o, err)
	}
	if _, err := SendReferralCodes(e.tenantID, "", []ReferralSendPick{sms}, "maker", "Store Manager"); refusedWith(err) != CRMCodeCampaign {
		t.Fatalf("sent with no web address: %v", err)
	}
	e.set("crm.public_link_base", "https://shop.example.com")
	if o, err = ReferralSendChoices(e.tenantID, "Admin", ""); err != nil || o.Channels[0].Picked != tpl || len(o.Channels[0].Problems) != 0 {
		t.Fatalf("with a message: %+v %v", o, err)
	}
	if n := e.referralCodes(); n != 1 {
		t.Fatalf("looking at the page made codes: %d", n)
	}

	if err := e.approvalRule("Campaign"); err != nil {
		t.Fatal(err)
	}
	campaigns := func() int {
		t.Helper()
		return e.count(`SELECT COUNT(*) FROM {s}.documents WHERE doctype = 'Campaign'`)
	}
	waTpl := e.template(CRMChannelWhatsApp, CRMPurposeMarketing, "Share {{referral.code}} with a friend.")
	noCode := e.str(`SELECT id FROM {s}.crm_templates WHERE id NOT IN ($1, $2) AND channel = 'SMS' LIMIT 1`, tpl, waTpl)
	for name, picks := range map[string][]ReferralSendPick{
		"nothing picked":             nil,
		"no WhatsApp sender":         {sms, {Channel: CRMChannelWhatsApp, TemplateID: waTpl}},
		"the same channel twice":     {sms, sms},
		"email":                      {{Channel: CRMChannelEmail, TemplateID: tpl}},
		"a message without the code": {{Channel: CRMChannelSMS, TemplateID: noCode}},
		"no message":                 {{Channel: CRMChannelSMS}},
		"another channel's message":  {{Channel: CRMChannelSMS, TemplateID: waTpl}},
	} {
		if _, err := SendReferralCodes(e.tenantID, "", picks, "maker", "Store Manager"); refusedWith(err) != CRMCodeCampaign {
			t.Errorf("%s: %v, want a refusal", name, err)
		}
	}
	if n := campaigns(); n != 0 {
		t.Fatalf("a refused send left %d campaigns", n)
	}

	sent, err := SendReferralCodes(e.tenantID, "", []ReferralSendPick{sms}, "maker", "Store Manager")
	if err != nil || len(sent) != 1 || sent[0].Status != "Pending Approval" {
		t.Fatalf("send: %+v %v", sent, err)
	}
	if _, err := SendReferralCodes(e.tenantID, "", []ReferralSendPick{sms}, "maker", "Store Manager"); refusedWith(err) != CRMCodeCampaign {
		t.Fatalf("pressed twice: %v", err)
	}
	if n := campaigns(); n != 1 {
		t.Fatalf("%d campaigns, want one", n)
	}
	RunCRMTickForSchema(e.schema)
	if n := e.count(`SELECT COUNT(*) FROM {s}.crm_sends`); n != 0 {
		t.Fatalf("%d messages went before the approval", n)
	}
	if err := DecideApproval(e.tenantID, "Campaign", sent[0].CampaignID, "checker", "Admin", "", "Approved", "ok"); err != nil {
		t.Fatal(err)
	}
	RunCRMTickForSchema(e.schema)
	RunCRMTickForSchema(e.schema)

	body := func(customer string) string {
		t.Helper()
		var b string
		if err := db.DB.QueryRow(`SELECT COALESCE(rendered_body, '') FROM `+e.schema+`.crm_sends WHERE customer_id = $1 AND status = 'Accepted'`, customer).Scan(&b); err != nil {
			t.Fatalf("message to %s: %v (all: %s)", customer, err, e.str(`SELECT COALESCE(string_agg(customer_id || ' ' || status || ' ' || COALESCE(reason_detail, ''), '; '), 'none') FROM {s}.crm_sends`))
		}
		return b
	}
	if b := body(has); !strings.Contains(b, code) {
		t.Fatalf("the message has no code: %s", b)
	}
	made := e.str(`SELECT code FROM {s}.crm_referral_codes WHERE customer_id = $1`, fresh)
	if b := body(fresh); !strings.Contains(b, made) {
		t.Fatalf("a customer without a code got %q, want %s in it", b, made)
	}
	if n := e.referralCodes(); n != 2 {
		t.Fatalf("%d codes, want only the two who were sent one", n)
	}
	// The "All customers" group is made once.
	if a, err := referralEveryoneSegment(e.tenantID, "maker"); err != nil || a.Name != referralEveryone {
		t.Fatalf("the everyone group: %+v %v", a, err)
	}
	if n := e.count(`SELECT COUNT(*) FROM {s}.crm_segments`); n != 1 {
		t.Fatalf("%d groups, want one", n)
	}
}
