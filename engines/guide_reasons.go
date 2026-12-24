// engines: why a record cannot move on, in plain words, for Guide's "Why?" (item 648.3).

package engines

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"wholeops_erp/db"
)

// Guide never guesses why something is blocked. ExplainRecord asks the same
// rules the save, the approval and the posting run (the period check, the
// approver rule, the return window, the publish check...) and reports what
// they say, what puts it right and who can. It only reads: the period check
// needs a transaction, which is always rolled back.
//
// The caller must already have checked that this person may open the record
// (docReadable in internal/server).

// GuideReason is one thing in the way.
type GuideReason struct {
	Code string `json:"code"`
	Text string `json:"text"`
	Fix  string `json:"fix,omitempty"`
	Who  string `json:"who,omitempty"`  // the role that can put it right
	Menu string `json:"menu,omitempty"` // the screen where that is done
}

// GuideNext is a next step the browser can open. Menu is a sidebar entry; the
// browser offers it only to a person who has it.
type GuideNext struct {
	Label   string `json:"label"`
	Menu    string `json:"menu,omitempty"`
	Doctype string `json:"doctype,omitempty"`
	ID      string `json:"id,omitempty"`
}

// GuideWhy is the whole answer. No reasons means nothing is in the way.
type GuideWhy struct {
	Doctype string        `json:"doctype"`
	ID      string        `json:"id"`
	Number  string        `json:"number,omitempty"` // as printed, when it is not the id
	Status  string        `json:"status"`
	Summary string        `json:"summary"`
	Reasons []GuideReason `json:"reasons"`
	Next    []GuideNext   `json:"next"`
}

type guideCase struct {
	tenant, schema string
	s              SessionScope
	data           map[string]interface{}
	createdBy      string
	out            *GuideWhy
}

// because adds a reason. Its words often carry a rule's own message, which may
// already end in a full stop.
func (c *guideCase) because(r GuideReason) {
	r.Text = strings.TrimRight(r.Text, ". ") + "."
	c.out.Reasons = append(c.out.Reasons, r)
}
func (c *guideCase) next(n GuideNext) { c.out.Next = append(c.out.Next, n) }

// guideExplainers holds what is special to one record type. Every type also
// gets the status and approval reasons, so a type missing here still answers.
var guideExplainers = map[string]func(*guideCase) error{
	"JournalVoucher": explainVoucher,
	"PurchaseOrder":  explainPurchaseOrder,
	"SalesOrder":     explainSalesOrder,
	"VendorInvoice":  explainVendorInvoice,
	"POSCart":        explainBillReturn,
	"SalesInvoice":   explainBillReturn,
	"Item":           explainItemPublish,
	"Leave":          explainLeave,
	"TransferOrder":  explainTransfer,
	"ReturnRequest":  explainReturn,
}

// ExplainRecord says why a record cannot move on and what to do next.
func ExplainRecord(tenantID, doctype, id string, s SessionScope) (*GuideWhy, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	data, status, createdBy, err := guideFetch(schema, doctype, id)
	if err != nil {
		return nil, err
	}
	c := &guideCase{tenant: tenantID, schema: schema, s: s, data: data, createdBy: createdBy,
		out: &GuideWhy{Doctype: doctype, ID: id, Number: printedNumber(doctype, id, data), Status: status, Reasons: []GuideReason{}, Next: []GuideNext{}}}
	if err := c.approval(); err != nil {
		return nil, err
	}
	if f := guideExplainers[doctype]; f != nil {
		if err := f(c); err != nil {
			return nil, err
		}
	}
	if c.out.Summary == "" {
		switch {
		case len(c.out.Reasons) > 0:
			c.out.Summary = c.out.Reasons[0].Text
		case status != "":
			c.out.Summary = "Nothing is blocking it. It is " + status + "."
		default:
			c.out.Summary = "Nothing is blocking it."
		}
	}
	return c.out, nil
}

