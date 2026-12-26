// engines: offers a vendor pays for, wholly or in part (item 663.9): who pays,
// how much and up to what, and the two reports a claim is made from. Nothing
// is posted: the claim itself is a debit note the accounts team raises.

package engines

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"

	"wholeops_erp/db"
)

// What Offer.vendor_pays can say; vendor_rate is the % or the rupees.
const (
	vendorPaysPct   = "% of the discount"
	vendorPaysPiece = "Rs per piece"
	vendorPaysFixed = "Fixed Rs"
)

func init() {
	params := []ReportParam{{Key: "from", Label: "From", Type: "date"}, {Key: "to", Label: "To", Type: "date"}, {Key: "vendor", Label: "Vendor", Type: "link", Options: "Vendor"}}
	reportQuestions["vendor-claims"] = reportQuestion{"What can we claim from vendors for their offers?",
		"Each offer a vendor pays for: what it gave in these dates less what came back, the vendor's share, and what is left to claim under the vendor's limit. Claim it with a debit note."}
	RegisterReport(ReportDefinition{ID: "vendor-claims", Label: "Vendor claims for offers", Category: "Procurement", Params: params,
		Columns: []ReportColumn{{Key: "vendor", Label: "Vendor"}, {Key: "offer", Label: "Offer"}, {Key: "pays", Label: "Vendor pays"},
			{Key: "bills", Label: "Bills", Total: true}, {Key: "pieces", Label: "Pieces", Total: true}, {Key: "discount", Label: "Discount", Total: true},
			{Key: "gift_cost", Label: "Free items at cost", Total: true, Sensitive: true}, {Key: "share", Label: "Vendor's share", Total: true},
			{Key: "max_claim", Label: "Most they pay"}, {Key: "claim", Label: "To claim", Total: true}},
		StoreKey: "-", ReadTypes: []string{"POSCart", "Offer", "Vendor"},
		Run: func(tenantID string, p map[string]string) ([]map[string]interface{}, error) {
			return VendorClaims(tenantID, p["from"], p["to"], p["vendor"])
		}})
	reportQuestions["vendor-claim-bills"] = reportQuestion{"Which bills are behind a vendor claim?",
		"Every bill and return with an offer a vendor pays for, to send with the claim: the pieces, the discount and the free items at cost."}
	RegisterReport(ReportDefinition{ID: "vendor-claim-bills", Label: "Vendor claim bills", Category: "Procurement", Params: params,
		Columns: []ReportColumn{{Key: "date", Label: "Date"}, {Key: "bill", Label: "Bill"}, {Key: "what", Label: "What"}, {Key: "store", Label: "Store"},
			{Key: "vendor", Label: "Vendor"}, {Key: "offer", Label: "Offer"}, {Key: "pieces", Label: "Pieces", Total: true},
			{Key: "discount", Label: "Discount", Total: true}, {Key: "gift_cost", Label: "Free items at cost", Total: true, Sensitive: true}},
		StoreKey: "store", ReadTypes: []string{"POSCart", "Offer", "Vendor"},
		Run: func(tenantID string, p map[string]string) ([]map[string]interface{}, error) {
			return VendorClaimBills(tenantID, p["from"], p["to"], p["vendor"])
		}})
}

// validateOfferFunding checks what an offer says its vendor pays.
func validateOfferFunding(docData map[string]interface{}) error {
	bad := func(format string, args ...interface{}) error {
		return &ValidationError{Code: "POSOFF-0882", Message: fmt.Sprintf(format, args...)}
	}
	pays, rate, most := strings.TrimSpace(strField(docData, "vendor_pays")), numFromInterface(docData["vendor_rate"]), numFromInterface(docData["vendor_max_claim"])
	if strings.TrimSpace(strField(docData, "vendor")) == "" {
		if rate != 0 || most != 0 {
			return bad("Pick the vendor who pays, or clear what the vendor pays.")
		}
		return nil
	}
	switch {
	case pays != vendorPaysPct && pays != vendorPaysPiece && pays != vendorPaysFixed:
		return bad("Vendor pays must be %s, %s or %s.", vendorPaysPct, vendorPaysPiece, vendorPaysFixed)
	case rate <= 0:
		return bad("Enter how much the vendor pays.")
	case pays == vendorPaysPct && rate > 100:
		return bad("A vendor pays 100%% of the discount at most.")
	case most < 0:
		return bad("The most a vendor pays cannot be below 0.")
	}
	return nil
}

