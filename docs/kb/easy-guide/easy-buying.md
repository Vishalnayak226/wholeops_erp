---
title: Buy and receive
section: Easy Guide
order: 6
summary: Order goods from a supplier, get a yes, count the box when it comes, and send bad goods back.
audience: everyone
last_verified: 2026-12-16
doc_id: DOC-EASY-BUYING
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
module: procurement
task: Buy and receive goods
prerequisites: None
screens: [purchase-orders, company-purchase-orders, company-buying, reorder, purchase-requisitions, rfq, grn, gate-entry, asn, purchase-returns, purchase-contracts, service-entry, purchase-jobs, product-photos, approvals, module:procurement, module:inbound]
---

# Buy and receive

This chapter is about getting goods into the business. The menu is
**Procurement**, which simply means *buying things for the business*.

## The journey of a purchase

1. **Ask** - somebody needs something (*purchase requisition*).
2. **Order** - you tell a vendor what you want (*purchase order*, PO).
3. **Approve** - a manager says yes to spending the money.
4. **Receive** - the box comes and you count it (*goods receipt*, GRN).
5. **Pay** - you pay the vendor's bill.

[How buying works](../getting-started/how-buying-works.md) plays this as a short picture story.

> **Example.** Your shop is low on red T-shirts. You order 10 from the maker at ₹200 each.
> Eight good ones and two torn ones arrive. You keep 8 and send back 2. You pay
> for 8, not 10. The ERP remembers all of it.

## Add a new vendor

1. Open **Procurement → Vendors** and click **New Vendor**.
2. Type the name, the **State** and the phone number.
3. Type the **GSTIN**, the vendor's tax number, if they have one.
4. Click **Save**.

The state matters. It decides which tax goes on the order.

## Order goods

![A new purchase order: the vendor at the top, the items below](../img/po-composer.webp)

1. Open **Procurement → Purchase Order** and click **+ New Purchase Order**.
2. Pick the **Vendor**. Your shop's address is already filled in.
3. Add each item: pick it, type the **Qty** and the **Purchase price**, then
   click **Add**.
4. Check the total at the bottom.
5. Click **Save and submit**. The ERP gives the order a number and sends it for
   approval. (**Create Draft** keeps it for later.)
6. When it is **Approved**, click **Send to Vendor**.

**You will see:** the order on the list as *Approved*. The stock has **not**
changed yet. An order is only a promise.

> [!TIP]
> Ordering the same as last time? Pick the vendor and click **Like last time**.
> Then change only what is different.

A red line means that item has no tax details. Fix the item first.

## Receive the box

Do this with the box open in front of you.

1. Open **Procurement → Goods Receipt** and click **+ New Goods Receipt**. Or
   click **Receive goods** on the order's row.
2. Pick the **Vendor**, then the order. Its items appear.
3. Count. Type the real number in **Received**.
4. Type the bill's **Invoice No**, **Invoice Date** and **Invoice Total**.
5. Click **Save receipt**. Nothing has entered stock yet, so a mistake is easy
   to fix.
6. **Verify:** check the number and the price again. Put broken pieces in
   **Damaged** and wrong ones in **Rejected**, with a reason. Click **Verify**.
7. **Check prices:** the ERP compares with last time. Is the price higher? Ask
   why.
8. **MRP:** type the price for the customer, then click **Save and post**.

**You will see:** the status *Posted*. Now the stock goes up. Everything
matches the order exactly? **Post all** does steps 6 to 8 in one press.

Then click **Print stickers** and stick one on each piece.

> [!WARNING]
> Never type 10 because the paper says 10. If you counted 8, type 8. A wrong
> number here makes every later number wrong.

## Send goods back

1. Open **Procurement → Purchase Return** and click **+ New Purchase Return**.
2. Pick the goods receipt they came on.
3. Type why, and how many go back.
4. Click **Save Return**, then **Post** on the list.

The stock goes down, and you owe the vendor less.

## Ask three vendors for a price

1. Open **Procurement → RFQ / Quotes** and click **+ New RFQ**.
2. Add the items and pick which vendors to ask.
3. Write each answer with **+ Record Quote**.
4. Click **Compare**. The ERP shows the cheapest one, with tax and transport.
5. Click **Award** on the best one. It becomes a purchase order.

## If it stops

| You see | Why | Do this |
|---|---|---|
| No order to pick on the receipt | It is not approved yet | Ask the manager to approve it |
| *The bill does not add up* | A number was typed wrong | Check the total and each price |
| Goods beyond the order | More came than you ordered | Choose **Keep** (needs a yes) or **Return to vendor** |
| The stock did not go up | The receipt is not posted | Open it and finish the steps |

## Every screen in Procurement

| Screen | What it is for |
|---|---|
| **Purchase Requisitions** | Ask for something to be bought |
| **Purchase Order** | Order goods from a vendor |
| **Re-order** | Buy again what you bought from a vendor before |
| **Contracts** | A price a vendor promised for a time |
| **Purchase to Store** | Start from a file and follow the goods up to the shop |
| **Service Entry** | Work a vendor did for you, like a repair |
| **Company buying Home** | What is waiting, and what each department spent |
| **Company items** | The list of things the business uses, not sells |
| **Company requisitions** | Ask for something the business will use |
| **Company use POs** | Buy things the business uses, like a laptop or a chair |
| **Company receipts** | What came in for the business |
| **Company re-order** | Buy the same company things again |
| **Company reports** | Spending, budgets and assets by department |
| **Product Photos** | Add photos to what you ordered |
| **ASN (Advance Shipment)** | The vendor says: your goods are on the way |
| **Goods Receipt** | Count what came and put it in stock |
| **Gate Entry** | Write down each truck at the gate |
| **Purchase Return** | Send goods back to a vendor |
| **Vendors** | Everyone you buy from |
| **RFQ / Quotes** | Ask many vendors for a price and compare |
| **Progress** | How far a long job is, and how long it took |

## Check yourself

1. You made an order for 10. Is the stock 10 more now? *No. Only after the
   receipt is posted.*
2. The paper says 10, you count 9. What do you type? *9.*
3. Two pieces are torn. Where do they go? *In Damaged, with a reason.*
