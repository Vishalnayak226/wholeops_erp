// The record right each route needs. A route that opens a record by its
// own URL (/api/v1/doc/...) asks the role for that record type; a route that
// does one step of the work (approve a refund, map a SKU, move a bin) used to
// ask only that someone was signed in, unless its handler remembered to. The
// middleware reads this table for every request, straight after
// routeAllowed, so the rule sits in one place and a screen that hides a button
// is never the only thing in the way (item 660.11). The reads joined it with
// item 664.1: a screen a role cannot open was hidden, but its lists answered.
package server

import (
	"slices"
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

// The same for reading (item 664.1).
var (
	// settingsReads: the client's own set-up.
	settingsReads = []string{"right:admin.settings"}
	// logReads: what ran, for everyone.
	logReads = []string{"right:audit.logs"}
	// stockReads: stock on hand by item.
	stockReads = []string{"Item:read", "DeliveryChallan:read"}
	// tillReads: what a till, its bills and its customers show.
	tillReads = []string{"POSCart:read", "POSSession:read", "SalesOrder:read"}
	// loyaltyReads: points, vouchers and campaigns.
	loyaltyReads = []string{"LoyaltyPointAdjustment:read", "Voucher:read", "POSCart:read"}
	// orderReads: an order and the queues it moves through.
	orderReads = []string{"SalesOrder:read"}
	// packReads: packing and picking an order.
	packReads = []string{"FulfillmentTask:read", "ShippingPackage:read", "SalesOrder:read"}
	// shipReads: courier rates and labels.
	shipReads = []string{"LogisticsBooking:read", "FulfillmentTask:read", "ShippingPackage:read"}
	// channelReads: a marketplace or web shop, its listings and its feeds.
	channelReads = []string{"Channel:read"}
	// binReads: what lies in a bin and where to put more.
	binReads = []string{"Bin:read", "WarehouseTask:read", "Item:read"}
	// refillReads: bins to refill.
	refillReads = []string{"BinReplenishmentRule:read", "Bin:read", "WarehouseTask:read"}
	// countReads: cycle counts.
	countReads = []string{"CycleCountLine:read", "CycleClass:read"}
	// periodReads: accounting periods and their close.
	periodReads = []string{"right:finance.statements", "right:finance.post", "PeriodCloseRequest:read", "PeriodCloseTaskRule:read"}
	// setOffReads: set-off between a customer and a vendor.
	setOffReads = []string{"SetOffVoucher:read", "right:finance.statements", "right:finance.post"}
	// contentReads: product content and the feeds built from it.
	contentReads = []string{"ProductMedia:read", "ProductContent:read", "ProductFamily:read"}
	// aiPhotoReads: photo drafts.
	aiPhotoReads = []string{"ProductMedia:read", "right:admin.ai_photos"}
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

	// Reads (664.1): a list or a page asks for one of the records it shows.
	"GET /api/v1/setup/path/{step}/history":                            settingsReads,
	"GET /api/v1/unicommerce/credentials":                              settingsReads,
	"GET /api/v1/pinelabs/credentials":                                 settingsReads,
	"GET /api/v1/clevertap/credentials":                                settingsReads,
	"GET /api/v1/print/agent/log":                                      logReads,
	"GET /api/v1/print/qz/log":                                         logReads,
	"GET /api/v1/integration/logs":                                     logReads,
	"GET /api/v1/clevertap/logs":                                       logReads,
	"GET /api/v1/stock-locations/balance":                              {"right:admin.stock_locations", "StockMove:read", "InventoryAdjustment:read"},
	"GET /api/v1/inventory/stock":                                      stockReads,
	"GET /api/v1/reports/current-stock":                                stockReads,
	"GET /api/v1/optimization/replenishment-suggestions":               {"Item:read"},
	"GET /api/v1/wms/owner-availability":                               {"Item:read"},
	"GET /api/v1/inventory/consumption/book":                           {"MaterialIssue:read", "Item:read"},
	"GET /api/v1/pos/advances":                                         tillReads,
	"GET /api/v1/pos/tenders":                                          tillReads,
	"GET /api/v1/pos/salesmen":                                         tillReads,
	"GET /api/v1/pos/bills":                                            tillReads,
	"GET /api/v1/pos/sales-history":                                    tillReads,
	"GET /api/v1/pos/lost-sales/offer":                                 tillReads,
	"GET /api/v1/pos/bulk-bills/check/{id}":                            tillReads,
	"GET /api/v1/pos/loyalty/redemption/status":                        tillReads,
	"GET /api/v1/pos/customer-context":                                 tillReads,
	"GET /api/v1/pos/bought-together":                                  tillReads,
	"GET /api/v1/pos/session/summary":                                  tillReads,
	"GET /api/v1/pos/held-bills":                                       tillReads,
	"GET /api/v1/pos/bills/{id}/correction":                            tillReads,
	"GET /api/v1/pos/returns/{id}/correction":                          tillReads,
	"GET /api/v1/returns/eligibility":                                  {"POSCart:read", "POSSession:read", "SalesOrder:read", "ReturnRequest:read"},
	"GET /api/v1/sales/custom-orders/choices":                          {"CustomOrderRule:read", "CustomOrderQuote:read", "POSCart:read", "POSSession:read", "SalesOrder:read"},
	"GET /api/v1/pricing/flags":                                        {"PriceListVersion:read"},
	"GET /api/v1/loyalty/vouchers":                                     loyaltyReads,
	"GET /api/v1/loyalty/campaigns":                                    loyaltyReads,
	"GET /api/v1/loyalty/ledger":                                       loyaltyReads,
	"GET /api/v1/oms/orders":                                           orderReads,
	"GET /api/v1/oms/orders/search":                                    orderReads,
	"GET /api/v1/oms/orders/{id}":                                      orderReads,
	"GET /api/v1/oms/queues":                                           orderReads,
	"GET /api/v1/oms/queues/{queue}":                                   orderReads,
	"GET /api/v1/optimization/sla-breaches":                            orderReads,
	"GET /api/v1/unicommerce/orders":                                   orderReads,
	"GET /api/v1/oms/pick-queue":                                       packReads,
	"GET /api/v1/oms/shipping-packages":                                packReads,
	"GET /api/v1/wms/packing-validation":                               packReads,
	"GET /api/v1/wms/pack-template/resolve":                            packReads,
	"GET /api/v1/oms/gate-passes":                                      {"GatePass:read"},
	"GET /api/v1/marketplace/logistics/serviceability":                 shipReads,
	"GET /api/v1/marketplace/logistics/label":                          shipReads,
	"GET /api/v1/marketplace/couriers/rates":                           shipReads,
	"GET /api/v1/marketplace/logistics/label.pdf":                      shipReads,
	"GET /api/v1/marketplace/sku-mappings":                             {"Channel:read", "SalesOrder:read"},
	"GET /api/v1/marketplace/sku-exceptions":                           {"Channel:read", "SalesOrder:read"},
	"GET /api/v1/marketplace/connectors":                               channelReads,
	"GET /api/v1/marketplace/connectors/health":                        channelReads,
	"GET /api/v1/marketplace/channels/{channel}/listings":              channelReads,
	"GET /api/v1/marketplace/channels/{channel}/listings/link-preview": channelReads,
	"GET /api/v1/oms/online-selling":                                   channelReads,
	"GET /api/v1/oms/channels-dashboard":                               channelReads,
	"GET /api/v1/oms/channels-dashboard/{channel}/drift":               channelReads,
	"GET /api/v1/marketplace/channels/{channel}/file-profile":          channelReads,
	"GET /api/v1/marketplace/channels/{channel}/stock-sheet":           channelReads,
	"GET /api/v1/marketplace/channels/{channel}/dispatch-sheet":        channelReads,
	"GET /api/v1/shopify/{channel}":                                    channelReads,
	"GET /api/v1/shopify/{channel}/links":                              channelReads,
	"GET /api/v1/shopify/{channel}/mismatch":                           channelReads,
	"GET /api/v1/unicommerce/inventory-syncs":                          channelReads,
	"GET /api/v1/pim/listing-drift":                                    channelReads,
	"GET /api/v1/pim/publish-preview":                                  channelReads,
	"GET /api/v1/pim/publish/{jobID}":                                  {"Channel:read", "ProductMedia:read", "ProductContent:read", "ProductFamily:read", "Item:read"},
	"GET /api/v1/pim/publish-log":                                      {"ProductMedia:read", "ProductContent:read", "ProductFamily:read", "Channel:read"},
	"GET /api/v1/oms/bundles/{sku}/availability":                       {"ProductBundle:read", "SalesOrder:read"},
	"GET /api/v1/wms/pick-list":                                        {"FulfillmentTask:read", "ShippingPackage:read", "Bin:read", "WarehouseTask:read", "Wave:read"},
	"GET /api/v1/wms/lpn/contents":                                     {"LPN:read", "WarehouseTask:read"},
	"GET /api/v1/wms/bin-contents":                                     binReads,
	"GET /api/v1/wms/putaway/suggest-bin":                              binReads,
	"GET /api/v1/wms/batch/allocation-preview":                         binReads,
	"GET /api/v1/wms/bin-replenishment/suggestions":                    refillReads,
	"GET /api/v1/wms/bin-replenishment/demand-driven":                  refillReads,
	"GET /api/v1/wms/bin-replenishment/wave":                           refillReads,
	"GET /api/v1/wms/bin-replenishment/dynamic-pickface":               refillReads,
	"GET /api/v1/wms/wave/pick-list":                                   {"Wave:read", "FulfillmentTask:read", "ShippingPackage:read"},
	"GET /api/v1/wms/wave/monitor":                                     {"Wave:read", "FulfillmentTask:read", "ShippingPackage:read"},
	"GET /api/v1/wms/cycle-count/abc-plan":                             countReads,
	"GET /api/v1/wms/cycle-count/session":                              countReads,
	"GET /api/v1/wms/cycle-count/plan":                                 countReads,
	"GET /api/v1/wms/cockpit":                                          {"WarehouseTask:read", "FulfillmentTask:read", "ShippingPackage:read"},
	"GET /api/v1/wms/sortation/slots":                                  {"SortSlot:read"},
	"GET /api/v1/wms/loading/bol":                                      {"LoadingTask:read"},
	"GET /api/v1/wms/facility/children":                                {"Location:read"},
	"GET /api/v1/wms/facility/descendants":                             {"Location:read"},
	"GET /api/v1/wms/owner/mixed-locations":                            {"Bin:read", "WarehouseTask:read"},
	"GET /api/v1/wms/labor/plan":                                       {"LaborOperation:read", "LaborStandard:read"},
	"GET /api/v1/wms/billing/charges":                                  {"CapturedCharge:read", "right:finance.statements", "right:finance.post"},
	"GET /api/v1/wms/billing/storage":                                  {"CapturedCharge:read", "right:finance.statements", "right:finance.post"},
	"GET /api/v1/finance/periods":                                      periodReads,
	"GET /api/v1/finance/periods/{id}/close-checklist":                 periodReads,
	"GET /api/v1/finance/periods/{id}/close-board":                     periodReads,
	"GET /api/v1/finance/gstr1-filed":                                  {"right:finance.statements", "right:finance.post"},
	"GET /api/v1/finance/fx-revaluation":                               {"right:finance.statements", "right:finance.post"},
	"GET /api/v1/finance/set-off/suggestions":                          {"PartyPair:read", "SetOffVoucher:read", "right:finance.statements", "right:finance.post"},
	"GET /api/v1/finance/set-off/pairs/{id}/balances":                  setOffReads,
	"GET /api/v1/finance/set-off/{id}/statement":                       setOffReads,
	"GET /api/v1/finance/bank-reconciliation/workbench":                {"BankStatementLine:read", "BankAccount:read", "right:finance.statements", "right:finance.post"},
	"GET /api/v1/finance/bank-reconciliation/lines/{id}/candidates":    {"BankStatementLine:read", "BankAccount:read", "right:finance.statements", "right:finance.post"},
	"GET /api/v1/finance/payment-proposal/{id}/payment-file":           {"PaymentProposal:update", "right:finance.post"},
	"GET /api/v1/finance/payment-proposal/{id}/utrs":                   {"PaymentProposal:read", "right:finance.statements", "right:finance.post"},
	"GET /api/v1/finance/tds/due":                                      {"VendorInvoice:read", "TDSDeposit:read", "TDSCertificate:read", "right:finance.statements", "right:finance.post"},
	"GET /api/v1/finance/tds/certificates":                             {"VendorInvoice:read", "TDSDeposit:read", "TDSCertificate:read", "right:finance.statements", "right:finance.post"},
	"GET /api/v1/finance/tally-opening":                                {"TallyOpening:read", "JournalVoucher:read", "right:finance.statements", "right:finance.post"},
	"GET /api/v1/procurement/expense-bills":                            {"VendorInvoice:read", "right:finance.statements", "right:finance.post"},
	"GET /api/v1/crm/readiness":                                        {"Campaign:read"},
	"GET /api/v1/service/desk":                                         {"ServiceTicket:read"},
	"GET /api/v1/service/contracts/{id}":                               {"ServiceContract:read"},
	"GET /api/v1/projects/{id}/ledger":                                 {"Project:read"},
	"GET /api/v1/quality/aql-plan":                                     {"QualityInspection:read", "InspectionPlan:read", "InspectionLot:read"},
	"GET /api/v1/rfq/quotes":                                           {"RFQ:read", "VendorQuote:read"},
	"GET /api/v1/stickers/history":                                     {"Item:read", "StickerTemplate:read", "GRN:read"},
	"GET /api/v1/hr/appraisal-cycles/{id}/rating-spread":               {"AppraisalCycle:read", "Appraisal:update"},
	"GET /api/v1/manufacturing/material-plan":                          {"ProductionOrder:read"},
	"GET /api/v1/procurement/contract/{id}/summary":                    {"PurchaseOrder:read", "PurchaseContract:read"},
	"GET /api/v1/procurement/service-entry/po/{id}":                    {"ServiceEntrySheet:read", "PurchaseOrder:read"},
	"GET /api/v1/pim/completeness/{itemCode}":                          {"ProductMedia:read", "ProductContent:read", "ProductFamily:read", "Item:read"},
	"GET /api/v1/pim/dashboard":                                        contentReads,
	"GET /api/v1/pim/reports/{name}":                                   contentReads,
	"GET /api/v1/pim/workbench":                                        contentReads,
	"GET /api/v1/pim/content-assist/{itemCode}":                        contentReads,
	"GET /api/v1/pim/content-assist-shapes":                            contentReads,
	"GET /api/v1/pim/search-feed.csv":                                  contentReads,
	"GET /api/v1/pim/content/{id}/versions":                            contentReads,
	"GET /api/v1/pim/media":                                            contentReads,
	"GET /api/v1/pim/media/{id}/file":                                  contentReads,
	"GET /api/v1/pim/media/transform-presets":                          contentReads,
	"GET /api/v1/pim/media/{id}/transform/{preset}":                    contentReads,
	"GET /api/v1/pim/media/search":                                     contentReads,
	"GET /api/v1/pim/markdown-calendar":                                {"MarkdownPlan:read"},
	"GET /api/v1/pim/ai-photos/status":                                 {"Item:read", "ProductMedia:read", "ProductContent:read", "ProductFamily:read", "right:admin.ai_photos"},
	"GET /api/v1/pim/ai-photos/runs/{id}":                              {"Item:read", "ProductMedia:read", "ProductContent:read", "ProductFamily:read", "right:admin.ai_photos"},
	"GET /api/v1/pim/ai-photos/usage":                                  aiPhotoReads,
	"GET /api/v1/pinelabs/transactions":                                {"POSCart:update", "right:finance.statements"},
}

// roleMayRunRoute reports whether the role holds a record right the route
// needs. A route with no row passes: it is a person's own record, it shows no
// record, or it checks in its own handler (TestEveryActionRouteAsksForARight).
func roleMayRunRoute(tenantID, pattern, role string) (bool, error) {
	if engines.HasFullAccess(role) {
		return true, nil
	}
	return holdsARight(tenantID, pattern, role, func(doctype, action string) (bool, error) {
		return engines.RoleMayOnDoctype(tenantID, role, doctype, action)
	})
}

// holdsARight is that rule for a role without full access: a screen lends it
// the route, or it holds any one of the rights in the route's row. may answers
// for a record type.
func holdsARight(tenantID, pattern, role string, may func(doctype, action string) (bool, error)) (bool, error) {
	needs := routeRecordRights[pattern]
	if len(needs) == 0 || engines.RoleMayCallRoute(tenantID, role, pattern) {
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
		if ok, err := may(doctype, action); err != nil || ok {
			return ok, err
		}
	}
	return false, nil
}

// refusedSteps lists the steps ("orders/{id}/cancel") the role is refused, for
// the browser to hide their buttons (item 675.1). may is answered from the
// grants the caller has read already, so the list costs no query.
func refusedSteps(tenantID, role string, may func(doctype, action string) bool) []string {
	refused := []string{}
	for pattern := range routeRecordRights {
		step, writes := strings.CutPrefix(pattern, "POST /api/v1/")
		if !writes {
			continue
		}
		if ok, _ := holdsARight(tenantID, pattern, role, func(d, a string) (bool, error) { return may(d, a), nil }); !ok {
			refused = append(refused, step)
		}
	}
	slices.Sort(refused)
	return refused
}
