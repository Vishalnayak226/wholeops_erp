# Backlog Journey Map

<!-- GENERATED FILE - DO NOT EDIT BY HAND.
     Source: `docs/micro_checklist.md` open items, `docs/product/erp-build-checklist.md` JRN table
     Regenerate: `pwsh docs/update-docs.ps1 -Group Content` -->

> **Generated 2026-09-10.** This page is produced from `docs/micro_checklist.md` open items, `docs/product/erp-build-checklist.md` JRN table, for this source revision.
> It is not release or tenant assurance. Hand edits are lost on the next run - change the source instead.

BLD-002: the 191 open checklist items reconciled into the business journeys they serve. Acceptance environment for every journey: Chromium at three viewports, en-IN, tenant tiers Small / Mid / Large (BLD-002 §9). Reference configurations: REF-RETAIL-IN (PIM, OMS, CRM) and REF-WAREHOUSE-IN (WMS, procurement, OMS); a journey in neither is deferred until a customer needs it, which is its exclusion rationale. Item IDs are kept as they are in the checklist.

| Journey | Reference configuration | Owner | Open | Needs decision | Blocked |
|---|---|---|---:|---:|---:|
| JRN-01 POS/store | REF-RETAIL-IN | Store/finance; 47.2–47.4/47.6, Stage 31 | 5 | 1 | 4 |
| JRN-02 OMS/order-to-cash | REF-RETAIL-IN, REF-WAREHOUSE-IN | OMS/operations; Stage 35 | 1 | 0 | 1 |
| JRN-03 returns/refunds | REF-RETAIL-IN | Finance/store; 47.3/49.5 | 0 | 0 | 0 |
| JRN-04 inventory | REF-RETAIL-IN, REF-WAREHOUSE-IN | Inventory controller; Stage 36/47.5 | 10 | 0 | 9 |
| JRN-05 WMS | REF-WAREHOUSE-IN | Warehouse owner; Stage 36/47.6 | 0 | 0 | 0 |
| JRN-06 warehouse billing/3PL | REF-WAREHOUSE-IN | Warehouse/finance; 47.5; mixed owner excluded | 0 | 0 | 0 |
| JRN-07 source-to-pay | REF-WAREHOUSE-IN | Buyer/AP; Stage 37/procurement | 1 | 0 | 1 |
| JRN-08 PIM/catalog/DAM | REF-RETAIL-IN | Product data steward; 26.4/47.13 | 0 | 0 | 0 |
| JRN-09 record-to-report | REF-RETAIL-IN, REF-WAREHOUSE-IN | Qualified accountant; 26.6/Stage 37 | 0 | 0 | 0 |
| JRN-10 FX/intercompany/consolidation | deferred - outside both | Finance policy owner; Stage 37; depth decision DEC-01 | 0 | 0 | 0 |
| JRN-11 revenue schedules | deferred - outside both | Accountant; existing contract engine; separate from SaaS billing | 0 | 0 | 0 |
| JRN-12 India tax | REF-RETAIL-IN, REF-WAREHOUSE-IN | Tax/legal owner; 26.2/26.6/47.16 | 1 | 0 | 1 |
| JRN-13 manufacturing | deferred - outside both | Factory/cost owner; 26.9/Stage 37 | 0 | 0 | 0 |
| JRN-14 quality/maintenance | deferred - outside both | Quality/maintenance owner; chosen industry scope | 0 | 0 | 0 |
| JRN-15 CRM/loyalty | REF-RETAIL-IN | Marketing/privacy/store; 26.7 | 1 | 0 | 1 |
| JRN-16 HR/payroll | deferred - outside both | Qualified HR/payroll owner; 26.8 | 0 | 0 | 0 |
| JRN-17 assets | deferred - outside both | Fixed-asset accountant; Stage 37 | 0 | 0 | 0 |
| JRN-18 expenses | deferred - outside both | Finance/employee owner; existing expenses scope | 0 | 0 | 0 |
| JRN-19 projects/service | deferred - outside both | Service/project owner; Experimental scope preserved | 0 | 0 | 0 |
| JRN-20 reports/analysis | REF-RETAIL-IN, REF-WAREHOUSE-IN | Data/finance/QA; 26.10/47.10 | 0 | 0 | 0 |
| JRN-21 platform/integrations | REF-RETAIL-IN, REF-WAREHOUSE-IN | Integrator/security; Stage 38/49.8 | 0 | 0 | 0 |
| JRN-22 identity/approval/audit | REF-RETAIL-IN, REF-WAREHOUSE-IN | Tenant admin/security; 47.1/47.7/Stage 49 | 37 | 2 | 34 |
| JRN-23 knowledge/implementation | REF-RETAIL-IN, REF-WAREHOUSE-IN | Documentation/implementation; Stage 39/47.15/48.7 | 5 | 0 | 5 |
| Cross-journey acceptance and audits | - | - | 30 | 1 | 25 |
| Engineering housekeeping | - | - | 1 | 0 | 1 |
| Unmapped - place these stages | - | - | 99 | 20 | 31 |

