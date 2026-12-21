---
title: Release notes
section: Reference
order: 25
summary: What shipped and when, generated from the build ledger so this page can't say something the ledger doesn't.
audience: everyone
last_verified: 2026-09-10
owner: documentation-maintainer
status: active
topic_type: reference
module: platform
task: Release notes
prerequisites: Authorized access to the relevant ERP task
applies_to: source registries; not release acceptance
---

<!-- GENERATED ARTICLE - DO NOT EDIT BY HAND.
     Regenerate: pwsh docs/update-docs.ps1 -Group Content -->

# Release notes

Generated from `docs/project_ledger.md`'s own Stage sections - the newest **220** of **569** entries as of this build. Each excerpt is that section's own opening paragraph, not a rewritten summary, so it reads like an engineering build log because that is what it is. Older entries, and the full detail behind any entry, including what was verified and how, are in the ledger itself.

## 2026-12-21

**"Fix all", "sticker print" - Stickers print without Retry** *(ask 623; ../PrintBridge agent 0.3.6)*

**"once all done, push and release" / "before release check all the work than release. It should be 0 athan it should release and publish" / "once all done push & release" - 0.54.0 live on app and minn** *(ask 611, Bulk push and release; engines/procurement_company_use_test.go)*

## 2026-12-20

**Re-order and POs by email: "Need a mechanism of re-order. Easy way"** *(ask 619; items 619.1, 619.2)*

**Company use POs and WDV: "two PO ... one for asset/non asset like laptop table"** *(ask 618; items 618.1-618.4)*

## 2026-12-21

**Reports and help follow the role: "Everything is linked with acccess"** *(ask 617; items 617.1, 617.2)*

## 2026-12-20

**"I am liking dark theme. make it better" / "UI should be better, Color contrast should be better." / "no darker is better" - Darker dark theme; brighter text, rows lift under the pointer, menus float** *(ask 616; public/styles.css, shell-steady.css, inventory.css, kb.css)*

**"I want once all developement that easy it can happend in less token" / "if i use gpt and antigravity also they can fix easiliy" - easier fixes for any AI tool; nothing clients see changed** *(ask 615, Token usage reduction for Pro; AGENTS.md, docs/record-ask.ps1, CONTRIBUTING.md, internal/repolayout/layout_test.go)*

**"trim the server binary budget too" - Server size limit now 64 MiB** *(ask 613, Wait, push, and release; cmd/releasebudget/main.go, cmd/releasebudget/main_test.go, docs/requirements/nonfunctional-requirements.md, release/README.md)*

**"trim the search index budget too" - Help search index back to 89%; same results** *(ask 605, Wait, push, and release; internal/kb/build.go, internal/kb/build_test.go, internal/kb/content/search.json)*

**"Read the minns log and see where issue faced and guides issue/ask how to improvise." - Pickers flag unknown names; till store for any role; URP in the GSTIN refusal** *(ask 610, Minns log issues; public/view-pickers.js, public/app.js, public/view-pos.js, engines/location_masters.go, engines/supply_state.go)*

**"Channel has not any relevant thing. CHannel means shopify, amazon and etc setup" / "Where is manualy entry field. Ex- One category has 3 manual enty where it is and ampping" - PIM Channels sets up each shop; the product page shows every field** *(ask 612, Shopify and Amazon channel setup; public/view-pim-channels.js, public/view-pim.js, public/index.html, engines/pim_products.go, public/view-pim-products.js, public/view-pim-category-rules.js)*

**"I vlookup the R3003 from minn and barcode of minn and the file are not matching why. grt the RC and fix" / "ANy fix, It should fix everywhere." - Reports show today's barcode; any fix fixes everywhere** *(ask 614, erp-82; engines/report_barcode_current.go, engines/report_catalog_inventory.go, CONTRIBUTING.md, release/scripts/Invoke-ReadyCheck.ps1)*

**"If I save the role by removing the access it is not removong" / "User screen will refresh like paper" - Role changes reach open screens** *(ask 609, Store Keeper role access removal; engines/role_grant_change.go, internal/server/middleware.go, public/app.js, public/index.html)*

**"WHy it is showing wrong barcode and make it easy for vlook up." - Barcode report opens on Barcode, Excel download first** *(ask 608, erp-82; docs/specs/reports/catalog_columns.tsv, public/view-reports.js)*

**"Change password limit as anything" / "For user MFA I can disable or user can disable by them self" - Any password and 2FA turn-off** *(ask 606, Password limit; engines/password_policy.go, internal/server/handlers_mfa_recovery.go)*

**"once all work done, Commit and push and release" - 0.53.0 live on app and minn** *(ask 601, Wait, push, and release)*

**"change ui. plan & tell me. bill levl wil come up & walin & edit will be icon next to customer edit required if did mistake. role wise both sale & return. wrong % or tender etc. remarks" - one-row till and Edit bill** *(ask 595, Cash tender vs cash received difference; public/view-pos.js, public/view-pos-extras.js, public/view-sales-history.js, public/txn-screen.css, engines/pos_bill_correct.go, engines/pos_bill_replace.go, engines/pos_return_correct.go)*

**"How to hanle this" / "After this what?" - no half-done hand over; a clear hint** *(ask 599, Percentage discount on bill; engines/marketplace.go, internal/server/refusal_hint.go)*

**"I need manual aws generation for test" - type the courier's AWB on Ship** *(ask 598, Percentage discount on bill; engines/marketplace.go, public/view-oms-steps.js)*

**"What is this. Need % discount and better bill level apply" - % or Rs bill discount on orders** *(ask 597, Percentage discount on bill; engines/order_charges.go, public/view-oms.js, public/oms.css)*

**"every screen make alll header smaller. ex- here" - smaller titles on every screen** *(ask 596, Cash tender vs cash received difference; public/styles.css)*

**"I want all in just small 1 row" - PO header boxes in one row** *(ask 594, Single-row layout; public/view-procurement.js, public/txn-screen.css, five guides)*

## 2026-12-19

**"if a menu opened & fly by i am openig bifurcation of main fly by opened is not identifiable. Make it better" - an open menu lights its own row** *(ask 592, Menu fly-by bifurcation; public/styles.css, public/app.js, user guide §3)*

**"This pop up nor required a dropdown shpould shown. in all dashboard." / "Want to protet sensitive data as well like vendor name cost price & customer detail" - Dashboard filters drop down; each role can hide vendor names, cost price and customer details** *(ask 593, Popup dropdown visibility across dashboards; engines/report_hidden_data.go and its test, report_registry.go, control_totals.go, dashboard_datasets.go, dashboard_custom.go, report_store_scope.go, store_access.go, three handlers, public/view-store.js, store.css, view-dashboards.js, view-roles.js, three guides)*

**"trim the help text budget" - help text at 89% of its budget, nothing a reader sees changed** *(ask 591, Wait, push, and release; internal/kb/build.go, content.go, markdown.go, content_headings_test.go, public/view-help.js, the regenerated help and manuals, documentation standard)*

## 2026-12-18

**"push and release all" - 0.52.0 live on app and minn** *(ask 590, Wait, push, and release)*

**"yes to 576.2" - release titles say what changed, not the owner's words** *(ask 576, Wait, push, and release; deploy/deploy.ps1, release/scripts/Invoke-Release.ps1, release/README.md, admin guide Control Panel)*

**"i want how erp gets updated, i want print bridge will auto updated in erp with new version" / "yes, add the version to print history" - PrintBridge version on prints, shown in the print history** *(ask 589, One-click flows review [346311]; db/migrations stage589_1, engines/print_agent.go, print_history.go, print_issue.go, stickers.go, three handlers, public/print-agent.js, print-agent-flow.js, view-printing.js, trade-docs.js, view-reprint.js, three guides)*

