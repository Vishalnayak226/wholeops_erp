// engines: offers for a way of paying - "5% off paid by UPI" (item 663.8;
// BRD §17).

package engines

import (
	"fmt"
	"strings"

	"wholeops_erp/db"
)

// An offer's "Paid by" lists ways of paying: a kind (Cash, Card, UPI), one of
// the client's own tenders (HDFC Card) or a stored value below. The offer
// applies when every part of the payment is on its list, so a bill split
// between a listed and another way does not get it. The till prices the bill
// again when the payment changes, and checkout prices it by the payment it
// takes, so the discount and the payment always agree.

// The parts of a bill paid by what the customer already holds.
const (
	PaidByGiftCard    = "Gift Card"
	PaidByAdvance     = "Advance"
	PaidByStoreCredit = "Store Credit"
	PaidByExchange    = "Exchange"
)

// POSPaidBy is every way a sale is paid: first the payment mode that takes
// the rest of the bill (blank is Cash, as at checkout) with the store's own
// tender, then the parts with their amounts - the split and what the customer
// already held.
func POSPaidBy(mode, tender string, parts ...POSTender) []POSTender {
	if strings.TrimSpace(mode) == "" {
		mode = "Cash"
	}
	return append([]POSTender{{Mode: mode, Name: tender}}, parts...)
}

// paidByHeld is the payment without its first part, when the others are all
// what the customer already held, and what they add up to: a gift card that
// covers the whole bill is not also Cash.
func paidByHeld(paidBy []POSTender) ([]POSTender, float64) {
	if len(paidBy) < 2 || paidBy[0].Amount > 0 {
		return nil, 0
	}
	sum := 0.0
	for _, p := range paidBy[1:] {
		if p.Mode != PaidByGiftCard && p.Mode != PaidByAdvance && p.Mode != PaidByStoreCredit {
			return nil, 0
		}
		sum += p.Amount
	}
	return paidBy[1:], sum
}

// PayOffer is an offer this bill meets but for how it is paid. On says the
// payment chosen now gets it.
type PayOffer struct {
	Name   string   `json:"name"`
	PaidBy []string `json:"paid_by"`
	On     bool     `json:"on"`
}

// offerPaidByWhyNot is why the payment keeps an offer off, blank when it does
// not.
func offerPaidByWhyNot(rule offerRule, paidBy []POSTender) string {
	if len(rule.payModes) == 0 {
		return ""
	}
	listed := 0
	for _, p := range paidBy {
		for _, m := range rule.payModes {
			if strings.EqualFold(m, strings.TrimSpace(p.Mode)) || strings.EqualFold(m, strings.TrimSpace(p.Name)) {
				listed++
				break
			}
		}
	}
	switch {
	case listed == 0:
		return "is for bills paid by " + strings.Join(rule.payModes, " or ")
	case listed < len(paidBy):
		return "is for bills paid only by " + strings.Join(rule.payModes, " or ")
	}
	return ""
}

// whyNot is every condition an offer puts on this bill and how it is paid.
func (r *offerRun) whyNot(rule offerRule, lines []OfferCartLine) string {
	if why := offerWhyNot(rule, lines, r.input.Location, r.gross, r.tier, r.today, r.now); why != "" {
		return why
	}
	return offerPaidByWhyNot(rule, r.input.PaidBy)
}

// payOffers lists the offers open on this bill whose answer hangs on the
// payment, for the till to say so and to price the bill again when the
// payment changes.
func (r *offerRun) payOffers(e *OfferEvaluation) []PayOffer {
	var out []PayOffer
	for _, rule := range r.rules {
		if len(rule.payModes) == 0 {
			continue
		}
		off := offerPaidByWhyNot(rule, r.input.PaidBy)
		on := e.shares[rule.id] != nil
		for _, g := range e.Gifts {
			on = on || g.OfferID == rule.id
		}
		if on || (off != "" && e.why[rule.id] == off) {
			out = append(out, PayOffer{Name: rule.name, PaidBy: rule.payModes, On: on})
		}
	}
	return out
}

// validateOfferPaidBy refuses a way of paying the client does not have: a
// typing slip would leave an offer that never applies. A tender switched off
// still counts, so its old offers stay editable.
func validateOfferPaidBy(tenantID string, docData map[string]interface{}) error {
	modes := splitSKUList(strField(docData, "pay_modes"))
	if len(modes) == 0 {
		return nil
	}
	bad := func(format string, args ...interface{}) error {
		return &ValidationError{Code: "POSOFF-0882", Message: fmt.Sprintf(format, args...)}
	}
	if strField(docData, "offer_type") == offerTypeBonusPoints {
		return bad("Bonus Points are the same however the bill is paid: leave Paid by blank.")
	}
	known := []string{"Cash", "Card", "UPI", PaidByGiftCard, PaidByAdvance, PaidByStoreCredit, PaidByExchange}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return err
	}
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT DISTINCT TRIM(data->>'name') FROM %s.documents
		WHERE doctype = 'POSTender' AND deleted_at IS NULL AND TRIM(COALESCE(data->>'name', '')) <> '' ORDER BY 1`, schema))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return err
		}
		known = append(known, name)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, m := range modes {
		found := false
		for _, k := range known {
			found = found || strings.EqualFold(k, m)
		}
		if !found {
			return bad("%s is not a way of paying here. Use %s.", m, strings.Join(known, ", "))
		}
	}
	return nil
}
