---
title: Finding your way around
section: Getting Started
order: 3
summary: The sidebar's sixteen entries, the two search boxes that do different things, and the shape every list screen shares.
audience: everyone
last_verified: 2026-12-16
screens: [home, reports, inventory]
doc_id: DOC-D4BCCBCC10
type: procedure
status: draft
owner: documentation-maintainer
approvers: [documentation-maintainer, documentation-maintainer]
applies_to: source documentation; scoped release acceptance required
authority: canonical
confidentiality: internal
review_by: 2027-03-16
supersedes: none
superseded_by: none
verification_scope: metadata and lifecycle classification; domain acceptance pending
topic_type: tutorial
module: platform
task: Finding your way around
prerequisites: Signed-in account with permission for the described task; observe the article prerequisites
---

# Finding your way around

Three things account for most of the navigation in this application: the
sidebar, two search boxes, and one list-screen layout that repeats everywhere.

For task instructions and error recovery, see [Find help for your task](using-task-help.md).

## The sidebar

Sixteen top-level entries. Most are module groups - hover one and its screens
slide out to the right, or click it if you are on a touchscreen or using the
keyboard. Some groups inside a module (WMS's **Inbound**, each **Setup** module,
each **Reports** area, each **Settings** group) open a second menu beside them
the same way; on a phone it opens under its row. **Home** and **Knowledge Center**
have no flyout and open straight away. **Guide** is not in the sidebar: it is a
button in the top bar, so it is in reach on every screen. Type a job and the ERP
does it - see [Guide: type the job](guide.md).