**"fix the sticker issue in minn, guide. if possible else if code change requires. do it" - a refused page never prints tags twice** *(ask 588, One-click flows review [346311]; ../PrintBridge agent/internal/print/gdi_windows.go and its test, agent/internal/agent/handlers.go, public/downloads, three guides)*

**"Make gst for vendor optional in minn. if config, guide please do it" - Vendor GSTIN required is a client's setting** *(ask 587, One-click flows review [346311]; engines/supply_state.go, engines/settings_definitions.go, internal/server/handlers_field_formats.go, internal/server/bulk_purchase.go, public/app.js, three docs)*

**"bill is coming two page" / "dont give so much space" / "make the template best. adjustable to product items" - the till bill flows to its paper** *(ask 586, One-click flows review [346311]; public/trade-docs.js, public/trade-docs.test.mjs, two guides)*

**"push & release. it willbe .1 or something" / "means 51.1" - 0.51.1 live on app and minn** *(ask 585, ERP guide bot with autocomplete [5f6317]; release/scripts/Invoke-Release.ps1)*

**"i need a context for a bot logo" / "See the logo. Think which will be best. Use the icon for guide instead of current" - Guide's mark is a compass** *(asks 583 and 584, ERP guide bot with autocomplete [5f6317]; public/index.html)*

**"push & release" - 0.51.0 live on app and minn** *(ask 582, Wait, push, and release)*

**"tranfer has item blank & need avl invt. All response should be solid. this one example i tried & failed to show correctly" - Guide shows stock on transfers, and every kind of answer was checked** *(ask 581, Unclear session intent; uncommitted)*

The owner's reply to ask 579. A transfer typed with no item showed a blank line, and nothing on the card said how much the From store had.

**"wholeops-improvement-roadmap.md - Can you check & fix" - the 2026-12-17 review's thirteen findings checked against the code** *(ask 578, Wholeops improvement roadmap; uncommitted)*

Each open finding R1 to R13 was checked in the code first, fixed where every caller passes if it was real, and answered on the roadmap, which keeps the status of each.

**"I don't like the postion. Can itbe much std and betterpostion." - Guide is a button in the top bar** *(ask 580, Position and style adjustment; uncommitted)*

Guide sat in the sidebar between Home and Favourites, as if it were a module, and scrolled away with the menu. The owner asked for a proposal first, then picked the first of three: a top bar button, a side panel, or a sidebar row beside Knowledge Center.

**"What is this? doing it wrong" - Guide: "transfer all" moves everything the store has** *(ask 579, Unclear session intent; uncommitted)*

The owner typed `transfer all from HO to Guide Test Store` in Guide on app. Guide had no meaning for "all", so it searched the items for that word. It offered six earrings, because "all" sits inside "balli", and then stopped on "Line 1 needs an item and a quantity".

## 2026-12-17

**"ex- if something is exporting there is menu where i can see progress in each module ... i want to see the progress completion time and how much it took ... need where it may happen" - Progress, in the top bar and in every module's menu** *(ask 577, PIMS import/export progress menu; uncommitted)*

**"Once all the current dev done, Push and releaase all" / "Once I told go-live go-live. no approval" - 0.50.0 live on app and minn, and go-live needs no second yes** *(asks 574 and 576, Wait, push, and release)*

**"All recomeneded yes. & Is all modules simplified? PO manufacturing POS, & PIMS where is all attribute/property and template mapping and complex rule logic ... in import and export side ... build some template for me" - templates that fill themselves, and buying counted in presses** *(ask 573, Omnichannel ERP planning and build; uncommitted)*

**"What is pending not buildable" / "Yes, build both as recommended" - joiners and leavers paid for the days employed, and a refused sticker print says Failed** *(ask 572, One-click flows review pending items; engines/hr_payroll.go, engines/hr_payroll_everyone.go, engines/stickers.go, public/sticker-engine.js; uncommitted)*

**"Is ther ERP is matured or neeed maturity? If yes plan and build" - mature in features, not yet in proof; the checks now tell the truth** *(ask 575, ERP maturity assessment and plan; uncommitted)*

**"Push all and release. don't ask approval" - 0.49.0 live on app and minn** *(ask 571, Wait, push, and release [96f6de])*

**"Is the erp functinality & what i asked is complted in all module?" / "wms & other hrms & other module is all are like that only less clicks?" - every module counted in clicks, the slow ones given one press** *(ask 562, Omnichannel ERP planning and build; uncommitted)*

**"I want city maser. Everywhere" / "Make all date ddmmyyyy, everywhere" / "This pop up not required anywhere" / "Reports each proprt will be coulmn" / "MRP is not required in left box as column has mrp" / "In each butoon of fuction in pos asking so many question ... just do the work" / "Need avl points" - seven fixes from till screenshots** *(asks 563-569, One-click flows city master [b08abe]; uncommitted)*

**"Can erp be made much more better in resposbive and UI. Make it worldclass. Recheck and revisit and ever piece of code and make it best" - every screen measured for fit, reading and touch, then fixed in the shared parts** *(ask 560, ERP responsive UI redesign [267703]; uncommitted)*

**"fix the above 2" - two slow queries keep their plan, and the Release click's nine minutes are accepted** *(ask 561, ERP project wrap-up [704191]; uncommitted)*

**"https://www.instagram.com/reel/DgeoWunN1m-/ see & fix" - a deploy is a short wait, not an error** *(ask 570; live on the server, repo change not released)*

## 2026-12-16

**"Once all done, Wait for all, Push and release. DOn't wait for approval. Just do it" - 0.48.0 live on app and minn** *(ask 559, Wait, push, and release [f30713]; records only)*

**"lets make it simple and working ... two three clicks ... Auto posted everthing" / "Plan it 1st ... Then Start building ... prepare brd,prd ... In the end present to ceo" - the daily journeys of every module in one or two clicks, rules and workflows in plain words, and the books tied by one test** *(ask 556, Omnichannel ERP planning and build [efc236]; engines/oms_process.go, engines/reserved_stock.go, internal/formula/, engines/pim_value_rules.go, engines/workflow.go, engines/manufacturing_bill.go, engines/day_end.go, engines/order_charges.go, engines/gst_place_of_supply.go, public/view-oms-steps.js, public/view-pim-value-rules.js, public/view-workflows.js, public/view-day-end.js)*

**"enrich the user manual as far as possoble ... Make it child can understand" / "Child means 15 year old" / "So easy everything" / "should be there" - the whole ERP in easy words, first in Help and first in the printed manual** *(ask 558, User manual enrichment for ERP [2d7cc4])*

**"I need entire guide to be present in erp like it listern to what user type ... be like sql ... auto correct so guide will not afil ... 0 token. & All error should be humay why guide is not able to perform" - Guide suggests the next word as a code editor does, puts slips right, says what it understood, and gives the real reason when it cannot do a job** *(ask 557, ERP guide bot with autocomplete [5f6317]; public/guide-type.js, guide-spell.js, guide-box.js, guide-why.js, guide-answer.js, caret-list.js)*

**"Guideis as same as our/my build guide in here. It knows in and out and can do everything in erp" - the Guide inside the ERP knows every screen, button, record type, report and setting, and does any of them from typed words, without AI** *(ask 555, ERP responsiveness and usability [1cad6b]; public/guide-know.js, public/guide-act.js, public/guide-jobs.js, public/guide-atlas.json, scripts/build-guide-atlas.mjs)*

