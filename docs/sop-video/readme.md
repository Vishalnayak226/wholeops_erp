---
doc_id: DOC-SOP-VIDEO-README-20261005
title: Modular ERP process video library
type: procedure
status: draft
owner: product-owner
approvers: [operations-owner, finance-owner]
audience: [trainers, operators, administrators]
applies_to: 2026-10-05 local training edition
authority: proposed-policy
confidentiality: internal
last_verified: 2026-12-14
review_by: 2027-02-16
supersedes: none
superseded_by: none
---

# Modular ERP process videos

Open [the chapter player](index.html) for step navigation, or play a whole
chapter as one seekable video from `output/` - one file per chapter.

**Watching order (ask 473).** Videos are numbered: an area is `1`, a chapter in
it `1.1`, a step in that chapter `1.1.1`. A chapter file is named by its number
and title (`output/5.1 Online order.webm`), so the folder sorts in the order to
watch; the areas and chapter numbers are in [project.json](project.json), and
the player shows them on every chapter and step.

**Two folders, two jobs.** `media/` holds the 108 short step clips, one per step.
They are the building blocks: one clip is reused by every chapter that needs that
step (the vendor setup clip sits in six chapters), the player plays them one by
one, and a changed screen means re-recording only its clip. `output/` holds the
50 whole chapters joined from those clips with start, step and end cards: the
files to watch straight through or hand to a client.
As of 2026-12-14 (ask 540) there are **50 chapters in 9 areas**. 59 clips are kept from the
0.27.0 recording, 5 were re-recorded because finished development changed the
step, 44 are new, and 10 more (ask 540) film variants, truck loading and 3PL billing. [coverage.md](coverage.md) has the per-chapter sign-off list, what is
not filmed and why, and how to upload the chapters. This is still a **draft training
edition**: the clips come from a disposable training database, and no business owner has
signed a chapter off. `output/all-ready.webm` is the
earlier Purchase Requisition walkthrough, kept as it was.

The recordings themselves (`media/` and `output/`, about 630 MB) are **not in git** -
they live on the machine that recorded them and are rebuilt from the tracked
scripts and tools here. How the finished chapters reach clients is still to be
decided (checklist 57.12a); once it is, this paragraph will say where they are.
The 2026-10-11 chapter drafts are kept in `output/previous-2026-10-11/`, and the
clips and chapters replaced on 2026-12-05 in `media/previous-2026-11-17/` and
`output/previous-2026-11-17/`, until the owner signs the new edition off.

## How the chapters work

Each chapter in [project.json](project.json) has an explicit start, ordered steps,
actor and end. Prerequisite setup is *referenced again* in every dependent process:
the Vendor setup clip appears in both PO and GRN, for example. A viewer can start
at any chapter without relying on an earlier video. See the exact human narration
and captions in [scripts.md](scripts.md), and the release/gap register in
[coverage.md](coverage.md).

To replace a changed step, update its script and `tools/scenes.cjs`, record only
that segment, verify its UI save and readback, then copy its reviewed WebM to
`media/<segment-id-in-kebab-case>.webm`. Keep the segment ID and referenced chapters
stable. If the changed master data affects later transactions, mark those dependent
clips stale and re-record them too. Never publish a chapter with pending or stale
segments. The previous approved edition should remain available during review.

## Local playback and reassembly

Run `node docs/sop-video/tools/serve.cjs` at the project root, then open
`http://127.0.0.1:8122/`. The loopback player serves video byte ranges for seeking.
Run `node docs/sop-video/tools/validate.cjs` and
`node --test docs/sop-video/tools/video.test.cjs` after any manifest or player
change. To reassemble complete chapters, set `SOP_OUTPUT_DIR` to a private scratch
directory outside this repository and run
`node docs/sop-video/tools/assemble.cjs all-ready`; inspect the output before
copying it into `output/`. The assembler includes start, step and end cards and
uses Playwright Chromium and its FFmpeg binary. Incomplete chapters are rejected.

`tools/record.cjs` uses Playwright against a **loopback-only** test ERP and requires
`SOP_STORAGE_STATE` pointing to a private authenticated storage-state file; never
commit that file, access tokens or live customer data. Use an isolated disposable
database, test personas and clearly labelled fixtures. The recording command is
`node docs/sop-video/tools/record.cjs <segment-id>`, with `SOP_BASE_URL`,
`SOP_OUTPUT_DIR` and `SOP_FIXTURE_DIR` set for the local session. A recording never
prints: the recorder keeps a PrintBridge installed on the recording computer out of the
browser, so a print takes the path of a computer without it. Review the raw
clip and transaction readback before copy-in. Replacing one segment must never
require re-recording unrelated steps.

**A fresh training database (ask 472).** Migrate an empty database, then run
`node docs/sop-video/tools/seed.cjs` with the same `SOP_*` variables. Through the
app's own API it adds the training company, the warehouse and the shop (by the
names the clips show: *Audit Distribution Center*, *Audit Retail Store*), one
courier for every pincode (so Pack books it), puts `manager1` at the warehouse
(an approval goes to a manager at the record's location) and `cashier1` at the
shop, adds `controller1` (a second top-level account in the Accounts department:
a journal voucher's approver is never its maker), and starts the run state with
the clips' tag, *Nov 2026 A*. A re-recorded step then shows the same names as
the clips around it. A full pass records the segments in the order of
`project.json`'s `segments` list, which is the order each step's fixtures are
made in. Chapter order is not: it puts `user_setup` before `department_setup`
and 55 of 118 steps fail (57.12a). Even in that order, two chains need a record
of their own, as their clips were made: `asn_create` needs an approved PO with
nothing received (`grn_post` has received the first in full, and `po_create`
after the variants chapter opens the variant grid instead), and
`pack_for_loading` needs an order not yet shipped (run `oms_manual_order` again).
Sign in as each persona with its own storage-state file:
the journal voucher approval as `controller1`, other approvals and the appraisal
review as `manager1` (never their maker), the return refund as `admin` (the seed
puts no manager at the shop), till steps as `cashier1`, everything else as
`admin`. A storage-state file made from a minted token needs
`erp_printbridge_seen` in its local storage, as on a computer that has had
PrintBridge; without it every sticker print stops on Install PrintBridge
(441.2). On a fresh database `cashier1` still has
the shipped password and `controller1` the first password the seed prints once;
each must set its own at first sign-in (178.1): do that once before recording. The videos have no voice (owner, 2026-12-05): each
step's narration is the `## <script>` paragraph in [scripts.md](scripts.md) that
the segment's `script` names, shown under the video in the player and on the
step's card in an assembled chapter.
