// The record right each action route needs. A route that opens a record by its
// own URL (/api/v1/doc/...) asks the role for that record type; a route that
// does one step of the work (approve a refund, map a SKU, move a bin) used to
// ask only that someone was signed in, unless its handler remembered to. The
// middleware reads this table for every request, straight after
// routeAllowed, so the rule sits in one place and a screen that hides a button
// is never the only thing in the way (item 660.11).
package server

import (
	"strings"

	"wholeops_erp/engines"
)

// Rights shared by many routes: any one of them is enough.
var (
	// tillRights: serving at a till, or taking orders in a store.
	tillRights = []string{"POSCart:create", "POSCart:update", "SalesOrder:create"}
	// orderRights: changing an order that exists.
	orderRights = []string{"SalesOrder:update"}
	// packRights and shipRights: the OMS steps after an order is released.
	packRights = []string{"FulfillmentTask:update", "ShippingPackage:create", "ShippingPackage:update"}
	shipRights = []string{"LogisticsBooking:create", "LogisticsBooking:update"}
	// settleRights: matching what a marketplace paid.
	settleRights = []string{"MarketplaceSettlementLine:create", "MarketplaceSettlementLine:update"}
	// floorRights: moving stock between bins, by a task or by the bin itself.
	floorRights = []string{"Bin:update", "WarehouseTask:update"}
	pickRights  = []string{"WarehouseTask:update", "FulfillmentTask:update"}
	waveRights  = []string{"Wave:create", "Wave:update"}
	countRights = []string{"CycleCountLine:create", "CycleCountLine:update"}
	stockCount  = []string{"PhysicalInventory:create", "PhysicalInventory:update", "CycleCountLine:create", "CycleCountLine:update"}
	loadRights  = []string{"LoadingTask:create", "LoadingTask:update"}
	sortRights  = []string{"SortSlot:create", "SortSlot:update"}
	lpnRights   = []string{"LPN:create", "LPN:update"}
	// chargeRights: a warehouse client's charges, which end in an invoice.
	chargeRights = []string{"CapturedCharge:create", "CapturedCharge:update", "right:finance.post"}
	mediaRights  = []string{"ProductMedia:update"}
)