// guideFetch reads one live record; created_by may be empty on old records.
func guideFetch(schema, doctype, id string) (map[string]interface{}, string, string, error) {
	var raw []byte
	var status, by sql.NullString
	err := db.DB.QueryRow(fmt.Sprintf(`SELECT data, status, created_by FROM %s.documents
		WHERE doctype = $1 AND id = $2 AND deleted_at IS NULL`, schema), doctype, id).Scan(&raw, &status, &by)
	if err != nil {
		return nil, "", "", err
	}
	data := map[string]interface{}{}
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, "", "", err
	}
	return data, status.String, by.String, nil
}

// approval covers every approval-gated type: not sent, waiting (for whom, and
// whether this person may decide it), sent back.
func (c *guideCase) approval() error {
	doctype, id, status := c.out.Doctype, c.out.ID, c.out.Status
	switch status {
	case "Pending Approval":
		role, err := requiredApproverRoleForDoc(c.tenant, doctype, id, c.data, DocumentBaseAmount(c.data))
		if err != nil {
			return err
		}
		r := GuideReason{Code: "waiting-approval", Text: "It is waiting for approval.", Who: role, Menu: "menu-approvals"}
		if role != "" && roleSatisfies(c.s.Role, role) {
			mine := c.createdBy != "" && c.createdBy == c.s.UserID
			if !mine {
				if mine, err = madeApprovalRound(db.DB, c.schema, doctype, id, c.s.UserID); err != nil {
					return err
				}
			}
			if mine && !SubmitterMayDecideOwn(c.tenant, doctype, c.s.Role) {
				r.Fix = "You sent it, so someone else must approve it."
			} else {
				r.Fix = "You can approve it."
			}
		} else if role != "" {
			r.Fix = "Ask a " + role + " to approve it."
		} else {
			r.Code, r.Text, r.Fix, r.Menu = "no-approver", "No approver is set for it.", "Add an approval rule.", "menu-approval-rules"
		}
		c.because(r)
		c.next(GuideNext{Label: "Approvals", Menu: "menu-approvals"})
	case "Draft":
		gated, err := IsApprovalGated(c.tenant, doctype)
		if err != nil {
			return err
		}
		if gated {
			c.because(GuideReason{Code: "not-sent", Text: "It is a draft. It has not been sent for approval.", Fix: "Open it and submit it for approval."})
		}
	case "Rejected":
		log, err := ListApprovalLog(c.tenant, doctype, id)
		if err != nil {
			return err
		}
		r := GuideReason{Code: "rejected", Text: "It was rejected.", Fix: "Correct it and send it again."}
		for i := len(log) - 1; i >= 0; i-- {
			if log[i].Action == "Rejected" {
				if why := strings.TrimSpace(log[i].Comment); why != "" {
					r.Text = "It was rejected: " + why
				}
				break
			}
		}
		c.because(r)
	case "Cancelled":
		c.because(GuideReason{Code: "cancelled", Text: "It is cancelled, so nothing more can be done on it.", Fix: "Make a new one."})
	}
	return nil
}

// periodBlock runs the posting's own period check for a date, in a
// transaction that is always rolled back.
func (c *guideCase) periodBlock(date string) error {
	tx, err := db.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	err = rejectIfCurrentPeriodClosed(tx, c.schema, c.out.Doctype, c.out.ID, date)
	var refused *ValidationError
	if errors.As(err, &refused) {
		c.because(GuideReason{Code: "period-closed", Text: "The accounting period for " + orToday(date) + " is closed.",
			Fix: "Reopen the period or ask for a backdated posting.", Who: "Accountant", Menu: "menu-finance-periods"})
		c.next(GuideNext{Label: "Accounting periods", Menu: "menu-finance-periods"})
		return nil
	}
	return err
}

func orToday(date string) string {
	if date == "" {
		return "today"
	}
	return date
}

