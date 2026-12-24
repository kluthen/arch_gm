# Spec tree — index and status

The living specification of arch_gm. To resume cold: read this page, then
[open-questions.md](open-questions.md); look up decisions in
[decisions.md](decisions.md) by ID only. The input record (overview,
roadmap, concept notes, research, the [lexicon](../docs/lexicon.md)) is
[../docs/](../docs/overview.md); it is not rewritten (D1), except the
lexicon, which every spec change keeps current.

Phase: **v0.5.2 (the engine reorganized) released** (engine 0.5.2;
[release notes](versions/v0.5.2/release-notes.md), with the gate items
waived). It left `sim.Game` at 58 methods and 25 fields, ceilings that
only fall (D647), on a temporary lease until v0.8 (D650); the ceilings are
now 56 methods, since v0.6's wave 2, and 25 fields. v0.5.2's
[master spec](versions/v0.5.2/master-spec.md),
[design](versions/v0.5.2/design.md) and
[build plan](versions/v0.5.2/build-plan.md) are approved by the owner
(D591); what happened is in the
[wave log](versions/v0.5.2/wave-log.md); the engine's growth rules,
stable, are in [growth.md](growth.md) (D648). Its closed record is
archived in [archive/v0.5.2/](archive/v0.5.2/README.md) (D577–D610,
D619–D641, O89, O92, O93; D658); what it carries forward is on
[its page](versions/v0.5.2/README.md).

**v0.6 (observability and alerting) being built, wave 1:** the owner ruled
its scope and main rules (D661–D671) and approved its
[structural design](versions/v0.6/design.md) (D672–D675) on 2026-12-23;
its [master spec](versions/v0.6/master-spec.md) and the UI specimens are
approved (D689–D691), and so is its
[build plan](versions/v0.6/build-plan.md) (D692–D697, 2026-12-24); it
does not wait for people to play (D699;
[its page](versions/v0.6/README.md)). The board meeting, with the
capacity estimate, is v1.x's (D671).

After it: v0.6.1 the tick cost, v0.7.1 moving boxes during a game, v0.7.2
expandability with ISS-007, all before v0.8
([roadmap](../docs/roadmap.md); D573, D574, D577), each scoped in a
fresh session.

**v0.5.1 (code quality) built:** its six waves merged into `main`
(1dcb6ea3, 2026-12-15) and pushed; the owner closed its building with
chunk 22b, 22a dropped (D576), its structural debt taken by v0.5.2
(D577). Closed 2026-12-22: the owner waived its release gate, which has no
record of a run (D654), and closed O87 (D655). Its closed record is
archived in [archive/v0.5.1/](archive/v0.5.1/README.md) (D548–D576, O87,
O88; D660); its
[wave log](versions/v0.5.1/wave-log.md) ends before both rulings. Its
[master spec](versions/v0.5.1/master-spec.md),
[build plan](versions/v0.5.1/build-plan.md) and
[review register](versions/v0.5.1/review.md) are approved (D563).

**v0.5 built, its release gate passed, merged into `main`** (51d5012,
2026-12-15) and pushed, with H1 and the owner's
[global review](versions/v0.5/global-review.md). Still the owner's: the
end review (the [wave log](versions/v0.5/wave-log.md)'s owner end-review
lists, D483 onwards), the held atom texts, the global review's
proposals and the contract's version (the
[release notes](versions/v0.5/release-notes.md)' "Not done"). What was
already closed is archived in [archive/v0.5-built/](archive/v0.5-built/README.md)
(D415–D481; O56, O58–O63, O65, O67–O76, O78, O79; D547).

