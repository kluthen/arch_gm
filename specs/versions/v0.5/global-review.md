# arch_gm — global review at the end of v0.5

Date: 2026-12-15. Snapshot: `main` at 7bf43ef (all six waves of v0.5
merged), read before the release gate's merge. Asked by the owner:
"code quality, adherence to objectives, capacity to expand (more
hardware, more setup, etc)". A report, not fixes: nothing below has
been changed in the code, except where it says an issue was filed.

Method: four independent read-only reviews (the engine's code, the
capacity to expand, adherence to the objectives, the web UI), each
citing the code. The driver re-checked every bug claimed against the
code before keeping it here. The reviewers' full notes, with every
path:line, are kept beside this page as `global-review-notes/`.

## The verdict, in five lines

1. **The foundations hold.** Determinism, one engine in one binary, a
   UI that holds no game rule, a strict versioned scenario contract,
   an author path (game master, validator, playtester) that works:
   these are kept by construction and by tests, not by good intent.
2. **What is missing is proof that the game teaches.** No person has
   played it yet; the AI playtester is told the lessons before it
   plays; most of v0.5's lessons are in no scenario; the game never
   explains afterwards why things happened.
3. **The code is clean at the line level and crowded at the structure
   level.** Each version was added on top of the last: one game object
   with 673 methods, kind names switched on in a dozen places, a UI
   store that must be told by hand which events stale which screens.
4. **Adding content is cheap; adding structure is not.** A new hardware
   model is one data file. A new part kind is about 12 places in code;
   a box added or moved during a game is impossible today, and v0.8
   (modules) and v0.9 (instances) both need it.
5. **The per-tick cost has little room left.** The busiest legal
   scenario costs 75.6 µs of its 100 µs budget, nearly all of it in the
   flow; v0.9's instances would multiply it unless the flow learns to
   treat a group of instances as one node.

## 1. Adherence to the objectives

**Achieved.**
- Determinism, held by rule and by test: two playtest games of
  two-time-zones match tick for tick; golden replays; a static test of
  the determinism rules.
- One binary with the UI embedded; the UI only displays the player's
  view (one small exception: `courierArrived`, `web/src/durability.ts:123`).
- The player sees what sensors grant and no more, with one leak (bug 1
  below).
- Eight scenarios, each validated and playtested; four playtests show
  a lesson learnt through its consequences: big-deal (cash flow),
  coworking-space (the landlord's network), power-cut (the UPS),
  api-gateway (how late a loss is noticed).
- Every version met its performance budget.

**Where it falls short, ranked.**

1. **No evidence that a person learns.** v0.2's G10 (a first-time
   player) has been open since 2026-12-09. The playtester plays the
   command line, never the browser, and its skill hands it the advice
   the game is meant to teach (`.claude/skills/playtest/SKILL.md:36-52`:
   set a no-data alert on every box; test a copy before you need it).
   Its verdict is "viable", not "taught". *Proposal:* two or three real
   players before v0.6's spec; per scenario, one "naive game" played
   without the advice, whose loss is expected and read.
2. **The game never says why.** `domain_what_the_player_learns`
   (STABLE) promises the hidden cause explained after the game; the
   post-mortem is deferred to v1.0, and playtests keep writing "could
   not see why the box crashed". *Proposal:* a small debrief in v0.6,
   computed by the engine from what it already records (timeline,
   causes, customers lost per incident).