**Unmapped:** Stage 143 (2), Stage 146 (2), Stage 154 (1), Stage 176 (1), Stage 184 (1), Stage 185 (1), Stage 194 (1), Stage 203 (2), Stage 213 (2), Stage 214 (1), Stage 251 (1), Stage 254 (1), Stage 258 (1), Stage 267 (4), Stage 269 (1), Stage 275 (2), Stage 286 (1), Stage 289 (1), Stage 290 (1), Stage 310 (1), Stage 313 (1), Stage 320 (1), Stage 323 (1), Stage 328 (1), Stage 332 (1), Stage 340 (1), Stage 348 (1), Stage 352 (1), Stage 370 (2), Stage 384 (1), Stage 390 (1), Stage 398 (1), Stage 402 (2), Stage 405 (1), Stage 409 (2), Stage 412 (1), Stage 415 (1), Stage 441 (2), Stage 442 (2), Stage 450 (1), Stage 453 (1), Stage 484 (1), Stage 489 (1), Stage 505 (1), Stage 509 (3), Stage 530 (1), Stage 537 (1), Stage 556 (1), Stage 573 (1), Stage 575 (1), Stage 586 (1), Stage 588 (1), Stage 615 (2), Stage 619 (1), Stage 620 (1), Stage 621 (1), Stage 623 (1), Stage 638 (1), Stage 640 (1), Stage 646 (17), Stage 647 (6), Stage 657 (1) - add each to `stageJourney` in `cmd/gendocs/journeys.go`.

## JRN-01 POS/store

- **47.6** Real mobile/RF WMS/POS shell and physical reference journey *(blocked)*
- **102.1.2** Camera scanning *(blocked)*
- **102.1.3** Push alerts *(blocked)*
- **102.5.2** Real phones *(blocked)*
- **31.1.9** Replace QZ Tray with our own lightweight agent (PrintBridge) — Windows deployable; ma... *(decision)*

## JRN-02 OMS/order-to-cash

- **99.8.1** End to end on a real Shopify development store *(blocked)*

## JRN-04 inventory

- **121.1** "GRN 7" not in Print stickers' Document list *(blocked)*
- **106.2** Square and Ring label designs from the client's old PRN files *(blocked)*
- **113.3** A ready design for the Seznik 100 × 14.3 tag *(blocked)*
- **119.1** Four Seznik built-ins: horizontal × 1, horizontal × 3, vertical × 1, vertical × 3 *(blocked)*
- **119.4** A clean browser print *(blocked)*
- **137.3** Alignment set once per printer
- **137.4** One PrintBridge installer from the ERP *(blocked)*
- **137.5** PrintBridge wakes with the ERP (after installation) *(blocked)*
- **137.6** Quit from the tray comes back after a restart *(blocked)*
- **106.3** POS bill print format from the client's video *(blocked)*

