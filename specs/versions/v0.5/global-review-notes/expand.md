# arch_gm global review, v0.5 end — part B: capacity to expand

Snapshot: /home/bastien/work/arch_gm-wt/review (detached 7bf43ef). Read-only review; no make,
no tests, no bench run. Paths below are relative to the snapshot.

---

## 0. Verdict in one paragraph

The *content* side is well prepared: 16 typed registries with docs that generate the GM's
catalogue, the schemas and the player reference; hardware models are pure data; components are
profile-driven; RNG streams are keyed by string; state-hash sections are present only when used.
Adding an event kind, an action, an objective, a trait model or a hardware *model* is cheap.
What will hurt is *structure*: the topology (boxes, layout, class index, observables, sensors)
is built once from the scenario and never changes at runtime; sensors are global; box-installed
part kinds are named fields of the format; the UI hard-codes kind lists; the flow costs ~50 ns
per class per tick with no instance aggregation and no macro-step. v0.6 needs sensors reworked
(medium); v0.8 is the real wall (runtime-mutable topology + format 2); v0.9 needs instance
groups in the flow or it will blow the budget.

---

## 1. Adding hardware

### (a) A new model of an existing kind — data only, zero code

- One file `hardware/<id>.yaml` (13 today, e.g. `hardware/ups-1500va.yaml`), checked against its
  kind's parameter spec (`internal/hardware/check.go`), then `make generate` rewrites
  `.claude/skills/hardware-catalogue/models.md`. The game master does it alone (agent brief,
  `.claude/agents/game-master.md`). Genuinely data-driven.

### (b) A new part kind (GPU, LB appliance, tape library)

Half data-driven, half scattered. The registry entry carries parameters, installation place and
count, terms and docs (`internal/content/part_kinds.go:50-186`, `registry.Installation`
`internal/registry/engine.go:393-418`), and that drives the GM catalogue, kinds.md and model
checking. But **behaviour and presentation are switches on the kind's name**:

| Layer | Place to change | Evidence |
|---|---|---|
| registry entry | `internal/content/part_kinds.go` | one entry per kind |
| typed model | `internal/hardware/model.go:47-55` (one pointer field per kind: Disk, Line, Switch, UPS, Support, Removable, Enclosure) | |
| model check | `internal/hardware/check.go:182-197` `switch entry.Name` | 7 cases |
| scenario decode (box kinds only) | `internal/scenario/hardware.go:165-175, 213, 483` (a named param + field per kind: `psus`, `enclosure`, `removable_disks`, `support`) | site kinds use the generic `parts` list instead |
| scenario JSON schema (box kinds) | `internal/scenario/schema.go:427-431` | |
| canonical JSON (box kinds) | `internal/scenario/canonical.go:633` | |
| semantics | `internal/scenario/hardware_semantics.go:48-51,172,456,522` (`networkKinds`, `lineKind`) | |
| validator lesson checks | `internal/validate/hardware.go:26-28` | |
| sim behaviour | `kind*` constants used in 10 sim files: hardware.go (15 uses), tickets.go (8), validator_reads.go (5), reach.go (4), power.go (3), couriers, estimate, transfers (2 each), orders, restore | inherent: a kind *is* behaviour |
| player view | `internal/view/hardware.go:91-99` (KindFields union) and `:619-634` (switch) | |
| API field docs | `internal/httpapi/schema.go:405-411` (hand-written description per field; 730 entries) | |
| UI | `web/src/partRow.ts:49-55, 96-102, 232-244`; `components/rail/SiteTab.vue:252-281`; `components/rail/ShopSection.vue:66`; `components/map/SiteFrame.vue:39`; `messages.ts:429, 1338-1344`; `glossary.json` | hard-coded lists |
| generated | catalog.md, kinds.md, models.md, 2 schemas, `types.gen.ts` | `make generate` |
| content | a hardware model yaml, `tuning-hardware.md`, a golden case | |

Count: **site-installed kind ≈ 11-12 code places across ~9 Go files + 5 web files; box-installed
kind ≈ 15-16 (adds decode, schema, canonical, box struct)**, plus generated files and docs.
The box-installed path is the costly one, because the format names each box part kind as its own
field while sites use a generic `parts` list.

