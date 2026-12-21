---
title: Settings
section: Easy Guide
order: 15
summary: Add users and shops, decide who may do what, and change the rules.
audience: everyone
last_verified: 2026-12-16
doc_id: DOC-EASY-SETTINGS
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
task: Set up the business
prerequisites: None
screens: [configuration, users, roles, stores, approval-rules, workflows, workflow-log, prefix-configs, audit-logs, datahealer, dataquality, migration, system-status]
---

# Settings

This chapter is for the admin: the person who sets up the ERP for everybody
else. Not the admin? Read it to understand what they do.

> [!WARNING]
> A setting changes things for the whole business. Change one at a time, and
> write down what it was before.

## Setup and Settings are different

| Menu | What is in it | Like |
|---|---|---|
| **Setup** | The **lists** everything uses: items, shops, brands, staff | The toys in the box |
| **Settings** | The **rules**: who may do what, and how things work | The rules of the game |

## Start a new business: the right order

1. **The company.** **Setup → Core → Legal Entity**. Name, GST number, state.
2. **The shops.** **Setup → Core → Location**. For a shop pick the type *Store*.
3. **The people.** **Settings → Users**.
4. **The vendors.** **Procurement → Vendors**.
5. **The items.** **Setup → Inventory → Item**.
6. **The first stock.** Order and receive it.
7. **The first sale.**

[Open a shop and make your first sale](../getting-started/open-a-shop-and-make-your-first-sale.md)
walks you through all of it in half an hour.

## Add a user

1. Open **Settings → Users** and click **New User**.
2. Type the username, the e-mail and a first password of 12 letters or more.
3. Pick the **Role**: cashier, store manager and so on.
4. Pick the home store and the **Department**.
5. Click **Create User**, and tell the person the first password in private.

**Somebody leaves?** Switch their user off the same day. Do not give their
login to the next person.

## What is a role?

A role is like a bunch of keys. The cashier's keys open the till. The
accountant's keys open the books. Nobody gets every key.

Open **Settings → Roles** to see what each role may do: look, make, change or
delete. Give the fewest keys that let a person do the job.

## Who must say yes?

Open **Settings → Approval Rules**. A rule says, for example: *an order above
₹50,000 needs the owner's yes.*

## Change how things work

1. Open **Settings → Configuration**.
2. Pick the module on the left, such as **Point of Sale**.
3. Change one thing and click **Save Changes**.

## Let the ERP do small jobs by itself

A **workflow** is a rule you switch on once: *when this happens, do that*. For
example: when an order is put on hold, make a task for the manager.

1. Open **Settings → Workflows**.
2. Look at **Ready to use** and choose one that helps you.
3. Click **Turn on**. Does it say **Set up**? Click that, fill the boxes, then
   click **Save and turn on**.

**Workflow Log** shows what each one did.

## Every screen in Settings

| Screen | What it is for |
|---|---|
| **Configuration** | All the rules, one module at a time |
| **Stores** | Each shop's address, tax number and choices |
| **Credentials** | Keys to other services, such as couriers. Keep them secret |
| **Data governance** | How long to keep old data |
| **Data quality** | Find double customers and missing details |
| **Data Healer** | One-time fixes after an update |
| **Migration** | Bring lists from your old program |
| **Migration history** | Bring old bills from your old program |
| **Progress** | How far a long job is, and how long it took |

**Users & Access**

| Screen | What it is for |
|---|---|
| **Users** | Who may sign in |
| **Roles** | What each kind of person may do |
| **Approval Rules** | Who must say yes to what |

**Customize**

| Screen | What it is for |
|---|---|
| **Prefix Configs** | How bill and order numbers look |
| **Dynamic Labels** | Use your own words on the screens |
| **Database Schema Design** | Add new kinds of records. For experts |
| **Extension Hooks** | Tell another program when something happens |
| **Workflows** | Jobs the ERP does by itself: when this happens, do that |
| **Workflow Log** | What each workflow did, and when |
| **Extension tokens** | A short-time key for a developer |
| **API access** | Keys for other programs |
| **Add-ons** | Extra parts you can add |
| **Subscription** | Your plan and its bills |

**Monitoring**

| Screen | What it is for |
|---|---|
| **Activity Log** | Who did what, and when |
| **System Errors** | Problems the ERP noticed |
| **Integration Payloads** | Messages to and from other programs |
| **Async Jobs** | Long jobs running behind the scenes |
| **Security Events** | Strange sign-ins and other warnings |
| **Access Review** | Check now and then that everyone still needs their keys |
| **Trace & Evidence** | Follow one action from start to end |
| **Breach Notifications** | If data leaks: whom to tell, and by when |
| **Emergency Controls** | Stop something fast in an emergency |
| **Privacy approvals** | Yes or no to privacy requests |
| **System Status** | Is everything running? |
| **Deployment history** | When the ERP was updated |
| **Backup history** | When the safety copies were made |

**Platform** - only the company that runs the ERP sees these.

| Screen | What it is for |
|---|---|
| **Control Panel** | All businesses on this ERP in one look |
| **Clients** | The list of those businesses |
| **Releases** | Which version runs where |
| **Certificates** | The locks that keep the web address safe |
| **Slow queries** | What makes the ERP slow |
| **Server load** | How busy the computer is |
| **Storage** | How full the disk is |
| **Query plan** | How the database finds an answer |
| **Capability maturity** | How ready each part is |
| **Client bills** | Bills and receipts for the businesses you charge |
| **My billing details** | Your name, bank and GSTIN on those bills |
| **Tenant Entitlements** | Which parts a business has bought |
| **Tenant Usage** | How much each business uses |
| **Data Console** | Repair a record, with a second person watching |

## The Setup lists

**Setup** has one entry for each module. Point at one and its lists open:
**Core** has shops and companies, **Inventory** has items, **Sales** has price
lists and salesmen, **Printing** has printers and templates. Every list works
the same way: search, **New**, **Edit**, **Bulk Import**.

## Check yourself

1. A cashier leaves. What do you do today? *Switch the user off.*
2. Where do you add a new shop? *Setup → Core → Location.*
3. Should a cashier have every right? *No. Only the keys the job needs.*
