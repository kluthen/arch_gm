# arch_gm v0.5.1 — master spec: code quality

**Draft for the owner's approval** (2026-12-15, branch `v0.5.1-prep`).
Written under the owner's delegation from the owner's direction for
the point releases before v0.6 and the v0.5
[global review](../v0.5/global-review.md); every call taken in the
owner's stead is in the [review register](review.md). The
[build plan](build-plan.md) builds from this document.

This document adds to the v0.1 to v0.5 master specs, which stay
authoritative for every behaviour of the game. **v0.5.1 changes no
behaviour but one** (section 5): it reorganises the code so the next
versions cost less.

---

## 1. Purpose and objective

The engine is clean line by line and crowded in its structure: each
version was added on top of the last. One game object holds every
subsystem (about 65 fields, 673 methods over 47 files); whether an
action targets a box, an offer, a policy or hardware is decided in
several places; the JSON-Schema builder exists in five copies; money,
durations, instants and time constants are written out several times;
closed vocabularies are compared as strings. v0.5.1 fixes that
structure so that:

- each object carries one responsibility, with the state it owns and
  narrow, explicit access to the others;
- each rule, format and conversion has one implementation;
- closed vocabularies are typed;
- the project adopts written coding rules, with the checks a tool can
  run in its quality gate, so the structure does not drift back.

It also closes three defects the review found: one game's panic stops
the whole server; the state view panics on a Boolean parameter; the
alerts listing shows values the player's sensors should hide (the one
behaviour change).

## 2. Scope

**In:**

- The game object split into subsystem types (section 7).
- One route per action (section 8).
- Typed closed vocabularies; registry names left as identities
  (section 9).
- One implementation each for the schema builder, the canonical value
  texts, time constants and conversions, the daily-checkpoint stride,
  the notice kinds' declaration (section 10).
- The UI's copies and its two largest mixed files (section 11).
- The project's coding rules and their checks, the quality baseline
  moved to v0.5.0's figures (section 12).
- Guards that make "behaviour unchanged" checkable (section 4).
- The three defect fixes (sections 5 and 6).

**Out, in a later point release (the seams are kept, section 13):**

- A new hardware or box kind as one object registered centrally, the
  UI without hard-coded kind lists, the shop's missing kinds: v0.5.2.
- Moving a box during a game; the map's layout code and `MapView`'s
  split, which that work reshapes: v0.5.3.
- The tick cost (the flow's per-tick checks, tree walks, box figures
  per class, the macro-step), the map's re-render on every animation
  frame: v0.5.4.

**Out, not planned in these point releases:**

- Dropping the branches kept only to hold v0.1 and v0.4 outputs byte
  for byte (they would move golden bytes, which this release forbids).
- Money overflow turned into a validator finding (a new finding is
  behaviour); fuzz targets for snapshot decoding, the flow and
  actions; tests rewritten to drive the game only through its public
  surface (section 7.4).
- The UI store's hand-kept lists of which notices stale which screens
  (needs a spec decision on revision counters from the server).

## 3. Personas and goals served

No persona goal changes. v0.5.1 serves the Teacher-Author (U2) and the
Learner (U1) only indirectly: the next versions' content (new kinds,
moving boxes, monitoring) becomes cheaper and safer to add. The alerts
fix restores what the Learner was promised since v0.4: a box out of
reach shows no data, in every listing.

## 4. What stays identical, and how it is checked

Behaviour unchanged means, at every wave gate and at the release gate:

1. **Golden replays byte-identical:** every case's stream, save,
   result and checkpoint hashes (`go test ./internal/save -run
   '^TestGolden$'`). No chunk re-records a golden replay, except the
   alerts fix (section 5) where its change needs it, said in its
   commit; and the release gate's engine version, the only other bytes
   that move: the `engine` field becomes `0.5.1` in the saves and in
   the validation reports (the fixtures' and the scenarios'), rewritten
   in the version's own commit and nowhere else (spec D571).
2. **Resuming from a snapshot equals a full replay, for every golden
   case:** a new guard. Each golden case is also run from a snapshot
   taken at its middle daily checkpoint, and must end on the same save
   and hash; and its state, decoded and encoded again at swept ticks,
   must give the same bytes. The swept ticks include one where a box's
   backlog, a journey's compensation term and the disk's I/O backlog
   are each non-zero; a value no golden case holds non-zero is swept on
   the restore test's state that does (spec D571). The
   golden replays alone never decode a mid-game state, so a section
   decoded wrongly after a move would pass them.