v0.5's [master spec](versions/v0.5/master-spec.md) was approved
by the owner on `v0.5-prep` (2026-12-14): every call of its
[review register](versions/v0.5/review.md) confirmed (D472),
ux-writer's more-boxes design accepted (D473), the UI questions ruled
(D474, D475, D477–D480); the [build plan](versions/v0.5/build-plan.md)
approved by the owner (D481). **v0.4 built: all six waves merged into `main` (5dac27c,
2026-12-11); its release gate under way on `v0.4-rg`;** not released
until the owner's items close (G8, the end review of W26–W46; G9–G11).
What was already closed is archived in
[archive/v0.4-built/](archive/v0.4-built/README.md) (D259–D309,
O24–O28, O31–O36; D414); v0.4's review register, D310 onwards and its
documents stay live for G8. **v0.4 ("Sites and hardware") prepared on branch `v0.4-prep`:
its [master spec](versions/v0.4/master-spec.md) is approved by the
owner (2026-12-10)** (owner's rulings D260–D267, D293, D295–D300,
D302; calls in the owner's stead D268–D292, D301, in its
[review register](versions/v0.4/review.md), all agreed, W24–W25 ratified (D309);
owner's rulings D303–D308). The design set is validated and its
specimens approved by the owner (ux D185); the
[build plan](versions/v0.4/build-plan.md) is approved by the owner
(D314; v6 with D315–D317, D321, wave 1's corrections D323–D326,
its chunk owners' calls confirmed D336–D341, two fixed in chunks 7
and 9, and wave 2's preflight D342–D348; plan v7: O36 ruled, the rent covers
the landlord's line, D349; G14 signed off, D350; chunk 8 runs whole,
D351; plan v8: wave 2's chunk owners' calls D353–D359, five fixed in
chunks 9, 12, 13, 14; plan v10: chunk 12's stop settled, a site's
`sensors` trait grants the hardware sensor, D366–D369, O45 opened;
plan v11: wave 3's chunk owners' calls D371–D376, actions encoded by
name in the state (chunk 14), three fixes in chunk 13; plan v12: wave
4's preflight corrections in chunks 13–15, G3 done, the capture's
calls ratified, MS §12.3 items 4, 6, 11 worded as built, the contract
kept at 0.2.0, D377–D380; plan v13: wave 4's chunk owners' calls
D381–D385, the runway, the CLI's actions text and a skill test in
chunk 16, the edge 16 → 24, fixes in chunks 17 and 23; plan v14: wave
5's preflight corrections in chunks 17–22, the support tickets' words
in chunk 17, the office known even offline, the first frame's read,
D386–D389; plan v15: wave 5's calls and spec points, the reinstall's
kind and the listing's labels in words in chunk 16, a new chunk 25
for wave 5's UI carry-overs behind G15, D390–D397). **A new milestone
joins the roadmap at v0.7,** "The world around the company" (random
events, competitors, the news feed: D318, D328), the versions after it
moved up by one (D319); roadmap-level only, its questions O37–O42
closed (D327–D333). **A second milestone joins the roadmap at v0.8,**
the service's architecture (modules and where they run: D405), the
versions after it moved up by one again (D406); roadmap-level only,
with v0.5–v0.7 preparing for it (D407), network and data traffic
folded in (D409), named "modules and where they run" (D411), network
delay between machines brought forward from going global (D412);
O49, O50 closed. **v0.3 built; its release gate passed on `v0.3-rg` on
2026-12-10 under the owner's delegation** (spec D258,
[release notes](versions/v0.3/release-notes.md)); not released until
the owner's items close: G6 (the end review of every delegated call in
v0.3's [review register](versions/v0.3/review.md); its STABLE atom
promotions and revisions were applied on the owner's sign-off on
2026-12-10, the owner's choices D246 and O23 left open), G7 (the specimen
review), G8 (v0.2's owner items), G9 (CI on GitHub) and H2 (the
projected check); open questions O22 and O23 come from its build. What
was already closed is archived in
[archive/v0.3-built/](archive/v0.3-built/README.md) (O5; D259); v0.3's
review register, its rulings D200–D258 and its documents stay live for
G6. **v0.2 (the UI) built and merged; not released until the owner's
items close.** All four waves are merged and the release gate's
automated items passed on branch `v0.2-rg` on 2026-12-09 under
the owner's delegation ([release notes](versions/v0.2/release-notes.md),
the [wave log](versions/v0.2/wave-log.md)'s "Release gate"). Still open,
all the owner's: G9 (CI on GitHub), G10 (a first-time player), G11 (the
owner's end review of every delegated call in the
[review register](versions/v0.2/review.md), D186–D198 among them; the
atoms' STABLE promotions within it were applied on the owner's sign-off
on 2026-12-10, `contract_arch_gm` 0.1.3, the rest of G11 stays open), G13 (the move to the Node security
patch), H1 (the projected check) and H2 (the keyboard and screen-reader
pass). Under D186 the wave driver merges `v0.2-rg` into `main` itself;
these items stay open on `main`. What was
already closed is archived in [archive/v0.2-built/](archive/v0.2-built/README.md)
(v0.1's last rulings D168–D175 and questions O11, O18, O19; D199); v0.2's
review register, its rulings and its documents stay live for G11.
v0.3, "Customers and business, in depth", was prepared and built under
delegation (the owner unavailable for the whole run), in six waves
([build plan](versions/v0.3/build-plan.md) v16,
[wave log](versions/v0.3/wave-log.md)); every call made in the owner's
stead (spec D200–D258) is in its review register. v0.3 did not wait
for v0.2's open owner items (D200).

v0.1 was released 2026-12-09 (release gate passed, G6 cleared: D171;
every v0.1 atom STABLE). Its working record (the review register, the
two independent reviews, decisions D1–D167, questions O1–O2) is
archived in [archive/v0.1/](archive/v0.1/README.md), with a table of
where each archived decision now lives. The
[release notes](versions/v0.1/release-notes.md), the
[build plan](versions/v0.1/build-plan.md) and the
[wave log](versions/v0.1/wave-log.md) stay in the version's folder.

**The [v0.1 master spec](versions/v0.1/master-spec.md) is authoritative,**
and the [v0.2 master spec](versions/v0.2/master-spec.md) for what v0.2
adds to it, and the [v0.3 master spec](versions/v0.3/master-spec.md)
for what v0.3 adds.
The topic drafts below feed it, section by section; where a draft and
the master spec differ, the master spec wins, and a change is made to the
master spec (and to its draft, while the drafts are kept).

## How build plans use the architecture document

The owner's rule (D560). [architecture.md](architecture.md), the
code's standing architecture document (written at v0.5.1's end, MS
v0.5.1 §17), is where every build plan starts, from v0.6 on:

