# Decisions log — D548 to D576 (the point releases, and v0.5.1's scope, approval and build)

> **Archived 2026-12-22.** v0.5.1 is closed: its release gate waived (spec D654), O87 closed (spec D655). These entries are the owner's rulings and the calls made in the owner's stead. D550–D559 and D561 were approved by the owner with the master spec (D563). D564–D567 are marked for the owner's review: the owner ordered this archive without a recorded review of them. Each is stated as fact in a live document, or is history. Where each now lives: [README.md](README.md). Relative links were written from `specs/`. D562 and D570 are numbering gaps: the log never held them.

- **D548 (2026-12-15): four point releases before v0.6,** after the
  global review: v0.5.1 code quality (a refactor; a senior agent owns
  its design), v0.5.2 expandability (a kind is one object, registered
  centrally; the UI alike), v0.5.3 moving boxes during a game, the
  paths following (no adding or removing), v0.5.4 the tick cost (a
  senior executor). Then v0.6, monitoring, after the owner's spec
  session. Each scoped in a fresh session; no spec written yet.
  Owner's direction. Now in: [roadmap](../docs/roadmap.md) overview,
  "v0.5.1 to v0.5.4".
- **D549 (2026-12-15): ISS-006 (the alerts listing reads omniscient
  values) is folded into v0.5.1,** as its own marked chunk, the only
  one whose expected outputs may change, regenerated and said in its
  commit. Owner's ruling. Now in:
  [versions/v0.5.1/master-spec.md](versions/v0.5.1/master-spec.md) §5;
  [build plan](versions/v0.5.1/build-plan.md) chunk 4.
- **D550 (2026-12-15): `sim.Game` split into seven subsystem types
  inside `sim`, not sub-packages;** fields grouped into embedded
  structs first, then each un-embedded so the compiler lists its
  ports; the game stays the coordinator, cross-subsystem effects in
  today's order. From a principal-advisor review of the code.
  Rejected: sub-packages now (woven code, determinism rules listed by
  hand). Call for the owner's review. Now in: v0.5.1 MS §7.
- **D551 (2026-12-15): the tests' private-field reads move with their
  fields, mechanically;** none is rewritten through the public surface
  in v0.5.1 (that changes what is tested). Call for the owner's review.
  Now in: v0.5.1 MS §7.4.
- **D552 (2026-12-15): the coding rules adopted in v0.5.1,** with
  limits for Go and the UI, the checked ones as total-excess figures
  in the quality ratchet, the section text in `CLAUDE.md` once
  approved (chunk 1). Call for the owner's review. Now in: v0.5.1
  MS §12.
- **D553 (2026-12-15): the quality baseline moved from v0.3's figures
  to v0.5.0's at chunk 1;** after that each wave gate records an
  improved figure. Call for the owner's review. Now in: v0.5.1 MS §12;
  [build plan](versions/v0.5.1/build-plan.md) workflow deltas.
- **D554 (2026-12-15): only closed engine vocabularies become enums;
  registry names (part, component, site kinds…) stay strings as
  identities,** no longer switched on where a resolved property
  exists. A closed Go enum of part kinds would undo v0.5.2. Call for
  the owner's review. Now in: v0.5.1 MS §9.
- **D555 (2026-12-15): v0.5.1's edges:** the UI's copies,
  `durability.ts` and `BoxTab.vue` in; the map's layout and `MapView`
  to v0.5.3, the map's re-render to v0.5.4; the compatibility branches,
  money overflow as a finding, fuzz targets and test rewrites out. Call
  for the owner's review. Now in: v0.5.1 MS §2.
- **D556 (2026-12-15): "behaviour unchanged" gated by new guards**
  (a snapshot sweep over every golden case, a same-tick order test, a
  committed reports' check, `registry` and `scenario` under the
  determinism rules) and the bench within 5 % of `main`, best of
  three. Call for the owner's review. Now in: v0.5.1 MS §4.
- **D557 (2026-12-15): the panic fix recovers at three boundaries**
  (a live game, a validator run, a request); the engine's invariant
  checks stay panics. Call for the owner's review. Now in: v0.5.1
  MS §6.
- **D558 (2026-12-15): if durability needs more than about fifteen
  ports, or a cycle, it stays embedded for v0.5.1** and its ports are
  designed before v0.5.3 (gate G4). Call for the owner's review. Now
  in: v0.5.1 MS §7.2; build plan chunk 19.
