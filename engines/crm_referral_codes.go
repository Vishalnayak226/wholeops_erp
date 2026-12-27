// engines: referral codes made easy (ask 683) - find a customer or a bill and
// give its customer a code, give one to many customers at once, print the code
// on the bill, and send the codes by SMS or WhatsApp as a campaign.

package engines

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"wholeops_erp/db"

	"github.com/lib/pq"
)

// SettingReferralOnBill says which bills print the customer's referral code.
const SettingReferralOnBill = "crm.referral_on_bill"

const (
	referralOnBillOff   = "off"
	referralOnBillHas   = "has_code"
	referralOnBillEvery = "every"
	referralCodeVar     = "referral.code"
	referralEveryone    = "All customers"
	referralBatch       = 500
)

func init() {
	RegisterSetting(SettingDefinition{Key: SettingReferralOnBill, Module: "CRM", Label: "Referral code on the bill", Type: SettingTypeSelect, Default: referralOnBillHas,
		Options:     []SettingOption{{Value: referralOnBillHas, Label: "When the customer has one"}, {Value: referralOnBillEvery, Label: "Every customer"}, {Value: referralOnBillOff, Label: "Never"}},
		Description: "A small line at the end of the bill with the customer's own referral code, to give to friends. Every customer: a customer without a code gets one with the bill. A walk-in never has one."})
}

// --- one customer ---------------------------------------------------------------

// crmReferralCodeFor returns a customer's code, making it once. Only a real
// customer has one: not a walk-in, nor an erased or merged-away record.
func crmReferralCodeFor(schema string, c crmCustomer) (string, error) {
	if strField(c.Data, "walk_in") == "Yes" {
		return "", crmErr(CRMCodeReferral, "a walk-in has no referral code - add the customer's name and mobile")
	}
	if crmCustomerErased(c) {
		return "", crmErr(CRMCodeErased, "this customer was erased or merged into another")
	}
	var code string
	read := func() error {
		return db.DB.QueryRow(fmt.Sprintf(`SELECT code FROM %s.crm_referral_codes WHERE customer_id = $1`, schema), c.ID).Scan(&code)
	}
	if err := read(); err == nil {
		return code, nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	for i := 0; i < 5; i++ {
		fresh, err := crmCode("R", 7)
		if err != nil {
			return "", err
		}
		res, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.crm_referral_codes (code, customer_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, schema), fresh, c.ID)
		if err != nil {
			return "", err
		}
		if n, _ := res.RowsAffected(); n == 1 {
			return fresh, nil
		}
		if read() == nil { // another till made it at the same moment
			return code, nil
		}
	}
	return "", crmErr(CRMCodeReferral, "could not make a referral code - try again")
}

// referralBill finds a paid store bill by its bill number or cart number.
func referralBill(schema, bill string) (id, number, customerID string, err error) {
	err = db.DB.QueryRow(fmt.Sprintf(`SELECT c.id, COALESCE(NULLIF(c.data->>'bill_number', ''), c.id), COALESCE(c.data->>'customer_id', '') FROM %s.documents c
		WHERE c.doctype = 'POSCart' AND c.status = 'Paid' AND c.deleted_at IS NULL
		AND (c.id IN ($1::text, upper($1::text)) OR c.data->>'bill_number' IN ($1::text, upper($1::text))) ORDER BY c.created_at DESC LIMIT 1`, schema), strings.TrimSpace(bill)).
		Scan(&id, &number, &customerID)
	return id, number, customerID, err
}

// ReferralCodeRow is one customer and their code ("" = none yet).
type ReferralCodeRow struct {
	CustomerID string     `json:"customer_id"`
	Name       string     `json:"name"`
	Phone      string     `json:"phone"`
	Code       string     `json:"code"`
	Bill       string     `json:"bill,omitempty"` // the bill that was searched for
	MadeAt     *time.Time `json:"made_at,omitempty"`
	Line       string     `json:"line,omitempty"` // as the bill prints it; "" when it does not
}