func explainVoucher(c *guideCase) error {
	switch c.out.Status {
	case "Posted":
		c.out.Summary = "It is posted. To undo it, reverse it."
		return nil
	case "Rejected", "Cancelled", "Reversed":
		return nil
	}
	lines, err := journalVoucherLinesFromData(c.data)
	if err == nil {
		_, err = validateJournalVoucherLines(lines)
	}
	if err != nil {
		c.because(GuideReason{Code: "lines", Text: "Its lines are not right: " + err.Error() + ".", Fix: "Correct the debit and credit lines."})
	}
	if err := c.periodBlock(strField(c.data, "voucher_date")); err != nil {
		return err
	}
	if c.out.Status == "Approved" && len(c.out.Reasons) == 0 {
		c.because(GuideReason{Code: "not-posted", Text: "It is approved but has not reached the ledger.", Fix: "Press Retry on it.", Menu: "menu-journal-vouchers"})
	}
	return nil
}

func explainPurchaseOrder(c *guideCase) error {
	switch c.out.Status {
	case "Approved", "Active", "Partially Received":
	default:
		return nil
	}
	ordered, err := fetchPOItemQuantities(c.tenant, c.out.ID)
	if err != nil {
		return err
	}
	received, err := fetchGRNAcceptedQuantities(c.tenant, c.out.ID, "")
	if err != nil {
		return err
	}
	var done []string
	open := 0
	for sku, q := range ordered {
		if q-received[sku] > 1e-9 {
			open++
		} else {
			done = append(done, sku)
		}
	}
	sort.Strings(done)
	switch {
	case len(ordered) == 0:
		c.because(GuideReason{Code: "no-lines", Text: "It has no items to receive.", Fix: "Add items to it."})
	case open == 0:
		c.because(GuideReason{Code: "all-received", Text: "Everything on it is already received or closed.", Fix: "Order again for more."})
	default:
		if len(done) > 0 {
			c.because(GuideReason{Code: "line-received", Text: "Already received in full: " + firstFew(done, 5) + ".", Fix: "Receive the other lines."})
		}
		c.out.Summary = fmt.Sprintf("%d of %d items still to receive.", open, len(ordered))
		c.next(GuideNext{Label: "Goods receipt", Menu: "menu-grn"})
	}
	return nil
}

