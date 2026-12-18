---
title: Online orders
section: Easy Guide
order: 5
summary: Follow a website order from pick to pack to the courier, and fix one that is stuck.
audience: everyone
last_verified: 2026-12-16
doc_id: DOC-EASY-ONLINE-ORDERS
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
module: oms
task: Send an online order
prerequisites: None
screens: [oms, module:oms]
---

# Online orders

OMS looks after orders that do not happen at the counter: from the website, a
marketplace like Amazon, a phone call or WhatsApp.

It works like ordering food. You order, the kitchen says yes, somebody packs
it, and a rider takes it to your door.

## The journey of an order

```steps
diagram: IN=Order comes in, OK=Accept, PICK=Pick, PACK=Pack, SHIP=Ship, DONE=Delivered
links: IN>OK, OK>PICK, PICK>PACK, PACK>SHIP, SHIP>DONE

## The order comes in
Website and marketplace orders arrive by themselves.
The ERP keeps the stock aside, so nobody else can sell it.
Tip: No stock or no address? The order waits on the On hold page.
show: IN

## Accept it
Open OMS › Pending Orders. Click Accept to say yes, or Reject with a reason.
Tip: Tick many orders and accept them together.
show: IN>OK, OK

## Pick it
Open OMS › Pick. Take each item from the shelf and scan it.
A wrong item is refused, so you cannot send the wrong size.
Tip: The list shows the item's name, colour and size.
show: OK>PICK, PICK

## Pack it
Open OMS › Pack. Scan each item into the box, then press Pack, bill and label.
That one press makes the bill and books the courier.
Tip: Put the bill in the box and the label on the box.
show: PICK>PACK, PACK

## Ship it
Open OMS › Make manifest to list the boxes for the courier.
When the van comes, press Hand over. Now the order is Shipped.
Tip: A manifest is the list the courier signs.
show: PACK>SHIP, SHIP

## It is delivered
Open OMS › On the way to see where each parcel is.
Tip: RTO means the parcel is coming back to you.
show: SHIP>DONE, DONE
```

## Do it all in one press

Many simple orders are waiting? You need not open each page.

1. Open **OMS → Pending Orders** and tick the orders.
2. Click **Process**. The ERP accepts, picks, packs and bills them. It books the
   courier and makes the labels too.
3. A bar shows how far it is. You can do other work meanwhile.
4. Click **Print all** for the bills and the labels.

One order cannot go? The others still go, and the ERP says why that one stopped.

## Take a phone order

1. Open **OMS → Orders** and click **+ New Order**.
2. Type the customer's name, phone and address. **Address line 1** and **PIN
   code** are a must.
3. Choose **Payment**: paid, not paid yet, or cash on delivery.
4. Click **+ Add item**, pick the item and type how many. Look at
   **Available**. A 0 means you have none.
5. Click **Create Order**.

![A new order typed in by hand](../img/oms-order-new.webp)

**You will see:** the order number. You already said yes by typing it, so it
goes straight to **Pick**.

## Find an order

A customer calls: *Where is my parcel?* Open **OMS → Orders** and type anything
you know in **Search**: the order number, phone number, name or tracking number.
Click **Open** to see the whole story of the order on one page.

## An item is missing when you pick

1. Look once more, also in the next bin.
2. Not there? Click **Short-pick** and choose a reason.
3. The whole job is not possible? Click **Reject** and say why. The ERP asks
   another shop that has the item.

Never pack a different item instead.

## The customer collects from the shop

Pick and pack it as usual. It then waits on **OMS → Store pickup**. The customer
tells you a 6-digit code. Click **Collected** and type it.

## The customer sends it back

1. Open **OMS → Returns**. The return may already be there.
2. Click **Approve**.
3. When the parcel arrives, receive it and look at the goods.
4. Click **Refund** to give the money back.

Good pieces go back on the shelf. Broken ones are kept apart.

## If it stops

| You see | Do this |
|---|---|
| Order is on **On hold** | Read the reason. No stock? Receive or move some |
| *No courier serves the PIN* | Check the PIN code, then book on **Ship** |
| *Packed - not booked* | Click **Finish** on **Pack** |
| Courier shows **Unconfirmed** | Do not book again. Click **Resolve** |

## Every screen in OMS

| Screen | What it is for |
|---|---|
| **Home** | What needs you today |
| **Orders** | Every order. Search, open or make one |
| **Pending Orders** | Say yes or no to new online orders |
| **On hold** | Orders that cannot move yet, and why |
| **Unsent answers** | Your yes or no did not reach the website. Try again |
| **Channels** | Each place you sell online, and if it is working |
| **Online selling** | Switch an item's online stock on or off |
| **Pick** | Take items from the shelf |
| **Pack** | Put them in a box and make the bill |
| **Ship** | Book a courier for a packed box |
| **Make manifest** | Make the courier's list of boxes |
| **Manifests** | Hand the boxes to the courier |
| **On the way** | Parcels travelling now |
| **Store pickup** | Orders the customer collects |
| **Returns** | Goods coming back, and refunds |
| **Settlements** | Money a marketplace paid you |
| **Settlement reconciliation** | Check that the marketplace paid the right amount |
| **Carrier claims** | Ask the courier to pay for a lost or broken parcel |
| **Freight invoices** | Check the courier's bill, parcel by parcel |
| **Progress** | How far a long job is, and how long it took |

## Check yourself

1. Which page shows new website orders? *Pending Orders.*
2. Which one button makes the bill and books the courier? *Pack, bill and
   label.*
3. You scan the wrong size while picking. What happens? *The ERP refuses it.*
