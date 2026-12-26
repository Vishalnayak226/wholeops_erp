---
doc_id: DOC-C44AC5B356-11
title: Admin Guide: Purchasing and vendors
type: procedure
status: draft
owner: documentation-maintainer
approvers: [documentation-maintainer, documentation-maintainer]
audience: [maintainers, documentation-maintainer]
applies_to: source documentation; scoped release acceptance required
authority: transition-copy
confidentiality: internal
last_verified: 2026-12-02
review_by: 2026-12-31
supersedes: none
superseded_by: none
verification_scope: metadata and lifecycle classification; domain acceptance pending
---

# Admin Guide: Purchasing and vendors

Continues [Part 4: Finance, integrations and go-live](admin-guide-finance-integrations-and-go-live.md) of the [Admin Guide](admin-guide.md).

#### B.3.12 RFQ to purchase order (Stages 73.2.1-73.2.3, decision D06)

- **Screen and API.** Procurement → RFQ / Quotes is its own lazy module (`public/view-rfq.js`). APIs: `POST /api/v1/rfq/save` (create, or update a Draft's lines), `POST /api/v1/rfq/{id}/invite` and `/decline`, `POST /api/v1/rfq/{id}/quote`, `GET /api/v1/rfq/{id}/comparison`, `POST /api/v1/rfq/{id}/award` (`quote_id`, optional `location`, `line_items` for free-text lines, `leave_out`). The older `/api/v1/rfq/quotes` and `/rfq/select-quote` still work.
- **Stored on the RFQ:** `lines` (line_no, sku or free text, uom, qty), `vendor_invitations` (vendor, Invited / Responded / Declined, due date, quote id; the old `invited_vendors` list is kept in step), `location`, `response_due_date`, and after the award `awarded_po_id` / `awarded_quote_id`.
- **Stored on a VendorQuote:** priced `lines` (quoted unit, conversion to the RFQ unit, unit price, tax %, lead days, not quoted), `subtotal`, `tax_total`, `freight_amount`, `landed_total` (also written to the old `quoted_price`), `payment_terms`, `valid_until`. A unit conversion comes from the quote line or the item's **UOMConversion** master. A newer quote from the same vendor marks the earlier one **Superseded**.
- **Award** runs under the RFQ's row lock: it creates a **Draft** PurchaseOrder (numbered from the PO series; `items` at the quote's price per RFQ unit, ex-GST; `freight_amount`, `payment_terms`, `quote_valid_until`, `source_rfq_id`, `source_quote_id`, `source_requisition_id`), marks the quote Selected with `po_id`, the other live quotes Rejected, and the RFQ Closed. A repeat of the same award returns the same PO; any other is refused (RFQ-0555). PO quantities must be whole units; an expired quote cannot be awarded (RFQ-0556). The PO's GST is computed from the item master as for any PO - the quoted tax % is for comparison.
- Generic edits cannot select a quote or change an awarded RFQ (RFQ-0555). Codes: RFQ-0551 (lines), RFQ-0552 (state), RFQ-0553 (vendor), RFQ-0554 (quote terms), RFQ-0555/0556 (award).

#### B.3.13 Supply proposals (Stage 73.2.18)

`SupplyProposal` (module Inventory) is written only by `engines/supply_proposals.go`: `POST /api/v1/planning/proposals/generate` (`location`, `source` reorder | mrp | backorder | rebalance, `lead_time_days`, `safety_stock`), `GET /api/v1/planning/proposals?location=&status=`, `POST .../approve` (`ids`, `action` Purchase | Transfer | Production, `vendor`, `from_location`, `quantities`, `note`) and `POST .../reject` (`ids`, `reason`). One open proposal per source, item and location (regenerating refreshes it). Approval locks the proposals, converts them in one transaction into Draft documents numbered from the PO / TO / PRO series that carry `source_proposal_ids`, and records `target_doctype` / `target_id`, quantity, decider and time on each proposal; a non-open proposal is refused (PLAN-0557). The release grants HR/Admin and Store Manager read/update on SupplyProposal; approving also needs create on the target doctype. The screen is a tab of Manufacturing, so a client without the Manufacturing module uses the API. A Purchase approval for a vendor with no state is refused (PURCHA-4961, Stage 49.5.6b).

