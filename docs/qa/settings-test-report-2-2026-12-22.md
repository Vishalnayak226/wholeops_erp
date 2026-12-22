---
doc_id: DOC-QA-SETTINGS-TEST-2
title: Settings test report 2 - every setting, role, print profile and rule on app
type: record
status: draft
owner: qa-owner
approvers: [product-owner]
audience: [product, engineering, QA, implementation]
applies_to: Wholeops 0.57.0 and 0.58.0 on app
authority: historical
confidentiality: internal
last_verified: 2026-12-22
review_by: 2027-03-22
supersedes: none
superseded_by: none
verification_scope: Guide suite ask628 on app (20261222-105450-ask628, 20261222-125312-ask628, 20261222-135705-ask628), signed in as the administrator, test users in private windows
---

# Settings test report 2

Ask 628, 2026-12-22, release 0.57.0 and 0.58.0, on **app**. Every setting was changed on the Configuration screen and put back, and the screens that read it were opened each time. Every role got a test user who signed in in a private window. A print profile and an approval rule were created, tried and deleted.

## Summary

| Area | Tested | Pass | Fail | Refused | Not changed |
|---|---|---|---|---|---|
| Settings | 394 | 384 | 0 | 1 | 9 |
| Roles | 12 | 12 | 0 | - | 0 |
| Print profile | 1 | 1 | 0 | - | 0 |
| Approval rule | 1 | 1 | 0 | - | 0 |
| Security switches | 6 | 6 | 0 | - | - |

**Pass** = saved, held, the screens opened with no new error, and the old value was put back. **Fail** = something broke (listed below). **Refused** = the app turned down every test value, with its message. **Not changed** = deliberately left alone, with the reason.

## Bugs found and their fixes

Each row is a bug these runs found, the item that fixes it, and what this run saw.

| Item | What the fix does | This run | Seen |
|---|---|---|---|
| 628.6 | A print profile sets the paper and the layout of the print and the sent PDF | Pass | paper A5, footer shown, an edit showed in 2.4 s |
| 628.7 | A grant reaches a user who is already signed in within seconds | Pass | grant applied to the signed-in user in 6.4 s, removal in 421 ms; Vendors in the sidebar after a reload: yes |
| 628.8 | Read-only and the two freezes are switched only on Security Events, with a reason | Pass | security.freeze_exports: refused, with where it is set; security.freeze_integrations: refused, with where it is set; security.read_only: refused, with where it is set |
| 628.9 | A text setting keeps what was typed (no phone or PAN filter guessed from its name) | Pass | platform.company_name: kept as typed; crm.whatsapp_auto_reply: kept as typed |
| 628.10 | Staff who open the supplier portal see one line, not an error | Pass | the page said: Supplier portal ☆ For supplier sign-ins only. |
| 628.11 | The sidebar offers a role only the pages it can open | Pass | every role opened every page in its sidebar |
| 628.12 | A refusal says what to do, not "Correct the field format." | Pass | Error × Public image addresses cannot be switched on: this server has no signing key. Ask whoever runs the server to set PUBLIC_MEDIA_SIGNING_KEY (at least 32 characters) and restart it. Nothing was saved. Ask whoever r… |
| 628.13 | A new Admin sets their own password before the app opens | Pass | Admin: authenticator code, then Set your own password, then the app (253 screens opened); HR/Admin: new authenticator, then Set your own password, then the app (260 screens opened); Super Admin: new authenticator, then Set your own password, then the app (260 screens opened) |
| 628.14 | Workflows, value rules and carrier claims offer New only on their own pages | Pass | Setup list of Workflow has no New: no New on the plain list; Setup list of WorkflowTask has no New: no New on the plain list; Setup list of PIMValueRule has no New: no New on the plain list; New workflow on workflows: New workflow shown; New on pim:value-rules: New shown; Raise claim on oms:freight: Raise claim shown |

## What broke

Nothing. Every test passed.

Not a fault: System Errors, opened by HR/Admin, Super Admin, lists open logged errors whose own text says "undefined" (a browser error such as "Cannot read properties of undefined"). The screen shows them as logged; one fixed since stays listed until someone presses **Resolve**.

## Every setting

Grouped as on Settings › Configuration. *Tried* lists each value saved (the last one is the old value put back); *Applied in* is the time from Save until the setting read back with the new value; *Screens* are the pages that read it, opened after each change.

### Security

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Remind approvers of a waiting document after**<br>`approvals.reminder_hours` | Hours any document waits for approval before the "Approval Reminder" notification goes out, once per wait. Purchase orders use their own settings under Procurement. 0 = off. | 0 hours | 1 → 0 | Pass | 2.7 s | `users` |
| **Escalate a waiting document after**<br>`approvals.escalation_hours` | Hours any document waits for approval before the "Approval Escalation" notification goes out, once per wait; the escalation role below may then decide it too. Purchase orders use their own settings under Procurement. 0 = off. | 0 hours | 1 → 0 | Pass | 2.9 s | `users` |
| **Escalate waiting documents to role**<br>`approvals.escalate_to_role` | The role that may also decide a document once it has waited past the escalation hours. Blank: the escalation is a notice only. Never covers a document that needs a second admin. | (blank) | Store Manager → (blank) | Pass | 2.5 s | `users` |
| **Approve split documents at their combined amount**<br>`approvals.threshold_split_guard` | Stage 49.3.5: when a document under an approval limit, with the same person's other documents of the same kind for the same vendor or customer raised around the same time (24 hours either side), reaches that limit together, it goes to the approver the combine… | false | true → false | Pass | 3.0 s | `approvals`, `users` |
| **Who can approve their own documents**<br>`approvals.self_approval` | Whether the person who submitted a document (a PO, a requisition, a voucher...) can approve or reject it themselves. They still need the role the approval rule names. Each one is marked "decided by the submitter" in the approval history and the audit log, and… | anyone | admins → nobody → anyone | Pass | 3.0 s, 3.0 s | `workflows`, `workflow-log` |
| **Own decisions above this amount need a reason**<br>`approvals.self_approval_reason_above` | When someone approves or rejects their own document worth more than this, they must write why (at least 10 characters). 0 means no reason is asked for. | 0 | 0.5 → 0 | Pass | 4.3 s | `hr`, `transfers` |
| **Loyalty redemption OTP validity**<br>`security.loyalty_otp_validity_minutes` | How long a one-time password for a secured loyalty redemption stays valid before it must be re-issued. | 5 minutes | 6 → 5 | Pass | 2.8 s | `workflows`, `workflow-log` |
| **Max loyalty redemptions per customer per day**<br>`security.loyalty_max_redemptions_per_day` | Daily cap on customer-initiated loyalty redemption attempts - a lightweight velocity/fraud guard. | 5 | 6 → 5 | Pass | 3.0 s | `users` |
| **Default idle-timeout for new users**<br>`security.default_idle_timeout_minutes` | The client-side auto-logout timer a newly created user starts with - 12 hours by default, so a working shift is never cut short. Each user can change their own on the Profile screen afterwards. | 720 minutes | 0 → 15 → 30 → 60 → 120 → 720 | Pass | 3.0 s, 3.4 s, 3.5 s, 3.3 s, 3.0 s | `roles`, `users` |
| **Session token lifetime**<br>`security.session_token_ttl_hours` | How long an issued login token stays valid. Long enough to cover a shift, short enough that a leaked token expires. Overridden by the JWT_EXPIRY_HOURS environment variable only while this setting is left at its default. | 24 hours | 26 → 24 | Pass | 3.0 s | `profile`, `users` |
| **Server idle limit**<br>`security.session_idle_minutes` | A session nobody used for this long is ended on the server, whoever holds its token; the user signs in again. 0 = off. Store phones count too. | 0 minutes | 1 → 0 | Pass | 3.0 s | `users` |
| **Password-reset link validity**<br>`security.password_reset_ttl_minutes` | How long a password-reset link remains usable after it is emailed. | 30 minutes | 33 → 30 | Pass | 3.1 s | `users` |
| **Failed logins before lockout**<br>`security.account_lockout_threshold` | Consecutive failed password attempts that lock an account. Deliberately more permissive than the per-IP rate limiter, which already stops single-source bursts. | 10 attempts | 11 → 10 | Pass | 3.0 s | `users` |
| **Account lockout duration**<br>`security.account_lockout_duration_minutes` | How long an account stays locked after hitting the failed-login threshold. | 15 minutes | 17 → 15 | Pass | 2.9 s | `users` |
| **Two-factor clock-drift tolerance**<br>`security.totp_skew_steps` | How far a TOTP code may be out of step with server time and still be accepted. 1 tolerates ±30 seconds of drift. Raising this widens the window an intercepted code stays usable. | 1 × 30s steps | 2 → 1 | Pass | 3.0 s | `profile`, `users` |
| **Two-factor for sensitive actions**<br>`security.mfa_tier_policy` | Stage 49.2.3: finance approval and payment, payroll, connector secrets, bulk export and emergency controls. Report only lets everything run and logs each action that a person without an authenticator would have been refused (Security pane shows the count); Re… | enforce | off → report → enforce | Pass | 3.2 s, 3.0 s | `profile`, `pos` |
| **Remember a device for**<br>`security.mfa_remember_days` | Stage 125.8: after a correct authenticator code, Admin and Super Admin may tick "Remember this device"; that browser then skips the code (never the password) for this many days. A password change, a 2FA reset or a new authenticator ends it. 0 turns the option… *No safe test value: a structured text value with no default to compare. Local copy: Pass.* | 90 days | - | Not changed | - | - |
| **Minimum password length**<br>`security.password_min_length` | Stage 49.2.2, item 606.1: shortest password accepted for a self-service change, a reset completion or an admin-created account. 1 (the default) accepts any password; 12 is the old baseline. Does not affect an existing password shorter than this. | 1 characters | 2 → 1 | Pass | 3.6 s | `roles`, `users` |
| **Refuse easy passwords**<br>`security.password_block_easy` | Item 606.1: while on, a new password is refused when it is the username, one of the most common passwords, or a simple repeated or sequential pattern (Stage 49.2.2). Off (the default) accepts any password. Does not affect existing passwords. | false | true → false | Pass | 3.0 s | `roles`, `users` |
| **Freeze exports (emergency)**<br>`security.freeze_exports` | Stage 49.12.3: while on, every bulk export and report download is refused for this business and logged. For a suspected data leak; turn it off to undo. Audit evidence exports stay open. Set it from Settings → Monitoring → Security Events so a reason is record… *Shown greyed on Configuration: switched from Settings → Monitoring → Security Events, where a reason is recorded. Tested in the security part. Local copy: Pass.* | false | - | Not changed | - | - |
| **Freeze integrations (emergency)**<br>`security.freeze_integrations` | Stage 49.12.3: while on, every outside call for this business is refused (connectors, couriers, webhooks, hooks, email) and its inbound webhooks are turned away. For a leaked key or a runaway integration; turn it off to undo. Set it from Settings → Monitoring… *Shown greyed on Configuration: switched from Settings → Monitoring → Security Events, where a reason is recorded. Tested in the security part. Local copy: Pass.* | false | - | Not changed | - | - |
| **Read-only mode (emergency)**<br>`security.read_only` | Stage 49.12.3: while on, people can sign in, sign out and look at everything, but every change is refused for this business and a banner says so. Scheduled jobs keep running. For an incident while records are checked; turn it off to undo. Set it from Settings… *Tested in the security part: once on, Configuration cannot save anything, itself included.* | false | - | Not changed | - | - |
| **Disable accounts not signed in for**<br>`security.dormant_account_days` | Stage 49.2.1: an Active account with no sign-in for this long is deactivated (its session ends) and the audit log says why. Counted from the latest of its last sign-in or creation, its reactivation, and this setting's last change. Never the Super Admin or the… | 0 days | 365 → 0 | Pass | 3.0 s | `users` |
| **Approve new users and store moves**<br>`security.identity_change_approval` | Stage 49.2.1: with this on, a new user stays Inactive and a store change waits until a second Super Admin approves it in Approvals. A leaver is always disabled at once; the request only records it for review. Needs two Super Admins. | false | true → false | Pass | 3.0 s | `users`, `roles` |
| **Review each user's access every**<br>`security.access_review_days` | Stage 49.2.1: an admin confirms or revokes each user's role and stores in Security → Access review. A user not reviewed within this period shows as overdue. Nothing is disabled automatically. | 0 days | 90 → 180 → 365 → 0 | Pass | 2.9 s, 2.8 s, 3.0 s | `users` |
| **Revoke API access unused for**<br>`security.api_credential_unused_days` | Stage 49.2.6: an API key or OAuth client not used for this long is revoked and the audit log says why. Counted from the latest of its last use or issue and this setting's last change. Issue a new one from Settings → Extension Hooks → API access. | 0 days | 365 → 0 | Pass | 2.9 s | `users` |
| **One API access per purpose**<br>`security.api_credential_one_per_purpose` | Stage 49.2.6: with this on, a second Active API key or OAuth client cannot be issued for a purpose another already holds. The purpose is typed when the access is issued; a blank purpose is never refused. Rotating keeps the purpose. | false | true → false | Pass | 3.0 s | `workflows`, `workflow-log` |
| **Rotate API access every**<br>`security.api_credential_max_age_days` | Stage 49.2.6: an API key or OAuth client older than this is revoked and the audit log says why; 14 days before, the audit log carries one warning (API_CREDENTIAL_ROTATION_DUE). Rotating issues a new one and starts the count again. Counted from the latest of i… | 0 days | 365 → 0 | Pass | 3.0 s | `users` |
| **Busy-client level for abuse checks**<br>`security.detection_volume_docs_per_day` | Stage 49.5.4: while your own 14-day average of new documents a day is above this, the burst checks (returns, discounts, offline sales, stock adjustments, voids, refusals, exports) need proportionally more events before they fire, up to 5 times. Off keeps the … | 0 documents a day | 250 → 500 → 1000 → 2500 → 5000 → 0 | Pass | 2.6 s, 2.6 s, 2.9 s, 3.0 s, 3.1 s | `users` |
| **Abuse check limits by role**<br>`security.detection_role_scale` | Stage 49.5.4: Role=percent pairs, for example Store Manager=200, Cashier=75. A person holding the role needs that percent of a check's limit (200 = twice as many events, 75 = three quarters) before it fires. Percent 10 to 1000; blank keeps the fixed limits. | (blank) | Cashier=75 → (blank) | Pass | 3.5 s | `users` |
| **Send a test alert every**<br>`security.test_alert_hours` | Stage 49.11.5: sends a message marked TEST through the alert webhook to prove it still delivers. The Security page shows when one last got through; a failed one is retried hourly and queues a review item. Needs the alert webhook to be set up. | 0 hours | 24 → 72 → 168 → 0 | Pass | 3.0 s, 3.7 s, 3.0 s | `users` |

### Assets

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Write off assets costing less than**<br>`assets.low_value_writeoff` | Such an asset stays on the register and is depreciated in full in the month it is capitalised. 0 turns this off. | 5000 ₹ | 5500 → 5000 | Pass | 2.9 s | `assets` |
| **Written down value rates**<br>`assets.wdv_rates` | Category=rate % a year, for example: Computers=40, Furniture=10. A listed category depreciates on its written down value; the rest straight line. | (blank) | Computers=40 → (blank) | Pass | 2.4 s | `assets` |
| **Cost of maintenance orders**<br>`assets.maintenance_costing` | Completing a maintenance order issues its parts from stock and posts the parts and labour cost. | false | true → false | Pass | 3.0 s | `assets` |

### Sales

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Brand-restricted dealers**<br>`sales.brand_restrictions` | On: a customer can carry a list of allowed brands with a rule of None, Warn or Block, optionally between two dates, and an order line for another brand is warned about or refused. Off: orders ignore brands. | false | true → false | Pass | 2.8 s | `oms`, `sales-invoices` |
| **Incentive expense account**<br>`sales_incentives.expense_account` | Account debited when an incentive is accrued. | 5500 | 5100 → 5500 | Pass | 5.8 s | `sales-invoices` |
| **Accrued incentives account**<br>`sales_incentives.accrued_account` | Account credited when an incentive is accrued; the payslip clears it. | 2400 | 2100 → 2400 | Pass | 4.0 s | `sales-invoices` |

### App branding

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Accent colour**<br>`branding.accent_color` | Your brand colour for buttons, links and highlights, as #RRGGBB (for example #0f766e). It must be dark enough for white text on it. Blank keeps the standard colours. Shown only when branding is switched on for your company. | (blank) | #0f766e → (blank) | Pass | 3.3 s | - |

