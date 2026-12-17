---
title: Workflows
section: Admin & Operations
order: 45
summary: Let the ERP act by itself - make a task, send an email or call a web address when a record is added, reaches a value, or on a schedule.
audience: admin
last_verified: 2026-12-16
screens: [workflows, workflow-log]
doc_id: DOC-5560601216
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
verification_scope: metadata and lifecycle classification; domain acceptance pending
topic_type: how-to
module: operations
task: Workflows
prerequisites: Signed-in Super Admin, or a role with rights on Workflow
---

# Workflows

**Settings > Workflows** (code `WF`): *when this happens, do that*.

## Turn on a ready one

**Ready to use** lists workflows for each module: an order on hold, a return
asked for, vendor bills due this week, a new joiner, certified items to a
marketplace. Press **Turn on**. One that needs an address or a template says
**Set up**: fill it in, then **Save and turn on**.

## Write your own

1. **New workflow**. Give it a name and choose the **Record**.
2. **Starts**: *When it is added*, *When it reaches a value* (choose the field
   and what it **Is**), or *On a schedule* (day and time).
3. **If** (optional) narrows it: `mrp > 5000 AND brand = "Star"`. Field names are
   suggested as you type, and a mistake is marked.
4. **Action**:
   - **Make a task** - for a role. It appears in **My work**; **Done** closes it.
   - **Send an email** - to one or more addresses.
   - **Call a web address** - the other system's `https://` address.
   - **Send by SFTP** - a file to the other side's server: server, user,
     folder, and a password or a private key.
   - **Publish to a channel** - items only. One that is not ready is left out,
     and the log says what is missing.
5. **Send**: one for each record, or one for all together. **File** adds a list
   of the records or a PIM export template, as CSV or Excel.
6. Put a field in the text between braces: `Order {order_id} is on hold`.
7. **Try** runs it now for the newest record that fits. **Save and turn on**.

## Example: certified items to a marketplace

Record *PIM workflow run*, *When it reaches a value*, field **Current stage** is
*Certified*, **If** `product_groups = "Rings"`, **Call a web address**, one for
all together, with your export template.

## Example: new items to your website

Record *Item*, *When it is added*, **Publish to a channel**, channel *Website*.

## Check what it did

**Monitoring > Workflow Log** (code `WFL`) lists every run. **Try again** repeats
a failed one under the same event id, so the other system can tell a repeat.
**Go ahead** releases a run that was held because very many records fitted at
once.

## Good to know

- It acts on changes made after it is turned on, never on old records.
- It looks every minute.
- A record acts once each time it reaches the value.
- An SFTP login is kept encrypted and never shown again. If the other server's
  identity changes, nothing is sent until you type the password again.
