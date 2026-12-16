// engines: what one store still has open before it closes for the day.

package engines

import (
	"fmt"
	"strings"
	"time"

	"wholeops_erp/db"
)

// Day end (556.8) asks one question for one store: what is still open? Each
// answer is a line - how many, the oldest, a few numbers - that opens the
// screen which closes it, in the order a store would do them: orders out of
// the door, stock in and out, then the money. With none left the day is
// clear. It is read live and changes nothing; closing a till or sending a
// transfer stays with its own screen and its own checks.
//
// The task inbox (task_inbox_today.go) is the other half: what a person has
// left waiting too long, across their stores.

type dayEndCheck struct {
	Key, Title, View string
	doctype, module  string
	from             string // what is read: the rest of a SELECT over documents, $1 the store
	ref, since       string // a row's number and since when; blank: its code, and when it was made
}

// orderNumber is the number people know a task's order by.
const orderNumber = `COALESCE((SELECT NULLIF(o.data->>'code', '') FROM {schema}.documents o WHERE o.id = documents.data->>'order_id'), NULLIF(data->>'order_id', ''), id)`

var dayEndChecks = []dayEndCheck{
	{Key: "accept", Title: "Orders to accept", View: "oms:pending", doctype: "SalesOrder", module: "oms",
		from: `doctype = 'SalesOrder' AND status = 'Reserved' AND EXISTS (SELECT 1 FROM {schema}.documents l WHERE l.doctype = 'SalesOrderLine'
		   AND l.data->>'order_id' = documents.id AND l.data->>'location_code' = $1 AND l.deleted_at IS NULL)`},
	{Key: "orders", Title: "Orders to pack", View: "oms:online", doctype: "SalesOrder", module: "oms",
		ref:  orderNumber,
		from: `doctype = 'FulfillmentTask' AND status IN ('Pending', 'Picking') AND data->>'location_code' = $1`},
	{Key: "parcels", Title: "Parcels not handed over", View: "oms:ship", doctype: "SalesOrder", module: "oms",
		ref:  orderNumber,
		from: `doctype = 'FulfillmentTask' AND status = 'Packed' AND data->>'location_code' = $1`},
	{Key: "manifests", Title: "Manifests not handed over", View: "oms:manifests", doctype: "Manifest", module: "oms",
		from: `doctype = 'Manifest' AND status = 'Open' AND data->>'location_code' = $1`},
	{Key: "returns", Title: "Returns to check", View: "returns", doctype: "ReturnRequest", module: "oms",
		from: `doctype = 'ReturnRequest' AND status IN ('Approved', 'Received') AND data->>'return_location' = $1`},
	{Key: "send", Title: "Transfers to send", View: "transfers", doctype: "TransferOrder", module: "inventory",
		ref:  `COALESCE(NULLIF(data->>'transfer_number', ''), NULLIF(data->>'code', ''), id)`,
		from: `doctype = 'TransferOrder' AND status IN ('Approved', 'Packed') AND data->>'from_warehouse' = $1`},
	{Key: "receive", Title: "Transfers to receive", View: "transfers", doctype: "TransferOrder", module: "inventory",
		ref:  `COALESCE(NULLIF(data->>'transfer_number', ''), NULLIF(data->>'code', ''), id)`,
		from: `doctype = 'TransferOrder' AND status IN ('Dispatched', 'Partially Received') AND data->>'to_warehouse' = $1`},
	{Key: "receipts", Title: "Receipts not posted", View: "grn", doctype: "GRN", module: "procurement",
		ref: `COALESCE(NULLIF(data->>'code', ''), NULLIF(data->>'grn_no', ''), id)`,
		from: `doctype = 'GRN' AND COALESCE(status, '') NOT IN ('Approved', 'Cancelled', 'Rejected') AND data->>'location' = $1
		   AND (data->>'flow' IS DISTINCT FROM 'steps' OR COALESCE(NULLIF(data->>'grn_step', ''), 'Received') IN ('Received', 'Verified', 'Priced'))`},
	{Key: "counts", Title: "Stock counts not finished", View: "cycle-count", doctype: "CycleCountLine", module: "inventory",
		from: `doctype = 'CycleCountLine' AND status IN ('Draft', 'Recount Requested') AND data->>'location' = $1`},
	{Key: "negative", Title: "Stock below zero", View: "inventory-planning:readiness", doctype: "Item", module: "inventory"},
	{Key: "invoices", Title: "Invoices not posted", View: "sales-invoices", doctype: "SalesInvoice", module: "sales",
		ref:  `COALESCE(NULLIF(data->>'invoice_number', ''), id)`,
		from: `doctype = 'SalesInvoice' AND status = 'Draft' AND data->>'location' = $1`},
	{Key: "held", Title: "Held bills", View: "pos", doctype: "POSCart", module: "sales",
		ref:  `COALESCE(NULLIF(data->>'customer_name', ''), NULLIF(data->>'note', ''), id)`,
		from: `doctype = 'POSHeldBill' AND status = 'Held' AND data->>'location' = $1`},
	{Key: "tills", Title: "Tills to close", View: "pos", doctype: "POSSession", module: "sales",
		ref:  `COALESCE(NULLIF(data->>'cashier', ''), created_by, id)`,
		from: `doctype = 'POSSession' AND status IN ('Open', 'Draft', 'Pending Approval') AND data->>'location' = $1`},
}