### OMS

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Parcel weight when not weighed**<br>`oms.default_parcel_grams` | Sent to the courier for a box packed without a weight. | 500 grams | 550 → 500 | Pass | 2.5 s | `oms` |
| **Best Score: distance weight**<br>`oms.score.distance` | Points for the farthest store. Nearer stores cost less. Used only by a Best Score allocation rule. | 40 | 44 → 40 | Pass | 3.6 s | `oms` |
| **Best Score: stock depth weight**<br>`oms.score.stock` | Points when an order takes all of a store's stock. A store left with more stock costs less. | 20 | 22 → 20 | Pass | 3.7 s | `oms` |
| **Best Score: workload weight**<br>`oms.score.workload` | Points for the store with the most open pick tasks. A less busy store costs less. | 10 | 11 → 10 | Pass | 2.9 s | `oms` |
| **Best Score: cost per extra parcel**<br>`oms.score.parcels` | Points for each parcel after the first. Higher keeps an order in one store. | 30 | 33 → 30 | Pass | 3.0 s | `oms` |
| **OMS bills on the store's till bill series**<br>`oms.bill_pos_series` | On: a bill made at Pack takes the next number in the shipping store's till bill series, so till and online sales share one sequence. Off: OMS bills keep their own OB series. | true | false → true | Pass | 3.1 s | `oms` |
| **Move rejected orders to the next store**<br>`oms.hop.auto` | On: when a store rejects a pick task, the order goes to the next store the routing rules choose. Off: it waits on hold for a person. | true | false → true | Pass | 3.0 s | `oms`, `putaway` |
| **Most store moves per order**<br>`oms.hop.max_hops` | After this many moves, a rejected order waits on hold for a person. | 2 | 3 → 2 | Pass | 3.0 s | `oms`, `putaway` |
| **Channels a person routes after a reject**<br>`oms.hop.manual_channels` | Channel names, comma separated. A rejected order from one of them waits on hold for a person instead of moving by itself. | (blank) | Shopify → (blank) | Pass | 3.0 s | `oms`, `putaway` |
| **Minutes a store has to start a pick task**<br>`oms.hop.accept_minutes` | 0 means no limit. A task still not started after this long is rejected as Not accepted in time and moves to the next store. A store with Store hours counts open minutes only. | 0 minutes | 1 → 0 | Pass | 3.0 s | `reports`, `inventory` |
| **Hold stock a store says is missing**<br>`oms.hop.hold_rejected_stock` | On: a reject for Not on shelf or Damaged holds those pieces out of sale and asks the store for a count. The count releases the hold. | true | false → true | Pass | 3.0 s | `putaway`, `warehouse-cockpit` |
| **Rank a store lower at this reject rate**<br>`oms.scorecard.reject_pct` | 0 means off. A store that rejects this share of its pick tasks or more ranks below the other stores until its rate falls. A person moving an order does not count. | 0 % | 1 → 0 | Pass | 3.0 s | `oms` |
| **Days the reject rate covers**<br>`oms.scorecard.days` | The store scorecard counts pick tasks from this many days back. | 14 days | 15 → 14 | Pass | 3.3 s | `oms` |
| **Pick tasks before a store is ranked**<br>`oms.scorecard.min_tasks` | A store with fewer pick tasks in the period is never ranked lower. | 5 | 6 → 5 | Pass | 3.0 s | `oms` |
| **Book a return at the store that sold it**<br>`returns.centralised` | On: a bill returned at another store is booked at the store that sold it, and the goods come to the store that took them on a transfer, received into Inward. | false | true → false | Pass | 3.0 s | `sales-history`, `oms` |
| **A second person approves returns and refunds**<br>`returns.second_person_approval` | When on, the person who raised a return cannot approve it or approve its refund - someone else must. Receiving, inspecting and paying the refund out are unchanged, and an exchange at the till is still approved at the counter. Off: anyone with Returns can appr… | false | true → false | Pass | 3.1 s | `oms` |
| **Settlement auto-match tolerance**<br>`oms.settlement_variance_tolerance` | A settlement line whose gross amount differs from the matched order's invoiced value by no more than this is auto-matched and posted; a larger gap is held as a Variance for an operator to dispute or write off. | 2.00 ₹ | 2.5 → 2.00 | Pass | 2.9 s | `oms`, `workflows` |
| **Accept channel orders automatically**<br>`oms.accept_channel_orders` | Off: a marketplace or website order whose stock is reserved waits on OMS ▸ Pending Orders until someone accepts or rejects it, and the answer is sent to the channel. On: it is accepted as it arrives and goes straight to Pick. Orders keyed in by staff always s… | false | true → false | Pass | 3.5 s | `workflows`, `workflow-log` |
| **Unsettled order aging threshold**<br>`oms.settlement_aging_days` | How many days after a marketplace order ships it is flagged on the Unsettled Settlements report if no settlement line has matched it yet. | 7 days | 8 → 7 | Pass | 3.5 s | `oms` |
| **Store channel limit**<br>`oms.ship_rule_channel` | How order routing treats a store whose Ship channels list does not include the order's channel. Hard leaves it out of the choice; soft keeps it but picks a store that breaks fewer rules first. | hard | soft → hard | Pass | 3.1 s | `oms` |
| **Store online-orders switch**<br>`oms.ship_rule_online` | How order routing treats a store with Online orders set to No. Hard leaves it out of the choice; soft keeps it but picks a store that breaks fewer rules first. | hard | soft → hard | Pass | 3.0 s | `oms` |
| **Store daily order cap**<br>`oms.ship_rule_cap` | How order routing treats a store that has already been sent its daily cap of orders today. Hard leaves it out of the choice; soft keeps it but picks a store that breaks fewer rules first. | hard | soft → hard | Pass | 3.0 s | `oms` |
| **Store distance limit**<br>`oms.ship_rule_distance` | How order routing treats a store farther from the order's PIN than the distance limit. Hard leaves it out of the choice; soft keeps it but picks a store that breaks fewer rules first. | hard | soft → hard | Pass | 3.0 s | `oms` |
| **Farthest store to ship from**<br>`oms.ship_max_distance_km` | 0 means no limit. Distance is from the order's PIN to the store's PIN using the PIN master (PIN Code, imported by CSV); a PIN missing from the master is never held against a store. | 0 km | 1 → 0 | Pass | 3.1 s | `oms` |

### CRM

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Customer time zone**<br>`crm.time_zone` | The time zone birthdays, quiet hours and segment windows ("bought in the last 30 days") are counted in. An IANA name such as Asia/Kolkata or Asia/Dubai. | Asia/Kolkata | Asia/Dubai → Asia/Kolkata | Pass | 2.9 s | `crm` |
| **Marketing messages per customer per 24 hours**<br>`crm.limit_per_day` | Across SMS, WhatsApp and email together. A message over the limit is not sent and is recorded as CAP_REACHED. Service messages (feedback, reminders) do not count. | 2 | 3 → 2 | Pass | 2.5 s | `crm` |
| **Marketing messages per customer per 7 days**<br>`crm.limit_per_week` | Across all channels; the same rule as the 24-hour limit. | 5 | 6 → 5 | Pass | 2.5 s | `crm` |
| **Hours between two marketing messages**<br>`crm.min_gap_hours` | A second marketing message to the same customer waits at least this long after the first. | 4 | 5 → 4 | Pass | 2.5 s | `crm` |
| **Quiet hours start**<br>`crm.quiet_start` | From this time (customer time zone) no marketing message is sent; it waits until quiet hours end, or expires if its campaign ends first. | 21:00 | 22:00 → 21:00 | Pass | 3.4 s | `crm` |
| **Quiet hours end**<br>`crm.quiet_end` | Marketing messages held overnight go out from this time. | 09:00 | 08:00 → 09:00 | Pass | 2.9 s | `crm` |
| **Days a message gets credit for a bill**<br>`crm.attribution_days` | A bill is credited to the last marketing message the customer got this many days before it (once per bill; a return reduces the credit). | 7 | 8 → 7 | Pass | 3.2 s | `crm` |
| **Test numbers and emails**<br>`crm.test_allowlist` | Comma-separated phones and emails. A test send, and every send from a server that is not production, reaches only these; anyone else is recorded as NOT_ALLOWLISTED. *No safe test value: a structured text value with no default to compare. Local copy: Pass.* | (blank) | - | Not changed | - | - |
| **Roles that see full phone numbers and emails**<br>`crm.contact_access_roles` | Comma-separated role names. Every other role sees customers' phone numbers and emails masked (98******10) on screens, in exports and through the API. Administrators always see them. | Store Manager,Cashier | Store Manager → Store Manager,Cashier | Pass | 3.0 s | `crm` |
| **A campaign always needs a second person to approve it**<br>`crm.campaign_second_approver` | On: the person who submitted a campaign can never approve it, whatever Approvals > who may approve their own documents says. | false | true → false | Pass | 3.1 s | `crm` |
| **Web address for customer links**<br>`crm.public_link_base` | The address preference and feedback links in messages start with, for example https://minn.wholeops.in. Blank uses this server's own address when it is known. | (blank) | https://app.wholeops.in → (blank) | Pass | 2.6 s | `crm` |
| **Quotes expire on their valid-until date**<br>`crm.quote_expiry` | On: a quote past its valid-until date is marked Expired and cannot become an order; the deal's owner gets a reminder task 3 days before, once per quote. Revising an expired quote makes it a draft again. | false | true → false | Pass | 2.5 s | `crm` |
| **Privacy notice version**<br>`crm.notice_version` | Stored with every consent the staff record, so you can tell which notice the customer agreed to. Change it when the notice text changes. | v1 | v2 → v1 | Pass | 2.6 s | `crm` |
| **SMS cost per part**<br>`crm.sms_cost_per_part` | Used to estimate and reserve a campaign's budget; a long SMS is billed per 160-character part (70 with non-English letters). The provider's own charge replaces it when reported. | 0.25 | 0.75 → 0.25 | Pass | 2.4 s | `crm` |
| **WhatsApp cost per message**<br>`crm.whatsapp_cost` | Estimate for budget reservation; replaced by the actual charge when the provider reports it. | 0.80 | 1.3 → 0.80 | Pass | 2.9 s | `crm` |
| **Email cost per message**<br>`crm.email_cost` | Estimate for budget reservation. | 0 | 0.5 → 0 | Pass | 2.9 s | `crm` |
| **Keep message records for**<br>`crm.message_retention_months` | Message bodies and send decisions older than this are deleted by the nightly clean-up. Consent evidence is kept for as long as the customer exists. | 24 months | 26 → 24 | Pass | 2.6 s | `crm` |
| **Minutes before an unanswered send is "unknown"**<br>`crm.unknown_after_minutes` | A message handed to the provider with no answer after this long is marked Unknown and is never resent by itself; the provider's status or a later callback settles it. | 15 | 17 → 15 | Pass | 2.6 s | `crm` |
| **Service desk hours**<br>`crm.business_hours` | Ticket response and resolution times count only these hours (HH:MM-HH:MM, customer time zone). | 10:00-20:00 | 09:00-21:00 → 10:00-20:00 | Pass | 3.0 s | `crm` |
| **Service desk days**<br>`crm.business_days` | Days the desk works: 1 = Monday ... 7 = Sunday. | 123456 | 12345 → 123456 | Pass | 2.9 s | `crm` |
| **First response within**<br>`crm.ticket_first_response_hours` | A ticket not answered within this many working hours shows as late. | 4 working hours | 5 → 4 | Pass | 2.5 s | `crm` |
| **Resolve within**<br>`crm.ticket_resolution_hours` | A ticket not resolved within this many working hours shows as late. | 48 working hours | 53 → 48 | Pass | 2.9 s | `crm` |
| **Hold a code for a checkout for**<br>`crm.voucher_reservation_minutes` | While one till or the web shop holds a single-use code, no other checkout can take it. The hold lapses after this long if the sale is not finished. | 30 minutes | 33 → 30 | Pass | 3.0 s | `crm` |
| **A cancelled bill's single-use code**<br>`crm.voucher_on_cancel` | What happens to a single-use voucher code when the bill it was used on is cancelled or fully returned. | reinstate | void → reinstate | Pass | 2.9 s | `crm` |
| **Points for a successful referral**<br>`crm.referral_reward_points` | Given to the customer who referred a friend, once the friend's first bill has passed the return window (Sales & Returns > return window). | 100 | 110 → 100 | Pass | 2.4 s | `crm` |
| **Points wait for the return window**<br>`loyalty.pending_points` | On: points earned on a bill show as pending and can be redeemed only once the bill's return window (Sales & Returns) has passed; a return inside the window cancels them. Off: points can be used at once and are taken back on a return. | false | true → false | Pass | 2.5 s | `crm` |
| **Friend's welcome coupon**<br>`crm.referral_welcome_coupon` | A friend who joins with a referral code gets a coupon of this much off their next bill, sent on WhatsApp when they agreed to offers. 0: no welcome coupon. | 0 Rs | 1 → 0 | Pass | 3.2 s | `crm` |
| **Welcome coupon valid for**<br>`crm.referral_welcome_days` |  | 30 days | 33 → 30 | Pass | 3.4 s | `crm` |
| **Referrer's reward**<br>`crm.referral_reward_as` | What the customer who referred a friend gets once the friend's first bill has passed the return window: the points above, or a coupon of the value below. | points | coupon → points | Pass | 2.6 s | `crm` |
| **Referrer's coupon**<br>`crm.referral_reward_coupon` | Used when the referrer's reward is a coupon. 0: the referrer gets nothing. | 0 Rs | 1 → 0 | Pass | 3.5 s | `crm` |
| **Referrer's coupon valid for**<br>`crm.referral_reward_days` |  | 30 days | 33 → 30 | Pass | 2.9 s | `crm` |
| **Automatic WhatsApp reply**<br>`crm.whatsapp_auto_reply` | Sent once a day to a customer who writes in while nobody has taken the conversation over. Blank sends nothing. Say when someone will answer. | (blank) | Thank you for writing. We will reply within the hour. → (blank) | Pass | 2.9 s | `workflows`, `workflow-log` |
| **Days a Meta campaign gets credit for a customer's sales**<br>`crm.meta_credit_days` | A customer who first came from a Meta campaign (a lead form, or a web-shop order tagged with it) is credited with their bills and web orders for this many days. | 90 | 99 → 90 | Pass | 2.9 s | `crm` |
| **Hold code for customer holds**<br>`crm.customer_hold_code` | A Hold Code (Inventory > Hold Codes) used when a store confirms a customer's hold: the stock is then held and no till can sell it; releasing it goes through Approvals like any hold. Blank: a confirmed hold is a note that the item was set aside, and the stock … | (blank) | INSP-QHOLD → (blank) | Pass | 3.0 s | `crm`, `workflows` |
| **Customer churn threshold**<br>`crm.churn_days` | Days without a purchase after which a customer counts as churned in lifetime-value and RFM analytics. | 90 days | 99 → 90 | Pass | 3.0 s | `crm` |
| **Default lapsed-customer threshold**<br>`crm.default_lapsed_days` | Fallback inactivity period a Lapsed-Customer campaign uses when the campaign itself does not specify one. | 90 days | 99 → 90 | Pass | 3.0 s | `loyalty`, `crm` |
| **Coupons need approval**<br>`crm.voucher_approval` | On: a new coupon, or a change to a live coupon's discount, limits or dates, waits as Draft for the Voucher approval rule's approver (Settings > Approval Rules - set one first). Coupons a campaign issues follow the campaign's approval. | false | true → false | Pass | 3.0 s | `crm` |
| **Roles that see full coupon codes**<br>`crm.voucher_code_roles` | Comma list of roles. Other roles see a customer's, a campaign's or a generated coupon's code as ••••AB12 on the coupon screens; administrators always see it in full. | Store Manager | Store Manager,Cashier → Store Manager | Pass | 2.9 s | `crm` |

