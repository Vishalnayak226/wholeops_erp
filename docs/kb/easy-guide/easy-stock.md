---
title: Look after stock
section: Easy Guide
order: 7
summary: See how many you have, send goods to another shop, count the shelf and fix a wrong number.
audience: everyone
last_verified: 2026-12-16
doc_id: DOC-EASY-STOCK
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
verification_scope: menu and button names checked against the screen source on 2026-12-16 (ask 558); business acceptance pending
topic_type: tutorial
module: inventory
task: Look after stock
prerequisites: None
screens: [inventory, transfers, stock-requests, stock-moves, stock-locations, inventory-planning, module:inventory]
---

# Look after stock

Stock means the goods you have. The **Inventory** menu answers two questions
all day: **how many** and **where**.

## Two numbers you must know

| Number | Meaning |
|---|---|
| **On hand** | Every piece in the building |
| **Available** | Pieces you may sell now |

You have 10 T-shirts. Two are kept for an online order. One is torn. On hand is
10. Available is 7. **Promise a customer only what is available.**

## See how many you have

1. Open **Inventory → Stock on Hand**.
2. Type the item's name or code in the search box.
3. Read the numbers for each shop.

Want to know *why* a number changed? Open **Inventory → Inventory Ledger**. It
shows every in and out, like a bank passbook for goods.

## Send stock to another shop

```steps
diagram: MAKE=Make, YES=Approve, SEND=Dispatch, ROAD=On the road, GET=Receive
links: MAKE>YES, YES>SEND, SEND>ROAD, ROAD>GET

## Make the transfer
Open Inventory › Stock Movement and press + New Transfer.
Pick the From shop and the To shop, add the items, then press Create Transfer.
show: MAKE

## Get a yes
Press Send for approval. A manager checks and approves it.
Tip: Your business may allow small transfers without this step.
show: MAKE>YES, YES

## Dispatch it
Pack the goods and press Dispatch when they leave.
The stock leaves the first shop.
show: YES>SEND, SEND

## On the road
The goods now belong to nobody's shelf. The ERP calls this in transit.
Tip: No shop can sell goods that are in transit.
show: SEND>ROAD, ROAD

## Receive it
The other shop counts the box and presses Receive.
Type how many are good, damaged or lost. The stock goes up there.
show: ROAD>GET, GET
```

![A new transfer: from, to and the items](../img/transfer-new.webp)

## Ask another shop for stock

You have none, but the other shop has five.

1. Open **Inventory → Stock Requests** and click **New Request**.
2. Pick a reason, then add the item and how many.
3. Click **Find sources**. The ERP shows which shops have some to spare.
4. Click **Send Request**. The other shop sees it on **Requests to Fulfil**.

## Fix a wrong number

The ERP says 10, the shelf has 9. Search first: behind the shelf, in the
trial room, in another size's pile. Still 9?

1. Open **Inventory → Stock Adjustment** and click **+ New Stock Adjustment**.
2. Pick the shop and the kind of loss.
3. Add the item. In **Change** type **-1** for one less, or **1** for one more.
4. Pick a **Reason** and click **Save adjustment**.

A big change may wait for a manager. Never fix a number by making a fake sale.

## Damaged goods

Every shop has a few places for its stock. **Main** is for goods on sale.
**Damage** and **QC Hold** are for goods nobody should sell.

1. Open **Inventory → Move Stock** and click **+ New Move**.
2. Pick the item and how many.
3. Set **From** to *Main* and **To** to *Damage*.
4. Give the reason and click **Move Stock**.

## Goods that leave without a sale

- **For your own use**, such as bags, pens or a laptop for staff: **Inventory → Material Issue**.
- **For a repair, an exhibition or a sample:** **Inventory → Delivery
  Challans**. A challan is the paper that travels with the goods.

## Let the ERP tell you what to send

Open **Inventory → Planning**. The ERP looks at what each shop sells and says
what it needs. You check its ideas on **Planning Proposals** and approve the
good ones.

## Every screen in Inventory

| Screen | What it is for |
|---|---|
| **Home** | Stock in one look |
| **Stock on Hand** | How many of each item, in each shop |
| **Inventory Ledger** | Every in and out, with the reason |
| **Stock Movement** | Send goods from one shop to another |
| **Allocation** | Share goods between many shops with one Excel sheet |
| **Stock Requests** | Ask another shop for goods |
| **Requests to Fulfil** | What other shops asked from you |
| **Planning** | What each shop needs |
| **Planning Proposals** | The ERP's ideas, waiting for your yes |
| **Planning Runs** | Each time the plan was worked out |
| **Planning Readiness** | Items that cannot be planned yet, and why |
| **Planning Policies** | The rules for planning, such as the lowest stock |
| **Planning Events** | Busy days, like a festival |
| **Forecast Overrides** | Your own guess, when you know better |
| **Stock Adjustment** | Fix a wrong number |
| **MRP Change** | Change the highest price printed on an item, from a date |
| **Material Issue** | Goods used by your own staff |
| **Delivery Challans** | Goods that go out without a sale |
| **Move Stock** | Move goods between places inside one shop |
| **Stock Locations** | The places in a shop: Main, Damage, QC Hold |
| **Locations by Store** | Which places each shop uses |
| **Locations by Transaction** | Where new goods land first |
| **Sticker Printing** | Print barcode stickers |
| **Progress** | How far a long job is, and how long it took |

## Check yourself

1. On hand is 10, Available is 7. How many may you sell? *7.*
2. Goods are on the road. Who can sell them? *Nobody, until they are received.*
3. The shelf has one less than the ERP. What do you do first? *Search for it.*