**"is erp projeccan be wrap up" / "if not build al" / "finish both and give me my pending list" / "Waiting on a decision, or on a month of measuring-- do it" - a blank client walked to its first sale, the four gaps it found fixed, the load mix repeated, and the release made lighter** *(asks 553 and 554, ERP project wrap-up [d8ce93]; engines/location_new_store.go, engines/setup_readiness.go, engines/store_access.go, public/app.js, public/view-pos-extras.js, docs/qa/perf-budget.cjs, .github/workflows/release.yml, release/scripts/Invoke-Release.ps1)*

## 2026-12-15

**"once all dev done. then push and release all" / "untill than wait" / "No all approved. Once done release" - 0.47.0 live on app and minn** *(ask 552, Push and deploy all changes [e9ee59]; records only)*

**"Make erp great ... The Click on fly on make more resposnove" / "I need guide inside erp to do job for me without token" - every screen measured twice, clicks answer at once, the slow and broken screens fixed, and a Guide that does typed jobs** *(asks 550 and 551, ERP responsiveness and usability [1d67dc]; public/shell-quick.js, public/guide-read.js, public/view-guide.js, public/app.js, engines/data_healer.go, engines/stock_locations.go, engines/item_names.go)*

**"Is all open build done'" / "if not finsih all" - every open item sorted by who it waits on; Shopify's missing customer-data access is named; eight items closed on the last releases' evidence** *(ask 549, Open build completion status [d14199]; engines/connector_shopify_sdk.go, engines/shopify_modules.go, engines/connector.go, public/view-shopify.js)*

**"this steps should be kept for new client also. one md file ready to use what we have done for server yet from day-1" - the new-server runbook is one page, Cloudflare included** *(ask 548, session erp-3a; docs/operations/install-and-sandbox.md)*

**"All approved, start the minn Guide run" / "Keep the Article 6 line" / "Yes, write both changes on minn" / "yes delete gen_bulk_purchase_template.py" - the root keeps only what a tool reads; built plans archived; minn's bill printer set for 4x6; three check rounds closed the tidy-up** *(ask 542, Open items backlog queue [0119fe]; CONTRIBUTING.md, scripts/, release/scripts/Invoke-Release.ps1)*

**"yes fix 544.2 and test it" - the POS Payment dialog no longer leaves its listeners behind; a second bill paid with Enter saves** *(ask 547, Push and deploy all changes [5fd739]; public/view-pos-extras.js)*

## 2026-12-14

**"Check minn works after the deploy" - minn healthy on 0.45.0; one older POS dialog bug recorded** *(ask 544, Push and deploy all changes [5fd739]; no repo code)*

**"Is ther erp is ready according to this" - a reel on RSA breaking, checked against the ERP's encryption: ready, nothing to build** *(docs only, ask 545; 545.1)*

**"1& 3 done" / "I started in other thread, is it same or do you want other push" / "Ask me" / "Anything else" / "Do everything today" / "Lets wrap up the project developement" - every waiting item asked and answered; every source file opens with a header; the SOP library passes on a fresh database, one clip re-recorded** *(ask 542, Open items backlog queue [0119fe]; .github/workflows/release.yml, internal/repolayout/headers_test.go, internal/releasegate/gate.go, release/scripts/Invoke-ReadyCheck.ps1, docs/onboarding, docs/manuals, docs/sop-video, 1,186 source-file headers)*

**"Push and deploy all. Don't ask permission again. All approved" / "Release 45 version" - release 0.45.0 live on app and minn** *(ask 541, Push and deploy all changes [5fd739])*

**"Build next 20 open items which no one is working now" / "SKip non buildable" / "test by me" / "Donot mix with stocker marter or other" - of 221 open items only two needed nobody else: 472.11's three SOP chapters are filmed and CI builds once per run; filming found three app bugs, all fixed** *(ask 540, Open items backlog queue [0119fe]; docs/sop-video, .github/workflows/release.yml, engines/wms_storage_snapshot.go, engines/wms_owner_stock.go, engines/wms_labour_explain.go, public/view-documents.js)*

**"yes keep SHOPIFY-TEST and run the five tests" - PIM content and product relations verified live on the dev shop; Shopify follows an order hop; orders blocked on Shopify's protected customer data** *(asks 536 and 537, OMS Shopify marketplace sync readiness [a11ad1]; engines/shopify_order_move.go, engines/oms_hop.go, scripts/verify-connector-live.ps1)*

**"i checked on iphone good but no funcntinality" / "erp full not reqd only anantyics mayb be required" / "all working" / "modules functinality wise" - the six iPhone items closed on the owner's check; on a phone, analytics only** *(ask 538, Micro checklist closure [e19317]; no repo code)*

**"bulk mutations enabled, yes to 533.2 notice" - a deactivated Shopify location is now a notice on a done stock send; the bulk price job is still refused for the app *test*** *(ask 534, Micro_checklist.md remaining items [cad51f]; engines/shopify_sync.go, internal/server/handlers_shopify.go, public/view-shopify.js)*

**"Close as much as checklist possible" - 64 closed items moved to the archive, 154.5 closed on its own condition, and the Shopify cluster found unblocked** *(ask 535, Micro checklist closure [e19317]; no repo code)*

## 2026-12-13

**"go dev shop" - Shopify locations made and both stock layouts run live; a refused price job now still sends the prices** *(ask 533, Micro_checklist.md remaining items [cad51f]; engines/shopify_sync.go, shopify_price_job.go)*

**"Make checklist all 0 to be completed. Make as many as possible to make 0" - 14 items closed on evidence, local walks and the owner's answers; the rest waits on the owner** *(ask 532, Micro_checklist.md remaining items [cad51f])*

**"All recommended approved" - CRM to Shopify run on the dev shop; eight items left out by the owner's choice** *(ask 531, ERP micro checklist development; no repo code)*

**"run both heals on minn" - minn's 500.3 and 472.6 heals run** *(ask 529, Release and push all [cd5b8e])*

**"Why i can see open points in checklist finsih all" / "make it 0" - the night-window test failures fixed, four of them real app faults** *(ask 527, ERP micro checklist development)*

**"See if erp is hampered" / "yes fix the commit name inside erp" - ERP keeps its push account and commit name** *(ask 528, Release and push all [cd5b8e])*

**"make release scripts always use Vishalnayak226 and make it foolprof unbrekable" - the clicks pin their GitHub account** *(ask 526, Release and push all [cd5b8e])*

**"Make it aligned" - this repo pushes as Vishalnayak226 after a second GitHub account** *(ask 525, Release and push all [cd5b8e])*

**"All recommended approved" / "& Update checklist" - MFA Enforce on app and minn; Simple transfers and till auto-open on for minn** *(ask 524, ERP micro checklist development; live config only, no repo code)*

**"Complete all developement" (UI, SEC, RPT, ASQ, MFG, PIM, PROC, INV, WMS, OMS, POS, CRM, FIN) - the compact screen pilot on POS, GRN and Returns; the MFA tier read** *(ask 519, ERP micro checklist development)*

**"clean which is not required" - C: from 89.8 to 91.4 GB free** *(outside the repo, ask 523, C drive cleanup after release [54911b]; 523.1 Done)*

After 521.1 the owner asked to clean what it had kept but nothing needs. Two scratch databases with no live owner were dumped to `~/erp-scratch-archive/2026-12-13/` and dropped; finished asks' %TEMP% folders, three stale Guide builds, the old gopls cache, an unused Hugging Face download cache and the Recycle Bin went. Training copy 390, the Telegram desk, release caches, Guide's live folders, Playwright and the owner's apps stay. The number was first written as 522, which the Telegram desk ask had already taken. Detail in 523.1.

