// server: every long action is tracked here, once, for the Progress list.

package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"unicode"

	"wholeops_erp/engines"
)

// 577.1: apiMiddleware serves every signed-in call through serveTracked, so a
// long action shows on its user's Progress list while it works and stays there
// with the time it took (engines/task_runs.go). No handler opts in.
//
//   - longTasks names the actions people start and wait for. They are listed
//     from the first second and always kept.
//   - Any other write, or any bulk export, that runs past three seconds is
//     listed too, named from its address - so an action nobody thought of as
//     long still shows on the day it is.
//   - shortTasks are never listed: a till's checkout or a list's own query is
//     waited for on its screen, however slow the day is.
//
// A handler that queues a background job, or starts an uploaded workbook's
// run, is dropped from the list by that call: the job is listed itself.

// longTask is how one long action is listed.
type longTask struct {
	Name   string
	Module string // "" = from the record type in the address, else the route's capability
	Slow   bool   // listed only past three seconds: a check or a preview
}

var longTasks = map[string]longTask{
	// Imports and uploads
	"POST /api/v1/import/{doctype}":                          {Name: "Import"},
	"POST /api/v1/import-jobs/{id}/resume":                   {Name: "Import again"},
	"POST /api/v1/pos/offers/item-lists":                     {Name: "Import · offer lists"},
	"POST /api/v1/import-batches":                            {Name: "Import · read file", Module: "admin"},
	"POST /api/v1/import-batches/{id}/validate":              {Name: "Import · check", Module: "admin"},
	"POST /api/v1/import-batches/{id}/preview":               {Name: "Import · preview", Module: "admin", Slow: true},
	"POST /api/v1/import-batches/{id}/commit":                {Name: "Import · commit", Module: "admin"},
	"POST /api/v1/import-batches/{id}/reconcile":             {Name: "Import · reconcile", Module: "admin"},
	"POST /api/v1/import-batches/{id}/resume":                {Name: "Import · resume", Module: "admin"},
	"POST /api/v1/pim/import-templates/{id}/import":          {Name: "Import", Module: "pim"},
	"POST /api/v1/pim/import-templates/{id}/preview":         {Name: "Import check", Module: "pim", Slow: true},
	"POST /api/v1/pim/import/{doctype}/preview":              {Name: "Import check", Slow: true},
	"POST /api/v1/pim/product-sheet/import":                  {Name: "Import · product sheet", Module: "pim"},
	"POST /api/v1/pim/product-sheet/preview":                 {Name: "Check · product sheet", Module: "pim", Slow: true},
	"POST /api/v1/pim/media/bulk-upload":                     {Name: "Upload photos", Module: "pim"},
	"POST /api/v1/finance/bank-statement/import":             {Name: "Import · bank statement"},
	"POST /api/v1/gstr2b/import":                             {Name: "Import · GSTR-2B", Module: "finance"},
	"POST /api/v1/marketplace/channels/{channel}/order-file": {Name: "Import · orders", Module: "fulfillment"},
	"POST /api/v1/procurement/bulk-upload/apply":             {Name: "Bulk Purchase"},
	"POST /api/v1/procurement/bulk-upload/preview":           {Name: "Check · Bulk Purchase", Slow: true},
	"POST /api/v1/procurement/purchase-jobs":                 {Name: "Purchase to Store"},
	"POST /api/v1/sales/bulk-upload/apply":                   {Name: "Sales upload", Module: "fulfillment"},
	"POST /api/v1/sales/bulk-upload/preview":                 {Name: "Check · Sales upload", Module: "fulfillment", Slow: true},
	"POST /api/v1/admin/setup-workbook/apply":                {Name: "Setup Workbook"},
	"POST /api/v1/admin/setup-workbook/preview":              {Name: "Check · Setup Workbook", Slow: true},
	"POST /api/v1/admin/migration/runs":                      {Name: "Migration · read files"},
	"POST /api/v1/admin/migration/runs/{id}/detect":          {Name: "Migration · check"},
	"POST /api/v1/admin/migration/runs/{id}/confirm":         {Name: "Migration · load"},
	"POST /api/v1/admin/migration/runs/{id}/continue":        {Name: "Migration · load"},
	"POST /api/v1/admin/migration/history":                   {Name: "Migration history · read file"},
	"POST /api/v1/admin/migration/history/{id}/check":        {Name: "Migration history · check"},
	"POST /api/v1/admin/migration/history/{id}/post":         {Name: "Migration history · post"},
	"POST /api/v1/admin/migration/history/{id}/finish":       {Name: "Migration history · finish"},

	// Exports and files
	"POST /api/v1/pim/export-templates/{id}/run":        {Name: "Export", Module: "pim"},
	"POST /api/v1/pim/feeds/{id}/run":                   {Name: "Feed", Module: "pim"},
	"GET /api/v1/pim/product-groups/{id}/export.csv":    {Name: "Export · group", Module: "pim"},
	"GET /api/v1/pim/search-feed.csv":                   {Name: "Export · search feed", Module: "pim"},
	"GET /api/v1/pim/media/bulk-download":               {Name: "Download photos", Module: "pim"},
	"GET /api/v1/hr/payroll-export":                     {Name: "Export · payroll"},
	"GET /api/v1/admin/setup-workbook/export":           {Name: "Export · Setup Workbook"},
	"GET /api/v1/admin/audit-logs/forensic-export":      {Name: "Export · evidence"},
	"GET /api/v1/admin/audit-logs/archives/{id}/export": {Name: "Export · activity archive"},
	"GET /api/v1/addons/{id}/export":                    {Name: "Export · add-on"},
	"POST /api/v1/dashboards/export":                    {Name: "Export · dashboard"},
	"POST /api/v1/oms/labels.pdf":                       {Name: "Shipping labels"},
	"POST /api/v1/store-app/labels":                     {Name: "Labels"},

	// Items, prices and channels
	"POST /api/v1/pim/bulk-edit":                                      {Name: "Bulk edit"},
	"POST /api/v1/pim/assortment/bulk":                                {Name: "Assortment"},
	"POST /api/v1/pim/barcode/generate":                               {Name: "Barcodes"},
	"POST /api/v1/pim/publish":                                        {Name: "Publish", Slow: true},
	"POST /api/v1/pim/channels/{code}/pull-state":                     {Name: "Read listings"},
	"POST /api/v1/pim/channels/{code}/apply-pack":                     {Name: "Apply channel pack"},
	"POST /api/v1/pim/market-harvest/reparse":                         {Name: "Market prices · read again"},
	"POST /api/v1/pim/tasks/bulk":                                     {Name: "Bulk tasks"},
	"POST /api/v1/pim/workflow-runs/bulk":                             {Name: "Bulk workflow"},
	"POST /api/v1/pricing/endings/apply":                              {Name: "Price endings", Module: "pim"},
	"POST /api/v1/pricing/endings/preview":                            {Name: "Check · price endings", Module: "pim", Slow: true},
	"POST /api/v1/data-quality/scan":                                  {Name: "Data quality scan", Module: "pim"},
	"POST /api/v1/marketplace/channels/{channel}/listings/pull":       {Name: "Read listings", Module: "fulfillment"},
	"POST /api/v1/marketplace/channels/{channel}/listings/stock-sync": {Name: "Stock sync", Module: "fulfillment"},
	"POST /api/v1/marketplace/channels/{channel}/sync-inventory":      {Name: "Stock sync", Module: "fulfillment"},
	"POST /api/v1/marketplace/channels/{channel}/pull-orders":         {Name: "Fetch orders", Module: "fulfillment"},
	"POST /api/v1/marketplace/channels/{channel}/push-status":         {Name: "Send order status", Module: "fulfillment"},
	"POST /api/v1/shopify/{channel}/do/{action}":                      {Name: "Shopify", Module: "fulfillment"},
	"POST /api/v1/oms/online-selling/stock-sync":                      {Name: "Stock sync"},

	// Orders and stores
	"POST /api/v1/oms/orders/bulk":                  {Name: "Orders"},
	"POST /api/v1/oms/manifests/all":                {Name: "Manifests"},
	"POST /api/v1/oms/freight/reconcile":            {Name: "Match freight"},
	"POST /api/v1/oms/settlements/reconcile":        {Name: "Match settlements"},
	"POST /api/v1/marketplace/settlement/reconcile": {Name: "Match settlements", Module: "fulfillment"},
	"POST /api/v1/pinelabs/reconcile":               {Name: "Match Pine Labs"},

	// Stock and warehouse
	"POST /api/v1/planning/runs":                                {Name: "Planning run", Module: "inventory"},
	"POST /api/v1/planning/proposals/generate":                  {Name: "Order proposals", Module: "inventory"},
	"POST /api/v1/planning/daily-position/rebuild":              {Name: "Rebuild daily stock", Module: "inventory"},
	"POST /api/v1/stock-requests/auto-run":                      {Name: "Auto stock requests", Module: "inventory"},
	"POST /api/v1/inventory/adjustments/{id}/post":              {Name: "Post adjustment"},
	"POST /api/v1/inventory/treatment-correction/apply":         {Name: "Correct stock treatment"},
	"POST /api/v1/grn-steps/{id}/post-all":                      {Name: "Receive all", Module: "procurement"},
	"POST /api/v1/procurement/vendor-rebates/calculate":         {Name: "Vendor rebates"},
	"POST /api/v1/wms/putaway/all":                              {Name: "Put away all"},
	"POST /api/v1/wms/bin-replenishment/all":                    {Name: "Refill all bins"},
	"POST /api/v1/wms/bin-replenishment/dynamic-pickface/apply": {Name: "Pick faces"},
	"POST /api/v1/wms/bin-generator":                            {Name: "Make bins"},
	"POST /api/v1/wms/facility/copy":                            {Name: "Copy warehouse setup"},
	"POST /api/v1/wms/wave/template/run":                        {Name: "Make waves"},
	"POST /api/v1/wms/cycle-count/post-approved":                {Name: "Post counts"},
	"POST /api/v1/wms/cycle-count/reconcile":                    {Name: "Match count"},
	"POST /api/v1/wms/physical-inventory/start":                 {Name: "Start stock take"},
	"POST /api/v1/wms/physical-inventory/reconcile":             {Name: "Match stock take"},
	"POST /api/v1/wms/physical-inventory/close":                 {Name: "Close stock take"},

	// Money and people
	"POST /api/v1/approval/bulk-decide":                   {Name: "Approvals"},
	"POST /api/v1/approval/decide-batch":                  {Name: "Approvals"},
	"POST /api/v1/assets/depreciation/run":                {Name: "Depreciation"},
	"POST /api/v1/assets/leases/run":                      {Name: "Leases"},
	"POST /api/v1/projects/revenue/run":                   {Name: "Project revenue", Module: "finance"},
	"POST /api/v1/einvoice/run":                           {Name: "E-invoices", Module: "finance"},
	"POST /api/v1/gstr2b/reconcile":                       {Name: "Match GSTR-2B", Module: "finance"},
	"POST /api/v1/finance/bank-reconcile":                 {Name: "Match bank"},
	"POST /api/v1/finance/bank-reconciliation/rule-match": {Name: "Match bank by rules"},
	"POST /api/v1/finance/fx-revaluation":                 {Name: "Currency revaluation"},
	"POST /api/v1/finance/summary-invoices":               {Name: "Summary invoices"},
	"POST /api/v1/finance/tally-opening/send":             {Name: "Tally opening"},
	"POST /api/v1/finance/periods/{id}/close":             {Name: "Close period"},
	"POST /api/v1/hr/run-payroll":                         {Name: "Payroll"},
	"POST /api/v1/hr/run-payroll/everyone":                {Name: "Payroll · everyone"},
	"POST /api/v1/hr/post-payslips":                       {Name: "Post payslips"},
	"POST /api/v1/hr/give-shifts":                         {Name: "Give shifts"},

	// Customers
	"POST /api/v1/loyalty/coupons/generate":            {Name: "Make coupons"},
	"POST /api/v1/integrations/clevertap/segment-sync": {Name: "Segment sync", Module: "crm"},
	"POST /api/v1/crm/meta-ads/accounts/{id}/pull":     {Name: "Read Meta ads"},

	// Settings
	"POST /api/v1/heals/{id}/run":                         {Name: "Heal"},
	"POST /api/v1/heals/past-names/apply":                 {Name: "Heal · past names"},
	"POST /api/v1/heals/past-names/preview":               {Name: "Check · past names", Slow: true},
	"POST /api/v1/heals/own-design/apply":                 {Name: "Heal · own design no"},
	"POST /api/v1/heals/own-design/preview":               {Name: "Check · own design no", Slow: true},
	"POST /api/v1/admin/audit-logs/archive":               {Name: "Archive activity log"},
	"POST /api/v1/admin/audit-logs/checkpoint":            {Name: "Seal activity log"},
	"POST /api/v1/admin/audit-logs/archives/{id}/restore": {Name: "Restore activity archive"},
	"POST /api/v1/admin/security/export":                  {Name: "Security export"},
	"POST /api/v1/admin/security/export/backfill":         {Name: "Security export · older"},
	"POST /api/v1/admin/security/detections/run":          {Name: "Security checks"},
	"POST /api/v1/admin/data-governance/masked-copy":      {Name: "Masked copy"},
	"POST /api/v1/admin/sandbox-tenants":                  {Name: "Make sandbox"},
	"POST /api/v1/admin/sandbox-tenants/{id}/reset":       {Name: "Reset sandbox"},
	"POST /api/v1/admin/tenant/provision":                 {Name: "Make client"},
	"POST /api/v1/admin/scale-test":                       {Name: "Scale test"},
	"POST /api/v1/admin/saas/reconcile":                   {Name: "Match subscriptions"},
}