// vendorGiven is what one offer gave: a bill's, or a sum of them.
type vendorGiven struct {
	bills, pieces  int
	discount, gift int64
}

func (g *vendorGiven) add(o vendorGiven) {
	g.bills, g.pieces, g.discount, g.gift = g.bills+o.bills, g.pieces+o.pieces, g.discount+o.discount, g.gift+o.gift
}

// fundedOffer is an offer with a vendor behind it.
type fundedOffer struct {
	id, name, vendor, vendorName, pays string
	rate                               float64
	most                               int64
}

func (o *fundedOffer) words() string {
	n := strings.TrimSuffix(fmt.Sprintf("%.2f", o.rate), ".00")
	switch o.pays {
	case vendorPaysPct:
		return n + vendorPaysPct
	case vendorPaysPiece:
		return "Rs " + n + " a piece"
	}
	return "Rs " + n + " in all"
}

// share is the vendor's part of g, before the most they pay.
func (o *fundedOffer) share(g vendorGiven) int64 {
	switch {
	case o.pays == vendorPaysPct:
		return int64(math.Round(float64(g.discount+g.gift) * o.rate / 100))
	case o.pays == vendorPaysPiece:
		return int64(g.pieces) * RupeesToPaise(o.rate)
	case g.bills > 0:
		return RupeesToPaise(o.rate)
	}
	return 0
}

func (o *fundedOffer) claim(g vendorGiven) int64 {
	s := max(o.share(g), 0)
	if o.most > 0 && s > o.most {
		s = o.most
	}
	return s
}

// vendorEvent is one bill, or one return of it, with a funded offer on it.
type vendorEvent struct {
	offer             *fundedOffer
	day, bill, store  string
	isReturn, earlier bool // earlier: before the report's first day
	vendorGiven
}

// vendorSaleLine is a sold line as a claim reads it.
type vendorSaleLine struct {
	SKU          string  `json:"sku"`
	Qty          int     `json:"qty"`
	OfferShare   float64 `json:"offer_share"`
	PromotionRef string  `json:"promotion_ref"`
}

// vendorOnSKU is what an offer gave on one item of a bill.
type vendorOnSKU struct {
	sold, pieces   int
	discount, gift int64
}

// vendorSplit is an offer's part of a bill, by item. The bill keeps each
// offer's share of each line (AppliedOffer.LinePaise); on a bill from before
// that, the discount follows the lines' own offer shares.
func vendorSplit(offerID string, applied []AppliedOffer, lines []vendorSaleLine, unitCost map[string]float64) map[string]*vendorOnSKU {
	out := map[string]*vendorOnSKU{}
	on := false
	at := func(sku string) *vendorOnSKU {
		if out[sku] == nil {
			out[sku] = &vendorOnSKU{}
		}
		return out[sku]
	}
	for _, l := range lines {
		at(l.SKU).sold += l.Qty
	}
	for _, a := range applied {
		if a.OfferID != offerID {
			continue
		}
		shares := a.LinePaise
		if len(shares) != len(lines) {
			weights := make([]int64, len(lines))
			for i, l := range lines {
				weights[i] = RupeesToPaise(l.OfferShare)
			}
			shares = allocatePaise(RupeesToPaise(a.Discount), weights)
		}
		for i, s := range shares {
			if s > 0 {
				on = true
				o := at(lines[i].SKU)
				o.discount += s
				o.pieces += lines[i].Qty
			}
		}
	}
	for _, l := range lines {
		for _, ref := range strings.Split(l.PromotionRef, ",") {
			if strings.TrimSpace(ref) == offerID {
				on = true
				o := at(l.SKU)
				o.pieces += l.Qty
				o.gift += int64(math.Round(unitCost[l.SKU] * float64(l.Qty)))
				break
			}
		}
	}
	if !on {
		return nil
	}
	return out
}