func firstFew(list []string, n int) string {
	if len(list) <= n {
		return strings.Join(list, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(list[:n], ", "), len(list)-n)
}

// guideHolds says each order hold in words, and what lifts it.
var guideHolds = map[string]GuideReason{
	HoldSKUMappingFailed: {Text: "An item on it does not match any of your items.", Fix: "Map the channel's code to your item."},
	HoldAddressInvalid:   {Text: "Its delivery address is not complete.", Fix: "Correct the address."},
	HoldPaymentPending:   {Text: "Its payment has not come in.", Fix: "Confirm the payment."},
	HoldAllocationFailed: {Text: "No store has the stock for it.", Fix: "Bring in stock or pick another store."},
	HoldCredit:           {Text: "The customer is over the credit limit.", Fix: "Take a payment or release the hold.", Who: creditApproverRole},
	HoldMargin:           {Text: "Its margin is below the limit.", Fix: "Release the hold or change the price."},
	HoldBuyerCancel:      {Text: "The buyer asked to cancel it.", Fix: "Cancel it or carry on."},
	HoldFraudRisk:        {Text: "It was marked as a payment risk.", Fix: "Check the buyer, then release it."},
}

func explainSalesOrder(c *guideCase) error {
	status := strField(c.data, "order_status")
	if status == "" {
		status = c.out.Status
	}
	c.out.Status = status
	switch status {
	case "On Hold":
		code := strField(c.data, "hold_reason")
		r, ok := guideHolds[code]
		if !ok {
			r = GuideReason{Text: "It is on hold.", Fix: "Release it when it is ready."}
			if code != "" {
				r.Text = "It is on hold: " + code + "."
			}
		}
		r.Code, r.Menu = "hold", "menu-oms-on-hold"
		c.because(r)
		c.next(GuideNext{Label: "Orders on hold", Menu: "menu-oms-on-hold"})
	case "Draft":
		c.because(GuideReason{Code: "draft", Text: "It is a draft, so no stock is kept for it.", Fix: "Confirm it."})
	case "Reserved":
		c.out.Summary = "Stock is kept for it. Next: release it to pick."
		c.next(GuideNext{Label: "Pick", Menu: "menu-oms-pick"})
	case "Released":
		c.out.Summary = "It is with the picker. Next: pick and pack."
		c.next(GuideNext{Label: "Pick", Menu: "menu-oms-pick"})
		c.next(GuideNext{Label: "Pack", Menu: "menu-oms-pack"})
	case "Packed":
		c.out.Summary = "It is packed. Next: ship it."
		c.next(GuideNext{Label: "Ship", Menu: "menu-oms-ship"})
	case "Shipped", "Delivered":
		c.out.Summary = "It is " + strings.ToLower(status) + "."
		c.next(GuideNext{Label: "Tracking", Menu: "menu-oms-tracking"})
		return explainBillReturn(c)
	}
	return nil
}

func explainVendorInvoice(c *guideCase) error {
	switch c.out.Status {
	case "MismatchHold":
		n := 0
		if d, ok := c.data["match_details"].(map[string]interface{}); ok {
			list, _ := d["reasons"].([]interface{})
			for _, v := range list {
				if s, ok := v.(string); ok && s != "" {
					c.because(GuideReason{Code: "mismatch", Text: s, Fix: "Correct the bill, or pay it with a reason."})
					n++
				}
			}
		}
		if n == 0 {
			c.because(GuideReason{Code: "mismatch", Text: "It does not match its order and receipt.", Fix: "Correct the bill, or pay it with a reason."})
		}
	case "Draft":
		c.because(GuideReason{Code: "not-matched", Text: "It has not been matched to its order and receipt.", Fix: "Match it.", Menu: "menu-vendor-invoices"})
	case "Matched":
		c.out.Summary = "It is matched and ready to pay."
		c.next(GuideNext{Label: "Payment proposals", Menu: "menu-payment-proposals"})
	case "Paid":
		c.out.Summary = "It is paid."
	}
	return nil
}

// explainBillReturn answers "can I return this": the till's and the return
// desk's own eligibility check.
func explainBillReturn(c *guideCase) error {
	e, err := ResolveReturnEligibility(c.tenant, c.out.ID)
	if err != nil {
		return err
	}
	if !e.Found {
		c.because(GuideReason{Code: "return-no-sale", Text: "No finished sale was found for it, so there is nothing to return."})
		return nil
	}
	left := 0
	for _, l := range e.Lines {
		left += l.RemainingQty
	}
	if !e.WithinWindow || left == 0 {
		c.because(GuideReason{Code: "return-refused", Text: e.Explanation})
		return nil
	}
	c.out.Summary = e.Explanation
	for _, l := range e.Lines {
		if l.RemainingQty == 0 {
			c.because(GuideReason{Code: "return-line", Text: l.SKU + ": " + l.Reason + "."})
		}
	}
	c.next(GuideNext{Label: "Returns", Menu: "menu-returns"})
	return nil
}

// explainItemPublish runs the publish check for each active channel.
func explainItemPublish(c *guideCase) error {
	if c.out.Status != "Active" {
		if len(c.out.Reasons) == 0 {
			c.because(GuideReason{Code: "inactive", Text: "The item is " + c.out.Status + ", so it cannot be published.", Fix: "Make it Active."})
		}
		return nil
	}
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT id, COALESCE(NULLIF(data->>'name', ''), id) FROM %s.documents
		WHERE doctype = 'Channel' AND status = 'Active' AND deleted_at IS NULL ORDER BY 2 LIMIT 5`, c.schema))
	if err != nil {
		return err
	}
	var channels [][2]string
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			rows.Close()
			return err
		}
		channels = append(channels, [2]string{id, name})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if len(channels) == 0 {
		c.because(GuideReason{Code: "no-channel", Text: "No sales channel is set up.", Fix: "Add a channel.", Menu: "menu-pim-channels"})
		return nil
	}
	var ready []string
	for _, ch := range channels {
		check, err := CheckPublishReadiness(c.tenant, c.out.ID, ch[0])
		if err != nil {
			return err
		}
		if check.Ready {
			ready = append(ready, ch[1])
			continue
		}
		c.because(GuideReason{Code: "publish", Text: ch[1] + " still needs: " + firstFew(check.MissingFields, 6) + ".", Fix: "Fill these in.", Menu: "menu-pim-workbench"})
	}
	if len(ready) > 0 {
		c.out.Summary = "Ready to publish to " + firstFew(ready, 5) + "."
	}
	c.next(GuideNext{Label: "Product workbench", Menu: "menu-pim-workbench"})
	return nil
}

func explainTransfer(c *guideCase) error {
	switch c.out.Status {
	case "Approved":
		c.out.Summary = "It is approved. Next: the sending store dispatches it."
	case "Dispatched", "Partially Received":
		c.out.Summary = "It is on its way. Next: " + strField(c.data, "to_warehouse") + " receives it."
	case "Received":
		c.out.Summary = "It is received in full."
	default:
		return nil
	}
	c.next(GuideNext{Label: "Transfers", Menu: "menu-transfers"})
	return nil
}

func explainLeave(c *guideCase) error {
	if c.out.Status == "Applied" {
		c.because(GuideReason{Code: "waiting-approval", Text: "It is waiting for approval.", Fix: "The manager approves it.", Menu: "menu-hr-leave"})
	}
	if c.out.Status == "Rejected" || c.out.Status == "Cancelled" || c.out.Status == "Approved" {
		return nil
	}
	var refused *ValidationError
	if err := validateLeaveRules(c.tenant, c.out.ID, c.data); errors.As(err, &refused) {
		c.because(GuideReason{Code: "leave-rule", Text: refused.Message + "."})
	} else if err != nil {
		return err
	}
	return nil
}

// ExplainMyLeave answers "why can't I apply for leave" with no record open:
// is the user linked to an employee, and what is left of each leave.
func ExplainMyLeave(tenantID string, s SessionScope) (*GuideWhy, error) {
	out := &GuideWhy{Doctype: "Leave", Reasons: []GuideReason{}, Next: []GuideNext{{Label: "My requests", Menu: "menu-hr"}}}
	own, err := EmployeeCodeForUser(tenantID, s.UserID)
	if err != nil {
		return nil, err
	}
	if own == "" {
		out.Reasons = append(out.Reasons, GuideReason{Code: "no-employee", Text: "Your sign-in is not linked to an employee record.",
			Fix: "Ask HR to link it.", Who: "HR Manager", Menu: "menu-hr-people"})
		out.Summary = out.Reasons[0].Text
		return out, nil
	}
	lines, err := GetLeaveBalance(tenantID, own, BusinessToday()[:4], s)
	if err != nil {
		return nil, err
	}
	var left []string
	for _, l := range lines {
		if l.Available == nil {
			continue
		}
		if *l.Available <= 0 {
			text := l.LeaveType + " leave is used up for this year."
			if l.Pending > 0 {
				text = fmt.Sprintf("%s leave is used up: %s days are waiting for approval.", l.LeaveType, trimFloat(l.Pending))
			}
			out.Reasons = append(out.Reasons, GuideReason{Code: "leave-used", Text: text, Fix: "Choose another leave type."})
			continue
		}
		left = append(left, fmt.Sprintf("%s %s", l.LeaveType, trimFloat(*l.Available)))
	}
	if len(left) > 0 {
		out.Summary = "Days left: " + strings.Join(left, ", ") + "."
	} else {
		out.Summary = "No paid leave is left this year."
	}
	return out, nil
}

// explainReturn follows a return from the request to the money.
func explainReturn(c *guideCase) error {
	switch c.out.Status {
	case "Requested":
		c.because(GuideReason{Code: "waiting-approval", Text: "It is waiting for approval.", Fix: "Approve it on its row.", Menu: "menu-returns"})
	case "Approved":
		c.because(GuideReason{Code: "goods-due", Text: "The goods are not back yet, so no stock has come back.", Fix: "Press Receive Goods when they arrive.", Menu: "menu-returns"})
	case "Received", "QC Complete":
		c.out.Summary = "The goods are back. Next: refund."
	case "Closed":
		c.out.Summary = "It is finished."
	}
	c.next(GuideNext{Label: "Returns", Menu: "menu-returns"})
	return nil
}