- **D559 (2026-12-15): v0.5.1's build plan:** 23 chunks in six waves,
  κ = 2, the alerts fix first, each chunk marked for a chunk-builder,
  a senior executor or a coding leader; chunk 23 (the `sim` types
  reached through `session`) added beyond the owner's list. Call for
  the owner's review. Now in:
  [versions/v0.5.1/build-plan.md](versions/v0.5.1/build-plan.md).
- **D560 (2026-12-15): v0.5.1 ends by issuing a short architecture
  document, `specs/architecture.md`, standing in the spec tree; every
  build plan starts from it,** each chunk names the sections it
  touches, and a chunk that changes the structure updates it. Owner's
  ruling. Now in: v0.5.1 MS §17;
  [README](README.md) "How build plans use the architecture document";
  [build plan](versions/v0.5.1/build-plan.md) chunk 22b, M4.
- **D561 (2026-12-15): the old `architecture.md` draft (repository and
  tooling) renamed `repository-and-build.md`,** links fixed, its
  content still current so not archived; the new document written
  once, by chunk 22b (a leader), from the code as built, its sections
  fixed in MS §17 so each v0.5.1 chunk names its own; chunks before
  22b record their ports in commits and the wave log instead of
  editing a document that does not exist yet. Rejected: rewriting in
  place now (a half-current document during the build). Call for the
  owner's review. Now in: v0.5.1 MS §17; build plan Read first.
- **D563 (2026-12-15): v0.5.1 approved by the owner:** its master
  spec (the §12 coding rules text included), its build plan v2 and
  every call of its review register (D550–D559, D561), as written;
  G1 cleared, and the owner's "you may start" clears G2 (`v0.5.1-prep`
  merged into `main`, not pushed). Owner's ruling. Now in: v0.5.1
  [build plan](versions/v0.5.1/build-plan.md) header, gates G1, G2.