**"Fix this" / "WHy it is starting eveytime after login?" - the Telegram desk starts with no window** *(ask 522, Micro_checklist.md in ERP docs [06779b]; 522.1 Done)*

**"Do the needful" - the old master ids heal run on app; prod alerts now reach the owner's Telegram** *(ask 520, Release and push all [cd5b8e])*

**"Can c be cleaned up" - C: from 82.3 to 89.8 GB free** *(outside the repo, ask 521, C drive cleanup after release [54911b]; 521.1 Done)*

**"release & push all" / "Release" - release 0.44.0 live on app and minn** *(ask 518, Release and push all [cd5b8e])*

## 2026-12-12

**"back fill required" / "not mandatory" / "on off" - old Master ids move to their codes, by each client's choice** *(ask 517, Next 20 items build)*

## 2026-12-11

**"build next 20 items" - PIM's Products list from GRN to publish, AI photo slots, and checks of earlier work** *(ask 516, Next 20 items build)*

**"Is pagination good or infinite scroll of report? & I want filter in all the column in report & Sort where required" - a filter box and click-to-sort on every report column** *(ask 515, Report pagination or infinite scroll [85996b])*

**"if all done push all and releae there shpuld be in to publish" / "0*" / "yes" - release 0.43.0 live on app and minn, Go 1.27.5** *(ask 514, erp-2b)*

**"guide set upp the r2 for minn" / "Set r2 and operouter both in minn see which open router is business key and set up that one" - minn's image drive and AI Photos set up by Guide** *(ask 512, erp-0e; live config only, no repo code)*

**"Refresh is not good ... it is wiping out everything ... Anything stays there" / "like mobile app" / "Once closed it will not get cache for next thing. nevre" / "reset wipes out - thats ok" - F5 keeps the screen** *(ask 513, erp-7f)*

**"build next 20 itms" - every printer lined up like the stickers (ask 506), and a heal strip that no longer moves the page, with 472.6 back** *(ask 511, erp-e1)*

**"Till session (cash opening)- no need to ask" / "Day-end close with a cash mismatch- no need as of now" / "POS-S00001-1796923591716 - approve it" / "if i want to delete few bills ..." - minn's till without questions, and the setting that opens the till at the first sale** *(ask 510, erp-8f)*

## 2026-12-10

**"Read the new image of telegram and align the printer. DO if dev required 4x6 print YT printer what I set it up for sticker. Need that for the bill print in minn" - the till bill on 4x6 labels** *(ask 509, erp-71)*

**"& TO has so many click, Need a feature to on off ..." / "TO can be load from current Stock GRn and ST and TI aslo ..." / "If advance is there, on/off in setting" / "for To/Ti for approavl and all mechanism. Don;t lose any feature" - Simple transfers** *(ask 507, erp-71)*

**"Read telegram image aslo. Print in not coming correctly in MInn. Fix it" / "Change to 1899" - the bill's Shift right and I01087's MRP** *(ask 505, erp-71)*

**"What is this, How to disable this" / "WHy it is asking, How to disable" / "Do all config for minn" / "Make it to never ask" - minn's till no longer asks why for a discount** *(ask 508, erp-8f)*

**"Post GRNWH00037 and move it to HSR too" / "GRNWH00034 is waiting for someone to choose Keep or Return- Move" / "clear everything and move all to HSR. I want in Main lcoation do needful" - minn's last receipts posted and all stock in HSR Main** *(ask 504, erp-71)*

**"Guide please move all item move to HSR in minn." / "& teach me how to do by myself quickly ?" / "ok" - minn's warehouse stock moved to BLR HSR** *(ask 503, erp-71)*

**"Once all the current dev done, post the release. Push the next after all done" / "deploy" - release 0.42.0 live on app and minn** *(ask 501, erp-2b)*

**"Start building next 20 items" / "All approved" - ask 495's last three finds, the PO preview after F5, an add-on's New secret, and nine release checks verified** *(ask 502, erp-84)*

**"All recommended approved" / "Is it done? If not All approbved" - the smarter ERP, phases 1-6** *(ask 496, erp-fc; 496.6-496.12)*

**"done?" / "If not continue" - a paid AI photo is never lost or paid for twice** *(ask 485 continued, erp-14; roadmap 481.1c)*

## 2026-12-09

**"Test all a functioanlity and pages 3 times. & I need rock solid erp. No bugs. Take time and rebuild it where required" / "All recommended approved" / "eod ypou have o finishe" - three Guide passes over every screen and role, ten defects fixed, a plan for a smarter ERP** *(ask 496, erp-54; 496.1-496.5, 496.13, 496.15-496.22; 496.14 waits on the owner; 496.6-496.12 next)*

**"build next 20 open item to build" / "untouched now by other session" - money, stock and payroll commands raced and fixed, public API replay across a key rotation, one web order followed end to end** *(ask 495, erp-e7; 495.1-495.24, 495.28; 495.25-495.27 open)*