**Probable live gap (verify):** the UI shop groups only `["disk","psu","switch","ups","isp_line"]`
(`ShopSection.vue:66`, `more` filtered by the same list at :76-78) and is the UI's only
`order_part` path (`SiteTab.vue:451`), while MS v0.5 (`specs/versions/v0.5/master-spec.md:1366`)
says "v0.4's hardware actions buy disks, removable disks and a NAS". Removable disks and
enclosures look unorderable from the UI. A new kind would vanish the same way, silently.

### (c) A new site kind

- `SiteKind` has a single trait, `OwnsNetwork()` (`internal/registry/engine.go:341-344`); the two
  entries are `office` and `shared` (`internal/content/site_kinds.go`). A kind that only flips
  that bit is one entry. A **colocation** needs new traits (power is the provider's, remote hands
  billed by time, landlord-like supplier for network): SiteKind interface, content entry, sim
  `power.go:52-56` (`upsFeedsGear`), `reach.go`, `tickets.go` (landlord supplier), scenario
  `hardware.go:309` and `hardware_semantics.go:437`, view `Site` (`view/hardware.go:29-42`), web
  `SiteFrame.vue`, `SiteTab.vue`, messages, glossary: **~10 places**. Remote hands and contractor
  costs already exist as site fields (`scenario/hardware.go:68-71`) — good.
- A **cloud region** is not a site kind today: "no site" *is* the cloud (schema doc
  `scenario/schema.go:428`, layout's "cloud frame" `web/src/components/map/layout.ts:19-24`), and
  `region_outage` targets `TargetNone`, "the cloud region" (`content/data_loss_events.go:96-106`).
  v0.11/v0.12 need regions with ids: structural, not an entry.

---

## 2. More setups / topology toward v0.8, v0.9, v0.12

### What stretches well
- Call trees over any map, back edges with previous-tick values (`flow/flow.go:73-88`,
  `flow/tree.go:63-78`): the precedent for v0.9 retries "as next-tick load".
- Workloads with a driver registry (`content/workload_drivers.go`): v0.8's module workloads exist.
- Targets are typed (`registry/engine.go:559-575`: box, segment, part, site, data, backup):
  `TargetModule` is additive. Backups are keyed by data, not box (D407) — right.
- Components are profile-driven (`registry/engine.go:667-688`): new box kinds that combine
  existing resources are one entry. Few hard-coded component names: `sim/observables.go:208`,
  `view/lanes.go:181`, `validate/ablation.go:56`.

### What is hard-coded and will need opening (worst first)
1. **The topology is fixed at game start.** `newLayout` is "decided from the scenario alone"
   (`sim/layout_index.go:20-58`); boxes, flow input, class index (`layout_index.go:181-188`),
   sensors (`sim/state.go:542-557`) and the observables list (`sim/observables.go:190-240`) are all
   built once. No action adds or moves a box. v0.8's player-edited placement (moving a module,
   splitting a deployable unit) and v0.9's instances/autoscaling both need **re-layout at
   runtime**: recompute order, back edges, class index, observables, state sections, keyed by id.
   This is the most expensive decision to undo and should be designed in v0.8's spec, not
   discovered in a chunk.
2. **Box = module.** A class names `Box int` (`flow/flow.go:73`); journeys name boxes in steps.
   v0.8's indirection (step → module → placement → machine) fits cleanly *if* resolved at layout
   time into `Class.Box` — but that only works with (1).
3. **One FIFO queue per box with an arrival-weighted mean CPU** (`flow/flow.go:286-296`,
   `rule_one_queue_per_box`, `rule_flow_reduces_to_single_class`): fine for noisy neighbours (v0.8
   wants exactly this), but per-instance queues + load balancing (v0.9) and connection pools need
   a routing stage between a caller and a *group* of queues, which the flow has no notion of.
4. **Per-dimension caps** (`scenario/types.go:212-221`: 64 boxes, 16 segments, 6 journeys/segment,
   12 steps, 32 workloads) — the real cost driver is total classes (see §3).
5. **One implicit cloud region; travel "from anywhere"** (`scenario/hardware.go:91-95`), lines
   without properties beyond the switch/ISP rates: v0.12's latency per line and partitions need
   line state; regions need ids (see 1c).