// DayEndLine is one thing still open.
type DayEndLine struct {
	Key   string    `json:"key"`
	Title string    `json:"title"`
	View  string    `json:"view"`
	Count int       `json:"count"`
	Refs  string    `json:"refs"`
	Since time.Time `json:"since"`
	// Late is set when the oldest was already open before today.
	Late bool `json:"late,omitempty"`
}

// DayEnd is a store's day: what is open, and what was looked at and is clear.
type DayEnd struct {
	Store  string       `json:"store"`
	Open   []DayEndLine `json:"open"`
	Clear  []string     `json:"clear"`
	Failed []string     `json:"failed,omitempty"` // could not be read: not clear, not known
}

// LoadDayEnd reads a store's day. may says whether the viewer may read a
// record type; a check they may not read is left out, not called clear.
func LoadDayEnd(tenantID, store string, may func(doctype string) bool) (*DayEnd, error) {
	store = strings.TrimSpace(store)
	if store == "" {
		return nil, &ValidationError{Code: "GLOBAL-0019", Message: "choose the store"}
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return nil, err
	}
	out := &DayEnd{Store: store, Open: []DayEndLine{}, Clear: []string{}}
	for _, c := range dayEndChecks {
		if RequireModules(tenantID, c.module) != nil || !may(c.doctype) {
			continue
		}
		line := DayEndLine{Key: c.Key, Title: c.Title, View: c.View}
		if err := c.read(schema, store, &line); err != nil {
			LogSystemError(tenantID, "", "ERROR", "day-end", fmt.Sprintf("%s at %s: %v", c.Key, store, err), "")
			out.Failed = append(out.Failed, c.Title)
			continue
		}
		if line.Count == 0 {
			out.Clear = append(out.Clear, c.Title)
			continue
		}
		out.Open = append(out.Open, line)
	}
	return out, nil
}

// read counts what is open, with the oldest and three of its numbers.
func (c dayEndCheck) read(schema, store string, line *DayEndLine) error {
	ref, since := firstNonEmpty(c.ref, `COALESCE(NULLIF(data->>'code', ''), id)`), firstNonEmpty(c.since, `created_at`)
	table, where := "documents", c.from+" AND deleted_at IS NULL"
	if c.Key == "negative" {
		ref, since, table, where = `sku || ' (' || on_hand || ')'`, `updated_at`, "inventory_availability", `location_code = $1 AND on_hand < 0`
	}
	// An order split into two parcels is one order on the line.
	q := fmt.Sprintf(`
		WITH open AS (SELECT %s AS ref, min(%s) AS since FROM %s.%s WHERE %s GROUP BY 1)
		SELECT count(*), COALESCE(array_to_string((array_agg(ref ORDER BY since, ref))[1:3], ', '), ''),
		       COALESCE(min(since)::timestamptz, now()), COALESCE(min(since)::timestamptz < public.erp_day_start(public.erp_today())::timestamptz, FALSE)
		  FROM open`, ref, since, schema, table, where)
	return db.DB.QueryRow(strings.ReplaceAll(q, "{schema}", schema), store).Scan(&line.Count, &line.Refs, &line.Since, &line.Late)
}