// vendorEvents reads every bill and return up to `to` with an offer a vendor
// pays for, oldest first.
func vendorEvents(tenantID, from, to, vendor string) ([]vendorEvent, error) {
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	offers := map[string]*fundedOffer{}
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT o.id, COALESCE(NULLIF(o.data->>'name', ''), o.id), o.data->>'vendor', COALESCE(NULLIF(v.data->>'name', ''), NULLIF(v.data->>'vendor_name', ''), o.data->>'vendor'),
		       COALESCE(o.data->>'vendor_pays', ''), COALESCE(%[2]s, 0), COALESCE(%[3]s, 0)
		  FROM %[1]s.documents o LEFT JOIN %[1]s.documents v ON v.id = o.data->>'vendor' AND v.doctype = 'Vendor'
		 WHERE o.doctype = 'Offer' AND COALESCE(o.data->>'vendor', '') <> '' AND ($1 = '' OR o.data->>'vendor' = $1)`,
		schema, crmNumSQL("o.data->>'vendor_rate'"), crmNumSQL("o.data->>'vendor_max_claim'")), strings.TrimSpace(vendor))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		o := &fundedOffer{}
		var most float64
		if err := rows.Scan(&o.id, &o.name, &o.vendor, &o.vendorName, &o.pays, &o.rate, &most); err != nil {
			return nil, err
		}
		o.most = RupeesToPaise(most)
		offers[o.id] = o
	}
	if err := rows.Err(); err != nil || len(offers) == 0 {
		return nil, err
	}

	// A return before `to` is of a bill before `to`. Its own day counts, so a
	// month already claimed never changes.
	where, args := reportDayRange("b.created_at", "", to, []interface{}{strings.TrimSpace(from)})
	returnWhere, args := reportDayRange("r.created_at", "", to, args)
	early := func(col string) string {
		return fmt.Sprintf(`(CASE WHEN $1 = '' THEN FALSE ELSE %s < public.erp_day_start(NULLIF($1, '')::date) END)`, col)
	}
	bills, err := db.DB.Query(fmt.Sprintf(`
		SELECT to_char(b.created_at, 'YYYY-MM-DD'), %[2]s, COALESCE(NULLIF(b.data->>'bill_number', ''), b.id), COALESCE(b.data->>'location', ''),
		       COALESCE(b.data->'applied_offers', '[]'::jsonb), %[3]s, COALESCE(b.data->'sale_costs', '[]'::jsonb),
		       COALESCE((SELECT jsonb_agg(jsonb_build_object('day', to_char(r.created_at, 'YYYY-MM-DD'), 'earlier', %[4]s, 'items', %[5]s) ORDER BY r.created_at, r.id)
		                   FROM %[1]s.documents r WHERE r.doctype = 'ReturnRequest' AND r.deleted_at IS NULL AND r.data->>'original_order_id' = b.id
		                    AND r.status IN ('Approved', 'Received', 'QC Complete', 'Closed')%[6]s), '[]'::jsonb)
		  FROM %[1]s.documents b
		 WHERE b.doctype = 'POSCart' AND b.status IN ('Paid', 'Settled') AND b.deleted_at IS NULL%[7]s
		   AND (jsonb_array_length(CASE WHEN jsonb_typeof(b.data->'applied_offers') = 'array' THEN b.data->'applied_offers' ELSE '[]'::jsonb END) > 0
		        OR jsonb_path_exists(b.data, '$.items[*].promotion_ref ? (@ != "")'))
		 ORDER BY b.created_at, b.id`,
		schema, early("b.created_at"), crmItemsSQL("b"), early("r.created_at"), crmItemsSQL("r"), returnWhere, where), args...)
	if err != nil {
		return nil, err
	}
	defer bills.Close()
	ids := sortedStringKeys(offers)
	var out []vendorEvent
	for bills.Next() {
		var day, bill, store string
		var earlier bool
		var appliedRaw, itemsRaw, costsRaw, returnsRaw []byte
		if err := bills.Scan(&day, &earlier, &bill, &store, &appliedRaw, &itemsRaw, &costsRaw, &returnsRaw); err != nil {
			return nil, err
		}
		var applied []AppliedOffer
		var lines []vendorSaleLine
		var costs []struct {
			SKU   string  `json:"sku"`
			Qty   float64 `json:"qty"`
			Value float64 `json:"value_paise"`
		}
		var returns []struct {
			Day     string           `json:"day"`
			Earlier bool             `json:"earlier"`
			Items   []vendorSaleLine `json:"items"`
		}
		_ = json.Unmarshal(appliedRaw, &applied)
		_ = json.Unmarshal(itemsRaw, &lines)
		_ = json.Unmarshal(costsRaw, &costs)
		_ = json.Unmarshal(returnsRaw, &returns)
		unitCost := map[string]float64{}
		for _, c := range costs {
			if c.Qty > 0 {
				unitCost[c.SKU] = c.Value / c.Qty
			}
		}
		for _, id := range ids {
			split := vendorSplit(id, applied, lines, unitCost)
			if split == nil {
				continue
			}
			sale := vendorEvent{offer: offers[id], day: day, bill: bill, store: store, earlier: earlier, vendorGiven: vendorGiven{bills: 1}}
			for _, s := range split {
				sale.add(vendorGiven{pieces: s.pieces, discount: s.discount, gift: s.gift})
			}
			out = append(out, sale)
			back := map[string]int{} // how many of each item came back so far
			for _, r := range returns {
				e := vendorEvent{offer: offers[id], day: r.Day, bill: bill, store: store, isReturn: true, earlier: r.Earlier}
				for _, l := range r.Items {
					s := split[l.SKU]
					if s == nil || s.sold <= 0 {
						continue
					}
					was := back[l.SKU]
					now := min(was+l.Qty, s.sold)
					back[l.SKU] = now
					// Each part is what is back now less what was back before, so
					// returning it all takes back exactly what was given.
					part := func(total int64) int64 { return total*int64(was)/int64(s.sold) - total*int64(now)/int64(s.sold) }
					e.add(vendorGiven{pieces: int(part(int64(s.pieces))), discount: part(s.discount), gift: part(s.gift)})
				}
				if e.pieces != 0 || e.discount != 0 || e.gift != 0 {
					out = append(out, e)
				}
			}
		}
	}
	return out, bills.Err()
}

// VendorClaims is one row per offer. The most a vendor pays is for the whole
// offer, so a claim is what is due up to `to` less what was due before `from`:
// claims made month by month never pass it.
func VendorClaims(tenantID, from, to, vendor string) ([]map[string]interface{}, error) {
	events, err := vendorEvents(tenantID, from, to, vendor)
	if err != nil {
		return nil, err
	}
	type sums struct{ before, inside, all vendorGiven }
	byOffer := map[*fundedOffer]*sums{}
	var order []*fundedOffer
	for _, e := range events {
		s := byOffer[e.offer]
		if s == nil {
			s = &sums{}
			byOffer[e.offer], order = s, append(order, e.offer)
		}
		s.all.add(e.vendorGiven)
		if e.earlier {
			s.before.add(e.vendorGiven)
		} else {
			s.inside.add(e.vendorGiven)
		}
	}
	sort.SliceStable(order, func(i, j int) bool {
		if order[i].vendorName != order[j].vendorName {
			return order[i].vendorName < order[j].vendorName
		}
		return order[i].name < order[j].name
	})
	out := []map[string]interface{}{}
	for _, o := range order {
		s := byOffer[o]
		if s.inside == (vendorGiven{}) {
			continue
		}
		row := map[string]interface{}{"vendor": o.vendorName, "offer": o.name, "pays": o.words(), "bills": s.inside.bills, "pieces": s.inside.pieces,
			"discount": PaiseToRupees(s.inside.discount), "gift_cost": PaiseToRupees(s.inside.gift),
			"share": PaiseToRupees(o.share(s.all) - o.share(s.before)), "max_claim": "", "claim": PaiseToRupees(o.claim(s.all) - o.claim(s.before))}
		if o.most > 0 {
			row["max_claim"] = PaiseToRupees(o.most)
		}
		out = append(out, row)
	}
	return out, nil
}

// VendorClaimBills is the bills and returns behind VendorClaims, newest first.
func VendorClaimBills(tenantID, from, to, vendor string) ([]map[string]interface{}, error) {
	events, err := vendorEvents(tenantID, from, to, vendor)
	if err != nil {
		return nil, err
	}
	out := []map[string]interface{}{}
	for i := len(events) - 1; i >= 0; i-- {
		e := events[i]
		if e.earlier {
			continue
		}
		what := "Sale"
		if e.isReturn {
			what = "Return"
		}
		out = append(out, map[string]interface{}{"date": e.day, "bill": e.bill, "what": what, "store": e.store, "vendor": e.offer.vendorName, "offer": e.offer.name,
			"pieces": e.pieces, "discount": PaiseToRupees(e.discount), "gift_cost": PaiseToRupees(e.gift)})
	}
	return out, nil
}