- the plan's author reads it before cutting chunks, and the plan's
  "Read first" names the sections the release changes;
- each chunk names the sections it touches, on an `Architecture doc:`
  line under its header;
- a chunk that changes the structure (a subsystem, a package or its
  dependencies, the tick or queue order, the action route, the state's
  sections, an extension point) updates those sections in the same
  commit; [`specs/architecture.md`](architecture.md) is a shared list in every plan;
- the release gate checks the document against the merged code.

It stays short and current: no history, decisions cited by ID. The
repository and tooling facts are in
[repository-and-build.md](repository-and-build.md); the coding rules in
`CLAUDE.md`. Build plans otherwise follow
`~/.local/share/dev_team/references/build-plan-model.md`.

## Documents

| Document | Purpose | Status |
|---|---|---|
| [versions/](versions/README.md) | One page per version; v0.1's [master spec](versions/v0.1/master-spec.md) (authoritative), [access model](versions/v0.1/access-model.md), [first scenario](versions/v0.1/first-scenario.md), [release notes](versions/v0.1/release-notes.md), [build plan](versions/v0.1/build-plan.md) and [wave log](versions/v0.1/wave-log.md); v0.2's [master spec](versions/v0.2/master-spec.md), [access model](versions/v0.2/access-model.md), [review register](versions/v0.2/review.md), [build plan](versions/v0.2/build-plan.md), [wave log](versions/v0.2/wave-log.md) and [release notes](versions/v0.2/release-notes.md); v0.3's [master spec](versions/v0.3/master-spec.md), [review register](versions/v0.3/review.md), [build plan](versions/v0.3/build-plan.md), [wave log](versions/v0.3/wave-log.md) and [release notes](versions/v0.3/release-notes.md) | v0.3 built, release gate passed under delegation 2026-12-10; not released: owner items G6–G9, H2 open; build plan v16. v0.1 released 2026-12-09 (gate passed, G6 cleared: D171–D174); build plan v26, closed. v0.2 built and merged, release gate's automated items passed; not released: owner items G9, G10, G11, G13, H1, H2 open; build plan v17 |
| [personas.md](personas.md) | Who arch_gm is for: U1 Learner, U2 Teacher-Author, U3 Curious Player | settled v2 (O1, D94) |
| [player-character.md](player-character.md) | Who the player plays: the technical co-founder; what they own, approve, are informed of; the objective wording rule OW and its audit | v0.4 (D291–D293, D303–D305, D307, D308; forward notes for v0.8, D408, and v1.x, D666, D671); versioned, change record per version, never archived |
| [ui.md](ui.md) | v0.2: the browser UI's behaviour and the server additions it needs | draft v1, feeds the v0.2 master spec |
| [sites-and-hardware.md](sites-and-hardware.md) | v0.4: sites, parts, failures, arrays, power, reachability, the player's location and who acts, actions, what the player sees | draft v1, feeds the v0.4 master spec §6–§13 |
| [topology-and-call-trees.md](topology-and-call-trees.md) | v0.5's first part, more boxes: any map of boxes and lines, journeys as call trees and how they are written, circular dependencies, journeys that gate others, internal and third-party traffic, the data behind a lane view, how traffic loads a box's resources, the owner's API-gateway example | settled v9 (D415–D437; v7 in line with D452, D453, D456, D459; v8 the lanes' colours, D473; v9 the caps as measured, D546; §17 ux-writer's input; open: O64 for v0.6), consolidated into the [v0.5 master spec](versions/v0.5/master-spec.md), approved |
| [data-durability.md](data-durability.md) | v0.5's second part: data, backup policies and copies, restores (full, partial, point-in-time), carried media, the restore test, events, RPO/RTO and service tiers, replication, what customers feel, the player's view and actions, money, the engine's blast radius | settled v6 (the owner's D438–D440, D445–D452; calls D441–D444 and, from the independent reviews, D453–D470, for the owner's review; §16 ux-writer's input), consolidated into the [v0.5 master spec](versions/v0.5/master-spec.md) |
| [hardware-catalogue.md](hardware-catalogue.md) | v0.4: the GM-owned hardware catalogue, its files, models in scenarios, the shop's marks, the GM skill, the starting models | draft v1, feeds the v0.4 master spec §7, §11, §15 |
| [growth.md](growth.md) | The rules every subsystem follows: what the engine's structure absorbs as a local change, and what it does not (a new reason for a box not to run); the manuals that apply them | stable, signed off by the owner (2026-12-22, D648; two new rules, §4 and §6, for the owner to read once); changed only with the owner's sign-off (D582) |
| [architecture.md](architecture.md) | The code's architecture, current state: packages and their direction, the game's coordinator and subsystems, the tick and queue, the action route, state, extension points; where every build plan starts (D560) | written by v0.5.1's chunk 22b; standing, never archived |
| [repository-and-build.md](repository-and-build.md) | Repository and Go module layout, the one binary, dependencies, branches, build, the development container, the game image (renamed from `architecture.md`, D561) | draft v5, feeds master §5 |
| [engine.md](engine.md) | Clock, layers and their order, the alert step, randomness, arithmetic rules for determinism on one platform, state hash, speed | draft v5, feeds master §6 |
| [flow-model.md](flow-model.md) | Requests as rates: the v0.1 equations, OOM, box states | draft v2, feeds master §7 |
| [customer-model.md](customer-model.md) | Satisfaction, churn by cause, acquisition (v0.1 subset); what outages cost | draft v2, feeds master §8 |
| [economy.md](economy.md) | Money, ledger, billing, bankruptcy | draft v2, feeds master §9 |
| [scenario-format.md](scenario-format.md) | The scenario file: format, values, structure, registries, versions, topology rule, folder | draft v3, feeds master §10 |
| [catalogue.md](catalogue.md) | v0.1's registry entries: components, sizes, segment models, actions, events, sensor, objectives and the result, notices | draft v2, feeds master §11 |
| [validator.md](validator.md) | The deterministic gate: stages, idle and healthy runs, felt or unnoticed, report and warnings | draft v2, feeds master §12 |
| [visibility-and-availability.md](visibility-and-availability.md) | Views, observables, sensors; the three layers of availability and the listing; v0.6's rulings (§6) | draft v5, feeds master §13 |
| [api.md](api.md) | Live games in the server, alert rules, the wait, the CLI (player, author, headless), HTTP and its guards (inside a container too), the stream, the author path | draft v15, feeds master §14 |
| [saves-and-replay.md](saves-and-replay.md) | Save format, who writes it, replay, golden replays, reference solutions, snapshots | draft v8, feeds master §15 |
| [agents.md](agents.md) | The game master and the playtester, their skills, the live playtest and its launcher, generated references; shared game-master data (§8, D320) | draft v9, feeds master §16 |
| [quality.md](quality.md) | Test layers and tiers, CI, whole-game checks (the game image included), performance budget, what the declared intent covers | draft v9 (v0.5's budget §7, D430), feeds master §17 |
| [extension-points.md](extension-points.md) | Where each later version (v0.2 to v1.x) plugs into the v0.1 design; the roadmap's numbers from 2026-12-11 (D406) | draft v12 (the v0.6 row as ruled, D661–D671; the v0.8 row's contract MAJOR and format 2, D501; more boxes in the v0.5 row, settled, D415–D432), feeds master §19 |
| [open-questions.md](open-questions.md) | Open-questions register (O7, O12, O13, O21, O51, O53–O55, O57, O94, O95, O103, O107 open; v0.6's O6, O45, O52, O64, O96–O102, O104–O106 closed by D668, D672, D673, D676–D680, D685, D690, D693–D695, D697; v0.5.2's O89, O92, O93 closed by D589, D603, D602 and archived (D658); v0.5.1's O87, O88 closed by D655, D576 and archived (D660); O49, O50, the roadmap's v0.8's, closed by D409, D411; v0.7's O37–O42 closed by D327–D333; v0.5's O56, O58–O63, O65, O67–O76, O78, O79 closed by D423–D429, D433–D435, D439–D452, D523, D524 and archived once v0.5 was built (D547); O24–O28 closed by D296–D300, O31–O35 by D303–D307 and O36 by D349, archived once v0.4 was built; O30 closed by D293; O22, O23 closed on `v0.4-prep` by the owner's rulings D266, D267; O5 closed by delegation on `v0.3-prep` and archived once v0.3 was built; O4, O8 closed on `v0.2-prep`; O1, O2 archived with v0.1; O11, O18, O19 archived once v0.2 was built) | live |
| [decisions.md](decisions.md) | Decisions log (live: v0.5's D482 onwards, D482 the roadmap's v0.6, D483–D546 the owner's rulings and the calls for the owner's end review, D547 the archive; D611–D618 and D642–D653, D656 v0.5.2's rulings and calls still live; D654, D655 v0.5.1's release gate waived and O87 closed; D657, D658 v0.5.2 released and archived; D659 the methodology review not applied here; D660 v0.5.1 archived; D661–D697 v0.6's rulings, D676–D684 its calls, accepted by D686; v0.4's D310–D414 (D318–D320, D322 and D327–D335 the roadmap's v0.7; D405–D412 its v0.8), the owner's rulings and the calls for the owner's end review G8; v0.3's D200–D258, its calls for the owner's end review G6; v0.2's D84–D95, D104–D107, D132–D133, D177–D199, kept for the owner's end review G11; D1–D167, D168–D175, D259–D309, D415–D481, D548–D576, D577–D610 and D619–D641 archived) | live |
| [archive/](archive/README.md) | Closed milestones' working records, verbatim, each with a table of where every archived entry now lives: [v0.1](archive/v0.1/README.md); [v0.2-built](archive/v0.2-built/README.md), [v0.3-built](archive/v0.3-built/README.md), [v0.4-built](archive/v0.4-built/README.md) and [v0.5-built](archive/v0.5-built/README.md), partial passes; [v0.5.1](archive/v0.5.1/README.md) and [v0.5.2](archive/v0.5.2/README.md) | v0.1 and v0.2-built archived 2026-12-09; v0.3-built 2026-12-10; v0.4-built 2026-12-11; v0.5-built 2026-12-15; v0.5.1 and v0.5.2 2026-12-22 |

## Status snapshot — v0.4 (sites and hardware), master spec and build plan approved

Prepared on `v0.4-prep` (2026-12-10); every call in
[versions/v0.4/review.md](versions/v0.4/review.md); approved by the
owner the same day (D300). The design set validated and its
specimens approved (ux D185). The
[build plan](versions/v0.4/build-plan.md) v4: 24 chunks in six
waves, approved by the owner (D314); OW2/OW3 reconciled and audit row
A14 added (D315–D317, W30); chunk 15 splits `scenario-writing`'s
tuning notes by topic (D321). Wave 1's preflight corrections
(D323–D326, W34); its revisions P1–P6, P8–P13 wait for the owner's
sign-off (G13). Open: the player character's
atoms (G2, D308) and the GM brief for the audit's rewordings (G7,
D307), each gating only its chunks; the owner's end review of ux
D144–D183 and W26–W44 (G8, the release gate only). Plan v12 (D377–D380):
wave 4's preflight cleared G3 (ATD e46bb88); the contract stays 0.2.0.
Plan v13 (D381–D385): wave 4's chunk owners' calls; the runway counts
only what the start charges (chunk 16). Plan v14 (D386–D389): wave 5's
preflight corrections, six STABLE revisions forced for G8. Plan v15
(D390–D397): wave 5's calls; chunk 25 in wave 6, design gate G15.

- Saves owe nothing to earlier versions until v1.0 (D302).
- The shop's marks (D296); `install_part` (D297); a supplier interface
  for repair tickets, first form of the cloud's support cases (D298).

- Additions only: format 1, `api` 1, saves 1, golden replays unchanged;
  box state and upcoming kind become open strings (D268).
- Sites `office` and `shared`; a box with no site stays a rented cloud
  box; site boxes owned, not billed hosting, not resized (D269, D278).
- GM-owned hardware catalogue: one file per model under `hardware/`,
  read at load, written resolved into canonical JSON; part kinds and
  array levels are registries (D264, D270, D271).
- One failure draw per part at install over AFR age bands, preset
  `modern`/`harsh` (D262, D272); RAID 1/5, player-started rebuilds with
  a URE draw; a lost array an outage only (D261, D273).
- Power cuts and outages as site events, a UPS's runtime (D274);
  unreachable boxes do not serve and show no data (D271).
- The player's location; who acts: on site, remote hands, travel, a
  contractor (D263); six actions, repair clocks (D275); statuses known
  only where attended or sensed (D276); the shop's marks (D267, D277).
- GM skill `hardware-catalogue` (D281); ten starting models (D282);
  O22's fuzz on the real registry (D283); canonical drift: code right,
  atom corrected (D284); `flow.Minute` removed (D285).
- The player character, a technical co-founder who approves every
  offer; objectives worded by rule OW, customer counts as floors; 13
  mismatches for a GM brief and a build plan (D291, D292); a launch
  judged by the prospects its service lost (D307); contract 0.2.0 (D306);
  pricing not theirs, every offer binds, a capacity estimate later
  (D303–D305; since at v1.x, D671);
  part of v0.4 by the owner's ruling (D293). A board meeting
  milestone on the roadmap (D294; since at v1.x, D671).

## Status snapshot — v0.5 (more boxes, data durability), built; owner's end review open

Built in six waves and its release gate passed (2026-12-15; see
Phase above); the record of its preparation (D415–D481) archived in
[archive/v0.5-built/](archive/v0.5-built/README.md) (D547). The
snapshot below is the master spec's, as approved.

**The [master spec](versions/v0.5/master-spec.md)** consolidates both
settled parts (2026-12-14, D471) and is **approved by the owner**
(2026-12-14): every call of its §30 confirmed as written (D472), the
record kept in [versions/v0.5/review.md](versions/v0.5/review.md);
ux-writer's more-boxes design accepted (ux D216–D230, D473: three lane
hues, internal and third-party traffic by pattern); a box's data
listed by name, sizes omniscient (D474); the resize offer showing
current disk usage and marking sizes that cannot hold it, refused as
`disk_too_small` on `size` (D475, D480); object storage's
month-to-date estimate (D477); no lane colour choice (D478); no
omniscient view in the UI, O12 unscheduled (D479). ux-writer designs
the backups UI in its own worktree. The intent hand-off is the
coordinator's to arrange.

