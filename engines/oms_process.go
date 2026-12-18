// engines: Process - takes online orders from Pending to a labelled parcel in one press.

package engines

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
	"wholeops_erp/db"
)

// Item 556.2 (ask 556: "all 20 order can be processed in two click").
//
// Every step from Pending to the courier label already existed as its own
// screen action: Accept, pick, pack, package, bill, courier. Process runs them
// for the ticked orders, one order at a time, in a job with a progress bar.
// It calls the same functions those screens call, so stock, credit, bins,
// GST, numbering and the channel answer are exactly theirs.
//
// Every step is safe to repeat, so Process on an order that stopped part-way
// finishes it, and Process on a finished order changes nothing. An order that
// cannot go on stays at the step it reached and is named with the reason; the
// orders after it still run.

const omsProcessJobType = "oms_process_orders"

// omsProcessMax is how many orders one press takes: a day of a busy desk.
const omsProcessMax = 500

func init() {
	RegisterJobHandler(omsProcessJobType, runOMSProcessJob)
	RegisterUserTask(omsProcessJobType, "Process orders", "fulfillment")
	SetJobMaxRuntime(omsProcessJobType, time.Hour)
}

// ProcessedParcel is one packed box of a processed order.
type ProcessedParcel struct {
	OrderID    string `json:"order_id"`
	Location   string `json:"location"`
	TaskID     string `json:"task_id"`
	PackageID  string `json:"package_id"`
	BillID     string `json:"bill_id"`
	BillNumber string `json:"bill_number"`
	BookingID  string `json:"booking_id,omitempty"`
	Courier    string `json:"courier,omitempty"`
	AWB        string `json:"awb,omitempty"`
	Note       string `json:"note,omitempty"` // why it has no courier yet
}

// StartOrderProcess queues the job and wakes the runner, so a press on a few
// orders answers in a second or two and not at the next tick.
func StartOrderProcess(ctx context.Context, tenantID, userID string, orderIDs []string) (jobID string, count int, err error) {
	ids := uniqueNonEmpty(orderIDs)
	if len(ids) == 0 {
		return "", 0, &ValidationError{Code: "GLOBAL-0001", SubFor: "SalesOrder", Message: "Tick at least one order."}
	}
	if len(ids) > omsProcessMax {
		return "", 0, &ValidationError{Code: "GLOBAL-0002", SubFor: "SalesOrder", Message: fmt.Sprintf("Process takes up to %d orders at a time.", omsProcessMax)}
	}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return "", 0, err
	}
	label := fmt.Sprintf("Process %d orders", len(ids))
	if len(ids) == 1 {
		label = "Process 1 order"
	}
	jobID, err = EnqueueUserTask(WithJobActor(ctx, userID), tenantID, omsProcessJobType, label,
		map[string]interface{}{"order_ids": ids, "user_id": userID}, "")
	if err != nil {
		return "", 0, err
	}
	WakeJobRunner(schema)
	return jobID, len(ids), nil
}

var jobWakes sync.Map // schema -> running

// WakeJobRunner runs a client's waiting jobs now instead of at the next tick.
// Jobs are claimed with SKIP LOCKED, so this and the ticker never run the same
// one; a second wake while one is at work adds nothing.
func WakeJobRunner(schema string) {
	if _, busy := jobWakes.LoadOrStore(schema, true); busy {
		return
	}
	go func() {
		defer jobWakes.Delete(schema)
		runClaimedJobs(schema)
	}()
}

func runOMSProcessJob(ctx context.Context, schema string, job Job) (map[string]interface{}, error) {
	tenantID, _ := job.Payload["tenant_id"].(string) // bindJobTenant sets it on every job
	userID, _ := job.Payload["user_id"].(string)
	if userID == "" {
		userID = job.Actor
	}
	var ids []string
	if raw, ok := job.Payload["order_ids"].([]interface{}); ok {
		for _, v := range raw {
			if s, ok := v.(string); ok {
				ids = append(ids, s)
			}
		}
	}
	access, err := UserStoreAccess(tenantID, userID)
	if err != nil {
		return nil, err
	}
	parcels, left := ProcessOrders(ctx, tenantID, userID, access, ids, func(done int) {
		_ = ReportJobProgress(schema, job.ID, int64(done), int64(len(ids)))
	})
	if err := ctx.Err(); err != nil {
		return nil, err // cancelled or out of time: finished orders stay finished
	}
	LogAuditEvent(tenantID, userID, "OMS_PROCESS", "SUCCESS", fmt.Sprintf("%d orders, %d parcels, %d left", len(ids), len(parcels), len(left)))
	return map[string]interface{}{"orders": len(ids), "done": len(ids) - len(left), "parcels": parcels, "left": left}, nil
}

