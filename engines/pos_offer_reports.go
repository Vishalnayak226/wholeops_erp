// engines: what the offers, the coupons and the referrals brought in (item
// 663.7). Three reports in the report catalog, on the bills as sold.

package engines

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"wholeops_erp/db"
)

func init() {
	dates := []ReportParam{{Key: "from", Label: "From", Type: "date"}, {Key: "to", Label: "To", Type: "date"}}
	reportQuestions["offer-results"] = reportQuestion{"Which offers work?",
		"Each offer in each store: the bills it was on, what it took off, what those bills sold, came back and left as margin, and the budget still unspent. A bill with two offers is in both rows, so only the discount adds up."}
	RegisterReport(ReportDefinition{ID: "offer-results", Label: "Offer results", Category: "Sales", Params: dates,
		Columns: []ReportColumn{{Key: "offer", Label: "Offer"}, {Key: "type", Label: "Type"}, {Key: "status", Label: "Status"}, {Key: "store", Label: "Store"},
			{Key: "bills", Label: "Bills"}, {Key: "customers", Label: "Customers"}, {Key: "discount", Label: "Discount", Total: true},
			{Key: "free_items", Label: "Free items", Total: true}, {Key: "sales", Label: "Sales on those bills"}, {Key: "returned", Label: "Returned"},
			{Key: "discount_pct", Label: "Discount %"}, {Key: "cost", Label: "Cost", Sensitive: true}, {Key: "margin", Label: "Margin", Sensitive: true},
			{Key: "budget", Label: "Budget"}, {Key: "budget_left", Label: "Budget left"}},
		StoreKey: "store", ReadTypes: []string{"POSCart", "Offer"},
		Run: func(tenantID string, p map[string]string) ([]map[string]interface{}, error) {
			return OfferResults(tenantID, p["from"], p["to"])
		}})
	reportQuestions["coupons-by-batch"] = reportQuestion{"How many coupons came back?",
		"Each batch of coupons, and each coupon made by itself: how many were given out, used, still live and ran out unused, and what they took off at the till. The dates are when the coupons were made."}
	RegisterReport(ReportDefinition{ID: "coupons-by-batch", Label: "Coupons by batch", Category: "CRM", ModuleKey: "crm_loyalty", Params: dates,
		Columns: []ReportColumn{{Key: "made", Label: "Made"}, {Key: "batch", Label: "Batch or code"}, {Key: "gives", Label: "Gives"}, {Key: "expires", Label: "Expires"},
			{Key: "coupons", Label: "Coupons", Total: true}, {Key: "used", Label: "Used", Total: true}, {Key: "used_pct", Label: "Used %"}, {Key: "uses", Label: "Times used", Total: true},
			{Key: "live", Label: "Live, unused", Total: true}, {Key: "expired", Label: "Ran out unused", Total: true}, {Key: "off", Label: "Not active", Total: true},
			{Key: "discount", Label: "Discount at the till", Total: true}, {Key: "sales", Label: "Sales on those bills"}},
		StoreKey: "-", ReadTypes: []string{"Voucher"},
		Run: func(tenantID string, p map[string]string) ([]map[string]interface{}, error) {
			return CouponsByBatch(tenantID, p["from"], p["to"])
		}})
	reportQuestions["referral-steps"] = reportQuestion{"Do referrals bring customers?",
		"The friends referred in these dates, step by step: how many joined, bought, earned the referrer a reward and used their coupons, and what they spent."}
	RegisterReport(ReportDefinition{ID: "referral-steps", Label: "Referral steps", Category: "CRM", ModuleKey: "crm_loyalty", Params: dates,
		Columns: []ReportColumn{{Key: "step", Label: "Step"}, {Key: "count", Label: "How many"}, {Key: "pct", Label: "% of friends"},
			{Key: "sales", Label: "Sales"}, {Key: "discount", Label: "Discount"}},
		StoreKey: "-", ReadTypes: []string{"Customer"},
		Run: func(tenantID string, p map[string]string) ([]map[string]interface{}, error) {
			return ReferralSteps(tenantID, p["from"], p["to"])
		}})
}

// reportDayRange is a date range on col, in the client's own days.
func reportDayRange(col, from, to string, args []interface{}) (string, []interface{}) {
	where := ""
	if from = strings.TrimSpace(from); from != "" {
		args = append(args, from)
		where += fmt.Sprintf(" AND %s >= public.erp_day_start($%d::date)", col, len(args))
	}
	if to = strings.TrimSpace(to); to != "" {
		args = append(args, to)
		where += fmt.Sprintf(" AND %s < public.erp_day_start($%d::date + 1)", col, len(args))
	}
	return where, args
}

