# Decisions log

Append-only. Look an entry up by its ID; never read the log whole. New
numbers come from `doc-ids next spec D`. Every entry up to D40 was taken
on 2026-12-07 under the owner's delegation (D2); the owner's rulings of
2026-12-08 are in [versions/v0.1/review.md](versions/v0.1/review.md) §6,
and D41–D54 apply them. An entry replaced or revised later says so in a
closing note; the newer entry wins. Since D41, "Now in" points at the
[v0.1 master spec](versions/v0.1/master-spec.md) (MS), which is
authoritative.

- **D1 (2026-12-07): the spec tree is seeded from docs/.** `docs/`
  (overview, roadmap, concept notes, research) stays the input record and
  is not rewritten; where the spec departs from it, the review register
  says so. Concept-note IDs (C#, P#, Q#) are cited as they are; persona
  IDs use `U` because `P#` is taken. Now in: [README.md](README.md),
  [personas.md](personas.md).
- **D2 (2026-12-07): the owner delegated v0.1's spec.** "Spec and flesh
  out v0.1; use best judgement; keep track of questions and
  recommendations for review." Every open point was decided in the
  owner's stead and listed for review; the v0.1 master spec was
  consolidated under that delegation; no build plan until the owner has
  reviewed. Now in: [versions/v0.1/review.md](versions/v0.1/review.md).
- **D3 (2026-12-07): repository and Go module layout.** One module,
  `github.com/kluthen/arch_gm`, everything under `internal/`, simulation
  packages named and checked. Now in: [architecture.md](architecture.md) §1.
  *Revised by D41 (`live`, `client`) and D51 (Go 1.27).*
- **D4 (2026-12-07): one binary, `archgm`.** CLI, validator, replayer,
  benchmark and server in one, so no two tools can disagree on the rules.
  Now in: [architecture.md](architecture.md) §2, [api.md](api.md) §2.
- **D5 (2026-12-07): scenarios in strict YAML, schema defined in Go.**
  YAML for LLM and human authoring, restricted (no anchors, tags, unknown
  fields); canonical JSON for hashing and saves; JSON Schema generated and
  committed. Version changes only on incompatible change. Now in:
  [scenario-format.md](scenario-format.md) §1–2.
- **D6 (2026-12-07): value syntax.** Decimals read from their text, money
  as decimal strings, durations with units, instants in RFC 3339 UTC. Now
  in: [scenario-format.md](scenario-format.md) §3.
- **D7 (2026-12-07): determinism by explicit rounding, not fixed point.**
  Every float product wrapped in `float64()`, exact `math` functions only,
  `detmath` for `exp`, integers for money and counts, enforced by an
  analyzer. Rejected: fixed point everywhere (Erlang C, Apdex and the
  customer model would each need fixed-point code for the same
  guarantee). Grounded in Go 1.24: arm64 fuses `FADDD(FMULD)` into
  `FMADDD`, and `math.Exp`/`math.Log` have per-architecture assembly. Now
  in: [engine.md](engine.md) §5. *Revised by D51 (wider scope, integer
  conversions, Go 1.27). Superseded by D74 (one platform).*
- **D8 (2026-12-07): own PRNG.** xoshiro256\*\* with SplitMix64 seeding,
  one stream per key, implemented in-repo rather than `math/rand/v2`, so
  the stream is ours to keep stable. Now in: [engine.md](engine.md) §4.
- **D9 (2026-12-07): tick, layers, order, stamping.** 1 tick = 1 s;
  queue, flow, minute, day, month layers in a fixed order; an action
  submitted at tick n applies at tick n. Now in: [engine.md](engine.md) §1–3.
  *Revised by D41 (live stamping) and D43 (the alert step).*
- **D10 (2026-12-07): v0.1 flow equations.** Fluid backlog, Erlang C
  below saturation clamped at ρ = 0.99, queue limit with rejections,
  exponential response for Apdex and timeouts, Little's law for memory;
  written for a k-step journey. Now in: [flow-model.md](flow-model.md) §2.
- **D11 (2026-12-07): out-of-memory restarts a box.** Memory above RAM
  sends the box through `restarting`, invisibly; it gives RAM a
  consequence and shows the first cascade. Now in:
  [flow-model.md](flow-model.md) §3.
- **D12 (2026-12-07): components, sizes and the two actions.** Server and
  database share the box model; restart and resize both cost `boot_time`
  of downtime; resize bills the new size at once. Now in:
  [catalogue.md](catalogue.md) §1, §3. *Revised by D53.*
- **D13 (2026-12-07): satisfaction stock.** Asymmetric smoothing of the
  minute Apdex in active time; no change without traffic; no idle drift.
  Now in: [customer-model.md](customer-model.md) §2. *Revised by D48.*
- **D14 (2026-12-07): churn hazard linear in the shortfall.** Deviates
  from the research's exponential form, which with its suggested
  sensitivity barely reacts to an outage and is hard to tune at high
  sensitivity. Now in: [customer-model.md](customer-model.md) §3.
  *Revised by D48 (active time, two causes).*
- **D15 (2026-12-07): acquisition at a steady rate scaled by
  satisfaction and an optional market size.** Now in:
  [customer-model.md](customer-model.md) §4. *Revised by D48
  (independent share).*
- **D16 (2026-12-07): v0.1 billing on the 1st.** Subscriptions, last
  month's hosting (per-second meters, pro-rated) and recurring expenses
  all settle at 00:00 UTC on the 1st; mid-month joiners start paying at
  the next 1st. The ledger keeps meters, lines and kinds for the realistic
  rules later. Now in: [economy.md](economy.md) §2, §4.
- **D17 (2026-12-07): bankruptcy below minus the overdraft.** Checked
  once per cash batch; a balance of exactly zero survives; overdraft
  default zero. Now in: [economy.md](economy.md) §3.
- **D18 (2026-12-07): three objectives.** `survive`, `customer_count`
  (at an instant) and `keep_cash_above`; the game ends at the first
  failure. Now in: [catalogue.md](catalogue.md) §6. *Revised by D49
  (statuses, failure order) and D50 (the result).*
- **D19 (2026-12-07): crash event, two timings, declared `expect`.**
  Recovery `auto` after a delay or `manual`; every event declares `felt`
  or `unnoticed`, resolving the roadmap's "every event is felt" against
  its own unnoticed night crash. Now in: [catalogue.md](catalogue.md) §4.
- **D20 (2026-12-07): validator stages and felt-by-ablation.** Seven
  stages; felt and unnoticed decided by comparing the idle run with the
  run without the event; ambiguous events rejected. Now in:
  [validator.md](validator.md). *Revised by D50 (healthy run, warnings).*
- **D21 (2026-12-07): registries, trait models, entry documentation.**
  Ten registries; segment traits are pluggable models; entries carry docs
  checked by a test; an incompatible change is a new entry. Now in:
  [scenario-format.md](scenario-format.md) §5.
- **D22 (2026-12-07): availability.** Engine ∩ scenario allowlist ∩ state
  precondition; preconditions depend only on visible state; unavailable
  actions absent with one `more_locked` flag; availability is game state.
  Now in: [visibility-and-availability.md](visibility-and-availability.md) §3.
  *Revised by D53.*
- **D23 (2026-12-07): views, observables, sensors.** Player and
  omniscient views; technical observables granted by sensors; v0.1's
  basic host metrics go blank when the box is down. Now in:
  [visibility-and-availability.md](visibility-and-availability.md) §1–2.
- **D24 (2026-12-07): stateless file-backed CLI; run conditions on
  visible observables.** Each `game` command replays its save; `run
  --until` may watch any observable in the caller's view. Now in:
  [api.md](api.md) §2, §4. *Superseded by D41 (live play), D43 (alert
  rules) and D45 (the author path), on the owner's ruling of 2026-12-08.*
- **D25 (2026-12-07): local HTTP/JSON with server-sent events.** Loopback,
  no authentication, omniscient view behind a server flag; SSE rather than
  WebSocket for a one-way stream (rejected for now: WebSocket, a
  dependency for no need yet; the messages stay transport-neutral). Now
  in: [api.md](api.md) §3. *Revised by D46 (guards; `--author` replaces
  `--allow-omniscient`).*
- **D26 (2026-12-07): stream messages.** hello, frame (span aggregates),
  notice, action, ledger, end; one format over SSE and NDJSON; headless
  streams are golden-testable. Now in: [api.md](api.md) §6. *Revised by
  D43 (`alert` and `speed` messages), and by D62 (a game-time cadence
  on a live stream).*
- **D27 (2026-12-07): saves embed the scenario; daily checkpoints.**
  Determinism promised per engine version, not across versions. Now in:
  [saves-and-replay.md](saves-and-replay.md). *Revised by D41 (the
  server writes the save) and D46 (saves are author documents).*
- **D28 (2026-12-07): two agents and a sandboxed playtest.** GM and
  playtester as Claude Code agents with skills; the playtester runs in its
  own session in a sandbox with `ARCHGM_PLAYER_ONLY=1` and deny rules;
  honest-agent limit accepted. Now in: [agents.md](agents.md) §2–3.
  *Revised by D47 (live playtest) and D45 (GM tuning on the author path).*
- **D29 (2026-12-07): skill references generated from the registries,
  checked in CI.** Now in: [agents.md](agents.md) §4. *Revised by D47
  (the player reference teaches alerts).*
- **D30 (2026-12-07): Claude Code only in v0.1.** No OpenCode dialect
  until there is a user for it; prose kept portable. Now in:
  [agents.md](agents.md) §5.
- **D31 (2026-12-07): one branch, no sealed GM folder in v0.1.** The
  only players are the owner and a sandboxed agent; revisit when
  scenarios reach students (O7). Now in: [architecture.md](architecture.md) §4.
- **D32 (2026-12-07): test layers and CI on two architectures.** arm64
  natively where the plan allows, otherwise QEMU user-mode, which executes
  the fused instructions faithfully. Now in: [quality.md](quality.md) §1–2.
  *Revised by D52 (tests to the point). Its arm64 part superseded by D74.*
- **D33 (2026-12-07): performance budget and measured triggers.** 2 µs a
  tick; macro-step and state snapshots only when the measurement misses
  the stated thresholds; span limit 366 days. Now in:
  [quality.md](quality.md) §4. *Revised by D52 (load-and-resume budget,
  the reference machine), and by D61 (snapshots built in v0.1).*
- **D34 (2026-12-07): money in micro-units of a scenario-declared
  currency, default USD** (the research's price basis). Now in:
  [economy.md](economy.md) §1.
- **D35 (2026-12-07): speed and pause in v0.1.** Speed is ticks per real
  second; live sessions can pause; no speed drop on alerts until the UI
  and monitoring versions. Now in: [engine.md](engine.md) §7,
  [api.md](api.md) §5. *Superseded by D42 and D43, on the owner's rulings
  of 2026-12-08 (no pause; alerts in v0.1).*
- **D36 (2026-12-07): dependencies.** Standard library plus a maintained
  YAML v3 parser, and `x/tools` for the analyzer only. Now in:
  [architecture.md](architecture.md) §3. *Revised by D64 (YAML v4), D74
  (`x/tools` dropped).*
- **D37 (2026-12-07): v0.1 accepts one topology.** The format is general;
  the validator restricts v0.1 to segment → server → database. Now in:
  [scenario-format.md](scenario-format.md) §6.
- **D38 (2026-12-07): proposed personas.** U1 Learner (primary), U2
  Teacher-Author, U3 Curious Player; v0.1 serves U2. Pending the owner
  (O1). Now in: [personas.md](personas.md).
- **D39 (2026-12-07): a v0.1 access model.** Actors `player`,
  `playtester`, `author`, decided by interface and flags, no
  authentication. Now in: [versions/v0.1/access-model.md](versions/v0.1/access-model.md).
  *Revised 2026-12-08 for live play: joining, the save rule, the author
  flag (D41, D46).*
- **D40 (2026-12-07): the first scenario's brief.** Six weeks, ten
  customers, a night crash declared unnoticed and a windowed business-hours
  crash declared felt; idle loses, vigilant wins. Now in:
  [versions/v0.1/first-scenario.md](versions/v0.1/first-scenario.md).
  *Revised 2026-12-08: a player with an alert on no data wins; what the
  scenario knowingly does not teach is stated (D47, D50).*
- **D41 (2026-12-08): the game runs live in `archgm serve`; the CLI is
  its thin client.** Games are created by scenario id, joined and left
  explicitly (no inactivity timeout: thinking time does not stop the
  clock); live actions are stamped with the tick they land on; the server
  writes the save after each action, on leave, daily and at the end, and
  reloads its games at start. Replaces D24 (owner, review item 2). Now in:
  MS §14.2, §14.5, §15.1. *Revised by D55 and D62.*
- **D42 (2026-12-08): speed ladder, run until, no pause.** x1 to
  x10,000, and run until (`max` bounded by an instant or the month's end,
  then back to x1) as the fastest speed (G1); no speed 0; leaving is the
  only stop; a game always resumes at x1. Replaces D35; closes O3. Now in:
  MS §6.7, §14.2.
- **D43 (2026-12-08): player alert rules in v0.1.** Conditions on player
  observables (metrics, no data, customers, money); evaluated in a last
  tick step; firing, resolved, acknowledged; the alert actions are logged
  player actions, always available; firing drops the speed to x1 and an
  unacknowledged alert holds it (`speed_held`); `alert` stream message.
  Closes O4 but for the UI's notification. Now in: MS §6.3, §14.3.
- **D44 (2026-12-08): a blocking wait with a real-time timeout.** Returns
  on an unacknowledged firing alert, the end, a run-until bound, a
  stopped game, or the timeout (default 60 s, at most 300 s), because an
  agent's shell gives up after minutes. Polling was rejected: it costs a
  turn per look and still misses what happens between looks. Now in:
  MS §14.4. *Revised by D62 (`since`).*
- **D45 (2026-12-08): the author path keeps stepping.** `archgm author`
  steps a save file at full speed (advance, run until stop conditions,
  the omniscient view) for the GM, the validator and the tests, never for
  a player; tests also replay hand-written action logs (G2). Now in:
  MS §14.5, §14.8. *Revised by D62 (stepping runs past alerts).*
- **D46 (2026-12-08): the local server guards itself.** Host and Origin
  checked; scenarios by id, never a client's file path; `--author` (was
  `--allow-omniscient`) gates the omniscient view, save download and games
  from documents; a playtest mode with player access only and a game
  budget. Now in: MS §14.6, access model §5–7.
- **D47 (2026-12-08): the playtest under live play.** The launcher runs
  its own playtest server; 3 to 5 games (default 5); viable when any game
  is won (C35), the first, blind game reported apart; events dodged with
  foreknowledge flagged; the reference solution is the first won game
  without a dodge. The verdict comes from the saves, not the agent's
  word. Revises D28, D29. Now in: MS §16.3, §16.4. *Revised by D63.*
- **D48 (2026-12-08): customer model after the mechanics review.**
  Dissatisfaction churn in active time only (M2), its rate rescaled to
  0.30 per day of full activity so outages cost what they did; churn
  split by cause; accumulators start at 0.5; 5% of sign-ups independent
  of satisfaction (M3); `initial` 0.95. Now in: MS §8.
- **D49 (2026-12-08): undefined cases settled.** No request through:
  Apdex 0, errors 1. Billing: none at tick 0, metered in the flow phase,
  zero entries kept, hosting before start outside the game. Failures on
  one tick: bankruptcy, then objectives in file order; an `unresolved`
  status. Money ranges; two-decimal currencies only. Now in: MS §7.2,
  §9.1–9.3, §11.6.
- **D50 (2026-12-08): the result and the validator teach what is
  hidden.** The result adds customers won, lost by cause, not won, MRR at
  start and end, the lowest balance; the validator adds a healthy run,
  the settle level, the runway at zero customers, and warnings on the
  Apdex threshold, adequacy and late events (M1, review §4). Now in:
  MS §11.6, §12.
- **D51 (2026-12-08): the arithmetic rules widen; Go 1.27.** The rules
  cover the presentation packages too, and floats become integers only
  through checked `detmath` conversions. Go 1.24 is out of support:
  1.27 is pinned, 1.26 leaving support in February 2027; the arm64 fusion
  check is redone at the first build. Now in: MS §5.5, §6.5. *Revised by
  D64 (`toolchain go1.27.4` at least). Its arithmetic rules and the
  arm64 check superseded by D74; Go 1.27 stands.*
- **D52 (2026-12-08): tests to the point (C34).** Every push runs
  targeted tests on short inputs; whole-game checks (every scenario, the
  reference solutions, long goldens, fuzzing, bench) run by hand every few
  milestones and after a model change, which re-records the reference
  solutions; budgets measured on a reference machine, never gated in CI;
  load-and-resume replaces the per-command budget. Now in: MS §15.3, §17.
  *Revised by D61 (snapshots), D65 (arm64), D74 (no arm64).*
- **D53 (2026-12-08): restart and resize stay offered during an
  out-of-memory restart.** The precondition is "no restart or resize of
  the player's in progress", so the listing no longer reveals an OOM.
  Revises D12, D22. Now in: MS §11.3, §13.3.
- **D54 (2026-12-08): the lexicon's words.** `links` becomes `lines`
  before format version 1 freezes; "test agent" becomes playtester, run
  conditions become alert rules for players and stop conditions for
  authors; the master glossary follows the lexicon. After this revision
  the master spec is authoritative and the topic drafts feed it. Now in:
  MS §4, §10.4, [README.md](README.md).
- **D55 (2026-12-08): an accepted action always applies.** At most one
  action per box and one alert action per rule per tick, checked at
  submission against the actions already accepted for that tick
  (`already_pending`); `act` answers with the stamp (second global review
  §8 item 1). Now in: MS §6.3, §14.1, §14.3.
- **D61 (2026-12-08): state snapshots in v0.1, as a cache for loading.**
  A snapshot at a daily checkpoint, checked against its hash, beside each
  save; loads replay under a day; `replay` stays a full replay. Chosen
  over raising the load budget: the full replay grows with game length
  and every author command and server start pays it (review §8 item 2).
  Revises D33, D52. Now in: MS §15.4, §17.4.
- **D62 (2026-12-08): live play, closer rules.** Every batch capped at
  10 ms with no catch-up; a live stream may ask for a game-time cadence;
  `wait` reports since the previous wait; author stepping runs past an
  alert unless told to stop; a normal shutdown leaves every game (review
  §8 items 3, 4, 6, 7, 9). Revises D26, D41, D44, D45. Now in: MS §14.2,
  §14.4, §14.7, §14.8.
- **D63 (2026-12-08): the playtest launcher is a Go command with a time
  limit.** `tools/playtest/`, its summary a tested function of the saves
  and live logs; a time limit (3 h by default) and an `inconclusive`
  verdict when it cuts a playtest without a win (review §8 item 8).
  Revises D47. Now in: MS §16.3, §17.1.
- **D64 (2026-12-08): YAML v4, pins, input limits.** `go.yaml.in/yaml/v4`
  v4.0.0, `toolchain go1.27.4` at least, x/tools v0.53.0; size caps,
  a YAML depth limit, strict JSON and HTTP timeouts (dependency check,
  review.md §8 L1–L3). Revises D36, D51. Now in: MS §5.3, §5.5, §10.1,
  §14.6. *Its `x/tools` pin dropped by D74.*
- **D65 (2026-12-08): arm64 in CI under QEMU, native by one variable.**
  QEMU on the amd64 runner by default; a native runner when the
  repository variable `ARM64_RUNNER` names one. The private repository's
  plan may not offer hosted arm64 runners; QEMU is exact for this check.
  Closes O2. Now in: MS §17.2. *Superseded by D74 (no arm64).*
- **D66 (2026-12-08): the v0.1 master spec is settled for the build.**
  Under the owner's delegation (review.md §6), with the second global
  review and the dependency check applied, the master spec stands as
  approved for the build plan; the owner reviews every delegated call at
  the end (review.md §8). Now in: MS header, [versions/v0.1/build-plan.md](versions/v0.1/build-plan.md).
- **D67 (2026-12-08): replay and snapshots live in `session`.** The one
  verified replay (with its events and re-record options) and the
  snapshot's capture, check and restore are in `session`; `save` keeps
  the save document, the snapshot file and the golden tests, and never
  imports `session` (build plan review G1, item 2: an import cycle).
  Now in: MS §5.1.
- **D68 (2026-12-08): player-only mode refuses every author and
  headless command but `version`.** The master spec's list stands; the
  access model's denial row was narrower and now matches. `serve` would
  let a confined process start a server of its own; the playtester
  reads the player reference generated ahead of time, never through
  `catalog`. Now in: MS §14.5, access model §7.
- **D69 (2026-12-08): a reference solution may be a dodging win,
  flagged, when no clean win exists.** The master spec's rule stands
  (the first clean win, else the first win, flagged), so every viable
  playtest leaves a replayable baseline; the lexicon said "never" and is
  corrected. Now in: MS §16.3, [lexicon](../docs/lexicon.md).
- **D70 (2026-12-08): a fallback for the YAML depth limit.** If the
  `loaderlimits` plugin proves unsuitable, the loader refuses nesting
  past 32 itself while walking the node tree, the 1 MiB cap bounding
  the parse (build plan review G1, item 8). Now in: MS §10.1.
- **D71 (2026-12-08): the v0.1 build plan is approved.** After the
  reviewer's OKAY and its should-fix items applied (plan v2), under the
  owner's delegation (review.md §6); wave 1 still waits on the host
  prerequisites (G7). Now in: [versions/v0.1/build-plan.md](versions/v0.1/build-plan.md).
  *Revised by D74–D76 (plan v3).*
- **D74 (2026-12-08): one platform, linux/amd64 at `GOAMD64=v1`; no
  ARM** (owner, concept notes C41; review.md §6 "no ARM"). Determinism
  is promised for one engine version on that platform. The arm64 tests,
  QEMU, explicit rounding, the exact-functions list, checked conversions,
  `tools/detfloat` and `x/tools` go; integers, own PRNG streams, no map
  iteration, goroutines or wall clock in a tick, NaN checks, checkpoints
  and golden replays stay. Calls L30–L34. Supersedes D7, D65; revises
  D32, D36, D51, D52, D64. Now in: MS §5, §6.5, §17, §20–22.
- **D75 (2026-12-08): one development environment, `.devcontainer/`**
  (owner, concept notes C42): the pinned toolchain on linux/amd64; the
  Makefile's check holds the host, CI and the image build to the same
  pins; agents run on the host. Call L35. Now in: MS §5.6.
- **D76 (2026-12-08): the release delivers a Dockerfile for the whole
  game** (owner, C42): built locally, never pushed; saves on a volume;
  the server binds the container's interface, published on the host's
  loopback, and checks `Host` against a public address. Calls L36–L37.
  Now in: MS §5.7, §14.6.
- **D77 (2026-12-08): `detmath.Exp` is held to the exact value, and to
  within two units in the last place of `math.Exp`.** On amd64
  `math.Exp` is itself up to about 1.5 units off, so "within one of
  `math.Exp`" cannot hold (chunk 2's sweep on go1.27.4); the code is
  unchanged. Rule 2 now says no other `math` function's *result* depends
  on the processor. Call L43. Now in: MS §6.5, §17.1; plan v5, chunk 2.
- **D78 (2026-12-08): a UTC offset is a value of the format and a ninth
  registry parameter type, `utc_offset`, added by chunk 6.** It is a
  parameter of the segment kind (MS §11.2), so the registry checks it and
  the schema is generated from it like every other; no type of chunk 4
  fit `±HH:MM`. Call L44. Now in: MS §10.3, §11.2; plan v6, chunk 6.
- **D79 (2026-12-08): the engine and API versions live in a leaf package
  `internal/version`,** moved there from `internal/cli` by chunk 12, so
  `save`, `session`, `stream` and `httpapi` read them without importing
  `cli`. Call L45. Now in: MS §5.1; plan v6, chunk 12.
- **D84 (2026-12-08): v0.2's scope: a browser UI for v0.1's game, and
  only the server additions it needs.** No new mechanic, action or
  component; no architecture editing, omniscient view, post-mortem,
  sound, mobile layout or second language. Under the owner's delegation
  of v0.2's preparation. Call V1. Now in: [ui.md](ui.md) §1.
- **D85 (2026-12-08): closing the UI leaves the game, through a lease.**
  The UI joins with a lease held by its stream; 30 s after the last such
  stream closed, the server leaves the game. Rejected: a `leave` sent on
  page close (lost on a crash or a killed tab) and leaving on any
  subscriber's absence (a watching tab would keep the game). Closes O8.
  Call V2. Now in: [ui.md](ui.md) §3.5, §4.
- **D86 (2026-12-08): a firing alert reaches the UI player on screen,
  everywhere, without colour alone,** with one action to acknowledge, a
  map mark on its box and a count in the tab's title; no sound or desktop
  notification in v0.2. Closes O4. Call V3. Now in: [ui.md](ui.md) §3.4.
- **D87 (2026-12-08): `archgm serve` serves the UI, embedded behind a
  build tag,** with a strict CSP and `frame-ancestors 'none'`; not in
  playtest mode; development through a proxy that rewrites `Host` and
  `Origin`. Rejected: an allowed-origins list in the server. Call V4.
  Now in: [ui.md](ui.md) §2.
- **D88 (2026-12-08): v0.2's server additions:** a scenarios listing, a
  fuller games listing, a `costs` block and each segment's UTC offset in
  the player view, the join lease, business-figure history if missing;
  all additive, `api` stays 1. Calls V5, V6. Now in: [ui.md](ui.md) §4.
- **D89 (2026-12-08): a game another client is playing opens
  read-only in the UI (watching),** with no control that changes it; the
  tab holding the lease plays. No take-over. Call V7. Now in:
  [ui.md](ui.md) §3.6.
- **D90 (2026-12-08): the UI holds no game rule:** it formats what the
  server sends, its API types are generated from `schema/`, and it
  re-reads the journals on every (re)connection. Call V8. Now in:
  [ui.md](ui.md) §3.8, §4.
- **D91 (2026-12-08): the map lays itself out along the journey;** no
  positions in the scenario format until v0.7 decides; dots decorative
  in v0.2 (C27). Call V9. Now in: [ui.md](ui.md) §3.3, §5.
- **D92 (2026-12-08): desktop browsers from 1280×720, WCAG 2.2 AA,
  English with one message file, projection legibility,** and a live
  stream followed at x10,000. Call V10. Now in: [ui.md](ui.md) §7.
- **D93 (2026-12-08): on-screen definitions of the game's terms,** from
  a glossary file checked against the lexicon. Call V11. Now in:
  [ui.md](ui.md) §6.
- **D94 (2026-12-08): personas settled v2 for v0.2:** contexts of use
  made concrete (U1's laptop and class, U2's projector), a current
  alternative per persona, phones and tablets a non-target, and the
  projector against the owner's dark direction a tension the design
  resolves inside that direction. Call V12. Now in:
  [personas.md](personas.md).
- **D95 (2026-12-08): the UI's stack and supply-chain rules,** from the
  dependency preflight: Node 26 LTS, npm 12 (not pnpm: npm 12 blocks
  install scripts and has a minimum release age, without another tool),
  Vue the only runtime dependency, charts in hand-written SVG, a CSP with
  no `unsafe-*`. TypeScript stays on 6.x (7 breaks vue-tsc and
  typescript-eslint). Calls V13, V14. Now in: MS §6, §11.2; plan G3.
- **D104 (2026-12-08): the documents' fields the UI needs, settled from
  ux Q8–Q17:** frames with `samples` and `nodata_minutes` (`null` only
  for "no data"), per-segment counts and objective statuses in frames,
  the scenario text, run-until bound and actions in progress in the
  state, alert and result fields, journals' `n` and exclusive `since`,
  RFC 3339 run-until instants, `no_such_game`, a `created` time. A game
  being played stays deletable through the API (rejected: refusing it
  server-side, a v0.1 change for a case the UI never offers). Call V15.
  Now in: MS v0.2 §8 item 8; O11 (e).
- **D105 (2026-12-08): v0.2's added fields and the golden replays.**
  Checkpoints (state hashes) stay identical; the expected `result.json`
  and `stream.ndjson` may gain only MS v0.2 §8's fields, re-recorded in
  the chunk that adds them, with a test that they equal the old files
  once those fields are removed. A presentation change, not a model
  change (v0.1 MS §15.3): no reference solution re-recorded. Found by
  the plan's review. Call B6. Now in: MS v0.2 §5, §12, §14 item 3; plan
  chunk 3.
- **D106 (2026-12-08): the v0.2 build plan is approved** (v3), under
  the owner's delegation of v0.2's preparation, after a reviewer's
  REJECT (fixed: D105, wave 2's edges) and OKAY, its should-fix items
  applied. The owner's end review (plan G11) may still change any call;
  wave 1 waits for v0.1's release (G4). Call B1. Now in:
  [versions/v0.2/build-plan.md](versions/v0.2/build-plan.md).
- **D107 (2026-12-08): three wording points from the ingestion's
  refinement.** The UI re-reads the journals from the tick before the
  last it holds and drops repeats by `n` (a drop may cut a tick's
  messages); ledger entries keep v0.1's `description`, not a new
  `label`; every refusal of a request with body fields names the field
  in `path`, not only the alerts'. Now in: MS v0.2 §7.8, §8 item 8;
  plan G2.
- **D132 (2026-12-08): the owner approves v0.2's design calls and
  rules that v0.2 starts only once v0.1 is concluded.** Reviewing the
  component specimens (ui_ux b2e2ecf), the owner found no obvious
  defect ("for v0.2 it lays the groundwork quite well") and agreed to
  approve the design calls X1–X15; the spec calls V1–V15 (V16 came
  after) and plan calls B1–B6 stay open for the end review, silence
  rule unchanged. Plan gate
  G4 is now the owner's ruling, not only the plan's. Now in:
  [versions/v0.2/review.md](versions/v0.2/review.md) §1c; plan v4, G4.
- **D133 (2026-12-08): the UI words notices from their kind and
  fields; creating a game has named refusal codes** (ux Q18). Notices
  carry `fields` (the engine's own, canonical values) beside `message`;
  the UI formats them as the rest of the screen, `message` the fallback
  for an unknown kind. Rejected: the engine writing display text (one
  sentence cannot serve terminal, agents and screen; presentation in
  the engine), and the UI parsing `message`. Create adds
  `no_such_scenario`, `invalid_scenario`. A v0.1 point, not a v0.1
  change: O11 (f). Call V16. Now in: MS v0.2 §7.3, §7.9, §8 item 8.
