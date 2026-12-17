// engines: how much each client really uses each capability, counted from its own records.

package engines

import (
	"fmt"
	"log"
	"sort"
	"strings"
	"time"
	"wholeops_erp/db"

	"github.com/lib/pq"
)

// 575.7: the maturity register says how far a capability is proven; what a
// client has finished with it says how far it is used. The Control Panel's
// Capability maturity page shows the two side by side, so a level that real use
// does not bear out is seen without anybody reading the database.

// capabilityUseDays is how far back use counts.
const capabilityUseDays = 90

// CapabilityUse is one client's finished records of one capability.
type CapabilityUse struct {
	Client  string    `json:"client"`
	Records int       `json:"records"`
	Last    time.Time `json:"last"`
}

// capabilityRecords is the record each capability ends in: "Type" for any that
// is past its draft, "Type:Status|Status" for the finished ones only. A
// capability with no record of its own (a report, the offline till, a courier's
// API) is not here and shows as not counted.
var capabilityRecords = map[string]string{
	"sales.online_till":               "POSCart:Paid|Settled",
	"sales.bill_return_exchange":      "RefundRequest:Processed",
	"oms.order_to_doorstep":           "Manifest:Handed Over",
	"oms.sales_return":                "ReturnRequest:Closed",
	"wms.rack_pick_pack":              "WarehouseTask:Completed",
	"wms.wave_picking":                "Wave:Completed",
	"finance.reconciling_reports":     "SalesInvoice:Approved|Paid",
	"finance.bank_reconciliation":     "BankStatementLine",
	"finance.periods_close":           "PeriodCloseRequest:Approved",
	"procurement.po_to_pay":           "VendorInvoice:Paid",
	"quality.inspection_ncr":          "NonConformanceReport:Closed",
	"service.tickets":                 "ServiceTicket:Closed",
	"hr.payroll":                      "Payslip:Posted",
	"manufacturing.production":        "ProductionOrder:Completed",
	"inventory.transfers_adjustments": "TransferOrder:Received",
	"inventory.batch_serial":          "Batch",
	"master_data.setup_workbook":      "ImportJob:Completed",
	"pim.attributes_templates":        "PIMExportTemplate",
	"assets.lifecycle":                "Asset",
	"expenses.claims":                 "ExpenseClaim",
	"rfq.quotes":                      "RFQ",
	"crm_loyalty.campaign_send":       "Campaign",
}

// notFinishedStatuses never count as use.
var notFinishedStatuses = map[string]bool{"Draft": true, "Pending": true, "Pending Approval": true, "Rejected": true, "Cancelled": true}

// capabilityCounts says whether a record of this type and status counts for spec.
func capabilityCounts(spec, doctype, status string) bool {
	name, statuses, listed := strings.Cut(spec, ":")
	if name != doctype {
		return false
	}
	if !listed {
		return !notFinishedStatuses[status]
	}
	for _, s := range strings.Split(statuses, "|") {
		if s == status {
			return true
		}
	}
	return false
}

// CapabilityMaturityWithUse is the registry with each client's use beside it. It
// reads each client once, by the (doctype, updated_at) index. Sandboxes and
// clients without a schema are left out: their records prove nothing.
func CapabilityMaturityWithUse(clients []ControlPanelClient) []CapabilityMaturity {
	out := CapabilityMaturityRegistry()
	types := map[string]bool{}
	for i := range out {
		if spec, ok := capabilityRecords[out[i].Key]; ok {
			out[i].Measured = true
			name, _, _ := strings.Cut(spec, ":")
			types[name] = true
		}
	}
	names := make([]string, 0, len(types))
	for n := range types {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, c := range clients {
		if c.IsSandbox || c.Problem != "" || !validSQLIdentifier(c.Schema) {
			continue
		}
		rows, err := db.DB.Query(fmt.Sprintf(`SELECT doctype, COALESCE(status, ''), COUNT(*), MAX(updated_at) FROM %s.documents
			WHERE doctype = ANY($1) AND deleted_at IS NULL AND updated_at >= LOCALTIMESTAMP - make_interval(days => $2)
			GROUP BY 1, 2`, c.Schema), pq.Array(names), capabilityUseDays)
		if err != nil {
			log.Printf("CapabilityMaturityWithUse: %s: %v", c.Schema, err)
			continue
		}
		use := map[string]CapabilityUse{}
		for rows.Next() {
			var doctype, status string
			var n int
			var last time.Time
			if err := rows.Scan(&doctype, &status, &n, &last); err != nil {
				log.Printf("CapabilityMaturityWithUse: %s: %v", c.Schema, err)
				break
			}
			for key, spec := range capabilityRecords {
				if !capabilityCounts(spec, doctype, status) {
					continue
				}
				u := use[key]
				u.Client, u.Records = c.Name, u.Records+n
				if last.After(u.Last) {
					u.Last = last
				}
				use[key] = u
			}
		}
		if err := rows.Err(); err != nil {
			log.Printf("CapabilityMaturityWithUse: %s: rows: %v", c.Schema, err)
		}
		rows.Close()
		for i := range out {
			if u, ok := use[out[i].Key]; ok {
				out[i].UsedBy = append(out[i].UsedBy, u)
			}
		}
	}
	for i := range out {
		// "no client has made a claim yet" ends the day one does.
		if len(out[i].UsedBy) > 0 && strings.HasPrefix(out[i].Limits, "no client ") {
			_, out[i].Limits, _ = strings.Cut(out[i].Limits, "; ")
		}
	}
	return out
}
