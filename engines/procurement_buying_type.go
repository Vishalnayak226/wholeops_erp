// engines: keeps trading and company buying apart in the purchase reports - the Type filter and its one SQL rule.

package engines

import (
	"fmt"
	"strings"
)

// Item 646.5 (ask 646): "no trading and company buying should be mixed".
// A purchase report shows trading only until its Type filter says Company use
// or All. Trading is everything that is not a Company use purchase: Goods, a
// Service PO and records made before the types. The type sits on the record
// itself (po_kind: typed on a PO and a requisition, taken from the PO by a
// receipt, return and bill - inheritPOKind), and records made before that are
// stamped by the buying-type heal (data_healer_buying_type.go).
//
// A report that answers what is owed, or for the books and tax, keeps
// everything: it is in buyingTypeEverything with its reason.
// TestPurchaseReportsKeepTradingApart walks every report, so a new purchase
// report must pick one of the two.

const (
	buyingTypeKey     = "po_kind"
	buyingTypeTrading = "Trading"
	buyingTypeAll     = "All"
)

// buyingTypeParam is the filter as every purchase report shows it; the first
// option is the default, and a run that names none is Trading too.
var buyingTypeParam = ReportParam{Key: buyingTypeKey, Label: "Type", Type: "select",
	Options: buyingTypeTrading + "," + poKindCompanyUse + "," + buyingTypeAll}

// buyingTypeDoctypes are the records that carry the type and that a catalogue
// report filters by it.
var buyingTypeDoctypes = map[string]bool{"PurchaseOrder": true, "PurchaseRequisition": true, "GRN": true, "PurchaseReturn": true}

// buyingTypeReports are the hand-written purchase reports with the Type filter
// (a catalogue report has it from its source, catSource.typed).
var buyingTypeReports = map[string]bool{
	"grn-register": true, "grn-line-register": true, "grn-invoice-differences": true, "grn-price-changes": true,
	"grn-corrections": true, "grn-po-variance": true, "rejections-by-reason": true, "vendor-scorecard": true,
	"grn-receipt-timing": true, "grn-discrepancy-by-vendor": true, "po-overdue-lines": true, "po-delivery-and-terms": true,
	"vendor-document-transport-register": true,
}

// buyingTypeEverything are the purchase reports that keep both, and why.
var buyingTypeEverything = map[string]string{
	"sold-before-due":           "lists trading receipts only: nothing bought for our own use is sold",
	"grn-payments":              "what is owed on receipts, whatever was bought",
	"grn-waiting":               "a work queue: a company receipt waits for someone too",
	"grn-in-receiving":          "units on the shelf waiting to post",
	"po-commitments":            "money committed to vendors",
	"vendor-ledger":             "the vendor's account",
	"memo-stock":                "goods held for a vendor",
	"grn-not-billed":            "what is owed on receipts, whatever was bought",
	"grni":                      "ties to the ledger's goods received not invoiced",
	"grni-by-type":              "shows both types side by side (646.14)",
	"expected-arrivals":         "the gate and the store take in both",
	"gate-entries-no-grn":       "a control on every gate entry",
	"goods-before-po":           "a control on every receipt",
	"vendor-invoices-before-po": "a control on every vendor bill",
	"vendor-lead-time":          "how fast the vendor delivers, by item",
	"open-to-buy":               "counts stock buying only, by its own rule",
	"rfq-comparison":            "one RFQ's quotes, picked by its number",
	"backorder-list":            "customers' orders waiting for stock",
	"dropship-open-lines":       "customers' orders the vendor ships",
	"company-requisitions":      "company buying only (646.6)",
	"company-po-register":       "company buying only (646.6)",
	"company-receipts":          "company buying only (646.6)",
	"company-spend":             "company buying only (646.6)",
	"company-budget":            "company buying only (646.6)",
	"company-assets":            "company buying only (646.6)",
	"company-depreciation":      "company buying only (646.6)",
	"vendor-claims":             "from sales bills: a vendor's share of an offer (663.9)",
	"vendor-claim-bills":        "from sales bills: a vendor's share of an offer (663.9)",
}

// buyingTypeWanted reads the filter: "trading" (blank too), "company" or "all".
func buyingTypeWanted(params map[string]string) string {
	switch v := strings.TrimSpace(params[buyingTypeKey]); {
	case strings.EqualFold(v, buyingTypeAll):
		return "all"
	case strings.EqualFold(v, poKindCompanyUse):
		return "company"
	}
	return "trading"
}

// companyUseSQL is true for a record whose data (a jsonb expression) is a
// Company use purchase.
func companyUseSQL(data string) string {
	return fmt.Sprintf("LOWER(BTRIM(COALESCE(%s->>'po_kind', ''))) = 'company use'", data)
}

// buyingTypeSQL is "AND ..." for a query over documents, blank for All.
func buyingTypeSQL(data string, params map[string]string) string {
	switch buyingTypeWanted(params) {
	case "all":
		return ""
	case "company":
		return " AND " + companyUseSQL(data)
	}
	return " AND NOT (" + companyUseSQL(data) + ")"
}

// buyingTypeGRNSQL is the same for a table that holds only the receipt's id.
func buyingTypeGRNSQL(schema, grnID string, params map[string]string) string {
	not := " NOT"
	switch buyingTypeWanted(params) {
	case "all":
		return ""
	case "company":
		not = ""
	}
	return fmt.Sprintf(" AND%s EXISTS (SELECT 1 FROM %s.documents bt WHERE bt.doctype = 'GRN' AND bt.id = %s AND %s)",
		not, schema, grnID, companyUseSQL("bt.data"))
}

// buyingTypeShows is the rule on a record already read.
func buyingTypeShows(data map[string]interface{}, params map[string]string) bool {
	switch buyingTypeWanted(params) {
	case "all":
		return true
	case "company":
		return POIsCompanyUse(data)
	}
	return !POIsCompanyUse(data)
}

// typed reports whether a catalogue source's rows carry the type.
func (s *catSource) typed() bool { return s.TypeOf != nil || buyingTypeDoctypes[s.Doctype] }
