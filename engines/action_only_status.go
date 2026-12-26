// This file keeps the statuses and record types that only the app's own action
// may write, for every way a record can be written by hand: the plain save, the
// CSV import and the PIM bulk edit all read the lists here (660.7).
package engines

import "fmt"

// ActionOnlyStatuses (Stage 132.17) are set only by the document's own action
// endpoint - the one that moves the stock or money the status stands for -
// never by a plain save, an import or a bulk edit. An Asset's Capitalised and
// Disposed have their own message (validateAssetStatusWrite).
var ActionOnlyStatuses = map[string][]string{
	"TransferOrder":    {"Packed", "Dispatched", "Partially Received", "Received", "Returned"}, // /transfer/pack, dispatch, receive, return
	"ExpenseClaim":     {"Verified", "Paid"},                                                   // /expenses/verify, pay
	"StaffAdvance":     {"Paid", "Settled"},                                                    // /expenses/advance/pay (170.30)
	"ProjectMilestone": {"Completed", "Invoiced"},                                              // /projects/milestone/complete (170.32)
	"VendorInvoice":    {"Matched", "MismatchHold", "Paid"},                                    // /procurement/vendor-invoice/match, pay
	"ProductionOrder":  {"Material Issued", "In Process", "Completed"},                         // /manufacturing/issue-material, confirm-operation, complete
	"PriceListVersion": {"Superseded"},                                                         // set when a newer version is approved (135.12)
	// Stage 47.16.4: a till bill is Paid only by checkout, which takes the
	// stock, posts the sale and issues the bill number; a save as Paid made
	// a bill in the sales and GST figures with none of them.
	"POSCart": {"Paid", "Settled"}, // /checkout; Settled by the marketplace settlement
	// Stage 148.23: only the voucher's Reverse action reverses it.
	"SetOffVoucher": {"Reversed"}, // /finance/set-off/{id}/reverse
	// Stage 168: only Activate / Close and Accept set these.
	"PurchaseContract":  {"Active", "Closed"}, // /procurement/contract/{id}/activate, close
	"ServiceEntrySheet": {"Accepted"},         // /procurement/service-entry/{id}/accept
	// Ask 170.5: a lease is Active only once its opening entry is booked.
	"Lease": {"Active", "Closed"}, // /assets/leases/{id}/activate; Closed by the lease worker
	// 57.26(a): a ticket saved as Closed skipped its contract's visit count,
	// a maintenance order saved as Completed skipped its parts and cost, a
	// challan saved as Dispatched or Returned skipped its stock, and a rebate
	// saved as Settled had no debit note.
	"ServiceTicket":     {"Assigned", "InProgress", "Resolved", "Closed", "Cancelled"}, // /service/ticket/{id}/assign, start, resolve, close, cancel
	"MaintenanceOrder":  {"InProgress", "Completed"},                                   // /quality/maintenance-order/{id}/start, complete
	"DeliveryChallan":   {"Dispatched", "Partly Returned", "Returned", "Closed"},       // /inventory/challans/{id}/dispatch, return
	"VendorRebateClaim": {"Settled"},                                                   // /procurement/vendor-rebates/{id}/settle
	// 660.7: each of these stands for a posting or a payment that a typed status
	// skipped - a loan typed as Active was taken from salary though never paid out.
	"SalesInvoice":             {"Approved", "Paid"},                                       // /finance/sales-invoice/{id}/post, settle
	"CreditNote":               {"Posted"},                                                 // note posting
	"DebitNote":                {"Posted"},                                                 // note posting
	"VendorCreditNote":         {"Posted"},                                                 // note posting
	"LandedCostVoucher":        {"Applied"},                                                // landed cost apply
	"TDSDeposit":               {"Deposited"},                                              // TDS deposit
	"PurchaseReturn":           {"Posted"},                                                 // purchase return post
	"PurchaseRequisition":      {"Converted"},                                              // convert to a purchase order
	"EmployeeLoan":             {"Active", "Closed"},                                       // disburse; Closed by payroll
	"Payslip":                  {"Posted"},                                                 // payslip post
	"SubcontractOrder":         {"Challan Pending", "Sent", "Partly Received", "Received"}, // job work send, receive
	"PaymentProposal":          {"Executed"},                                               // payment run execute
	"LoyaltyRedemptionRequest": {"Redeemed"},                                               // loyalty redeem
	"CapturedCharge":           {"Billed"},                                                 // 3PL billing run
	"PhysicalInventory":        {"Closed"},                                                 // count close
}

// IsActionOnlyStatus reports whether only the record's own action sets s.
func IsActionOnlyStatus(doctype, s string) bool {
	for _, a := range ActionOnlyStatuses[doctype] {
		if s == a {
			return true
		}
	}
	return false
}

// ownScreenRecords are made and moved only by their own screen: a typed one
// would claim stock, money or a customer's refund that nothing stands behind.
// Vendor advances, rebate and carrier claims are refused by ValidateDocument,
// which names the action that makes them (vendor_advance.go).
var ownScreenRecords = map[string]bool{"StockMove": true, "OMSBill": true, "MRPChange": true,
	"InventoryAdjustment": true, "TradeChargeEntry": true,
	CustomOrderQuoteDoctype: true, "ReturnRequest": true, "RefundRequest": true,
	AssetCountDoctype: true, AssetCountScanDoctype: true} // 646.13

// OwnScreenRecord (660.7) reports a type the plain save and the import refuse.
func OwnScreenRecord(doctype string) bool { return ownScreenRecords[doctype] }

// handWrittenStatusError is the refusal an import row or a bulk edit gets for
// moving a record into a status only its own action sets. Writing back the
// status a record already has is not a move.
func handWrittenStatusError(doctype, priorStatus, newStatus string) error {
	if newStatus == "" || newStatus == priorStatus {
		return nil
	}
	if doctype == "Asset" {
		return validateAssetStatusWrite(priorStatus, map[string]interface{}{"status": newStatus})
	}
	if IsActionOnlyStatus(doctype, newStatus) {
		return &ValidationError{Code: "GLOBAL-0019", Message: fmt.Sprintf("Status %s is set only by the %s's own action - leave it out, then use that action.", newStatus, doctype)}
	}
	return nil
}