// ProcessOrders runs each order to its label. left names every order that
// stopped, with the reason.
func ProcessOrders(ctx context.Context, tenantID, userID string, access StoreAccess, orderIDs []string, progress func(done int)) ([]ProcessedParcel, map[string]string) {
	parcels, left := []ProcessedParcel{}, map[string]string{}
	for i, id := range orderIDs {
		if ctx.Err() != nil {
			left[id] = "Stopped before this order."
			continue
		}
		got, err := ProcessOrderToLabel(ctx, tenantID, id, userID, access)
		parcels = append(parcels, got...)
		if err != nil {
			left[id] = err.Error()
		}
		if progress != nil {
			progress(i + 1)
		}
	}
	return parcels, left
}

// ProcessOrderToLabel takes one order from where it stands to a packed,
// billed and booked parcel at each store that ships it.
func ProcessOrderToLabel(ctx context.Context, tenantID, orderID, userID string, access StoreAccess) ([]ProcessedParcel, error) {
	schema, order, err := fetchSalesOrder(tenantID, orderID)
	if err != nil {
		return nil, err
	}
	switch status := strField(order, "order_status"); status {
	case "Reserved":
		// Its stores first: an order is never accepted for a user who may not
		// work at any store that ships it.
		if ok, err := orderAtUsersStore(schema, orderID, access); err != nil {
			return nil, err
		} else if !ok {
			return nil, &ValidationError{Code: "GLOBAL-0019", SubFor: "SalesOrder", Message: "It ships from a store you do not work at."}
		}
		if _, err := AcceptPendingOrder(tenantID, orderID, userID); err != nil {
			return nil, err
		}
	case OrderStatusReleased:
	case "On Hold":
		return nil, &ValidationError{Code: "GLOBAL-0019", SubFor: "SalesOrder", Message: "It is on hold (" + strField(order, "hold_reason") + "). Release the hold first."}
	default:
		return nil, &ValidationError{Code: "GLOBAL-0019", SubFor: "SalesOrder", Message: "It is already " + status + "."}
	}

	tasks, err := orderTasksToProcess(schema, orderID)
	if err != nil {
		return nil, err
	}
	if len(tasks) == 0 {
		if strField(order, "dropship") == "Yes" {
			return nil, nil // 148.32: the vendor ships it; nothing is picked here
		}
		return nil, &ValidationError{Code: "GLOBAL-0019", SubFor: "SalesOrder", Message: "Nothing of it is waiting to be picked or packed."}
	}
	out := []ProcessedParcel{}
	var stopped []string
	for _, t := range tasks {
		if !access.Allows(t.location) {
			stopped = append(stopped, "part of it ships from "+t.location)
			continue
		}
		if t.wave != "" && t.status != "Packed" {
			stopped = append(stopped, "it is in wave "+t.wave+" - pick it there")
			continue
		}
		b, err := convertTaskToBill(tenantID, schema, t.id, userID)
		if err != nil {
			stopped = append(stopped, err.Error())
			continue
		}
		p := ProcessedParcel{OrderID: orderID, Location: t.location, TaskID: t.id, PackageID: b.PackageID, BillID: b.BillID, BillNumber: b.BillNumber}
		if t.pickup != "" && strings.EqualFold(t.pickup, t.location) {
			p.Note = "Store pickup" // 332.16: the customer collects it here
		} else if p.BookingID, p.Courier, p.AWB, err = bookProcessedParcel(ctx, tenantID, schema, orderID, order, t.id, b.PackageID); err != nil {
			p.Note = err.Error() // packed and billed all the same; booked on Ship
		}
		out = append(out, p)
	}
	if len(stopped) > 0 {
		return out, fmt.Errorf("%s", strings.Join(stopped, "; "))
	}
	return out, nil
}

type processTask struct{ id, status, location, wave, pickup string }