**Rebalance source (item 273.2).** `source: "rebalance"` (screen: *Other stores' spare stock*) is `RebalanceSuggestions` in `engines/inventory_rebalance.go`. It takes the items the reorder calculation finds short at the location. For each, it reads the other locations' `inventory_availability` and proposes a Transfer (`source` Rebalance, `from_location`, `from_available`, `from_keeps`) from the location with the most to spare. A location's spare stock is `available − (2 × ⌈its 30-day sales velocity × lead time⌉ + safety stock) − what other targets' Rebalance proposals already take from it`. Those other proposals count while open, or converted with a Draft / Pending Approval / Approved transfer. The location's own Reorder Point Config gives the lead time and safety stock where set. A Location whose status is not Active is skipped. Approving a Transfer with an empty `from_location` takes each proposal's own `from_location` and makes one Draft transfer per source location (refused with PLAN-0557 when a proposal names none). A chosen `from_location` still applies to every ticked proposal. No new route or permission: generate and approve need the same SupplyProposal rights as before.

**Sales velocity (items 273.1, 273.5).** Reorder points, MRP, demand forecast, rebalancing, the ABC cycle-count ranking and velocity putaway rules all read one figure: `soldQtySQL` in `engines/optimization.go`, a location's units sold per day over the window (30 days for reorder). It adds paid and settled till carts (`POSCart`, at their `location`) and posted Sales Invoices (`Approved` or `Paid`, not deleted, at their `location`; lines stored as a list or a JSON string). It then takes off returns against those invoices: a `SalesReturn`, or a `ReturnRequest` that is not `Rejected`, whose `original_order_id` is the invoice or the Sales Order it billed (an RTO). A return comes off at the invoice's store, and no store's figure goes below zero. Returns of till bills are not taken off (owner's decision, ask 274). A client that bills only by Sales Invoice read zero velocity before 273.5. Nothing to set up.

**Accepting a BOM change on a production order (Stage 49.5.6c).** When an order's BOM changed after its material was issued, the completion that closes it is refused (MFG-0276) until someone accepts the change: `POST /api/v1/manufacturing/acknowledge-bom-variance` (`order_id`, `reason`), which the Complete / Report Partial buttons call after asking for the reason. It now needs **update** on Production Order (Store Manager and the full-access roles by default; before 49.5.6c any signed-in user of the Manufacturing module could do it) and a reason (MFG-4963), and only where the BOM really changed and the order is not Completed (MFG-4964). It stores `bom_variance_acknowledged` and `bom_variance_ack` (who, when, reason, each component's quantity per unit before and after) on the order and writes a `PRODUCTION_ORDER_BOM_VARIANCE_ACK` audit row. A record-form save, an API save or a CSV import that sets, changes or clears either key is refused (MFG-4962); an import that leaves them out keeps them.

**Who may post production (193).** Every production posting checks the role, not only that the client has Manufacturing: issuing material, reporting partial or full completion, scrap, rework, confirming an operation and recording the actual cost need **update** on Production Order; receiving job work back needs **update** on Subcontract Order. The MRP suggestions, the production schedule, the default-BOM lookup and the operation confirmations list need **read** on Production Order. A role without it gets *You do not have permission to update production orders* (403). Store Manager and the full-access roles have both by default; a Cashier has neither.

**Production costing settings (170.11, 170.13).** Under **Settings → Configuration → Manufacturing**, both default to off, and with both off production posts no ledger entries and scrap and rework only write the order's log.
- **Scrap and rework move stock and cost** (`manufacturing.scrap_rework_posting`): a scrap entry takes the stock out at cost and posts Dr 5360 Production Scrap Loss / Cr 1200 Inventory; sending to rework opens a linked Draft production order.
- **Work-in-progress accounting** (`manufacturing.wip_accounting`): material issue posts Dr 1250 Work in Progress / Cr 1200; each finished-goods receipt Dr 1200 / Cr 1250; closing the order moves any remainder to 5370 Production Variance. The choice is fixed per order when its material is issued, so switching the setting mid-order never leaves it half posted.
- **Other accounts:** a posting profile (Setup → Finance → Posting Profile) on event `production_scrap`, `production_wip_issue`, `production_wip_finish` or `production_variance` maps that posting to other accounts, optionally per legal entity. Map Work in Progress to the same account on all three WIP events, or WIP will not clear when the order closes.

#### B.3.13a-1 Purchase rate history and the vendor scorecard (Stages 148.12, 148.13)

- **The bill sets the purchase rate.** A **Matched** vendor bill sets each item's **Standard Cost (ex-GST)**, the purchase rate, to the rate on the bill (the bill's own lines when it has them, else the rate on the receipt, ex GST). The receipt's price is provisional until then. This is the one change an existing client sees on release day: the rate moves on every matched bill. A bill that is on hold sets nothing; releasing it (match again) does. A foreign-currency bill sets nothing. The same happens on all three paths: **Match** on a bill, the step-flow receipt's bill, and a bill made by **Upload from Excel**. **MRP never changes** by this.
- **History.** Each change is kept: who, when, old rate, new rate, the bill, the vendor and any reason. It shows on the item's edit form under **Purchase rate history** (loaded when opened). A bill matched again changes nothing and adds no row.
- **Last rate on the PO** (`procurement.last_rate_alert_pct`, %, default 5; 0 = never red; item 273.3). Each PO line shows the vendor's last issued rate for the item (Approved, Partially Received, Received or Closed POs of the last year, one unit after discounts, converted to the PO's GST mode at the line's GST rate) and a cheaper active vendor of the last 180 days. A typed rate above the last one by more than this percent shows red. It never blocks a save. Only the PO screen's preview works this out; nothing is stored, and print, costing and the API's saved PO are unchanged.
- **Rate jump check** (`procurement.price_jump_percent`, %, default 0 = never asks). Above it, a bill that moves an item's rate up or down by more than that percent is held with the message to enter a **Reason for the rate change** on the bill and match again; the reason is kept in the history.
- **Scorecard** (**Vendor** edit form under **Scorecard**, the RFQ comparison's **Track record** row, and the report **Vendor scorecard**, R9040). Nothing is stored; each number is worked out when asked, for the orders placed in the period (default last 12 months; the form offers 3, 6, 12 and 24). A measure with nothing to measure shows **No data**, never 0%.
  - **On time** = receipts on or before the order's expected delivery date, of the receipts whose order has a date.
  - **Fill rate** = quantity received (never more than ordered, per item) of quantity ordered, over orders that have a receipt or are past their expected date.
  - **QC reject** = (quantity received minus accepted) of quantity received.
  - **Price variance** = billed rate against the ordered rate, weighted by accepted quantity; plus means dearer than ordered. The billed rate is the bill's lines, else the receipt's invoice rate.
  - **Bill mismatches** = bills now on hold for a mismatch, and their share of the bills against those orders (a bill released after a fix no longer counts).

#### B.3.13a-2 Purchase to Store (474.8)

**Procurement → Purchase to Store** (User Guide §6.10a) turns a CSV or Excel file into one Draft purchase order, then shows the job's next steps. Nothing to set up; it follows the roles you already have:

- **Who sees it:** the Procurement module and **Read** on Purchase Order. **Check** and **Start** need **Create** on Purchase Order; **Make transfer** needs **Create** on Transfer Order (Settings → Roles).
- **The PO** is made by the same rules as one saved on the PO screen: numbering for the receiving location, vendor price agreements, place of supply and GST. It starts as a **Draft**, and your PO approval rules apply when the buyer submits it.
- **The transfers** are Drafts from the receiving location to the store, made like an allocation upload (User Guide §7.7). The first runs under the job's number, a later one under the number plus `/2`, `/3`... (481.1b). Each carries only units in stock that no live transfer carries yet, so goods received in parts go in parts, and a cancelled transfer's units go on the next one. Your transfer approval and dispatch rules apply.
- **Limits:** up to 1,000 rows and 8 MB a file. The same file with the same choices on the same day opens the first job.
- **Audit:** starting a job logs `PURCHASE_JOB_STARTED` and making its transfer logs `PURCHASE_JOB_TRANSFER` (Settings → Activity Log).
- A new client starts with no jobs; a test-data reset clears them with the documents.

#### B.3.13a-3 Like last time (496.9)

A new PO, a B2B invoice and a bill with no PO have a **Like last time** button. It needs no setting: it reads the party's latest issued document through the person's own read right on that kind of document, and only fills the form; nothing is saved until the person saves.

#### B.3.13a-4 Vendor GSTIN required (587.1)

**Settings › Configuration › Procurement › Vendor GSTIN required** (`procurement.vendor_gstin_required`, on by default). On, an India vendor is saved only with its GSTIN or **URP** (not registered for GST, 410.5). Off, the GSTIN is optional on the vendor form, quick create, the PO's *No GSTIN* ask, the vendor import and the bulk purchase upload; a GSTIN typed is still checked, and URP still marks the vendor unregistered. Vendors already saved keep what they hold.

#### B.3.13a-5 Re-order and POs by email (619.1, 619.2)

**Re-order** (Procurement, code `RO`) needs no setting: it reads the vendor's approved and received POs, the store's open supply proposals and its stock, through the person's own read rights, and **Make PO** opens an ordinary new PO (or a Company use PO for **Type** Company use).

**Settings › Configuration › Procurement › Email approved POs to the vendor** (`procurement.po_mail_on_approval`, off). On: the moment a purchase order is approved, the ERP emails it to the vendor's email (the vendor record's contact email) through the outbox, and marks it sent to the vendor (audit `PURCHASE_ORDER_SENT`). The mail is plain text, with no PDF: PO number and date, deliver to and by, each line with qty, unit and rate, the total and the terms. With **Vendor link** (`procurement.vendor_link`, in the finance and go-live guide) also on, it carries the vendor's confirm link; without it, it asks the vendor to reply. A vendor with no valid email is skipped and audited (`PURCHASE_ORDER_MAIL`, `SKIPPED`), not an error. It needs the server's mail account (`SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASSWORD`, `SMTP_FROM`); without one each mail is recorded as "Not sent". Vendors' replies go to `SMTP_FROM`, so use a mailbox the buyers read (such as purchase@ on the business's domain); the ERP does not read that mailbox.


#### B.3.13a-6 Departments, the department head and Company use numbers (646.1-646.3)

**Departments raise requisitions (646.1).** Under **Setup → Department**, give each department its **Head** (the user who leads it) and its **Cost centre**. A Purchase Requisition is raised for a department, and a new one starts with the requester's own. A role with no **Read** on Purchase Order (Roles screen) is department staff: its users see, and raise requests for, only their own department and a department they head (`PURCHA-6461` otherwise). A role that can read purchase orders (buying, accounts) and Admin see every department's. To let a team raise requests, give its role **Read** and **Create** on Purchase Requisition; the release grants nothing.

**The department head approves (646.2).** A **Company use** requisition goes to its department's head when the department has one; the PO made from it follows the PO rules, so the need and the spend are approved by different people. A department with no head follows **Settings → Approval Rules** as before. A rule there may also name **Department head** instead of a role, for any record that names a department (the setup workbook's Approval Rules sheet takes it too); when that department has no head, Admin decides.

**Company use numbers (646.3).** Beside `CPO` (618.1), the rest of a company purchase has its own series, seeded in the shape of its trading twin: a Company use requisition draws `CPR` (from `PR`), its goods receipt `CGRN` (from `GRN`) and its purchase return `CPRT` (from `PRT`). Change them in **Settings → Prefix Configs**. A receipt, return or vendor bill takes its PO's type when it is saved, read from the PO each time, so it cannot be typed wrong.

**Cost goes to the department (646.4).** A Company use PO carries a **Department**, and so do its receipt, return, bill and assets. Their postings, and the assets' depreciation, use that department's **Cost centre**, or the store's when the department has none. Goods purchases, sales and stock keep the store's cost centre. Set **Cost centre** on every department that buys before you rely on the department reports.

**Department budgets (646.6, 646.8).** A department's budget is an **Approved Budget** on its cost centre, one per account, with no item category (one with a category is an open-to-buy budget). Departments that share a cost centre share its budget. Two settings under **Settings → Configuration → Procurement**:
- **Over a department's budget** (`procurement.department_budget_check`): *Not checked*, *Warn and send to the approver below* (the default) or *Refuse* (`PURCHA-6181`). Checked when a Company use requisition or PO is sent for approval.
- **Approver over a department's budget** (`procurement.over_budget_approver`): a role. Blank means Admin.

**Trading and company figures stay apart (646.5).** Purchase reports have a **Type** filter that starts on trading purchases. Receipts, returns and bills made before 646.3 carry no type, so run the **Company use receipts and bills** heal once (**Settings → Data Healer**). The **Company buying** pages can be ticked one by one for a role under **Settings → Roles**.

#### B.3.13a-7 Assets: tags, counts, GST and the income-tax book (646.10-646.17)

- **Series.** Asset tags use the `FA` series and asset counts the `ACT` series (**Settings → Prefix Configs**).
- **Stock put to own use (646.11).** A Material Issue with **Use as** *Fixed asset* moves the cost from `1200` Inventory to `1450` Capital Work in Progress; **Capitalise** moves it on to `1400`. Set an approval rule on *MaterialIssue* so nobody approves their own request.
- **Counts (646.13).** A Store Manager can count but does not see what is expected. With `hr.exit_clearance_required` on, a leaver's final payslip is also held while they still hold assets (`HR-1721`).
- **GST (646.15).** Eligible GST goes to `1500`. On a sale the output GST goes to `2200`/`2201` or `2202`, as the higher of the tax on the price and the credit taken less 5% for each quarter or part of one. An asset scrapped or written off for nothing may need its credit reversed under section 17(5)(h): ask your accountant.
- **Income-tax book (646.17).** **Settings → Assets → Income-tax rates** maps each asset category to a rate, for example `Computers=40, Chairs=10 Furniture, Tables=10 Furniture`; categories with the same class and rate are one block. **Income-tax opening values** takes each block's value on a 1 April, for example `2026-04-01, Furniture 10=250000`. Both are used only by the **Income-tax depreciation** report.
