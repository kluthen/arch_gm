# Archive: v0.4 built (release gate under way)

Status: archived 2026-12-11. A partial pass: v0.4 ("Sites and
hardware") is built, all six waves merged into `main` (5dac27c), and
its release gate is under way on branch `v0.4-rg` (the
[wave log](../../versions/v0.4/wave-log.md) holds every wave's
record). The owner's items are still open: G8 (the end review of the
calls W26–W46 in v0.4's [review register](../../versions/v0.4/review.md),
with ux D144–D183 and the forced STABLE revisions it lists), G9
(earlier versions' owner items), G10 (CI on GitHub) and G11 (the
design set's two small follow-ups). This pass archives only what is
already closed: the decisions log's D259–D309 (v0.3's partial archive,
then v0.4's preparation: the owner's rulings and the calls W1–W25 the
owner reviewed, D300, D309) and the questions O24–O28, O31–O36, closed
by the owner's rulings. Everything from D310 stays live for G8 (W26
onwards), as does v0.4's review register. v0.7's entries (D318–D320,
D322, D327–D335; questions O37–O42) stay live: they belong to v0.7.
v0.2's (D84–D199) and v0.3's (D200–D258) rulings still wait for their
own end reviews (v0.2's G11, v0.3's G6).

## Archived files

| File | What it was |
|---|---|
| [decisions-D259-D309.md](decisions-D259-D309.md) | The decisions log's entries D259 to D309, verbatim, with the "v0.4's preparation" paragraph that opened them. |
| [open-questions-O24-O36.md](open-questions-O24-O36.md) | O24–O28 and O31–O36, the closed questions' lines as the live register kept them, in its order. |

O24–O36 is a closed range: O29 was reserved and never used, and O30's
text left the register when D293 closed it. O22 and O23 (closed by
D266, D267) and O30 survive only as named in the live register's
header; their rulings are archived here. Relative links in
`decisions-D259-D309.md` were written from `specs/`.

## Left in place

Nothing was moved out of `versions/`. Every document of v0.4 stays
where it is:

| Document | Role | Why it stays |
|---|---|---|
| [versions/v0.4/review.md](../../versions/v0.4/review.md) | The owner's review register: every call made in the owner's stead (W1–W46) | Still open: G8 is the owner's review of W26–W46. |
| [versions/v0.4/master-spec.md](../../versions/v0.4/master-spec.md) | v0.4's specification, authoritative for what it adds to v0.1–v0.3 | The contract for the running code. |
| [versions/v0.4/build-plan.md](../../versions/v0.4/build-plan.md) | The build plan, 25 chunks in six waves | G8–G11 and the release gate are open in it. |
| [versions/v0.4/wave-log.md](../../versions/v0.4/wave-log.md) | The wave driver's record | The driver's record; still being written (the release gate). |
| [versions/v0.4/gm-brief-player-character.md](../../versions/v0.4/gm-brief-player-character.md) | G7: the game master's brief for the player character's rewordings | Under review: W45 (D402, D404) is part of G8. |
| [player-character.md](../../player-character.md), [sites-and-hardware.md](../../sites-and-hardware.md), [hardware-catalogue.md](../../hardware-catalogue.md) | Standing documents and topic drafts v0.4 added | Live: they describe the product, not the milestone (the player character is never archived, D293). |

## Where it now lives

"Fact" is a ruling stated in a live document; "history" one that
governed only how v0.3 was archived or v0.4 prepared. "MS v0.4" is the
v0.4 master spec. A question's ruling is the decision named in its
row.

