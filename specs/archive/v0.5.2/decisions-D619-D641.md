# Decisions log — D619 to D641 (v0.5.2's waves 6 to 10)

> **Archived 2026-12-22.** v0.5.2 is released (spec D657). These entries are closed: D625 and D626 are the owner's rulings; the rest are calls made in the owner's stead or the architect's structural calls, all confirmed on 2026-12-21 by the reviewer to whom the owner delegated the end review ([wave log](../../versions/v0.5.2/wave-log.md), "The owner's end review, delegated"). Where an entry says "for the owner's end review", that review is done. Where each now lives: [README.md](README.md). Relative links were written from `specs/`. D635 was never issued.

- **D619 (2026-12-16): the spec follows chunk 15's layout and order.**
  In the tick the layout has one site, `layoutStep` at the run phase's
  end; outside it, once at build and once in `Restore` (the outputs are
  the last layout's). The pushes end before that layout, not at the flow's
  start, else removed trees stay in the input (D592 proof: ff42284b's
  message). `site`'s revision moving at each replan only over-marks.
  Spec-writer, under delegation; for the owner's end review. Now in:
  v0.5.2 [master spec](versions/v0.5.2/master-spec.md) §7.1, §7.2, §7.4,
  §11.1; [build plan](versions/v0.5.2/build-plan.md) v24, chunks 15, 16.
- **D620 (2026-12-16): `traffic` fills the boxes' input through concrete pointers.**
  The interface fill cost first-server +17.7 % over M0; this one +1.0 %.
  The architect's design; the driver's call under the owner's hand-over,
  for the owner's end review. Now in: v0.5.2 [design](versions/v0.5.2/design.md)
  §4.3; [build plan](versions/v0.5.2/build-plan.md) v25, chunks 16, 17.
- **D621 (2026-12-17): chunk 19 gives durability's six types their logic, in three thirds.**
  Chunk 18b split the six types by file only; 93 of their `Game` methods
  remain. 19a moves them onto the types (concrete pointers, never
  `*Game`; transfers returns its end or failure outcome to the front);
  19b restores, 19c losses, the front, the view; chunk 20 stays a move,
  in wave 8. Not an 18c (one more wave), not one `Durability` receiver
  (MS §8's god object). M1 interleaves M0's revision with the wave's
  (one build moves ±15 ns by layout). The architect's wave 7 review;
  the driver's call under the owner's hand-over, for the owner's end
  review. Now in: v0.5.2 [master spec](versions/v0.5.2/master-spec.md)
  §4 item 9; [build plan](versions/v0.5.2/build-plan.md) v27, chunks
  19, 20, M1.
- **D622 (2026-12-17): the split guard — "split" is the code's end state, and the check refuses a split by file.**
  Chunk 18b met "marked split, passes the checks" by sorting 93 `Game`
  methods into owner files, which the ownership check attributes to the
  file's owner; and its Done when named the check, not the code. Two
  measures: 19a tightens the check (a split or done owner's `files` may
  name no coordinator type, `Game`, `entryGame`, `effectGame`; it fails
  today on the six durability owners alone); chunks 19–27's Done whens
  state which type holds which logic and what `Game` loses. Cut 3's
  "nothing on `Game`" keeps the exported one-line reads until chunk 26
  (MS §10.3). The driver's call under the owner's hand-over, for the
  owner's end review. Now in: [build plan](versions/v0.5.2/build-plan.md)
  v28, workflow deltas, chunks 19–24, 26, 27.
- **D623 (2026-12-17): chunk 19's last two thirds follow the code after 19a; the coordinator may answer durability's declared asks.**
  The architect's mid-wave check (ON COURSE): 19c keeps today's phase
  order (losses before the has-work test), folds `durabilityState`
  into the front and ends `durAsks` and the restores' interim adapter;
  transfers returns what it shipped (option (a)); 19b gives the
  restores the tests' holder and one asks interface. Site joins left
  as asks stay the coordinator's answer at chunk 20, keeping 20 a move.
  The driver's call under the owner's hand-over, for the owner's end
  review. Now in: [build plan](versions/v0.5.2/build-plan.md) v29,
  chunks 19, 20.
- **D624 (2026-12-17): wave 8's gate re-keys four baseline entries; no
  figure is accepted worse.** `go.complexity_over_15`:
  `(*Game).restoreStart` (18) becomes `(*restores).start` in
  `internal/sim/durability/restore.go`, same complexity, the function
  moved by chunks 19 and 20. `go.shape.file_lines.offenders`:
  `internal/sim/losses.go` (798) and `internal/sim/restore.go` (1350)
  become `internal/sim/durability/losses.go` (637) and
  `internal/sim/durability/restore.go` (1038), the same files moved by
  chunk 20b, their excess lower. Chunk 19a's `(*Table).record` of the
  ownership check (17) was a new entry and is split by record kind, not
  accepted. The per-package coverage of `internal/sim` reads 86.3 against
  88.6 because chunk 20b moved durability's covered code into
  `internal/sim/durability` (91.9); the two together read 88.7 (statements
  covered, deduplicated across runs: 5415 of 6105), the total 88.4 against
  88. Attribution, not lost coverage: the baseline reads `internal/sim`
  at 86.3 and adds `internal/sim/durability` at 91.9 (the driver's call
  under the owner's hand-over, `make quality-baseline` committed with
  this entry; the nested packages' coverage added as measured; four
  figures `make quality-baseline` read lower within their run-to-run
  noise, `avail`, `save`, `session` and the UI's `durability.ts`, kept
  at their committed values; none other worse). For the
  owner's end review. Now in: v0.5.2 wave 8 gate,
  [quality](../docs/quality.md).
- **D625 (2026-12-17): G6: cuts 4–6 are built in v0.5.2.** The owner's
  ruling after wave 8's report: go on to chunks 21–27 in this release;
  the release gate follows wave 11. Now in:
  [build plan](versions/v0.5.2/build-plan.md) v30, G6, the release gate.
- **D626 (2026-12-17): the architect's wave 8 findings are fixed in this
  release.** The owner's ruling on F1 ("fix it"): chunk 28, in wave 9,
  splits a restore's phase, leg and way state off `restoreState` (24
  fields, its exception line said "removed by cut 3" with no chunk to
  do it). F2, `Front` at 40 methods, goes in the same chunk (same package;
  one seam type, as 20a's); F3, `"unlock_actions"` declared three times,
  in chunk 25, which already changes `sim/effects.go`. Chunk 23 changes
  the site's calls in 28's files, so it follows 28 in the wave. Now in:
  [build plan](versions/v0.5.2/build-plan.md) v30, chunks 23, 25, 28.
- **D627 (2026-12-21): wave 9's preflight corrections.** Chunk 23 waits
  for 21 as well as 28 (21 changes `segments.go` and `boxes.go`, where 23
  changes the site's calls); the three chunks take the preflight's atoms;
  chunk 21's open-ended file list is replaced by the files the code names,
  its coordinator methods' homes chosen in the owner's stead (the flow's
  layout to a new `flow_layout.go`, the availability to `effects.go`,
  `consistency` to `decode.go`). Now in:
  [build plan](versions/v0.5.2/build-plan.md) v31, chunks 21, 23, 28.
- **D628 (2026-12-21): the market's types may call each other (the
  architect's ruling, mid-wave 9).** Structural, the architect's call,
  no owner gate: inside the market a type reads and commands its siblings
  through concrete pointers handed at build, changing another's state
  only through that type's methods; `segments` at the bottom, holding no
  market pointer; a pair that would point at each other goes through the
  front. For chunk 22: `market` exports the added-account callback's type,
  keyed by the segment's ID, so `sim` reads no market internals. Now in:
  [build plan](versions/v0.5.2/build-plan.md) v32, chunks 21, 22.
- **D629 (2026-12-21): the front's exported fields go in 22b (the
  architect's mid-wave check on chunk 21).** Structural, no owner gate
  (D622 already settles a front-only API): the 161 coordinator uses of
  the market front's five exported fields become front commands (the
  tick's order, the save parts) and one-line reads in `market_reads.go`,
  the fields unexported, no inner pointers (D613). Now in:
  [build plan](versions/v0.5.2/build-plan.md) v33, chunk 22.
- **D630 (2026-12-21): the site's reads reach read-only callers through
  one value view per inner type (the architect's wave 9 gate, F1).**
  Structural, no owner gate: `site.View` handed out inner-type pointers
  against D612 and D613, so its nine accessors went (cbc30143); outside
  callers use about 45 reads, too many to forward on `View` (40 methods),
  so chunk 26 extends `View` with one read-only value view per inner
  type, no pointer in any result. Now in:
  [build plan](versions/v0.5.2/build-plan.md) v34, chunk 26.
- **D631 (2026-12-21): the site's inner types are its API (the
  architect's wave 9 gate).** Structural, no owner gate: 182 calls
  outside `site` reach an inner type through `hardware.X()`, every write
  through the owning type's method, all pointing down; a front-only API
  as the market's (D629) would put about 95 pass-throughs on `Hardware`,
  which D612 refused. Callers name the type that owns the state; writes
  only through its methods. Now in:
  [build plan](versions/v0.5.2/build-plan.md) v34, chunks 26, 27.
- **D632 (2026-12-21): `Parts` stays at 40 methods (the architect's wave
  9 gate).** Structural, no owner gate: a new read on the parts goes on
  `Inventory` (stateless), never on `Parts`; anything else is an
  exception the owner grants (G8). Now in:
  [build plan](versions/v0.5.2/build-plan.md) v34, chunks 24–27.
- **D633 (2026-12-21): wave 10's preflight corrections.** Chunk 22 takes
  `specification_package_dependencies` with a Revision (`market`'s
  imports outside `sim`, `rng` among them); chunk 24 takes
  `module_internal_packages` (Revision: `monitoring` joins the list) and
  its capture; chunk 25 takes the `Game`/`EffectGame` atoms (no
  Revision) and states that exporting `scenario`'s unexported
  `effectUnlockActions` and removing durability's copy are its work.
  Now in: [build plan](versions/v0.5.2/build-plan.md) v35, chunks 22,
  24, 25.
- **D634 (2026-12-21): `monitoring.Source` names no model or subsystem
  type; adapters in `sim` (decided in the owner's stead).** Keeps
  `specification_package_dependencies` true unchanged ("monitoring
  imports only the leaves") and `monitoring` free of model packages, as
  design §2 has it; `Source` names `monitoring`'s own types, Go's and
  `money`/`registry`/`scenario`'s. The exact signature is the chunk
  owner's, recorded at the capture. Now in:
  [build plan](versions/v0.5.2/build-plan.md) v35, chunk 24, deltas.
- **D636 (2026-12-21): the market's reads go through one value view per
  inner type (the architect's check of 22a's seam, R1).** Structural,
  the architect's call, no owner gate; amends D629's "one front method"
  per read: every read on the front would make it about 75 methods. The
  front keeps the commands, the tick order, build, events and one
  save-parts entry; `Accounts()` and its siblings return read-only
  values hiding the pointer; chunk 26's `market.View` forwards them, as
  D630 for `site`. Now in: [build plan](versions/v0.5.2/build-plan.md)
  v36, chunks 22, 26, 29.
- **D637 (2026-12-21): 22b reshapes the market's API in `sim`; the move
  is chunk 29 (decided in the owner's stead).** The architect's changes
  for 22b (seam out of the front through `SeamOf`, named Force writes,
  no inner pointer by any route, exported kinds, front at most 40) on
  top of the 161 uses of D629 and the move would pass one session; the
  move, nearly mechanical once the API is front-only, is the inserted
  chunk 29, the third part of chunk 22, in wave 10 before 24 and 25.
  Now in: [build plan](versions/v0.5.2/build-plan.md) v36, chunks 22,
  24, 25, 29, gates, waves.
- **D638 (2026-12-21): the market's views change no state and leak no
  pointer by any route; one route to each read (the architect's wave 10
  gate, F1–F3, F5).** Structural, the architect's call, no owner gate;
  applied as chunk 26's changes, no fix chunk: `SettleAnniversary` a
  front command, `HasGroups` and a groups value, `Step(i)` for `Path`,
  the five getters on `market.View`, the ownership test following calls.
  Now in: [build plan](versions/v0.5.2/build-plan.md) v37, chunk 26.
- **D639 (2026-12-21): `Game.Offers()` stays a coordinator read (F4;
  decided in the owner's stead).** It joins the market's offer info with
  the effects registry's texts, which the market doesn't own. Now in:
  [build plan](versions/v0.5.2/build-plan.md) v37, chunk 26.
- **D640 (2026-12-21): chunk 26 narrows the direction table (F7;
  decided in the owner's stead).** `sim/market` loses `sim/boxes`,
  `sim/boxlife`, `sim/disks`, `sim/site`; `sim/monitoring` loses
  `detmath`, `registry`, `notice`: none imported, and an unused
  allowance would let the market reach `site` unreviewed. Code, so a
  chunk's, not the sync's. The three `intText` copies are a one-line
  `strconv` call, not a rule: no chunk. Now in:
  [build plan](versions/v0.5.2/build-plan.md) v37, chunk 26.
- **D641 (2026-12-21): chunk 27's schedule is the market's `EventBook`
  by pointer and owns the duration draw (F6; decided in the owner's
  stead).** The build-time copy of the events' slice header holds only
  while no event is added after build; the draw is a decision, not an
  adapter's. Now in: [build plan](versions/v0.5.2/build-plan.md) v37,
  chunk 27.
