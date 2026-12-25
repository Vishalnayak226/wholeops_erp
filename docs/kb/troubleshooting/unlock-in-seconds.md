---
title: Open any lock in seconds
section: Troubleshooting
order: 5
summary: "Someone is locked out: till, PIN, password, phone or coupon codes. One table says what to click."
audience: admin
last_verified: 2026-12-25
screens: [users]
doc_id: DOC-B791C72DBC
type: procedure
status: draft
owner: documentation-maintainer
approvers: [documentation-maintainer, documentation-maintainer]
applies_to: source documentation; scoped release acceptance required
authority: canonical
confidentiality: internal
review_by: 2027-03-25
supersedes: none
superseded_by: none
verification_scope: metadata and lifecycle classification; domain acceptance pending
topic_type: how-to
module: operations
task: Open a lock
prerequisites: Signed-in Admin or Super Admin; for your own login, the laptop that releases the ERP
---

# Open any lock in seconds

Find the lock, do the click.

| What they see | What you do | Who |
|---|---|---|
| **Too many sign-in attempts**, or the right password is refused | **Settings > Users > Unlock** | Admin |
| Staff PIN locked | **Settings > Users > Unlock** | Admin |
| Coupon or gift card entry locked | **Settings > Users > Unlock** | Admin |
| Forgot the password | **Settings > Users > ⋯ > Reset Password** | Super Admin |
| Lost the phone with the 6-digit code | **Settings > Users > ⋯ > Reset 2FA** | Admin |
| **Till locked** | Enter the PIN, or **Use password** and sign in | Anyone at the till |
| You are the only administrator and you are locked out | **Unlock-Login** on the laptop (below) | Owner |

## Unlock a person

1. Open **Settings > Users**.
2. A locked person shows a red **Locked** badge. Click **Unlock** on the row.
3. They sign in again straight away, with the same password and PIN.

No badge, but they still cannot sign in? Click **⋯ > Unlock**. The short wait
after wrong passwords does not show a badge.

**Unlock** opens every lock on that person at once. It does not change the
password, the PIN or the phone code.

## Forgotten password

1. On the person's row, click **⋯ > Reset Password** and type a reason.
2. Give them the one-time password. It also opens their locks.
3. They sign in with it and choose their own password.

Resetting an administrator's password needs a second Super Admin to approve.
**Forgot password?** on the sign-in page only works when e-mail is set up for
the server. If it is not, the page says to ask an administrator.

## Your own login

If another administrator can sign in, ask them to click **Unlock**. If nobody
can:

1. On the laptop, double-click **Unlock-Login** in the project's `.local`
   folder.
2. Press Enter for **app** and Enter for **admin**, or type another client and
   user name.
3. Choose **1** locked, **2** forgot the password, **3** lost the phone, or
   **4** both.
4. Sign in. For 2 and 4, use the one-time password it shows.

It needs the laptop's own key to the server. On another computer with that key,
run `pwsh scripts/unlock-user.ps1`.

## So it never blocks you

- Keep a second Super Admin on every client.
- Save your recovery codes away from your phone.

Every unlock is in the Activity Log as `USER_UNLOCKED`, or
`USER_UNLOCKED_FROM_HOST` when it was done from the laptop.
