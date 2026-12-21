---
doc_id: DOC-ENG-AGENTS
title: How to work on this ERP
type: procedure
status: active
owner: product-owner
approvers: [product-owner, engineering-owner]
audience: [developers, ai-sessions, reviewers]
applies_to: every fix or change, by any AI tool or developer
authority: canonical
confidentiality: internal
last_verified: 2026-12-20
review_by: 2027-03-20
supersedes: none
superseded_by: none
---

# AGENTS.md - how to work on this ERP

Read this first, whichever tool you are: Claude, Codex or GPT, Antigravity, or a person. It is
short on purpose. It says where to look, so a fix costs few tokens. The rules themselves are in
[CONTRIBUTING.md](CONTRIBUTING.md), the project constitution, which outranks this file. If
`.local/agents-local.md` exists, read it too: it holds this laptop's ports and traps and is never
committed. (Item 615.1.)

## What this is

- One Go server (`cmd/server`) on PostgreSQL, with one schema per client (`tenant_<name>`).
- Business logic is one Go package, `engines/`. HTTP routes, middleware and handlers are in
  `internal/server/`. Migrations are in `db/migrations/`.
- The browser app in `public/` is plain JavaScript, CSS and HTML, served as is: no npm, no
  bundler, no build step.
- Setup and the full verification commands are in
  [docs/engineering/developer-setup.md](docs/engineering/developer-setup.md).
- The current state of the working tree is in `docs/ai_handover.md` §6; read it first.

## Never open these whole

Search first (`grep -n`), then read only the lines you need. Check a file's size in bytes
(`wc -c`) before you open it; over about 60 KB, never read it whole.

| File | Size (2026-12-20) | How to use it |
|---|---|---|
| `docs/project_ledger.md` | 1.8 MB | Write it with `docs/record-ask.ps1`; the newest section sits near the top |
| `docs/micro_checklist.md` | 0.9 MB | Grep an item id or a `### MOD › Sub-module` heading |
| `docs/archive/*` | up to 0.9 MB | Closed history only, grepped by item id |
| `docs/brain/brain-map.md`, `docs/qa/generated/page-inventory.md` | 0.45 MB each | Grep a file or screen name |
| `public/app.js`, `public/view-procurement.js` and the other big `view-*.js` | 0.1-0.4 MB | Grep the function name |
| `internal/server/routes.go`, `route_capabilities.go`, `error_catalog_*.go` | 0.15-0.37 MB | Grep the route or the message |
| `docs/ai_handover.md` | 52 KB | Read §6 only (grep `^## 6`) |

A file whose name ends in `_generated.go`, or that says GENERATED at the top, is made by a tool.
Never edit it by hand: change the source it names and rerun that tool.

## Find the code in two steps

- **A screen:** the address bar shows `#/view/<id>`. Run
  `grep -n "#/view/<id>" docs/qa/generated/page-inventory.md`. The block it lands in names the
  screen's file, then lists every API route the screen calls, with its Go handler, business
  command and the test that reaches it. Read only that block.
- **An error message:** grep a few of its words in `internal/server/error_catalog_*.go` to get
  its code (such as `APIKEY-0501`), then `grep -rn "<code>" internal engines` finds where it is
  raised. The reference number the user sees is in the server log.
- **A rule or a table:** `grep -rln "<word>" engines --include=*.go`. Every source file opens
  with a comment saying what it does.
- **An area:** grep a file name in `docs/brain/brain-map.md` to see its region and what it touches.
- **Tests that read your file:** `grep -rl "<file name>" --include=*_test.go .` Some tests read
  screens, scripts, registers and docs as source; run those too.

## Make a change

1. **Record the ask first** (constitution Article 8; see *Records* below).
2. **Change the least code that fixes it**, at the shared point every caller runs through
   (Article 1). Reuse the existing pattern; add no dependency.
   **Any fix fixes everywhere** (constitution, second principle): before Done, grep every reader
   of each record type, field and function you changed (reports, screens, exports, prints, API
   routes, jobs), fix or check each, and add a test. The ready check's `everywhere` step lists the
   readers and warns when you write stored data.
3. **Build and test only what you changed** (First principle): `go build ./engines/` and
   `go test -p 1 -run <TestName> ./engines/`. For a browser file: `node --check public/app.js`,
   or for a module `Get-Content -Raw public/view-x.js | node --input-type=module --check`.