// GiveReferralCode gives one customer their code: the customer named, or the
// one on a bill. Asking again returns the same code.
func GiveReferralCode(tenantID, role, customerID, bill string) (*ReferralCodeRow, error) {
	schema, err := crmSchema(tenantID)
	if err != nil {
		return nil, err
	}
	row := &ReferralCodeRow{}
	if customerID = strings.TrimSpace(customerID); customerID == "" {
		if strings.TrimSpace(bill) == "" {
			return nil, crmErr(CRMCodeReferral, "choose a customer or a bill")
		}
		_, number, on, err := referralBill(schema, bill)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, crmNotFound("bill", bill)
		}
		if err != nil {
			return nil, err
		}
		if on == "" {
			return nil, crmErr(CRMCodeReferral, "bill %s has no customer", number)
		}
		customerID, row.Bill = on, number
	}
	c, err := crmLoadCustomer(schema, customerID)
	if errors.Is(err, ErrCRMNotFound) {
		return nil, crmNotFound("customer", customerID)
	}
	if err != nil {
		return nil, err
	}
	if row.Code, err = crmReferralCodeFor(schema, c); err != nil {
		return nil, err
	}
	row.CustomerID, row.Name, row.Phone = c.ID, c.Name(), strField(c.Data, "phone")
	if !RoleSeesContacts(tenantID, role) {
		row.Phone = crmMaskPhone(row.Phone)
	}
	row.Line = BillReferralLine(tenantID, c.ID)
	return row, nil
}

// --- the bill -------------------------------------------------------------------

// BillReferralLine is the customer's code as a bill prints it, "" when the
// bill does not show one. It only reads: printing never makes a code.
func BillReferralLine(tenantID, customerID string) string {
	if strings.TrimSpace(customerID) == "" || GetSettingString(tenantID, SettingReferralOnBill) == referralOnBillOff {
		return ""
	}
	if on, err := IsModuleEnabled(tenantID, "crm_loyalty"); err != nil || !on {
		return ""
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return ""
	}
	var code string
	if db.DB.QueryRow(fmt.Sprintf(`SELECT r.code FROM %[1]s.crm_referral_codes r JOIN %[1]s.documents c ON c.id = r.customer_id AND %[2]s
		WHERE r.customer_id = $1`, schema, referralCustomerSQL("c")), customerID).Scan(&code) != nil {
		return ""
	}
	return "Refer a friend: " + code
}

// referralCustomerSQL is a customer who may have a code: the same rule as
// crmReferralCodeFor, for a query.
func referralCustomerSQL(alias string) string {
	return strings.ReplaceAll(`c.doctype = 'Customer' AND c.deleted_at IS NULL AND c.status <> 'Merged' AND COALESCE(c.data->>'walk_in', '') <> 'Yes'
		AND COALESCE(c.data->>'anonymized_at', '') = ''`, "c.", alias+".")
}

// billNextVisitText is what a bill says about the next visit: the coupon it
// earned (397.4), then the customer's referral code, each on its own line.
// Every bill layout prints this one text.
func billNextVisitText(tenantID string, cart map[string]interface{}) string {
	var lines []string
	for _, l := range []string{issuedCouponFromCart(cart).Line(tenantID), BillReferralLine(tenantID, strField(cart, "customer_id"))} {
		if l != "" {
			lines = append(lines, l)
		}
	}
	return strings.Join(lines, "\n")
}

// giveReferralCodeAfterSale makes the paying customer's code when every bill
// prints one. The sale is already saved, so a failure is only logged.
func giveReferralCodeAfterSale(tenantID, customerID string) {
	if GetSettingString(tenantID, SettingReferralOnBill) != referralOnBillEvery {
		return
	}
	if on, err := IsModuleEnabled(tenantID, "crm_loyalty"); err != nil || !on {
		return
	}
	schema, err := crmSchema(tenantID)
	if err != nil {
		return
	}
	c, err := crmLoadCustomer(schema, customerID)
	if err == nil {
		_, err = crmReferralCodeFor(schema, c)
	}
	if err != nil {
		LogSystemError(tenantID, "", "ERROR", "crm_referral", fmt.Sprintf("no referral code made for customer %s after the sale: %v", customerID, err), "")
	}
}

// --- the Codes page ---------------------------------------------------------------

