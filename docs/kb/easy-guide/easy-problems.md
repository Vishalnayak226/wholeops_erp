---
title: When something goes wrong
section: Easy Guide
order: 16
summary: What to do when a button is missing, a save fails or a number looks wrong.
audience: everyone
last_verified: 2026-12-16
doc_id: DOC-EASY-PROBLEMS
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
task: Fix a common problem
prerequisites: None
screens: [home]
---

# When something goes wrong

Everybody gets stuck sometimes. You cannot break the ERP by pressing a wrong
button. It asks before anything big, and it remembers every step.

## First, do these four things

1. **Stop.** Do not press the same button five times.
2. **Read the message.** It has up to three lines: what went wrong, which box,
   and what to do.
3. **Look if it was saved.** Open the list and search for your document before
   you make it again.
4. **Still stuck?** Copy the code, such as `GLOBAL-0001`, and ask your admin.

## Understand an error box

> **Example.** The box says: *Required value is missing. Field "HSN Code" is required. Enter
> the missing value.* In easy words: you left the HSN Code box empty. Fill it and
> save again.

The code at the bottom is like a page number. Click **Help** there to read about
it. The long number beside it, the *correlation ID*, lets the admin find exactly
what happened.

## The usual problems

| What you see | What it means | What to do |
|---|---|---|
| I cannot see a screen | Your role does not have it | Ask your admin |
| There is no **New** button | You may look, but not add | Ask your admin |
| My button is missing | The document is not at that step yet | Look at its status |
| *You do not have permission* | Your role cannot do that | Ask your admin |
| *…does not exist or is inactive* | The name is not on the list | Pick from the list as you type |
| *Too many requests* | You clicked too fast | Wait one minute |
| **Busy · continuing** at the bottom | The ERP is waiting a moment | Do nothing. It carries on by itself |
| The screen shows old data | It kept an old copy | Click **Refresh**. Still wrong? Click **Reset** |
| The page is white or strange | The browser is confused | Press F5 |
| I was signed out | You were away for a long time | Sign in again |
| No internet | The line is down | The till can go on selling. Other screens must wait |

> [!WARNING]
> **Reset** clears what you typed and did not save. Save first if you can.

## I made a mistake

| Mistake | Fix |
|---|---|
| A draft is wrong | Open it, change it, save |
| It is waiting for approval and it is wrong | Ask the manager to reject it. Then fix it |
| The bill is wrong, today, and only the way of paying, the salesman or the remarks | **Edit bill** on the bill, before the till closes |
| The discount or an item on today's bill is wrong | **Fix items or discount** in Sales History, then **Bill again** |
| I sold the wrong item | Take a return, then make a new bill |
| The receipt has a wrong number | Open it and click **Correct** |
| The stock number is wrong | Make a **Stock Adjustment** with the reason |
| A posted bill is wrong | Add a credit note or a debit note |
| I approved something wrong | Tell your manager at once |

A posted document is never rubbed out. You add a second one that puts it right.
Then everyone can see what happened. That is how honest books work.

## Where to get help

1. **On any screen:** click **?** at the top.
2. **Any question:** type it in **Guide**, such as *how do I return goods?*
3. **All pages:** open **Knowledge Center** and search.
4. **A person:** tell your admin four things: which screen, what you did, what
   you saw, and the code.

## Never do these

- Never use another person's login.
- Never type a false number to make a warning go away.
- Never send a password or a customer's phone number in a chat.
- Never make a bill twice because you are not sure. Search first.

## Check yourself

1. The screen froze while saving. What first? *Search the list. Maybe it is
   saved.*
2. What does the code in an error box do? *It tells the admin exactly what went
   wrong.*
3. You posted a wrong bill. Do you delete it? *No. You add a note that corrects
   it.*