// reportPct is part as a % of whole; blank when there is no whole.
func reportPct(part, whole float64) interface{} {
	if p := pctOf(part, whole); p != nil {
		return *p
	}
	return ""
}

// OfferResults is one row per offer and store, the biggest discount first,
// then each live offer no bill has used.
func OfferResults(tenantID, from, to string) ([]map[string]interface{}, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	type offer struct {
		rule   offerRule
		status string
		used   bool
	}
	offers := map[string]*offer{}
	rows, err := db.DB.Query(fmt.Sprintf(`SELECT id, status, data FROM %s.documents WHERE doctype = 'Offer' AND deleted_at IS NULL`, schema))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, status string
		var raw []byte
		if err := rows.Scan(&id, &status, &raw); err != nil {
			return nil, err
		}
		var d map[string]interface{}
		if json.Unmarshal(raw, &d) == nil {
			offers[id] = &offer{rule: offerRuleFrom(id, d), status: status}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	type result struct {
		id, name, typ, store                      string
		bills                                     int
		customers                                 map[string]bool
		discount, free, sales, returned, tax, net float64
		cost                                      int64
	}
	found := map[string]*result{}
	where, args := reportDayRange("b.created_at", from, to, nil)
	bills, err := db.DB.Query(fmt.Sprintf(`
		SELECT COALESCE(b.data->>'location', ''), COALESCE(b.data->>'customer_id', ''), COALESCE(%[2]s, 0), COALESCE(%[3]s, 0),
		       COALESCE(b.data->'applied_offers', '[]'::jsonb), %[4]s,
		       COALESCE((SELECT SUM(COALESCE(%[5]s, 0)) FROM jsonb_array_elements(CASE WHEN jsonb_typeof(b.data->'sale_costs') = 'array' THEN b.data->'sale_costs' ELSE '[]'::jsonb END) c), 0)::bigint,
		       COALESCE((SELECT SUM(COALESCE(%[6]s, 0)) FROM %[1]s.documents r WHERE r.doctype = 'ReturnRequest' AND r.deleted_at IS NULL
		           AND r.data->>'original_order_id' = b.id AND r.status IN ('Approved', 'Received', 'QC Complete', 'Closed')), 0)
		  FROM %[1]s.documents b
		 WHERE b.doctype = 'POSCart' AND b.status IN ('Paid', 'Settled') AND b.deleted_at IS NULL%[7]s
		   AND (jsonb_array_length(CASE WHEN jsonb_typeof(b.data->'applied_offers') = 'array' THEN b.data->'applied_offers' ELSE '[]'::jsonb END) > 0
		        OR jsonb_path_exists(b.data, '$.items[*].promotion_ref ? (@ != "")'))`,
		schema, crmBillAmountSQL("b"), crmNumSQL("b.data->'gst_breakdown'->>'total_tax'"), crmItemsSQL("b"),
		crmNumSQL("c->>'value_paise'"), crmNumSQL("r.data->>'total_refund_eligible'"), where), args...)
	if err != nil {
		return nil, err
	}
	defer bills.Close()
	for bills.Next() {
		var store, customer string
		var sales, tax, returned float64
		var cost int64
		var appliedRaw, itemsRaw []byte
		if err := bills.Scan(&store, &customer, &sales, &tax, &appliedRaw, &itemsRaw, &cost, &returned); err != nil {
			return nil, err
		}
		var applied []AppliedOffer
		var items []struct {
			Qty          float64 `json:"qty"`
			PromotionRef string  `json:"promotion_ref"`
		}
		_ = json.Unmarshal(appliedRaw, &applied)
		_ = json.Unmarshal(itemsRaw, &items)
		onBill := map[string]*result{}
		at := func(id, name, typ string) *result {
			key := id + "\x00" + store
			r := found[key]
			if r == nil {
				r = &result{id: id, name: name, typ: typ, store: store, customers: map[string]bool{}}
				found[key] = r
			}
			if onBill[key] == nil { // the bill counts once however the offer shows on it
				onBill[key] = r
				r.bills++
				r.sales, r.tax, r.returned, r.cost = r.sales+sales, r.tax+tax, r.returned+returned, r.cost+cost
				if customer != "" {
					r.customers[customer] = true
				}
			}
			return r
		}
		for _, a := range applied {
			if a.OfferType != OfferTypeManual && a.OfferType != OfferTypeVoucher && a.OfferID != "" {
				at(a.OfferID, a.Name, a.OfferType).discount += a.Discount
			}
		}
		for _, l := range items {
			for _, ref := range strings.Split(l.PromotionRef, ",") {
				if ref = strings.TrimSpace(ref); ref != "" && offers[ref] != nil {
					at(ref, offers[ref].rule.name, offers[ref].rule.offerType).free += l.Qty
				}
			}
		}
	}
	if err := bills.Err(); err != nil {
		return nil, err
	}

	out := []map[string]interface{}{}
	add := func(r *result) error {
		row := map[string]interface{}{"offer": r.name, "type": r.typ, "status": "Deleted", "store": r.store, "bills": r.bills, "customers": len(r.customers),
			"discount": round2(r.discount), "free_items": r.free, "sales": round2(r.sales), "returned": round2(r.returned),
			"discount_pct": reportPct(r.discount, r.sales+r.discount), "cost": PaiseToRupees(r.cost), "margin": round2(r.sales - r.tax - PaiseToRupees(r.cost)),
			"budget": "", "budget_left": ""}
		if o := offers[r.id]; o != nil {
			row["offer"], row["type"], row["status"] = firstNonEmpty(o.rule.name, r.name, r.id), o.rule.offerType, o.status
			if o.rule.budget > 0 {
				given, err := offerGiven(db.DB, schema, o.rule, "")
				if err != nil {
					return err
				}
				row["budget"], row["budget_left"] = o.rule.budget, round2(max(o.rule.budget-given, 0))
			}
			o.used = true
		}
		out = append(out, row)
		return nil
	}
	for _, key := range sortedStringKeys(found) {
		if err := add(found[key]); err != nil {
			return nil, err
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i]["discount"].(float64) > out[j]["discount"].(float64) })
	for _, id := range sortedStringKeys(offers) {
		if o := offers[id]; !o.used && o.status == "Active" {
			if err := add(&result{id: id, name: o.rule.name}); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// CouponsByBatch is one row per batch, a coupon made alone being its own.
func CouponsByBatch(tenantID, from, to string) ([]map[string]interface{}, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	where, args := reportDayRange("v.created_at", from, to, nil)
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT to_char(v.created_at, 'YYYY-MM-DD'), COALESCE(NULLIF(v.data->>'batch', ''), v.data->>'code', v.id), COALESCE(v.data->>'code', ''), %s,
		       COALESCE(v.data->>'expiry_date', ''), COALESCE(v.data->>'expiry_date', '') <> '' AND left(v.data->>'expiry_date', 10) < public.erp_today()::text,
		       COALESCE(%s, 0)::int, v.status
		  FROM %s.documents v WHERE v.doctype = 'Voucher' AND v.deleted_at IS NULL%s ORDER BY v.created_at DESC, v.id`,
		couponGivesSQL(schema), crmNumSQL("v.data->>'used_count'"), schema, where), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type batch struct {
		row                                      map[string]interface{}
		coupons, used, uses, live, expired, off_ int
		discount                                 int64
		sales                                    float64
	}
	var order []*batch
	byKey, byCode := map[string]*batch{}, map[string]*batch{}
	for rows.Next() {
		var made, key, code, gives, expires, status string
		var past bool
		var uses int
		if err := rows.Scan(&made, &key, &code, &gives, &expires, &past, &uses, &status); err != nil {
			return nil, err
		}
		b := byKey[key]
		if b == nil {
			b = &batch{row: map[string]interface{}{"made": made, "batch": key, "gives": gives, "expires": expires}}
			byKey[key], order = b, append(order, b)
		}
		byCode[strings.ToUpper(code)] = b
		b.coupons++
		b.uses += uses
		switch {
		case uses > 0:
			b.used++
		case past || status == "Expired":
			b.expired++
		case status == "Active":
			b.live++
		default:
			b.off_++
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(order) == 0 {
		return []map[string]interface{}{}, nil
	}

	// A coupon is never used before it is made, so the bills start there.
	billWhere, billArgs := reportDayRange("b.created_at", from, "", nil)
	billArgs = append(billArgs, OfferTypeVoucher)
	bills, err := db.DB.Query(fmt.Sprintf(`SELECT COALESCE(%s, 0), COALESCE(b.data->'applied_offers', '[]'::jsonb), %s
		  FROM %s.documents b WHERE b.doctype = 'POSCart' AND b.status IN ('Paid', 'Settled') AND b.deleted_at IS NULL%s
		   AND (jsonb_path_exists(b.data, '$.applied_offers[*] ? (@.offer_type == $kind || @.voucher != "")', jsonb_build_object('kind', $%d::text))
		        OR jsonb_path_exists(b.data, '$.items[*].promotion_code ? (@ != "")'))`,
		crmBillAmountSQL("b"), crmItemsSQL("b"), schema, billWhere, len(billArgs)), billArgs...)
	if err != nil {
		return nil, err
	}
	defer bills.Close()
	for bills.Next() {
		var sales float64
		var appliedRaw, itemsRaw []byte
		if err := bills.Scan(&sales, &appliedRaw, &itemsRaw); err != nil {
			return nil, err
		}
		var applied []AppliedOffer
		var items []posCartLine
		_ = json.Unmarshal(appliedRaw, &applied)
		_ = json.Unmarshal(itemsRaw, &items)
		for _, u := range couponUses(applied, items) {
			if b := byCode[strings.ToUpper(u.Code)]; b != nil {
				b.discount += u.DiscountPaise
				b.sales += sales
			}
		}
	}
	if err := bills.Err(); err != nil {
		return nil, err
	}
	out := make([]map[string]interface{}, 0, len(order))
	for _, b := range order {
		for k, v := range map[string]interface{}{"coupons": b.coupons, "used": b.used, "used_pct": reportPct(float64(b.used), float64(b.coupons)), "uses": b.uses,
			"live": b.live, "expired": b.expired, "off": b.off_, "discount": PaiseToRupees(b.discount), "sales": round2(b.sales)} {
			b.row[k] = v
		}
		out = append(out, b.row)
	}
	return out, nil
}

// ReferralSteps follows the friends referred in the dates from joining to
// both coupons being used.
func ReferralSteps(tenantID, from, to string) ([]map[string]interface{}, error) {
	schema, err := crmSchema(tenantID)
	if err != nil {
		return nil, err
	}
	where, args := reportDayRange("r.created_at", from, to, nil)
	coupon := func(col string) string {
		return fmt.Sprintf(`EXISTS (SELECT 1 FROM %s.documents v WHERE v.id = r.%s AND v.doctype = 'Voucher' AND COALESCE(%s, 0) > 0)`, schema, col, crmNumSQL("v.data->>'used_count'"))
	}
	var friends, referrers, bought, rewarded, welcomeUsed, rewardUsed, held, cancelled int
	var sales, given float64
	if err := db.DB.QueryRow(fmt.Sprintf(`
		WITH f AS (
		  SELECT r.referrer_id, r.status, b.id AS bill, COALESCE(%[2]s, 0) AS sales, COALESCE(%[3]s, 0) AS given,
		         %[4]s AS welcome_used, %[5]s AS reward_used
		    FROM %[1]s.crm_referrals r
		    LEFT JOIN %[1]s.documents b ON b.id = r.first_bill_id AND b.doctype = 'POSCart' AND b.status = 'Paid' AND b.deleted_at IS NULL
		   WHERE TRUE%[6]s)
		SELECT COUNT(*), COUNT(DISTINCT referrer_id), COUNT(bill), COUNT(*) FILTER (WHERE status = 'Released'),
		       COUNT(*) FILTER (WHERE welcome_used), COUNT(*) FILTER (WHERE reward_used),
		       COUNT(*) FILTER (WHERE status = 'Flagged'), COUNT(*) FILTER (WHERE status IN ('Cancelled', 'Rejected')),
		       COALESCE(SUM(sales), 0), COALESCE(SUM(given) FILTER (WHERE bill IS NOT NULL), 0) FROM f`,
		schema, crmBillAmountSQL("b"), crmNumSQL("b.data->>'offer_discount'"), coupon("welcome_coupon_id"), coupon("reward_coupon_id"), where), args...).
		Scan(&friends, &referrers, &bought, &rewarded, &welcomeUsed, &rewardUsed, &held, &cancelled, &sales, &given); err != nil {
		return nil, err
	}
	row := func(step string, n int, ofFriends bool) map[string]interface{} {
		r := map[string]interface{}{"step": step, "count": n, "pct": "", "sales": "", "discount": ""}
		if ofFriends {
			r["pct"] = reportPct(float64(n), float64(friends))
		}
		return r
	}
	first := row("Friends who bought", bought, true)
	first["sales"], first["discount"] = round2(sales), round2(given)
	return []map[string]interface{}{
		row("Customers who referred", referrers, false),
		row("Friends who joined", friends, true),
		first,
		row("Friends who used their welcome coupon", welcomeUsed, true),
		row("Rewards given to the referrer", rewarded, true),
		row("Reward coupons used", rewardUsed, true),
		row("Held for a check", held, true),
		row("Cancelled", cancelled, true),
	}, nil
}
