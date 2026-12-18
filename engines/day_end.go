// engines: what one store still has open before it closes for the day.

package engines

import (
	"fmt"
	"net/url"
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

// View is the line's own queue, not only its screen (578.5): the screen, and
// the filters that make its list this line - {store} is the store. A screen
// with a list is told which records were counted (was), so one that has been
// done by someone else since says so.
type dayEndCheck struct {
	Key, Title, View string
	doctype, module  string
	from             string // what is read: the rest of a SELECT over documents, $1 the store
	ref, since       string // a row's number and since when; blank: its code, and when it was made
	// one is what counts as one; blank: one per ref. A held bill or a till
	// is one each, though two share a name (578.5).
	one string
}

// orderNumber is the number people know a task's order by.
const orderNumber = `COALESCE((SELECT NULLIF(o.data->>'code', '') FROM {schema}.documents o WHERE o.id = documents.data->>'order_id'), NULLIF(data->>'order_id', ''), id)`

// taskPicked is a task with every line picked or picked short, as the Pick and
// Pack pages tell them apart (view-oms-steps.js pickDone).
const taskPicked = `COALESCE((SELECT bool_and(COALESCE(NULLIF(i->>'picked_qty', '')::numeric, 0) + COALESCE(NULLIF(i->>'short_qty', '')::numeric, 0) >= COALESCE(NULLIF(i->>'qty', '')::numeric, 0))
	FROM jsonb_array_elements(COALESCE(NULLIF(data->>'items', ''), '[]')::jsonb) i), FALSE)`

// A packed parcel waits on one of three pages until it leaves: Ship (no courier
// yet), Make manifest (booked, on no manifest) or Store pickup (its customer
// comes for it). One on an open manifest is that manifest's line.
const (
	packedHere    = `doctype = 'FulfillmentTask' AND status = 'Packed' AND data->>'location_code' = $1`
	taskPickup    = `(COALESCE(data->>'pickup_store', '') = data->>'location_code')`
	dayEndBooking = `SELECT 1 FROM {schema}.documents b WHERE b.doctype = 'LogisticsBooking' AND b.deleted_at IS NULL
		AND b.data->>'fulfillment_task_id' IN (documents.id, documents.data->>'code') AND COALESCE(b.data->>'courier_cancelled_at', '') = ''`
	taskBooked = `EXISTS (` + dayEndBooking + ` AND b.status NOT IN ('Cancelled', 'RTO'))`
)

var dayEndChecks = []dayEndCheck{
	{Key: "accept", Title: "Orders to accept", View: "oms:pending", doctype: "SalesOrder", module: "oms",
		from: `doctype = 'SalesOrder' AND status = 'Reserved' AND EXISTS (SELECT 1 FROM {schema}.documents l WHERE l.doctype = 'SalesOrderLine'
		   AND l.data->>'order_id' = documents.id AND l.data->>'location_code' = $1 AND l.deleted_at IS NULL)`},
	{Key: "pick", Title: "Orders to pick", View: "oms:pick?store={store}", doctype: "SalesOrder", module: "oms",
		ref:  orderNumber,
		from: `doctype = 'FulfillmentTask' AND status IN ('Pending', 'Picking') AND data->>'location_code' = $1 AND NOT ` + taskPicked},
	{Key: "orders", Title: "Orders to pack", View: "oms:pack?store={store}", doctype: "SalesOrder", module: "oms",
		ref:  orderNumber,
		from: `doctype = 'FulfillmentTask' AND status IN ('Pending', 'Picking') AND data->>'location_code' = $1 AND ` + taskPicked},
	{Key: "parcels", Title: "Parcels with no courier", View: "oms:ship?store={store}", doctype: "SalesOrder", module: "oms",
		ref:  orderNumber,
		from: packedHere + ` AND NOT ` + taskPickup + ` AND NOT ` + taskBooked},
	{Key: "manifest", Title: "Parcels with no manifest", View: "oms:manifest?store={store}", doctype: "SalesOrder", module: "oms",
		ref:  orderNumber,
		from: packedHere + ` AND EXISTS (` + dayEndBooking + ` AND b.status = 'AWB Assigned' AND COALESCE(b.data->>'manifest_id', '') = '')`},
	{Key: "collect", Title: "Orders to collect", View: "oms:pickup?store={store}", doctype: "SalesOrder", module: "oms",
		ref:  orderNumber,
		from: packedHere + ` AND ` + taskPickup},
	{Key: "manifests", Title: "Manifests not handed over", View: "oms:manifests?store={store}", doctype: "Manifest", module: "oms",
		from: `doctype = 'Manifest' AND status = 'Open' AND data->>'location_code' = $1`},
	{Key: "returns", Title: "Returns to check", View: "returns?show=check&return_location={store}", doctype: "ReturnRequest", module: "oms",
		from: `doctype = 'ReturnRequest' AND status IN ('Approved', 'Received') AND data->>'return_location' = $1`},
	{Key: "send", Title: "Transfers to send", View: "transfers?show=send&from_warehouse={store}&was={refs}", doctype: "TransferOrder", module: "inventory",
		ref:  `COALESCE(NULLIF(data->>'transfer_number', ''), NULLIF(data->>'code', ''), id)`,
		from: `doctype = 'TransferOrder' AND status IN ('Approved', 'Packed') AND data->>'from_warehouse' = $1`},
	{Key: "receive", Title: "Transfers to receive", View: "transfers?show=receive&to_warehouse={store}&was={refs}", doctype: "TransferOrder", module: "inventory",
		ref:  `COALESCE(NULLIF(data->>'transfer_number', ''), NULLIF(data->>'code', ''), id)`,
		from: `doctype = 'TransferOrder' AND status IN ('Dispatched', 'Partially Received') AND data->>'to_warehouse' = $1`},
	{Key: "receipts", Title: "Receipts not posted", View: "grn", doctype: "GRN", module: "procurement",
		ref: `COALESCE(NULLIF(data->>'code', ''), NULLIF(data->>'grn_no', ''), id)`,
		from: `doctype = 'GRN' AND COALESCE(status, '') NOT IN ('Approved', 'Cancelled', 'Rejected') AND data->>'location' = $1
		   AND (data->>'flow' IS DISTINCT FROM 'steps' OR COALESCE(NULLIF(data->>'grn_step', ''), 'Received') IN ('Received', 'Verified', 'Priced'))`},
	{Key: "counts", Title: "Stock counts not finished", View: "cycle-count?store={store}", doctype: "CycleCountLine", module: "inventory",
		ref:  `COALESCE(NULLIF(data->>'count_session', ''), NULLIF(data->>'code', ''), id)`, // a count is one session, whatever its lines
		from: `doctype = 'CycleCountLine' AND status IN ('Draft', 'Recount Requested') AND data->>'location' = $1`},
	{Key: "negative", Title: "Stock below zero", View: "inventory-planning:readiness", doctype: "Item", module: "inventory"},
	{Key: "invoices", Title: "Invoices not posted", View: "sales-invoices?show=draft&location={store}&was={refs}", doctype: "SalesInvoice", module: "sales",
		ref:  `COALESCE(NULLIF(data->>'invoice_number', ''), id)`,
		from: `doctype = 'SalesInvoice' AND status = 'Draft' AND data->>'location' = $1`},
	{Key: "held", Title: "Held bills", View: "pos?open=held", doctype: "POSCart", module: "sales",
		ref: `COALESCE(NULLIF(data->>'customer_name', ''), NULLIF(data->>'note', ''), id)`, one: `id`,
		from: `doctype = 'POSHeldBill' AND status = 'Held' AND data->>'location' = $1`},
	{Key: "tills", Title: "Tills to close", View: "pos?open=close", doctype: "POSSession", module: "sales",
		ref: `COALESCE(NULLIF(data->>'cashier', ''), created_by, id)`, one: `id`,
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
		line.View = strings.NewReplacer("{store}", url.QueryEscape(store), "{refs}", url.QueryEscape(line.Refs)).Replace(line.View)
		out.Open = append(out.Open, line)
	}
	return out, nil
}

// read counts what is open, with the oldest and three of its numbers - three
// names, each once, where one name holds several (a cashier's tills).
func (c dayEndCheck) read(schema, store string, line *DayEndLine) error {
	ref, since := firstNonEmpty(c.ref, `COALESCE(NULLIF(data->>'code', ''), id)`), firstNonEmpty(c.since, `created_at`)
	table, where := "documents", c.from+" AND deleted_at IS NULL"
	if c.Key == "negative" {
		ref, since, table, where = `sku || ' (' || on_hand || ')'`, `updated_at`, "inventory_availability", `location_code = $1 AND on_hand < 0`
	}
	one := firstNonEmpty(c.one, ref)
	// An order split into two parcels is one order on the line.
	q := fmt.Sprintf(`
		WITH open AS (SELECT %s AS one, min(%s) AS ref, min(%s) AS since FROM %s.%s WHERE %s GROUP BY 1),
		     named AS (SELECT ref, min(since) AS since FROM open GROUP BY ref ORDER BY 2, 1 LIMIT 3)
		SELECT (SELECT count(*) FROM open), COALESCE((SELECT string_agg(ref, ', ' ORDER BY since, ref) FROM named), ''),
		       COALESCE((SELECT min(since) FROM open)::timestamptz, now()),
		       COALESCE((SELECT min(since) FROM open)::timestamptz < public.erp_day_start(public.erp_today())::timestamptz, FALSE)`,
		one, ref, since, schema, table, where)
	return db.DB.QueryRow(strings.ReplaceAll(q, "{schema}", schema), store).Scan(&line.Count, &line.Refs, &line.Since, &line.Late)
}
