# Decisions log — D577 to D610 (v0.5.2's scope, design, approval and waves 1 to 4)

> **Archived 2026-12-22.** v0.5.2 is released (spec D657). These entries are closed: the owner's rulings, spec-writer's precisions within the approved master spec, and the architect's findings the owner accepted. Each is stated as fact in a live document, or is history. Where each now lives: [README.md](README.md). Relative links were written from `specs/`. D584 and D596 are numbering gaps: the log never held them.

- **D577 (2026-12-15): a new v0.5.2, the engine reorganized, next
  after v0.5.1 and before v0.6; amends D572, D573 and D576.** Owner's
  ruling: "0.5.2 as newly defined have the hefty tasks to break our
  conundrum. engine is still too tighly coupled". It takes v0.5.1's
  structural debt: durability's ports designed (due "before v0.7.1" by
  D572, D573) and durability extracted, cycle and continuous shipping
  included; the flow plan extracted with its slots and MS §13's flow
  seams (unscheduled by D576); the rest of `sim.Game`'s coupling. Not
  specified yet: its scope comes from its own session. The number was
  free since D573; older records' "v0.5.2" is expandability (v0.7.2).
  Now in: [roadmap](../docs/roadmap.md) "v0.5.2", [versions](versions/README.md).
- **D578 (2026-12-15): v0.5.2's design approved, its §1
  recommendations ruled as proposed.** One package per subsystem,
  reached through types split inside `sim` first; `boxlife` owns a
  box's state by one guarded route; the flow's working values all in
  `traffic`, `backRef.val` an index; durability one package of nine
  types with a front and a view, the disks and recovery records out;
  site and market split along their groups after durability; the
  tests converted in two steps, never in a code move's commit; limits
  per type with named exceptions and no total; read-only views per
  package embedded in `Game`, the limit counting declared methods, each
  view held to it. Owner's ruling. Now in: v0.5.2
  [master spec](versions/v0.5.2/master-spec.md) §5–§13.
- **D579 (2026-12-15): the coordinator routes facts by a fixed table
  and reads no state; amends design §3.1.** Every box fact goes to
  `boxlife`, which returns "a restoring box changed" for durability and
  "the swap booted the box" for `site`. Owner's ruling (condition A).
  Now in: v0.5.2 [master spec](versions/v0.5.2/master-spec.md) §5.1,
  §6.1.
- **D580 (2026-12-15): the flow's values moving to `traffic` are probed
  before their cut.** Owner's ruling (condition B: a probe opening cut
  2 or in cut 0). Placed in cut 0 (chunk 6, wave 2), spec-writer's
  choice of the two: risk first. It also probes the transfers, since
  design §12 and §4 name the cuts differently. Now in: v0.5.2
  [master spec](versions/v0.5.2/master-spec.md) §14.2;
  [build plan](versions/v0.5.2/build-plan.md) chunk 6, G4.
- **D581 (2026-12-15): a stop after cut 3, reported to the owner
  before cut 4.** If the budget runs short, cuts 4–6 become their own
  version with nothing half done. Owner's ruling (condition C). Now
  in: v0.5.2 [master spec](versions/v0.5.2/master-spec.md) §14.3, §17;
  [build plan](versions/v0.5.2/build-plan.md) G6.
- **D582 (2026-12-15): `specs/growth.md`, seeded from design §8 and
  §10.** What the structure absorbs, and what it does not (a new reason
  for a box not to run). Owner's ruling (condition D). Now in:
  [growth.md](growth.md).
- **D583 (2026-12-15): the coordinator hands on what a fact's receiver
  returns before it takes the next fact.** Else an array lost during a
  restore would announce "data lost" before "restore failed", today's
  order reversed; a consequence of D579 and the order invariant,
  raised at the hand-over from the code. Spec-writer's. Now in: v0.5.2
  [master spec](versions/v0.5.2/master-spec.md) §6.1.
