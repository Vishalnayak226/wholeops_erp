// engines: makes a batch of coupons with the same terms, on unguessable codes or on a pasted list of own codes.

package engines

// 397.3: Generate makes N coupons with the same terms in one go, each with an
// unguessable code (the campaign alphabet, crmCode), so whoever holds one
// cannot work out the next. The codes come back once, for printing; on the
// list they are masked for a role that does not see coupon codes, because a
// generated code is private (voucherCodePrivate). With approval on (403.4)
// they are made as Draft and each goes to the approver.
//
// 682.1: the codes may be the shop's own instead (a list a printer or a partner
// supplied). Everything else about the batch is the same.

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"wholeops_erp/db"

	"github.com/lib/pq"
)

const couponBatchMax = 500

// CouponBatchInput is one Generate: how many, and the Voucher terms they share.
type CouponBatchInput struct {
	Count int                    `json:"count"`
	Terms map[string]interface{} `json:"terms"`
	// 663.2: how the codes look: the words in front ("DIWALI") and how many
	// random characters follow. Blank means C and 10.
	Prefix string `json:"prefix"`
	Length int    `json:"length"`
	// 682.1: the shop's own codes, one coupon each. Sent (even empty), they
	// decide the count, and Prefix and Length are not used.
	Codes []string `json:"codes"`
}

const (
	couponCodeMinLength = 6
	couponCodeMaxLength = 16
	couponOwnCodeMax    = 40
)

// couponCodeTypable holds a new code to what the till can take: its box splits
// what is typed on spaces and commas, so a code with one could never be used.
func couponCodeTypable(field, code string) error {
	if len(code) > couponOwnCodeMax || strings.IndexFunc(code, func(r rune) bool { return r <= ' ' || r > '~' || r == ',' }) >= 0 {
		return couponErr(field, "code %q: up to %d letters, digits or signs, with no space or comma", code, couponOwnCodeMax)
	}
	return nil
}

// ownCouponCodes reads a pasted list: blank lines dropped, and each code once
// in any letter case, because the till looks a code up without case.
func ownCouponCodes(list []string) ([]string, error) {
	out, seen := []string{}, map[string]bool{}
	for _, c := range list {
		if c = strings.TrimSpace(c); c == "" {
			continue
		}
		if err := couponCodeTypable("codes", c); err != nil {
			return nil, err
		}
		k := strings.ToUpper(c)
		if seen[k] {
			return nil, couponErr("codes", "code %s is in the list twice", c)
		}
		seen[k] = true
		out = append(out, c)
	}
	if len(out) == 0 {
		return nil, couponErr("codes", "paste at least one code")
	}
	return out, nil
}

