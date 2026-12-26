// engines: what an offer may cost the business (item 663.6): its use limits
// and its budget, held at the sale itself so two tills cannot pass them
// together, and the margin it must leave on an item.

package engines

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/lib/pq"

	"wholeops_erp/db"
)

func (r offerRule) limited() bool {
	return r.maxUses > 0 || r.maxUsesPerCustomer > 0 || r.budget > 0
}

// offerBillsSQL finds the sold bills an offer was used on, other than $1.
// $2 is offerBillsProbe.
func offerBillsSQL(schema, what string) string {
	return fmt.Sprintf(`SELECT %s FROM %s.documents
		WHERE doctype = 'POSCart' AND status IN ('Paid', 'Settled') AND deleted_at IS NULL
		  AND id <> $1 AND data @> ANY($2::jsonb[])`, what, schema)
}

// offerBillsProbe is what a bill the offer was used on holds: the offer among
// its discounts, or on its free item, alone or as one of several there.
func offerBillsProbe(rule offerRule) interface{} {
	probe := func(list, key string, value interface{}) string {
		b, _ := json.Marshal(map[string]interface{}{list: []map[string]interface{}{{key: value}}})
		return string(b)
	}
	if rule.offerType == offerTypeGiftWithPurchase {
		return pq.Array([]string{probe("items", "promotion_ref", rule.id), probe("items", "promotion_refs", []string{rule.id})})
	}
	return pq.Array([]string{probe("applied_offers", "offer_id", rule.id)})
}

// offerUsesLeft (215.8) is false once an offer has reached its use limit, in
// total or for this customer. A use is a Paid or Settled bill the offer took
// money off, or gave a gift on; the bill being priced never counts itself. A
// per-customer limit needs a customer on the bill. A count that fails keeps
// the offer off.
func offerUsesLeft(q sqlQueryer, schema string, rule offerRule, customerID, cartNumber string) bool {
	customerID = strings.TrimSpace(customerID)
	if rule.maxUsesPerCustomer > 0 && customerID == "" {
		return false
	}
	sel := offerBillsSQL(schema, "COUNT(*)")
	if rule.maxUses > 0 {
		var n int
		if q.QueryRow(sel, cartNumber, offerBillsProbe(rule)).Scan(&n) != nil || n >= rule.maxUses {
			return false
		}
	}
	if rule.maxUsesPerCustomer > 0 {
		var n int
		if q.QueryRow(sel+` AND data->>'customer_id' = $3`, cartNumber, offerBillsProbe(rule), customerID).Scan(&n) != nil || n >= rule.maxUsesPerCustomer {
			return false
		}
	}
	return true
}

// offerGiven is what an offer has taken off sold bills so far, in rupees.
func offerGiven(q sqlQueryer, schema string, rule offerRule, cartNumber string) (float64, error) {
	var sum float64
	err := q.QueryRow(offerBillsSQL(schema, `COALESCE(SUM((SELECT SUM((o->>'discount')::numeric)
		FROM jsonb_array_elements(data->'applied_offers') o WHERE o->>'offer_id' = $3)), 0)`),
		cartNumber, offerBillsProbe(rule), rule.id).Scan(&sum)
	return sum, err
}

func (r *offerRun) hasUses(rule offerRule) bool {
	if rule.maxUses <= 0 && rule.maxUsesPerCustomer <= 0 {
		return true
	}
	left, known := r.usesLeft[rule.id]
	if !known {
		if schema, err := db.GetTenantSchema(r.tenantID); err == nil {
			left = offerUsesLeft(db.DB, schema, rule, r.input.CustomerID, r.input.CartNumber)
		}
		r.usesLeft[rule.id] = left
	}
	return left
}

// inBudget is false when a discount would take an offer past its budget. The
// budget is a hard stop: the offer goes off rather than give part of itself.
func (r *offerRun) inBudget(rule offerRule, discount float64) bool {
	if rule.budget <= 0 {
		return true
	}
	given, known := r.given[rule.id]
	if !known {
		given = math.Inf(1) // a sum that fails keeps the offer off
		if schema, err := db.GetTenantSchema(r.tenantID); err == nil {
			if sum, err := offerGiven(db.DB, schema, rule, r.input.CartNumber); err == nil {
				given = sum
			}
		}
		r.given[rule.id] = given
	}
	return RupeesToPaise(discount) <= RupeesToPaise(rule.budget-math.Min(given, rule.budget))
}

