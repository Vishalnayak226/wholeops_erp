---
title: Sell at the till
section: Easy Guide
order: 3
summary: Make a bill, take cash, card or UPI, take goods back, and count the drawer at night.
audience: everyone
last_verified: 2026-12-16
doc_id: DOC-EASY-SELLING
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
module: pos
task: Sell goods and close the day
prerequisites: None
screens: [pos, day-end, sales-history, offline-sales, returns, module:pos, module:sales]
---

# Sell at the till

The till is the screen where the cashier makes bills. POS means *point of
sale*: the place where the customer pays.

Think of three parts of a day: **open the till, sell, close the till.**

## Before you can sell

- The shop must be in the ERP, and the items must be in stock.
- You must open the till. This is called a **session**. It is your shift.

## Open the till

1. Open **POS → POS / Billing**.
2. Look at the store button at the top. Is it your shop? If not, click it and
   pick your shop.
3. Click **Open Session**.
4. Count the cash in the drawer, type the amount and confirm.

**You will see:** *Session open at* your shop. You do this once a shift, not
for every bill.

## Make a bill

![The till: the customer on top, the items below, the total on the right](../img/pos-sale.webp)

1. **Scan the item.** It goes on the bill. No scanner? Type part of the name
   and pick it from the list.
2. **Set how many.** Use **+** and **−** on the line.
3. **Ask for the mobile number.** Type it in **Mobile** and press **Enter**. A
   new customer? Type the name and save. No number? Click **Walk-in**.
4. **Look at the Total.** Offers come off by themselves. If the customer has a
   coupon, type it in **Coupon code**, under the items.
5. Click **Complete Sale**. The **Payment** step opens.
6. **Put in the money.** Cash, card or UPI. For cash, type what the customer
   gave you in **Cash received**. The ERP shows the **Change** to give back.
7. Click **Save bill**.
8. Print the receipt, give the goods, then click **New Sale (Reset)**.

**You will see:** the finished bill with its number. The till stops there on
purpose, so the next customer's items cannot go on this bill.

> **Example.** A T-shirt is ₹500. The customer gives a ₹2,000 note. You type 2000 in **Cash
> received**. The till shows Change 1,500. No maths in your head.

## Pay in two ways

The bill is ₹1,000. The customer has ₹400 cash and wants to pay the rest by
card. In the **Payment** step type 400 beside cash, then go to the card box. It
fills with 600 by itself. **Save bill** works when it says *Paid in full*.

## Give a discount

- **Offers** are made by the head office. The till gives them by itself.
- **Your own discount** goes in **Bill discount**. Choose **%** or **Rs**.
- A big discount needs a manager. The bill waits, and the till says so. Do
  **not** give the goods until the manager approves.

## Keep a bill for later

The customer runs to get another size and people are waiting? Click **More… →
Hold** and type a short note. The till is free for the next person. When they
come back, click **More… → Resume** and pick the bill.

## Take something back

1. Open the **Return** tab on the till.
2. Type or scan the **bill number**, or the customer's mobile number.
3. Choose how many come back, then raise the return.
4. A manager checks the goods and approves the money on **OMS → Returns**.

The customer gets back what they **really paid**, not the price on the tag.

**Swapping for another item?** Click **More… → Exchange**, type the old bill
number and choose what came back. Then scan the new item. The customer pays
only the difference.

## Money in and out of the drawer

Click **More… → Cash in / out**.

| Choose | When |
|---|---|
| **Paid In** | You put more change into the drawer |
| **Paid Out** | You pay a small cost, like tea or a courier |
| **Safe Drop** | You move extra cash to the safe |

Always record it. Then the cash matches at night.

## The internet stopped. Can I still sell?

Yes. The till keeps the bill and sends it when the internet is back. **Do not
make the bill again.** A manager checks these bills on **Offline Sales**.

## Close the till

1. Click **Close Session**.
2. Count the cash and type the amount. Type the card and UPI totals if it asks.
3. Look at the difference. If it is more than ₹50, the till asks why. Type the
   true reason. A manager checks it.
4. Going home? Open **POS → Day End**. It lists what your shop still has open,
   with a button for each that opens exactly that work. *All clear* means you
   are done.

> [!TIP]
> Cash missing? Count again before you type. Two notes stuck together is the
> usual reason.

## If the till says no

| It says | Do this |
|---|---|
| *Cash opening is required before billing* | Click **Open Session** first |
| *Not in stock here* | This shop has none. Check the size and the code |
| *Requires manager approval* | Wait. The manager opens **Approvals** |
| *Your till session is still open at this store* | Close the session before you change shop |

## Every screen in POS

| Screen | What it is for |
|---|---|
| **POS / Billing** | The till: sell, return and exchange |
| **Sales History** | Find any old bill, print it again or start a return |
| **Bulk Billing** | Make many bills from one Excel file |
| **Day End** | What your store still has open before it closes |
| **POS Profiles** | Each till's normal settings |
| **Offline Sales** | Check bills made without internet, then accept them |
| **Offline Sync Review** | Offline bills whose price or stock was different later |
| **Offline Queue Gaps** | Offline bills that went missing. Look into each one |
| **Progress** | How far a long job is, and how long it took |

## Check yourself

1. What must you do before the first bill? *Open a session.*
2. A customer pays ₹600 for a ₹450 bill. Who works out the change? *The till.*
3. The internet stops after you save a bill. Do you make it again? *No.*