func orderTasksToProcess(schema, orderID string) ([]processTask, error) {
	rows, err := db.DB.Query(fmt.Sprintf(
		`SELECT id, COALESCE(status, ''), COALESCE(data->>'location_code', ''), COALESCE(data->>'wave_id', ''), COALESCE(data->>'pickup_store', '')
		 FROM %s.documents WHERE doctype = 'FulfillmentTask' AND data->>'order_id' = $1 AND deleted_at IS NULL
		   AND COALESCE(status, '') IN ('Pending', 'Picking', 'Packed')
		 ORDER BY created_at, id`, schema), orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []processTask
	for rows.Next() {
		var t processTask
		if err := rows.Scan(&t.id, &t.status, &t.location, &t.wave, &t.pickup); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func orderAtUsersStore(schema, orderID string, access StoreAccess) (bool, error) {
	if access.All {
		return true, nil
	}
	rows, err := db.DB.Query(fmt.Sprintf(
		`SELECT DISTINCT COALESCE(data->>'location_code', '') FROM %s.documents
		 WHERE doctype = 'SalesOrderLine' AND data->>'order_id' = $1 AND deleted_at IS NULL`, schema), orderID)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	any := false
	for rows.Next() {
		var loc string
		if err := rows.Scan(&loc); err != nil {
			return false, err
		}
		any = any || access.Allows(loc)
	}
	return any, rows.Err()
}

// bookProcessedParcel gives a packed parcel its courier: the booking it
// already has, else the first courier that serves the PIN code, sent to that
// courier when it is connected. orderID is the order's id: its code is the
// number people read (SO/BLR/2627/00001), which finds nothing.
func bookProcessedParcel(ctx context.Context, tenantID, schema, orderID string, order map[string]interface{}, taskID, packageID string) (bookingID, courier, awb string, err error) {
	if bookingID, err = liveBookingOf(schema, taskID); err != nil {
		return "", "", "", err
	}
	if bookingID == "" {
		pin, carrier := orderPincode(order), ""
		if strings.EqualFold(strField(order, "channel_shipping"), EasyShipCarrier) {
			carrier = EasyShipCarrier
		} else if pin == "" {
			return "", "", "", fmt.Errorf("no courier: the order has no delivery PIN code")
		}
		if bookingID, err = CreateLogisticsBooking(tenantID, orderID, taskID, carrier, "", pin, 0, packageID); err != nil {
			return "", "", "", fmt.Errorf("no courier: %v", err)
		}
	}
	sendErr := SendBookingToCourier(ctx, tenantID, bookingID)
	_, data, _, err := fetchLogisticsBooking(tenantID, bookingID)
	if err != nil {
		return bookingID, "", "", err
	}
	courier, awb = courierDataString(data, "carrier"), courierDataString(data, "awb_number")
	if sendErr != nil {
		return bookingID, courier, awb, fmt.Errorf("%s did not book it: %v", courier, sendErr)
	}
	return bookingID, courier, awb, nil
}

func liveBookingOf(schema, taskID string) (string, error) {
	tx, err := db.DB.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	return liveBookingForTask(tx, schema, taskID)
}

// orderPincode is the order's 6-digit delivery PIN code: its own field, else
// the last one written in the address (a house number never is).
func orderPincode(order map[string]interface{}) string {
	if pin := strings.ReplaceAll(strField(order, "shipping_pincode"), " ", ""); pin != "" {
		return pin
	}
	if all := riskPincodeRe.FindAllString(ShippingAddressText(order), -1); len(all) > 0 {
		return all[len(all)-1]
	}
	return ""
}

// ManifestMade is one manifest of MakeAllManifests.
type ManifestMade struct {
	ManifestID string `json:"manifest_id"`
	Courier    string `json:"courier"`
	Location   string `json:"location"`
	Parcels    int    `json:"parcels"`
}

// MakeAllManifests (556.3) makes one manifest for each courier and store that
// has booked, labelled parcels, at the stores this user works at. unlabelled
// is how many booked parcels still wait for their label.
func MakeAllManifests(tenantID string, access StoreAccess) (made []ManifestMade, unlabelled int, err error) {
	made = []ManifestMade{}
	schema, err := db.GetTenantSchema(tenantID)
	if err != nil {
		return made, 0, err
	}
	rows, err := db.DB.Query(fmt.Sprintf(`
		SELECT COALESCE(lb.data->>'carrier', ''), COALESCE(ft.data->>'location_code', ''),
		       COUNT(*) FILTER (WHERE COALESCE(lb.data->>'shipping_package_id', '') = '' OR COALESCE(lb.data->>'label_generated_at', '') <> ''), COUNT(*)
		FROM %s.documents lb
		JOIN %s.documents ft ON ft.doctype = 'FulfillmentTask' AND ft.id = lb.data->>'fulfillment_task_id' AND ft.deleted_at IS NULL
		WHERE lb.doctype = 'LogisticsBooking' AND lb.status = 'AWB Assigned' AND lb.deleted_at IS NULL AND NOT (lb.data ? 'courier_cancelled_at')
		GROUP BY 1, 2`, schema, schema))
	if err != nil {
		return made, 0, err
	}
	type group struct {
		courier, location string
		ready             int
	}
	var groups []group
	for rows.Next() {
		var g group
		var all int
		if err := rows.Scan(&g.courier, &g.location, &g.ready, &all); err != nil {
			rows.Close()
			return made, 0, err
		}
		if g.courier == "" || !access.Allows(g.location) {
			continue
		}
		unlabelled += all - g.ready
		if g.ready > 0 {
			groups = append(groups, g)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return made, 0, err
	}
	sort.Slice(groups, func(i, j int) bool {
		return groups[i].courier+"\x00"+groups[i].location < groups[j].courier+"\x00"+groups[j].location
	})
	for taskAt, g := range groups {
		TaskProgress(taskAt, len(groups))
		id, n, err := GenerateManifest(tenantID, g.courier, g.location)
		if err != nil {
			return made, unlabelled, err
		}
		made = append(made, ManifestMade{ManifestID: id, Courier: g.courier, Location: g.location, Parcels: n})
	}
	return made, unlabelled, nil
}