// shortTasks are actions whose address reads like long work but is not, or
// that their own screen waits for. They are never listed.
var shortTasks = map[string]bool{
	"POST /api/v1/checkout":                                    true, // the till waits for its own bill
	"POST /api/v1/dashboards/query":                            true, // a widget's read
	"POST /api/v1/images":                                      true, // one photo of many: the screen lists the whole lot itself
	"POST /api/v1/images/drop":                                 true,
	"POST /api/v1/procurement/purchase-order/{id}/images":      true,
	"POST /api/v1/reports/ask/words":                           true,
	"POST /api/v1/reports/export":                              true, // queues the export, which is listed itself
	"POST /api/v1/pos/bulk-bills":                              true, // starts the run, which is listed itself (Bulk Billing)
	"POST /api/v1/pos/bulk-bills/check":                        true, // answers at once; its screen follows the check
	"POST /api/v1/pos/bulk-bills/{id}/check":                   true, // the same check, from the kept file
	"GET /api/v1/reports/exports":                              true, // the list of exports
	"POST /api/v1/pim/value-rules/run":                         true, // queues the job, which is listed itself
	"POST /api/v1/pim/value-rules/{code}/run":                  true,
	"POST /api/v1/asset-counts/{id}/scan":                      true, // one tag
	"POST /api/v1/wms/loading/scan":                            true, // one parcel
	"POST /api/v1/logs/browser-error":                          true,
	"POST /api/v1/uploads":                                     true, // the upload shows its own bar (297.2)
	"PUT /api/v1/uploads/{id}":                                 true,
	"POST /api/v1/me/tasks/{id}/cancel":                        true,
	"POST /api/v1/pim/import/hook":                             true, // another system's call, no user waits
	"POST /api/v1/import-batches/{id}/approve":                 true, // a decision, not work
	"POST /api/v1/import-batches/{id}/discard":                 true,
	"POST /api/v1/import/{doctype}/detect-columns":             true, // reads the header row
	"POST /api/v1/pim/import-schedules/{id}/rotate-hook-token": true,
	"POST /api/v1/loyalty/coupons/export":                      true, // logs the export the browser makes
	"GET /api/v1/reports/export/{id}":                          true, // the finished file
	"GET /api/v1/import-jobs/{id}/failed-rows.csv":             true,
	"GET /api/v1/pim/import-jobs/{id}/errors.csv":              true,
	"GET /api/v1/admin/security/export":                        true, // its settings
	"POST /api/v1/admin/security/export/test":                  true,
	"POST /api/v1/admin/security/freeze-exports":               true,
}