### v0.5's first part, more boxes, settled

Added 2026-12-12 on `v05-more-boxes` ([roadmap](../docs/roadmap.md)
v0.5); worked on `v0.5-prep` and settled 2026-12-14:
[topology-and-call-trees.md](topology-and-call-trees.md) v7, every
rule the owner's ruling (D415–D429, D433–D435) or a call logged for
the owner's review (D430–D432 from the independent review, D436,
D437). Its §17 is ux-writer's input for this part's design, started
on the owner's word ("consolidate and start ux on this"). No master
spec yet; the durability part is settled too (below). O64 (v0.6) since
closed by D676.

- More boxes in v0.5, its own part, built first; v0.8 keeps modules
  and placement, v0.9 load balancers and instances (D415). Naming the
  game master's guidance (D416); terms (D417, D418).
- Call trees as a flat `steps` list with `id` and `from`, old files
  unchanged; children in sequence; a box more than once; calls along
  lines; caps as performance limits from `make bench`: 64 boxes, 16
  segments, 6 journeys, 12 steps, 32 workloads, 16 third parties
  (D421, D423; measured and lowered, D546).
- A box used twice is its load twice (D419); cycles allowed, a back
  edge read from the previous tick; start-up order to v0.10 (D426).
- `requires` between journeys: blocked requests counted failed at
  their weight; no criticality class (D424).