6. **One tick = one second, flow every tick** (`sim/clock.go:75-78`, `sim/tick.go:438-510`); the
   macro-step is specified but unbuilt, its trigger read on reference scenarios only (MS v0.5 §26).
7. Smaller: one player per game (lease, `live/lease.go`, `rule_one_player_per_game`); one currency
   as a label (`money/currency.go`) — neither blocks before v1.x online.

### Decisions that will hurt most
- "Layout decided from the scenario alone" (above).
- Box hardware part kinds as named format fields (§1b).
- The `Format versions` paragraph of `specs/extension-points.md` still says the scenario format
  "should stay at version 1 through v1.0; a version 2 would signal that one of these plug points
  was wrong", contradicting the v0.8 row (D501: format 2). Stale text; fix it.

---

## 3. Scale headroom

### Complexity of one tick of the flow
- `flow.Run` (`flow/flow.go:181-233`): per box `cpuStage`+`ioStage`+`lostStage` over its classes
  via the class index, one Erlang-C per box, O(vCPUs) (`flow/erlang.go:16-25`); per journey
  `markTree` and `holdTimes`, each **O(K²)** in steps (`flow/tree.go:46-56`, `:82-93`: scan every
  later class for children); `memoryStage` per box; two `Exp` per journey; plus `checkInput`
  **re-validating the whole input every tick** (`flow/flow.go:186`, `:425-460`).
- Around it, `sim.flowPhase` (`sim/tick.go:438-510`) rebuilds every `flow.Box`, every journey's
  demand, workload arrivals, back edges, gates, the minute integrals.
- Overall ≈ O(B·c + Σ_j K_j²) — in practice linear in classes = Σ (journeys + workloads + running
  push copies) × steps. Measured: cap scenario 16×6×12 + 32×12 ≈ 1,536 classes → 78.1 µs/tick
  ("flow 77,433" ns of 78,110, `specs/versions/v0.5/wave-log.md:1955-1956`): **≈ 50 ns per class
  per tick**. At the old targets (12 journeys, 16 steps) it was 228 µs (wave-log:1806).
- Wall-clock: 14 days at caps validated in 5 min 24 s (wave-log:1800-1802). A 1-year cap
  scenario ≈ 31.5 M ticks × 78 µs ≈ 41 min per run, over the 10-minute macro-step trigger in
  `docs/req_performance_budget.atom.md:34`, which is read only on reference scenarios.
- Live: x10,000 at the cap = 0.78 core per game; reference (1.8 µs) = 1.8 % of a core.

### What v0.9's "more instances" does to it
If an instance is a box and a load balancer duplicates every class behind it per instance, classes
multiply by the instance counts *along the path* (N app instances each calling M replicas → N×M
classes per journey step pair). With 10 instances on two tiers the cap scenario's ~1,500 classes
become tens of thousands: milliseconds per tick, two orders of magnitude over budget.

### Design changes that buy headroom (most value first)
1. **Instance groups as one flow node** (v0.9 design, ~1 wave): N identical servers behind a
   balancer are symmetric — compute one queue with λ/N_up and multiply, keeping per-instance
   *state* (up/down/restarting/warm cache) only to count N_up or to split a few distinct states.
   Classes stay ∝ steps, not instances. Decide this before v0.9's spec fixes "per-instance queues".
2. **A class budget instead of per-dimension caps** (small): refuse Σ classes over ~1,500
   (`scenario/semantics.go:1006-1019` today checks each dimension). A one-segment, 20-step tree is
   cheap but refused; 16×6×12 is the expensive one and allowed.
3. **Coarse flow cadence / macro-step** (medium): inputs drift only with A(t) between events;
   run the flow every n ticks when no box state, backlog or action changed, holding outputs —
   10× on long validations. Already specified (time-model §4.5), never built.
4. **Cheap constant factors** (small, ~10-30 %): validate the flow input's shape once at layout and
   only finiteness per tick; give `tree.go` child lists so `markTree`/`holdTimes` are O(K).
5. **detmath has only `Exp`** (`internal/detmath/exp.go:51`): cache hit ratios (Che), any
   lognormal/Weibull latency need a deterministic `Log`/`Pow` before v0.9 (small, but on the
   critical path of determinism).