- **D585 (2026-12-15): the architect's review of v0.5.2's plan:
  chunk 10's routing function takes only the fact.** It has no access
  to `Game` or any subsystem's state and is named for the wave gate's
  review (`routeFact`, a name spec-writer chose); chunk 3's restore case
  pins the hand-on rule; §7 and §6 of the architecture document added
  to chunks 10, 8 and 9. Owner's ruling (items 1, 5). Now in: v0.5.2
  [build plan](versions/v0.5.2/build-plan.md) chunks 8, 9, 10.
- **D586 (2026-12-15): every owner bound by the ownership table.** The
  chunks that split or move an owner (12, 13, 17, 19, 20, 22, 23, 24)
  say in Done when that it is marked split or done there; chunk 26
  extends the ownership test so a view writes no field and assigns
  through no pointer, shown to fail on a planted fault. Owner's ruling
  (items 2, 3). Now in: v0.5.2 [build plan](versions/v0.5.2/build-plan.md).
- **D587 (2026-12-15): a new source changes no existing package.**
  `sim` registers the flow's groups at build in today's order;
  `traffic` holds no list of sources. Settles the open point of
  [growth.md](growth.md) §4 (that document is the architect's to
  rewrite). Owner's ruling (item 4). Now in: v0.5.2
  [master spec](versions/v0.5.2/master-spec.md) §7.2;
  [build plan](versions/v0.5.2/build-plan.md) chunk 14.
- **D588 (2026-12-15): [growth.md](growth.md) signed off (729a8343),
  with one rule added.** The engine's growth rules, as the architect
  rewrote them, are the owner's. Its open point (§8) becomes a rule in
  §7: a new transition of an owned state adds one row to the owner's
  table of transitions, behind its one guarded route, and nothing else;
  §8 is dropped. Owner's ruling.
- **D589 (2026-12-15): the per-type exceptions list opens with every
  type over a limit, each at its count as a ceiling that only falls;
  closes O89.** The engine's lines name the cut that removes them, the
  others say "outside v0.5.2"; the aim is for them to go down. The list
  is re-evaluated with the owner at v0.5.2's close, whichever cut it
  closes on. Owner's ruling (option a). Now in: v0.5.2
  [master spec](versions/v0.5.2/master-spec.md) §13.1, §17 item 14;
  [build plan](versions/v0.5.2/build-plan.md) G2, G9, chunk 1.
- **D590 (2026-12-15): the ownership line also on chunks 7, 8, 11, 18
  and 21; extends D586.** Each says in Done when that its owners are
  marked split or done in the ownership table, so the guard binds every
  owner. Owner's ruling. Now in: v0.5.2
  [build plan](versions/v0.5.2/build-plan.md) chunks 7, 8, 11, 18, 21.
- **D591 (2026-12-15): v0.5.2 approved, ready to build.** The
  [master spec](versions/v0.5.2/master-spec.md), [growth.md](growth.md)
  (signed off, D588) and the [build plan](versions/v0.5.2/build-plan.md)
  v4, as amended by D585–D587, D589 and D590; gate G1 cleared. Owner's
  ruling.
- **D592 (2026-12-16): an order proven to commute counts as met; it
  gets no order test.** The proof: the state each side reads and writes
  named, the two sets shown disjoint, the swap shown passing the suites;
  a claim without it is still a stop. Holds for every later order test.
  Owner's ruling on wave 1's stop. Now in: v0.5.2 [map](versions/v0.5.2/map.md)
  §6 rows 1 and 3; [master spec](versions/v0.5.2/master-spec.md) §14.1,
  §17 item 2; [build plan](versions/v0.5.2/build-plan.md) Read first, chunks 3–5.
- **D593 (2026-12-16): a stop on one chunk holds only that chunk and its
  dependents; the wave's independent chunks go on.** A driving rule for
  v0.5.2. Owner's ruling. Now in: v0.5.2
  [build plan](versions/v0.5.2/build-plan.md) workflow deltas.