- **D564 (2026-12-15): a live game whose loop panics is held as
  failed with no new status, field or code:** out of the games
  listing, every request on it answering the existing `500
  internal_error` (logged with the stack), nothing written after the
  panic, `DELETE` still removing it; a handler's panic the same 500,
  a validator run's the existing `engine_error` finding. Keeps the
  schemas and the state document's `status` ("running or ended")
  byte-identical, as the release's gate requires. Rejected: a `failed`
  status (an API change, the owner's). Wave 1's preflight. Call for the
  owner's review. Now in: v0.5.1 build plan chunk 3.
- **D565 (2026-12-15): on a restart, a failed game's save is reloaded
  as today,** so `rule_server_reloads_unfinished_games` is unchanged;
  if it panics again it fails again, the server staying up. Not
  reloading it would change a business rule (the owner's). Call for
  the owner's review. Now in: v0.5.1 build plan chunk 3.
- **D566 (2026-12-15): `save` may import `jsonschema`,** a leaf that
  imports only the standard library: `module_save`'s rule and its test
  read "version, jsonschema and the standard library". The rule's
  point (save never reaches the engine) holds; keeping a sixth copy
  would fail v0.5.1's "one implementation". Chunk 6's revision. Call
  for the owner's review. Now in: v0.5.1 build plan chunk 6.
- **D567 (2026-12-15): `jsonschema` owns no domain type:** the notice
  kinds' alternatives take a neutral `jsonschema.Alternative`;
  `view.NoticeKind` stays `view`'s own struct (no alias), converted by
  one `view.NoticeAlternatives`, so chunk 8 can derive `view`'s list
  from the registry without touching `jsonschema`. Redirects chunk 6's
  alias. Call for the owner's review. Now in: v0.5.1 build plan
  chunks 6, 8.
- **D568 (2026-12-15): v0.5.1's wave gate lightened, the full checks
  at the release gate only;** the methods-per-type and
  fields-per-struct figures may be worse at a wave gate (QUALITY_ALLOW),
  held at the release gate. Owner's ruling: wave 1's gate took about
  33 min (`make test` 10.5, the bench three times 12, e2e 6.2, `make
  quality` 4 re-running every Go test, the golden step 0.8, already in
  the tests). Now in: v0.5.1 [build plan](versions/v0.5.1/build-plan.md)
  Workflow deltas "Wave gate", M1, Release gate; MS §4 items 7, 8.
- **D569 (2026-12-15): the subsystem MS §7.1 named the watch (the
  observables and their lookup, the alert rules and their outbox) is
  named `monitoring`.** Owner's ruling: the lexicon lists "watch" to
  avoid for an alert rule, and monitoring is the trade's term. Now in:
  v0.5.1 [master spec](versions/v0.5.1/master-spec.md) §7.1, §7.2,
  §17; [build plan](versions/v0.5.1/build-plan.md) chunks 11, 21;
  [lexicon](../docs/lexicon.md) "monitoring".
- **D571 (2026-12-15): chunk 24 "Guards tightened" (ISS-010–012) built
  before wave 4** on branch `v0.5.1-guards`, gated at wave-gate depth
  for its suites, merged on the owner's word ("shouldn't they be fixed
  early?"); chunk 16 depends on it. **ISS-010:** reports stay compared
  byte for byte; the release gate's bump rewrites their `engine` field
  with the saves' (as v0.5's did, dc3263e6). Masking it while requiring
  it to equal the engine version is the same test, so a bump fails
  either way; masking alone passes stale reports. The script names an
  engine-only difference. Now in: v0.5.1 MS §4 items 1–4;
  [build plan](versions/v0.5.1/build-plan.md) chunks 16, 24, Waves.
- **D572 (2026-12-15): G4 met, durability stays embedded in v0.5.1**
  as known debt, its ports designed before v0.5.3 (MS §7.2's trigger,
  D558). Chunk 19 counted 22 distinct ports and a cycle (the hardware
  reads durability through `hwPorts.encrypted` and `arrayLostData`,
  durability calls the hardware back); continuous shipping
  (`internal/sim/continuous.go`), which no chunk moved, is part of the
  debt. Chunks 19 and 20 dropped; the slots move to 22a; the owner's
  partial-move fallback not taken (beyond MS §7.2: O87). Now in: v0.5.1
  [build plan](versions/v0.5.1/build-plan.md) v13 (chunks 19, 20, 22a,
  22b, Waves, G5); the port list in its wave log, wave 5.
- **D573 (2026-12-15): the point releases after v0.5.1 renumbered and
  moved after later milestones; amends D548** (which stays as written).
  v0.5.4 the tick cost becomes **v0.6.1**, after v0.6 (observability
  and alerting); v0.5.3 moving boxes during a game becomes **v0.7.1**,
  after v0.7 and before v0.8, because v0.8 decides where modules run
  and a placement that can change during a game is its groundwork;
  v0.5.2 expandability (ISS-007 with it) becomes **v0.8.1**, after v0.8
  and before v0.9. v0.5.1 unchanged; v0.6 still starts with the owner's
  spec session. For the owner: v0.8 adds its kinds before the
  expandability lands, so it adds them the current way or pulls part of
  v0.8.1 forward; ISS-007 (the shop cannot order removable disks or NAS
  enclosures) waits until v0.8.1 unless fixed on its own earlier; D572's
  durability ports are now due before v0.7.1. Owner's ruling. Now in:
  [roadmap](../docs/roadmap.md) overview, "Renumbered after v0.5.1",
  "v0.6.1", "v0.7.1", "v0.8.1".
- **D574 (2026-12-15): expandability moves from v0.8.1 to v0.7.2,
  after moving boxes; amends D573,** so v0.8 adds its kinds on it.
  ISS-007 waits until v0.7.2 unless fixed earlier. Owner's ruling. Now
  in: [roadmap](../docs/roadmap.md) "Renumbered after v0.5.1", "v0.7.2".
- **D575 (2026-12-15): chunk 22a stopped, not built in wave 6; 22b
  proceeds now.** Owner's ruling: "stop current chunk and discard its
  changes if any. work on the architecture.md document." 22a had
  committed nothing; its edits, worktree and branch were discarded, so
  the flow plan stays the embedded struct `flowPlan` in
  `internal/sim/subsystems.go`, beside durability's, without the slots.
  22b writes the architecture document from the wave branch's code as
  it stands and states that as current state. 22a's fate is O88 (gate
  G6). Now in: v0.5.1 [build plan](versions/v0.5.1/build-plan.md) v14
  (chunks 22a, 22b, Gates, Waves).
- **D576 (2026-12-15): chunk 22a dropped, not moved; v0.5.1 is done
  once chunk 22b merges, no further chunk; answers O88.** Owner's
  ruling: "drop 22a entirely. and once 22b is finished, v0.5.1 will be
  considered done." The flow plan stays the embedded `flowPlan` in
  `sim.Game`, beside durability, without slots: definition of done
  item 1 is met in its embedded form, both left embedded. MS §13's flow
  seams (its v0.5.4 item, now v0.6.1, the tick cost, by D573) go
  unbuilt and unscheduled until v0.6.1's spec session takes them up.
  22a's share of methods stays on `Game` for O87 (G5). Now in: v0.5.1
  [build plan](versions/v0.5.1/build-plan.md) v15 (chunk 22a, Gates, Waves).
