---
doc_id: DOC-PRODUCT-MATURITY-REVIEW
title: Is the ERP mature - verdict, evidence, plan and what was built
type: record
status: in-review
owner: product-owner
approvers: [product-owner]
audience: [product, engineering, operations]
applies_to: docs/micro_checklist.md items 575.1-575.8
authority: historical
confidentiality: internal
last_verified: 2026-12-17
review_by: 2027-03-17
supersedes: none
superseded_by: none
---

# Is the ERP mature? (ask 575, 2026-12-17)

The owner asked: "Is ther ERP is matured or neeed maturity? If yes plan and build".

## Verdict

**Mature in what it can do. Not yet mature in what is proven.**

- **Features: yes.** No open item found in this review is a missing module.
- **Running it: yes.** One week of the production log holds almost no errors. The database was
  backed up every night, and the 22 deploys of the last 30 days all passed.
- **Proof in daily use: only in part.** One real client (minn) uses it. It buys, receives,
  transfers and stocks on it. It has made two till bills. Everything else has run only on the
  owner's own client (app), or only in tests.
- **Its own checks: not good enough until today.** Two nightly checks reported a fault for eight
  nights when the books were right. Nobody was told, of that or of 325 failed prints.

So the ERP does not need more features. It needs checks that can be trusted, someone told when a
thing fails, and real use of the parts nobody has used yet.

## What production says

Read on 2026-12-17, read-only. Nothing was changed on the server.

| Area | minn (the real client) | app (the owner's client) |
|---|---|---|
| Buying and receiving | 61 purchase orders, 42 receipts, 42 vendor bills (11 paid) | Yes |
| Stock and transfers | 1,488 batches, 18 transfers received | 4 transfers |
| Till | 2 paid bills, both on 10 December; one till session open since | Bills, 7 refunds processed |
| Website orders, returns | None | Orders to handover, 9 returns closed |
| Production | None | 4 orders completed |
| HR and payroll | None | 6 payslips |
| Service, quality | None | 5 tickets, 4 non-conformance reports |
| Expenses, assets, bank statements, month close | None | None |
| Offline sales, serial numbers, e-invoice, card machine | None | None |

minn has created no business record since 10 December.

## What was wrong, and what was built

| Found | Built | Item |
|---|---|---|
| minn's two sales checks did not tie for eight nights. The gaps were the bills' offers (₹139.80) and round-off (₹0.20); every bill's ledger lines agree to the paisa | The checks count offers, round-off and any sales account a posting rule names | 575.2 |
| app's stock value has stood ₹0.17 above its ledger since 27 November, because an average cost is kept in whole paise | Each item keeps the paise its rounding moved, and the checks count them | 575.3 |
| 15,053 of app's 26,282 records are failed syncs of two marketplaces nobody connected | The schedule skips a channel with no credentials | 575.4 |
| Nobody was told of a check that does not tie, or of a printer that refuses its prints | Both are rows in **Control Panel › Needs action** | 575.5 |
| The maturity list was from October. Its limits named tracker items that are all closed | Every entry was checked again. A test now fails when a limit names a closed item | 575.6 |
| Nothing showed who uses what | The list has **Used by, 90 days**, counted from each client's finished records | 575.7 |

₹0.17 on app stays until someone posts a journal for it. The fix keeps the rounding from its
release on; it does not work out the past.

## How it was checked

- Each change has a test. The stock value test replays app's own receipts and gives app's ₹0.17.
- One month of one company was run on an empty local copy of today's build: buy, receive, move,
  sell, make, return, refund, web order, leave, payroll, expense, service, a month closed, a bank
  statement matched, a server killed in the middle of a command and a restore. Every books check
  tied to the ledger at the end and the trial balance balanced. No new fault was found.
- Not checked: production itself. The fixes are not released yet, so minn's two checks should tie
  on the first night after the release.

## What is left

**For the owner or a client**

| What | Why it matters |
|---|---|
| minn's till has been open since 10 December, with nothing entered since | The first real selling has stopped. Ask the store why |
| Print one sticker on minn's DP27 | The fix for its refused prints has been live since 8 December, but no sticker has been printed since (484.1) |
| Load one bank statement and close one month | Neither has been done by any client |
| Post ₹0.17 on app between 5280 Round-off and 1200 Inventory | Clears its last stock value difference |

**For someone outside**

| What | Item |
|---|---|
| An accountant checks past GSTR-1 files | 556.15 |
| Shopify approves access to customer data | 537.1 |
| An admin and an operator each work without coaching; an outside developer builds an add-on; load and restore are rehearsed live | 482.5-482.9 |

## When to call it mature

When a real client has, on its own, for one full month: sold every day, closed the till every day,
loaded a bank statement, closed the month with every nightly check tied, and needed no developer.