### Reports

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Dashboard refresh**<br>`reports.dashboard_refresh_minutes` | How often an open custom dashboard reloads its figures (Stage 100). Each result is also kept 60 seconds on the server, so many people opening one dashboard run it once. | 5 minutes | 6 → 5 | Pass | 2.8 s | `reports:exec-dashboard` |
| **Who sees the All sales dashboard**<br>`reports.ready_dashboard_roles.all_sales` | Roles that see the ready-made All sales dashboard, comma-separated. Blank, with no users named either: every role that may read its records. Admins always see it. | (blank) | Store Manager → (blank) | Pass | 2.9 s | `reports:exec-dashboard` |
| **Users who see the All sales dashboard**<br>`reports.ready_dashboard_users.all_sales` | Users (sign-in names, comma-separated) who see the ready-made All sales dashboard whatever their role. Blank, with no roles named either: everyone. Admins always see it. | (blank) | admin → (blank) | Pass | 2.9 s | `reports:exec-dashboard` |
| **Who sees the Store sales dashboard**<br>`reports.ready_dashboard_roles.sales` | Roles that see the ready-made Store sales dashboard, comma-separated. Blank, with no users named either: every role that may read its records. Admins always see it. | (blank) | Store Manager → (blank) | Pass | 2.9 s | `reports:exec-dashboard` |
| **Users who see the Store sales dashboard**<br>`reports.ready_dashboard_users.sales` | Users (sign-in names, comma-separated) who see the ready-made Store sales dashboard whatever their role. Blank, with no roles named either: everyone. Admins always see it. | (blank) | admin → (blank) | Pass | 2.9 s | `reports:exec-dashboard` |
| **Who sees the Online sales dashboard**<br>`reports.ready_dashboard_roles.online_sales` | Roles that see the ready-made Online sales dashboard, comma-separated. Blank, with no users named either: every role that may read its records. Admins always see it. | (blank) | Store Manager → (blank) | Pass | 2.9 s | `reports:exec-dashboard` |
| **Users who see the Online sales dashboard**<br>`reports.ready_dashboard_users.online_sales` | Users (sign-in names, comma-separated) who see the ready-made Online sales dashboard whatever their role. Blank, with no roles named either: everyone. Admins always see it. | (blank) | admin → (blank) | Pass | 2.5 s | `reports:exec-dashboard` |
| **Who sees the B2B sales dashboard**<br>`reports.ready_dashboard_roles.b2b_sales` | Roles that see the ready-made B2B sales dashboard, comma-separated. Blank, with no users named either: every role that may read its records. Admins always see it. | (blank) | Store Manager → (blank) | Pass | 2.5 s | `reports:exec-dashboard` |
| **Users who see the B2B sales dashboard**<br>`reports.ready_dashboard_users.b2b_sales` | Users (sign-in names, comma-separated) who see the ready-made B2B sales dashboard whatever their role. Blank, with no roles named either: everyone. Admins always see it. | (blank) | admin → (blank) | Pass | 2.4 s | `reports:exec-dashboard` |
| **Who sees the Stock dashboard**<br>`reports.ready_dashboard_roles.stock` | Roles that see the ready-made Stock dashboard, comma-separated. Blank, with no users named either: every role that may read its records. Admins always see it. | (blank) | Store Manager → (blank) | Pass | 2.9 s | `reports:exec-dashboard` |
| **Users who see the Stock dashboard**<br>`reports.ready_dashboard_users.stock` | Users (sign-in names, comma-separated) who see the ready-made Stock dashboard whatever their role. Blank, with no roles named either: everyone. Admins always see it. | (blank) | admin → (blank) | Pass | 2.8 s | `reports:exec-dashboard` |
| **Who sees the Buying dashboard**<br>`reports.ready_dashboard_roles.buying` | Roles that see the ready-made Buying dashboard, comma-separated. Blank, with no users named either: every role that may read its records. Admins always see it. | (blank) | Store Manager → (blank) | Pass | 3.5 s | `reports:exec-dashboard` |
| **Users who see the Buying dashboard**<br>`reports.ready_dashboard_users.buying` | Users (sign-in names, comma-separated) who see the ready-made Buying dashboard whatever their role. Blank, with no roles named either: everyone. Admins always see it. | (blank) | admin → (blank) | Pass | 2.5 s | `reports:exec-dashboard` |
| **Who sees the Customers dashboard**<br>`reports.ready_dashboard_roles.customers` | Roles that see the ready-made Customers dashboard, comma-separated. Blank, with no users named either: every role that may read its records. Admins always see it. | (blank) | Store Manager → (blank) | Pass | 2.5 s | `reports:exec-dashboard` |
| **Users who see the Customers dashboard**<br>`reports.ready_dashboard_users.customers` | Users (sign-in names, comma-separated) who see the ready-made Customers dashboard whatever their role. Blank, with no roles named either: everyone. Admins always see it. | (blank) | admin → (blank) | Pass | 2.8 s | `reports:exec-dashboard` |
| **Who sees the Money dashboard**<br>`reports.ready_dashboard_roles.money` | Roles that see the ready-made Money dashboard, comma-separated. Blank, with no users named either: every role that may read its records. Admins always see it. | (blank) | Store Manager → (blank) | Pass | 2.7 s | `reports:exec-dashboard` |
| **Users who see the Money dashboard**<br>`reports.ready_dashboard_users.money` | Users (sign-in names, comma-separated) who see the ready-made Money dashboard whatever their role. Blank, with no roles named either: everyone. Admins always see it. | (blank) | admin → (blank) | Pass | 2.8 s | `reports:exec-dashboard` |
| **Who sees the Owner's day dashboard**<br>`reports.ready_dashboard_roles.owners-day` | Roles that see the ready-made Owner's day dashboard, comma-separated. Blank, with no users named either: every role that may read its records. Admins always see it. | (blank) | Store Manager → (blank) | Pass | 2.9 s | `reports:exec-dashboard` |
| **Users who see the Owner's day dashboard**<br>`reports.ready_dashboard_users.owners-day` | Users (sign-in names, comma-separated) who see the ready-made Owner's day dashboard whatever their role. Blank, with no roles named either: everyone. Admins always see it. | (blank) | admin → (blank) | Pass | 2.9 s | `reports:exec-dashboard` |
| **Ask uses our AI key**<br>`reports.ask_ai` | When Ask cannot read a question, send the question to the AI portal with your own OpenRouter key (PIM › AI Photos) to pick a report and its filters. Only the question, your store names and report names are sent, never a figure; the report runs with the asker'… | false | true → false | Pass | 2.9 s | `reports:exec-dashboard` |
| **Ask's AI model**<br>`reports.ask_ai_model` | The OpenRouter model Ask uses when Ask uses our AI key is on, as maker/model (496.12). | openai/gpt-4o-mini | openai/gpt-4o → openai/gpt-4o-mini | Pass | 3.6 s | `reports:exec-dashboard` |
| **Roles that do not see vendor names**<br>`reports.hide_data.vendor` | Roles (comma-separated) whose reports and dashboards leave out vendor names - the columns, the filters and the dashboard fields. Blank: every role sees them. Admins always do. Set it per role on Settings → Roles (Hidden data). | (blank) | Cashier → (blank) | Pass | 3.0 s | `reports:exec-dashboard` |
| **Roles that do not see cost price**<br>`reports.hide_data.cost` | Roles (comma-separated) whose reports and dashboards leave out cost price - the columns, the filters and the dashboard fields. Blank: every role sees them. Admins always do. Set it per role on Settings → Roles (Hidden data). | (blank) | Cashier → (blank) | Pass | 3.0 s | `reports:exec-dashboard` |
| **Roles that do not see customer details**<br>`reports.hide_data.customer` | Roles (comma-separated) whose reports and dashboards leave out customer details - the columns, the filters and the dashboard fields. Blank: every role sees them. Admins always do. Set it per role on Settings → Roles (Hidden data). | (blank) | Cashier → (blank) | Pass | 3.5 s | `reports:exec-dashboard` |

### Procurement & GRN

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Remind the vendor before the expected delivery**<br>`procurement.vendor_reminder_days` | Days before a PO's Expected delivery date that the "PO Delivery Reminder" notification goes out (to the channel its Notification Template names), once per PO. 0 = off. | 0 days | 1 → 0 | Pass | 2.6 s | `grn`, `purchase-orders` |
| **Receipt is late after**<br>`procurement.grn_late_after_days` | Days after the PO's Expected delivery date beyond which a goods receipt is marked Late (and listed in Late and early receipts). 0 = off. | 0 days | 1 → 0 | Pass | 2.8 s | `grn`, `purchase-orders` |
| **Receipt is early before**<br>`procurement.grn_early_before_days` | Days before the PO's Expected delivery date beyond which a goods receipt is marked Early. 0 = off. | 0 days | 1 → 0 | Pass | 3.6 s | `grn`, `purchase-orders` |
| **Dates may go back at most**<br>`procurement.backdate_days` | How far back a vendor invoice date (goods receipt, vendor bill) or a PO's Expected delivery date may be. An administrator may go past it. 0 = off. | 0 days | 1 → 0 | Pass | 3.0 s | `grn`, `purchase-orders` |
| **Dates may go ahead at most**<br>`procurement.forward_date_days` | How far ahead a vendor invoice date may be. An administrator may go past it. 0 = off. | 0 days | 1 → 0 | Pass | 3.0 s | `grn`, `purchase-orders` |
| **Goods receipt not billed after**<br>`procurement.grn_unbilled_days` | Days after posting that a goods receipt with no vendor bill shows in Goods receipts not billed. 0 = off. | 0 days | 1 → 0 | Pass | 3.1 s | `grn`, `purchase-orders` |
| **Purchase requisition expires after**<br>`procurement.requisition_expiry_days` | Days after which a purchase requisition not turned into a PO is closed as Expired. 0 = off. | 0 days | 1 → 0 | Pass | 3.2 s | `grn`, `purchase-orders` |
| **A vendor quote is valid for**<br>`procurement.quote_validity_days` | Days a vendor quote stays valid when its Valid until is left blank. 0 = off. | 0 days | 1 → 0 | Pass | 3.0 s | `grn`, `purchase-orders` |
| **Allow goods to be received before the PO**<br>`procurement.goods_before_po` | On: a goods receipt with no PO is accepted when it has a reason code (Received Before PO). Its retro PO goes for approval marked Received before PO, and no bill for those goods is paid until it is approved. Off: a receipt must name a PO. | false | true → false | Pass | 3.8 s | `grn`, `purchase-orders` |
| **Retro PO due within**<br>`procurement.goods_before_po_days` | Days after a receipt with no PO by which its retro PO must be approved. After that the receipt shows as overdue on Goods received before PO. | 7 days | 8 → 7 | Pass | 3.2 s | `grn`, `purchase-orders` |
| **Show a PO rate in red when it is above the vendor's last rate by more than**<br>`procurement.last_rate_alert_pct` | Each PO line shows what the vendor was last paid for the item. A rate higher than that by more than this percent shows in red. 0 = never red. | 5 % | 5.5 → 5 | Pass | 3.2 s | `guide`, `asn` |
| **Ask for a reason when a bill changes an item's rate by more than**<br>`procurement.price_jump_percent` | A matched bill sets the item's purchase rate. A change (up or down) above this percent holds the bill until it carries a reason. 0 = never asks. | 0 % | 0.5 → 0 | Pass | 3.0 s | `finance`, `vendor-invoices` |
| **Remind approvers of a waiting PO after**<br>`procurement.po_approval_reminder_hours` | Hours a purchase order waits for approval before the "PO Approval Reminder" notification goes out, once. 0 = off. | 0 hours | 1 → 0 | Pass | 3.0 s | `grn`, `purchase-orders` |
| **Escalate a waiting PO after**<br>`procurement.po_approval_escalation_hours` | Hours a purchase order waits for approval before the "PO Approval Escalation" notification goes out, once. 0 = off. | 0 hours | 1 → 0 | Pass | 3.0 s | `grn`, `purchase-orders` |
| **Tell the buyer about rejected quantity**<br>`procurement.notify_buyer_on_rejection` | On: when a goods receipt is posted with rejected quantity, the "GRN Rejected Qty" notification goes out for the buyer who raised its PO. | false | true → false | Pass | 3.0 s | `prefix-configs`, `approval-rules` |
| **Tell the buyer before a vendor agreement ends**<br>`procurement.vendor_agreement_expiry_alert_days` | Days before a vendor agreement ends that the "Vendor Agreement Expiring" notification goes out, once. 0 = off. | 7 days | 8 → 7 | Pass | 3.0 s | `grn`, `purchase-orders` |

### Stock Transfer

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Transfer in transit too long after**<br>`transfers.in_transit_alert_days` | Days after dispatch that a transfer not yet received is flagged (the "Transfer In Transit Overdue" notification) and listed in Transfers in transit too long. 0 = off. | 0 days | 1 → 0 | Pass | 3.0 s | - |

### GST & Compliance

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Mark vendor invoices past the input credit deadline**<br>`procurement.itc_deadline_warning` | On: a vendor invoice of one financial year entered after 30 November of the next is marked - its input tax credit cannot be claimed (CGST Act Section 16(4)) - and listed in Input credit past its deadline. | false | true → false | Pass | 2.7 s | - |

### Inventory

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **E-way bill needed above (consignment value)**<br>`gst.ewb_threshold` | A delivery challan whose goods are worth more than this is marked as needing an e-way bill. Job work sent to another state needs one whatever the value. | 50000 ₹ | 55000 → 50000 | Pass | 2.6 s | `inventory`, `transfers` |
| **E-way bill provider**<br>`gst.ewb_provider` | Who generates e-way bills from the E-Way Bills screen. Until a provider is connected, generate each bill on the e-way bill portal and use Record from portal so the register and the expiry watch still know it. | (blank) | fake → (blank) | Pass | 3.0 s | `inventory`, `transfers` |
| **HSN codes that need no e-way bill**<br>`gst.ewb_exempt_hsn` | Comma-separated HSN codes (or their first digits) your goods are exempt for (Rule 138(14)); their value is left out of the consignment value. Services (HSN 99...) never need one. | (blank) | 0101 → (blank) | Pass | 3.0 s | `inventory`, `transfers` |
| **New items need approval before they are sold**<br>`inventory.item_release_approval` | On: an item made on the Item screen starts as Draft and goes to the Item approval rule's approver (Settings > Approval Rules - set one first); it can be sold once approved, and is Blocked if rejected. Items made by a PO, a goods receipt or the bulk upload are… | false | true → false | Pass | 3.0 s | `prefix-configs`, `approval-rules` |
| **Buy in packs, stock in pieces**<br>`inventory.pack_units` | On: an item can have a purchase unit (a pack of 12), and the PO and GRN lines can be keyed in packs. Stock, cost and the bill count pieces. An item's stock unit locks after its first movement. Off: quantities are in stock units only. | false | true → false | Pass | 3.0 s | `guide`, `asn` |
| **Hold a piece for a customer**<br>`inventory.piece_holds` | On: a serial piece can be held for a named customer, with an optional advance and expiry day. The till and picking skip a held piece for anyone else. Off: no holds can be placed. | false | true → false | Pass | 3.0 s | `inventory`, `transfers` |
| **Draft markdown plans from aged stock**<br>`inventory.aged_markdown_drafts` | Markdowns › From aged stock drafts one plan per store. Nothing is scheduled until a person does it. | true | false → true | Pass | 3.7 s | `inventory`, `transfers` |
| **Aged means no GRN for**<br>`inventory.aged_markdown_days` | Days since the item's last GRN into the store. | 90 days | 99 → 90 | Pass | 3.1 s | `inventory`, `transfers` |
| **Markdown on a drafted plan**<br>`inventory.aged_markdown_percent` | The percent off a drafted plan starts with. The plan can be changed before it is scheduled. | 20 % off | 22 → 20 | Pass | 3.0 s | `inventory`, `transfers` |
| **Season buy: end-of-season value**<br>`planning.season_salvage_pct` | What an unsold piece fetches after the season, as a per cent of its cost. | 30 % | 33 → 30 | Pass | 3.0 s | `inventory`, `transfers` |
| **Planning: nightly run**<br>`planning.run_enabled` | Runs network planning once a night. Run now works either way. | false | true → false | Pass | 3.0 s | `inventory`, `transfers` |
| **Planning: hour of the nightly run**<br>`planning.run_hour` | Hour of day, your business time. | 2 | 3 → 2 | Pass | 3.0 s | `inventory`, `transfers` |
| **Planning: pilot legal entity**<br>`planning.pilot_entity` | Code of the legal entity the run plans. Blank plans every entity, each on its own. | (blank) | LegalEntity/HQ/2026/000001 → (blank) | Pass | 3.0 s | `inventory`, `transfers` |
| **Planning: oldest Unicommerce stock feed**<br>`planning.feed_max_age_hours` | A store whose Unicommerce stock is older than this is held. 0 skips the check. | 24 hours | 26 → 24 | Pass | 3.0 s | `inventory`, `transfers` |
| **Planning: lead time when none is measured**<br>`planning.default_lead_days` |  | 7 days | 8 → 7 | Pass | 3.1 s | `inventory`, `transfers` |
| **Planning: review period when a policy leaves it blank**<br>`planning.default_review_days` |  | 7 days | 8 → 7 | Pass | 3.0 s | `inventory`, `transfers` |
| **Planning: launch ramp**<br>`planning.launch_ramp` | Percent of the analogue's sales, per two weeks after launch. | 60,80,100 | 50,75,100 → 60,80,100 | Pass | 3.1 s | `inventory`, `transfers` |
| **Planning: outlier day above**<br>`planning.outlier_factor` | A day selling more than this is left out of the forecast. | 5 x a usual day | 5.5 → 5 | Pass | 3.0 s | `inventory`, `transfers` |
| **Planning: service target**<br>`planning.service_target` | Used by a Computed safety stock whose policy sets no target. | 95 % | 85.5 → 95 | Pass | 3.0 s | `inventory`, `transfers` |
| **Transfer lanes: near up to**<br>`planning.lane_near_km` |  | 50 km | 55 → 50 | Pass | 3.0 s | `inventory`, `transfers` |
| **Transfer lanes: mid up to**<br>`planning.lane_mid_km` |  | 300 km | 330 → 300 | Pass | 3.2 s | `inventory`, `transfers` |
| **Transfer lanes: cost per piece, near**<br>`planning.lane_cost_near` |  | 20 ₹ | 22 → 20 | Pass | 2.9 s | `inventory`, `transfers` |
| **Transfer lanes: cost per piece, mid**<br>`planning.lane_cost_mid` |  | 40 ₹ | 44 → 40 | Pass | 3.0 s | `inventory`, `transfers` |
| **Transfer lanes: cost per piece, far**<br>`planning.lane_cost_far` | Also used when the distance is not known. | 80 ₹ | 88 → 80 | Pass | 3.4 s | `inventory`, `transfers` |
| **Stock health: slow after**<br>`planning.age_slow_days` |  | 90 days | 99 → 90 | Pass | 3.0 s | `inventory`, `transfers` |
| **Stock health: dead after**<br>`planning.age_dead_days` |  | 180 days | 198 → 180 | Pass | 3.1 s | `inventory`, `transfers` |
| **Planning: outcome window**<br>`planning.outcome_days` | How long after a move the outcome report looks for its sales. | 30 days | 33 → 30 | Pass | 3.3 s | `inventory`, `transfers` |
| **Planning: history kept for forecasts**<br>`planning.history_days` |  | 400 days | 440 → 400 | Pass | 3.6 s | `inventory`, `transfers` |
| **Planning: one tag marks**<br>`planning.tag_marks` | One piece makes the readiness check compare in-stock serials with on hand. | Combination | Piece → Combination | Pass | 2.9 s | `inventory`, `transfers` |
| **Transfers between legal entities**<br>`inventory.cross_entity_transfer` | Each receipt books an intercompany sale at cost. | Warn | Refuse → Warn | Pass | 3.6 s | `inventory`, `transfers` |
| **Open-to-buy: buyer role**<br>`planning.otb_approver_role` | Approves a planned buy over its budget. Blank: administrators. | (blank) | Store Manager → (blank) | Pass | 3.1 s | `inventory-planning`, `inventory` |
| **Till and reserved stock**<br>`inventory.reserved_stock_sales` | A till sale or an invoice that needs stock an order has reserved at that store. Keep for orders refuses it. Take it sells the piece, and the order moves to another store or waits for stock. | keep | take → keep | Pass | 3.0 s | `pos`, `workflows` |
| **Moves and reserved stock**<br>`inventory.reserved_stock_moves` | A stock move, transfer, challan, issue, vendor return or production that needs stock an order has reserved at that store. Keep for orders offers the free quantity. Take it takes the piece, and the order moves to another store or waits for stock. | keep | take → keep | Pass | 3.0 s | `transfers`, `stock-locations` |
| **Online reservation hold**<br>`inventory.reservation_ttl_seconds` | How long an online/channel stock reservation is held before it expires and the stock is released back to available. | 86400 seconds | 95040 → 86400 | Pass | 3.0 s | `oms`, `workflows` |
| **Store range**<br>`inventory.assortment_enforce` | A store or channel with range rows warns or refuses items outside its range on a new PO, a transfer in, a sale and a channel order. Stores with no rows are never checked. | off | warn → block → off | Pass | 3.0 s, 3.1 s | `inventory`, `transfers` |
| **Generate barcodes at**<br>`inventory.barcode_generate_at` | When a SKU's permanent barcode is issued automatically. A barcode you type or scan yourself is always kept. | sku_create | grn → off → sku_create | Pass | 3.0 s, 3.0 s | `asn`, `purchase-orders` |
| **New barcode for each receipt date**<br>`inventory.barcode_per_receipt_date` | For stock you age or rotate by arrival date. Every dated barcode still scans as its SKU, and is listed under Setup > Item Barcode. | no | yes → no | Pass | 3.4 s | `asn`, `purchase-orders` |
| **Barcode length**<br>`inventory.barcode_length` | Digits in a new generated barcode. A category can set its own length. Receipt-date barcodes stay 13 digits. | 8 | 13 → 6 → 8 | Pass | 3.0 s, 3.1 s | `inventory`, `transfers` |
| **Stores that give every piece its own code**<br>`inventory.piece_codes_stores` | Blank is off. Type all, or store codes separated by commas. A goods receipt at those stores then gives each accepted piece of an item type marked Code for every piece received its own serial code, and its stickers print that code. | (blank) | GUIDE-TS → (blank) | Pass | 3.0 s | `rf-traceability` (changed), `inventory` |
| **GRN batch numbers**<br>`inventory.grn_batch_number` | How a GRN line left without a batch number gets one. An Item Type or an Item can choose differently. A typed number is always kept, and a batch-tracked item always needs the lot from the carton. The number's look is the GRNBatchSeq number series. | per_grn_sku | per_grn_line → per_sku_day → off → per_grn_sku | Pass | 3.0 s, 3.0 s, 3.0 s | `asn`, `purchase-orders` |
| **Traceability for new items**<br>`inventory.default_tracking_mode` | What a new item is set to unless it chooses otherwise. Changing this does not change items that already exist. | None | Batch → Serial → Batch and Serial → None | Pass | 3.2 s, 2.8 s, 3.2 s | `asn`, `purchase-orders` |
| **Shelf life for new items**<br>`inventory.default_shelf_life_days` | The standard shelf life a new item starts with. 0 = no shelf life. Each item can change its own. | 0 days | 1 → 0 | Pass | 3.1 s | `inventory`, `transfers` |
| **Minimum shelf life left on receipt, for new items**<br>`inventory.default_min_shelf_life_on_receipt_days` | A GRN refuses stock with less life left than this. 0 = no check. Each item can change its own. | 0 days | 1 → 0 | Pass | 3.1 s | `inventory`, `transfers` |
| **Minimum shelf life left when picked, for new items**<br>`inventory.default_min_shelf_life_on_pick_days` | Picking skips stock with less life left than this. 0 = no check. Each item can change its own. | 0 days | 1 → 0 | Pass | 3.5 s | `inventory`, `transfers` |
| **Item name order**<br>`inventory.item_name_order` | How an item name is built from its category and type. Switching renames every item name still built the old way, and the designs and items named from it; switching back renames them back. A name typed by hand and bills already printed are not changed. *Not changed on the live site: renames every item, design and item name of the business on each change. Tested on the local copy. Local copy: Pass (200 item names checked: the same after switching there and back.).* | category_type | - | Not changed | - | - |
| **Item alias short forms**<br>`inventory.item_alias_short_forms` | Word=Short pairs, separated by commas. An item alias (14 characters at most, printed on stickers) uses them when the item name is too long: Necklace Antique becomes Necklace Antq. | Antique=Antq, Zircon=Zirc, Mangalsutra=Mangsutra, Mangalsuthra=Mangsutra, Managalsutra=Mangsutra | Antique=Antq, Zircon=Zirc, Mangalsutra=Mangsutra, Mangalsuthra=Mangsutra, Managalsutra=Mangsutra, Bracelet=Brclt → Antique=Antq, Zircon=Zirc, Mangalsutra=Mangsutra, Mangalsuthra=Mangsutra, Managalsutra=Mangsutra | Pass | 3.0 s | `asn`, `purchase-orders` |
| **Attributes follow the item's type**<br>`inventory.attribute_type_mapping` | Off: every attribute and value is offered for every item. On: an item, a PO line and a GRN line offer only the attributes and values mapped to the item's type (or its category) - set on each Product Type and Category. A type with nothing mapped still offers e… | false | true → false | Pass | 3.1 s | `asn`, `purchase-orders` |
| **A second admin approves item treatment corrections**<br>`inventory.treatment_correction_second_admin` | Off: an admin's correction of an item's stock tracking, valuation or accounting (after it has stock) applies once they confirm it. On: it waits for another admin's approval. | false | true → false | Pass | 3.0 s | `asn`, `purchase-orders` |
| **Transfer direct-approval limit**<br>`inventory.transfer_direct_approval_limit` | A stock transfer valued below this amount (at item cost) can be approved by a Store Manager of the sending or receiving store without a second person. 0 sends every transfer for approval by someone other than its creator. | 0 ₹ | 0.5 → 0 | Pass | 3.0 s | `transfers`, `inventory` |
| **Simple transfers**<br>`inventory.simple_transfers` | On: Create Transfer sends the stock straight to the other store - no approval, no Pack or Dispatch step - and the other store receives it in one click. Off: every transfer is approved, then dispatched, then received. | false | true → false | Pass | 3.0 s | `pos`, `profile` |