| Entry | What is inside |
|---|---|
| **Home** | Opens directly. Where you land when you first sign in: your own quick actions (only the day-to-day screens your role can actually use), anything waiting on you, what you last touched, and - on a tenant that is still mostly empty - a "Get started" nudge toward the first master record to set up. |
| **POS** | POS / Billing · Day End · Sales History · POS Profiles · Offline Sync Review · Offline Queue Gaps · Offline Sales |
| **Financial Accounting** | Home · Approvals, **General ledger** (Trial Balance · Chart of Accounts · Accounting Periods · Close Tasks · Exceptions · Journal Vouchers · Tally Opening), **Payables** (Vendor Invoice · Payment Proposals · TDS · TDS Certificates · Debit Notes · Vendor Credit Notes), **Receivables** (Sales Invoice · Customer Credit Notes · E-Invoice (IRN) · E-Invoice Settings), **Bank** (Bank Reconciliation) |
| **OMS** | Home · Orders · Pending Orders · On hold · Unsent answers · Channels · Online selling, **Fulfilment** (Pick · Pack · Ship · Make manifest · Manifests · On the way · Store pickup · Returns), **Settlements & freight** (Settlements · Settlement reconciliation · Carrier claims · Freight invoices) |
| **CRM** | Home · Customers · Worklist · Pipeline · Inbox, **Marketing** (Segments · Templates · Campaigns · Journeys · Messages · Ready to send · Meta Ads), **Service** (Tickets · Feedback · Service desk · Service Tickets), **Loyalty** (Customer Points · Tiers · Points Movement · Coupon use · Campaign results · Generate coupons · Coupons · Coupon on purchase · Referrals · Settings) |
| **Reports** | Home (live figures), then one entry per area (Sales, Procurement, Inventory, WMS, OMS, CRM, Finance and the rest) whose reports open beside it, then Schedules. |
| **Procurement** | Purchase Requisitions · Purchase Order · Contracts · Purchase to Store · Service Entry · Product Photos · ASN (Advance Shipment) · Goods Receipt · Gate Entry · Purchase Return · Vendors · RFQ / Quotes |
| **Inventory** | Home · Stock on Hand · Inventory Ledger · Stock Movement · Allocation · Stock Requests · Requests to Fulfil, **Planning** (Planning · Planning Proposals · Planning Runs · Planning Readiness · Planning Policies · Planning Events · Forecast Overrides), **Adjust & issue** (Stock Adjustment · MRP Change · Material Issue · Delivery Challans), **Locations** (Move Stock · Stock Locations · Locations by Store · Locations by Transaction · Sticker Printing) |
| **WMS** | Home · Labour plan · Labour standards · Warehouse Billing, **Inbound** (Appointment Calendar · Dock Doors · Yard Board · Trailers · RF Receiving · Putaway · Cross-Dock Plans), **Storage & Control** (Bin · Bin Conditions · Bin Generator · LPN / Cartons / Pallets · Look up an LPN · Bin Replenishment · Location Movement · Cycle Count · ABC count plan · Count lines · RF Lot & Serial · Holds · Place Hold · Hold Release Requests), **Outbound** (Waves · Wave / Batch Picking · Mobile Picking · Sortation / Put-Wall · Loading) |
| **HRM** | Home, **My work** (My Requests), **Team** (Attendance · Leave · Shift Roster), **Payroll** (Payroll · Payroll Export · Tax & Benefits · PF ECR · Form 24Q · Salary arrears · Loans/Advances), **Onboarding** (New joiner · Onboarding/Offboarding · Accept offer · Login from onboarding), **Performance** (Appraisals · Calibration · Rating spread · Training · Grievances · People analytics · Certificates expiring), **Assets & expenses** (Fixed Assets · Leases · Expenses) |
| **Manufacturing** | **Production** (Production Orders · Production Schedule · Job Work), **Planning** (MRP Suggestions · Supply Proposals), **Quality** (Quality Inspections · Certificates · Non-conformance · Supplier Actions), **Maintenance** (Maintenance Orders) |
| **PIM** | Home · Products · AI Photos · PIM Reports, **Setup** (Workbench · My Work · Workflow runs · Media Library · AI Drafts · Supplier Submissions · Design Values · Value Rules · Range · Markdowns), **Channels** (Catalogs · Templates · Feeds · Listing Drift), **Import and export** (Export Templates · Import Templates · Property Map), **Data quality** (Stewardship · Category Rules · Checklists) |
| **Setup** | The module names; point at one and its reference lists (Items, Locations, Bins, Brands, Currencies and the rest) open beside it. |
| **Settings** | Administrator screens: Configuration · Stores · Credentials · Data governance · Data quality · Data Healer · Workflows · Migration · Migration history, then **Users & Access** (Users · Roles · Approval Rules), **Customize** (Prefix Configs · Dynamic Labels · Database Schema Design · Extension Hooks · Extension tokens · API access · Add-ons · Subscription), **Monitoring** (Activity Log · System Errors · Integration Payloads · Async Jobs · Workflow Log · Security Events · Access Review · Trace & Evidence · Breach Notifications · Emergency Controls · Privacy approvals · System Status · Deployment history · Backup history) and **Platform** (the operator's own screens) |

**You see only what your role can use.** A module missing from your menu is a
permission, not a fault. A whole group disappears when you have access to
nothing inside it, and your business only sees the modules it has licensed.

> [!NOTE]
> A supplier account is deliberately narrow. It signs in to the same
> application as everyone else but can reach only **Supplier Submissions**, and
> within it only the submissions filed under its own company.

## Two search boxes, doing different things

This trips people up more than anything else in the interface.

**The box at the very top of the window (Ctrl+K) opens things.** Type "purch"
and it offers Purchase Order, Purchase Requisitions and the purchase reports.
Pick one and it takes you there. It also takes a short code (`PO`), a report
number (`R1001`) or a full document number - see
[Keyboard shortcuts and quick codes](keyboard-shortcuts.md). It does not filter
the list you are on.

**The box just above a table filters that table's records.** This is how you
find a particular vendor, item or invoice.

If a search "isn't finding" something, check which box you are typing into.

## The shape of a list screen

Nearly every screen is the same three parts:

1. A **title and action buttons** at the top right - typically **New** and
   **Bulk Import**. Any button your role cannot use is not rendered at all, so
   the screen is honest about what you can do rather than refusing you after
   you click. Where you can read a list but not add to it, a small
   **Read-only for your role** label appears where **New** would be.
2. A **filter box** and the table itself. Column headers stay frozen at the top
   while you scroll.
3. **Edit** and **Delete** icons per row, again only where your role has that
   permission.

Open a record and you get its fields, plus - on transaction records - the
related documents: lines, reservations, tasks, shipments, invoices, returns and
the audit trail on one screen. Start there before hunting through modules.

## Help, from wherever you are

- The **?** button in the header opens help for the screen you are on.
- The full Knowledge Center is at **/help**, with search over every article.
- Every error dialog carries a code such as `GLOBAL-0001`. It is the fastest
  route to an answer - see [Reading an error code](error-codes.md).

## When a screen tells you something is not set up

Screens that need master data check for it and say so:

- A **banner** at the top of a screen names what is missing and links to the
  screen that creates it. Dismissing it lasts for this browser session only, on
  purpose - a permanent dismissal is how a half-configured system stays that
  way.
- A **hint under a picker** whose list is empty tells you the same thing for
  that one field, and stays visible until it is fixed. A picker that does have
  options shows its "can't find what you need?" hint only while focused, so a
  form with eight pickers is not eight permanent lines of advice.

Both are permission-aware. If you are not allowed to create the missing record,
you are told to ask an administrator rather than shown a link that would refuse
you.

## Deep links

The address bar always describes where you are, and those addresses work when
opened in a new tab or shared with a colleague:

- `#/view/inventory` - a screen.
- `#/setup/Vendor` - a master list.
- `/help/first-order` - a Knowledge Center article.
