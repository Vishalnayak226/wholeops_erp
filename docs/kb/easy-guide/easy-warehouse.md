---
title: The warehouse
section: Easy Guide
order: 8
summary: Shelves, scanners, picking, packing and lorries: how goods move inside a big warehouse.
audience: everyone
last_verified: 2026-12-16
doc_id: DOC-EASY-WAREHOUSE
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
module: wms
task: Work in the warehouse
prerequisites: None
screens: [warehouse-cockpit, putaway, wave-picking, cycle-count, rf-receiving, rf-traceability, appointment-calendar, yard-board, place-hold, sortation, loading-dock, module:wms]
---

# The warehouse

A warehouse is like a huge library, but for goods. In a library every book has
a place. In a warehouse every item has a **bin**: a shelf spot with its own
label. The **WMS** menu helps you put goods in bins and find them fast.

A small shop may not need this chapter at all.

## Words to know

| Word | Meaning |
|---|---|
| **Bin** | One labelled spot on a shelf, like A-01-03 |
| **Putaway** | Putting new goods into a bin |
| **Pick** | Taking goods out for an order |
| **Wave** | Many orders picked in one walk |
| **Dock door** | The door where trucks load and unload |
| **LPN** | A number on a box or pallet, so one scan means everything in it |
| **Hold** | Stop. Do not sell or move this |

## Goods come in

1. **The truck has a time.** Open **WMS → Appointment Calendar** and click
   **+ New Appointment**: pick the door, the day and the time.
2. **The truck arrives.** On **WMS → Yard Board** click **+ Check In Trailer**,
   then **Assign to Door**.
3. **Count the goods.** Receive them on **Procurement → Goods Receipt**, or scan
   them on **WMS → RF Receiving** and click **Post Receipt**.
4. **Put them in a bin.** Open **WMS → Putaway**. Pick the item, type how many
   and click **Suggest Bin**. Carry the goods there, then click **Put Away**.

> [!TIP]
> Put away at once. Goods on the floor are in the ERP, but no picker can find
> them.

## Goods go out

1. Open **WMS → Wave / Batch Picking**. Tick the orders and put them in **A new
   wave**.
2. Click **Release**.
3. The picker opens **WMS → Mobile Picking** on a phone. It shows the first bin,
   the item and how many.
4. Take the goods, then press **Confirm & Next**. The list follows the shortest
   walk.
5. When all is picked, pack the boxes.
6. Open **WMS → Loading**, scan each box into the truck and click **Complete
   Load**.

> **Example.** Ten orders all need a red T-shirt. Without a wave you walk to that bin ten
> times. With a wave you walk once and take ten.

## Move goods to a better bin

Open **WMS → Location Movement** and click **+ New Movement**. Pick the place,
click **Move** beside the item, type how many, pick the new bin, then click
**Move Stock**.

Is the bin near the packing table nearly empty? Open **WMS → Bin
Replenishment**, click **Get Suggestions**, then **Replenish**.

## Count a little every day

You do not close the warehouse for a week to count. You count a few bins a day.
This is a **cycle count**.

![The cycle count screen](../img/cycle-count.webp)

1. Open **WMS → ABC count plan**, pick the place and click **Get Plan**. It says
   what to count today.
2. Count the bin. Do not look at the ERP's number first.
3. Type your number on **WMS → Count lines**.
4. Open **WMS → Cycle Count**, type the **Count Session** and click **Reconcile
   Session**.
5. A difference? Count again, then give the reason.

## Something is wrong with the goods

Wet, broken, or maybe fake? Open **WMS → Place Hold**. Fill in the hold code, the
item, the place, how many and why, then click **Place Hold**. Nobody can sell it
now. To free it, ask with a **Hold Release Request** and a manager decides.

## Every screen in WMS

| Screen | What it is for |
|---|---|
| **Home** | All the work on the floor now |
| **Labour plan** | How many people you need today |
| **Labour standards** | How long each kind of job should take |
| **Warehouse Billing** | Bill a company whose goods you store |
| **Appointment Calendar** | Which truck comes to which door, and when |
| **Dock Doors** | The list of doors |
| **Yard Board** | Trucks waiting outside |
| **Trailers** | The list of trailers |
| **RF Receiving** | Receive goods by scanning |
| **Putaway** | Put new goods into bins |
| **Cross-Dock Plans** | Goods that come in and go straight out |
| **Bin** | The list of bins |
| **Bin Conditions** | Mark goods in a bin good, damaged or under check |
| **Bin Generator** | Make many bins at once and print their labels |
| **LPN / Cartons / Pallets** | Say which box holds which goods |
| **Look up an LPN** | See what is inside a box without opening it |
| **Bin Replenishment** | Refill the bins pickers use most |
| **Location Movement** | Move goods from bin to bin |
| **Cycle Count** | Compare your count with the ERP |
| **ABC count plan** | What to count today. Costly goods come more often |
| **Count lines** | Type what you counted |
| **RF Lot & Serial** | Scan goods that have a batch or serial number |
| **Holds** | Everything that is stopped |
| **Place Hold** | Stop some goods |
| **Hold Release Requests** | Ask to free stopped goods |
| **Waves** | The list of waves |
| **Wave / Batch Picking** | Put many orders in one walk |
| **Mobile Picking** | Pick with a phone |
| **Sortation / Put-Wall** | Sort picked goods into one slot for each order |
| **Loading** | Scan boxes into a truck |

## Check yourself

1. What is a bin? *One labelled spot on a shelf.*
2. Why use a wave? *One walk for many orders.*
3. Goods look fake. What do you do? *Place a hold.*