---

## 4. Formats and compatibility

- **Scenario:** decoder dispatches on a `Versions` list (`scenario/decode.go:153-178`), the
  decode `Input` struct is extensible (`decode.go:31-42`), blocks are optional additions, the
  JSON schema is generated from the registry specs. Easy: new blocks, new kinds, new params.
  Hard: anything renaming the meaning of `box` in a step — hence v0.8's format 2 (D501).
  **Recommendation for format 2:** a Node-level upgrader (format-1 YAML tree → format-2 tree)
  run before the single decoder, so there is one decoder and one canonical form; at that same
  MAJOR, turn the box hardware's named fields into a generic `parts` list (like sites) and make
  "where it runs" a placement. Scope: 8 scenarios + ~226 testdata YAML files + 58 golden saves
  re-recorded. Effort: 1-2 chunks for the upgrader and its tests.
- **Save:** `archgm/save` v1 (`save/document.go:24-48`) = canonical scenario embedded + actions
  (`Target string`, `Params` raw JSON) + daily state-hash checkpoints. Replay-based: robust to
  format additions, but every engine change that moves a hash invalidates saves. Fine until v1.0
  (D302); **after v1.0 online** this becomes the hardest compatibility problem (stored games must
  replay under new engines) — plan engine-pinned replays or snapshot-as-truth before v1.0.
- **API:** v1, grows by addition (`rule_api_grows_by_addition`); schema generated by reflection
  (`httpapi/schema.go:1161-1280`) but each field needs a hand-written description (730 entries,
  `httpapi/schema.go:241, 405-411`), and `KindFields` is a flat union of every kind's optional
  fields (`view/hardware.go:91-99`): grows by addition, but bloats.
- **State hash:** sections present only when used (`specs/topology-and-call-trees.md:495-505`):
  new mechanics leave old hashes alone. Genuinely well prepared.
- `internal/version/version.go:10` still says `EngineVersion = "0.4.0"`: the release gate's item 1
  (as in v0.3/v0.4) is still to do.

---

## 5. The UI (web/src, ~44k lines incl. 12.4k generated types)

- **Map layout** (`components/map/layout.ts`, 1,407 lines): columns by call depth, stacks centred,
  site frames packed in band rows; it reads a generic `Architecture` (segments, thirds, boxes,
  lines, calls; `layout.ts:30-45`) — reusable for v0.8's logical view. It scrolls and drags,
  "never zoomed" (`MapView.vue:13-14`), with a compact form. 64 boxes in ≤ 12 columns means
  tall columns; v0.9 instances must be drawn as one grouped node or the map becomes unreadable.
  No zoom/minimap — needed by v0.12 (regions × sites).
