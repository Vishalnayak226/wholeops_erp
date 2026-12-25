---
doc_id: DOC-PRODUCT-CAPABILITY-MATURITY
title: Capability maturity
type: generated
status: active
owner: product-owner
authority: projection
confidentiality: internal
last_verified: 2026-09-10
---

# Capability maturity

<!-- GENERATED FILE - DO NOT EDIT BY HAND.
     Source: `engines.CapabilityMaturityRegistry()` (`engines/capability_maturity.go`)
     Regenerate: `pwsh docs/update-docs.ps1 -Group Content` -->

> **Generated 2026-09-10.** This page is produced from `engines.CapabilityMaturityRegistry()` (`engines/capability_maturity.go`), for this source revision.
> It is not release or tenant assurance. Hand edits are lost on the next run - change the source instead.

Maturity is per configuration, not per module: the online till and the offline till are both the `sales` module and are not equally proven. **Experimental** - synthetic data only. **Preview** - built and tested, known limits, pilot use. **Production** - journey, control, documentation, restore and UAT evidence, with a live run on a client on record. **Certified** - external validation with an expiry (none yet). A module with no entry, a Certified entry past its expiry, or a Production entry without dated evidence fails `TestStage47175EveryModuleHasAMaturityEntry`. The Control Panel carries the same list (`capability_maturity`).

| Level | Capabilities |
|---|---|
| Experimental | 2 |
| Preview | 19 |
| Production | 17 |
| Certified | 0 |

## Production

| Capability | Module | Evidence | Limits | Verified |
|---|---|---|---|---|
| Core · stores, users, roles, masters (`core.masters`) | `core` | docs/qa/guide-org-cycle-2026-10-27.md §2 (BA setup on app); engines/role_templates.go; docs/guides/admin-guide.md §A; docs/operations/restore-drill-log.md | - | 2026-10-28 |
| CRM · customer reports, segments, templates (`crm_loyalty.segments_reports`) | `crm_loyalty` | docs/qa/guide-org-cycle-2026-10-27.md §6 (ten CRM reports, segment, explain view on app); docs/guides/user-guide.md CRM | - | 2026-10-28 |
| Finance · invoices, receipts, credit notes, GST and ageing reports (`finance.reconciling_reports`) | `finance` | docs/qa/guide-org-cycle-2026-10-27.md §7 (sales register, AR ageing, GSTR-1, trial balance tie on app); report control totals (engines/control_totals.go); docs/guides/user-guide.md Finance | - | 2026-10-28 |
| HR · attendance, leave, loan, payroll (`hr.payroll`) | `hr` | docs/qa/guide-org-cycle-2026-10-27.md §8 (payslips posted on app, PF, PT, TDS, ESI to the paise, GL balances); engines/sensitive_fields.go (payroll read policy); docs/guides/user-guide.md HR | - | 2026-10-28 |
| Inventory · transfers, adjustments, counts (`inventory.transfers_adjustments`) | `inventory` | docs/product/maturity-review-2026-12-17.md (18 transfers received on minn; its stock ledger check ties every night); engines/inventory.go; inventory.adjustment.post on the idempotency spine (engines/command_spine.go); stock_adjustment_burst detection | stock counts have no live run yet | 2026-12-17 |
| Manufacturing · BOM, production order, completion (`manufacturing.production`) | `manufacturing` | docs/product/maturity-review-2026-12-17.md (4 orders completed on app, costed); docs/qa/guide-org-cycle-2026-10-27.md §8 (local copy); engines/job_work.go | job work and MRP have no live run yet | 2026-12-17 |
| Master data · setup workbook (preview, apply, re-apply) (`master_data.setup_workbook`) | `master_data` | docs/product/maturity-review-2026-12-17.md (minn buys and transfers on what it set up); engines/setup_path.go; Stage 128 (one Excel per client); docs/guides/admin-guide.md Setup | - | 2026-12-17 |
| OMS · website order to doorstep (internal courier) (`oms.order_to_doorstep`) | `oms` | docs/qa/guide-org-cycle-2026-10-27.md §4 (accept, allocate, pick, pack, bill, manifest, handover on app); handover posts the sales invoice (engines/oms_bill.go); docs/guides/user-guide.md OMS | - | 2026-10-28 |
| OMS · sales return (approve, receive, QC, refund) (`oms.sales_return`) | `oms` | docs/qa/guide-org-cycle-2026-10-27.md §4 (RR on app, refund processed, on hand back); engines/returns_atomic.go (one transaction, idempotent); docs/guides/user-guide.md Returns | - | 2026-10-28 |
| PIM · attributes, channel export templates (`pim.attributes_templates`) | `pim` | docs/qa/guide-org-cycle-2026-10-27.md §5 (Shopify, Amazon, Myntra feeds checked header by header on app); docs/guides/user-guide.md PIM | - | 2026-10-28 |
| Procurement · PO, GRN, purchase return, bill match and pay (`procurement.po_to_pay`) | `procurement` | docs/product/maturity-review-2026-12-17.md (42 receipts, 11 bills paid on minn); docs/qa/guide-org-cycle-2026-10-27.md §8 (PO, GRN, return with debit note, bill matched and paid, duplicate held on app); engines/grn_steps_post.go; docs/guides/user-guide.md Procurement | - | 2026-12-17 |
| Quality · incoming inspection, hold, NCR (`quality.inspection_ncr`) | `quality` | docs/qa/guide-org-cycle-2026-10-27.md §8 (failed inspection → held stock → NCR closed on app); docs/guides/user-guide.md Quality | - | 2026-10-28 |
| Reports · the catalog (`reports.catalog`) | `reports` | docs/qa/guide-org-cycle-2026-10-27.md §7 (all 421 reports ran on app, slowest 330 ms); docs/product/report-catalog-coverage.md; TestReportColumnsMatchCatalogSpec | - | 2026-10-28 |
| POS · bill return, exchange, cancel (`sales.bill_return_exchange`) | `sales` | docs/product/maturity-review-2026-12-17.md (7 refunds processed on app); internal/server/handlers_pos_held.go; till_reversal_burst detection; docs/qa/guide-org-cycle-2026-10-27.md §3 | - | 2026-12-17 |
| POS · online till (cash, UPI, advance) (`sales.online_till`) | `sales` | docs/product/maturity-review-2026-12-17.md (first bills on minn 2026-12-10); docs/qa/guide-org-cycle-2026-10-27.md §3 (bills on app, 61-184 ms); till close variance → approval (engines/pos_session.go); docs/guides/user-guide.md POS; docs/operations/restore-drill-log.md; user approved the run 2026-10-28 | - | 2026-10-28 |
| Service · tickets (`service.tickets`) | `service` | docs/qa/guide-org-cycle-2026-10-27.md §8 (ticket assigned → resolved → closed on app; resolving a draft refused); docs/guides/user-guide.md Service | - | 2026-10-28 |
| WMS · rack allocation, pick by bin, pack, put-away (`wms.rack_pick_pack`) | `wms` | docs/qa/guide-org-cycle-2026-10-27.md §4, §8 (put-away, bin move, over-put-away refused on app); engines/wms_inbound_work.go; docs/guides/user-guide.md WMS | - | 2026-10-28 |