- Workloads (scheduled, per active customer, steady) for internal
  traffic and third parties' inbound traffic, lost when refused, no
  business effect before v0.14 (D427, D428).
- Resources by component kind, costs per step (`cpu_ms`, `mem_mb`,
  `io_ops`, `io_kb`, `writes_kb`); an I/O queue after the CPU's at a
  database, IOPS and throughput; data named apart from its box; disk
  full fails writes; lines carry bulk transfers at a rate;
  `<box>.disk` a basic host metric, `<box>.io` v0.6's; heavy hitters
  warned of (D422, D429, D431, D432).
- Without monitoring a lane shows existence only (D420); lane traffic
  in the omniscient stream (D425); the lane view ux-writer's, scaling
  by aggregation (D421).
- A per-box class index; the cap scenario's honest cost 100–150 µs a
  tick, so the caps come down until its 100 µs budget holds;
  quality.md §4 read for it (D430). Measured: 75.8 µs at 6 journeys
  and 12 steps (D546).
- **The durability part, settled v6** (2026-12-14,
  [data-durability.md](data-durability.md)): backups for every box
  kind (D438), the policy at the centre with its cost shown when set
  (D439), the player's surface policies plus two buttons, backup and
  restore (D440); PITR as a policy kind (D445), the restore button's
  modes and duration (D446), tests and broken backups (D447), data
  lost felt by customers (D448), no database replicas (D449), service
  tiers (D450), carried media (D451), money (D452); calls D441–D444
  (a server's image, the policy's shape, the research's numbers, the
  folded actions) for the owner's review. v4 answers the independent
  review with calls D453–D462, for the owner's review: transfers
  progress tick by tick with equal line shares (D453); a restore goes
  into its own box, another box being a test (D454); the restore
  button brings a box back by image or reinstall (D455); a server's
  image at its system disk's rate (D456); `backup_broken` names a data
  or image (D457); a loss settled at its restore or after 72 h, with
  its exact shock (D458); egress supersedes D436's clause (D459); the
  save section (D460); copies on a database use its disk (D461);
  precision fixes (D462). v5 answers the re-review: encryption and
  `restoring` fitted to the engine's box states (D463); the save
  section's presence (D464); the shock's edges (D465); a transfer
  sequence number and a policy cap (D466); a removable disk in its box
  online (D467). v6 folds the third review's items: a region's outage
  changes reach, not state (D468); a decode check (D469); restart and
  resize not offered (D470). Its §16 is ux-writer's input for this
  part.
