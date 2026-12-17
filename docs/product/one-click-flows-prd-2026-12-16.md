---
doc_id: DOC-PRODUCT-ONE-CLICK-FLOWS-PRD
title: One-click flows - product requirements
type: reference
status: in-review
owner: product-owner
approvers: [product-owner]
audience: [product, engineering]
applies_to: docs/micro_checklist.md items 556.1-556.12
authority: proposed-design
confidentiality: internal
last_verified: 2026-12-16
review_by: 2027-03-16
supersedes: none
superseded_by: none
---

# One-click flows: product requirements (ask 556, 2026-12-16)

The need, the journeys and the business rules are in the
[business requirements](one-click-flows-brd-2026-12-16.md). This paper says what is built, in which
order, and how each part is accepted. What was found and what happened in the end is in the
[engineering review](one-click-flows-review-2026-12-16.md).

## Decisions

Each was taken as recommended, because the owner asked for planning and building in one go. Each is
a setting or a small change to reverse.

| # | Question | Taken | Why |
|---|---|---|---|
| D1 | Does one press skip the picking scan? | Yes, for **Process** only. The scan pages stay. | The scan protects a big warehouse; a shop with 20 orders has them in hand. A WMS location still goes by wave. |
| D2 | Is a reserved piece ever given to someone else? | No by default; two settings allow it | Standard omnichannel practice is to keep the promise |
| D3 | Which language for rules? | Our own small formula language, read like Excel and SQL | Python or JavaScript on the server can run anything; a library breaks the no-dependency rule. A formula can only read the item and return a value. |
| D4 | Who wins, a typed value or a rule? | The typed value, unless the rule says *Replace* | People trust a rule that does not undo their work |
| D5 | How does a workflow know something happened? | It reads what changed since it last looked, every minute | One place catches every route into the ERP: screens, imports, channels, the API |
| D6 | SFTP | Written and set aside (556.13). Email and web address are in. | While building it showed that it needs one more module of the Go team, `golang.org/x/sys`. A new dependency is the owner's decision. **Decided 2026-12-17: yes.** Built, with the action *Publish to a channel* (556.17). |
| D7 | Do ready-made workflows start on? | No. They are listed, one press switches one on | Nothing is sent out of a client's ERP without someone asking |

## What is built, in order

### Phase 1 - Orders out of the door (556.2, 556.3)

**Process** on Pending Orders and on Pick, for the ticked orders (an order typed by staff, or accepted
by itself, starts on Pick). For each order it accepts, picks, packs, makes the
bill, makes the package, books the courier and makes the label. It runs in the background with the
bar in the top bar; the result lists the orders done and those left with their reason. **Print all**
prints every bill and label in one go.

**Manifest all** on Make manifest makes one manifest for each courier and store that has booked,
labelled parcels.

*Accepted when:* 20 orders go from Pending to labels in 2 clicks; a second press changes nothing;
one order short of stock stops alone, with its reason; stock and ledger tie.

### Phase 2 - A promise is kept (556.4)

One rule at the place every stock-out already passes. Two settings: *Till and reserved stock* and
*Moves and reserved stock*, each *Keep for orders* or *Take it*. A move that asks for more than is
free offers the free quantity in one press. Where stock falls below what was promised, for any
reason, the newest order moves to another store, or waits for stock.

*Accepted when:* the 36-and-1 case passes on move, transfer, challan, issue, vendor return and
till, in both settings; the order that lost its piece is re-routed or waiting, never lost.

### Phase 3 - Rules anyone can write (556.5)

**PIM › Value rules.** Each rule fills one property of the item, for the items that match.

```
IF category = "Rings" AND weight > 5 THEN "Statement" ELSE "Everyday"
title(brand & " " & item_name) & " - " & colour
round(mrp * 0.9, -1)
```

The editor lists the properties and functions to press, checks as you type, says in plain words
what is wrong and where, and shows the result on real items before saving. **Run** fills every
matching item, 20,000 or more, with the progress bar. A saved rule also runs when an item is
created or changed. A value typed by a person stays.

*Accepted when:* 20,000 items are filled in one run; a typed value stays; a wrong rule cannot be
saved; a rule cannot loop, read another client or run longer than its limits.

### Phase 4 - What happens next, by itself (556.6)

**Workflows**, one list for every module: *When* (a record reaches a status, or a time), *If* (the
same rule language), *Do* (send the records as a file, tell someone, make a task), *Using* (email,
a web address, or in the ERP), *With* (an export template, a message). Ready-made ones are suggested
for each module the client uses, each switched on with one press. Every run is logged with what was
sent and can be retried.

Example from the request: *When* an item reaches **Certified**, *If* its group is **Diwali**, *Do*
email the file **Myntra listing**, or post it to a web address. (By **SFTP** once D6 is agreed.)

*Accepted when:* each ready-made workflow runs on a scratch copy; a record is never sent twice for
the same change; a failed send is retried and shown.

### Phase 5 - Make and bill, joiner, day end (556.7, 556.8, 556.9)

- **Make and bill:** a production order can name its customer; one press issues the material,
  receives the goods and makes the customer's invoice.
- **New joiner:** one form saves the employee, and makes the login with the role and store when
  asked.
- **Day end:** one page per store with what is still open today, each line with the button that
  opens it. *All clear* when there is nothing.

### Found on the way - an order's own charges (556.14)

A new order had nowhere to write its packing charge, its COD charge or a discount on the whole
order, though a bill could carry all of them. They are now typed under the items. The discount comes
off the lines before tax; the charges are billed with the goods at the goods' rate and print on
their own lines; the courier collects the bill less what was already paid.

### Phase 6 - Proof (556.10, 556.11)

A test that walks order to cash, purchase to pay, make to bill and the till, with discount,
shipping, packing, COD, advance, inclusive and exclusive tax, inside and outside the state, and
checks every entry balances. Then two full passes through the screens. What the proof finds is
fixed.

## Review by the engineering lead

| Concern | Answer |
|---|---|
| Load | Process, rules and workflows run on the existing job runner, one job per client at a time, in small batches. The workflow reader uses the index on recently changed records and does nothing for a client with no workflow switched on. |
| Safety of the rule language | Parsed by our own reader; no reflection, no files, no network. Limits: 4,000 characters, 400 steps, 40 levels. It sees one item's fields. |
| Outbound files | Web addresses use the existing guarded connection, which refuses private addresses, and each call is signed. SFTP (D6, added 2026-12-17) refuses them too, keeps its login encrypted and stops when the server's identity changes. |
| Data safety | New columns and records only, safe to run twice. No existing record changes at deploy. Both stock settings default to today's behaviour at the till. |
| Reuse | Approval, courier, bill, package, feed, mail, job and task code is called, not copied. |
| Reversal | Each part is a button or a setting; switching it off returns to today's steps. |

**Outcome: go**, in the order above. Each phase can ship on its own.