## Preview

| Capability | Module | Evidence | Limits | Verified |
|---|---|---|---|---|
| AI access · an assistant reads stock, orders, reports and makes drafts (`ai_access.assistant`) | `ai_access` | engines/ai_access_stage148_37.go; docs/guides/admin-guide.md AI assistant access | no client uses it yet; drafts only, a person submits each one; a full-access user cannot be its user | - |
| Assets · register, depreciation, disposal (`assets.lifecycle`) | `assets` | engines/asset_lifecycle.go; engines/asset_depreciation.go; docs/qa/guide-org-cycle-2026-10-27.md §8 (local copy, same day) | no client has an asset on the register yet | 2026-10-28 |
| Core · several legal entities and GSTINs (`core.legal_entities`) | `core` | TestStage372MultiEntityIntercompany (engines/intercompany_test.go); docs/guides/admin-guide.md B.3.0.3b | no client has two legal entities yet | 2026-11-06 |
| CRM · WhatsApp / SMS campaign send (`crm_loyalty.campaign_send`) | `crm_loyalty` | docs/qa/guide-org-cycle-2026-10-27.md §6 (sent locally with a test sender: matched 1, sent 1, delivered 1) | no client has a WhatsApp, SMS or email sender; WhatsApp needs a template name Meta approved | 2026-10-28 |
| Custom orders · priced from the metal rate, saved as an order (`custom_orders.configurator`) | `custom_orders` | engines/custom_orders_stage148_36.go; docs/guides/user-guide.md Custom jewellery order | no client uses it yet; needs a metal rate for the day | - |
| Expenses · claims and approval (`expenses.claims`) | `expenses` | engines/approval.go (maker-checker); docs/guides/user-guide.md Expenses | no client has made a claim yet | - |
| Finance · bank reconciliation (`finance.bank_reconciliation`) | `finance` | engines/bank_reconciliation.go; docs/qa/guide-org-cycle-2026-10-27.md §8 (local copy, same day) | no client has loaded a bank statement yet | 2026-12-17 |
| Finance · accounting periods, close, reopen (`finance.periods_close`) | `finance` | engines/accounting_periods.go; period_reopened detection; bld020_period_boundary_test.go | no client has closed a month yet | 2026-12-17 |
| Payments · Pine Labs terminal (`integrations.pinelabs`) | `integrations` | POST /api/v1/pinelabs/credentials; engines/partial_settlement.go | no client has a terminal connected | 2026-12-17 |
| Integrations · Shopify orders and inventory (`integrations.shopify`) | `integrations` | engines/channel_credentials.go; POST /api/v1/shopify/{channel}/credentials; integration tests against recorded responses | a Shopify test shop only; orders wait for Shopify's customer data approval (537.1) | - |
| Inventory · batch and serial tracking (`inventory.batch_serial`) | `inventory` | docs/product/maturity-review-2026-12-17.md (1,488 batches on minn); engines/serial_tracking.go; TestStage1481SerialPieceSellsAndReturnsAtItsOwnCost (engines/moving_cost_pieces_test.go) | batches run on minn every day; serial numbers have no live use yet | 2026-12-17 |
| Memo stock · vendor-owned stock, the sale raises the bill (`memo_stock.consignment`) | `memo_stock` | engines/memo_stock.go; docs/guides/user-guide.md Memo stock | no client uses it yet; serial and batch items cannot be memo stock; units lost or written off are settled with the vendor by hand | - |
| PIM · publish to Shopify (`pim.channel_publish`) | `pim` | release 0.19.0 (PIM publishes to Shopify linked); engines/marketplace.go | published to a Shopify test shop only; no client's shop is connected | - |
| RFQ · request, vendor quotes, selection (`rfq.quotes`) | `rfq` | POST /api/v1/rfq/{id}/quote, /rfq/select-quote (route_capabilities.go); docs/guides/user-guide.md RFQ | no client has raised one yet | - |
| POS · offline till (`sales.offline_till`) | `sales` | release 0.19.0 (offline sales on the till's day, held offline cash in the drawer); internal/server/handlers_pos_offline_sales.go; offline_sale_burst detection (49.5.4) | no client has sold offline yet; the server checks an offline sale from the till's own record | 2026-12-17 |
| Sales incentives · slabs, accrual, clawback, store app earnings (`sales_incentives.earnings`) | `sales_incentives` | engines/sales_incentives.go; docs/guides/user-guide.md Sales incentives | no client uses it yet; a split between salesmen at POS is API only; a failed POS accrual is only logged | - |
| Stickers · barcode and label printing (`stickers.labels`) | `stickers` | docs/product/maturity-review-2026-12-17.md (961 stickers asked for on minn); engines/print_documents.go; PrintBridge (docs/guides/admin-guide.md Printing) | on minn its DP27 refused 31 of 79 sticker runs on 2026-12-18 and 19 under PrintBridge 0.3.5; on 0.3.6, live since 2026-12-21, all 12 runs to 2026-12-25 went through first time; one client and one label printer so far | 2026-12-17 |
| Wholesale · summary invoice and drop ship (`wholesale.summary_dropship`) | `wholesale` | engines/wholesale_stage148_31_32.go; engines/summary_invoice_stage148_31.go; engines/dropship_stage148_32.go; docs/guides/user-guide.md Wholesale | no client uses it yet; an order mixing drop-ship and stock lines is refused | - |
| WMS · wave picking (`wms.wave_picking`) | `wms` | engines/wms.go; docs/qa/guide-org-cycle-2026-10-27.md §4 (local only) | the one live wave was never finished | 2026-12-17 |

## Experimental

| Capability | Module | Evidence | Limits | Verified |
|---|---|---|---|---|
| Courier · Delhivery, Shiprocket (API) (`integrations.courier_api`) | `integrations` | engines/marketplace.go (provider contract); bld031_provider_extension_contract_test.go (mocks) | no courier account; the live run used the internal courier only (docs/qa/guide-org-cycle-2026-10-27.md §2) | - |
| E-invoice · IRP (IRN) (`integrations.einvoice_irp`) | `integrations` | docs/product/einvoice-iris-irp-plan-2026-10-17.md; engines validateEInvoiceLock (75.2.7) | no IRP sandbox or GSP account connected; IRN fields are locked once present, never issued live | - |

