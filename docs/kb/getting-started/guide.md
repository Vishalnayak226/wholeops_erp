---
title: "Guide: type the job"
section: Getting Started
order: 4
summary: Type any job in plain words. Guide suggests the next word, puts slips right, and does the job when you press Do it.
audience: everyone
last_verified: 2026-12-24
screens: [guide]
doc_id: DOC-15115F4BD8
type: procedure
status: draft
owner: documentation-maintainer
approvers: [documentation-maintainer, documentation-maintainer]
applies_to: source documentation; scoped release acceptance required
authority: canonical
confidentiality: internal
review_by: 2027-01-15
supersedes: none
superseded_by: none
verification_scope: metadata and lifecycle classification; domain acceptance pending
topic_type: how-to
module: platform
task: Do a job by typing it
prerequisites: Signed-in account; Guide does only the jobs your role can do on the screens
---

# Guide: type the job

The **Guide** button in the top bar, on every screen, does a job you type in plain
words. On a phone it is the compass icon. It reads the words by fixed rules: no AI service runs, it uses no tokens, and
nothing you type leaves the ERP unless you press **Search the web**.

1. Click **Guide**, or press **Ctrl+K** on any screen and type the job there.
   Guide opens beside your screen. **Esc** closes it, and the arrow at its top
   opens it as a full page.
2. Start typing, such as *order 10 SKU-1 from Acme*. A list offers what can come
   next: the job, the record, your own suppliers, items, stores and document
   numbers. Press **Tab** to take the first one, or click one. Press **Enter**
   or **Go** when the job is complete. The buttons under the box give you each
   job to fill in.
3. Look at the card. Change anything that is not right. Where several records
   fit a name, click the one you mean.
4. Press **Do it**. Guide fills the real screen and presses its **Save** for
   you. **Check first** fills the screen and leaves the saving to you.

If something is missing, Guide stops on the form with the reason, and nothing is
saved.

## Ask why

Open the record and type *why can't I post this voucher*, or name it: *why can't
I receive PO 42*. Guide reads the record and lists each reason, what to do about
it and who can do it. It explains vouchers, sales and returns, online orders and
returns, products, purchase orders, goods receipts, transfers, supplier bills
and leave.

## Be shown how

Type *guide me to return a sale*. The live guide gives one step at a time and
outlines the button or box on the real screen. You press the buttons; the step
moves on when the ERP shows it is done.

- **Show me** goes to the control.
- **Next** or **Skip** passes a step.
- **Pause** keeps your place. Type *continue* to go back to it.

Type *practice* for a short exercise on sample data, *my first week* for the
tasks to learn first, and *show all features* for every screen you can open.
*Explain this field* says what the box you last clicked is for.

## What Guide learns

Jobs that worked for you come first. Guide keeps which job was chosen, never the
words you typed. Type *guide learning* to turn it off or clear it. If an answer
missed, press **Not what I meant**.

## While you type

- **The line under the box** says what Guide has understood, and what is still
  missing, such as *needs a supplier*.
- **A mistyped word is put right** when you press Space: *recieve* becomes
  *receive*. The line shows the change; press **Undo** to put your word back.
  The name of a new record is never changed.
- **A mistyped name** finds the nearest ones on file. Press the one you mean.
- **Keys:** Tab takes a suggestion, the arrows choose another, Esc closes the
  list, Ctrl+Space opens it again.

## When Guide cannot do it

Guide says why, and what to do next.

| Guide says | What to do |
|---|---|
| *Your role (Cashier) cannot…* | Ask an admin to allow it in **Settings › Roles** |
| *… is not switched on for your company* | An admin sees what is on in **Settings › Subscription** |
| *No customer is called…* | Check the spelling, pick the nearest one, or add it as new |
| *… cannot be received: it is still a draft* | Press **Submit it**, then have it approved |
| *The ERP did not answer* | Check the internet, then press **Go** again. Nothing was saved |
| *I do not know the word…* | Press one of the nearest jobs shown, or start with what to do: *order*, *receive*, *open* |

## What you can type

| You type | What Guide does |
|---|---|
| `order 10 SKU-1 at 250 and 5 SKU-2 from Acme for HSR` | Fills a purchase order |
| `move 5 SKU-1 from HO to HSR` | Fills a stock transfer |
| `receive PO 42` | Opens the goods receipt with that order's lines |
| `print stickers for GRN 7`, `print GRN 7` | Opens the stickers, or the print of the document |
| `new customer Ravi Kumar 98450 12345` | Opens a new customer with the name and phone filled; also suppliers and items (`new item Silver Ring mrp 1500`) |
| `approvals`, `approve PO 42` | Shows what waits for you; you decide on the document itself |
| `open PO 42`, `find customer Ravi`, `count stock` | Opens it |
| `customers in Mumbai`, `vendors named Acme` | Opens that list, searched |
| `import items from Excel` | Opens **Bulk Import** for that record type |
| `sales today`, `stock of SKU-1 at HSR` | Answers from your reports, as **Ask** does |
| `how do I return goods?` | Shows the steps here; **Open the page** has the rest |
| `new employee Asha Rao department Sales joining date 1 dec 2026` | Opens the New page of any record type, with each field you named filled |
| `change phone of customer Ravi to 98450 12345`, `make item SKU-1 inactive` | Shows the old and the new value, then changes that one field |
| `cancel PO 42`, `submit JV 7`, `email sales invoice 12` | Finds the document and presses that button on it |
| `run payroll`, `reset password of cashier1` | Finds the screen with that button, and presses it |
| `turn on short codes`, `set account lockout duration to 20` | Shows the setting, now and new, and saves it |
| `stock ledger report last month for HSR`, `export trial balance` | Runs the report with those dates and that store |
| `what can I do on Goods Receipt?` | Lists that screen's buttons; press one |
| `receive PO 42 then print stickers` | Does the first, and keeps the next one ready at the foot of the screen |

## Good to know

- An order line typed without a price takes the supplier's agreed price, or the
  last price paid, and says which.
- A purchase order is made as a **Draft** and goes for approval like any other.
- Guide can do only what your role can do. A job your role cannot do says so.
- It knows every screen, button, record type, report and setting you can see. Words
  that mean the same work too: *supplier* or *vendor*, *bill* or *invoice*.
- If a document has no such action now, Guide says so and shows the actions it has.
- If Guide is not sure, it shows the nearest things it can do. Press one.
- For a question the ERP cannot answer, **Search the web** opens a web search in a
  new tab with the words you typed.
- In a job of several steps, *it* means the record you saved last. Press **Do it** at
  the foot of the screen for the next step.
- A confirmation the screen asks for is still asked. Guide never answers it for you.
- A receipt is never saved for you: Guide opens it, and you count the goods.