- Object storage, a new box kind: backups and static files, I/O and
  space only, billed per GB-month in the cloud, a NAS on a site, an
  object lock (D433, D436). Off-site copies pay off against an
  operator's error, ransomware (only a locked copy survives) and,
  rarely, a cloud region lost; site loss stays v0.11's (D434, D437).
  A restore from carried disks: travel plus the disk's read rate
  (D435).

## Status snapshot — the roadmap's v0.7 (the world around the company), planned at roadmap level

Added 2026-12-10 on `v0.4-prep` ([roadmap](../docs/roadmap.md) v0.7);
no master spec yet; no question open.

- Random events, competitors and the news feed, right after v0.6
  (D318), named "The world around the company" (D328); versions after
  it moved up by one, older records read through the roadmap's table
  (D319, call W31).
- A random event rolled every 2 to 3 days (D330), on the player on a
  d6's 1, else a competitor, which also takes one that does not apply
  (D329): about one on the player every 15 days. Calls (W32): a competitor's incident news only
  (D331); no random event within 48 h of a felt GM event or in a quiet
  window, the roll dropped; gaps lengthened, never shortened (D332); placeholders from a closed list, filled on landing (D333).
- Flavour news, one item a day, no effect (D334); text-only entries
  on their own stream, switchable, quiet periods drop them (D335,
  W33). Telling flavour from news that matters: for ux-writer's v0.7
  design.
- Data the game master shares across scenarios: a folder, a check, a
  generated reference, a skill each (D320); hardware the first.
- Working terms in the lexicon (D322, call W31). No network delay in
  v0.7: large-scale network events are news only; networking comes
  with going global and the eras (D327, closes O42).

