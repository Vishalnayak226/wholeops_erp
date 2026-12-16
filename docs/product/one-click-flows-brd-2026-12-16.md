---
doc_id: DOC-PRODUCT-ONE-CLICK-FLOWS-BRD
title: One-click flows - business requirements
type: reference
status: in-review
owner: product-owner
approvers: [product-owner]
audience: [product, engineering, operations]
applies_to: docs/micro_checklist.md items 556.1-556.12
authority: proposed-design
confidentiality: internal
last_verified: 2026-12-16
review_by: 2027-03-16
supersedes: none
superseded_by: none
---

# One-click flows: business requirements (ask 556, 2026-12-16)

## The need

The owner's words: *"lets make it simple and working ... order will be process seamlessly two three
clicks ... all 20 order can be processed in two click ... EOD, erp is helping them to save, not a
process to remember ... I want no human required if this erp is used."*

The ERP already does nearly every step of a retail business. The problem is the joins. A person
still carries a document from one step to the next, and has to remember which step comes next. This
paper lists each journey, what it costs today in clicks, and what it must cost.

## Who it is for

| Person | What they want from the day |
|---|---|
| Order desk | Clear the morning's online orders before the courier comes |
| Cashier | Scan, take money, next customer |
| Store manager | Close the day knowing nothing is left open |
| Catalogue manager | Fill 50 to 100 web properties from the 10 the ERP holds, and send them out |
| Buyer and storekeeper | Goods from vendor to shelf without typing the same list twice |
| Production planner | Make a customer's order and bill it |
| HR | One form for a new joiner |
| Accountant | Entries already posted and tied; only exceptions to look at |
| Owner | Fewer people needed for the same sales |

## Journeys: today and target

Clicks are counted in the code of the screens as of 0.47.0, after the list is open. Scans and
typing a new value are not counted.

| Journey | Today | Target | Gap |
|---|---|---|---|
| 1 online order, accept to label | about 9 (Accept, Pick, each line, Go to Pack, each line, Pack-bill-label, print bill, print label) | 2 | One button |
| 20 online orders, accept to labels | about 150 | 2 | Only Accept works in bulk |
| Manifests for the day, every courier | 2 per courier and store | 1 | One button |
| Till sale with ledger, stock, points and CRM | 2 (Pay, Save) | 2 | None: all posted inside the sale |
| Purchase, received and billed | 3 | 3 | None: Quick receive exists (ask 94) |
| Send received goods on, by GRN, ST or TO number | 2 (Load items, Create) | 2 | None: loads only the free quantity at that store (asks 432, 507) |
| Stationery or any expense bill | 1 save | 1 | None: posts by account (ask 72 onward) |
| Packing material used on a sale | 0 | 0 | None: rules by item, category or type (ask 72) |
| Production order, make and bill the customer | 4, on three screens | 1 | Not joined; the order has no customer |
| New joiner, with login, role and store | 2 screens | 1 | Not joined |
| Derive web properties for 20,000 items | Not possible; bulk edit stops at 100 | 2, with a progress bar | No rule language |
| New MRP reaches the website | 0 | 0 | None: changed prices go by themselves |
| Send certified products to a channel, file or mailbox | Manual, or by date only | 0 after setup | No "when this happens" |
| Know what is left before closing the day | Open six screens | 1 | No such page |

## Business rules

**BR1. One press does the whole job.** It never skips a check: stock, credit, approval, period
lock and permission rules all still apply. An order that fails one of them is left where it
stopped, named with its reason, and the rest go on.

**BR2. A press can be repeated.** Pressing twice, or after a power cut, never bills, books or posts
twice.

**BR3. Stock promised to an order is not available to anybody else** unless the business says
so. Both are normal practice, so each place is a setting:

| Case | Standard practice | Setting |
|---|---|---|
| 36 pieces, 1 ordered online; someone moves 36 to another location | Move 35, keep 1 | Moves: *Keep for orders* (default) or *Take it* |
| The same, but a walk-in customer wants the last piece | Keep it for the order | Till: *Keep for orders* (default) or *Sell it* |
| The same, transferred to another store, sent on a challan, issued or returned to the vendor | Send 35 | Follows the Moves setting |
| *Take it* or *Sell it* is on and the order loses its piece | Another store ships it. If no store has it, the order waits for stock and shows in the exceptions list | Automatic |
| The till was offline and the piece is already gone | The sale stands; the order moves as above | Automatic |
| A count, hold or damage leaves less than was promised | The order moves as above | Automatic |
| Two customers order the last piece at the same moment | The first gets it; the second waits for stock | Built (row lock) |
| Only Main is sold online | Other locations are never sent to a channel | Built (ask 106) |

**BR4. A rule is written by the business, not by a programmer.** It reads like a spreadsheet
formula, shows its result on real items while it is being typed, and can never run code on the
server. A value typed by a person is never overwritten unless the rule says so.

**BR5. The ERP says what comes next.** Every module offers ready-made workflows to switch on.
The day's leftovers are on one page, each with the button that finishes it.

**BR6. Bills follow GST law.** For a line: gross, less line discount, less its share of the bill
discount = taxable value; tax on that at the item's rate, central and state or integrated by place
of supply. Shipping, packing and COD charges made with the goods take the rate of the goods
(composite supply), and the highest rate when the goods differ. An advance is not a discount: it is adjusted against the amount payable after
tax. A price that includes tax is worked backwards to the same taxable value.

## Out of scope

- Live keys for couriers, marketplaces and payment companies: the owner holds those accounts.
- Approvals that a client has switched on. They stay; this work only stops adding new ones.
- Any new module.

## How we will know it worked

1. 20 orders go from Pending to labels in 2 clicks, with the ledger tied.
2. A rule fills a property on 20,000 items with a bar on screen.
3. The reserved piece survives every stock-out path, and with the other setting the order is moved.
4. Every journey above is walked twice, on a scratch copy, with the books balanced after each pass.