// ReferralCodeList is one page of customers and their codes.
type ReferralCodeList struct {
	Rows     []ReferralCodeRow `json:"rows"`
	Total    int               `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
	Masked   bool              `json:"masked"`
	Note     string            `json:"note,omitempty"`
}

// ListReferralCodes lists the customers who have a code, newest first. With
// something typed it finds the customer instead: by a bill number, by the code
// itself, or by name or mobile - with or without a code, so one can be made.
func ListReferralCodes(tenantID, role, q string, page, pageSize int) (*ReferralCodeList, error) {
	schema, err := crmSchema(tenantID)
	if err != nil {
		return nil, err
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}
	out := &ReferralCodeList{Rows: []ReferralCodeRow{}, Page: page, PageSize: pageSize, Masked: !RoleSeesContacts(tenantID, role)}
	if q = strings.TrimSpace(q); q != "" {
		return out, out.search(tenantID, schema, role, q)
	}
	from := fmt.Sprintf(`FROM %[1]s.crm_referral_codes r JOIN %[1]s.documents c ON c.id = r.customer_id AND %[2]s`, schema, referralCustomerSQL("c"))
	if err := db.DB.QueryRow(`SELECT COUNT(*) ` + from).Scan(&out.Total); err != nil {
		return nil, err
	}
	rows, err := db.DB.Query(`SELECT c.id, COALESCE(c.data->>'name', ''), COALESCE(c.data->>'phone', ''), r.code, r.created_at `+from+
		` ORDER BY r.created_at DESC NULLS LAST, r.code LIMIT $1 OFFSET $2`, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var r ReferralCodeRow
		if err := rows.Scan(&r.CustomerID, &r.Name, &r.Phone, &r.Code, &r.MadeAt); err != nil {
			return nil, err
		}
		if out.Masked {
			r.Phone = crmMaskPhone(r.Phone)
		}
		out.Rows = append(out.Rows, r)
	}
	return out, rows.Err()
}

func (l *ReferralCodeList) search(tenantID, schema, role, q string) error {
	seen := map[string]bool{}
	add := func(id, bill string) error {
		c, err := crmLoadCustomer(schema, id)
		if errors.Is(err, ErrCRMNotFound) || (err == nil && (crmCustomerErased(c) || strField(c.Data, "walk_in") == "Yes")) {
			if bill != "" {
				l.Note = "Bill " + bill + " has no customer."
			}
			return nil
		}
		if err != nil || seen[c.ID] {
			return err
		}
		seen[c.ID] = true
		r := ReferralCodeRow{CustomerID: c.ID, Name: c.Name(), Phone: strField(c.Data, "phone"), Bill: bill}
		if l.Masked {
			r.Phone = crmMaskPhone(r.Phone)
		}
		l.Rows = append(l.Rows, r)
		return nil
	}
	_, number, customerID, err := referralBill(schema, q)
	switch {
	case err == nil && customerID == "":
		l.Note = "Bill " + number + " has no customer."
	case err == nil:
		if err := add(customerID, number); err != nil {
			return err
		}
	case !errors.Is(err, sql.ErrNoRows):
		return err
	}
	var owner string
	err = db.DB.QueryRow(fmt.Sprintf(`SELECT customer_id FROM %s.crm_referral_codes WHERE code = upper($1)`, schema), q).Scan(&owner)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if owner != "" {
		if err := add(owner, ""); err != nil {
			return err
		}
	}
	found, err := SearchCRMCustomers(tenantID, role, q, "", l.Page, l.PageSize)
	if err != nil {
		return err
	}
	for _, c := range found.Rows {
		if !seen[c.ID] {
			seen[c.ID] = true
			l.Rows = append(l.Rows, ReferralCodeRow{CustomerID: c.ID, Name: c.Name, Phone: c.Phone})
		}
	}
	l.Total = max(found.Total, len(l.Rows))
	ids := make([]string, 0, len(l.Rows))
	for _, r := range l.Rows {
		ids = append(ids, r.CustomerID)
	}
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT customer_id, code, created_at FROM %s.crm_referral_codes WHERE customer_id = ANY($1)`, schema), pq.Array(ids))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, code string
		var at *time.Time
		if err := rows.Scan(&id, &code, &at); err != nil {
			return err
		}
		for i := range l.Rows {
			if l.Rows[i].CustomerID == id {
				l.Rows[i].Code, l.Rows[i].MadeAt = code, at
			}
		}
	}
	return rows.Err()
}

// referralAudience is who a bulk action covers: a segment, or everyone ("").
func referralAudience(schema, segmentID string) (CRMSegmentGroup, error) {
	if segmentID = strings.TrimSpace(segmentID); segmentID == "" {
		return CRMSegmentGroup{Op: "and", Rules: []CRMSegmentRule{}}, nil
	}
	seg, err := crmGetSegment(schema, segmentID, 0)
	if err != nil {
		return CRMSegmentGroup{}, err
	}
	return seg.Definition, nil
}