## Status snapshot — the roadmap's v0.8 (the service's architecture), planned at roadmap level

Added 2026-12-11 on `roadmap-v0.8-architecture`
([roadmap](../docs/roadmap.md) v0.8); no master spec yet; no question
open (O49, O50 closed by D409, D411).

- The software (modules, each with a workload and a load profile)
  apart from the hardware, linked by placement; the player splits,
  places and connects them; the starting shape the game master's;
  partial failure for customers; a second map view, ux-writer's
  (D405). Versions after it moved up by one again (D406).
- v0.5–v0.7 prepare for it without building it: backups name the
  data, metrics and alert rules a kind and id, random events a target
  kind (D407).
- The player character gains a say in how the service is built; what
  it does and its price stay the company's (D408, D303).
- Network and data traffic is part of it: traffic on a line attributed
  to the module sending it, several notification channels to one
  recipient; third parties (v0.14) overlap, kept apart (D409).
- A network hop between machines adds a network delay (revising D327);
  latency from distance, regions and the IXP event stay with going
  global and the eras (D412).
- A unit of the service's software is a *module*, modules deployed
  together a *deployable unit*; named "The service's architecture:
  modules and where they run" (D411); terms in the lexicon (D410).
- `sim.Game` comes within the per-type limits before v0.8 closes,
  ending its temporary lease (D650).
- It brings a scenario contract MAJOR and scenario format 2, with an
  upgrade path for format-1 scenarios, specified in its own spec; the
  contract stays as it is until then (D501).

## Status snapshot — v0.3 (customers and business), built; not released

Prepared on `v0.3-prep` and built in six waves under the owner's
delegation; every call in
[versions/v0.3/review.md](versions/v0.3/review.md). Release gate passed
on `v0.3-rg` on 2026-12-10 (D258): engine 0.3.0; H1 done; G10's
calibration record is the driver's reading, no default changed. Open:
G6–G9, H2 (owner); O22, O23.

- Additions only: format 1, `api` 1, saves 1, v0.1's and v0.2's golden
  replays unchanged; engine 0.3.0 (D201).
- Up to 8 segments and 6 weighted journeys each, on one server and one
  database; one FIFO queue per box at the mix's mean (D202).
- `peak_end` satisfaction (worst episode, grievances, patience →
  remembered satisfaction), `remembered_hazard` churn, `contract`
  segments renewing by a draw, `bass` acquisition with reputation
  (D203–D206).
- Signals: tickets, social mentions, refunds, delayed, alertable
  (D207). Offers with typed effects, dropping the speed to x1 (D208,
  D219); marketing pushes (D209); background and conditional timings
  (D210); objectives `on`/`during` (D211).
- Cash: daily batch, anniversary billing, invoices at net N, payroll,
  refunds, receivables, upcoming 30 days; hosting on the 1st (D212).
- Validator on whole customer state, accept runs (D213); budget
  (D214); three new scenarios (D215); O5 closed (D216); personas and
  access model unchanged (D217); UI additions for ux-writer (D218).

## Status snapshot — v0.2 (the UI), built and merged; not released

v0.2 was prepared on branch `v0.2-prep` under the owner's delegation,
brought up to date with the released v0.1 and built in four waves on
2026-12-09; its release gate's automated items passed on `v0.2-rg`,
which the wave driver merges into `main` (D186). It is not released
until the owner's items close.
[versions/v0.2/](versions/v0.2/README.md) holds its
[master spec](versions/v0.2/master-spec.md), [access model](versions/v0.2/access-model.md),
review register, [build plan](versions/v0.2/build-plan.md), wave log and
release notes; the design set is in [../ui_ux/](../ui_ux/README.md)
(direction A, Control Room, owner's ruling), frozen as built. Open:
G9, G10, G11, G13, H1, H2 (see the phase above and the build plan's
gates table); G11's atom promotions alone are done (owner's sign-off,
2026-12-10).

- The UI is served by `archgm serve` from files embedded behind a build
  tag; strict CSP, no framing; no UI on a playtest server (D87).
- Closing the browser leaves the game: a lease held by the UI's stream,
  30 s grace (D85). Firing alerts shown on screen, no sound (D86).
- Watching: a game another client plays opens read-only (D89).
- The UI holds no rule; additive server changes (scenarios listing,
  games listing, costs block, segment UTC offsets, lease), `api` stays 1
  (D88, D90).
- Desktop browsers from 1280×720, WCAG 2.2 AA, English (D92); glossary
  from the lexicon (D93); map laid out along the journey (D91).
- Stack: Node 26, npm 12, Vue the only runtime dependency, SVG charts,
  CSP with no `unsafe-*` (D95). The fields the UI needs from the
  documents (D104); golden replays keep their checkpoints, outputs gain
  only the added fields (D105).
- Notices worded by the UI from their kind and `fields`, the English
  sentence a fallback (D133). Read against v0.1's shipped code (G5,
  D180): every server addition keeps v0.1's names and meanings
  (`text`, the `fields` list, `alert`, inclusive `since`, v0.1's
  create and run-until codes), so `api` stays 1 and the contract only
  grows (D177); no `company` (D178).