3. **v0.5's lessons are mostly not in a scenario.** Of its seven
   lessons the reference scenario teaches about one and a half (RPO and
   RTO). The gateway as a single point of failure is never felt (no
   event on the map, by the brief's choice); a restore test is
   impossible there (the only test box has 50 GB for a 150 GB ledger);
   "replication is not a backup" cannot be taught before v0.9 brings
   replicas. *Proposal:* two small scenarios (the gateway down; a
   backup that silently stopped), a validator warning when a data set
   has no box it can be tested on, and the replication lesson moved to
   v0.9 in the roadmap.
4. **An announced data loss neither slows the game nor wakes `wait`**
   (`internal/live/wait.go:120-138`). The playtester lost its blind game
   by learning of the loss six hours late. *Proposal:* the owner rules
   that a critical loss notice drops to x1 and wakes the wait, as an
   offer already does (D219).
5. **The scenarios are easy.** Seven of eight were won on the first
   blind try; launch-week with no alert at all. *Proposal:* every brief
   names a naive line that must lose and an over-cautious line that must
   cost, as api-gateway's brief already does, and the playtest checks
   both.
6. **The owner's backlog.** v0.2, v0.3 and v0.4 are "built, not
   released"; their review registers hold 56, 53 and 58 open rows; v0.5
   adds its end-review lists and eleven held atom texts. 546 decisions
   in nine days, accepted by silence, means the review no longer checks
   anything. *Proposal:* the owner rules on about twenty items (those
   costly to undo, or that change what the player sees or learns),
   accepts the rest in one dated ruling, and declares v0.2–v0.4
   released.
7. **The intent record has drifted in places.**
   `req_segments_and_journeys` (STABLE, in the contract) still says 12
   journeys per segment; the code caps 6 (`internal/scenario/types.go:217`,
   D546) — one of the held atom texts. `rule_untested_copy_is_slower` is
   built (`internal/sim/estimate.go:36-41`) without its link tag. v0.5's
   lessons have no domain atom. Overall 608 atoms (367 STABLE, 88
   REVIEW, 153 DRAFT), 89 % linked.
8. **Scope.** Each version kept to its theme, with two exceptions: v0.5
   doubled (more boxes joined it, D415) and its "more boxes" half has no
   scenario; and the VPS deployment is public while ISS-004 (anyone can
   drive or delete any game) is open, though the roadmap says no hosting
   before v1.0. *Proposal:* basic authentication in front of the VPS, or
   take it down.
9. **Process against outcome.** About 9.7 MB of prose against 5.2 MB of
   code and tests; v0.4 cost $303 and v0.5 $235 to build, about half of
   each wave spent on specifying and recording (63 % outside the chunks
   in wave 6), while a playtest — the cheapest evidence on the actual
   goal — costs $0.40–$1.60. *Proposal:* cap the design and ruling
   rounds per wave; spend on playtests and a human session; make
   "lessons met in play" a release-gate item.

## 2. Code quality

### The engine (Go, 62k lines + 47k lines of tests)

**Good.** `go vet` clean; the quality gate held through about 13k added
lines (functions over complexity 15: exactly the v0.3 baseline, 51);
functions average 14 lines; the transports never import the simulation;
`flow` is a pure package at 96 % coverage; every input is bounded,
files are written atomically, JSON is read strictly; a player's action
is checked against the listing itself, so what is offered and what is
accepted cannot disagree; 252 of 265 files carry spec links; 952 tests,
30 golden replays, 3 fuzz targets.

**To fix, ranked.**
1. **A panic in one game stops the whole server** (high). 116 `panic`
   calls, no `recover` anywhere; live games run in goroutines
   (`internal/live/driver.go:216`), so one broken invariant in one game
   exits the server and every game loses its progress since its last
   daily checkpoint. One path a valid scenario can reach: money
   overflow within the registry's bounds (`ledger/journal.go:57`).
   *Fix, half a day:* recover in the live loop, the validator's workers
   and the HTTP layer, and turn input-reachable panics into the game's
   error.
2. **The per-tick cost** (high for v0.8–v0.9). `flow.Run` re-checks its
   whole unchanging input every tick (`internal/flow/flow.go:424-469`);
   the call-tree marks are recomputed over every pair of steps
   (`tree.go:37`, `:82`); box figures are copied into every class
   (`flow.go:303-359`). *Fix, 2–4 days after a profile:* likely 1.5–2×.
   The spec's macro-step trigger is read on the reference scenarios
   only, so it never fires on the cap scenario, whose 14-day validation
   already takes over five minutes; have spec-writer revisit it before
   v0.8 sets its caps.
3. **One game object holds everything** (medium). `sim.Game`
   (`internal/sim/state.go:310`): about 65 fields and 673 methods over 47
   flat files; durability alone is 5.6k lines of it. Tests reach into
   its private fields 906 times, which will make any split costly.
   *Fix, incremental (3–5 days):* split by subsystem, durability first.
4. **The same routing decided in four places** (medium). Whether an
   action targets a box, an offer, a policy or hardware is a chain of
   type checks repeated in `sim/boxes.go:179-258`, `avail.go:244-333`,
   `session/act.go` and the scenario's semantics. *Fix, 1–2 days:* one
   route value on the registry's action.
5. **Copies.** The JSON-Schema builder is copied in five packages and
   has already drifted (one `internal/jsonschema`, about 700 lines
   saved, 1 day); money and duration formatting copied between `view`
   and `scenario`; time constants defined six times; the daily-checkpoint
   stepping written twice.
6. **Smaller:** object storage recognised by its kind name in two
   places and by its profile elsewhere; `registry` imports `customers`,
   against `specs/architecture.md`; branches kept only to keep v0.1 and
   v0.4 outputs byte-identical, which D302 (saves disposable until v1.0)
   no longer requires; no fuzzing of snapshot decoding, `flow.Run` or
   `session.Act`; snapshot-and-resume tested per feature rather than
   across the 30 golden cases (half a day to sweep them all).

### The web UI (Vue + TypeScript, 31.7k lines)

**Good.** Strict TypeScript with no `any`; design tokens enforced by
the build (no colour literal); exemplary "no data" handling in gauges
and history; golden streams prove the store ends identical after a cut
and re-read (30 cases); stable test hooks; 49 automated accessibility
scans on two browsers; Vue the only runtime dependency.

**To fix, ranked.**
1. **The map re-renders whole sixty times a second** while the dots
   move (`web/src/components/map/MapView.vue:751-757`): the animation
   phase is read by the map's own template. *Fix, small:* give it to
   the dot layer only, or animate in CSS.
2. **Which notices stale which screens is a hand-kept list** in the
   store (`web/src/stores/game.ts:158-224`, four lists, 37 kinds, plus
   special cases). A kind forgotten leaves a screen stale with no test
   failing. *Fix, needs a spec call before v0.8:* revision counters from
   the server, as `hardware_rev` already does.
3. **Files grown by accretion:** `durability.ts` (1,371 lines: store
   mutation, selectors, wording, formatting, the policy form, network
   calls); `BoxTab.vue` 738 → 1,330 lines over two versions;
   `layout.ts` 343 → 1,407; `MapView.vue` 540 → 1,120. *Fix:* split
   along concerns.
4. **The UI sorts observables by the shape of their names**
   (`web/src/condition.ts:115-155`) and already misfiles v0.5's
   `<box>.disk` under "Other" with a raw name. *Stopgap small; proper
   fix:* observable metadata from the server.
5. **The policy editor's defaults live in the client**
   (`durability.ts:601-697`: 14 days, 7 d, 1 d, 02:00), against
   `rule_ui_holds_no_rule`; either the listing supplies them or the
   atom admits the exception.
6. **Copies:** seconds split into days/hours/minutes three times,
   `siteLabel` five times, acknowledging an alert written five times
   and already behaving differently, 24 linear box look-ups.
7. **Absent values shown as figures:** a missing price reads $0.00
   (`ShopSection.vue:144`), a missing lead time "under 1 min".
8. **The quality baseline still records v0.3** (`quality-baseline.json`,
   2026-12-11): the ratchet has recorded nothing of v0.4 or v0.5.
   Moving it is the owner's call.

## 3. Capacity to expand

**More hardware.**
- A new model of an existing kind (a bigger disk, another UPS): one
  file in `hardware/`, then `make generate`. No code. ✔
- A new part kind (a GPU, a tape library, a load-balancer appliance):
  about 12 places for a site part, 15–16 for a box part — the registry
  entry plus switches on the kind's name in the checks, the simulation
  (10 files), the view, the schema and five UI components. Box parts
  are each a named field of the scenario format; site parts are a
  generic list.
- A new kind of site: `SiteKind` has a single trait (`OwnsNetwork`,
  `internal/registry/engine.go:341`); a colocation is about 10 places.
  A cloud region is not a site today: "no site" means the cloud.

**More setups (topology).** The hardest limit: the layout, the call
classes, the sensors and the observables are all fixed once from the
scenario (`internal/sim/layout_index.go:20-58`, `observables.go:190-240`),
and no action adds or moves a box. v0.8 (the player places modules on
machines) and v0.9 (instances) both need the topology to change during a
game. Also fixed: one queue per box with no notion of a group of
instances, caps per dimension, one implicit cloud region.

**More scale.** The cost per tick grows with the number of call classes
(journeys × steps), about 50 ns each. Instances as plain boxes would
multiply the classes along each path: milliseconds a tick. The design
answer is an *instance group* computed once as one flow node (traffic
split over the instances that are up), with per-instance state kept
only for health; a cap on total classes instead of one per dimension;
the macro-step (running the flow less often when nothing changes);
deterministic `Log`/`Pow` for caches (`detmath` has only `Exp`).

**Formats.** The scenario decoder already dispatches on a version list,
so format 2 (planned at v0.8, D501) can be an upgrader that rewrites a
format-1 file before one decoder runs — the moment to fold box parts
into a generic parts list. `specs/extension-points.md` still says format
1 holds through v1.0: stale. Saves are fine until v1.0; after it, stored
online games must replay under newer engines — the hardest
compatibility problem ahead, worth a plan before v1.0.

**The UI.** The map lays out a generic architecture, so v0.8's logical
view can reuse it; but the map has no zoom, and v0.9's instances need a
grouped node or the columns grow too tall. Kind lists are hard-coded in
four to six components (bug 2 below is one result).

**Hosting and online play.** One goroutine per game, saves in a local
folder, one player per game, no access control (ISS-004). Because games
replay deterministically, a game can move between servers, so sharding by
game is straightforward later. Missing for online: accounts, quotas, a
database, and replay across engine versions.

**Content pipeline.** Generated references keep authoring cheap, but the
game master's `catalog.md` grew from 24 KB to 136 KB in six days: split
it per registry. The `--hardware` flag is threaded through 13 command-line
places; make it one "content library" before v0.7 adds event and
competitor libraries.

**Well prepared already:** registries whose docs generate the references;
hardware models as data; components driven by a resource profile; typed
targets; backups keyed by the data rather than the box; random streams
keyed by name; state sections present only when used; a generic map
layout input; the API schema generated from the code; deterministic
replay from snapshots.

## 4. Bugs found (each checked against the code; issues filed)

1. **The alerts listing shows values the player's sensors should hide.**
   `GET .../alerts` (player view) builds its observables in the
   omniscient view (`internal/httpapi/documents.go:295-313`), so its
   "Observed" column reads `OmniscientValue`, which skips the masks for
   an unreachable site box or site sensor (`internal/sim/observables.go:367-382`).
   A player can tell "unreachable" from "down" through it — what v0.4
   says cannot be done from afar. Since v0.4; no test covers it.
2. **Removable disks and NAS enclosures cannot be ordered in the
   browser.** The shop lists five kinds by hand
   (`web/src/components/rail/ShopSection.vue:66`: disk, psu, switch, ups,
   isp_line) and is the UI's only ordering path; the command line can
   order them. The site design never placed them in the shop: a design
   gap for ux-writer.
3. **A Boolean parameter on an objective or an offer effect would crash
   the state view.** `paramValue` (`internal/view/view.go:1085-1140`) has no
   case for `registry.Boolean` and panics; Boolean parameters exist on
   actions and events today, none yet where `paramValue` reads. Latent.
4. **A panic stops the server** (above, engine 1).

## 5. Suggested order

**Before v0.6's spec (days, not waves):** fix bugs 1, 3 and 4; basic
authentication on the VPS; a design call on bug 2; the owner's triage of
the backlog (about twenty rulings, the rest accepted, v0.2–v0.4
released); the `wait` ruling; two or three human players; the map's
re-render; profile and trim the flow's per-tick waste.

**In v0.6:** the debrief; per-box sensors (bought and installed), on the
per-box figures the flow already computes; the view supplying kinds'
groups, labels and order to the UI; the store's revision counters;
split `durability` (engine and UI) and start splitting `sim.Game`.

**Before v0.8's spec:** the topology changeable during a game, as a
proper simulation operation keyed by ids; format 2 with its upgrader and
generic parts; the content-library bundle; the caps and macro-step
trigger revisited.

**Before v0.9:** instance groups as one flow node; a cap on total
classes; deterministic `Log`/`Pow`.