| ID | Ruling | Now lives in | |
|---|---|---|---|
| O24 | the shop's three marks | D296 (below) | closed |
| O25 | `install_part` during play | D297 (below) | closed |
| O26 | shared premises' scope | D298 (below) | closed |
| O27 | the canonical-JSON atom's wording | D299 (below) | closed |
| O28 | v0.4's STABLE revisions | D300 (below) | closed |
| O31 | pricing | D303 (below) | closed |
| O32 | consulted-only offers | D304 (below) | closed |
| O33 | launch-week's growth objective | D307 (below) | closed |
| O34 | the capacity claim | D305 (below) | closed |
| O35 | the contract's save guarantee | D306 (below) | closed |
| O36 | the landlord's line billed or not | live D349; [MS v0.4](../../versions/v0.4/master-spec.md) §12.3 items 1, 11, §13 | closed |
| D259 | v0.3 is built, its release gate passed under the delegation; what is closed is archived, the rest stays live for the owner's items | [archive/v0.3-built/README.md](../v0.3-built/README.md) | history: v0.3's partial archive |
| D260 | v0.4 starts lean, built roomy | [MS v0.4](../../versions/v0.4/master-spec.md) §2, §7, §15 | fact |
| D261 | a lost disk without RAID is an outage only in v0.4 | [MS v0.4](../../versions/v0.4/master-spec.md) §8.3 | fact |
| D262 | the failure-rate preset is the GM's choice | [MS v0.4](../../versions/v0.4/master-spec.md) §7.4, §7.5 | fact |
| D263 | the player's time costs nothing; the engine tracks where the player is; remote hands per site are the GM's choice | [MS v0.4](../../versions/v0.4/master-spec.md) §9 | fact |
| D264 | each installed part shows its install date and expected retirement date on demand | [MS v0.4](../../versions/v0.4/master-spec.md) §7, §8.1, §12 | fact |
| D265 | unsourced failure rates (power supply, office switch, consumer router, theft and fire) are accepted as tuning assumptions | [MS v0.4](../../versions/v0.4/master-spec.md) §7.6; [hardware-catalogue.md](../../hardware-catalogue.md) §7 | fact |
| D266 | O22 closed | [MS v0.4](../../versions/v0.4/master-spec.md) §17.1 | fact |
| D267 | O23 closed, narrow reading | [MS v0.4](../../versions/v0.4/master-spec.md) §11 | fact |
| D268 | everything v0.4 adds is an addition | [MS v0.4](../../versions/v0.4/master-spec.md) §2, §5 | fact |
| D269 | sites | [MS v0.4](../../versions/v0.4/master-spec.md) §6 | fact |
| D270 | the catalogue is data on disk | [MS v0.4](../../versions/v0.4/master-spec.md) §7 | fact |
| D271 | part kinds and array levels are registries | [MS v0.4](../../versions/v0.4/master-spec.md) §8 | fact |
| D272 | one failure draw per part at install | [MS v0.4](../../versions/v0.4/master-spec.md) §8.2 | fact |
| D273 | rebuilds are started by the player, remotely possible | [MS v0.4](../../versions/v0.4/master-spec.md) §8.3 | fact |
| D274 | power cuts and network outages are event kinds | [MS v0.4](../../versions/v0.4/master-spec.md) §8.4 | fact |
| D275 | six actions | [MS v0.4](../../versions/v0.4/master-spec.md) §9.2, §9.3, §10 | fact |
| D276 | a part's status is known only on an attended site | [MS v0.4](../../versions/v0.4/master-spec.md) §12 | fact |
| D277 | the shop's marks | [MS v0.4](../../versions/v0.4/master-spec.md) §11 | fact |
| D278 | shared premises, lean | [MS v0.4](../../versions/v0.4/master-spec.md) §2, §6.1 | fact |
| D279 | money | [MS v0.4](../../versions/v0.4/master-spec.md) §13 | fact |
| D280 | the validator | [MS v0.4](../../versions/v0.4/master-spec.md) §14 | fact |
| D281 | the GM skill `hardware-catalogue` | [MS v0.4](../../versions/v0.4/master-spec.md) §15 | fact |
| D282 | the starting catalogue | [hardware-catalogue.md](../../hardware-catalogue.md) §7; [MS v0.4](../../versions/v0.4/master-spec.md) §7.6 | fact |
| D283 | O22's plumbing: the fuzz is seeded against the real registry | [MS v0.4](../../versions/v0.4/master-spec.md) §17.1 | fact |
| D284 | the canonical-JSON drift: the code is right | [MS v0.4](../../versions/v0.4/master-spec.md) §5 | fact |
| D285 | `flow.Minute` is removed | [MS v0.4](../../versions/v0.4/master-spec.md) §5 | fact |
| D286 | budget and scenarios | [MS v0.4](../../versions/v0.4/master-spec.md) §15, §17.3 | fact |
| D287 | personas unchanged, one tension added; v0.2's access model stands | [personas.md](../../personas.md) §6; [MS v0.4](../../versions/v0.4/master-spec.md) §3, §18 | fact |
| D288 | the UI shows v0.4 through the same rule-free client | [MS v0.4](../../versions/v0.4/master-spec.md) §16 | fact |
| D289 | the independent review's fixes to the master spec draft | [MS v0.4](../../versions/v0.4/master-spec.md) §6.1, §7.3, §8.2–§8.4, §10 | fact |
| D290 | five points the declared-intent ingestion found vague | [MS v0.4](../../versions/v0.4/master-spec.md) §6.1, §8.5, §9.2, §13 | fact |
| D291 | the player character is written down | [player-character.md](../../player-character.md) §1–§5; [lexicon](../../../docs/lexicon.md) | fact |
| D292 | objectives are worded by rule OW | [player-character.md](../../player-character.md) §6–§7 | fact |
| D293 | O30 ruled: the player character is part of v0.4 | [player-character.md](../../player-character.md) header; [MS v0.4](../../versions/v0.4/master-spec.md) §2, §3, §20, §21 | fact |
| D294 | a board meeting milestone joins the roadmap as a candidate, unscheduled | [roadmap](../../../docs/roadmap.md); [player-character.md](../../player-character.md) §3 | fact; placed at v1.x by D671 |
| D295 | reworded scenarios' saves are re-recorded, not preserved | [MS v0.4](../../versions/v0.4/master-spec.md) §2, §20 item 11 | fact |
| D296 | O24 ruled: the shop's three marks | [MS v0.4](../../versions/v0.4/master-spec.md) §11 | fact |
| D297 | O25 ruled: `install_part` stays in v0.4 | [MS v0.4](../../versions/v0.4/master-spec.md) §2, §10 | fact |
| D298 | O26 ruled: shared premises lean | [MS v0.4](../../versions/v0.4/master-spec.md) §2, §6.2, §10, §12.2, §16 item 10; [extension-points.md](../../extension-points.md) | fact |
| D299 | O27 ruled: the corrected wording of `specification_scenario_canonical_json` | [MS v0.4](../../versions/v0.4/master-spec.md) §5 | fact |
| D300 | O28 ruled: the 31 STABLE atom revisions v0.4 implies are signed off, `contract_arch_gm` 0.1.4 as a PATCH | [MS v0.4](../../versions/v0.4/master-spec.md) header, §5 | fact; the contract's version superseded by D306 (0.2.0, live in MS v0.4 §5) |
| D301 | the master spec checked against the player character (D291–D295) | [MS v0.4](../../versions/v0.4/master-spec.md) §3 | history: a check, no change |
| D302 | saves owe nothing to the past until v1.0 | [MS v0.4](../../versions/v0.4/master-spec.md) §5, §7.2, §17.1, §20; [saves-and-replay.md](../../saves-and-replay.md) §6 | fact |
| D303 | O31 ruled: pricing is not the player character's in v0.4 | [player-character.md](../../player-character.md) §3; [MS v0.4](../../versions/v0.4/master-spec.md) §3; roadmap | fact |
| D304 | O32 ruled: no consulted-only offers now | [player-character.md](../../player-character.md) §4; [MS v0.4](../../versions/v0.4/master-spec.md) §3; roadmap | fact |
| D305 | O34 ruled: the capacity claim arrives with monitoring (v0.6), not v0.4 | [extension-points.md](../../extension-points.md) v1.x board meeting row; roadmap v1.x; [player-character.md](../../player-character.md) §2; lexicon | amended by D666, D671: v1.x, with the board meeting |
| D306 | O35 ruled: contract 0.2.0 (MINOR) | [MS v0.4](../../versions/v0.4/master-spec.md) §5; [saves-and-replay.md](../../saves-and-replay.md) §6 | fact |
| D307 | O33 ruled: objective kind `push_prospects_lost_at_most` | [MS v0.4](../../versions/v0.4/master-spec.md) §2, §15.1, §16, §20; [player-character.md](../../player-character.md) §5–§7 | fact |
| D308 | the player character document becomes atoms with the v0.4 build plan | [versions/v0.4/README.md](../../versions/v0.4/README.md); [MS v0.4](../../versions/v0.4/master-spec.md) §2, §20 item 13 | history: G2, done |
| D309 | W24 and W25 ratified as they stand | [player-character.md](../../player-character.md); [MS v0.4](../../versions/v0.4/master-spec.md) §3 | history: W24, W25 ratified |