## JRN-07 source-to-pay

- **98.5.2** Walk-through *(blocked)*

## JRN-12 India tax

- **47.16** India-first data lifecycle and compliance-control implementation *(blocked)*

## JRN-15 CRM/loyalty

- **101.3.1** Senders *(blocked)*

## JRN-22 identity/approval/audit

- **49.2** Identity, authentication, recovery and machine identity *(blocked)*
- **49.2.3** MFA assurance tiers *(blocked)*
- **47.1** Deny-by-default authorization, privacy and segregation of duties *(blocked)*
- **49.3** Deny-by-default authorization, tenant isolation and segregation of duties *(blocked)*
- **49.3.3** Database isolation defense *(blocked)*
- **47.8** Session containment and XSS-resistant browser boundary *(blocked)*
- **49.4** Browser, session, API and request-boundary hardening *(blocked)*
- **49.4.6** Canonical input validation *(blocked)*
- **49.4.8** Browser/API security regression suite *(blocked)*
- **49.7** Database, host, network and deployment hardening *(blocked)*
- **49.7.8** Hardened-deployment test *(blocked)*
- **49.10** Layered security verification and break-the-ERP program *(blocked)*
- **49.10.4** Authenticated application/API DAST *(blocked)*
- **49.10.7** Independent penetration test and retest *(blocked)*
- **49.13** Availability, abuse resistance, backup integrity and ransomware resilience *(blocked)*
- **49.13.4** Backup threat model *(blocked)*
- **49.13.5** Restore is a security control
- **49.13.6** Ransomware/destructive-admin drill *(blocked)*
- **49.12** Incident response, forensic readiness, breach workflow and safe recovery *(blocked)*
- **49.12.5** Notification decision workflow *(blocked)*
- **49.12.8** Tabletop and live drills *(blocked)*
- **49.14** Secure human operations, support, devices and anti-social-engineering controls *(blocked)*
- **49.14.5** Governed break-glass *(decision)*
- **49.14.6** Secure device/browser baseline *(decision)*
- **49.15** Vulnerability disclosure, triage, remediation and security-update lifecycle *(blocked)*
- **49.15.6** Emergency update drill *(blocked)*
- **49.16** Privacy, legal, regulatory and customer security assurance *(blocked)*
- **49.16.1** Applicability register *(blocked)*
- **49.16.4** Contract truth gate *(blocked)*
- **49.17** Security release gate, scorecard and continuous improvement loop *(blocked)*
- **49.17.3** Configuration go-live gate *(blocked)*
- **49.17.5** Fixed operating cadence *(blocked)*
- **49.17.6** Canary and rollback *(blocked)*
- **49.17.7** Independent challenge *(blocked)*
- **49.18** Security weight, performance and storage budget ledger *(blocked)*
- **49.18.1** Per-control before/after measurement: *(blocked)*
- **49.18.7** Multi-year forecast and cleanup drill *(blocked)*

## JRN-23 knowledge/implementation

- **91.4** Run it on app.wholeops.in and minn.wholeops.in *(blocked)*
- **48.6** Security, privacy, compliance and legal document set *(blocked)*
- **48.6.6** Legal document register *(blocked)*
- **48.11** Documentation CI, health reporting and completion gate *(blocked)*
- **48.11.4** Quarterly sampled walkthroughs *(blocked)*

## Cross-journey acceptance and audits

