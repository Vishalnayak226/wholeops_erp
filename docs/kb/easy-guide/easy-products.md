---
title: Items, photos and prices
section: Easy Guide
order: 9
summary: Add an item, give it a photo, a price and its details, and show it on the website.
audience: everyone
last_verified: 2026-12-16
doc_id: DOC-EASY-PRODUCTS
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
module: pim
task: Add an item and its photo
prerequisites: None
screens: [pim, doctype:item, doctype:itemname, module:pim]
---

# Items, photos and prices

Before you can buy or sell a thing, the ERP must know it: its name, its price,
its tax and how it looks. This chapter is about teaching the ERP your goods.

## Add one item

1. Open **Setup → Inventory → Item** and click **New Item**.
2. In **Item name (category + type)** type the kind of thing, such as
   *T-Shirt*. If it is new, choose **Create**.
3. In **Name** type the thing itself: *Red T-Shirt M*.
4. Check the **HSN Code** and **GST Rate**. The HSN code says what kind of thing
   it is for tax. GST is the tax. Ask your accountant if you are not sure.
5. Type the prices, then click **Save**.

**You will see:** the item with its own code. Its stock is 0. Buy or receive
some next.

> [!TIP]
> Have 500 items? Click **Bulk Import**, fill the Excel template and load them
> together.

## One design, many colours and sizes

A T-shirt comes in 3 colours and 4 sizes. That is 1 **design** and 12 pieces
you can sell. Each one is called a **combination**, with its own code and
barcode.

You do not need to type all 12. On a new purchase order, type the item name,
tick the colours and sizes you want, and the ERP makes them.

## Get an item ready for the website

PIM is the part that makes goods look good online. PIM means *product
information*.

1. Open **PIM → Products**. Each design shows what is missing.
2. Click a design.
3. Under **Details**, fill what is missing: colour, cloth, title, description.
4. Under **Images**, click **+ Add images**. Choose the best one and click
   **Make main**.
5. When it says **Ready**, pick the website and click **Publish**.

| It says | Meaning |
|---|---|
| **To fill** | Some words are missing |
| **Photos** | It needs a real photo |
| **AI photos** | It needs the extra photos the computer makes |
| **Ready** | Everything is done. Publish it |
| **Published** | Customers can see it online |

> **Example.** Two shops sell the same kurta. One has a clear photo, the size and the cloth.
> The other says only *Kurta*. Which would you buy?

## Make a sale price for some days

1. Open **PIM → Markdowns** and click **New Plan**.
2. Pick the items. Type a **Percent off** or a **Fixed price**.
3. Pick the **Start** and **End** day and click **Schedule**.

The price goes down on the first day and comes back by itself after the last.

## Share the work

A big job, such as writing 50 descriptions, can be shared. Each person sees
their own part on **PIM → My Work**.

## Every screen in PIM

| Screen | What it is for |
|---|---|
| **Home** | How many items are ready |
| **Products** | Every design and what it still needs |
| **AI Photos** | Let the computer make extra photos |
| **PIM Reports** | Which items have gaps |
| **Workbench** | Fill in details for many items |
| **My Work** | Your own tasks |
| **Workflow runs** | Big jobs with many steps |
| **Media Library** | All photos in one place |
| **AI Drafts** | Texts the computer wrote. Check before you use them |
| **Supplier Submissions** | Details a vendor sent you |
| **Design Values** | Colour, cloth and other facts of each design |
| **Value Rules** | Write a small rule, and the ERP fills that detail by itself |
| **Range** | Which shop sells which items |
| **Markdowns** | Sale prices between two dates |
| **Channels** | Your online shops, like Shopify or Amazon, and how each one is linked |
| **Category Mapping** | Which shop group each of your groups goes in |
| **Field Mapping** | Which shop box each detail goes in |
| **Validation Rules** | What each shop will not take |
| **Templates** | The sheet each online marketplace asks for |
| **Feeds** | Make that sheet, filled with your items |
| **Listing Drift** | Where the website and the ERP say different things |
| **Export Templates** | Make a file for a website or a marketplace, filled by itself |
| **Import Templates** | Bring in a vendor's file, with its columns put in the right place |
| **Catalogs** | A nice list of goods to share |
| **Property Map** | Where each detail comes from, and where it goes |
| **Stewardship** | Who looks after each detail |
| **Category Rules** | Which details each kind of item must have |
| **Checklists** | A to-do list: which details to fill, for which items, by when |
| **Progress** | How far a long job is, and how long it took |

## Check yourself

1. 3 colours and 4 sizes. How many combinations? *12.*
2. A new item is saved. How many do you have? *0, until you receive some.*
3. The sale ends on Sunday. Who changes the price back? *The ERP.*