- **D594 (2026-12-16): ISS-014 is a bug, fixed after v0.5.2 with
  ISS-013.** A lost array loses its data whatever lost it. Owner's
  ruling. Now in: v0.5.2 [master spec](versions/v0.5.2/master-spec.md)
  §2 (out of scope).
- **D595 (2026-12-16): `Game`'s method count is the per-type check's,
  485.** The shape tool's count is the measure; MS §13.1 said 497.
  Owner's ruling. Now in: v0.5.2
  [master spec](versions/v0.5.2/master-spec.md) §13.1.
- **D597 (2026-12-16): goldens may change in v0.5.2; a rule of the game
  may not.** Owner's ruling 5, stated in full in MS §4; ISS-013 and
  ISS-014 may be fixed under it, no chunk planned (amends D594).
  Spec-writer's reading: other tests' pinned values move with the
  goldens, an order test's does not (O92). Now in: v0.5.2
  [master spec](versions/v0.5.2/master-spec.md) §2–§4, §12, §14, §16–§18;
  [build plan](versions/v0.5.2/build-plan.md) Read first, workflow deltas, G4, M2, chunk 6.
- **D598 (2026-12-16): a cut may write its package fresh from
  `design.md` instead of moving the old code, as long as its Done when
  holds.** Owner's ruling 6. It lifts nothing of MS §12 (spec-writer's
  reading): the tests are converted first against the old code, and a
  test rewrite is never in the same commit as a code move or a fresh
  package replacing the old code. Now in: v0.5.2
  [master spec](versions/v0.5.2/master-spec.md) §2, §12, §14.3;
  [build plan](versions/v0.5.2/build-plan.md) Read first.
- **D599 (2026-12-16): each wave's log entry opens with a results
  table:** subsystems done as packages, `Game`'s methods, cycles among
  subsystems, types over the limit, bench vs M0. Owner's ruling 7. Now
  in: v0.5.2 [build plan](versions/v0.5.2/build-plan.md) workflow deltas
  (the figures' sources).
- **D600 (2026-12-16): chunk 5 narrowed: of map rows 9–14, only an order
  that decides a rule of the game (an outcome, what is lost, what is
  charged) is pinned; WIP 2c4ed725's pins kept; `chargeEgress` against
  `finishTransfers` gets a surgery test; every other order is listed
  as accidental, left to the goldens (D597), no pin, no proof.** A builder
  resumes if it can finish that. Owner's ruling on chunk 5 only (chunk 4: O93).
  Now in: v0.5.2 [build plan](versions/v0.5.2/build-plan.md) chunk 5, Read first;
  [map](versions/v0.5.2/map.md) §6; [master spec](versions/v0.5.2/master-spec.md) §14.1, §17.
- **D601 (2026-12-16): the architect's wave 1 findings ruled as
  proposed** ("ok agreed with the architect"): chunk 8 marks only
  `boxlife` split, `boxes` at chunk 11, each mark with its owner's
  `files` records; chunk 9 moves `dataState`'s loss fields to
  durability; only `sim` imports its nested packages (aliases); the
  table gaps; imports widened by creating chunks; the cycles count. Now
  in: v0.5.2 [build plan](versions/v0.5.2/build-plan.md) v8.
- **D602 (2026-12-16): D600's narrowing reaches chunk 4 (map rows
  5–8).** Of those rows, only an order that decides a rule of the game
  is pinned; the rest are listed as accidental, no proof needed. The
  same reasoning as chunk 5's. Owner's ruling, resolves O93 (option a).
  Now in: v0.5.2 [build plan](versions/v0.5.2/build-plan.md) chunk 4,
  Read first; [map](versions/v0.5.2/map.md) §6; [master spec](versions/v0.5.2/master-spec.md) §14.1, §17.
