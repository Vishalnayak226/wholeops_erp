---
doc_id: DOC-PRODUCT-ONE-CLICK-FLOWS-REVIEW
title: One-click flows - engineering review, test record and outcome
type: record
status: in-review
owner: product-owner
approvers: [product-owner]
audience: [product, engineering, operations]
applies_to: docs/micro_checklist.md items 556.1-556.16
authority: historical
confidentiality: internal
last_verified: 2026-12-16
review_by: 2027-03-16
supersedes: none
superseded_by: none
---

# One-click flows: engineering review, test record and outcome (ask 556, 2026-12-16)

The need is in the [business requirements](one-click-flows-brd-2026-12-16.md), the design in the
[product requirements](one-click-flows-prd-2026-12-16.md). This paper says what was found when it
was reviewed and tested, and what happened in the end.

## Verdict

**Go.** Every journey in the business requirements works on the screens and the books agree at the
end. Three things are the owner's: the SFTP module (556.13), the GST setting on price lists (556.16)
and checking past GSTR-1 files (below).

## What was asked and what happened

| The owner's scene | What happened |
|---|---|
| Website and marketplace orders, one or 20, in two clicks | Built: **Process** on Pending Orders and on Pick |
| Invoice and label in one click, a manifest per courier in one | Built: **Print all**, **Manifest all** |
| The bill goes back to the website and the marketplace | Was there; nothing added |
| Till bill, ledger, stock, points and customer record together | Was there; checked by the books test |
| A joiner is entered once | Built: **New joiner** makes the employee and the login |
| Stationery posts itself; packing material comes off by category | Was there; nothing added |
| Make, finish and bill the customer in one click | Built: **Make and bill** |
| The ERP says what is left at the end of the day | Built: **Day End** |
| 10 properties become 50 to 100 by rules in plain words | Built: **Value Rules**, with help, live result, progress bar and Undo |
| Change tags, title, description or MRP on 20,000 items | Built: the same rules |
| Receive, transfer and sell only what that location has | Was there; loads the free quantity by document number |
| 36 pieces, 1 ordered: 35 can go | Built for every way out, with a setting for moves and one for sales |
| "When this happens, do that" in every module | Built: **Workflows**, with nine ready-made ones |
| Send by web address, mail or SFTP | Web address and mail built. SFTP is written and waits for a yes |
| Discount, shipping, packing, COD charge, paid in part, tax in or out | Built on the order; every case in the books test |
| Reset on every screen | Was there; pressed on ten screens in both passes. It now clears a list's search too |

## Found while testing, and fixed

| # | Found | Was it in use before? | Fix |
|---|---|---|---|
| 1 | The GSTR-1 file put an online order delivered to another state under CGST and SGST. The bill itself charged IGST correctly | Yes | One rule for the state a bill was taxed for; the return, e-invoice, e-way bill, reports and print all use it |
| 2 | A combined bill grouped by state was always filed as another state | Yes | Same rule |
| 3 | Shipping on a bill with 3% and 5% goods was taxed at 3.99%, which is not a GST rate, so an e-invoice with it would be refused | Yes | Charges take the highest rate on the bill |
| 4 | A bill typed without an order showed the store's state and no customer GSTIN in the GST reports | Yes | Reports read the bill first |
| 5 | Process booked the courier with the order's number in place of its id, so the label had no name, address or amount | No, new code | Fixed; the test now reads the label and the courier's request |
| 6 | The COD label asked for the whole bill when part was already paid | No, new code | Label and courier share one amount |
| 7 | An order had no place for a discount, packing or COD charge | Yes | 556.14 |
| 8 | A workflow's signing key could be read on the general record page | No, new code | Hidden from everyone |
| 9 | Orders typed by staff go straight to Pick, where Process was missing | No, new code | Process is on both |
| 10 | The New Sales Invoice page filled the rate with the sale price, which has GST in it, and then added GST again | Yes | The rate is filled with the GST taken out; Make and bill does the same |
| 11 | Day End said "All clear" while an order waited to be accepted, and named some orders by an internal id | No, new code | A first line, **Orders to accept**; orders show their number |
| 12 | A rule refused `contains(name, "ring")`, the way a spreadsheet writes it | No, new code | Both ways of writing it work |
| 13 | A workflow's task, and a value a rule wrote by itself, were refused by the database of the first client, where every record must belong to a user | No, new code | They belong to the system user; the audit log names the workflow or the rule. The tests now use the stricter database |
| 14 | A rule for the SEO title failed on an item with no website text yet | No, new code | The item keeps the name its page shows now as its title |
| 15 | Reset kept the words typed in a record list's search | Yes | Reset clears them |
| 16 | The workflow log showed a database message | No, new code | Plain words; the full error stays on the job |

