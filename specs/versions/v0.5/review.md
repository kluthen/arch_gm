# v0.5 — owner review register

Status: **closed 2026-12-14: the owner confirmed every call below as
written (spec D472).** Opened that day on branch `v0.5-prep` with the
[master spec](master-spec.md) draft. The owner ruled the parts' shape
and every question raised on them (spec D415–D429, D433–D435,
D438–D440, D445–D452); the points left to the spec writer were decided
as calls, each logged in [../../decisions.md](../../decisions.md). The
master spec's section 30 states each in plain words with its
consequences; this page maps them to the log and stays as the record.
No item is open.

At the approval the owner also accepted ux-writer's more-boxes design
(spec D473) and ruled its UI questions: a box's data listed by name
(D474), the resize offer showing current disk usage (D475, D480; D476,
a call that also covered CPU and memory, superseded), object storage's
month-to-date estimate (D477), no choice of lane colours (D478), no
omniscient view in the UI (D479).

**Reversal cost** — *low*: a parameter or a paragraph; *medium*: a
module or a screen reworked, tests regenerated; *high*: pervasive in
the code.

| MS §30 item (confirmed) | Decision | What | Where (MS) | Reversal cost |
|---|---|---|---|---|
| 1 | spec D430 | per-box class index; honest cost at the caps; the speed promise read for it | §7.4, §26 | medium |
| 2 | spec D431 | a throughput limit beside IOPS | §11.3 | medium |
| 3 | spec D432 | the first review's precision fixes | §6, §7.3–§7.5, §8.1, §11, §22 | low each |
| 4 | spec D436 | object storage's details | §11.5 | medium |
| 5 | spec D437 | the data-loss events | §17 | medium |
| 6 | spec D441, D455 (database image) | a box's copy is its image | §12, §15.4 | medium |
| 7 | spec D442 | the policy's shape | §13 | medium |
| 8 | spec D443 | the research's numbers as defaults | §13–§15, §20 | low |
| 9 | spec D444 | other actions folded into the two buttons | §13, §16, §17, §21.3 | medium |
| 10 | spec D453 | transfers tick by tick, equal line shares | §14.1 | high once built |
| 11 | spec D454 | a restore into its own box; another box a test | §15.1 | high |
| 12 | spec D455 | bringing a box back with the restore button | §15.4 | medium |
| 13 | spec D456 | a server's image at its system disk's rate | §12 | medium |
| 14 | spec D457 | the broken backup names a data or an image | §17 | low |
| 15 | spec D458 | when a loss is settled, its shock, the tier's objectives | §18, §19 | medium |
| 16 | spec D459 | egress charged, superseding D436's clause | §20 | low |
| 17 | spec D460 | the durability state section | §22 | medium |
| 18 | spec D461 | copies on a database box use its capacity | §14.1 | low |
| 19 | spec D462 | the second review's precision fixes | §13–§17, §21 | low each |
| 20 | spec D463 | encryption and `restoring` in the engine's box states | §15.5 | high once built |
| 21 | spec D465 | the shock's edges | §19 | low |
| 22 | spec D466 | a transfer sequence number; 16 policies | §14.1 | low |
| 23 | spec D467 | a removable disk in its box is online | §14.3 | low |
| 24 | spec D468 | a region's outage changes reach, not state | §15.5, §17 | low |
| 25 | spec D469 | a decode check for encrypted or `restoring` boxes | §22 | low |
| 26 | spec D471 | the master spec's fill-ins at consolidation | §21.5, §23, §24 | low |

Confirmed with them, without a §30 item of their own: spec D464 (the
durability section's presence, folded into item 17) and D470 (restart
and resize not offered, folded into item 20).