- Design set: direction A, Control Room (owner), validated by ux-critic;
  its design calls approved by the owner on 2026-12-08 (D132). Build
  plan approved under delegation (D106); the launcher's cost record
  (D168) is MS §11.5 and plan chunk 18 (D179). The spec, plan and
  design calls made in the owner's stead, at preparation and during the
  build (D186–D198 among them), stay open for the owner's review (G11).
  The atoms' STABLE promotions were applied on the owner's sign-off on
  2026-12-10 (`contract_arch_gm` 0.1.3); the review of the delegated
  calls is not.

## Status snapshot — v0.1, released

- One Go module (Go 1.27), one binary `archgm` (server, player client,
  author commands, validator, replayer); everything under `internal/`;
  two outside dependencies (D3, D4, D36, D51).
- 1 tick = 1 game second; queue → flow → minute → day layers, then the
  game checks, then the alert step; billing on the 1st; an action
  applies at the tick it lands on (D9, D41, D43).
- **Live play:** games run in `archgm serve` at x1 to x10,000 or run
  until; no pause, x1 the minimum, leaving the only stop; explicit join
  and leave; the server writes the saves (D41, D42).
- **Alert rules** in v0.1 on the free metrics and business figures:
  firing, resolved, acknowledged; firing drops to x1, unacknowledged
  holds it; a blocking wait with a timeout (D43, D44).
- Authors step save files deterministically (`archgm author`); players
  never can (D45). The server guards Host and Origin; `--author` gates
  the omniscient view and saves (D46).
- Determinism on one platform, x86-64 Linux, built at `GOAMD64=v1`
  (checked by `make` and a build constraint); `Exp` from an in-repo copy
  of the standard library's portable code; integers for money and
  counts; own PRNG streams; no map iteration, goroutines or wall clock
  in a tick; golden replays. No ARM support (D8, D74).
- One development environment, `.devcontainer/`; agents run on the
  host. The release delivers a Dockerfile for the whole game, built
  locally, never pushed; the server binds the container's interface,
  published on the host's loopback, and checks a public address (D75,
  D76).
- Customers: satisfaction stock in active time; churn by cause, the
  dissatisfied part in active time only; 5% of sign-ups independent of
  satisfaction; accumulators start at one half; `initial` 0.95 (D13–D15,
  D48).
- Money in micro-units, two-decimal currencies, ranges that fit;
  everything settles on the 1st; bankruptcy below minus the overdraft
  (D16, D17, D34, D49).
- Scenario in strict YAML, schema in Go; `lines`, not `links`; ten
  registries; version bumps only on incompatible change (D5, D6, D21,
  D54).
- Validator: seven stages with idle and healthy runs, felt-by-ablation,
  teaching warnings; the result shows customers by cause, not won, and
  MRR (D20, D50).
- Playtest: live, blind, on the launcher's own server; viable when any
  of 3–5 games is won; dodges flagged (D47).
- Tests to the point: targeted tests on every push, whole-game checks by
  hand every few milestones, the game image's check among them (D52,
  D76).
- An accepted action always applies: one per box, one alert action per
  rule, per tick (D55). Saves load from a snapshot at their last daily
  checkpoint (D61). `wait` reports since the previous wait; a live
  stream may take a game-time cadence; batches stop at 10 ms (D62).
- YAML v4, the one outside module; `toolchain go1.27.5` at least (D170), input
  limits on every file and request (D64, D74); the playtest launcher in
  Go, with a time limit (D63).
- **Carried to v0.2:** the launcher records the playtest's cost (D168,
  built in v0.2's chunk 18: D179);
  how the UI notifies a firing alert (O4, since settled: D86) and
  whether closing it leaves the game (O8, since settled: D85); the
  Origin check and a UI served from elsewhere
  ([extension-points.md](extension-points.md), v0.2 row); the release
  notes' known limits. Open beyond v0.2: O5 (customer defaults'
  calibration; since closed: D216), O6 (since closed: D668), O7 (v1.0).

## History

Seeded on 2026-12-07 from the input record in `docs/`, after the roadmap
was reordered to put a headless foundation first (C30). Revised on
2026-12-08 on the owner's rulings and two independent reviews. v0.1
built in 9 waves and released 2026-12-09; its working record archived
the same day ([archive/v0.1/](archive/v0.1/README.md)). v0.2 built in 4
waves the same day, its release gate's automated items passed and
merged into `main`, not released until the owner's items close; what
was already closed archived ([archive/v0.2-built/](archive/v0.2-built/README.md)),
the rest kept live for the owner's items. v0.3 prepared and built in 6
waves under delegation, its release gate passed 2026-12-10, not
released until the owner's items close; what was already closed
archived ([archive/v0.3-built/](archive/v0.3-built/README.md)), the
rest kept live for G6. v0.4 prepared on 2026-12-10 and built in 6
waves by 2026-12-11; what was already closed archived
([archive/v0.4-built/](archive/v0.4-built/README.md)), the rest kept
live for G8.
