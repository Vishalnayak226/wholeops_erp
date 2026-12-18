---
title: Make goods
section: Easy Guide
order: 11
summary: Turn cloth and buttons into a shirt: the recipe, the job, and the finished goods.
audience: everyone
last_verified: 2026-12-16
doc_id: DOC-EASY-MAKING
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
module: manufacturing
task: Make goods in a workshop
prerequisites: None
screens: [manufacturing, module:manufacturing]
---

# Make goods

Some businesses do not only buy things. They make them: cloth becomes a shirt,
gold becomes a ring. The **Manufacturing** menu helps with that.

It works like cooking. You need a **recipe**, the **ingredients**, and
somebody to **cook**. At the end you taste it before you serve it.

| In the kitchen | In the ERP |
|---|---|
| Recipe | **BOM**, the bill of materials |
| Ingredients | Components, or raw material |
| Cook this dish now | **Production order** |
| Taste before serving | **Quality inspection** |

## Write the recipe

1. Open **Manufacturing → Production Orders** and click **+ New BOM**.
2. Pick the **Parent Item**: the thing you make, such as a shirt.
3. Click **+ Add component** for each part: cloth 2 metres, buttons 8, thread 1.
4. Some cloth is lost in cutting? Type it in **Expected scrap %**.
5. Save it. You write a recipe once and use it again and again.

## Make something

![A new production order: the recipe, how many, and where](../img/production-order-new.webp)

```steps
diagram: PLAN=Plan, TAKE=Take material, MAKE=Make, CHECK=Check, SHELF=Into stock
links: PLAN>TAKE, TAKE>MAKE, MAKE>CHECK, CHECK>SHELF

## Plan
Press + New Production Order. Pick the BOM, type how many, and pick the place.
The ERP shows if you have enough material.
Tip: Not enough cloth? Buy it first.
show: PLAN

## Take the material
Press Issue Material. The cloth and buttons leave the stock.
show: PLAN>TAKE, TAKE

## Make it
The team cuts and sews.
Finished only some of them? Press Report Partial and type how many.
show: TAKE>MAKE, MAKE

## Check it
If the recipe asks for a check, somebody looks at the goods and marks pass or fail.
Tip: Goods that fail do not go on the shelf.
show: MAKE>CHECK, CHECK

## Into stock
Press Complete (Receive FG). FG means finished goods.
The new shirts are in stock, and the ERP knows what each one cost.
show: CHECK>SHELF, SHELF
```

**Everything ready?** Click **Make** on the order's row. One press takes the
material and puts the finished goods in stock. Is the order for a customer? The
button says **Make and bill**, and the ERP makes the invoice too.

## Send work to somebody outside

You send gold to a goldsmith and get rings back. This is **job work**.

1. Open **Manufacturing → Job Work** and click **+ New Job Work Order**.
2. Pick the worker, the shop, the goods and the day they are due back.
3. Click **Send** when they leave. They are still yours.
4. Click **Receive** when they come back. Type how many are good.
5. Click **Book bill** to add what the worker charges.

The ERP tells you when something is late.

## Check the quality

1. Open **Manufacturing → Quality Inspections** and click **+ New Inspection**.
2. Pick what you are checking.
3. Mark each test **Pass** or **Fail** and click **Record inspection**.

One fail means the whole check fails. Then someone decides: hold the goods, do
them again, or use them as they are.

## Look after the machines

Open **Manufacturing → Maintenance Orders** and click **+ New Order**. Pick the
machine, write the work and the day. Click **Start**, then **Complete** when it
is done.

## Every screen in Manufacturing

| Screen | What it is for |
|---|---|
| **Production Orders** | Recipes, and making things |
| **Production Schedule** | Which job is done when |
| **Job Work** | Work done by somebody outside |
| **MRP Suggestions** | What to make next, so you do not run out |
| **Supply Proposals** | Buy it, move it or make it? Choose and approve |
| **Quality Inspections** | Check goods: pass or fail |
| **Certificates** | Test results for a batch of goods |
| **Non-conformance** | Something is wrong. Find out why and fix it |
| **Supplier Actions** | Ask a vendor to fix a problem for good |
| **Maintenance Orders** | Repair and service machines |
| **Progress** | How far a long job is, and how long it took |

## Check yourself

1. What is a BOM? *The recipe.*
2. Which button takes cloth out of stock? *Issue Material.*
3. Gold is with the goldsmith. Whose gold is it? *Still yours.*