3. **Same-tick order pinned:** a new table test of the queue's order
   on crafted collisions in one tick (a box's completion with every
   hardware kind's instant, so each pair of hardware kinds is ordered;
   an event, its announcement and an offer's push; the contract step
   with the daily batch).
4. **Validation reports byte-identical:** the fixtures' reports (the
   validator's tests) and the eight committed scenarios'
   `validation.json`, re-validated and compared by a new make target;
   a difference in the `engine` field alone is named as such (the
   version's commit missed it, item 1).
5. **Generated files identical:** `make generate` then `git diff
   --exit-code` (schemas, the game master's and the player's
   references, the UI's types and golden streams).
6. **The determinism rules** also cover `registry`, `scenario` and any
   package this release creates on the simulation side.
7. **Quality:** `make quality` passes against the baseline moved at the
   release's start (section 12), and the baseline only moves the right
   way after that. At a wave gate, while the game object is being
   split, the methods-per-type and fields-per-struct figures may be
   worse than the baseline, recorded but not failing; the release gate
   holds them to it (spec D568).
8. **Cost per tick:** `make bench` on the reference machine, each
   scenario's mean tick within 5 % of the figure measured on `main`
   before the first wave: best of three runs at the release gate; one
   run at a wave gate, best of three only when a figure is past the
   limit (spec D568). The split's hot loops use concrete types, never
   interface calls per box or per class.
9. **The wire and saves keep every string:** every kind, state and
   notice name keeps its exact text in scenarios, saves, the API, the
   stream and the reports.

## 5. The behaviour fix: the alerts listing reads in the request's view

The alerts listing (`GET /games/{id}/alerts`, `archgm game alerts`, the
UI's Alerts tab) gives each rule its observable's value now. It reads
that value in the request's view: for the player, no value while the
player cannot reach the box's site or the hardware sensor's site, as
the state view already shows (v0.4's reach rules). Rules whose
observable is not in the request's view have no value. Conditions are
still parsed as today. This is the release's only change of
behaviour; its outputs (tests' expected documents, and any golden or
fixture holding an alerts listing) are regenerated in its own chunk and
said in its commit.

## 6. Robustness fixes (no behaviour change for a game that works)

- **A panic ends its game, not the server.** A panic in a live game's
  loop is recovered: that game is held as failed, with no new status
  or field (the state document's status stays "running or ended"): it
  leaves the games listing, every request on it answers the existing
  internal error (500, logged with the stack), nothing is written after
  the panic, deleting it still works, and a restart reloads its save as
  today; every other game and the server go on. A panic in one of the
  validator's parallel runs becomes that run's existing engine-error
  finding. A panic in a request handler answers the same internal
  error. The engine's own
  invariant checks stay panics: they are not turned into errors here.
- **A Boolean parameter in the view.** The state view writes a Boolean
  parameter as a Boolean. One test passes every parameter type through
  every switch on the parameter type, and fails when a type is added
  without a case.

## 7. The engine's structure: the game split

### 7.1 The subsystems

The game object stays in package `sim`; the subsystems are types in
that package, not sub-packages. Within one package, a subsystem that
holds no pointer back to the game can only reach what it is handed,
which is the boundary that matters; sub-packages would need exported
fields on both sides of tightly woven code, and each would have to be
added by hand to the determinism rules.

| Subsystem | Owns |
|---|---|
| the boxes | the boxes, their lookup by id, sizes, sensors, the boxes' minute sums |
| the site hardware | the hardware state (absent without a hardware block), its next instant, the hardware sensors' observables |
| durability | the disks' state and the backups' state (policies, copies, transfers, restores, losses) |
| the market | segments, reputation, mentions, marketing pushes and their lost prospects, offers, renewals, the contract step's next tick |
| the books | the ledger, billing and the daily batch's instants, expense and payroll lines, lines added by offers, the cash checks, receivables |
| the flow plan | the flow's input and outputs, the boxes' orders and indexes, back edges, gates, workloads, third parties |
| monitoring | observables and their lookup, alert rules and their outbox |

**The game stays the coordinator:** the scenario, the registries, the
clock and tick, the status, the error; the action queue, the notice
outbox, checkpoints; the state encoding and its ordered list of
optional sections; the validator's reads; the scenario's events,
objectives and availability; the tick's phase order; the port that
registry entries call into; and its exported methods, kept as thin
delegations so `session`, `view`, `avail` and `live` do not change.

**Rules for every subsystem:**

- It never holds a pointer to the game. What it needs from another
  subsystem it is handed: a concrete pointer, or a small interface at a
  cold boundary (never in a per-box or per-class loop).
- An effect that spans subsystems stays on the coordinator, in today's
  order (for example a box's change of state: the hardware's end of
  boot, then the box, then its disk's I/O).
- Pointer receivers only; a subsystem is never copied by value.
- Its section of the state encoding is written and read by its own
  methods; the order of sections stays the coordinator's single list.
  Never registration in `init()`, whose order follows file names.
- Durability writes into the flow's input only through the flow plan's
  slots (set the arrivals of a transfer's journey, read what it
  admitted), never into the input directly.

### 7.2 The order of extraction

Each step is one commit that keeps every check of section 4 green:

1. The guards of section 4 (items 2, 3, 4, 6) and the action route
   (section 8).
2. Each subsystem's fields grouped into a struct embedded in the game:
   every field access and call still compiles through promotion.
3. Per subsystem: its methods moved onto it, then the struct made a
   named field; the compile errors that follow are exactly its
   dependencies on the others, each turned into an explicit port.
   Order: the books and the boxes; then the site hardware and the
   market; then durability (needing the boxes' and the hardware's
   ports); then the flow plan and monitoring, and the game trimmed.

**If un-embedding durability shows more than about fifteen distinct
ports, or a cycle (the hardware needing durability back),** that chunk
stops: durability stays embedded for v0.5.1, recorded as known debt,
and its ports are designed before v0.5.3.

### 7.3 Queue entries

The queue's entry kinds, today packed into sequence offsets (the
contract step at −1, a hardware instant at the number of boxes plus a
rank, an offer's push past the events), become an explicit kind ranked
inside each class, reproducing today's order exactly. The queue is
derived and never encoded; the same-tick test (section 4, item 3) pins
the order before and after.

### 7.4 Tests

Tests in package `sim` that read a moved field move with it,
mechanically (`gofmt -r` and the compiler); no test changes what it
asserts. Tests written by this release drive the code through its
surface. Rewriting the existing tests through the public surface is
left for later: it changes what is tested.

## 8. One route per action

Whether an action targets a box, an offer, a policy or hardware is
decided once, in `registry`, from the action's capabilities, in
today's precedence (offer, then policy, then hardware, then box), with
a test that every registered action gets a route. The simulation's
queued action becomes a tagged union on that route (plus the alert
route, the simulation's own) instead of four Boolean flags; the
simulation, the listing and the scenario's checks switch on the route.
The listing's order of entries does not change.

## 9. Kinds: enums and names

- **Closed vocabularies internal to the engine become typed
  constants**, keeping their values and order: queue entry kinds,
  action routes, restore modes and phases, run outcomes, copy test
  states, transfer phases, recovery kinds, hardware ranks, array
  states, failure kinds, ledger entry kinds, notice kinds. A
  string-valued one stays a named string type with the same text, so
  the wire and saves are unchanged.
- **Open vocabularies (registry names) stay strings as identities:**
  part kinds, component kinds, site kinds, event, effect, objective
  and action kinds. A closed Go enum of part kinds would undo v0.5.2
  before it starts. What changes is that code stops switching on their
  names where a resolved property already exists: object storage is
  recognised by its component's profile (no processor), not by its
  name, where every object-storage component has that profile; where
  one does not, the comparison stays and is reported for v0.5.2.

## 10. One implementation each

- **The JSON-Schema builder:** one package, `internal/jsonschema` (the
  ordered object, descriptions, the reflection walker, the
  field-driven closed object), with options for what differs today
  (an empty `required` written as `[]` or `null`, fields marked `-`
  skipped, optional fields, extra keys before or after
  `additionalProperties`), so every generated schema stays byte for
  byte what it is. The notice kinds' alternatives are built from a list
  the caller passes.
- **Canonical value texts:** money, duration, instant and decimal
  written by one function each in `registry`, used by `scenario`,
  `view` and `sim`. Texts that differ on purpose (the hardware
  catalogue's durations, a parameter's seconds) stay separate and say
  why.
- **Time:** one package for the clock's constants (seconds per minute,
  hour, day, year), the conversion between ticks and instants, and the
  next UTC midnight; the daily-checkpoint stride written once and used
  by the author's game and the live game. It is a simulation package
  under the determinism rules.
- **Notice kinds:** each declared once with its fields; the
  simulation's list, the registry's documentation and the view's field
  lists derive from it or are checked against it by a test.
- **Smaller:** the billing batch's entry-kind classification written
  once.

## 11. The UI

- **Copies:** seconds split into days, hours and minutes; a site's
  label; a box's label and its lookup by id; acknowledging an alert and
  the "acknowledged" test: one helper each, used everywhere.
- **`durability.ts`** (1,371 lines) split along its concerns: words and
  formatting, the policy editor's choices and draft, the estimate,
  restores and copies, requests.
- **`BoxTab.vue`** (1,330 lines) split into components along its
  sections (progress, gauges, actions, resize, history, hardware),
  `BoxTab.vue` composing them.
- The UI's golden streams, unit tests and end-to-end tests pass
  unchanged in what they assert; test hooks keep their names.

## 12. Coding rules

The project adopts the owner's coding rules
(`~/.local/share/dev_team/references/coding-rules.md`) as a "Coding
rules" section of `CLAUDE.md`, with this text once the owner approves
it:

> ## Coding rules
>
> The owner's coding rules hold, adapted here. "Soft" means the gate
> names the offender and its excess counts against the ratchet; a
> break is said in the commit. *Checked* rules are figures in `make
> quality`; *reviewed* ones are read at review.
>
> - **Size (checked, soft).** Go: a function at most 200 lines, nesting
>   at most 5 levels, a file at most 600 lines (past 800, a refactor
>   candidate), a type at most 40 methods, a struct at most 20 fields.
>   UI (TypeScript, Vue): a function at most 200 lines, nesting at most
>   5, a file or component at most 600 lines. The figure is the total
>   excess over each limit, so splitting an offender always lowers it.
> - **Dependencies (checked).** The package direction: transports
>   never import `sim`, `save` never imports `session`, `registry`
>   imports no model package; a test (`internal/deps_test.go`) lists
>   the allowed directions, described in `specs/architecture.md`.
> - **Architecture (reviewed).** `specs/architecture.md` describes the
>   code as it is; a change of structure updates it in the same change.
> - **Responsibility (reviewed).** One package, one sentence. No god
>   object: a type's methods grouped by responsibility, three or more
>   groups of four or more are separate types. A feature's state lives
>   with the feature. Interfaces are defined by their consumer.
> - **Kinds (reviewed).** A closed vocabulary is a named type with
>   constants; a registry name is an identity, resolved once to its
>   entry, never switched on in several places. A switch of five or
>   more cases each delegating is a registry. The UI renders a kind
>   from what the server says about it.
> - **Duplication (reviewed; `dupl` and `jscpd` checked).** One
>   implementation per rule, format and conversion.
> - **Errors (reviewed).** Fail loud; no silent default. No untyped
>   values outside a serialization boundary.
> - **Tests (reviewed).** Every feature has its working-path test; a bug
>   is a failing test before its fix; new tests drive code through its
>   surface.

The checked figures join `quality-report.json`; their first values are
the current offenders, the baseline they may only shrink from. At the
release's start the quality baseline, which still records v0.3's
figures, is moved to `main`'s figures as v0.5.0 left them, with the
new figures added: from then on the ratchet measures this release
against where it starts.

## 13. Seams kept for v0.5.2 to v0.5.4

Since renumbered (spec D573, D574): v0.5.2 is now v0.7.2, v0.5.3 v0.7.1, v0.5.4 v0.6.1.
The number v0.5.2 now names the engine reorganized (spec D577), which
takes the v0.5.4 item's flow seams and durability's ports; in this
document "v0.5.2" still means expandability.

- **v0.5.2:** one resolution point per kind at build time (part kinds
  when the hardware is built, components when the boxes are); the
  resolved entry kept on the part or box; no new switch on a kind's
  name; the hardware kinds' behaviour table kept a table.
- **v0.5.3:** every read of a box's site through one accessor; every
  structure derived from the placement (orders, indexes, callers,
  arrays, owned hardware) a function of it, recomputed by one
  coordinator path (the one transfers already use to lay the flow out
  again); new placement state an optional section appended last.
- **v0.5.4:** every writer into the flow's input through the flow
  plan's slots; the per-tick fill of the flow's boxes kept apart from
  the layout, so the flow's input can later split into a layout checked
  once and per-tick values.

## 14. Existing code at risk

Grounded by reading the code at `main` 82aebd5 and the review's notes
(the engine, the capacity to expand, the UI). What a step could
silently change, and what catches it:

1. A moved section decoded wrongly: the snapshot sweep (section 4,
   item 2); the golden replays alone miss it.
2. The order of side effects within a tick (notices, random draws, a
   box's change of state): the golden replays for what their cases
   exercise, the same-tick test for the queue; features no case
   reaches are not covered, so cross-subsystem effects stay on the
   coordinator in today's order.
3. A subsystem copied by value, its writes lost: pointer receivers
   only; review.
4. The order of floating-point sums, if loops are split or merged:
   golden replays where exercised; loops are moved, not restructured.
5. A typed constant written as a number on the wire: the golden
   replays, the reports and the schemas' diff.
6. Interface calls in the hot loops: the bench.

The tests' ~900 reads of private fields (the boxes, durability, the
segments, the hardware) are the cost driver of the split; they move
mechanically (section 7.4).

## 15. Definition of done

1. `sim.Game` composes the seven subsystems of section 7.1, each a
   type with its own methods and no pointer to the game (or durability
   left embedded and recorded as debt, per section 7.2).
2. One route per action, decided in `registry`; the queued action a
   tagged union.
3. The queue's entry kinds explicit; the same-tick test passes before
   and after.
4. The closed vocabularies of section 9 typed; object storage
   recognised by its profile where every such component has one.
5. One schema builder, one canonical text per value type, one time
   package, the checkpoint stride once, each notice kind declared once.
6. The UI's copies of section 11 gone; `durability.ts` and
   `BoxTab.vue` split.
7. The alerts listing reads in the request's view: a test with a site
   box out of reach shows no player value and an omniscient one.
8. A panic in one live game leaves the server and the other games
   running (a test with an injected panic); a validator run's panic is
   a finding; a handler's panic a 500.
9. A Boolean parameter passes through the view; the every-type test
   passes.
10. Every check of section 4 passes at the release gate, on the merged
    code.
11. `CLAUDE.md` has its "Coding rules" section; the checked figures are
    in the quality gate, and the release ends with every size figure at
    or below its starting value and the game object's excess methods
    down by at least half.
12. The architecture document of section 17 exists, short and current,
    and a check of each of its statements against the merged code
    found none false.
13. The engine reports 0.5.1; release notes written.

## 16. Deferred and open

- The tests' reads of private fields are moved, not rewritten through
  the public surface: later, opportunistically.
- If durability stays embedded (section 7.2), its ports are designed
  before v0.5.3, which needs it.
- The map's layout and `MapView` splits move to v0.5.3; the map's
  re-render to v0.5.4.
- No new declared intent is expected: ATD holds business intent only
  in this project, and v0.5.1 changes no business rule except the
  alerts fix, which an existing rule already states. The existing
  architecture atoms that list the packages, the determinism rules'
  sets and the simulation's files are revised where this release
  changes what they list. The wave preflights confirm it per wave.

## 17. The architecture document (owner's ruling)

v0.5.1 ends by issuing a **short architecture document**,
`specs/architecture.md`, that stays in the spec tree as the standing
reference for future work: every build plan from v0.5.2 on starts
from it, each chunk cites the sections it touches, and a chunk that
changes the structure updates it in the same change (the spec
process, in `specs/README.md`).

- **Short:** a reader gets the shape in one sitting; about 150 to 250
  lines, detail left to the code and the spec.
- **Current state only:** no history and no decision log; where a
  rule has a reason, it cites the decision by its identifier.
- **Written from the code as built,** at the release's end, not
  assumed from this document: every statement checked against the
  merged code at the release gate.
- **Its sections,** fixed now so the build plan's chunks can name the
  one their work lands in:
  1. The shape: one binary; simulation, presentation and transport
     layers; what each may compute.
  2. Packages and their dependency direction, and the test that holds
     it.
  3. The game: the coordinator and its subsystems, one subsection
     each, in this order: 3.1 the boxes, 3.2 the site hardware, 3.3
     durability, 3.4 the market, 3.5 the books, 3.6 the flow plan, 3.7
     monitoring; for each, what it owns and the ports it is handed.
  4. The tick and the queue: the phase order, the queue's classes and
     entry kinds.
  5. Actions: the route, from the registry to the subsystem.
  6. State: the encoding, its ordered optional sections, snapshots.
  7. Extension points: the registries, where a kind is resolved, the
     seams for moving boxes and the flow's cost (section 13).
  8. Coding rules: a pointer to `CLAUDE.md`.
- The repository and tooling facts of the earlier draft that held this
  name (layout, one binary, dependencies, branches, build, the
  development environment, the game image) stay in
  `specs/repository-and-build.md`, which the architecture document
  points to.