// ownCouponCodesFree holds the list to codes no coupon or offer uses, naming
// the first few that are taken. The lock keeps two lists sent at the same
// moment from both finding a code free.
func ownCouponCodesFree(tx *sql.Tx, schema string, codes []string) error {
	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock(hashtext($1))`, schema+":coupon-own-codes"); err != nil {
		return err
	}
	upper := make([]string, len(codes))
	for i, c := range codes {
		upper[i] = strings.ToUpper(c)
	}
	rows, err := tx.Query(fmt.Sprintf(`SELECT DISTINCT UPPER(CASE doctype WHEN 'Offer' THEN data->>'coupon_code' ELSE data->>'code' END) AS code
		FROM %s.documents WHERE deleted_at IS NULL
		AND ((doctype = 'Voucher' AND UPPER(data->>'code') = ANY($1)) OR (doctype = 'Offer' AND UPPER(data->>'coupon_code') = ANY($1)))
		ORDER BY 1`, schema), pq.Array(upper))
	if err != nil {
		return err
	}
	defer rows.Close()
	taken := []string{}
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return err
		}
		taken = append(taken, c)
	}
	if err := rows.Err(); err != nil || len(taken) == 0 {
		return err
	}
	shown, more := taken, ""
	if len(taken) > 5 {
		shown, more = taken[:5], fmt.Sprintf(" and %d more", len(taken)-5)
	}
	return couponErr("codes", "already used by another coupon or an offer: %s%s", strings.Join(shown, ", "), more)
}

// couponCodeShape reads a batch's code settings.
func couponCodeShape(in CouponBatchInput) (string, int, error) {
	prefix, length := strings.ToUpper(strings.TrimSpace(in.Prefix)), in.Length
	if prefix == "" {
		prefix = "C"
	}
	if length == 0 {
		length = 10
	}
	if len(prefix) > 12 || strings.Trim(prefix, "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-") != "" {
		return "", 0, couponErr("prefix", "the start of the code takes up to 12 letters, digits or -")
	}
	if length < couponCodeMinLength || length > couponCodeMaxLength {
		return "", 0, couponErr("length", "a code needs %d to %d random characters", couponCodeMinLength, couponCodeMaxLength)
	}
	return prefix, length, nil
}

// CouponPrintLine is one generated coupon, with what its printed slip shows.
type CouponPrintLine struct {
	ID   string `json:"id"`
	Code string `json:"code"`
}

// CouponBatch is what Generate made.
type CouponBatch struct {
	Batch   string            `json:"batch"`
	Status  string            `json:"status"`
	Gives   string            `json:"gives"`
	Valid   string            `json:"valid"`
	Terms   []string          `json:"terms"`
	Coupons []CouponPrintLine `json:"coupons"`
}

// couponBatchFields are the terms a batch may set: the coupon rules less the
// code (made here) and the customer (a printed coupon is for whoever holds it).
func couponBatchTerms(in map[string]interface{}) map[string]interface{} {
	out := map[string]interface{}{}
	for _, f := range voucherRuleFields {
		if f.key == "code" || f.key == "customer_id" {
			continue
		}
		if v, ok := in[f.key]; ok && strings.TrimSpace(fmt.Sprint(voucherBlank(v))) != "" {
			out[f.key] = v
		}
	}
	return out
}

// GenerateCoupons makes the batch. The role must be able to create coupons
// and see full codes; the caller checks the first, this checks the second.
func GenerateCoupons(tenantID, userID, username, role string, in CouponBatchInput) (*CouponBatch, error) {
	own := in.Codes != nil
	if own {
		codes, err := ownCouponCodes(in.Codes)
		if err != nil {
			return nil, err
		}
		in.Codes, in.Count = codes, len(codes)
	}
	if in.Count < 1 || in.Count > couponBatchMax {
		return nil, couponErr("count", "make 1 to %d coupons at a time", couponBatchMax)
	}
	if !RoleSeesVoucherCodes(tenantID, role) {
		return nil, couponErr("count", "your role does not see full coupon codes, so it cannot print them (Settings › CRM › Roles that see full coupon codes)")
	}
	prefix, length, err := couponCodeShape(in)
	if err != nil {
		return nil, err
	}
	terms := couponBatchTerms(in.Terms)
	if t := strField(terms, "discount_type"); t != "Flat" && t != voucherTypeOffer {
		terms["discount_type"] = "Percentage"
	}
	if numFromInterface(terms["max_uses"]) <= 0 {
		terms["max_uses"] = 1
	}
	if err := validateVoucherFields(terms); err != nil {
		return nil, err
	}
	if err := checkCouponOffers(tenantID, terms); err != nil {
		return nil, err
	}
	status := "Active"
	approval := VoucherApprovalOn(tenantID)
	if approval {
		if err := voucherApproval.approverSet(tenantID); err != nil {
			return nil, err
		}
		status = "Draft"
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	batch := NewDocID("CPB")
	out := &CouponBatch{Batch: batch, Status: status}
	tx, err := db.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if own {
		if err := ownCouponCodesFree(tx, schema, in.Codes); err != nil {
			return nil, err
		}
	}
	seen := map[string]bool{}
	for i := 0; i < in.Count; i++ {
		TaskProgress(i, in.Count)
		var code string
		if own {
			code = in.Codes[i]
		}
		for try := 0; !own; try++ {
			if try == 20 {
				return nil, fmt.Errorf("could not find a free coupon code")
			}
			if code, err = crmCode(prefix, length); err != nil {
				return nil, err
			}
			if seen[code] {
				continue
			}
			taken, err := voucherCodeTaken(schema, code, "")
			if err != nil {
				return nil, err
			}
			if !taken {
				break
			}
		}
		seen[code] = true
		data := map[string]interface{}{}
		for k, v := range terms {
			data[k] = v
		}
		data["code"], data["status"], data["used_count"], data["generated"], data["batch"] = code, status, 0, true, batch
		id := NewDocID("VCH")
		if _, err := tx.Exec(fmt.Sprintf(`INSERT INTO %s.documents (id, doctype, data, status, created_by) VALUES ($1, 'Voucher', $2, $3, $4)`, schema),
			id, crmJSON(data), status, firstNonEmpty(username, userID)); err != nil {
			return nil, err
		}
		out.Coupons = append(out.Coupons, CouponPrintLine{ID: id, Code: code})
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	kind := "coupons"
	if own {
		kind = "coupons on own codes"
	}
	LogAuditEvent(tenantID, userID, "COUPON_BATCH_GENERATED", "SUCCESS", fmt.Sprintf("%d %s, batch %s, %s", in.Count, kind, batch, status))
	if approval {
		failed := 0
		for _, c := range out.Coupons {
			if err := SubmitForApproval(tenantID, "Voucher", c.ID, userID, role); err != nil {
				failed++
			}
		}
		out.Status = "Pending Approval"
		if failed > 0 {
			out.Status = fmt.Sprintf("Pending Approval (%d stay Draft: submit them from the list)", failed)
			LogAuditEvent(tenantID, userID, "COUPON_SUBMIT_FAILED", "FAILED", fmt.Sprintf("batch %s: %d of %d not submitted", batch, failed, in.Count))
		}
	}
	v := voucherFromData(terms)
	_, out.Valid, out.Terms = couponSlipWords(v)
	out.Gives = newCouponWords(schema).gives(v)
	return out, nil
}

// couponSlipWords is what a printed coupon says: what it gives, when it is
// valid, and its conditions, in a few words each.
func couponSlipWords(v Voucher) (gives, valid string, terms []string) {
	gives = couponValueWords(v.DiscountType, v.DiscountValue, v.MaxDiscount)
	switch {
	case v.ValidFrom != "" && v.ExpiryDate != "":
		valid = v.ValidFrom + " to " + v.ExpiryDate
	case v.ExpiryDate != "":
		valid = "Until " + v.ExpiryDate
	case v.ValidFrom != "":
		valid = "From " + v.ValidFrom
	}
	if v.MinBill > 0 {
		terms = append(terms, fmt.Sprintf("Bill of Rs %.0f or more", v.MinBill))
	}
	switch v.Channel {
	case VoucherChannelPOS:
		terms = append(terms, "In store only")
	case VoucherChannelOnline:
		terms = append(terms, "Online only")
	}
	for _, s := range []struct{ label, list string }{{"Stores", v.Stores}, {"Cities", v.Cities}, {"Brands", v.Brands}, {"Categories", v.Categories}} {
		if strings.TrimSpace(s.list) != "" {
			terms = append(terms, s.label+": "+strings.TrimSpace(s.list))
		}
	}
	if v.NotWithOffers {
		terms = append(terms, "Not with other offers")
	}
	if v.MaxUses > 1 {
		terms = append(terms, fmt.Sprintf("Use %d times", v.MaxUses))
	} else {
		terms = append(terms, "One use")
	}
	return gives, valid, terms
}

// CouponSlip is one existing coupon's printed words (397.3 Print from the
// list). A role that does not see full codes cannot print one.
func CouponSlip(tenantID, role, docID string) (*CouponBatch, error) {
	if !RoleSeesVoucherCodes(tenantID, role) {
		return nil, couponErr("code", "your role does not see full coupon codes, so it cannot print them")
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	var raw []byte
	var status string
	if err := db.DB.QueryRow(fmt.Sprintf(`SELECT data, status FROM %s.documents WHERE id = $1 AND doctype = 'Voucher' AND deleted_at IS NULL`, schema), docID).Scan(&raw, &status); err != nil {
		return nil, couponErr("code", "no such coupon")
	}
	var data map[string]interface{}
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, err
	}
	v := voucherFromData(data)
	out := &CouponBatch{Batch: strField(data, "batch"), Status: status, Coupons: []CouponPrintLine{{ID: docID, Code: v.Code}}}
	_, out.Valid, out.Terms = couponSlipWords(v)
	out.Gives = newCouponWords(schema).gives(v)
	return out, nil
}