**Past GSTR-1 files.** Faults 1 and 2 were in the file, not in the bills or the ledger, and the page
already said the file did not agree with the GST Return Summary. After the release, download the
file again for any month that had other-state online orders and compare it with what was filed. Your
CA decides whether a month needs an amendment.

**Invoices typed on the New Sales Invoice page.** Fault 10 touched only a line whose rate was left as
filled from the item. A rate that was typed, or came from a customer's price list, was not changed.

**One decision left.** The till, the store app and Shopify read a price-list rate with GST inside;
the Sales Invoice page adds GST on top of it. Item 556.16 proposes a Yes/No on the price list.

## Engineering review

| Concern | What was checked | Result |
|---|---|---|
| Money | One test buys, pays the vendor, sells four online orders with every charge, sells at the till, and makes goods to a customer's order; then it ties the bills, ledger, stock value and GSTR-1 | All agree |
| Pressing twice | Process, Make and bill, rules, workflows and new joiner are each run twice in tests | Nothing is billed, posted or sent twice |
| Two people at once | Stock rows are locked; jobs are claimed one at a time for each client | Safe |
| Speed | 20,003 items, measured: a simple rule 9 s, a title 77 s, an MRP with its price history 3 min 4 s, Undo 3 min 5 s | With a bar, while people work |
| Load | The change reader looks once a minute, by index, and only for a client that has a rule or workflow on | Nothing for the rest |
| Rule language | Own reader; no files, no network, one item at a time, limits on length and depth | Safe |
| Outside calls | Private addresses refused, every call signed, tried again with the same number | Safe |
| Permissions | Every new route has its right; general saves cannot change a workflow, its task or a rule | Safe |
| Data | Three migrations, new tables and columns only. No client record changes at release | Safe |
| Dependencies | None added. SFTP needs one; see 556.13 | Waits for the owner |
| Going back | Each part is a button or a setting | Off returns to today's steps |

Left as it is, on purpose: input GST is taken when the vendor bill is paid, as before this work. If
your CA wants it on the bill date, that is a separate change to the purchase ledger.

## Test record

| Round | What ran | Result |
|---|---|---|
| This work's own tests | 40 tests | Pass |
| Neighbours | Billing, e-invoice, e-way bill, GSTR-1, credit note, courier, label, print and report tests | Pass |
| Guard tests and ready check | Names, layout, rights, help, sensitive fields, every test that reads a changed file | Green |
| First pass through the screens | 2026-12-16, 13:47: 15 steps, 44 checks, 21 orders, on a scratch copy | Every check passed |
| Second pass | 2026-12-16, 14:09: the same on new data | Every check passed |

Three earlier runs the same day found faults 10 to 16; each was fixed before the first pass above.

### Clicks, counted on the screen

| Journey | Before | Now |
|---|---|---|
| 20 orders, from new to labelled | about 150 | 2 (21 orders, 6 seconds) |
| 1 order, from new to labelled | about 9 | 2 |
| Manifests for the day | 2 for each courier and store | 1 |
| Make, finish and bill a customer's order | 4, on three screens | 2, on one |
| New employee with a login | 2 screens | 1 form, 2 clicks |
| Close the day at a store | 6 screens | 1 page |
| Fill a web property on every item | not possible | 2 |
| Turn on a ready-made workflow | not possible | 1 |

Before: counted in the screens of 0.47.0 after the list is open. Scans and typed values are not counted.
Make and bill was planned as one click; the second shows the bill and confirms it.

## After this review (2026-12-17)

The owner said yes to the SFTP module and to the GST setting. Both are built: workflows send files by
SFTP and publish items to a channel (556.13, 556.17), and a price list says whether its rates include
GST (556.16). Ask 562 then counted the clicks of the other modules and gave HR, warehouse, expenses,
assets and quality their whole-list presses. The GSTR-1 check (556.15) stays with the owner.