- **D603 (2026-12-16): a cut may not change an order an order test
  pins; a changed order test stays a stop.** Those orders are what a
  cut, or a package written fresh (D598), is checked against. Owner's
  ruling, resolves O92 (option b). Now in: v0.5.2
  [master spec](versions/v0.5.2/master-spec.md) §4 item 4, §18;
  [build plan](versions/v0.5.2/build-plan.md) Read first, the golden procedure; [map](versions/v0.5.2/map.md) §6.
- **D604 (2026-12-16): a box's completion is allowed from down
  (auto-recovery), restarting and resizing, when due.** A crash with
  auto-recovery leaves the box down with its completion scheduled
  (`req_box_states`); the table's old row would make it panic, a rule
  of the game changed (D597). Owner's ruling on chunk 8 ("fix the
  spec"). Now in: v0.5.2 [master spec](versions/v0.5.2/master-spec.md) §6.2;
  [design](versions/v0.5.2/design.md) §3.2; [build plan](versions/v0.5.2/build-plan.md) chunk 8.
- **D605 (2026-12-16): `boxlife`'s field stays inside the embedded
  `durability` struct (`internal/sim/subsystems.go`, reached as
  `g.boxlife`), not a field of `Game`,** whose 25 fields stay at their
  ceiling with no G8 raise; it leaves `durability` when `boxlife`
  becomes a package (chunk 13). Owner's ruling on chunk 8 ("keep it in
  durability"). Now in: v0.5.2 [build plan](versions/v0.5.2/build-plan.md) chunks 8, 13.
- **D606 (2026-12-16): inside a flow group, trees follow their source's
  order; the transfers', durability's visiting order.** Precision
  implied by MS §4 item 2: a reload sorts the transfers, so the add
  order (the probe's D-a) breaks snapshot and resume. Spec-writer, no
  new rule. Now in: v0.5.2 [master spec](versions/v0.5.2/master-spec.md) §7.2;
  [design](versions/v0.5.2/design.md) §4.2; [build plan](versions/v0.5.2/build-plan.md) chunks 14, 16.
- **D607 (2026-12-16): the Go tick benchmarks' drift at wave 2 is
  accepted; every wave gate records them from now on.** Wave 2's
  scenarios passed M1 (worst +2.9 %), but `BenchmarkTick` ran +6.6 %
  over M0 and `BenchmarkTickHardware` +6.0 %, likely chunk 7's leaf
  packages changing what inlines. M1 still gates on the scenarios' means
  only. Owner's ruling ("accept, watch it"). Now in: v0.5.2
  [build plan](versions/v0.5.2/build-plan.md) M1, workflow deltas (the results table).
- **D608 (2026-12-16): no `Game` ceiling is raised for the subsystems'
  moves; their fields stay grouped in one embedded struct until cut 6.**
  `boxlife`'s and `disk`'s fields leaving `durability` at chunk 13
  (D605) would take `Game` to 26–27 fields over its 25. `Game` stays
  at most 25 fields; G8 stays standing for other cases. Owner's ruling
  ("keep them grouped"). Now in: v0.5.2
  [build plan](versions/v0.5.2/build-plan.md) chunks 13, 20, 27.
- **D609 (2026-12-16): no fact kind for "the entry an action resolves
  to"; `entryFor` is gone.** The arrival fact carries the waiting
  actions, the coordinator applies each through the player's entry; a
  line installs inside `site` (`installPart`), its reach replanned.
  Chunk 10 built it so; the architect judged it design §3.1's intent.
  Spec-writer, under delegation; no rule of the game changes. Now in:
  v0.5.2 [master spec](versions/v0.5.2/master-spec.md) §6.1;
  [design](versions/v0.5.2/design.md) §3.1.
- **D610 (2026-12-16): `boxlife.settle` returns its own result type,
  one row per value in `sim`'s table, at chunk 12 (12b).** So `site`
  never exports kinds only `boxlife` produces, and its API is captured
  once; at chunk 13 the type just moves with `boxlife`. Architect's
  recommendation, landing chosen by spec-writer under delegation. Now
  in: v0.5.2 [build plan](versions/v0.5.2/build-plan.md) chunks 12, 13.
