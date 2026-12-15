# Archive: v0.5 built (released, owner's end review open)

Status: archived 2026-12-15. A partial pass: v0.5 ("More boxes, and
data durability") is built, all six waves merged into `main`
(08a8184), its release gate passed on `v0.5-rg` and merged (51d5012),
with H1 and the owner's global review (the
[wave log](../../versions/v0.5/wave-log.md) holds every wave's
record). The owner's items are still open: the end review of every
call logged in the wave log's owner end-review lists (spec D483–D546
among them, with ux-writer's), the held atom texts, the global
review's proposals and issues ISS-006 to ISS-009, the contract's
version and the push (the
[release notes](../../versions/v0.5/release-notes.md)' "Not done").
This pass archives only what is already closed: the decisions log's
D415–D481 (v0.5's preparation: the owner's rulings and direction, the
calls the owner confirmed with the master spec, D472, and the
lexicon's terms) and the questions O56, O58–O63, O65, O67–O76, O78,
O79, closed by the owner's rulings. Everything from D482 stays live:
D482 is the roadmap's v0.6, D483 onwards v0.5's wave-time calls and
rulings, kept for the end review. v0.4's (D310–D414), v0.3's and
v0.2's entries still wait for their own end reviews.

D499 asks that an upgraded scenario's earlier records, kept beside the
new ones, be pruned at the latest when the upgrading version is
archived: v0.5 kept none (the wave log's chunk 3 and release-gate
entries), so nothing is pruned here.

## Archived files

| File | What it was |
|---|---|
| [decisions-D415-D481.md](decisions-D415-D481.md) | The decisions log's entries D415 to D481, verbatim. |
| [open-questions-O56.md](open-questions-O56.md) | O56, the closed question's line as the live register kept it. |
| [open-questions-O58-O63.md](open-questions-O58-O63.md) | O58–O63, the closed questions' lines, in the register's order. |
| [open-questions-O65-O79.md](open-questions-O65-O79.md) | O65, O67–O76, O78, O79, the closed questions' lines, in the register's order. |

The questions are three files, not one, because O57 and O64 sit
between them and are still open: each file is a closed range. O66 and
O77 were never used. Relative links in `decisions-D415-D481.md` were
written from `specs/`.

## Left in place

Nothing was moved out of `versions/` or the topic drafts. Every
document of v0.5 stays where it is:

| Document | Role | Why it stays |
|---|---|---|
| [versions/v0.5/README.md](../../versions/v0.5/README.md) | v0.5's page | The version's index. |
| [versions/v0.5/master-spec.md](../../versions/v0.5/master-spec.md) | v0.5's specification, authoritative for what it adds to v0.1–v0.4 | The contract for the running code; the live home of most rows below. |
| [versions/v0.5/review.md](../../versions/v0.5/review.md) | The review register of the master spec's calls, all confirmed (D472) | The record the master spec's §30 maps to; kept beside the open end review. |
| [versions/v0.5/build-plan.md](../../versions/v0.5/build-plan.md) | The build plan, v28 | Its gates and measures hold the end review's items. |
| [versions/v0.5/wave-log.md](../../versions/v0.5/wave-log.md) | The wave driver's record | Holds the owner end-review lists and the held atom texts, still open. |
| [versions/v0.5/release-notes.md](../../versions/v0.5/release-notes.md) | What v0.5 does, its figures, what is not done | Its "Not done" table is open. |
| [versions/v0.5/gm-brief-api-gateway.md](../../versions/v0.5/gm-brief-api-gateway.md) | G6: the reference scenario's brief | Its calls (D538) are in the end review. |
| [versions/v0.5/global-review.md](../../versions/v0.5/global-review.md), [global-review-notes/](../../versions/v0.5/global-review-notes/) | The owner's global review at v0.5's end and the four reviewers' notes | Its proposals wait on the owner; it feeds v0.5.1–v0.5.4 (D548). |
| [topology-and-call-trees.md](../../topology-and-call-trees.md), [data-durability.md](../../data-durability.md) | v0.5's two topic drafts, settled | Live: the home of most of the facts below; open O64 is cited from them. |

## Where it now lives

"Fact" is a ruling stated in a live document; "history" one that
governed only how v0.5 was prepared. "MS v0.5" is the v0.5 master
spec. A question's ruling is the decision named in its row.

| ID | Ruling | Now lives in | |
|---|---|---|---|
| O56 | how a journey's call tree is written | D423 (below) | closed |
| O58 | journeys of different criticality | D424 (below) | closed |
| O59 | the data behind a lane view | D425, D420 (below) | closed |
| O60 | circular dependencies | D426 (below) | closed |
| O61 | internal traffic | D427 (below) | closed |
| O62 | a third party's inbound traffic | D428 (below) | closed |
| O63 | how traffic loads a box's resources | D429 (below) | closed |
| O65 | off-site backups | D433–D435 (below) | closed |
| O67 | backup policies and copies | D439, D442 (below) | closed |
| O68 | continuous backup and point-in-time recovery | D445 (below) | closed |
| O69 | the restore button | D446 (below) | closed |
| O70 | restore tests and broken backups | D447 (below) | closed |
| O71 | what customers feel of a data loss | D448 (below) | closed |
| O72 | replication in v0.5 | D449 (below) | closed |
| O73 | RPO, RTO and service tiers | D450 (below) | closed |
| O74 | removable media | D451 (below) | closed |
| O75 | what the player sees and does | D440, D444 (below) | closed |
| O76 | the money of backups | D452 (below) | closed |
| O78 | a settled loss in a minute without traffic | live D523; [MS v0.5](../../versions/v0.5/master-spec.md) §19 | closed |
| O79 | the path of the restore button's refusals | live D524; [MS v0.5](../../versions/v0.5/master-spec.md) §21.3 | closed |
| D415 | D202's deferral revised: more boxes move into v0.5 | [roadmap](../../../docs/roadmap.md) v0.5, v0.8; [topology-and-call-trees.md](../../topology-and-call-trees.md); [extension-points.md](../../extension-points.md) v0.5, v0.8, v0.9 rows | fact |
| D416 | box naming (`api-gateway-1`, `db-auth-1`) is guidance for the game master, not a rule | [topology-and-call-trees.md](../../topology-and-call-trees.md) §3 | fact |
| D417 | v0.5's map terms | [lexicon](../../../docs/lexicon.md) | fact |
| D418 | more boxes' draft v2 terms | [lexicon](../../../docs/lexicon.md); [topology-and-call-trees.md](../../topology-and-call-trees.md) | fact |
| D419 | a box used twice is its load twice | [topology-and-call-trees.md](../../topology-and-call-trees.md) §5.2 | fact |
| D420 | without monitoring a lane shows existence only | [topology-and-call-trees.md](../../topology-and-call-trees.md) §9.1 | fact |
| D421 | the caps are performance limits, not design limits | [topology-and-call-trees.md](../../topology-and-call-trees.md) §3, §9.4, §9.5 | fact |
| D422 | a box's resources come from its kind, a call's costs from its step | [topology-and-call-trees.md](../../topology-and-call-trees.md) §10.2 | fact |
| D423 | O56 ruled: how a call tree is written and its rules | [topology-and-call-trees.md](../../topology-and-call-trees.md) §3, §4 | fact |
| D424 | O58 ruled: prerequisite journeys | [topology-and-call-trees.md](../../topology-and-call-trees.md) §7 | fact |
| D425 | O59 ruled: the lane data | [topology-and-call-trees.md](../../topology-and-call-trees.md) §10.2, §12 | fact |
| D426 | O60 ruled: circular dependencies allowed | [topology-and-call-trees.md](../../topology-and-call-trees.md) §5; [roadmap](../../../docs/roadmap.md) v0.10 | fact |
| D427 | O61 ruled: internal traffic as workloads | [topology-and-call-trees.md](../../topology-and-call-trees.md) §8 | fact |
| D428 | O62 ruled: third parties' inbound traffic | [topology-and-call-trees.md](../../topology-and-call-trees.md) §3, §8; [roadmap](../../../docs/roadmap.md) v0.14 | fact |
| D429 | O63 ruled: how traffic loads a box's resources | [topology-and-call-trees.md](../../topology-and-call-trees.md) §9, §10.1 | fact |
| D430 | a per-box class index, the cap scenario's honest cost, and quality.md §4 read for it | [topology-and-call-trees.md](../../topology-and-call-trees.md) §4.4, §12; [quality.md](../../quality.md) §4, §7 | fact |
| D431 | a throughput limit beside IOPS | [topology-and-call-trees.md](../../topology-and-call-trees.md) §9.2, §9.3 | fact |
| D432 | the review's precision fixes | [topology-and-call-trees.md](../../topology-and-call-trees.md) §3–§5, §9, §11, §15 | fact |
| D433 | O65 ruled: object storage is a new box kind in v0.5, doing both jobs | [topology-and-call-trees.md](../../topology-and-call-trees.md) §9.5 | fact |
| D434 | O65 ruled: what makes an off-site copy pay off | [topology-and-call-trees.md](../../topology-and-call-trees.md) §15 | fact |
| D435 | O65 ruled: a physical-media restore costs the site's travel time plus the disk's read rate | [topology-and-call-trees.md](../../topology-and-call-trees.md) §15 | fact |
| D436 | object storage's details | [topology-and-call-trees.md](../../topology-and-call-trees.md) §3, §9.5 | fact; its "no egress in v0.5" superseded by D459 |
| D437 | the data-loss events | [topology-and-call-trees.md](../../topology-and-call-trees.md) §15 | fact |
| D438 | backups apply to every box kind | [data-durability.md](../../data-durability.md) §2 | fact |
| D439 | the policy is the centre of the game | [data-durability.md](../../data-durability.md) §3 | fact |
| D440 | the player's surface is policies and two buttons, backup and restore | [data-durability.md](../../data-durability.md) §4.4, §5, §7 | fact |
| D441 | a server's copy is its image | [data-durability.md](../../data-durability.md) §2 | fact |
| D442 | the policy's shape | [data-durability.md](../../data-durability.md) §3 | fact |
| D443 | the research's numbers replace draft v1's defaults | [data-durability.md](../../data-durability.md) §3–§5, §12 | fact |
| D444 | the other actions folded into D440's surface | [data-durability.md](../../data-durability.md) §4.3, §6, §7 | fact |
| D445 | continuous backup is `kind: continuous` | [data-durability.md](../../data-durability.md) §4.2 | fact |
| D446 | the restore button | [data-durability.md](../../data-durability.md) §5, §8 | fact |
| D447 | a test is a restore into another box | [data-durability.md](../../data-durability.md) §6, §8 | fact |
| D448 | a data loss is a shock | [data-durability.md](../../data-durability.md) §11 | fact |
| D449 | no database replicas in v0.5 | [data-durability.md](../../data-durability.md) §10 | fact |
| D450 | a data's tier is `targets: {rpo, rto}` | [data-durability.md](../../data-durability.md) §9 | fact |
| D451 | a removable disk may be a target | [data-durability.md](../../data-durability.md) §4.3 | fact |
| D452 | the money of backups | [data-durability.md](../../data-durability.md) §12 | fact |
| D453 | a transfer progresses tick by tick | [data-durability.md](../../data-durability.md) §4.1, §5.2 | fact |
| D454 | a restore goes into the box the copy came from | [data-durability.md](../../data-durability.md) §5.1 | fact |
| D455 | bringing a box back is the restore button | [data-durability.md](../../data-durability.md) §2, §5.4, §8 | fact |
| D456 | a server's image moves at its system disk's `mb_s` | [data-durability.md](../../data-durability.md) §2; [topology-and-call-trees.md](../../topology-and-call-trees.md) §4.4, §9.1 | fact |
| D457 | `backup_broken` names a `target` | [data-durability.md](../../data-durability.md) §8 | fact |
| D458 | a data loss is settled | [data-durability.md](../../data-durability.md) §5.3, §9, §11 | fact |
| D459 | D452's egress supersedes D436's "no egress in v0.5" | [topology-and-call-trees.md](../../topology-and-call-trees.md) §9.5, §17.2; [data-durability.md](../../data-durability.md) §12 | fact |
| D460 | the durability save section | [data-durability.md](../../data-durability.md) §14 | fact |
| D461 | copies on a database box use its capacity | [data-durability.md](../../data-durability.md) §4.1 | fact |
| D462 | the review's precision fixes | [data-durability.md](../../data-durability.md) §3, §4, §5.2, §7, §8 | fact |
| D463 | encryption and `restoring` in the engine's box states | [data-durability.md](../../data-durability.md) §5.4, §5.5 | fact |
| D464 | the durability section's presence | [data-durability.md](../../data-durability.md) §14 | fact |
| D465 | the shock's edges | [data-durability.md](../../data-durability.md) §11 | fact |
| D466 | a transfer sequence number | [data-durability.md](../../data-durability.md) §4.1 | fact |
| D467 | a removable disk left in its box is online | [data-durability.md](../../data-durability.md) §4.3, §8 | fact |
| D468 | a `region_outage` changes a cloud box's reach, not its state | [data-durability.md](../../data-durability.md) §5.5, §8 | fact |
| D469 | a decode check after the durability section | [data-durability.md](../../data-durability.md) §14 | fact |
| D470 | restart and resize are not offered | [data-durability.md](../../data-durability.md) §5.5, §16.2 | fact |
| D471 | the v0.5 master spec drafted | [MS v0.5](../../versions/v0.5/master-spec.md), [versions/v0.5/review.md](../../versions/v0.5/review.md) | history: the master spec drafted |
| D472 | the owner confirms every call of the v0.5 master spec's review | [versions/v0.5/review.md](../../versions/v0.5/review.md) (the record), [MS v0.5](../../versions/v0.5/master-spec.md) §30 | history: the review closed |
| D473 | ux-writer's more-boxes design calls accepted | [MS v0.5](../../versions/v0.5/master-spec.md) §21, §25; [topology-and-call-trees.md](../../topology-and-call-trees.md) §10.3, §17.1 | fact |
| D474 | the player view lists each data a box holds by name | [MS v0.5](../../versions/v0.5/master-spec.md) §21.1 | fact |
| D475 | the resize offer shows the box's current usage beside each size and marks the sizes that cannot hold it | [MS v0.5](../../versions/v0.5/master-spec.md) §21.3 | fact |
| D476 | "current load" covers CPU, memory and disk | — (D480 rules it, in [MS v0.5](../../versions/v0.5/master-spec.md) §21.3) | history: superseded by D480 |
| D477 | the costs block shows a month-to-date estimate of cloud object storage's charge before the 1st | [MS v0.5](../../versions/v0.5/master-spec.md) §21.1 | fact |
| D478 | no player choice of lane colours in v0.5 | [MS v0.5](../../versions/v0.5/master-spec.md) §25 | fact |
| D479 | the omniscient view in the UI is not in v0.5 | [MS v0.5](../../versions/v0.5/master-spec.md) §25, §31 | fact |
| D480 | "current load" in the resize offer means disk only | [MS v0.5](../../versions/v0.5/master-spec.md) §21.3 | fact |
| D481 | the v0.5 build plan v1 approved | [versions/v0.5/build-plan.md](../../versions/v0.5/build-plan.md) | history: the build plan approved |