4. **Before you call work done**, put your files and items on a card, then run the ready check:
   `pwsh -NoProfile -File release/scripts/Set-Card.ps1 -Name <you> -Ask <n> -Items "<n.1>,<n.2>" -Files "<a>,<b>" -State building`
   then `pwsh -NoProfile -File release/scripts/Invoke-ReadyCheck.ps1 -Ask <n>`. It builds HEAD
   plus your files and runs gofmt, vet, your tests, the tests that read your files, the guard
   tests (`release/guard-tests.txt`, the code-reading tests GitHub runs first), the layout, doc
   and brain checks. It waits for other Go jobs by itself. Done only on green.
5. **Update the records** and, for a change a user can see, the
   [user guide](docs/guides/user-guide.md) and the [admin guide](docs/guides/admin-guide.md)
   (Article 2).
6. **Commit only when the owner asks.** Stage only the files you changed, by name; never
   `git add -A` or `git add .`. Releases go only through `release/` (below).

## Records

Three files track the project. Every ask from the owner, however small, is recorded **before**
building starts. Nothing the owner said may exist only in chat.

**Write them with `docs/record-ask.ps1`, not by opening them** (item 615.2). Each command changes
only its own lines, runs the checklist map and prints one line:

```
pwsh docs/record-ask.ps1 new      -Words "owner's words" -TakenAs "what it means"      # prints ask N
pwsh docs/record-ask.ps1 item     -Ask N -Sub "PROC › Purchase orders" -Title "What it does." [-Text "detail"]
pwsh docs/record-ask.ps1 status   -Id N.1 -Status Done -Note "Verified: how." -Tick  # -Id N for the run header
pwsh docs/record-ask.ps1 ledger   -Heading '"owner words" - what changed (YYYY-MM-DD, ask N; files)' -Text "line`nline"
pwsh docs/record-ask.ps1 handover -Text "**YYYY-MM-DD ask N (...): Done** (ledger §M). What changed."
```

`grep -n '^### ' docs/micro_checklist.md` lists the sub-modules. The rules the script follows:

- **`docs/micro_checklist.md`**: what is to do. It is arranged by ERP module
  (`## PROC — Procurement & Vendors`) and sub-module (`### PROC › Purchase orders`); that
  skeleton is permanent.
  - A new ask takes the next free number N (`pwsh docs/update-checklist-map.ps1` prints it).
  - Its run header goes at the end of `## Asks log`:
    `**YYYY-MM-DD - "the owner's words"** (ask N). Taken as: ... Items: N.1 (MOD › Sub-module). *Status: ...*`
  - Each item goes in the sub-module a user would look under (a PO screen fix is
    *PROC › Purchase orders*; *UI* holds only what every screen shares):
    `- [ ] **N.1 What it does.** For ask N. ... *Status: Not started*`
  - Ids are permanent and start with a digit; code comments and the release commit message use
    them. Never open a `## Stage` section. Add a sub-module only when nothing fits (and the same
    one in the archive), and a module only when the owner says so.
  - Statuses: Not started · Building · Built, not verified · Done · Needs decision · Blocked.
    Set one when the item is recorded and once more when the work finishes or blocks. A choice
    only the owner can make is written `[needs decision: ... (recommended: ...)]`, never guessed.
  - Tick `[x]` only once verified. Keep each entry to a few sentences.
  - After any edit, run `pwsh docs/update-checklist-map.ps1`.
- **`docs/project_ledger.md`**: what was built. When an ask is done, add one section above the
  newest, headed `## N. "owner's words" - what changed for clients (date, ask n, ...)`. Clients
  see that line as the release title, so its words before the first comma, semicolon or colon fit
  in 32 characters (the script refuses a longer one). Point to item ids rather than repeating
  the tracker.
- **`docs/ai_handover.md` §6**: the state of the working tree, newest line first: latest commit,
  what changed, what is running, what other work is open.

An archive pass moves `[x]` items, with their sub-items, to the same sub-module of
`docs/archive/micro_checklist_closed_stages.md`. Nothing else is written to an archive, and no
module or sub-module is ever deleted from either file.

## Hard rules (the constitution has the detail)

- **Any fix fixes everywhere:** a fix is done only when every reader of what it changed is fixed
  or checked. A change to stored data (a heal, a migration, a register row) checks every reader of
  that data; when a whole class of readers can drift, its test goes in `release/guard-tests.txt`.
- **Database:** every schema change is a new, additive migration that is safe to run twice, named
  `db/migrations/migrations_stage<N>_<M>_<what>.sql` for item N.M. Never edit a shipped one.
- **Client data:** a release never changes client data or resets a password a user set. Old
  records catch up through a Heal (`engines/data_healer.go`, run from Settings › Data Healer).