// MakeReferralCodes gives a code to every customer of a segment ("" =
// everyone) who has none, and returns how many it made. Running it again
// makes only what is missing.
func MakeReferralCodes(tenantID, segmentID string) (int, error) {
	schema, err := crmSchema(tenantID)
	if err != nil {
		return 0, err
	}
	def, err := referralAudience(schema, segmentID)
	if err != nil {
		return 0, err
	}
	pred, args, err := crmCompileSegment(schema, &def, 1)
	if err != nil {
		return 0, err
	}
	rows, err := db.DB.Query(crmFactsCTE(schema, crmLifecycleThresholds(schema), false)+fmt.Sprintf(` SELECT id FROM cf WHERE (%s)
		AND NOT EXISTS (SELECT 1 FROM %s.crm_referral_codes r WHERE r.customer_id = cf.id) ORDER BY id`, pred, schema), args...)
	if err != nil {
		return 0, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	made := 0
	for start := 0; start < len(ids); start += referralBatch {
		batch := ids[start:min(start+referralBatch, len(ids))]
		codes := make([]string, len(batch))
		for i := range codes {
			if codes[i], err = crmCode("R", 7); err != nil {
				return made, err
			}
		}
		res, err := db.DB.Exec(fmt.Sprintf(`INSERT INTO %s.crm_referral_codes (code, customer_id) SELECT * FROM unnest($1::text[], $2::text[]) ON CONFLICT DO NOTHING`, schema),
			pq.Array(codes), pq.Array(batch))
		if err != nil {
			return made, err
		}
		n, _ := res.RowsAffected()
		made += int(n)
		if int(n) == len(batch) {
			continue
		}
		// A code already taken, or a customer a till served meanwhile.
		for _, id := range batch {
			c, err := crmLoadCustomer(schema, id)
			if err != nil || crmCustomerErased(c) {
				continue
			}
			if _, err := crmReferralCodeFor(schema, c); err != nil {
				return made, err
			}
		}
	}
	return made, nil
}

// --- sending ----------------------------------------------------------------------

// ReferralSendTemplate is one message that carries the code.
type ReferralSendTemplate struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Body string `json:"body"`
}

// ReferralSendChannel is what the Send codes page shows for SMS or WhatsApp.
type ReferralSendChannel struct {
	Channel   string                 `json:"channel"`
	Templates []ReferralSendTemplate `json:"templates"`
	Picked    string                 `json:"picked"`
	Problems  []string               `json:"problems"`
	Matched   int                    `json:"matched"`
	NoConsent int                    `json:"no_consent"`
	NoContact int                    `json:"no_contact"`
	WillGet   int                    `json:"will_get"`
}

// ReferralSendOptions is the Send codes page for one audience.
type ReferralSendOptions struct {
	Channels []ReferralSendChannel `json:"channels"`
	Starter  string                `json:"starter"` // the message made when there is none
}

var referralSendChannels = []string{CRMChannelSMS, CRMChannelWhatsApp}

// referralStarterText promises no reward: what each side gets is set on the
// Rewards page and may change after the message is approved.
const referralStarterText = "Hi {{customer.first_name|there}}, invite your friends to {{business.name|our store}}! Your referral code is {{referral.code}} - they give it on their first bill. To stop: {{link.preferences}}"

// referralTemplates lists the channel's active offer messages that carry the
// code: the ones ready to send first, then the last changed.
func referralTemplates(tenantID, channel string) ([]CRMTemplate, error) {
	all, err := ListCRMTemplates(tenantID, channel)
	if err != nil {
		return nil, err
	}
	var out []CRMTemplate
	for _, t := range all {
		if t.Status == "Active" && t.Purpose == CRMPurposeMarketing && t.Current != nil && crmTextUses(t.Current, referralCodeVar) {
			out = append(out, t)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, _ := crmTemplateReady(&out[i])
		b, _ := crmTemplateReady(&out[j])
		if a != b {
			return a
		}
		return out[i].UpdatedAt.After(out[j].UpdatedAt)
	})
	return out, nil
}

// crmTextUses reports whether a message has a placeholder.
func crmTextUses(v *CRMTemplateVersion, name string) bool {
	for _, x := range v.Variables {
		if x.Name == name {
			return true
		}
	}
	return false
}

// ReferralSendChoices says, per channel, which message would go, how many
// customers would get it, and what still stops it.
func ReferralSendChoices(tenantID, role, segmentID string) (*ReferralSendOptions, error) {
	schema, err := crmSchema(tenantID)
	if err != nil {
		return nil, err
	}
	def, err := referralAudience(schema, segmentID)
	if err != nil {
		return nil, err
	}
	out := &ReferralSendOptions{Starter: referralStarterText}
	for _, channel := range referralSendChannels {
		ch := ReferralSendChannel{Channel: channel, Templates: []ReferralSendTemplate{}, Problems: []string{}}
		list, err := referralTemplates(tenantID, channel)
		if err != nil {
			return nil, err
		}
		for _, t := range list {
			ch.Templates = append(ch.Templates, ReferralSendTemplate{ID: t.ID, Name: t.Name, Body: t.Current.Body})
		}
		if len(list) > 0 {
			ch.Picked = list[0].ID
			ch.Problems = append(ch.Problems, crmMessageProblems(schema, channel, ch.Picked)...)
		}
		n, err := CountCRMSegment(tenantID, role, def, channel)
		if err != nil {
			return nil, err
		}
		ch.Matched, ch.NoConsent, ch.NoContact, ch.WillGet = n.Matched, n.NoConsent, n.NoContact, n.Final
		out.Channels = append(out.Channels, ch)
	}
	return out, nil
}