### Platform

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Ask before saving a value far from its own history**<br>`platform.unusual_value_warnings` | A quantity, rate, discount, amount or account far from the usual asks "Save anyway?". It never stops a save. | true | false → true | Pass | 3.0 s | `system-status` |
| **Far from the usual means more than this many times it**<br>`platform.unusual_value_band` | 3: above three times the usual or below a third of it, and outside every recent value. | 3 x | 3.5 → 3 | Pass | 3.0 s | `system-status` |
| **Reasons must be picked from the reason codes**<br>`reasons.codes_required` | When on, a rejected or damaged GRN line, a purchase or sales return, a price override above the discount reason limit and a reprint all need a reason code (Setup > Reason Codes) - a typed reason alone is refused. When off, the code is offered and a typed reas… | false | true → false | Pass | 2.6 s | `stock-requests`, `transfers` |
| **Company name in the header**<br>`platform.company_name` | Shown beside the Wholeops logo and in the browser tab's title, so everyone sees whose ERP this is. Blank uses the brand name on prints; with neither, nothing is shown. | (blank) | (GUIDE 628) → (blank) | Pass | 2.6 s | `pos`, `profile` |
| **Default list page size**<br>`platform.default_list_limit` | How many rows a list endpoint returns when the caller requests no explicit limit, so a list can never be unbounded. | 500 rows | 550 → 500 | Pass | 3.1 s | `reports`, `inventory` |
| **Collect Myntra market prices**<br>`platform.market_harvest_myntra` | When on, an admin can start a slow, robots.txt-respecting collection of public Myntra prices from PIM > Reports. Turning it on means this client accepts Myntra's terms risk. | false | true → false | Pass | 3.0 s | `pim`, `system-status` |
| **Myntra pages per run**<br>`platform.market_harvest_max_pages` | Hard cap on pages fetched from Myntra in one run. Pages already saved for the day do not count. | 20 pages | 22 → 20 | Pass | 2.9 s | `pim`, `system-status` |
| **Seconds between Myntra requests**<br>`platform.market_harvest_interval_seconds` | One request at a time, never closer together than this. Never below 5. | 5 seconds | 6 → 5 | Pass | 3.0 s | `pim`, `system-status` |
| **Maximum list page size**<br>`platform.max_list_limit` | Hard cap on the page size a caller may explicitly request. Raising it materially increases per-request memory. | 1000 rows | 1100 → 1000 | Pass | 3.5 s | `reports`, `inventory` |
| **Concurrent requests per tenant**<br>`platform.per_tenant_max_concurrent_requests` | How many requests one tenant may have in flight at once before further ones are shed, so a single tenant cannot starve the others. | 15 requests | 17 → 15 | Pass | 3.0 s | `prefix-configs`, `approval-rules` |
| **Concurrent requests, whole server**<br>`platform.global_max_concurrent_requests` | How many ordinary requests all clients together may have in flight at once. Keep it below the database pool (50) so sign-in and health always find a connection. Past three quarters of it, a client at its fair share waits while others under theirs still get in. | 44 requests | 48 → 44 | Pass | 3.0 s | `system-status` |
| **Server cost a month**<br>`platform.monthly_server_cost` | What hosting costs a month, for Server load's cost per client and per 1,000 transactions (370.14). 0 hides them. Read from the default client. | 0 rupees | 1 → 0 | Pass | 3.0 s | `control-panel`, `system-status` |
| **Database statement timeout**<br>`platform.db_statement_timeout_seconds` | Cancel any database statement that runs longer than this. 0 is off. Reports keep their own five-minute limit; migrations and backups are never cut. | 0 seconds | 1 → 0 | Pass | 3.0 s | `system-status` |
| **Alert when free disk is below**<br>`platform.disk_free_alert_percent` | Page the operator once a day while the server's disk has less than this much free. 0 is off. Read from the default client. | 0 percent | 1 → 0 | Pass | 3.0 s | `system-status` |
| **Alert when the WAL is larger than**<br>`platform.wal_size_alert_gb` | Page the operator once a day while the database's write-ahead log is larger than this. 0 is off. Read from the default client. | 0 GB | 1 → 0 | Pass | 2.7 s | `system-status` |
| **CSV import batch size**<br>`platform.import_batch_rows` | How many CSV rows share one database transaction during a bulk import. Larger batches import faster but hold locks longer. | 500 rows | 550 → 500 | Pass | 2.5 s | `system-status` |
| **Maximum rows for a scheduled report or dashboard**<br>`platform.max_sync_report_rows` | Row limit for scheduled reports, dashboards and drill-downs (REPORT-0161). On-screen pages and exports go to 20,000 rows. | 5000 rows | 5500 → 5000 | Pass | 3.7 s | `reports`, `inventory` |
| **Maximum CSV import rows**<br>`platform.max_import_rows` | Row count above which a bulk CSV/template import is rejected outright rather than partially processed (DATAIM-0189). | 20000 rows | 22000 → 20000 | Pass | 3.0 s | `crm`, `pim` |
| **Maximum rows in a large staged import**<br>`platform.max_staged_import_rows` | Row count above which a large file sent in pieces to Data › Staged import stops with DATAIM-0189 (297.2). The direct import keeps its own limit. | 10000000 rows | 11000000 → 10000000 | Pass | 2.9 s | `system-status` |
| **Report export job retention**<br>`platform.report_export_retention_days` | How long a completed or failed report export job's stored CSV is kept before being swept, so an export nobody downloads doesn't grow the documents table forever. | 7 days | 8 → 7 | Pass | 2.5 s | `system-status` |
| **Default maximum field length**<br>`platform.field_max_length` | Blanket per-field character cap applied to any document field that does not declare its own stricter limit. | 10000 characters | 11000 → 10000 | Pass | 2.6 s | `system-status` |
| **Competitor undercut alert threshold**<br>`market.undercut_threshold_pct` | Alert when the cheapest competitor observation is at least this far below our last transacted price. 0 disables competitor undercut alerts. | 0 % | 0.5 → 0 | Pass | 2.5 s | `system-status` |
| **Public API requests per minute per credential**<br>`platform.public_api_rate_limit_per_minute` | Burst budget for one public API credential. Exceeding it returns 429 with Retry-After; it does not affect internal application requests. | 120 requests | 132 → 120 | Pass | 3.0 s | `workflows`, `workflow-log` |
| **Public API daily quota per credential**<br>`platform.public_api_daily_quota` | How many public API calls one credential may make between midnights (server time). Counted from the API traffic log, so it survives a restart. | 50000 requests | 55000 → 50000 | Pass | 3.0 s | `workflows`, `workflow-log` |
| **Public API traffic log retention**<br>`platform.public_api_log_retention_days` | How long per-credential API traffic rows are kept before the sweeper deletes them. Must exceed one day or the daily quota loses its history. | 30 days | 33 → 30 | Pass | 3.0 s | `system-status` |
| **Idempotency key retention**<br>`platform.public_api_idempotency_retention_hours` | How long a completed public API idempotency key can still replay its stored response. After this window the same key is treated as a new request. | 24 hours | 26 → 24 | Pass | 2.9 s | `system-status` |
| **Async job history retention**<br>`platform.job_runner_retention_days` | How long a completed, dead-lettered or cancelled async job (Stage 38.6) stays visible in the job history before the hourly sweeper deletes it. Jobs still Pending or Leased are never swept. | 30 days | 33 → 30 | Pass | 2.5 s | `system-status` |
| **Import file retention**<br>`platform.import_file_retention_days` | How long raw import files are kept: the CSVs a scheduled import moved into its drop folder's imported/ and failed/ subfolders, an import job's stored failed rows and error file, and a Bulk Billing run's Excel file (its counts, totals and source lineage stay).… | 0 days | 1 → 0 | Pass | 2.5 s | `system-status` |
| **Integration and hook log retention**<br>`platform.integration_log_retention_days` | How long sent integration events, the integration event log, the extension hook call log, sent CleverTap events and the PIM channel publish log are kept before the hourly sweep deletes them (Stage 47.18.3, 49.18.2). Events not yet sent are never swept. 0 keep… | 90 days | 99 → 90 | Pass | 2.6 s | `system-status` |
| **System error log retention**<br>`platform.error_log_retention_days` | How long system error log rows (the Activity Log's errors) are kept before the hourly sweep deletes them (Stage 49.18.2). 0 keeps everything (a hold). A client under legal hold keeps every log whatever this says. | 180 days | 198 → 180 | Pass | 2.9 s | `system-status` |
| **Outside calls**<br>`platform.outside_calls` | Off stops this client's calls to other systems. Channel publishes and courier bookings are refused (publishes wait, Queued, until this is back on); plain reads of orders and tracking still run. Extension hooks are not called - a before-save hook then stops th… | true | false → true | Pass | 2.6 s | `system-status` |
| **Require a sandbox rehearsal**<br>`platform.require_rehearsal` | Off: switching on a connector, courier or CleverTap credential that no sandbox has rehearsed in the last 90 days is allowed and recorded as a warning in the Activity Log. On: it is refused until a sandbox has stopped a connector call. New clients start On; ex… | false | true → false | Pass | 2.7 s | `prefix-configs`, `approval-rules` |
| **Async job queue alert depth**<br>`ops.async_job_queue_depth_alert` | Alert operations when this tenant has at least this many due, pending async jobs. | 100 ready jobs | 110 → 100 | Pass | 3.0 s | `system-status` |
| **Async job queue oldest-age alert**<br>`ops.async_job_queue_wait_seconds_alert` | Alert operations when the oldest due, pending async job has waited this many seconds. | 600 seconds | 660 → 600 | Pass | 3.0 s | `system-status` |

### Expenses

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Net open advance when paying a claim**<br>`expense.net_employee_advance` | Ask 170.30: paying an expense claim first clears the employee's open advance (Dr expense / Cr advance) and pays only the rest from the bank. Off: claims are paid in full from the bank, as before. | false | true → false | Pass | 3.0 s | `expenses` |
| **Claim over its category limit**<br>`expense.limit_action` | Ask 170.29: what happens to an expense claim over the limit set on its category (or on its claimant's grade). approval: it goes to the approver role named below. refuse: it cannot be saved. Categories with no limit are not affected. | approval | refuse → approval | Pass | 3.0 s | `expenses` |
| **Approver for an over-limit claim**<br>`expense.over_limit_approver_role` | Ask 170.29: the role that approves a claim over its category limit when the setting above is approval. | Super Admin | Store Manager → Super Admin | Pass | 3.0 s | `expenses` |

### Finance

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Bills without a PO**<br>`finance.expense_bills` | A vendor's bill for rent, repairs or services can be entered by expense account, with GST, cost centre and TDS, and paid like any bill. | false | true → false | Pass | 3.1 s | `finance`, `vendor-invoices` (changed) |
| **Post bank lines by themselves**<br>`finance.bank_autopost` | On: every hour bank lines are matched, own transfers paired, lines a saved rule fits posted, and the rest that past lines explain sent to Approvals. | false | true → false | Pass | 2.6 s | `finance`, `vendor-invoices` |
| **GST in card / UPI fees**<br>`finance.settlement_fee_gst_percent` | GST rate inside the acquirer's fee on a card or UPI payout. Above 0, that part posts to GST input credit (1500). | 0 % | 1 → 0 | Pass | 3.2 s | `finance`, `vendor-invoices` |
| **Watch the books for gaps**<br>`finance.exceptions_auto` | On: every hour each gap in the books becomes an exception with an owner and a due date; one still open when due goes to Approvals. | false | true → false | Pass | 3.1 s | `reports`, `inventory` |
| **Gap after**<br>`finance.exception_after_days` | How old an unmatched bank line or a sale held offline is before it becomes an exception. | 2 days | 3 → 2 | Pass | 3.0 s | `finance` |
| **Days to fix an exception**<br>`finance.exception_due_days` | An exception still open after this goes to its owner's Approvals. | 2 days | 3 → 2 | Pass | 2.6 s | `finance` |
| **Suspense and clearing accounts**<br>`finance.suspense_accounts` | Account codes, comma separated, that should come back to nil. | 1101,1102,2110,2620 | 1101,1102,2110 → 1101,1102,2110,2620 | Pass | 3.0 s | `finance` |
| **Suspense older than**<br>`finance.suspense_days` | A balance on those accounts not cleared after this becomes an exception. | 7 days | 8 → 7 | Pass | 3.0 s | `finance` |
| **Owner of store gaps**<br>`finance.exception_owner_store` | Tills left open and sales held offline. | Store Manager | Admin → Accountant → Store Manager | Pass | 3.0 s, 3.0 s | `finance` |
| **Owner of book gaps**<br>`finance.exception_owner_books` | Bank lines, suspense balances, bills not in the ledger and entries that failed to post. | Admin | Store Manager → Accountant → Admin | Pass | 3.0 s, 3.1 s | `finance` |
| **Close the month by itself**<br>`finance.month_close_auto` | On: after a period ends the system checks the close tasks, signs the ones that pass and sends one close request to Approvals. | false | true → false | Pass | 3.1 s | `finance`, `vendor-invoices` |
| **Send the month's close on day**<br>`finance.month_close_day` | Day of the next month the close request is sent. | 1 | 2 → 1 | Pass | 3.4 s | `finance` |
| **Name the source line on GL rows**<br>`finance.gl_source_line` | On: a sales invoice posts one ledger row per account per invoice line, each naming its line, so GL Drill-down shows the line. Off: one row per account, as before. | false | true → false | Pass | 2.8 s | `finance` |
| **Refuse an export under LUT without a valid LUT**<br>`finance.require_lut_for_export` | Ask 170.37: an invoice with export type "Export under LUT" is refused when the LUT register has no active LUT covering the invoice date. Off: the register is only a record. | false | true → false | Pass | 3.0 s | `finance` |
| **GSTR-2B match: amount tolerance**<br>`finance.gstr2b_amount_tolerance` | Ask 170.36: a vendor bill within this many rupees of its GSTR-2B line (invoice value and tax) counts as Matched. | 1 rupees | 1.5 → 1 | Pass | 3.0 s | `finance` |
| **GSTR-2B match: date tolerance**<br>`finance.gstr2b_date_tolerance_days` | Ask 170.36: a bill whose number differs from the 2B line still matches when supplier, amount and date (within this many days) agree. | 3 days | 4 → 3 | Pass | 3.0 s | `finance` |
| **GST credit eligibility and rate by price**<br>`finance.itc_eligibility` | A purchase line can be marked Blocked so its GST stays in cost, not input credit; an HSN row can set the GST rate by unit price. | false | true → false | Pass | 3.1 s | `finance`, `vendor-invoices` |
| **Recognise project revenue monthly**<br>`projects.revenue_recognition` | Ask 170.33: each month, a project set to a revenue method books its earned revenue against what was billed (unbilled revenue or deferred revenue). Off: nothing is booked. | false | true → false | Pass | 3.0 s | `doctype-table` (off here), `doctype-builder` |
| **Functional (reporting) currency**<br>`finance.functional_currency` | The ISO currency code every ledger posting, report and approval threshold is expressed in. Documents may be transacted in other currencies and are converted to this one at their exchange rate. *Not changed on the live site: every report would show another currency while it is changed. Tested on the local copy. Local copy: Pass.* | INR | - | Not changed | - | - |
| **FX revaluation rate type**<br>`finance.fx_revaluation_rate_type` | The exchange-rate type used to restate open foreign-currency receivables and payables at a period end. Changing it does not alter revaluations already posted. | Closing | Spot → Average → Closing | Pass | 2.9 s, 2.5 s | `finance` |
| **Dunning reminder threshold**<br>`finance.dunning_reminder_days` | An Approved SalesInvoice with a due_date this many days in the past gets a Reminder notification. | 7 days | 8 → 7 | Pass | 3.0 s | `finance` |
| **Dunning escalation threshold**<br>`finance.dunning_escalation_days` | An Approved SalesInvoice this many days past due_date gets an Escalation notification instead of a Reminder. | 30 days | 33 → 30 | Pass | 3.0 s | `finance` |
| **Lock a month after GSTR-1**<br>`finance.lock_after_gstr1` | On: a month marked GSTR-1 filed refuses new sales postings and cancellations dated in it; credit and debit notes still work. | false | true → false | Pass | 3.1 s | `finance` |
| **Set-off clearing account**<br>`finance.setoff_clearing_account` | Account code a customer-vendor set-off posts through. Blank: set-off is off. | (blank) | 2620 → (blank) | Pass | 3.0 s | `finance`, `vendor-invoices` |

### Procurement

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Goods receipt: same price within**<br>`grn.steps.same_price_tolerance` | At Price check, a line whose GRN price is within this many rupees of the item's previous purchase price goes to Same price. 0 means equal to the paisa. | 0 ₹ | 0.5 → 0 | Pass | 3.0 s | `rf-traceability`, `workflows` |
| **Goods receipt: blind count**<br>`grn.steps.blind_count` | When on, the person receiving does not see the PO quantity - they count what arrived. Verify still shows it. | false | true → false | Pass | 3.0 s | `asn`, `purchase-orders` |
| **Goods receipt: suggested MRP markup**<br>`grn.steps.mrp_markup_pct` | The suggested MRP at the MRP step is cost plus this markup plus GST, rounded to the price ending below. A category's own MRP markup (Setup > Category) wins over this one. | 100 % | 110 → 100 | Pass | 3.5 s | `rf-traceability`, `workflows` |
| **Goods receipt: suggested MRP ending**<br>`grn.steps.mrp_price_ending` | How the suggested MRP is rounded up at the MRP step. | 99 | 49 → 9 → 0 → none → 99 | Pass | 3.0 s, 3.0 s, 3.0 s, 3.6 s | `rf-traceability`, `workflows` |
| **Goods receipt: who may verify (step 2)**<br>`grn.steps.verify_roles` | Role names, separated by commas. Blank lets every role that can edit goods receipts do it - a small shop gives every step to one person. | (blank) | Store Manager → (blank) | Pass | 3.0 s | `purchase-orders`, `grn` |
| **Goods receipt: who may price check (step 3)**<br>`grn.steps.price_roles` | Role names, separated by commas. Blank lets every role that can edit goods receipts do it - a small shop gives every step to one person. | (blank) | Store Manager → (blank) | Pass | 3.0 s | `purchase-orders`, `grn` |
| **Goods receipt: who may set MRP and post (step 4)**<br>`grn.steps.post_roles` | Role names, separated by commas. Blank lets every role that can edit goods receipts do it - a small shop gives every step to one person. | (blank) | Store Manager → (blank) | Pass | 2.9 s | `purchase-orders`, `grn` |
| **Goods receipt: who may pay the vendor (step 5)**<br>`grn.steps.pay_roles` | Role names, separated by commas. Blank lets every role that can edit goods receipts do it - a small shop gives every step to one person. | (blank) | Store Manager → (blank) | Pass | 3.0 s | `purchase-orders`, `grn` |
| **Goods receipt: who may correct after posting**<br>`grn.steps.correct_roles` | Role names, separated by commas. Blank lets every role that can edit goods receipts do it - a small shop gives every step to one person. | (blank) | Store Manager → (blank) | Pass | 3.0 s | `purchase-orders`, `grn` |
| **PO commercial terms are required for approval**<br>`procurement.po_terms_required` | On: a purchase order cannot go for approval (or be approved) without its payment term, delivery terms, expected delivery date and who pays the freight, and not after its quote's validity date. Drafts never need them. | false | true → false | Pass | 3.9 s | `purchase-orders`, `grn` |
| **Email approved POs to the vendor**<br>`procurement.po_mail_on_approval` | On: an approved purchase order is emailed to the vendor's email at once, with its lines, delivery and terms, and with the vendor link when that is on. Needs the server's mail account. | false | true → false | Pass | 3.0 s | `purchase-orders`, `grn` |
| **Vendor invoice 3-way match tolerance**<br>`procurement.vendor_invoice_tolerance_percent` | How far a vendor invoice may differ from the PO/GRN value before it is held for review instead of auto-matched. | 2 % | 2.5 → 2 | Pass | 3.0 s | `finance`, `vendor-invoices` |
| **Purchase Order edit window**<br>`procurement.po_edit_window_days` | How many days after creation a Purchase Order may still be edited. 0 means no time limit (the existing approval and post-receipt rules still apply). | 0 days | 1 → 0 | Pass | 3.2 s | `purchase-orders`, `grn` |
| **GRN edit window**<br>`procurement.grn_edit_window_days` | How many days after creation a Goods Receipt Note may still be edited. 0 means no time limit. | 0 days | 1 → 0 | Pass | 2.8 s | `purchase-orders`, `grn` |
| **Purchase Order auto-cancel**<br>`procurement.po_auto_cancel_days` | How many days after approval an Approved Purchase Order stays open. Then, checked every hour: with nothing received it is cancelled; partly received, its open balance is short-closed (rejected goods go on a draft purchase return). Already-older POs are handle… | 0 days | 1 → 0 | Pass | 3.0 s | `purchase-orders`, `grn` |
| **Purchase return window**<br>`procurement.purchase_return_window_days` | How many days after a goods receipt its accepted stock may still be returned to the vendor (PURCHA-0620). Rejected and damaged goods can always be returned. 0 = no limit. | 0 days | 1 → 0 | Pass | 3.0 s | `asn`, `purchase-orders` |
| **Vendor link on purchase orders**<br>`procurement.vendor_link` | Lets you send a vendor a link to one purchase order (14 days, no login): they propose a quantity or date per line and send an invoice file for you to review. Overdue lines are mailed to the vendor with the link, once a week. | false | true → false | Pass | 3.5 s | `purchase-orders`, `grn` |
| **Vendor GSTIN required**<br>`procurement.vendor_gstin_required` | On: a vendor is saved only with its GSTIN, or URP if not registered for GST. Off: GSTIN is optional; one typed is still checked. | true | false → true | Pass | 3.1 s | `crm`, `doctype-table` (off here) |
| **Purchase Order price GST treatment**<br>`procurement.po_gst_mode` | Whether the Purchase Price entered on a PO line already includes GST. Each PO can override this. | Inclusive | Exclusive → Inclusive | Pass | 3.0 s | `guide`, `asn` |
| **Design number when a PO adds an item name's design**<br>`procurement.po_design_number_mode` | What a Purchase Order does with the design number when an item name's design is added with the design number left blank. Inherit searches only the PO vendor's designs (a design with no vendor still matches). Typing an existing design number always loads that … | new | match → new | Pass | 3.0 s | `pos`, `purchase-orders` |
| **Bulk PO upload makes new designs**<br>`procurement.bulk_po_new_designs` | When on, a bulk PO upload row whose attributes match no design makes a new design or combination. An existing design with the same item name, vendor and attributes is always used. When off, such rows do not load and are listed in the rows-to-fix file. | true | false → true | Pass | 4.4 s | `purchase-orders`, `grn` |
| **Vendor fields that need approval to change**<br>`procurement.vendor_approval_fields` | Comma-separated vendor fields. A change to one of them waits for a second person's approval and payments to the vendor pause meanwhile; the old value stays until then. Blank: every edit applies at once. | bank_account_number,bank_ifsc,gstin,payment_term,credit_limit,vendor_group | bank_account_number,bank_ifsc,gstin,payment_term,credit_limit → bank_account_number,bank_ifsc,gstin,payment_term,credit_limit,vendor_group | Pass | 3.0 s | `purchase-orders`, `grn` |
| **Vendor onboarding approval**<br>`procurement.vendor_onboarding` | On: a new vendor starts as Applied and cannot be used on a new purchase order until an approver marks it Approved. Vendors with no onboarding status count as Approved. | false | true → false | Pass | 3.5 s | `prefix-configs`, `approval-rules` |
| **Approved vendors only**<br>`procurement.approved_vendor_only` | On: a purchase order line whose item or category has approved vendors listed is refused for any other vendor. Items with no list are unaffected. | false | true → false | Pass | 3.0 s | `purchase-orders`, `grn` |
| **Volume rebates from vendors**<br>`procurement.vendor_rebates` | Vendor agreements can carry a purchase target with two rebate tiers; a claim is calculated per vendor and period, approved, then settled by a debit note. | false | true → false | Pass | 3.0 s | `purchase-orders`, `grn` |

### HR

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Managers see their own team**<br>`hr.manager_team_scope` | On: a manager sees the leave, attendance and appraisals of the people who report to them (the Manager on the employee) and approves their leave only. Off: as before. | false | true → false | Pass | 3.1 s | `stickers`, `finance` |
| **Exit clearance before final pay**<br>`hr.exit_clearance_required` | On: a leaver's payslip cannot be posted while their offboarding checklist is open. | false | true → false | Pass | 3.0 s | `hr` |
| **Smallest group shown in people analytics**<br>`hr.analytics_min_group` | A group of fewer people than this is shown in one combined Other row. | 5 people | 6 → 5 | Pass | 3.0 s | `hr` |
| **Tell HR before a certificate expires**<br>`hr.certificate_reminder_days` | Days before a training certificate's Valid until that HR is told, once. 0 = off. | 30 days | 33 → 30 | Pass | 3.1 s | `hr` |

### HR & Payroll

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Salary TDS by tax slab**<br>`hr.tds_by_slab` | When on, payroll works out monthly TDS from the income-tax slabs (projected yearly tax less TDS already deducted, spread over the months left). When off, the flat TDS estimate is used. Check the slab rows with your CA first. | false | true → false | Pass | 2.9 s | `hr` |
| **Labour welfare fund on payslips**<br>`hr.lwf_enabled` | When on, payroll deducts LWF (and books the employer share) in the months listed on the employee's work-state rate row. Enter the state rates first. | false | true → false | Pass | 3.0 s | `hr` |
| **ESI wage ceiling**<br>`hr.esi_wage_ceiling` | Gross monthly wage at or below which ESI is deducted. Mirrors India's statutory ceiling - editable here so a statutory revision needs no code change. | 21000 ₹ gross/month | 23100 → 21000 | Pass | 3.0 s | `hr` |

### Imports

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Refuse an import until what it points at is loaded**<br>`imports.require_load_order` | Stage 170.42: an import for a record type that needs others (vendors, items, customers) checks that they have rows. Off: it warns and carries on. On: it refuses until they are loaded. | false | true → false | Pass | 3.0 s | `inventory` |

### Quality

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Inspection asked for by rule**<br>`quality.inspection_by_rule` | On: a receipt of an item marked Quality check, or from a vendor an Inspection rule names, holds the lot until it is inspected, and the vendor bill waits for the result. Off: receipts post as they always did. | false | true → false | Pass | 2.8 s | `manufacturing:quality` |
| **Sample size**<br>`quality.inspection_sample_pct` | Share of a lot that is inspected, at least one unit. A Skip lot rule lowers it for a vendor with clean lots in a row. | 10 % | 11 → 10 | Pass | 3.0 s | `manufacturing:quality` |
| **Re-inspect stock by age**<br>`quality.age_inspection` | On: a daily check files one inspection per store for stock that has sat as long as an Inspection rule (stock age) says. Nothing is held for sale. Off: no inspections are filed. | false | true → false | Pass | 3.0 s | `reports`, `inventory` |
| **Inspections filed ahead by**<br>`quality.age_inspection_days` | How many days before the age is reached the inspection is filed and listed as due. | 7 days | 8 → 7 | Pass | 3.0 s | `manufacturing:quality` |

### Warehouse

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Auto stock requests: hour of day**<br>`inventory.stock_request_auto_hour` | Locations with Auto Stock Requests = Yes ask for what their reorder rules say is short once a day at this hour (0-23, your business time). | 6 | 7 → 6 | Pass | 2.9 s | `stock-requests`, `reports` |
| **Handheld work queue**<br>`wms.work_queue` | When on, a posted goods receipt creates put-away tasks and a wave pick list creates pick tasks. A pick-face bin below its min makes a replenish task, a move request makes a move task, and a count session makes count tasks. Handheld users take them from My nex… | false | true → false | Pass | 3.0 s | `warehouse-cockpit` |
| **Split put-away across bins**<br>`wms.putaway_split` | When on, a put-away that fits no single bin is suggested as parts: the best bin's room first, then the next. A single-item bin is never mixed. Off suggests one bin only. | false | true → false | Pass | 2.5 s | `putaway`, `warehouse-cockpit` |
| **Bin fill warning**<br>`wms.putaway_fill_warn_pct` | Warn when a put-away would fill a bin to this percent of its capacity or more. 0 gives no warning. The hard capacity limit is unchanged. | 0 % | 1 → 0 | Pass | 3.0 s | `putaway`, `warehouse-cockpit` |
| **Stock ownership model**<br>`wms.stock_ownership_mode` | Whether a warehouse may hold stock for more than one 3PL owner (client). With several owners, each order names its owner and is picked only from that owner's stock; putaway, moves and condition changes keep each owner's units apart, and Reports → Owner Stock … | single_owner | mixed → single_owner | Pass | 3.2 s | `workflows`, `workflow-log` |
| **Cycle count interval - A items**<br>`wms.cycle_count_tier_a_interval_days` | How often fast-moving (A-tier) SKUs are proposed for a cycle count. | 30 days | 33 → 30 | Pass | 3.1 s | `putaway`, `warehouse-cockpit` |
| **Cycle count interval - B items**<br>`wms.cycle_count_tier_b_interval_days` | How often medium-moving (B-tier) SKUs are proposed for a cycle count. | 60 days | 66 → 60 | Pass | 3.0 s | `putaway`, `warehouse-cockpit` |
| **Cycle count interval - C items**<br>`wms.cycle_count_tier_c_interval_days` | How often slow-moving (C-tier) SKUs are proposed for a cycle count. | 90 days | 99 → 90 | Pass | 3.0 s | `putaway`, `warehouse-cockpit` |
| **Task productivity alert threshold**<br>`wms.productivity_threshold_minutes` | How long a warehouse task may take before it is surfaced as a productivity outlier. | 120 minutes | 132 → 120 | Pass | 3.0 s | `workflows`, `workflow-log` |
| **Hold short-picked pieces until counted**<br>`wms.short_pick_hold` | A short pick holds the missing pieces out of sale and asks for a count of that bin; the count result releases the hold. Off = a short pick only releases its reservation. | false | true → false | Pass | 3.0 s | `warehouse-cockpit` |
| **Transfers use a fill policy**<br>`inventory.transfer_fill_policy` | A replenishment transfer ships what the source has and closes the rest with a reason; a new-store or launch transfer waits until every line can be filled. A store or one transfer can override. Off = every transfer ships its exact approved quantity. | false | true → false | Pass | 3.0 s | `transfers`, `warehouse-cockpit` |
| **Approved transfers hold their stock**<br>`inventory.transfer_reserve_on_approval` | An approved transfer reserves its stock at the sending location until it is dispatched or cancelled, so sales cannot take it. Off = stock stays sellable until dispatch. | false | true → false | Pass | 3.0 s | `transfers`, `hr` |
| **Days before a transfer hold shows as stale**<br>`inventory.transfer_hold_stale_days` | A held transfer not dispatched after this many days shows on WMS home. 0 = never. | 3 | 4 → 3 | Pass | 3.1 s | `putaway`, `warehouse-cockpit` |
| **Transfers can join waves**<br>`wms.transfer_waves` | An approved transfer can be added to a wave at its source location; the wave reserves its bins and picks it with the orders, and dispatch takes what was picked. Off = transfers dispatch on their own. | false | true → false | Pass | 2.9 s | `workflows`, `workflow-log` |
| **Recount when a count is off by**<br>`wms.recount_trigger_qty` | A first count that differs from the books by at least this many units gets a blind recount before anyone approves it. 0 = off. | 0 units | 1 → 0 | Pass | 2.6 s | `putaway`, `warehouse-cockpit` |
| **Recount when a count is off by (percent)**<br>`wms.recount_trigger_pct` | A first count that differs from the books by at least this percentage gets a blind recount (a count against zero on the books is 100%). 0 = off. | 0 % | 0.5 → 0 | Pass | 2.8 s | `putaway`, `warehouse-cockpit` |
| **Recount when a count is off by (value)**<br>`wms.recount_trigger_value` | A first count whose difference is worth at least this much at item cost gets a blind recount. 0 = off. | 0 ₹ | 0.5 → 0 | Pass | 3.0 s | `putaway`, `warehouse-cockpit` |

### Manufacturing

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Job work scrap and loss booked without approval**<br>`manufacturing.jobwork_loss_tolerance_pct` | Scrap and loss a job worker reports, up to this share of what was sent on a line, are booked at once as job-work loss. More waits for a Challan Write-off approval (Settings > Approval Rules: ChallanWriteOff). | 1 % | 1.5 → 1 | Pass | 3.0 s | `asn`, `purchase-orders` |
| **Scrap and rework move stock and cost**<br>`manufacturing.scrap_rework_posting` | Stage 170.11: on, a scrap entry takes the quantity out of the order's store at its cost and posts the loss to Production Scrap Loss (5360), and sending a quantity to rework opens a rework order for it, linked to the original. Off: both only write the order's … | false | true → false | Pass | 3.1 s | `manufacturing` (changed), `manufacturing:orders` |
| **Work-in-progress accounting**<br>`manufacturing.wip_accounting` | Stage 170.13: on, material issued to an order posts to Work in Progress (1250) instead of staying in stock value, finished goods move it back to Inventory (1200), and what is left in WIP when the order closes goes to Production Variance (5370). Applies to ord… | false | true → false | Pass | 3.1 s | `manufacturing` (changed), `manufacturing:orders` |
| **Maximum BOM nesting depth**<br>`manufacturing.max_bom_explosion_depth` | How deep a bill of materials may nest before explosion aborts. Also the circular-reference guard, so keep it modest. | 10 levels | 11 → 10 | Pass | 3.0 s | `manufacturing:orders` |
| **Production cost variance tolerance**<br>`manufacturing.production_cost_variance_tolerance_percent` | How far actual production cost may drift from standard cost before the order is flagged as a cost variance. | 10 % | 11 → 10 | Pass | 3.0 s | `manufacturing` (changed), `manufacturing:orders` |
| **Default MRP lead time**<br>`manufacturing.default_lead_time_days` | Lead time MRP assumes for an item that has no explicit lead time of its own. | 7 days | 8 → 7 | Pass | 3.0 s | `manufacturing` (changed), `manufacturing:orders` |

### Point of Sale

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Free gift when the purchase is returned**<br>`pos.gift_return_rule` | When everything paid for on a bill comes back, its free gift (Gift With Purchase) comes back too, or the return is refused - unless the customer keeps it. A partial return always keeps the gift. | with_purchase | keep → with_purchase | Pass | 2.9 s | `oms`, `pos` |
| **A sale below cost**<br>`pos.below_cost_sale` | An item is sold below cost when its price after the cashier's price change and bill discount, without GST, is under what it cost. Offers and vouchers do not count. Approval goes to the approver of the lowest POSCart rule (Settings > Approval Rules); with no r… | off | warn → approval → off | Pass | 3.0 s, 3.1 s | `pos` |
| **Till bills: who may edit a sale bill**<br>`pos.bill_edit.sale_roles` | Role names, separated by commas. Blank: the cashier of the bill's till, a Store Manager and an admin. A Cashier listed edits only the bills of their own till. Only while the bill's till is open. | (blank) | Store Manager → (blank) | Pass | 3.0 s | `pos` |
| **Till bills: who may edit a return bill**<br>`pos.bill_edit.return_roles` | Role names, separated by commas. Blank: the cashier of the bill's till, a Store Manager and an admin. A Cashier listed edits only the bills of their own till. Only while the bill's till is open. | (blank) | Store Manager → (blank) | Pass | 3.0 s | `pos` |
| **Duplicate tender window**<br>`pos.duplicate_tender_window_minutes` | A card / UPI / cheque tender with the same reference (and, for a split part, the same amount) as one taken at the store within this many minutes is refused at checkout unless the cashier marks it a second payment. | 10 minutes (0 = off) | 11 → 10 | Pass | 3.0 s | `pos` |
| **Suggest as you type at the till**<br>`pos.suggestions` | On: the item, mobile and bill boxes in sale, return and exchange list up to 10 matches as the cashier types. Off: they search only on Enter. The customer name box always lists names. On also shows up to three items often bought with the one scanned, and a kno… | true | false → true | Pass | 3.0 s | `pos`, `profile` |
| **Return policy on the till receipt**<br>`pos.receipt_return_policy` | A line printed at the foot of every till receipt, e.g. "Exchange within 7 days with this bill. No cash refund." Blank prints none. | (blank) | (GUIDE 628) → (blank) | Pass | 2.9 s | `pos` |
| **Closing lines on the till receipt**<br>`pos.receipt_footer` | The last lines of every till bill; \| starts a new line, e.g. "Thank you for shopping with us!\|Shop online at www.example.com". Blank prints "Thank you for shopping with us". | (blank) | (GUIDE 628) → (blank) | Pass | 3.0 s | `pos` |
| **Print the bill after payment**<br>`pos.print_after_payment` | On: a paid bill prints by itself on a computer whose receipt printer is set up. Off: the cashier presses Print Receipt. | false | true → false | Pass | 2.9 s | `pos`, `profile` |
| **Cash drawer variance tolerance**<br>`pos.drawer_variance_tolerance` | Counted-vs-expected cash difference a cashier may close a session with before a written variance reason becomes mandatory (POSOFF-0240). | 50 ₹ | 55 → 50 | Pass | 3.1 s | `pos` |
| **Open the till at the first sale**<br>`pos.session.auto_open` | When on, the cashier's first sale at a store opens the till by itself, with no opening cash, instead of asking for the opening cash first. Close it at day end as usual. | false | true → false | Pass | 3.6 s | `pos`, `pos-bulk-bills` |
| **POS pricing authority**<br>`pos.pricing_mode` | Where a POS line's price comes from. In both modes a price the server can resolve (price list, or the item's Sale Price/MRP) overrides anything the till sends. Strict additionally refuses to sell an item nothing on the server prices. | assisted | strict → assisted | Pass | 3.2 s | `pos` |
| **Discount needs a reason above**<br>`pos.manual_discount.reason_above_pct` | A bill or line discount the cashier gives above this percentage needs a reason, printed nowhere and kept on the bill. 100 never asks. Above an approval slab (Approval Rules, POSCart) it also waits for a manager, as before. | 100 % | 110 → 100 | Pass | 3.0 s | `pos` |
| **Buyer's address needed from (bill total)**<br>`pos.high_value.address_from` | A bill of this total or more needs the buyer's address before it completes. Blank uses your country's rule (India: 50,000 to a buyer with no GSTIN, CGST Rule 46(e); UK and Germany: 250; UAE: 10,000). 0 turns it off. | (blank) | 0 → (blank) | Pass | 3.1 s | `pos` |
| **PAN needed above (bill total)**<br>`pos.high_value.pan_above` | A bill above this total needs the buyer's PAN, or a signed Form 97 when they have none. Blank uses your country's rule (India: 2,00,000, Income-tax Rules r.159). 0 turns it off. | (blank) | 0 → (blank) | Pass | 3.0 s | `pos` |
| **Cash refused from (per bill)**<br>`pos.high_value.cash_limit` | Cash of this much or more on one bill is refused; the rest is taken by card or UPI. Blank uses your country's rule (India: 2,00,000, s.269ST). 0 turns it off. | (blank) | 0 → (blank) | Pass | 3.0 s | `pos` |
| **B2B bill: PO number optional**<br>`pos.b2b.po_optional` | Off: a bill with a buyer GSTIN needs the buyer's PO number and date. On: they can be left blank. GSTIN, legal name and address are always needed (CGST Rule 46). | false | true → false | Pass | 3.0 s | `pos` |
| **Default price list**<br>`pos.default_price_list` | The PriceListVersion price_list_code the POS prices from when the customer has no contract price list of their own. Leave empty to price from the item master (Sale Price, then MRP). *No safe test value: a structured text value with no default to compare. Local copy: Pass.* | (blank) | - | Not changed | - | - |
| **Offline sale back-dating limit**<br>`pos.offline_max_backdate_days` | Stage 49.5.7: an offline sale rung up longer ago than this posts on the day it is validated, not on the till's day; the audit line says so. Off lets the till's own day stand, as long as its period is open. | 0 days | 3 → 7 → 30 → 0 | Pass | 3.1 s, 3.0 s, 3.0 s | `pos` |
| **Store credit above this needs a store manager**<br>`pos.store_credit_approval_above` | Using more store credit than this on one bill needs a store manager or an administrator at the till (a cashier switches them in with their PIN). 0 = anyone at the till. | 0 rupees | 1 → 0 | Pass | 3.0 s | `pos` |
| **Store credit uses a day**<br>`pos.store_credit_daily_uses` | How many bills one customer's store credit may pay in a day. 0 = no limit. | 0 bills | 1 → 0 | Pass | 3.1 s | `pos` |
| **Store credit needs the customer's code**<br>`pos.store_credit_requires_otp` | Using store credit at the till needs a one-time code sent to the customer, or a store manager's reason. The code goes out through an Active notification template for the event Store Credit OTP. | false | true → false | Pass | 3.0 s | `pos` |
| **Expired gift cards to income**<br>`pos.gift_card_breakage` | Each hour, the balance left on a gift card past its expiry date moves from the gift card liability to Gift Card Breakage Income (4320). A store manager can reinstate the card. Ask your accountant how breakage is taxed before turning this on. | false | true → false | Pass | 3.0 s | `reports`, `inventory` |

### Orders

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Release backorders when stock lands**<br>`orders.backorder_auto_release` | On: orders waiting for stock are retried every 15 minutes, oldest first, and reserved once stock covers them. | false | true → false | Pass | 3.0 s | `reports`, `inventory` |
| **Freight invoice tolerance**<br>`orders.freight_tolerance` | A freight invoice line within this many rupees of its booking's charge counts as matched. | 1 rupees | 2 → 1 | Pass | 2.9 s | `oms` |
| **Risk check on new orders**<br>`orders.risk_hold` | On: a new order that trips a rule below is held as Risk check until someone releases it. | false | true → false | Pass | 3.1 s | `oms` |
| **Risk: COD order above**<br>`orders.risk_cod_above` | Hold a cash-on-delivery order worth more than this. 0 = no limit. | 0 rupees | 1 → 0 | Pass | 3.0 s | `oms` |
| **Risk: order above**<br>`orders.risk_value_above` | Hold any order worth more than this. 0 = no limit. | 0 rupees | 1 → 0 | Pass | 3.0 s | `oms` |
| **Risk: orders per phone in 24 hours**<br>`orders.risk_orders_per_phone` | Hold an order when the same phone already placed this many in the last 24 hours. 0 = off. | 0 orders | 1 → 0 | Pass | 3.6 s | `oms` |
| **Risk: blocked phones and PIN codes**<br>`orders.risk_blocked` | Phones and PIN codes, comma separated. An order from one is held. | (blank) | 9999999999 → (blank) | Pass | 2.9 s | `oms` |
| **Store hours**<br>`orders.store_hours` | Open hours per store, 24-hour clock, for example: HO=10-21, BLR=9:30-20:30, *=10-21 for the rest. The pick-task timer counts open minutes only, and skips Closed days. Empty: always open. | (blank) | *=10-21 → (blank) | Pass | 3.0 s | `oms` |
| **Promise date on order lines**<br>`orders.promise_dates` | On: each new order line gets a promise date and reason from stock, confirmed purchase orders and transfers in transit. Nothing is reserved. | false | true → false | Pass | 3.0 s | `oms` |
| **Courier days**<br>`orders.promise_courier_days` | Open days added after dispatch. | 0 days | 1 → 0 | Pass | 3.1 s | `oms` |
| **Closed days**<br>`orders.promise_closed_days` | Weekdays and dates, for example: Sun, 2026-11-12. No dispatch or courier day lands on one. | (blank) | Sun → (blank) | Pass | 3.0 s | `oms` |
| **Cut-off hours**<br>`orders.promise_cutoff_hours` | Hour (0-23) per store or store/channel, for example: HO=15, HO/Shopify=12. After it, dispatch is the next day. Empty: no cut-off. | (blank) | GUIDE-TS=15 → (blank) | Pass | 3.0 s | `oms` |

### PIM

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Check values of attributes that have a unit**<br>`pim.check_unit_attribute_values` | When on, a Number attribute that has a unit (g, mm, ml) accepts only a plain number. The unit shows beside the box and in export headers. Off: any text saves as before. | false | true → false | Pass | 3.4 s | `pim:dashboard` |
| **Regulated attribute changes need approval**<br>`pim.hold_regulated_attribute_changes` | When on, changing a stored value of an attribute marked Regulated waits for a second person's approval; the old value stays until then. A first value is saved at once. | false | true → false | Pass | 3.1 s | `pim`, `prefix-configs` |
| **Refuse saves that miss a category's required attributes**<br>`pim.enforce_category_attribute_rules` | When on, blanking a value the item's category requires, or saving an existing item that still lacks one, is refused. Off: the item only scores lower on completeness. | false | true → false | Pass | 2.9 s | `pim:dashboard` |
| **Refuse End of life and not yet launched items at the till**<br>`pim.lifecycle_block_eol_sale` | Off: the till and a new order sell an End of life item, or a Launch item before its launch date, and show a warning naming the substitute. On: they are refused. A new PO never takes a Phase-out or End of life item, whatever this says. | false | true → false | Pass | 2.9 s | `pos`, `pim:dashboard` |
| **Maximum documents per bulk edit**<br>`pim.max_bulk_edit_documents` | Upper bound on how many products one bulk-edit operation may change at once. | 100 documents | 110 → 100 | Pass | 3.0 s | `pim`, `doctype-table` (off here) |
| **Variants use the design's attribute values**<br>`pim.design_values_fallback` | When on, a variant with no value of its own for an attribute uses the value set on its design (the parent product). Product completeness counts it too. | false | true → false | Pass | 3.0 s | `pim`, `pim:dashboard` |
| **Check Number, Select and Date attribute values**<br>`pim.check_legacy_attribute_values` | When on, a changed Number, Select or Date attribute value must fit its definition. Yes / No, Multi-select and URL are always checked. A stored value is never re-checked until it changes. | false | true → false | Pass | 3.6 s | `pim`, `pim:dashboard` |
| **Product thumbnail size**<br>`pim.thumbnail_max_dim` | Longest edge of a generated product-image thumbnail. Applies to newly uploaded images. | 200 pixels | 220 → 200 | Pass | 3.0 s | `product-photos`, `pim` |

### PIM / PIMS

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Public image addresses for marketplace feeds**<br>`pim.public_media_urls` | On: marketplace feed exports fill image_url with a signed public address for each picture kept in the ERP, and anyone holding such an address can fetch that one picture without signing in. Needs the server's PUBLIC_MEDIA_SIGNING_KEY (at least 32 characters) a… *Set through the API: Save Changes did not appear after the change (the field reads "false"). Every test value was refused: Public image addresses cannot be switched on: this server has no signing key. Ask whoever runs the server to set PUBLIC_MEDIA_SIGNING_KEY (at least 32 characters) and restart i…* | false | true (refused) → false | Refused | - | `pim:dashboard` |
| **Shopify gets the approved PIM content**<br>`shopify.publish_pim_content` | On: a Shopify publish also sends the approved title, description, SEO, tags, product type, attribute values (custom.<attribute code>) and changed pictures. Off: only the design name, description, brand and HSN. | false | true → false | Pass | 3.0 s | `workflows`, `workflow-log` |

### Printing

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Control reprints**<br>`print.reprint_control` | On: printing a document again needs the Document Reprint permission (Roles) and a reason, and past the free reprints below - or for the record types listed below - an approved Reprint Request (Settings > Approval Rules: add a rule for ReprintRequest first). O… | false | true → false | Pass | 3.2 s | `stickers` |
| **Reprints before approval is needed**<br>`print.reprint_free_count` | With reprint control on, how many times a document can be printed again before a reprint needs approval. 0: every reprint needs approval. | 1 reprints | 2 → 1 | Pass | 3.1 s | `stickers` |
| **Record types whose every reprint needs approval**<br>`print.reprint_approval_doctypes` | With reprint control on, comma-separated record types (for example SalesInvoice, CreditNote, DeliveryChallan) that need an approved Reprint Request for any reprint. | (blank) | CreditNote → (blank) | Pass | 3.0 s | `stickers` |
| **Template changes need approval**<br>`print.template_approval` | On: a saved change to a print template waits for someone else to approve it (Setup > Printing > Templates > Versions); the template keeps printing its approved version until then. Off: every save prints at once. Either way each save is a version you can resto… | false | true → false | Pass | 3.1 s | `prefix-configs`, `approval-rules` |
| **Tax documents need the store's GSTIN**<br>`print.tax_document_needs_gstin` | On: a tax invoice, credit or debit note is not printed from a store whose legal entity has no GSTIN (set it under Setup > Legal Entities). A business with no GSTIN at all prints a Bill of Supply instead of a tax invoice. | false | true → false | Pass | 3.5 s | `stickers` |
| **Brand name on prints**<br>`print.brand_name` | Printed at the top of every PO, GRN, transfer and debit / credit note - even on a template that does not place it. Blank uses the legal entity's name of the store the print is generated from. | (blank) | (GUIDE 628) → (blank) | Pass | 3.0 s | `pos`, `profile` |

### Notifications

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Email when a big import or export finishes, from rows**<br>`notifications.job_done_min_rows` | An import or export of at least this many rows tells the person who started it (a notification, and an email if they have an address). 0 = off. | 0 | 1 → 0 | Pass | 3.0 s | `pim` |

### Navigation

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Hide Experimental and Preview screens**<br>`navigation.hide_unfinished` | Off: those entries show a Preview or Experimental label. On: only administrators see them. | false | true → false | Pass | 3.0 s | - |
| **Short codes**<br>`navigation.short_codes` | On: a screen's code (PO, GRN) typed in search opens it. Off: screens are found by name. | true | false → true | Pass | 3.3 s | - |

### Platform billing

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Subscription invoice SAC**<br>`saas.invoice_sac` | The SAC printed on the platform's subscription invoice, set on the billing client. Blank holds invoices unnumbered until it is set. *Not changed on the live site: a subscription invoice made in those seconds would carry the test code. Tested on the local copy. Local copy: Pass.* | (blank) | - | Not changed | - | - |

### Service

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Service ticket SLA timers**<br>`service.sla_enabled` | Ask 170.34: open service tickets get respond-by and resolve-by times in business hours by priority, and a late ticket is escalated once. Off: no times are stamped and nothing is escalated. | false | true → false | Pass | 3.0 s | `setup/ServiceTicket` |
| **Respond within (business hours)**<br>`service.sla_response_hours` | Ask 170.34: hours to first response by priority, like Low=24,Medium=8,High=4,Critical=1. | Low=24,Medium=8,High=4,Critical=1 | Low=24,Medium=8,High=4,Critical=2 → Low=24,Medium=8,High=4,Critical=1 | Pass | 3.9 s | `setup/ServiceTicket` |
| **Resolve within (business hours)**<br>`service.sla_resolution_hours` | Ask 170.34: hours to resolution by priority, like Low=72,Medium=48,High=24,Critical=8. | Low=72,Medium=48,High=24,Critical=8 | Low=72,Medium=48,High=24,Critical=12 → Low=72,Medium=48,High=24,Critical=8 | Pass | 3.0 s | `setup/ServiceTicket` |
| **Escalate late tickets to**<br>`service.sla_escalation_to` | Ask 170.34: user:<user id> reassigns a late ticket to that user; role:<role name> tells that role. Blank: the ticket is flagged and audited only. | (blank) | role:Store Manager → (blank) | Pass | 3.0 s | `setup/ServiceTicket` |

### Loyalty

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Point expiry**<br>`loyalty.point_expiry_days` | How long an earned loyalty-point lot stays valid before the expiry sweep burns it. | 365 days | 402 → 365 | Pass | 3.0 s | `loyalty` |
| **Spend per point earned**<br>`loyalty.rupees_per_point` | Net sale amount a customer must spend to earn one loyalty point. | 100 ₹ per point | 110 → 100 | Pass | 2.5 s | `loyalty` |
| **Recompute customer tier on each earn**<br>`loyalty.recompute_tier_on_earn` | When on, a customer's loyalty tier is re-evaluated against lifetime spend every time they earn points. | true | false → true | Pass | 3.0 s | `loyalty` |
| **Customer tags that never earn**<br>`loyalty.never_earn_tags` | Comma-separated customer tags, such as Staff. A customer with one of them earns no points; they can still use the ones they have. | (blank) | Staff → (blank) | Pass | 2.6 s | `loyalty` |
| **Re-evaluate tiers every day**<br>`loyalty.tier_daily_reevaluation` | When on, every member's tier is re-checked once a day, so a lapsed tier drops without waiting for the next bill. Each change shows on the customer timeline. | false | true → false | Pass | 3.1 s | `loyalty` |
| **Tier spend counted over the last**<br>`loyalty.tier_window_days` | A customer's tier is set by what they spent (net of offers and refunds). 0 counts all time, so a tier is never lost; 365 counts the last year, so spend that ages out can lower it - after the tier's grace days. | 0 days (0 = all time) | 1 → 0 | Pass | 2.6 s | `loyalty` |
| **Account for loyalty points**<br>`loyalty.liability_accounting` | Accrual books the value of points earned as Loyalty Points Expense and a Loyalty Points Liability, releases the liability as points are redeemed, given back or expire, and lets the Loyalty Points Movement report reconcile it to the ledger. Turning it on does … | redemption | accrue → redemption | Pass | 2.6 s | `loyalty` |
| **Customer confirms every redemption with a one-time code**<br>`loyalty.redemption_requires_otp` | When on, points can only be redeemed - at the till or through the API - after the customer reads back a one-time code sent to them. Needs a Loyalty Redemption OTP notification template. Redemptions at or above the LoyaltyRedemptionRequest approval rule also n… | false | true → false | Pass | 3.0 s | `loyalty` |
| **Returned points stay valid for at least**<br>`loyalty.restored_points_grace_days` | When a returned item was paid for with points, those points go back to the customer. They keep the latest expiry the customer's points had at the sale, but never less than this many days from the return. | 30 days | 33 → 30 | Pass | 3.0 s | `returns`, `loyalty` |
| **Redemption value per point**<br>`loyalty.redemption_value_per_point` | What one loyalty point is worth in rupees when a customer burns it at checkout. Also drives the outstanding loyalty-liability report. | 1 ₹ per point | 2 → 1 | Pass | 3.0 s | `loyalty` |
| **Redemption value per point (paise)**<br>`loyalty.redemption_paise_per_point` | A point worth less than Rs 1: 50 means 1 point = 50 paise. 0 uses the rupee value above. Points stay whole numbers. | 0 paise per point | 1 → 0 | Pass | 3.0 s | `loyalty`, `returns` |
| **Points on online orders**<br>`loyalty.online_order_points` | A delivered online order earns points for its customer, in the store scheme the order started in. They stay pending until the return window ends; a return inside it takes them back. | true | false → true | Pass | 2.9 s | `loyalty` |
| **Points transfer between customers**<br>`loyalty.points_transfer` | Lets a manager move usable points from one customer to another after the sender confirms with a one-time code. Large transfers wait for approval. | false | true → false | Pass | 3.6 s | `loyalty` |
| **Most points one customer can send a day**<br>`loyalty.points_transfer_daily_cap` | 0 means no limit. | 1000 points | 1100 → 1000 | Pass | 3.0 s | `loyalty` |

### Sales & Returns

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Sales return window**<br>`sales.return_window_days` | How many days after the original sale a customer return is still accepted (SALESR-0129). 0 disables returns entirely. | 30 days | 33 → 30 | Pass | 3.1 s | `sales-history`, `crm` |
| **Fill B2B rates from the customer's price list**<br>`sales.b2b_pricing` | On: a blank rate on a sales order, direct invoice or CRM quote is filled from the customer's price list (qty breaks, karat and weight bands, quotas) and the line shows why. A typed rate always wins. | false | true → false | Pass | 3.0 s | `sales-invoices`, `returns` |
| **A rate below the floor**<br>`sales.below_floor` | The floor is a price-list row's floor, else the item's floor price. No floor means nothing changes. | off | reason → hold → off | Pass | 3.0 s, 3.0 s | `oms`, `sales-invoices` |
| **A return needs a reason**<br>`sales.return_reason_required` | A new return is refused without a reason code or text (SALESR-1315). | false | true → false | Pass | 4.2 s | `oms`, `sales-invoices` |
| **Credit note on stock needs a received return**<br>`sales.credit_note_needs_receipt` | A credit note on stock items posts only once the return it names is received and checked in (SALESR-1316). | false | true → false | Pass | 3.4 s | `finance`, `vendor-invoices` |

### Localization

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Home country**<br>`localization.default_country` | The country this business operates from. Sets the phone-number length every module validates against (POS, Customer master, HR, vendors) and the dial code stripped when cleaning imported data. Orders arriving from other countries are still accepted and are ta… | IN | AR → AU → AT → BH → BD → BE → BR → CA → CL → CN → CO → DK → EG → FI → FR → DE → HK → ID → IE → IL → IT → JP → KE → KW → MY → MX → NP → NL → NZ → NG → NO → OM → PK → PH → PL → PT → QA → RU → SA → SG → ZA → KR → ES → LK → SE → CH → TW → TH → TR → AE → GB → US → VN → IN | Pass | 2.9 s, 3.0 s, 3.2 s, 3.1 s, 3.1 s, 3.2 s, 3.0 s, 4.0 s, 3.6 s, 3.0 s, 3.0 s, 3.0 s, 3.0 s, 3.0 s, 3.0 s, 3.0 s, 3.0 s, 3.0 s, 3.1 s, 2.6 s, 3.6 s, 3.0 s, 2.9 s, 3.0 s, 3.1 s, 3.0 s, 3.0 s, 2.9 s, 3.7 s, 3.0 s, 3.0 s, 3.0 s, 3.0 s, 3.5 s, 2.9 s, 3.7 s, 2.9 s, 3.0 s, 3.0 s, 3.0 s, 3.5 s, 3.2 s, 2.9 s, 2.9 s, 3.0 s, 3.7 s, 3.8 s, 3.0 s, 3.0 s, 3.0 s, 3.0 s, 3.0 s, 3.0 s | `crm`, `sales-history` |
| **Date order**<br>`localization.date_order` | How a typed date is read (imports, forms, the API) and the order lists show dates in (03 Feb 2026, Feb 03, 2026 or 2026 Feb 03). A date that does not fit the order is refused, never swapped. 2026-02-03 and 3 Feb 2026 are read in every order. Dates already sav… | DMY | MDY → YMD → DMY | Pass | 3.2 s, 3.8 s | `reports`, `inventory` |

### Store app

| Setting | What it does | Was | Tried | Result | Applied in | Screens |
|---|---|---|---|---|---|---|
| **Shared phone: lock after**<br>`store_app.pin_idle_minutes` | On a phone registered to a store, the store app signs the person out after this many minutes without use, so the next person signs in with their own PIN. A person's own shorter Auto Logout still applies. | 5 minutes | 6 → 5 | Pass | 2.9 s | - |

## Every role

Each role got a test user (`guide628_<role>`) at the test store GUIDE-TS, signed in in a private window while the administrator stayed signed in. Every screen its sidebar offers was opened. Then 16 record types were tried: reading and creating had to match what the role is granted (an empty form, so nothing real is saved). Test users were made Inactive at the end: the app has no way to delete a user.

| Role | Sign-in | Screens opened | Screens with a problem | Grant mismatches | Result |
|---|---|---|---|---|---|
| Accountant | 3.9 s (first sign-in asked for an own password) | 32 | none | none | Pass |
| Accounts | 3.2 s (first sign-in asked for an own password) | 26 | none | none | Pass |
| Admin | 3.9 s (asked for an authenticator code; first sign-in asked for an own password) | 253 | none | none | Pass |
| Buyer | 1.9 s (first sign-in asked for an own password) | 44 | none | none | Pass |
| Cashier | 1.8 s (first sign-in asked for an own password) | 92 | none | none | Pass |
| GUIDE 628 Tester | 3.4 s (first sign-in asked for an own password) | 6 | none | none | Pass |
| HR/Admin | 4.0 s (asked to set up an authenticator; first sign-in asked for an own password) | 260 | none | none | Pass |
| Privacy Approver | 2.7 s (first sign-in asked for an own password) | 9 | none | none | Pass |
| Store Keeper | 3.2 s (first sign-in asked for an own password) | 25 | none | none | Pass |
| Store Manager | 2.1 s (first sign-in asked for an own password) | 208 | none | none | Pass |
| Super Admin | 2.9 s (asked to set up an authenticator; first sign-in asked for an own password) | 260 | none | none | Pass |
| Supplier | 2.1 s (first sign-in asked for an own password) | 18 | none | none | Pass |

**How fast a role change applies** (role *GUIDE 628 Tester*): Vendor read granted → the signed-in user could read Vendors after **6.4 s**; taken away → refused after **421 ms**. Vendors in the sidebar after a page reload: **yes**.

## Print profile

A print profile for Sales Invoices (paper A5, copies "Original, Duplicate", a footer) was saved, and Sales Invoice SINV-1797743606694705966-xofusdib was opened in the print dialog.

| Check | Result |
|---|---|
| Print data names the new profile | 255 ms after saving |
| Paper picked in the print dialog | A5 (as set) |
| Copy "Duplicate" in the preview | yes |
| Footer in the preview | yes |
| Page shape (height/width) | 1.419 (A5 is 1.414) |
| Footer edited: preview shows the new one | yes, 2.4 s |
| Profile deleted: footer gone from the preview | yes |
| Result | Pass |

## Approval rule

A test approval rule on PurchaseReturn was saved, changed (amounts 2-2000) and deleted. A test purchase order POGTS00039/2627 then went through the existing PO rules (0-49999: Store Manager; 50000-any: Admin): submitted, rejected and deleted.

| Check | Result |
|---|---|
| Test rule saved, changed, deleted | 200, 200, 200 |
| PO status after submit | Pending Approval |
| In the approvals queue | yes |
| After reject | Rejected |
| PO deleted | 200 |
| Rules back to 61 | yes |
| Result | Pass |

## Security switches

| Test | What happened | Result |
|---|---|---|
| Configuration refuses security.freeze_exports | save: 422; message: Freeze exports (emergency) is switched on and off from Settings → Monitoring → Security Events, where a reason is recorded. | Pass |
| Configuration refuses security.freeze_integrations | save: 422; message: Freeze integrations (emergency) is switched on and off from Settings → Monitoring → Security Events, where a reason is recorded. | Pass |
| Configuration refuses security.read_only | save: 422; message: Read-only mode (emergency) is switched on and off from Settings → Monitoring → Security Events, where a reason is recorded. | Pass |
| Freeze exports (Security Events) | on: 200; whileOn: 423; off: 200; afterOff: 200; appliedMs: 656 | Pass |
| Read-only mode (Security Events) | on: 200; writeWhileOn: 423; readWhileOn: 200; off: 200; writeAfterOff: 422 | Pass |
| Password length and lockout | shortPassword: 422; wrongTries: Invalid username or password. Please check and try again. / Invalid username or password. Please check and try again. / Invalid username or password. Please check and try again. / Invalid username or password. Please check and try again.; rightPasswordAfter: refused: Too many requests. Please wait and try again. | Pass |

## Setup and master records

Every setup and master record type (177): open its list, press New, fill the required fields with test values, save, then delete the record again (20261222-122102-forms, 20261222-125409-forms, 20261222-135811-forms).

| Tested | Created and deleted | Fail | Test values refused | Left behind | Not created |
|---|---|---|---|---|---|
| 177 | 112 | 0 | 27 | 0 | 38 |

| Record type | What happened | Result |
|---|---|---|
| AllocationRule (`AllocationRule`) | created and deleted | Pass |
| AllocationStrategy (`AllocationStrategy`) | created and deleted | Pass |
| AppraisalCycle (`AppraisalCycle`) | created and deleted | Pass |
| ApprovalDelegate (`ApprovalDelegate`) | created and deleted | Pass |
| ApprovedVendor (`ApprovedVendor`) | Guide's test values refused (422 VENDOR-0305): Give an item or a category, not both. | Refused |
| Assortment (`Assortment`) | Guide's test values refused (422 PIM-9244): This range row is not complete. | Refused |
| AttributeStewardship (`AttributeStewardship`) | Guide's test values refused (422 PIM-9150): This stewardship entry is not complete. | Refused |
| AttributeValueChange (`AttributeValueChange`) | created and deleted | Pass |
| BackflushRule (`BackflushRule`) | Guide's test values refused (422 MASTER-0408): This backflush rule is not complete. | Refused |
| BankAccount (`BankAccount`) | created and deleted | Pass |
| BankPostingRule (`BankPostingRule`) | created and deleted | Pass |
| Batch (`Batch`) | created and deleted | Pass |
| BenefitPlan (`BenefitPlan`) | created and deleted | Pass |
| Bin (`Bin`) | created and deleted | Pass |
| BinReplenishmentRule (`BinReplenishmentRule`) | created and deleted | Pass |
| BOM (`BOM`) | created and deleted | Pass |
| Brand (`Brand`) | not open to this role, or not a plain record screen (now on #/setup/Brand "Partner Brand") | Not changed |
| Budget (`Budget`) | Guide's test values refused (422 GLOBAL-0002): Invalid format for GL Account. Please enter a valid value. | Refused |
| Campaign (`Campaign`) | created and deleted | Pass |
| CartonType (`CartonType`) | created and deleted | Pass |
| Category (`Category`) | created and deleted | Pass |
| CategoryAttributeRule (`CategoryAttributeRule`) | created and deleted | Pass |
| Channel (`Channel`) | created and deleted | Pass |
| ChannelCategoryMap (`ChannelCategoryMap`) | not open to this role, or not a plain record screen (now on #/setup/ChannelCategoryMap "Category Mapping") | Not changed |
| ChannelCategoryTemplate (`ChannelCategoryTemplate`) | Guide's test values refused (422 PIM-0954): This marketplace template is not valid. | Refused |
| ChannelFieldMap (`ChannelFieldMap`) | not open to this role, or not a plain record screen (now on #/setup/ChannelFieldMap "Field Mapping") | Not changed |
| ChannelValidationRule (`ChannelValidationRule`) | not open to this role, or not a plain record screen (now on #/setup/ChannelValidationRule "Validation Rules") | Not changed |
| ChargeCode (`ChargeCode`) | created and deleted | Pass |
| ChargeContract (`ChargeContract`) | created and deleted | Pass |
| ChargeGroup (`ChargeGroup`) | created and deleted | Pass |
| City (`City`) | not open to this role, or not a plain record screen (now on #/setup/City "Cities") | Not changed |
| Color (`Color`) | not open to this role, or not a plain record screen (now on #/setup/Color "Gold Color") | Not changed |
| CompetitorPrice (`CompetitorPrice`) | created and deleted | Pass |
| CorporateCard (`CorporateCard`) | Guide's test values refused (422 EXP-1705): This card cannot be saved. | Refused |
| CostCenter (`CostCenter`) | created and deleted | Pass |
| CouponOnPurchase (`CouponOnPurchase`) | created and deleted | Pass |
| CourierServiceArea (`CourierServiceArea`) | created and deleted | Pass |
| Currency (`Currency`) | created and deleted | Pass |
| Customer (`Customer`) | created and deleted | Pass |
| CycleClass (`CycleClass`) | created and deleted | Pass |
| DashboardDigest (`DashboardDigest`) | not created on a live site: it sends to the outside, runs on a timer or is written only by the server | Not changed |
| DashboardLayout (`DashboardLayout`) | created and deleted | Pass |
| DataHeal (`DataHeal`) | not created on a live site: it sends to the outside, runs on a timer or is written only by the server | Not changed |
| DataQualityIssue (`DataQualityIssue`) | created and deleted | Pass |
| DeclarationPack (`DeclarationPack`) | created and deleted | Pass |
| Department (`Department`) | created and deleted | Pass |
| DockDoor (`DockDoor`) | not open to this role, or not a plain record screen (now on #/setup/DockDoor "Dock Doors") | Not changed |
| Employee (`Employee`) | created and deleted | Pass |
| ExchangeRate (`ExchangeRate`) | Guide's test values refused (422 FIN-0021): The exchange rate can't be used. | Refused |
| ExpenseCategory (`ExpenseCategory`) | created and deleted | Pass |
| ForecastOverride (`ForecastOverride`) | not open to this role, or not a plain record screen (now on #/setup/ForecastOverride "Forecast Overrides") | Not changed |
| GLAccountChange (`GLAccountChange`) | Guide's test values refused (422 FIN-0873): That account change cannot be saved. | Refused |
| HoldCode (`HoldCode`) | created and deleted | Pass |
| HolidayCalendar (`HolidayCalendar`) | created and deleted | Pass |
| HomeBin (`HomeBin`) | created and deleted | Pass |
| HSNCode (`HSNCode`) | Guide's test values refused (409 GLOBAL-0006): "HSN-6109" already exists - open that record to change it, or use a different code. | Refused |
| InspectionPlan (`InspectionPlan`) | created and deleted | Pass |
| Instrument (`Instrument`) | created and deleted | Pass |
| Item (`Item`) | Guide's test values refused (422 META-0198): Selected Item Name does not exist or is inactive. | Refused |
| ItemAttribute (`ItemAttribute`) | created and deleted | Pass |
| ItemBarcode (`ItemBarcode`) | created and deleted | Pass |
| ItemException (`ItemException`) | created and deleted | Pass |
| ItemName (`ItemName`) | created and deleted | Pass |
| ItemType (`ItemType`) | created and deleted | Pass |
| JobOpening (`JobOpening`) | not tried - needs position records first | Not changed |
| JournalDimensionRule (`JournalDimensionRule`) | Guide's test values refused (422 FIN-0954): The dimension rule is incomplete. | Refused |
| JournalTemplate (`JournalTemplate`) | Guide's test values refused (422 FIN-0953): The template lines do not add up. | Refused |
| LaborAllowance (`LaborAllowance`) | created and deleted | Pass |
| LaborElement (`LaborElement`) | created and deleted | Pass |
| LaborOperation (`LaborOperation`) | created and deleted | Pass |
| LaborStandard (`LaborStandard`) | not open to this role, or not a plain record screen (now on #/setup/LaborStandard "Labour standards") | Not changed |
| LegalEntity (`LegalEntity`) | created and deleted | Pass |
| Location (`Location`) | created and deleted | Pass |
| LottableConstraint (`LottableConstraint`) | created and deleted | Pass |
| LoyaltyScheme (`LoyaltyScheme`) | created and deleted | Pass |
| LPN (`LPN`) | created and deleted | Pass |
| LutRegister (`LutRegister`) | created and deleted | Pass |
| LWFRate (`LWFRate`) | created and deleted | Pass |
| MaintenanceSchedule (`MaintenanceSchedule`) | not tried - needs asset records first | Not changed |
| MarkdownPlan (`MarkdownPlan`) | Guide's test values refused (422 PIM-9250): This markdown plan is not complete. | Refused |
| MediaRuleException (`MediaRuleException`) | created and deleted | Pass |
| MRPRule (`MRPRule`) | Guide's test values refused (422 MASTER-0896): That MRP rule cannot be saved. | Refused |
| NotificationChannelConfig (`NotificationChannelConfig`) | not created on a live site: it sends to the outside, runs on a timer or is written only by the server | Not changed |
| NotificationTemplate (`NotificationTemplate`) | created and deleted | Pass |
| Offer (`Offer`) | created and deleted | Pass |
| PackingValidationTemplate (`PackingValidationTemplate`) | created and deleted | Pass |
| PackStation (`PackStation`) | created and deleted | Pass |
| PackTemplate (`PackTemplate`) | created and deleted | Pass |
| PartyPair (`PartyPair`) | created and deleted | Pass |
| PaymentTerm (`PaymentTerm`) | created and deleted | Pass |
| PeriodCloseTaskRule (`PeriodCloseTaskRule`) | not open to this role, or not a plain record screen (now on #/setup/PeriodCloseTaskRule "Close Tasks") | Not changed |
| PIMCatalog (`PIMCatalog`) | not open to this role, or not a plain record screen (now on #/setup/PIMCatalog "Catalogs") | Not changed |
| PIMExportSchedule (`PIMExportSchedule`) | not created on a live site: it sends to the outside, runs on a timer or is written only by the server | Not changed |
| PIMExportTemplate (`PIMExportTemplate`) | not open to this role, or not a plain record screen (now on #/setup/PIMExportTemplate "Export Templates") | Not changed |
| PIMFeed (`PIMFeed`) | not created on a live site: it sends to the outside, runs on a timer or is written only by the server | Not changed |
| PIMImportSchedule (`PIMImportSchedule`) | not created on a live site: it sends to the outside, runs on a timer or is written only by the server | Not changed |
| PIMImportTemplate (`PIMImportTemplate`) | not open to this role, or not a plain record screen (now on #/setup/PIMImportTemplate "Import Templates") | Not changed |
| PIMProductGroup (`PIMProductGroup`) | created and deleted | Pass |
| PIMTaskTemplate (`PIMTaskTemplate`) | created and deleted | Pass |
| PIMTransformRule (`PIMTransformRule`) | Guide's test values refused (422 GLOBAL-0002): Invalid format for Steps. Please enter a valid value. | Refused |
| PIMValueMap (`PIMValueMap`) | created and deleted | Pass |
| PIMValueRule (`PIMValueRule`) | no New on the list: made on its own page (628.14), or a custom screen | Not changed |
| PIMWorkflowDefinition (`PIMWorkflowDefinition`) | Guide's test values refused (422 GLOBAL-0002): Invalid format for Stages. Please enter a valid value. | Refused |
| PinCode (`PinCode`) | created and deleted | Pass |
| PlanningEvent (`PlanningEvent`) | not open to this role, or not a plain record screen (now on #/setup/PlanningEvent "Planning Events") | Not changed |
| PlanningPolicy (`PlanningPolicy`) | not open to this role, or not a plain record screen (now on #/setup/PlanningPolicy "Planning Policies") | Not changed |
| PORoutingRule (`PORoutingRule`) | created and deleted | Pass |
| Position (`Position`) | created and deleted | Pass |
| POSProfile (`POSProfile`) | not open to this role, or not a plain record screen (now on #/setup/POSProfile "POS Profiles") | Not changed |
| POSTender (`POSTender`) | created and deleted | Pass |
| PostingProfile (`PostingProfile`) | Guide's test values refused (422 GLOBAL-0002): Invalid format for Debit account. Please enter a valid value. | Refused |
| PreShipValidationRule (`PreShipValidationRule`) | created and deleted | Pass |
| PriceListVersion (`PriceListVersion`) | created and deleted | Pass |
| Printer (`Printer`) | created and deleted | Pass |
| PrinterAssignment (`PrinterAssignment`) | created and deleted | Pass |
| PrintProfile (`PrintProfile`) | created and deleted | Pass |
| PrintTemplate (`PrintTemplate`) | not open to this role, or not a plain record screen (now on #/setup/PrintTemplate "Templates") | Not changed |
| ProductAttributeDef (`ProductAttributeDef`) | created and deleted | Pass |
| ProductAttributeGroup (`ProductAttributeGroup`) | created and deleted | Pass |
| ProductBundle (`ProductBundle`) | created and deleted | Pass |
| ProductFamily (`ProductFamily`) | created and deleted | Pass |
| ProductFamilyAttribute (`ProductFamilyAttribute`) | created and deleted | Pass |
| ProductRelation (`ProductRelation`) | Guide's test values refused (422 PIM-0981): A product cannot be related to itself. | Refused |
| ProductType (`ProductType`) | created and deleted | Pass |
| Project (`Project`) | created and deleted | Pass |
| PurchaseRequisitionDescription (`PurchaseRequisitionDescription`) | created and deleted | Pass |
| PutawayRule (`PutawayRule`) | Guide's test values refused (422 WMS-1314): This put-away rule is not complete. | Refused |
| PutawayStrategy (`PutawayStrategy`) | Guide's test values refused (422 GLOBAL-0002): Invalid format for Criteria. Please enter a valid value. | Refused |
| RateGroup (`RateGroup`) | created and deleted | Pass |
| ReasonCode (`ReasonCode`) | created and deleted | Pass |
| ReceiptValidationRule (`ReceiptValidationRule`) | Guide's test values refused (409 MASTER-1321): A record like this already exists. | Refused |
| RecurringSalesContract (`RecurringSalesContract`) | created and deleted | Pass |
| ReorderPointConfig (`ReorderPointConfig`) | created and deleted | Pass |
| ReportColumnProfile (`ReportColumnProfile`) | created and deleted | Pass |
| ReportFilterPreset (`ReportFilterPreset`) | created and deleted | Pass |
| ReturnDispositionRule (`ReturnDispositionRule`) | created and deleted | Pass |
| RoboticsIntegrationCredential (`RoboticsIntegrationCredential`) | not created on a live site: it sends to the outside, runs on a timer or is written only by the server | Not changed |
| Routing (`Routing`) | created and deleted | Pass |
| SalaryStructure (`SalaryStructure`) | created and deleted | Pass |
| Salesman (`Salesman`) | created and deleted | Pass |
| ScheduledItemChange (`ScheduledItemChange`) | not created on a live site: it sends to the outside, runs on a timer or is written only by the server | Not changed |
| ScheduledReport (`ScheduledReport`) | not created on a live site: it sends to the outside, runs on a timer or is written only by the server | Not changed |
| SerialNumber (`SerialNumber`) | created and deleted | Pass |
| ServiceArticle (`ServiceArticle`) | created and deleted | Pass |
| ServiceContract (`ServiceContract`) | created and deleted | Pass |
| Shift (`Shift`) | created and deleted | Pass |
| SortStation (`SortStation`) | created and deleted | Pass |
| StatusTransitionRule (`StatusTransitionRule`) | Guide's test values refused (422 GLOBAL-0001): Required value is missing. Please enter From Status to continue. | Refused |
| StewardshipChange (`StewardshipChange`) | Guide's test values refused (422 PIM-9150): This stewardship entry is not complete. | Refused |
| StickerTemplate (`StickerTemplate`) | not open to this role, or not a plain record screen (now on #/setup/StickerTemplate "Templates") | Not changed |
| StorageBillingRate (`StorageBillingRate`) | created and deleted | Pass |
| StoredValueProfile (`StoredValueProfile`) | created and deleted | Pass |
| Style (`Style`) | not open to this role, or not a plain record screen (now on #/setup/Style "Jewelry Style") | Not changed |
| TaskDispatchStrategy (`TaskDispatchStrategy`) | Guide's test values refused (422 GLOBAL-0002): Invalid format for Sort Order. Please enter a valid value. | Refused |
| TaxRegimeRule (`TaxRegimeRule`) | created and deleted | Pass |
| TaxSlab (`TaxSlab`) | created and deleted | Pass |
| TDSSection (`TDSSection`) | created and deleted | Pass |
| TradeChargeCode (`TradeChargeCode`) | Guide's test values refused (422 FIN-0892): This charge code is missing a setting. | Refused |
| TradeChargeRule (`TradeChargeRule`) | not tried - needs charge_code records first | Not changed |
| Trailer (`Trailer`) | not open to this role, or not a plain record screen (now on #/setup/Trailer "Trailers") | Not changed |
| TrainingProgram (`TrainingProgram`) | created and deleted | Pass |
| TravelSection (`TravelSection`) | created and deleted | Pass |
| UOM (`UOM`) | created and deleted | Pass |
| UOMConversion (`UOMConversion`) | Guide's test values refused (422 GLOBAL-0002): Invalid format for To UOM. Please enter a valid value. | Refused |
| UserShortcut (`UserShortcut`) | created and deleted | Pass |
| UserWorkSchedule (`UserWorkSchedule`) | created and deleted | Pass |
| Vendor (`Vendor`) | not open to this role, or not a plain record screen (now on #/setup/Vendor "Vendors") | Not changed |
| VendorChange (`VendorChange`) | created and deleted | Pass |
| VendorOnboarding (`VendorOnboarding`) | created and deleted | Pass |
| Voucher (`Voucher`) | not open to this role, or not a plain record screen (now on #/setup/Voucher "Coupons") | Not changed |
| WaveTemplate (`WaveTemplate`) | created and deleted | Pass |
| WebhookSubscription (`WebhookSubscription`) | not created on a live site: it sends to the outside, runs on a timer or is written only by the server | Not changed |
| WeeklySchedule (`WeeklySchedule`) | created and deleted | Pass |
| WorkCenter (`WorkCenter`) | created and deleted | Pass |
| Workflow (`Workflow`) | no New on the list: made on its own page (628.14), or a custom screen | Not changed |
| WorkflowTask (`WorkflowTask`) | no New on the list: made on its own page (628.14), or a custom screen | Not changed |
| Zone (`Zone`) | created and deleted | Pass |