- **No secrets** in the repository: no keys, customer data or workstation paths.
- **New HTTP route:** list it in `internal/server/route_capabilities.go` too, or even a Super
  Admin gets GLOBAL-0011 "You do not have permission". The release regenerates
  `docs/security/attack_surface.json`.
- **Screens (Article 7):** title only, very short text, list first, one page per job, no number
  spinners, fits any window size and zoom.
- **One heavy job at a time** on this machine: Go builds and tests over many packages, the
  release, browser runs and the doc generators.
- **Files:** name a file by what it does (Article 4). After adding, moving or deleting files, run
  `pwsh docs/brain/update-brain.ps1` and `pwsh docs/update-docs.ps1`. In the brain map only
  `docs/brain/brain.map.json` is edited by hand; a file no region claims makes the redraw fail
  (`docs/brain/README.md`).
- **Shared tree:** other sessions may be editing. Never reset, stash, clean or rebase their work.

## Traps that each cost someone a round

- **Tests share one database:** always `go test -p 1`. Set both `DATABASE_URL` and
  `TEST_DATABASE_URL` to a migrated database, or the tests stop in seconds and look fine. A whole
  `engines` run takes about 45 minutes: pass `-timeout 70m`.
- **Fixture debris:** a failure on a shared development database may be another test's leftovers.
  Recheck on a fresh database (create it, then run the server once with `-migrate`).
- **One id space:** `documents.id` is one primary key across every doctype. An id built from
  another document's id needs a namespace (`<parent>::<suffix>`), or it collides silently.
- **`created_by`** on the first client references a real user, and test clients lack that key. A
  background job writes `ownerSQL(...)` (`engines/change_watch.go`) and names the real actor in
  the audit log.
- **An `UPDATE` of `documents`** must write `updated_by`, or its function calls
  `SetAuditActorTx` (`engines/audit_actor.go`).
- **SQL:** use `$n` placeholders, even for constants you trust.
- **Roles:** never compare a role to a string literal; use the predicates in `engines/roles.go`.
- **Times:** `documents` timestamps are in the session time zone, signed audit rows in UTC, and
  production runs in UTC. For a date in the browser use `todayISO()`, never
  `toISOString().slice(0,10)`.
- **Browser:** `data-act` belongs to the global click dispatcher; a click handler loses
  `e.currentTarget` after an `await`; screens are built off-page, so re-render into `#view-root`,
  not the captured container; a lazy module outside `LAZY_VIEW_MODULES` loads with a `./` path.
- **Line endings:** many files are CRLF on disk and LF in git; keep each file's own endings.

## Releases

- `release/Release.cmd` (`Invoke-Release.ps1`: every gate, then commit and push),
  `release/Deploy.cmd` (`Invoke-Deploy.ps1`: backup, deploy, host checks; a data change needs a
  YES) and `release/Cleanup.cmd`. The gate table is in [release/README.md](release/README.md).
- Work that must not ship yet goes in `release/hold.txt` (git-ignored, one path or glob a line).
- A problem a release let through becomes a new gate in `Invoke-Release.ps1` and a row in its
  README, in the same change. If a click fails because of the script itself, finish that release
  by hand and fix the script; a red test or a budget overrun is fixed in the code instead.
- The guard tests no longer run on the laptop at release: GitHub's first job runs them after the
  push, so a miss in your ready check costs the whole release another round.
- When the owner says release, push, deploy or go-live, every step of that release is approved,
  the Deploy click's YES included. The checks still run. Release takes about 15 minutes, so run
  it in the background.

## When several sessions run at once

- If `release/freeze.txt` exists, stop writing: a release or a shared fix is running. Wait for the
  owner's "continue". "A release is copying its snapshot" means try again in a minute.
- Each session keeps a board card (`release/scripts/Set-Card.ps1 -Name <session> -Ask <n> -Items
  ... -Files ... -State building -Next "<next step>"`) when it starts an ask, when its state
  changes and before it stops. A session that hands its ask on sets `-State idle`.
- Finish before a release's cut-off, or list your whole files in `release/hold.txt`. Don't keep
  editing shipping files after the cut-off, and don't wait on a release after its snapshot.
- Keep each ask's lines out of files another ask also changes; save them as a context patch
  (`git diff -U3`, never `-U0`) and pass it to the ready check with `-Patch`.
- Owner approvals go to the release rehearsal, which must pass every check before the cut-off.
- `release/README.md` ("Many sessions") has the detail.