// keepFloor trims an offer's share of each line so the item still sells at
// its cost plus the margin the offer must leave, GST aside. An item with no
// known cost has no floor. Nothing here tells the till the cost.
func (r *offerRun) keepFloor(rule offerRule, lines []OfferCartLine, shares []int64) {
	if !rule.hasFloor {
		return
	}
	for i, l := range lines {
		if shares[i] <= 0 || l.Qty <= 0 {
			continue
		}
		cost, known := r.floors[l.Sku]
		if !known {
			if c, ok := ResolveQuoteUnitCostPaise(r.tenantID, l.Sku); ok && c > 0 {
				cost = c
				if info, err := GetItemTaxInfo(r.tenantID, l.Sku); err == nil && info.Taxable() && info.GSTRate > 0 {
					cost = int64(math.Ceil(float64(c) * (1 + info.GSTRate/100)))
				}
			}
			r.floors[l.Sku] = cost
		}
		if cost <= 0 {
			continue
		}
		room := l.left - int64(math.Ceil(float64(cost)/(1-rule.floorMargin/100)))*int64(l.Qty)
		if room < 0 {
			room = 0
		}
		if shares[i] > room {
			shares[i] = room
		}
	}
}

// holdOfferLimitsTx (663.6) checks, inside the sale, that every offer on the
// bill still has uses and budget left. Each limited offer is locked until the
// sale commits, so two tills taking its last use go one after the other. A
// sale made offline has already happened and is never refused here.
func holdOfferLimitsTx(tx *sql.Tx, schema string, cart *posCart, cartNumber string) error {
	if cart.OfflineSynced {
		return nil
	}
	discount := map[string]float64{}
	for _, a := range cart.AppliedOffers {
		if a.OfferType != OfferTypeVoucher && a.OfferID != "" {
			discount[a.OfferID] += a.Discount
		}
	}
	for _, l := range cart.Items {
		for _, id := range splitSKUList(l.PromotionRef) {
			discount[id] += 0
		}
	}
	ids := make([]string, 0, len(discount))
	for id := range discount {
		ids = append(ids, id)
	}
	sort.Strings(ids) // one order for every sale, so no two wait on each other
	for _, id := range ids {
		var raw []byte
		err := tx.QueryRow(fmt.Sprintf(`SELECT data FROM %s.documents WHERE id = $1 AND doctype = 'Offer'`, schema), id).Scan(&raw)
		if err == sql.ErrNoRows {
			continue
		} else if err != nil {
			return err
		}
		var data map[string]interface{}
		if err := json.Unmarshal(raw, &data); err != nil {
			return err
		}
		rule := offerRuleFrom(id, data)
		if !rule.limited() {
			continue
		}
		if _, err := tx.Exec(`SELECT pg_advisory_xact_lock(hashtext($1))`, schema+":offer:"+id); err != nil {
			return err
		}
		if !offerUsesLeft(tx, schema, rule, cart.CustomerID, cartNumber) {
			return &ValidationError{Code: "POSOFF-0613", Message: fmt.Sprintf("the offer %s has reached its limit - price the bill again", rule.name)}
		}
		if rule.budget > 0 && discount[id] > 0 {
			given, err := offerGiven(tx, schema, rule, cartNumber)
			if err != nil {
				return err
			}
			if RupeesToPaise(given+discount[id]) > RupeesToPaise(rule.budget) {
				return &ValidationError{Code: "POSOFF-0613", Message: fmt.Sprintf("the offer %s has used up its budget - price the bill again", rule.name)}
			}
		}
	}
	return nil
}

// offerFloor reads "Keep margin %": blank is no floor, 0 is not below cost.
func offerFloor(v interface{}) (bool, float64) {
	if v == nil || strings.TrimSpace(fmt.Sprint(v)) == "" {
		return false, 0
	}
	return true, numFromInterface(v)
}