// ReferralSendPick is one channel to send on and its message.
type ReferralSendPick struct {
	Channel    string `json:"channel"`
	TemplateID string `json:"template_id"`
}

// ReferralSent is one campaign that was made.
type ReferralSent struct {
	Channel    string `json:"channel"`
	CampaignID string `json:"campaign_id"`
	Status     string `json:"status"`
}

// SendReferralCodes sends the codes as ordinary campaigns, one per channel, so
// approval, consent, quiet hours and the sender's rules all still apply. A
// customer without a code gets one as their message goes (crm_send_gate.go).
// Every channel is checked before the first campaign is made.
func SendReferralCodes(tenantID, segmentID string, picks []ReferralSendPick, actor, role string) ([]ReferralSent, error) {
	schema, err := crmSchema(tenantID)
	if err != nil {
		return nil, err
	}
	if len(picks) == 0 {
		return nil, crmErr(CRMCodeCampaign, "choose SMS or WhatsApp")
	}
	// One at a time per client: a second press waits, then sees the first.
	conn, err := db.DB.Conn(context.Background())
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	key := tenantID + ":referral-send"
	if _, err := conn.ExecContext(context.Background(), `SELECT pg_advisory_lock(hashtext($1))`, key); err != nil {
		return nil, err
	}
	defer conn.ExecContext(context.Background(), `SELECT pg_advisory_unlock(hashtext($1))`, key)

	var seg *CRMSegment
	if segmentID = strings.TrimSpace(segmentID); segmentID == "" {
		seg, err = referralEveryoneSegment(tenantID, actor)
	} else {
		seg, err = crmGetSegment(schema, segmentID, 0)
	}
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, p := range picks {
		if (p.Channel != CRMChannelSMS && p.Channel != CRMChannelWhatsApp) || seen[p.Channel] {
			return nil, crmErr(CRMCodeCampaign, "choose SMS or WhatsApp")
		}
		seen[p.Channel] = true
		t, err := crmGetTemplate(schema, p.TemplateID)
		if err != nil || t.Current == nil || !crmTextUses(t.Current, referralCodeVar) {
			return nil, crmErr(CRMCodeCampaign, "%s: choose a message with the referral code in it", p.Channel)
		}
		if problems := crmMessageProblems(schema, p.Channel, p.TemplateID); len(problems) > 0 {
			return nil, crmErr(CRMCodeCampaign, "%s: %s", p.Channel, strings.Join(problems, "; "))
		}
		var waiting bool
		if err := db.DB.QueryRow(fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %s.documents WHERE doctype = 'Campaign' AND deleted_at IS NULL AND status IN ('Pending Approval', 'Approved', 'Running', 'Paused')
			AND data->>'segment_id' = $1 AND data->>'template_id' = $2)`, schema), seg.ID, p.TemplateID).Scan(&waiting); err != nil {
			return nil, err
		}
		if waiting {
			return nil, crmErr(CRMCodeCampaign, "%s: this message is already waiting or going out to %s", p.Channel, seg.Name)
		}
	}
	var out []ReferralSent
	for _, p := range picks {
		c, err := SaveCRMCampaign(tenantID, "", CRMCampaignInput{Name: "Referral codes · " + p.Channel + " · " + time.Now().In(crmLocation(schema)).Format("2 Jan 2006"),
			Channel: p.Channel, SegmentID: seg.ID, TemplateID: p.TemplateID}, actor)
		if err != nil {
			return out, err
		}
		if c, err = SubmitCRMCampaign(tenantID, c.ID, actor, role); err != nil {
			return out, err
		}
		out = append(out, ReferralSent{Channel: p.Channel, CampaignID: c.ID, Status: c.Status})
	}
	return out, nil
}

// referralEveryoneSegment finds the segment with no rules, or makes it.
func referralEveryoneSegment(tenantID, actor string) (*CRMSegment, error) {
	all, err := ListCRMSegments(tenantID)
	if err != nil {
		return nil, err
	}
	for i := range all {
		if len(all[i].Definition.Rules) == 0 && !all[i].Definition.Not {
			return &all[i], nil
		}
	}
	return SaveCRMSegment(tenantID, "", referralEveryone, "", CRMSegmentGroup{Op: "and", Rules: []CRMSegmentRule{}}, actor)
}