- **Panels:** kind lists hard-coded in `ShopSection.vue:66`, `SiteTab.vue:252-281`,
  `SiteFrame.vue:39` (`GEAR_KINDS`), `partRow.ts:49-55`, `BoxTab.vue:223-232` (metrics
  `cpu|mem|disk`, `object_storage` special-cased). Every new part kind or metric touches 4-6
  components. Recommend the view carry each kind's group, label and order from the registry so
  unknown kinds render generically (small-medium, before v0.6's sensors add metrics).
- **Store** (`stores/game.ts`, 998 lines): frames carry a flat `observables` map
  (`stream/messages.go:85-115`) — linear and fine; a hardware change bumps `hardware_rev` and the
  client re-reads the whole state (`game.ts:278-282`) — fine at 64 boxes, worth watching once
  instances churn.

---

## 6. Operations / hosting

- **Server:** one goroutine per game (`live/game.go:29-160`), saves + daily snapshot written to
  a data directory (`live/store.go:36-58`), reloaded on start; loopback + Host/Origin guards; one
  player per game by lease; `--max-games` only in playtest mode (`cli/serve.go:82-96`). No access
  control on a public server (ISS-004, open, High).
- **Image:** multi-stage, pinned node and golang by digest, static Go binary.
- **Gap to online after v1.0:** (1) accounts and ownership above the HTTP API (ISS-004's fix is
  the first slice: per-game owner token now, accounts later); (2) per-user game quota and a CPU
  governor — at x10,000 a cap-size game eats 0.78 core; (3) persistence in a DB/object store
  instead of the local data dir; (4) horizontal scale by sharding games on id with sticky
  routing — easy *because* games are deterministic and replayable from snapshot (a game can
  move nodes by save+snapshot). (5) save replay across engine versions (§4). Effort: (1)-(2)
  one version's worth; (3)-(4) another.

---

## 7. Content pipeline

- Cheap: a registry entry's `Doc` (summary, teaches, when to use, typical values, player sees)
  generates the GM catalogue, the player reference, kinds.md and schemas (`Makefile:211-240`).
  The GM writes models and scenarios without code; the validator (felt-or-unnoticed ablation,
  parallel runs `validate/validate.go:243-260`) gates.
- Costly and growing: `catalog.md` went 23.9 KB → 136 KB in six days (git history of
  `.claude/skills/scenario-catalog/catalog.md`), one file the GM's skill points into. By v1.0 at
  this rate it is a 400-500 KB context load. Split it per registry (one file each, an index), or
  filter by the scenario's version.
- Hand-written per mechanic: `scenario-writing/SKILL.md` (295 lines), five tuning notes, one
  example per version (`example-v03/04/05.yaml`), the hardware-catalogue template. Each new
  mechanic still needs a human-written tuning section — acceptable, but budget it per version.
- v0.7's event library and competitors follow the hardware catalogue's pattern; the plumbing
  (`--hardware` in 13 CLI places, `Input.Hardware`, `ReadCatalogue`, live driver, validate) should
  become one content-library bundle before a second and third library are added (small).

---

## 8. Ranked: next three versions first

| # | Version | Item | Recommendation | Effort |
|---|---|---|---|---|
| 1 | v0.8 | Topology fixed at start (`sim/layout_index.go:20`, `state.go:542-570`, `observables.go:190`) | Make re-layout a first-class sim operation (topology = scenario + applied architecture actions), keyed by ids; spec it in v0.8's master spec | 1 wave |
| 2 | v0.8 | Format 2 + upgrade path; stale extension-points paragraph | Node-level upgrader before one decoder; fold box parts into a generic `parts` list at the same MAJOR; fix the doc now | 1-2 chunks |
| 3 | v0.6 | Sensors global, `BoxMinute` = Up/Busy/Mem only (`registry/engine.go:995-999`; `sim/state.go:543-556`) | Sensors as installed, bought things per box (like parts), running on a box; grow `BoxMinute` with per-box admitted/rejected/response sums already in `flow.BoxOutput` | 1 wave |
| 4 | v0.6 | UI hard-coded kind/metric lists; shop probably drops removable disks and enclosures | Kinds' group/label/order from the view; check the shop gap now | 2-3 days |
| 5 | v0.7 | Second and third content libraries | One content-library bundle in `scenario.Input` and the CLI | 1 chunk |
| 6 | v0.6-0.7 | `catalog.md` growth | Split per registry | hours |
| 7 | v0.9 | Instances would multiply classes | Instance groups as one flow node; class-budget cap | 1 wave |
| 8 | v0.9+ | No macro-step; year-long cap validation ≈ 41 min/run | Coarse cadence when quiescent; per-tick constant factors | 1 chunk |
| 9 | v0.9 | detmath has only Exp | Deterministic Log/Pow | 1 chunk |
| 10 | v0.11-0.12 | One implicit cloud region; SiteKind one bit | Regions as sites with ids; SiteKind traits | part of those versions |
| 11 | v1.x | Saves replay-only; ISS-004 | Engine-pinned replay or snapshot-as-truth; accounts, quotas, sharding | 2 versions |

## 9. Genuinely well prepared
- 16 registries (`registry/registry.go:204-219`) with docs → generated catalogue, reference, schemas.
- Hardware models as data, checked against kind specs; the GM adds them alone.
- Profile-driven components; typed targets; data-keyed backups (D407).
- RNG streams keyed by string (`internal/rng`): new streams shift nothing.
- State-hash sections only when used; golden replays as a cheap no-change proof.
- Flow linear in classes with a per-box class index; back edges as next-tick values.
- Generic map layout input; extensible decode `Input`; version list in the decoder; API schema by
  reflection.
- Deterministic replay + snapshots: the best possible base for moving games between servers online.
