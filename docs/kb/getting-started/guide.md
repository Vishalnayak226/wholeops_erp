---
title: "Guide: type the job"
section: Getting Started
order: 4
summary: Type a job in plain words - order goods, move stock, receive a PO, print stickers, approve - and the ERP fills the screen and does it when you press Do it.
audience: everyone
last_verified: 2026-12-15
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

**Guide**, under Home in the sidebar, does a job you type in plain words. It
reads the words by fixed rules: no AI service runs, and nothing you type leaves
the ERP.

1. Click **Guide**, or press **Ctrl+K** on any screen and type the job there.
2. Type the job, such as *order 10 SKU-1 from Acme*, and press **Go**. The
   buttons under the box give you each job to fill in.
3. Look at the card. Change anything that is not right. Where several records
   fit a name, click the one you mean.
4. Press **Do it**. Guide fills the real screen and presses its **Save** for
   you. **Check first** fills the screen and leaves the saving to you.

If something is missing, Guide stops on the form with the reason, and nothing is
saved.

## What you can type

| You type | What Guide does |
|---|---|
| `order 10 SKU-1 at 250 and 5 SKU-2 from Acme for HSR` | Fills a purchase order |
| `move 5 SKU-1 from HO to HSR` | Fills a stock transfer |
| `receive PO 42` | Opens the goods receipt with that order's lines |
| `print stickers for GRN 7`, `print GRN 7` | Opens the stickers, or the print of the document |
| `new customer Ravi Kumar 98450 12345` | Opens a new customer with the name and phone filled; also suppliers and items (`new item Silver Ring mrp 1500`) |
| `approvals`, `approve PO 42` | Shows what waits for you; you decide on the document itself |
| `open PO 42`, `find customer Ravi`, `open stock on hand` | Opens it |
| `sales today`, `stock of SKU-1 at HSR` | Answers from your reports, as **Ask** does |
| `how do I return goods?` | Finds the help page |

## Good to know

- An order line typed without a price takes the supplier's agreed price, or the
  last price paid, and says which.
- A purchase order is made as a **Draft** and goes for approval like any other.
- Guide can do only what your role can do. A job your role cannot do says so.
- A receipt is never saved for you: Guide opens it, and you count the goods.