- **55.11** PIM/catalog *(blocked)*
- **73.B.11** Physical RF acceptance *(blocked)*
- **55.9** OMS/marketplace/delivery *(blocked)*
- **55.10** Finance/close *(blocked)*
- **73.4.3** Finance: *(blocked)*
- **74.4.1** Eligibility engine *(blocked)*
- **74.4.2** Pre-submission validation *(blocked)*
- **74.4.3** Provider adapter on the existing pattern *(blocked)*
- **74.4.4** Status models kept apart from the document's own status *(blocked)*
- **74.4.5** Locks and corrections *(blocked)*
- **74.4.7** GST Compliance workbench and reconciliation *(blocked)*
- **73.4.5** Manufacturing / quality: *(blocked)*
- **55.18** Service/projects *(blocked)*
- **73.C.5** Remove the throwaway client `batchc55f` *(blocked)*
- **50.12** SaaS and separately sellable modules *(decision)*
- **47.9** Representative-volume performance laboratory and enforced budgets *(blocked)*
- **50.14** Lightweight server and frontend proof
- **47.14** Human-language, state clarity and action-oriented product shell *(blocked)*
- **50.13** UI and accessibility acceptance *(blocked)*
- **50.19** Scoped release and customer handoff *(blocked)*
- **74.U.1** Carry the BRD's §10 cases into the UAT run sheet as each module ships: *(blocked)*
- **74.U.2** Add E2E-01..16 to 47.17.1's reference journeys and `docs/operations/uat-run-sheet.md`:
- **47.17** Reference-journey assurance and release evidence pack *(blocked)*
- **50.17** Validate implemented ERP breadth end to end *(blocked)*
- **55.22** Cross-module acceptance
- **74.5.7** Pilot gates *(blocked)*
- **57.12a** SOP videos to the client - kept open for the end (user, 2026-10-17)
- **50.16** Finish existing Stage 48 *(blocked)*
- **74.0.1** Decisions DEC-01-DEC-22 *(blocked)*
- **135.9** Phases P02-P12 stay with their owners *(blocked)*

## Engineering housekeeping

- **132.4** Whole ERP, every screen and form, each role; production read-only pass when the user says *(blocked)*

## Unmapped