// routeRecordRights is keyed by the pattern in routes.go. Each entry is
// "<record type>:<action>" or "right:<name>".
var routeRecordRights = map[string][]string{
	// Orders
	"POST /api/v1/orders":                                        {"SalesOrder:create"},
	"POST /api/v1/unicommerce/order":                             {"SalesOrder:create"},
	"POST /api/v1/reserve":                                       {"SalesOrder:create", "POSCart:create"},
	"POST /api/v1/orders/{id}/cancel":                            orderRights,
	"POST /api/v1/orders/{id}/edit":                              orderRights,
	"POST /api/v1/orders/{id}/hold":                              orderRights,
	"POST /api/v1/orders/{id}/release-hold":                      orderRights,
	"POST /api/v1/orders/{id}/lines":                             orderRights,
	"POST /api/v1/orders/{id}/lines/{lineId}/substitute":         orderRights,
	"POST /api/v1/orders/{id}/priority":                          orderRights,
	"POST /api/v1/orders/{id}/replacement":                       orderRights,
	"POST /api/v1/orders/{id}/release-to-fulfillment":            orderRights,
	"POST /api/v1/orders/{id}/split":                             orderRights,
	"POST /api/v1/orders/{id}/switch-facility":                   orderRights,
	"POST /api/v1/orders/{id}/credit-notes":                      {"SalesOrder:update", "CreditNote:create"},
	"POST /api/v1/orders/{id}/convert-to-bill":                   {"SalesOrder:update", "POSCart:create"},
	"POST /api/v1/orders/{id}/pickup":                            {"SalesOrder:update", "SalesOrder:create", "POSCart:create"},
	"POST /api/v1/order-lines/{lineId}/hold":                     orderRights,
	"POST /api/v1/order-lines/{lineId}/release-hold":             orderRights,
	"POST /api/v1/oms/orders/bulk":                               orderRights,
	"POST /api/v1/oms/orders/process":                            {"SalesOrder:update", "FulfillmentTask:update"},
	"POST /api/v1/oms/orders/{id}/channel-change-done":           orderRights,
	"POST /api/v1/marketplace/channels/{channel}/order-file":     {"SalesOrder:update", "Channel:update"},
	"POST /api/v1/marketplace/channels/{channel}/pull-orders":    {"SalesOrder:update", "Channel:update"},
	"POST /api/v1/marketplace/channels/{channel}/push-status":    {"SalesOrder:update", "Channel:update"},
	"POST /api/v1/marketplace/channels/{channel}/sync-inventory": {"SalesOrder:update", "Channel:update"},
	"POST /api/v1/marketplace/sku-mappings":                      {"SalesOrder:update", "Channel:update"},

	// Pack and ship
	"POST /api/v1/fulfillment/task/transition":             {"FulfillmentTask:update"},
	"POST /api/v1/fulfillment/return":                      {"ReturnRequest:create", "FulfillmentTask:update"},
	"POST /api/v1/oms/shipping-packages":                   packRights,
	"POST /api/v1/oms/shipping-packages/{id}/cancel":       packRights,
	"POST /api/v1/oms/shipping-packages/{id}/invoice":      packRights,
	"POST /api/v1/oms/shipping-packages/{id}/split":        packRights,
	"POST /api/v1/oms/shipping-packages/{id}/update":       packRights,
	"POST /api/v1/oms/labels.pdf":                          {"LogisticsBooking:read"},
	"POST /api/v1/oms/manifests/all":                       {"Manifest:create", "LogisticsBooking:update"},
	"POST /api/v1/marketplace/couriers/{provider}/awb":     shipRights,
	"POST /api/v1/marketplace/couriers/{provider}/cancel":  shipRights,
	"POST /api/v1/marketplace/couriers/{provider}/pickup":  shipRights,
	"POST /api/v1/marketplace/logistics/book":              shipRights,
	"POST /api/v1/marketplace/logistics/rto":               shipRights,
	"POST /api/v1/marketplace/logistics/tracking":          shipRights,
	"POST /api/v1/marketplace/logistics/manifest/handover": {"Manifest:update", "LogisticsBooking:update"},
	"POST /api/v1/marketplace/ndr/{id}/resolve":            {"NDRCase:update"},
	"POST /api/v1/oms/gate-passes/{id}/complete":           {"GatePass:update"},
	"POST /api/v1/oms/gate-passes/{id}/discard":            {"GatePass:update"},
	"POST /api/v1/oms/gate-passes/{id}/issue":              {"GatePass:update"},
	"POST /api/v1/oms/gate-passes/{id}/update":             {"GatePass:update"},

	// Returns, refunds, settlements
	"POST /api/v1/returns/{id}/approve":             {"ReturnRequest:update"},
	"POST /api/v1/returns/{id}/reject":              {"ReturnRequest:update"},
	"POST /api/v1/returns/{id}/receive":             {"ReturnRequest:update"},
	"POST /api/v1/returns/{id}/qc":                  {"ReturnRequest:update"},
	"POST /api/v1/returns/{id}/reverse-pickup":      {"ReturnRequest:update"},
	"POST /api/v1/refunds/{id}/approve":             {"RefundRequest:update"},
	"POST /api/v1/refunds/{id}/reject":              {"RefundRequest:update"},
	"POST /api/v1/refunds/{id}/process":             {"RefundRequest:update"},
	"POST /api/v1/marketplace/settlement/reconcile": settleRights,
	"POST /api/v1/oms/settlements/reconcile":        settleRights,
	"POST /api/v1/oms/settlements/{id}/dispute":     settleRights,
	"POST /api/v1/oms/settlements/{id}/resolve":     settleRights,
	"POST /api/v1/oms/settlements/{id}/write-off":   settleRights,

	// Customers, service, quality, buying, products
	"POST /api/v1/crm/customer/merge":          {"CustomerMerge:read"}, // the role page's own tick for merging
	"POST /api/v1/service/ticket":              {"ServiceTicket:create"},
	"POST /api/v1/service/ticket/{id}/assign":  {"ServiceTicket:update"},
	"POST /api/v1/service/ticket/{id}/cancel":  {"ServiceTicket:update"},
	"POST /api/v1/service/ticket/{id}/close":   {"ServiceTicket:update"},
	"POST /api/v1/service/ticket/{id}/resolve": {"ServiceTicket:update"},
	"POST /api/v1/service/ticket/{id}/start":   {"ServiceTicket:update"},
	"POST /api/v1/quality/coa":                 {"CertificateOfAnalysis:create"},
	"POST /api/v1/quality/coa/{id}/reject":     {"CertificateOfAnalysis:update"},
	"POST /api/v1/quality/coa/{id}/release":    {"CertificateOfAnalysis:update"},
	"POST /api/v1/rfq/select-quote":            {"RFQ:update"},
	"POST /api/v1/stock-age-inspections":       {"StockAgeInspection:update"},
	"POST /api/v1/pim/media/upload":            {"ProductMedia:create"},
	"POST /api/v1/pim/media/bulk-upload":       {"ProductMedia:create"},
	"POST /api/v1/pim/media/{id}/deactivate":   mediaRights,
	"POST /api/v1/pim/media/{id}/metadata":     mediaRights,
	"POST /api/v1/pim/content/{id}/rollback":   {"ProductContent:update"},
	"POST /api/v1/pim/publish":                 {"ProductContent:update", "ProductMedia:update", "Channel:update", "Item:update"},
	"POST /api/v1/integration/retry":           {"right:audit.logs"},

	// The till
	"POST /api/v1/crm/voucher/redeem":              tillRights,
	"POST /api/v1/crm/voucher/validate":            tillRights,
	"POST /api/v1/crm/loyalty-redemption/initiate": tillRights,
	"POST /api/v1/crm/loyalty-redemption/verify":   tillRights,
	"POST /api/v1/loyalty/redeem":                  tillRights,
	"POST /api/v1/pinelabs/transaction":            tillRights,
	"POST /api/v1/pos/advances":                    tillRights,
	"POST /api/v1/pos/advances/refund":             tillRights,
	"POST /api/v1/pos/bills/{id}/correct":          tillRights,
	"POST /api/v1/pos/returns/{id}/correct":        tillRights,
	"POST /api/v1/pos/exchange/start":              tillRights,
	"POST /api/v1/pos/gift-card/balance":           tillRights,
	"POST /api/v1/pos/gift-card/issue":             tillRights,
	"POST /api/v1/pos/held-bills":                  tillRights,
	"POST /api/v1/pos/held-bills/{id}/{action}":    tillRights,
	"POST /api/v1/pos/lost-sales":                  tillRights,
	"POST /api/v1/pos/loyalty/redemption/start":    tillRights,
	"POST /api/v1/pos/loyalty/redemption/verify":   tillRights,
	"POST /api/v1/pos/payment/void":                tillRights,
	"POST /api/v1/pos/session/cash-movement":       tillRights,
	"POST /api/v1/pos/session/open":                tillRights,
	"POST /api/v1/pos/session/close":               tillRights,
	"POST /api/v1/pos/session/takeover":            tillRights,
	"POST /api/v1/pos/store-credit/otp/start":      tillRights,
	"POST /api/v1/pos/store-credit/otp/verify":     tillRights,
	"POST /api/v1/pos/till-series":                 tillRights,
	"POST /api/v1/pos/walk-in-customer":            tillRights,

	// Transfers and the warehouse floor
	"POST /api/v1/transfer/dispatch":                            {"TransferOrder:update"},
	"POST /api/v1/transfer/receive":                             {"TransferOrder:update"},
	"POST /api/v1/wms/transfer/pack":                            {"TransferOrder:update"},
	"POST /api/v1/wms/batch/status":                             {"Batch:update"},
	"POST /api/v1/wms/batch/expiry-sweep":                       {"Batch:update"},
	"POST /api/v1/wms/batch/putaway":                            {"Batch:update"},
	"POST /api/v1/wms/batch/consume":                            {"Batch:update"},
	"POST /api/v1/wms/serial/status":                            {"SerialNumber:update"},
	"POST /api/v1/wms/putaway":                                  {"Bin:update", "WarehouseTask:update", "GRN:update"},
	"POST /api/v1/wms/bin-move":                                 floorRights,
	"POST /api/v1/wms/bin-replenishment/execute":                floorRights,
	"POST /api/v1/wms/condition-transition":                     floorRights,
	"POST /api/v1/wms/owner-stock/assign":                       floorRights,
	"POST /api/v1/wms/owner-stock/consume":                      floorRights,
	"POST /api/v1/wms/bundles/{operation}":                      floorRights,
	"POST /api/v1/wms/bin-replenishment/dynamic-pickface/apply": {"BinReplenishmentRule:update"},
	"POST /api/v1/wms/lpn/assign":                               lpnRights,
	"POST /api/v1/wms/lpn/deconsolidate":                        lpnRights,
	"POST /api/v1/wms/tasks/transition":                         {"WarehouseTask:update"},
	"POST /api/v1/wms/vas/complete":                             {"WarehouseTask:update"},
	"POST /api/v1/wms/pick-scan":                                pickRights,
	"POST /api/v1/wms/short-pick":                               pickRights,
	"POST /api/v1/wms/pack-scan":                                packRights,
	"POST /api/v1/wms/pack-complete":                            packRights,
	"POST /api/v1/wms/wave/assign":                              waveRights,
	"POST /api/v1/wms/wave/template/run":                        waveRights,
	"POST /api/v1/wms/wave/transition":                          waveRights,
	"POST /api/v1/wms/wave/pick-confirm":                        {"Wave:create", "Wave:update", "WarehouseTask:update", "FulfillmentTask:update"},
	"POST /api/v1/wms/sortation/assign":                         sortRights,
	"POST /api/v1/wms/sortation/assign-wave":                    sortRights,
	"POST /api/v1/wms/sortation/clear":                          sortRights,
	"POST /api/v1/wms/sortation/confirm":                        sortRights,
	"POST /api/v1/wms/sortation/provision-slots":                sortRights,
	"POST /api/v1/wms/loading/create":                           loadRights,
	"POST /api/v1/wms/loading/scan":                             loadRights,
	"POST /api/v1/wms/loading/complete":                         loadRights,
	"POST /api/v1/wms/loading/depart":                           loadRights,
	"POST /api/v1/wms/cycle-count/post-adjustment":              countRights,
	"POST /api/v1/wms/cycle-count/reconcile":                    countRights,
	"POST /api/v1/wms/cycle-count/recount/request":              countRights,
	"POST /api/v1/wms/cycle-count/recount/submit":               countRights,
	"POST /api/v1/wms/cycle-count/variance-reason":              countRights,
	"POST /api/v1/wms/physical-inventory/cancel":                stockCount,
	"POST /api/v1/wms/physical-inventory/close":                 stockCount,
	"POST /api/v1/wms/physical-inventory/reconcile":             stockCount,
	"POST /api/v1/wms/physical-inventory/submit-count":          stockCount,
	"POST /api/v1/wms/billing/charges":                          chargeRights,
	"POST /api/v1/wms/billing/invoices":                         chargeRights,
	"POST /api/v1/wms/billing/storage/capture":                  chargeRights,
	"POST /api/v1/wms/billing/storage/snapshot":                 chargeRights,
	// These checked the store of the person, never what their role may do.
	"POST /api/v1/marketplace/logistics/manifest": {"Manifest:create", "LogisticsBooking:create"},
	"POST /api/v1/oms/gate-passes":                {"GatePass:create"},
	"POST /api/v1/wms/bin-replenishment/all":      floorRights,
	"POST /api/v1/wms/putaway/all":                {"Bin:update", "WarehouseTask:update", "GRN:update"},
	"POST /api/v1/wms/cross-dock/putaway":         floorRights,
	"POST /api/v1/wms/cross-dock/planned-putaway": floorRights,
	"POST /api/v1/wms/serial/putaway":             floorRights,
	"POST /api/v1/wms/tasks/next":                 {"WarehouseTask:update"},
	"POST /api/v1/wms/work-queue":                 {"WarehouseTask:update"},
	"POST /api/v1/wms/vas/create":                 {"WarehouseTask:create"},
	"POST /api/v1/wms/wave/create":                waveRights,
	"POST /api/v1/wms/physical-inventory/start":   stockCount,
	"POST /api/v1/wms/hold/place":                 {"Hold:create", "Bin:update"},
	"POST /api/v1/wms/facility/copy":              {"Bin:create"},
	"POST /api/v1/wms/owner/assign-warehouse":     {"Bin:update"},
}

// roleMayRunRoute reports whether the role holds a record right the route
// needs. A route with no row passes: it is a read, a person's own record, or
// it checks in its own handler (TestEveryActionRouteAsksForARight).
func roleMayRunRoute(tenantID, pattern, role string) (bool, error) {
	needs := routeRecordRights[pattern]
	if len(needs) == 0 || engines.HasFullAccess(role) || engines.RoleMayCallRoute(tenantID, role, pattern) {
		return true, nil
	}
	for _, need := range needs {
		doctype, action, _ := strings.Cut(need, ":")
		if doctype == "right" {
			if engines.RoleMayUseRight(tenantID, role, action) {
				return true, nil
			}
			continue
		}
		ok, err := engines.RoleMayOnDoctype(tenantID, role, doctype, action)
		if err != nil || ok {
			return ok, err
		}
	}
	return false, nil
}