**"Once I refresh in any tab it should stay in advnce or return or any other txn screen as well" / "fix for aall screen" - a reload (F5, or the app's own for a new build) opens every screen on the tab it was on** *(public + user guide; ask 493, erp-2b; 493.1-493.3)*

**"Once i reload why admin is coming in search?" / "fix the bug" / "youc can try by guide" - the browser's saved login no longer lands in the header search or in key and secret boxes** *(ask 494, erp-b3; 494.1, 494.2, taking over 492.2 and 492.4)*

**"Is the image generation is buit?" / "Why it is half cut looking page & once i saved config it got frozen page" / "train guide it ok" - AI Photos page padded and laid out, Save no longer freezes it, Guide trained to set it up** *(ask 492, erp-c3 then erp-6e; 492.1, 492.3; 492.2 and 492.4 went to 494.2)*

## 2026-12-08

**"Fix the erp all bugs" / "read minns log and see also" - minn's and app's logs read; CSP reports from sandboxed frames kept; the store app and the till stop asking for what the company does not have** *(ask 490, erp-b1; 490.1, 484.4)*

**"Can we release & deploy" / "Fix all & do it" - release 0.40.0 (ac90ccd), seven runs of the Release click, five gate lessons** *(ask 489, erp-22; 489.1-489.7)*

## 2026-12-07

**"Need to integrate with meta & pull report & understand custmomer data and campaign and understand all journey in crm & report" - Meta ad accounts connected and their results pulled every night, round 1** *(engines + server + screens + guides, ask 486, erp-e9)*

## 2026-12-08

**"Fix the borad. The board should only tell what is open and what is ETA simple and clean and professional" / "What is the objective What is is pending to build" - `/board` shows open work only: objective, what is pending, ETA** *(ask 487, erp-c0; 487.1-487.2)*

**"See the refresh video. Not all look good. Make it better sohisticated/astetic/ like a app never feel like a browser refresh" - F5 now shows the screen as it was, styled and whole, from the first frame; the live screen takes over with its names already in; opening a screen shows a faint outline, not "Loading…"** *(ask 488, erp-ed; 488.1-488.3)*

## 2026-12-07

**"Read minn's db & find all error & ix" / "PO edit is not happening" / "I need PO cancelation" / "Read telegram folder latest & fix bug for minn" - minn's stickers retried in PrintBridge 0.3.4, Cancel on the PO list (whole PO, or the rest of a part-received one), minn's error log sorted** *(ask 484, erp-19; 484.1-484.4)*

**"Fix all" - the Wholeops improvement checklist's source leads, reproduced and fixed** *(ask 485, erp-14)*

**Code-backed whole-suite review** *(ask 483, items 483.1–483.11)*

## 2026-12-06

**Whole-suite out-of-box draft** *(ask 482, items 482.1–482.9)*

**Wholeops follow-up review after the November roadmap** *(ask 481, item 481.1)*

**"Approved" - Reports › Ask words, where an admin teaches Ask the business's own words, and Procurement › Purchase to Store, the Work Assistant: a file becomes one Draft PO and the job follows it to the store** *(engines + server + public + migrations + guides; ask 477, erp-90; 474.7, 474.8, 474.8.1-474.8.4; not committed)*

**"I need only two ai images white background and model image/product's focused image" / "& Generated image will be hq but less size" / "out of 5 built i may generate 2 only." / "give me rivised costing for 300 per month and 2000 one time generation" - the two-photo costing, and AI photos saved as a high-quality JPEG** *(engines/pim_ai_photo_cutout.go and its test, engines/pim_ai_photos.go, admin guide §B.3.5d; ask 478, erp-06; 478.1 Done, 478.2 Built, not verified; not committed)*

**"Lossless image size compression after upload ... zoom in look the same ... r2 we can upload thousands of images" / "same for ai generated one" / "No image cap, Need a smart erp to convert to least weight image" - every photo is stored as the lightest copy that looks the same, made in the browser before upload, with the server as backstop; nothing refused for size** *(public + engines + server + guides; ask 479, erp-69; 479.1-479.3)*

## 2026-12-05

**"This will be asked before saving. WHo is sales man and mode of payement. I may give 100 in cash 100 in card. & I need edit post saving also. If I did mistake." - Complete Sale asks for the payment and the salesman in one step, with split tenders, and a saved bill's payment and salesman can be corrected** *(engines + server + public + guides; ask 476, erp-37; 476.1, 476.2)*

**"Custom ERP- Rename to Wholeops ERP everywhere if left" - the last "Custom ERP" / "CustomERP" names in the product now say "Wholeops ERP"** *(engines + server + public + deploy + docs; ask 475, erp-c8; 475.1)*

**"I need the sql query style hint always to fill and replace to 100% always answer" / "Read this and enrich AI feaure" - Reports › Ask gets fill-in questions with pick-list blanks, reads the owner's words for top sellers, tenders, stock locations and several stores, and never dead-ends** *(engines + server + public + guides; asks 470 and 474, erp-90; 470.1-470.7, 474.1-474.6; 474.7-474.8 wait on the owner)*

**"See what is useful and bring all of those" / "approved" - four Instagram posts, checked against the ERP: all but one point already built; the one gap, offers to under-18s, is closed** *(engines/ + guides, ask 471; 471.1-471.2; not committed)*

**"Facility level will be auto mapped wrt store or warehouse or HO." - Level follows Type on every store, and stores saved blank catch up** *(public + engines + admin guides; ask 469, erp-e9; 469.1, 469.2)*

**"Build all above." / "Ledger will show entire products jounenery ... txn name date +1,-1" / "Store Ledger will be barcode/Comb/Design wise" - four live writes on app and minn, and the Stock Ledger follows one product** *(live sites + engines + public + user guide; asks 463 and 467, erp-40 / erp-d7; 376.3, 368.2, 316.3, 398.2, 467.1, 467.2)*

**"Need to make ask much much smarter for human language" - Reports › Ask reads Hindi in English letters, short forms, slips and many more ways to say a date or a top list** *(engines + guides; ask 462, erp-90; 462.1)*

**"Any clean up can be done" / "& see if what is slowing down laptop in any way." / "Or heating up" - C: kept clean, the heat traced to the build volume** *(outside the repo, ask 468, erp-06; 468.1 and 468.2 Done, 468.3 Needs decision)*

**"Photo Upload is working" / "Is it connected to Minn?" / "Design and Combination ID Prefix or Suffix can be there" / "Where is the config? & Do for minn" - a photo name may carry a prefix, and minn's image drive waits on its key** *(engines + user guide; asks 464-466, erp-9d; 465.1, 361.1)*

**"I want the image to be open & zoom in" / "store & location are diff fix it" / "Transfer icon is opening history" - a zooming picture viewer, Store and Location apart in stock and its reports, Next task links that open ready** *(public + engines + guides; asks 458-462, erp-90; 458.1, 459.1-459.4, 460.1, 460.2)*

**"build next 20 items" / "build all approved" - pictures not fetched again on leaving a screen, and Returns back for the Store Manager** *(public + guard test + admin guide; asks 455 and 456, erp-40; 455.1, 455.2)*

## 2026-12-04

**"Fix the UI isue" / "Read the minn log. They complaint the print bridge is coming and going" / "I need all permssion at my end to read all the table and log" / "Take time but build solid" - one printer across its Windows queues, and item detail lines that stop repeating a column** *(public + guides + guard test + tools; ask 453, erp-3d; 453.1-453.3 Done, 453.4 Built, not verified)*

**"push & release" / "i asked another thread to push" / "co-orfidate and do at one" - release 0.38.0, deployed together with ask 451's release** *(release/scripts/Invoke-Release.ps1, release/README.md; ask 450, erp-8e; 450.1, 450.2 Done; 450.3 Built, not verified)*

**"Wht is is in minn. Fix it" / "never failing never complaining erp needed" - the record-read limit never stops a screen** *(server + public + guides, ask 451, erp-70)*

**"Start building next 10 items"** *(engines + server + public + guides, ask 449, erp-3b)*

**"Yes" (to running Guide `fit` and `columns` after ask 439's first round) - five more defects fixed on lists and at small windows, and one decision recorded** *(public, ask 439, erp-08; 439.6-439.10 Done, 439.11 Needs decision)*

**"if po created & reloaded need cache of that untill reset & same for grn. untill reset half grn should stay in screen" / "Upload line should template of purc cost & MRP as well" / "Edit of item name not happening if did mistake ... Do necessary to edit there it self"** *(public + guides, asks 446-448, erp-e8)*

## 2026-12-03

**444.1 undone: the owner's "test app" was the Windows Firewall prompt for `test.test`, not PrintBridge - the install offer is 441.2's again** *(public + guides, ask 444, erp-f8; 444.1 Built, not verified)*

**"read telegram last image & see why it is asking. not other installation is problem" - no Windows Firewall question from the Go tests** *(cmd/installcheck + admin guide, ask 445, erp-6b; 445.1 Done)*

**"fix the bug. I asked the other conversation for not to ask the test server installation stop not other thing" - the PrintBridge install is offered by itself only on a live client site** *(public + guides, asks 443 and 444, erp-6b then erp-f8; 443.1 replaced, 444.1 Built, not verified)*

**"Can we build reverse from telegram bot ... It will create a thread or already opened thread it will open and start working ... If token exhaust, I will see there. Connect to centraslied build ... like to board" / "Ex- I wil say, See the log of minn and attach images it should fix" - the Telegram desk** *(release scripts + README, ask 442, erp-42; 442.1-442.4)*

**"WHy CLient is facing this print bridge issue? ... make it foolproof ... Never fail print bridge required" - a sticker print carries its own template, and PrintBridge is woken or offered at every sticker Print** *(engines + server + public + guides, ask 441, erp-f8; 441.1, 441.2 Built, not verified)*

**"build next 20 open untouched items" / "Both: 419.8, then bug hunt" - a Guide bug hunt on a local scratch copy found five real defects and fixed each** *(server + public + guides, ask 439, erp-08; 439.1-439.5 Done)*

**"build next open 10 untouched item/half built which is not curretly worked upon" - none was left that needed nothing from the owner, so the owner approved the recommended answer on ten Needs-decision items and all ten were built** *(engines + server + public + release + guides, ask 436, erp-de; 370.22, 370.23, 370.24, 370.26, 380.1, 402.9, 422.1, 428.8, 428.10 Done; 412.1 Built, not verified)*

**"All recommended approved, build 419.8" - Migration history: another system's past documents posted in date order with their own numbers and dates, tied out to its closing figures and the months locked** *(engines + server + public + guides, ask 437, erp-d0; 419.8 Done)*

**"pdf i need appendix & new module starts in new page. nned numer 1,2 & so on" / "& more simpler/clearer so 15 year old can understand. Better visuals. book style" - the emailed product overview as a 28-page book in plain words** *(docs/product/sales-pitch/, ask 438, erp-c4; 438.1-438.3; not committed)*

**"Build next 10 open itesm" / "Archive which are build already in checklist" / "There is 215 items. How many are buildable" - only five of 230 open items could be built without the owner; four built, the fifth planned; 156 built items archived** *(release + public + engines + guides, ask 435, erp-d0; 435.1, 370.25, 428.3, 428.4, 405.2 Done; 419.8 Needs decision)*

**"build next 10 items" - Migration phase 2: one upload of another system's export recognised and loaded in order, two masters that differ only in case refused and healed, a failed drill that says why, context patches in the ready check, fewer record reads on Templates** *(engines + server + public + guides + release, ask 433, erp-5c; 419.4, 419.9, 419.5, 419.6, 419.7, 380.3, 380.2, 428.5, 411.3 Done; 419.8 Not started)*

**"by transaction required in stock movment & TO & TI" - a GRN's or TO's items loaded by its number into Move Stock and New Transfer, and a TO received by its number** *(engines + server + public + guides, ask 432, erp-24; 432.1-432.3 Done)*

## 2026-12-02

**"nothing is working" - the till's More pad ran only its first pick** *(code, ask 430; 430.1)*

**"once release & published which are not required clean that only" - C: from 15.5 GB to 78 GB free after the 0.35.0 deploy** *(outside the repo, ask 429; 429.1 and 429.2 Done)*

**"Check how much time all willl take onc done release and push all. Be ready for successful release" - release 0.35.0, pushed with nothing held and deployed to app and minn** *(release/scripts/Invoke-Release.ps1, Invoke-GuardTests.ps1, ReadyCheck/board scripts, release/guard-tests.txt, release/README.md, engines/api_access_keys.go and its test, internal/server/backup_failure_test.go; ask 423 with the release fixes of ask 428, erp-93 then erp-c8; 423.1-423.5 Done; 428.1, 428.2, 428.6, 428.7, 428.9, 428.11 Done; shipped in 0.35.0, 1d589f5)*

**"All recommended approved, build 370.8, 370.12, 370.13" - touch targets and effect lines, a closing tie-out in Guide `connected`, and per-journey bytes and time in the perf gate** *(public/styles.css, row-actions.js, view-consumption.js, view-finance.js, view-inventory-erp.js, view-oms.js, view-warehouse.js, view-documents.js, view-procurement.js, docs/qa/perf-budget.cjs and its test, docs/qa/perf-budgets.json, docs/operations/browser-performance-budgets.md, two guides; ask 370, erp-85, formerly erp-e7; 370.8, 370.12, 370.13 Done; 370.26 Needs decision; not committed)*

**"One I need for start for sales man to ppt pitch, 2nd one I need a detail pdf to share via mail." / "didn't like ppt. Make more better clear." / "Product overview is same as ppt. I need more detailed. ppt is good. overview more detailed" - a pitch PPTX for the salesperson and a 12-page overview PDF to email, both from one click** *(docs/product/sales-pitch/, ask 418, erp-c4; 418.1-418.5; not committed)*

**"yes build 396.3" - a journey's WhatsApp message that fails goes once as SMS** *(engines/crm_journeys.go, crm_send_gate.go, crm_journey_check.go, crm_timeline.go, crm_test.go, public/view-crm-messaging.js, docs/operations/crm-journeys-setup.md, user guide §9D.6, ask 396, erp-d5; 396.3; not committed)*

## 2026-12-01

**"Make one small pdf/ppt to pitch to client and for sales man to pitch to client" / "Give one bat or something to convert in 1 click in that folder and overwrites" - a sales pitch deck with a one-click PDF and PPTX** *(docs/product/sales-pitch/, ask 414, erp-c4; 414.1-414.2; not committed)*

**"I need bigger space for product list" / "no scrren changes UI with any colun or dropdown, show in pop up" / "loading is not working in grn" / "show pending po to load" / "Only that vendor po should show" - transaction screens keep their secondary groups in popups; the GRN lists only the vendor's pending POs** *(public/txn-screen.js/.css, view-procurement.js, grn-steps.js, view-transfers.js, app.js, view-stock-requests.js, view-oms-steps.js, view-einvoice.js, ask 410, erp-a4; 410.1-410.5; not committed)*

**"why am i getting this error on minn" / "why this changed template completely" - a refused read no longer blanks Sticker Printing or swaps in the built-in label** *(public/sticker-engine.js, public/view-printing.js, ask 411, erp-6d; 411.1-411.3; not committed)*

**"Make the minn sticker asthetic. it looks robotic" / "txt style" / "guide do it" / "Nothing will be italic, Make std sticker text style ... Design will be D: Comb will be C:" / "this style is not looking good" - minn's jewellery tag in a plain upright type, with D: and C: labels** *(minn data through Guide, ask 409; 409.1-409.3; no code)*

**"Change the warehose to current series of 2. & all data point in minn ... I need this exercise with out token in future" / "New one should be next, it is showing 2 still after edit" / "yes" - a store's code changed by the owner in the app, New Store's preview now skips a used number, and the Stores list shows the Renumber line** *(engines/master_codes.go, engines/regions_codes_test.go, public/view-stores.js, public/view-master-recode.js, the numbering admin guide, ask 408, erp-a8; not committed)*

**"how to crack amazon catalog and myntra catalog & inventoy and order push & pull & sync in pims & oms" / "build this." / "i need each markerplace cracked" / "this should be go to oms & pims for client" / "I want code ready only connector should br pluged to sync" - OMS takes marketplace orders shippable, and any marketplace runs by file until its API keys arrive** *(engines/channel_order_status.go, channel_file.go, channel_sync.go, connector_sdk.go, connector_amazon_flipkart.go, orders.go, marketplace.go, oms_discount_types.go, internal/server/handlers_channel_files.go, routes.go, route_capabilities.go, public/view-channel-files.js, view-oms.js, two guides, ask 402, erp-fb; not committed)*

**"image upload is done?" / "set up for r2" / "I need a folder to drop it to aut associate" - Procurement › Product Photos: drop a folder and each photo links itself by name to its design or combination** *(engines/owner_images.go, internal/server/handlers_images.go, routes.go, route_capabilities.go, public/view-images.js, view-images.css, app.js, index.html, shortcut-codes.json, four guides and the KB Procurement handbook, ask 401, erp-76; not committed)*

**"po edit is not workinf fix it. it will be like new po window before grn. GRN edit required before all stage done. before full grn completion edit required." (client-reported) - PO Edit works until the first goods receipt; a steps goods receipt stays editable until its last child posts** *(engines/transactional_validation.go, grn_steps.go, error_catalog_extensions.go, public/view-procurement.js, grn-steps.js, three guides, ask 399, erp-93; not committed)*

**"need best ui for this. its bad. think out of box show me best solution. make it look lik pos" / "Need better UI" - the till's More menu is a POS function pad and the go-live scope answers are tap choices** *(public/view-pos-extras.js, txn-screen.css, view-golive.js, config.css, two guides, ask 395, erp-37; 395.1, 395.2 Done; not committed)*

**"what to do now. explai step by step lik 15 year old" / "how to go to test mode" / "read any and confuired & test" - Razorpay test keys saved on app and the connection tested, nothing booked** *(no code; Guide `act` on app, ask 398, erp-9d; 398.1 Done, 398.2 the owner's step)*

**"how to edit tier" / "yes, build the tier rename" / "Voucher should be targeted ..." - a saved loyalty tier can be renamed, and the voucher ideas judged** *(engines/loyalty_tiering.go, internal/server/handlers_crm.go, public/view-loyalty.js, two guides, ask 397, erp-23; 397.1 Done and archived, 397.2-397.5 Needs decision; not committed)*

**"Mobile browser is not responding correctly" / "if I clicking in the left menu it is not staying to show the flying menu" - a phone's tap opens and keeps a menu, desktop untouched** *(public/app.js, public/styles.css, two user guides, Guide suite `touch`, ask 377, erp-b6; 377.1, 377.3, 377.4 Built, not verified until the owner's iPhone; 377.2 by the ready check; not committed)*

**"read the issue from shopify sync" / "yes build fix 2" - a Shopify publish names the item that has no value for one of its design's options, before anything is sent** *(engines/shopify_sync.go and its test, admin guide B.3.20, user guide master data, KB Shopify handbook, ask 394, erp-0d; 394.1 Done; not committed)*

**"Only summary will show discount clearly" / "all product, group of desgin or combination. bulk upload for that" / "multi store selection, region wise, statewise, all store" - the till shows discounts only in the Savings box; Applies To names its choices and the lists get a search; one store picker with All, Region, State or ticked stores wherever several stores are chosen, reports and dashboards included** *(public/view-pos.js, view-documents.js, view-store.js, view-pickers.js, view-stores.js, view-reports.js, view-dashboards.js, view-api-access.js, store.css, engines/report_store_scope.go and its test, report_registry.go, dashboard_datasets.go, dashboard_kpi_contract.go, kpi_live_confidence.go, store_access.go, migration 389_2, admin and user guides, asks 387-389, erp-8c; 387.1, 388.1-388.2, 389.1-389.5 Done; not committed)*

**"build all" - roadmap phases 2 and 3: role Home actions, saved views, one exception queue, first-sale setup, import preview, metering, health page, sandbox, and an add-on platform whose first add-on writes a packaging note on a GRN** *(ask 370, erp-e7; not committed)*

**"add price in sticker screen" - Print Stickers shows each line's MRP** *(engines/sticker_document_source.go and its test, public/view-printing.js, user guide §7A.1, ask 393, erp-db; 393.1 Done; not committed)*

**"ERP screen is fluctuating a little" - a refresh no longer blinks the left menu** *(public/app.js, ask 391, erp-14; 391.1 Done; not committed)*

**"Need bharatpay integration" - BharatPe was already integrated; the missing check now lists till UPI bills no statement confirms, and BharatPe's own API waits on the owner** *(engines + guides, ask 384, erp-62; 384.1 Done, 384.2 Blocked; not committed)*

**"guide create one item offer and bill offer and show me to apply" - Guide's offer demo, run live while the owner recorded** *(Guide suite + release gate, ask 378, erp-8c; Done, not committed)*

**"Build this" - the runs waiting on the owner: restore drill passed, D00008 found, GUIDE area off, the Nov 3 file stopped by a duplicate category** *(live runs + deploy script + operations docs, ask 380, erp-b5; three Done, the rest back with the owner; not committed)*

**"Suggestion is not coming, Is it not correct practice? if yess, need this" - the till's Mobile box says when no customer matches** *(public + guides, ask 382, erp-8b; Done, not committed)*

**"Build this" - the four small items nobody held: allocator gap, Ask's own model, PrintBridge beside QZ Tray, the LD0801 line** *(engines + public + PrintBridge agent + guides, ask 379, erp-f0; all four Blocked on the owner or real runs; not committed)*

**"Where is the doc for this. I think what is required from me a simple doc required step by step" - the owner checklist as numbered steps** *(docs only, ask 381, erp-c3)*

**"Build this" - the four items called decisions: 276.20 look preview, 51.1a one-paste runner** *(preview page + local script, no app code, ask 383, erp-0a; 276.20 Needs decision, 51.1a Blocked on the owner)*

## 2026-11-30

**"Build all" - the items left open after 0.34.0: stock in transit in the books, the order-dependent finance test, the till's Savings and More… panels, sticker lines to their roll's printer, the last long number series on app, and a live trial of the stop and resume commands** *(engines + server + public + guides, ask 367; 340.17, 365.8, 358.1-358.4, 362.2, 337.6, 352.5 Done; 352.3, 352.4 Built, not verified)*

**"All approved recommened one" / "Continue" - the five open points after 0.34.0: GitHub's browser budgets as one job per run, the report catalog split, the heals checked on both clients, alerts to Telegram** *(release scripts + KB + ops docs, ask 366; 365.5 and 366.1 Done, 365.7 Built, not verified, 366.2 Needs decision, 26.2.2 Blocked; not committed)*

**"Reduce the barcode length to 6 in app and minn guide" / "Earring will be 6 and other will be 8" / "If not build it" - barcode length per client and per category, and a heal that shortens existing barcodes** *(engines + server + public + guides, ask 368; 368.1, 368.3 Done; 368.2 waits on release, deploy and the owner's OK per site)*

**"Once all release and push done, Clean up c drive ... All approved ... but wait untill release" - C: from 35 GB to 112.8 GB free** *(outside the repo, ask 364; 364.1 Done)*

**"Add design number and combination id in all erp's screen ... POS search should work with design and combination color polish size barcode everything" - Design No and Combination ID on every item table and the sticker page; the till's universal search and Search by** *(engines + server + screens + guides, ask 363; 363.1-363.5 Done and archived; not committed, held)*

## 2026-11-29

**"Build phase 3 and redraw what is required" - OMS hopping plan phase 3: store opening hours, and store pickup with ship-to-store** *(engines + server + screens + guides, ask 355; 332.15-332.16 Done and archived; not committed)*

**"For earring need to buy square ring ... which printer I should buy cheap one ... I need two printer" - earring label stock and two sticker printers, checked against the PRN Square design** *(docs only, ask 362; 362.1 Done, 362.2 Needs decision)*

**"Continue with all remaining 340 items" / "continue" - TDS under the Income-tax Act 2025: deposits with approval and challan, Form 140 and Form 131** *(engines + server + public + guides, ask 340; 340.8 Done; not committed, held)*

**"Continue with all remaining 340 items" - a payment run waits for approval, and each bill is paid when the bank confirms it** *(engines + server + public + guides, ask 340; 340.12 Done; not committed, held)*

**"Entire accounting needs to be automated ... approved one by one or in one click" / "All recommended, go ahead" - approve-all as one batch, waiting approvals on Home, profit and loss in the balance sheet's equity** *(engines + server + public + guides, ask 340; 340.1, 340.2, 340.6 Done; not committed, held)*

**"348.4 approved as recommended, build it" - Inventory Valuation and Stock Ageing get a Store filter and keep a store-limited user to their stores; Ask passes the store** *(engines + guides, ask 360, first numbered 356; 348.4 Done; not committed, ships with ask 347)*

**"Need to download pdf and share ... all doc and individual module wise. & Our api module should work seamlessly. Never failing" - API docs as a PDF, one module per section, and a test that every documented call works** *(server + frontend + docs, ask 341; 341.1-341.3 Done; not committed)*

**"build next 10 open items" - the goods receipt line finds an item typed by name; seven open items verified and closed** *(frontend + tracker, ask 356; 356.1 Done, 356.2 Not started; not committed)*

**Wholeops improvement roadmap** *(ask 359)*

The roadmap records the POS cancellation retry and legacy-bin Heal attribution findings, both awaiting isolated runtime checks. It proposes a compact-screen pilot on POS, GRN and Returns, faster browser and server paths, measured operating cost, guided admin setup and an isolated developer sandbox. The first partner add-on uses the existing API and event foundations to attach an inspection note to a GRN. The roadmap specifies measurable acceptance and assigns the existing load, finance and release work to its current owners. This ask covers the plan.

**"see if thing we can use or already using" - an Instagram reel and Anthropic's "Prompting 101" talk, checked against the ERP: nothing to build** *(docs only, ask 357; 357.1)*

**"I need smart information about industry. Search what to know about org. How much in, worth, where, how to strategise, Any query by user should be able to answer." - Reports › Ask: a typed question answered from the client's own reports, plus dated industry notes, with no AI model** *(engines + server + screen + guides, ask 348; 348.1-348.2 Done and archived, 348.3 Not started, 348.4 Needs decision; not committed)*

**"Need more helpful one. It should help the user easily like sql/java auto suggestive table and query" - the Query plan box suggests the client's tables, columns and SQL words while typing** *(engines + server + screen + guide, ask 349; 349.1 Done; not committed)*

**"centralised controlled for asking progress/time. controll stop ... How to resume in 1 click or instruction" - a ready check per piece of work, one board of every session, one stop switch, one resume** *(release scripts + hooks + commands, ask 352; 352.1-352.2 Done, 352.3-352.5 Built, not verified; not committed)*

**"I need suggestion everywhere for example in scheduled report" - every box that names a record, a report or a user lists the matches as you type** *(engines + server + screens + guides, ask 350; 350.1-350.3 Done and archived; held in release/hold.txt)*

**"Read last telegram message ... its not smooth all. Make it mobile browser comparible as well" - the ERP in a phone's browser: no zoom on tap on an iPhone, screens fit between Safari's bars, swipes stay in the page** *(frontend + guides, ask 353; 353.1-353.3 Built, not verified; not committed)*

**"build next 10 open items" - the tier check reads one running total; OMS and WMS actions refuse another store's record; two built items closed** *(engines + server + guides, ask 344; 297.4.1, 319.3, 73.B.7, 332.17 Done; held in release/hold.txt)*

**"All recommended approved for 323.8 and 323.9" - stock that crosses legal entities books an intercompany sale and purchase at cost on each transfer receipt** *(engines + guides, ask 345; 323.8 Done, 323.9 closed with no build; not committed)*

**"All recommended approved, build phase 2" - OMS hopping engine, phase 2: Best Score strategy, hop report, store scorecard** *(engines + guides, ask 343; 332.12-332.14 Done; not committed)*

**"319.8 per business approved, build it" - a bin code names one bin in the business; a Heal renames the bins two stores share** *(engines + guides, ask 342; 319.8, 342.1-342.2 Done; 342.1 in 0.33.0 candidate 0d55c8f, the heal held with ask 346's data_healer.go)*

**"Once all done push all relase all" / "Urgent release" / "push all & release" / "Its been 40 min why it is taking this long? How to prevent this" - 0.32.0, then 0.33.0, live on app and minn; guards before the push, budgets in parallel** *(release + .github + docs/qa + engines, asks 327, 333, 335; 327.1, 333.1-333.2, 335.1-335.4)*

**QA findings pasted ("Cross-store action authorization ... Bin operations can affect another store") / "need to fix once release is done. wait untill done" - warehouse, shipping and count actions refuse another store's record; a bin code two stores share stays in its store** *(engines + internal/server + guides, ask 336; 336.1-336.4 Done; 319.8 needs the owner; not committed)*

**"Prefix bill all changes store to store" / "It will change once I change store right in top" - OMS numbers follow the store: orders with no store take the top store, manifests and packages get series** *(engines + internal/server + db/migrations + public + guides, ask 337; 337.1-337.5 Done, 337.6 needs decision; shipped in 0.33.0, c1a25a9)*

## 2026-11-28

**"Do all in this laptop and same server" / "But test it out" - many tenants on one server tested on this laptop: 200 users pass, 480 and 2,000 fail on query planning** *(cmd/journeylab + engines + db/migrations + docs, ask 329; 329.1-329.8; shipped in 0.32.0, 77a4e23)*

## 2026-11-29

**"All recommended approved & Builldall of above" - inventory planning built: one nightly network run with forecast, safety stock, redistribution and the planning pages** *(engines/ + internal/server/ + db/migrations/ + public/ + guides, ask 331 on ask 323's plan; 323.3-323.7, 323.10-323.29; not committed, held)*

**"read and pln & Build all of above" - OMS hopping engine, phase 1: a store's reject moves the order through the allocation rules** *(engines/ + internal/server/ + public/ + guides, asks 325 and 332; 332.1-332.11, 325.1-325.2; shipped in 0.32.0, b50da58)*

## 2026-11-28

**"How can i get notification in mobile once relese done?" - Release and Deploy message the owner's phone on Telegram** *(release/, ask 334; 334.1; not committed)*

**"Read all the logs see what error came in minn fix it all" - minn's logs read; System Status no longer says backups and drills are missing** *(engines/ + internal/server/ + public/ + deploy/ + guides, ask 330; 330.1; not committed)*

**"Read the telegram folder and fix the template for minn" - minn's jewellery tag barcode ends before the fold** *(minn data through Guide, ask 328; 328.1; no code)*

**"build next 20 untouched items to build" - 13 defects found with Guide on a local copy of HEAD; 11 fixed, 2 wait on the owner** *(engines/ + public/ + admin guide, ask 319; 319.1-319.13; not committed)*

**"start building all of above" - import lookups read the key; an import survives a crash at every step and one real kill** *(engines/ + cmd/journeylab/ + guides, ask 317; 313.2, 313.3, 313.3.1; not committed)*

**"All recommended approved, build 297.5 and 297.8" - the report catalog answers 304, and journeylab sizes the server for 1 lakh users** *(internal/server/ + public/ + cmd/journeylab/ + guides, ask 318; 297.5, 297.8; not committed)*

**"Need a UI where store wh can request in in ui & accept order & proces & dispatch it. or auto trigger" / "Order means inventory request for any case, I need submenu of request reason or can be text like advance order..." - stock requests between locations and a sourcing engine** *(engines + server + public + guides, ask 324; 324.1-324.4; released in 0.32.0, c37bcd9)*

**"Now we have plan throughly the inv planning. I have a recomendation & books to gather knowledge & build this." - the inventory planning plan** *(docs only, ask 323; 323.1-323.30)*

**"How to avoid this kind of things? clash" / "Fix it" - a sidebar menu and a page's drop-down list are never open together** *(public/app.js + user guide, ask 326; 326.1; release 0.32.0, c37bcd9)*

**"see if anything helpful to build" / "Build it" - a reel's 19-point security list, checked against the ERP; the one gap, a guard on SQL built from text, is built** *(internal/securityscan/ + docs, ask 322; 322.1; not committed)*

