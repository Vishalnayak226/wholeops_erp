---
title: Start here
section: Easy Guide
order: 1
summary: What the ERP is, one T-shirt from buying to selling, ten words to know, and which chapter to read.
audience: everyone
last_verified: 2026-12-16
doc_id: DOC-EASY-START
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
module: core
task: Understand what the ERP does
prerequisites: None
screens: [home]
---

# Start here

This book teaches you the whole ERP in easy words. You do not need to know
computers, shops or accounts. If you can use a phone, you can use this.

## What is an ERP?

Think of one big notebook that the whole business shares.

The cashier sells a T-shirt. At that moment the notebook changes by itself: one
T-shirt less on the shelf, and ₹500 more in the cash drawer. The store keeper,
the boss and the accountant all see the new numbers at once. Nobody writes them
a second time.

That is all an ERP is: **one notebook, always up to date**.

## The story of one T-shirt

In this book we follow a small clothes business. It has two shops, one
warehouse and one website. Here is the life of one red T-shirt.

```steps
diagram: BUY=Buy, GET=Receive, SHELF=Stock, SELL=Sell, MONEY=Money, REPORT=Reports
links: BUY>GET, GET>SHELF, SHELF>SELL, SELL>MONEY, MONEY>REPORT

## Buy it
The buyer orders 10 red T-shirts from a supplier at ₹200 each.
The order is called a purchase order, or PO.
Tip: An order is only a promise. The shelf is still empty.
show: BUY

## Receive it
The box arrives. The store keeper opens it, counts 10, and records what came.
This is called a goods receipt, or GRN.
Tip: Always count what is in the box, not what the paper says.
show: BUY>GET, GET

## Put it in stock
The store keeper posts the receipt. Now the ERP says: 10 red T-shirts in stock.
Each piece gets a sticker with a barcode.
Tip: Stock goes up only when the receipt is posted.
show: GET>SHELF, SHELF

## Sell it
A customer likes the T-shirt. The cashier scans the sticker and takes ₹500.
The ERP makes the bill.
Tip: The ERP already knows the price and the tax.
show: SHELF>SELL, SELL

## Count the money
The ERP writes the sale in the accounts by itself.
Later the business pays the supplier ₹2,000 for the 10 T-shirts.
Tip: What you sold it for, less what it cost you, is your profit.
show: SELL>MONEY, MONEY

## Look at the results
The boss opens a report: what sold, what is left, how much we earned.
Tip: Every number in a report comes from work somebody really did.
show: MONEY>REPORT, REPORT
```

Every chapter in this book is one part of this story.

## Ten words to know first

| Word | What it means | Example |
|---|---|---|
| **Item** | A thing you buy or sell | Red T-shirt, size M |
| **SKU** | The item's own code. No two items share one | I00001 |
| **Vendor** | A supplier: who you buy from | The T-shirt maker |
| **Customer** | Who buys from you | Ravi, who came to the shop |
| **Location** | A shop, a warehouse or an office | Main Shop |
| **Stock** | How many you have | 10 pieces |
| **Document** | A record of something that happened | A bill, an order |
| **Draft** | Saved, but not final yet | Like a letter you have not posted |
| **Post** | Make it final. Stock or money changes now | Like dropping the letter in the box |
| **Approve** | A second person checks and says yes | Like a parent signing a form |

## Which chapter do I need?

| I want to... | Read |
|---|---|
| Sign in and find a screen | [Find your way](easy-screens.md) |
| Sell in the shop | [Sell at the till](easy-selling.md) |
| Look after customers and points | [Customers and points](easy-customers.md) |
| Send website orders | [Online orders](easy-online-orders.md) |
| Order goods and receive them | [Buy and receive](easy-buying.md) |
| Count, move or fix stock | [Look after stock](easy-stock.md) |
| Work in the warehouse | [The warehouse](easy-warehouse.md) |
| Add items, photos and prices | [Items, photos and prices](easy-products.md) |
| Print stickers and papers | [Stickers and printing](easy-printing.md) |
| Make goods in a workshop | [Make goods](easy-making.md) |
| Do bills, payments and accounts | [Money](easy-money.md) |
| Mark attendance, leave and pay | [People and pay](easy-people.md) |
| See numbers and answers | [Reports and answers](easy-reports.md) |
| Set up the business | [Settings](easy-settings.md) |
| Fix a problem | [When something goes wrong](easy-problems.md) |

## Three rules that keep you safe

1. **Read the message first.** When a box opens, read it. It tells you what
   happened and what to do next.
2. **Not sure? Save a draft.** Most work is saved as a draft first. A draft
   changes no stock and no money.
3. **Keep your password secret.** The ERP writes your name beside everything
   you do. If a friend uses your login, it looks like you did it.

## How to read a chapter

Each chapter tells you what the part is for, then shows each job step by step.
Words in **bold** are the real words on the screen. An arrow shows the way in
the menu: **POS → POS / Billing** means open **POS**, then **POS / Billing**.
At the end of most chapters a table explains every screen in one line.

> [!NOTE]
> You may not see every screen in this book. The ERP shows only what your job
> needs. If something is missing, ask your admin. Nothing is broken.