// taskRecorder keeps the answer's status, and the head of an error answer so
// the list can say why a run failed.
type taskRecorder struct {
	exportStatusRecorder
	errBody bytes.Buffer
}

func (t *taskRecorder) Write(b []byte) (int, error) {
	if !t.wroteHeader {
		t.status, t.wroteHeader = http.StatusOK, true
	}
	if t.status >= 400 && t.errBody.Len() < 4096 {
		t.errBody.Write(b[:min(len(b), 4096-t.errBody.Len())])
	}
	return t.ResponseWriter.Write(b)
}

func (t *taskRecorder) errorText() string {
	var body apiErrorBody
	if json.Unmarshal(t.errBody.Bytes(), &body) == nil {
		if body.Detail != "" {
			return body.Detail
		}
		if body.Error != "" {
			return body.Error
		}
	}
	return "It did not finish."
}

// serveTracked runs the handler, with a run open around it when the call is
// one the Progress list shows. command is the route's pattern.
func serveTracked(w http.ResponseWriter, r *http.Request, next http.HandlerFunc, tenantID, userID, purpose, command string) {
	task, listed := longTasks[command]
	if userID == "" || purpose != "" || shortTasks[command] ||
		(!listed && (r.Method == http.MethodGet || r.Method == http.MethodHead) && !isBulkExport(r)) {
		next.ServeHTTP(w, r)
		return
	}
	if !listed {
		task = longTask{Name: taskNameFromRoute(command), Slow: true}
	}
	module := task.Module
	if module == "" {
		if doctype := r.PathValue("doctype"); doctype != "" {
			module = engines.TaskModuleForDoctype(tenantID, doctype)
		} else {
			module = engines.TaskModuleFor(routeCapabilities[command].Capability)
		}
	}
	run := engines.BeginTaskRun(tenantID, userID, command, module, task.Name, !task.Slow)
	if detail := taskDetail(r); detail != "" {
		run.AddLabel(detail)
	}
	if q := r.URL.Query(); q.Get("dry_run") == "1" || q.Get("preview") == "1" {
		engines.TaskIsCheck()
	}
	rec := &taskRecorder{exportStatusRecorder: exportStatusRecorder{ResponseWriter: w, status: http.StatusOK}}
	returned := false
	defer func() {
		if r.MultipartForm != nil { // the handler has read the form by now
			for _, files := range r.MultipartForm.File {
				if len(files) > 0 {
					run.AddLabel(files[0].Filename)
					break
				}
			}
		}
		switch {
		case !returned:
			run.End("failed", "It stopped with an error.") // a panic, on its way to the recover above
		case !rec.wroteHeader && r.Context().Err() != nil:
			run.End("cancelled", "")
		case rec.status >= 400:
			run.End("failed", rec.errorText())
		default:
			run.End("done", "")
		}
	}()
	next.ServeHTTP(rec, r)
	returned = true
}

var taskUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F-]{27}$`)

// taskDetail names what the action is on, from the address: the record type,
// the channel, or the record's own number.
func taskDetail(r *http.Request) string {
	if doctype := r.PathValue("doctype"); doctype != "" {
		return engines.TaskDoctypeName(doctype)
	}
	for _, name := range []string{"channel", "code", "id"} {
		if v := r.PathValue(name); v != "" && len(v) <= 40 && !taskUUID.MatchString(v) {
			return v
		}
	}
	return ""
}

// taskNameFromRoute is the name of a slow action nobody named:
// "POST /api/v1/wms/wave/create" is "Wave create".
func taskNameFromRoute(pattern string) string {
	_, path, _ := strings.Cut(pattern, " ")
	words := []string{}
	for _, part := range strings.Split(strings.TrimPrefix(path, "/api/v1/"), "/") {
		if part != "" && !strings.HasPrefix(part, "{") {
			words = append(words, strings.NewReplacer("-", " ", "_", " ", ".", " ").Replace(part))
		}
	}
	if len(words) > 2 {
		words = words[len(words)-2:]
	}
	name := []rune(strings.Join(words, " "))
	if len(name) == 0 {
		return "Action"
	}
	name[0] = unicode.ToUpper(name[0])
	return string(name)
}