- **409.3** minn's items carry no colour, polish, size or weight, so the tag prints none *(blocked)*
- **415.2** Set up on app, test, then disassociate
- **638.2** Heal: MRP changes applied before the fix reach their stock's batches
- **647.2** Did the goods sell before the bill fell due? *(decision)*
- **646.1** Departments raise company requisitions *(decision)*
- **320.2** After the upload, "Print stickers?" prints every received bill's stickers at once
- **646.9** A Company buying section in the sidebar *(decision)*
- **573.9** Post all for an item bought for the first time *(decision)*
- **646.3** Own number series for every Company use document *(decision)*
- **646.10** One vendor bill covers several POs and receipts
- **646.11** Change of use: a stock unit moves to store use or Fixed Assets
- **323.30** Optimal allocator, only if measured *(blocked)*
- **647.6** Advice that is scored *(decision)*
- **146.3.9** Weighing scale at pack *(blocked)*
- **647.4** Till patterns against the same store's other cashiers *(decision)*
- **398.2** Owner: webhook in Razorpay, then one test payment *(blocked)*
- **646.4** Company use postings carry the department's cost centre
- **646.8** Department budget check *(decision)*
- **646.15** GST on assets
- **556.15** Past GSTR-1 files are compared with the corrected one *(blocked)*
- **340.9** File GSTR-1 and GSTR-3B through a GSP, and fetch GSTR-2B *(blocked)*
- **176.7** Finite capacity scheduling *(blocked)*
- **646.12** Asset tags and the till
- **646.13** Asset count and employee exit
- **646.16** Mixed POs: a use on each line *(decision)*
- **646.17** Income-tax depreciation book *(decision)*
- **646.5** Trading reports and dashboards leave Company use out
- **646.6** Company purchases reports
- **646.14** Asset control reports
- **348.3** Optional open-source AI brain *(blocked)*
- **647.1** Why sales changed *(decision)*
- **646.7** Company purchases dashboard
- **143.6** Barcode print sorted: select the GRN and print *(blocked)*
- **286.1** Premium print on the LD0801: darker, crisper strokes *(blocked)*
- **441.1** A sticker print never needs a second read of its template
- **484.1** minn: stickers fail with "StretchDIBits failed: The segment is already unlocked" *(decision)*
- **640.1** Stickers print the changed MRP after an MRP change
- **328.1** minn's jewellery tag: barcode must end before the fold line
- **409.2** minn's tag: standard upright text, D: and C: labels
- **588.1** minn: tags print twice and off their die-cut after the DP27 refuses a page
- **505.2** minn: the till bill prints cut on the left on the Y468BT
- **509.1** A 4x6 label paper for the till bill
- **509.2** A bill on a TSPL label printer prints as whole labels
- **509.3** minn: the HSR bill on 4x6 labels on the Y468BT
- **267.5** Device and provider acceptance round *(blocked)*
- **154.2** Fix: roll held straight, then Printer preset on Jewellery *(blocked)*
- **184.1** A new sticker printer works without knowing its language *(blocked)*
- **194.1** Line up a sticker printer in 3 taps, by the user alone
- **203.1** Print asks once to install PrintBridge
- **203.6** Code-signing certificate, so Windows does not warn at the first download
- **251.2** The first print on a printer asks how it came out
- **269.1** LD0801: a blank line across the print *(blocked)*
- **275.2** Fix from photo: a greyed-out button says why
- **275.3** 😀 says where it kept the answer
- **258.5** PrintBridge and QZ Tray on one computer *(blocked)*
- **289.3** Release, then close the LD0801 round *(blocked)*
- **310.1** minn: stickers print on the store PC's DP27
- **441.2** PrintBridge is ready before the first sticker Print
- **623.1** minn's DP27 prints a run its driver refuses, without Retry
- **213.1** Change the print for this one document before it prints
- **213.5** One switch maps the rest *(decision)*
- **586.1** The till bill fits its paper: no second label, no empty gaps
- **620.4** minn's own bill settings *(decision)*
- **619.3** The server's mail account, so POs really go out *(blocked)*
- **405.3** A big price change reaches Shopify in one job *(decision)*
- **412.2** SHOPIFY-TEST is removed when testing ends *(blocked)*
- **537.1** Shopify orders need the app's protected customer data access *(blocked)*
- **146.5.2** Marketplace templates from their own file, per category, with validation *(blocked)*
- **402.7** Live test on the owner's Amazon seller account *(blocked)*
- **402.15** Settlements read from the marketplace *(blocked)*
- **185.3** Razorpay payment links *(blocked)*
- **384.2** BharatPe live API (BharatPeX) *(blocked)*
- **332.18** Hops reach the channel
- **647.5** The ERP notices a repeated correction and offers the fix once *(decision)*
- **647.3** What this approval does, shown before Approve *(decision)*
- **646.2** Department head as an approver *(decision)*
- **267.7** Keep speed while the 267 items land
- **313.4** Grow the server only where the load test points *(blocked)*
- **621.4** minn's traffic takes the short road to Bangalore *(decision)*
- **370.6** Role Home lists assigned actions; Back restores where you were *(blocked)*
- **450.3** The release commit names a held ask as held
- **489.7** After the deploy, minn works
- **657.1** Everything built since 0.63.0 live on app and minn
- **267.6** One evidence pack for what runs where *(blocked)*
- **290.2** Point-in-time recovery: archive the write-ahead log *(blocked)*
- **370.15** System health page an admin can act on
- **530.1** Make the GitHub repository private once development is done *(blocked)*
- **352.4** One instruction resumes every session after the usage limit
- **442.1** Text the Telegram bot; a Claude session works on it and answers there
- **442.3** Board commands from Telegram
- **453.4** Read production logs and tables without a permission stop
- **615.4** No hand-written file too big to open
- **615.5** Maintenance mode at development end
- **254.1** Guide presses Sign In itself when Edge filled the saved login
- **214.1** Guide `journey`: the whole store journey, watched and recorded at human speed
- **143.3** The same file on minn *(decision)*
- **575.9** For the owner: what would prove the rest *(blocked)*
- **267.4** One organisation cycle through the screens, by real roles *(blocked)*
- **390.1** ERP training for the owner, live in chat
