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
  *Revised by D80: chunk 6 makes the move.*
- **D80 (2026-12-08): chunk 6 moves the versions to `internal/version`,
  not chunk 12.** `scenario`'s "newer than this engine (archgm 0.1.0)"
  message needs `EngineVersion` and may not import `cli`, so `scenario`,
  not `save`, is the first package below `cli` to need it (wave 2
  preflight). Revises D79. Call L45. Now in: plan v7, chunks 6, 12.
- **D81 (2026-12-08): stage 3 checks that the `id` equals its folder's
  name,** whenever the file is read as a folder's `scenario.yaml` (the
  validator, the server, bench); a file of any other name, or a document
  sent to the server, has no folder to match. No stage listed it, so
  nothing enforced MS §10.7. Call L47. Now in: MS §10.7, §12.1; plan v7,
  chunk 6.
- **D82 (2026-12-08): in the canonical JSON, integers are JSON integers
  and every other number a decimal string** (wave 2 preflight, capture
  `specification_scenario_canonical_json`): reconciles MS §10.1's
  "numbers as decimal strings" with §6.4's seed "exact in JSON"; every
  integer of the format is below 2^53. Call L49. Now in: MS §10.1.
- **D83 (2026-12-08): tooling is outside the intent record** (owner:
  "atd (and links) are here for business related stuff, tooling (unless
  explicitly linked to a business requirement) are out of atd scope").
  No chunk captures or names a tooling atom (Makefile targets, CI jobs,
  `check-env`, the development container, toolchain pins, harness
  plumbing); the documentalist retired nine (980cde5). Call L50. Now in:
  plan v7, chunks 1, 2, 16, 18, 26.
- **D96 (2026-12-08): κ = 3 for v0.1: up to three chunks at a time**
  (the owner: "you're allowed to work up to 3 chunk at a time"). Replaces
  the model's default of one, which L14 had kept. Now in: plan v8,
  workflow deltas.
- **D97 (2026-12-08): when both churn causes would take more customers
  than are left, base churn counts first and dissatisfaction churn takes
  what remains,** so `N` never goes below 0 (MS §8.1). Chunk 8's call
  (`linear_hazard`); the spec named no order. Call L52. Now in: MS §8.3.
- **D98 (2026-12-08): the daily checkpoint hashes the state once the
  whole tick ending at a UTC midnight has run, recorded as tick t+1**
  (wave 3 preflight, W3-b): the alerts of step 7 are in the hash, and
  only a between-ticks state is what a snapshot restores (MS §15.4);
  matches the save example's 86400 and 172800. Call L58. Now in:
  MS §6.2, §6.3, §6.6; plan v9, chunk 11.
- **D99 (2026-12-08): stage 3 checks each box's `base_mem_mb` against
  the `ram_mb` of its size and of every size in its availability list**
  (finding `base_mem_above_ram`, built by chunk 10): §11.1's "0–RAM"
  was checked by nothing, and a box over its RAM restarts forever.
  Call L59. Now in: MS §11.1, §12.1; plan v9, chunk 10.
- **D100 (2026-12-08): `registry` imports `customers`, `money` and
  `rng` for its interfaces, so the model packages never import
  `registry`; `content` sits beside `sim`, imported by `cli` only**
  (wave 3 preflight, W3-a). §5.1 said the model packages knew
  `registry`, which would now be a cycle; none of them does. Call L57.
  Now in: MS §5.1.
- **D101 (2026-12-08): stage 3 checks that a crash's `recover_after`
  is given when its `recovery` is `auto`, and only then** (finding
  `recover_after_with_auto_only`, built by chunk 10): §11.4's rule was
  checked by nothing, and an `auto` crash without it loaded, then
  panicked when it fired. Call L60. Now in: MS §11.4, §12.1.
- **D102 (2026-12-08): stage 3 checks each segment's `market_size`,
  when given, against its `initial_customers`** (finding
  `market_size_below_initial_customers`, equal allowed, built by chunk
  15): the model copes (no sign-ups until `N` falls under it), but a
  market smaller than the customers already won is a GM's slip. Call
  L61. Now in: MS §8.5, §12.1; plan v10, chunk 15.
- **D103 (2026-12-08): `weekly_table`'s lists and every
  `request_response` parameter but `calls` are required; a
  `customer_count` whose `on` equals `start` is judged after tick 0**,
  which still holds the starting customers. Chunk 10's calls; the spec
  gave no default and no tick before `start`. Call L62. Now in: MS
  §11.2, §11.6.
- **D108 (2026-12-08): chunk 15 depends on chunk 13** (wave 4
  preflight): its runs read satisfaction, Apdex, response time and cash
  through W4-a's observables (`api_game_reads`), so wave 4's in-wave
  edges are 13 → 14, 15, each fixed by W4-a. Chunk 16's fixture and
  M2b's are the first scenario's file, the §10.4 example. Now in: plan
  v11, waves, chunks 13 to 17.
- **D109 (2026-12-08): `archgm schema validation-report` prints the
  validation report's schema; §13.2 shows the briefing, which describes
  the company** (wave 4 preflight, W4-c and W4-b): §14.5 listed four
  schemas while §5.1's `schema/` holds five, and the format has no
  company field. Call L63. Now in: MS §13.2, §14.5; plan v11, chunk 15.
- **D110 (2026-12-08): `journey` is a reserved identifier** (stage 3,
  `reserved_id`, built by chunk 15): the omniscient `journey.*` names
  stay unambiguous today, but v0.3's several journeys per segment will
  want that name space, and reserving it now breaks no scenario. Call
  L64. Now in: MS §10.3; plan v11, chunk 15.
- **D111 (2026-12-08): the player view carries the recurring expense
  lines and the overdraft**, in the state document's `costs` object
  (scenario constants, not observables), built by chunk 14: §9.3 said
  the player sees them, §13.2 did not list them (v0.2's spec O11 (b)).
  Call L65. Now in: MS §9.3, §13.2; plan v12, chunk 14.
- **D112 (2026-12-08): `history` serves every player observable, the
  business figures included; the games listing gives id, scenario,
  status, tick, time, and outcome and reason once ended** (v0.2's spec
  O11 (c), (d)): both were unstated and cost little in chunks 17 and 24.
  Call L66. Now in: MS §13.2, §14.1, §14.6; plan v12, chunks 17, 24.
- **D113 (2026-12-08): a reconnected stream starts afresh at `seq` 1
  (`Last-Event-ID` ignored); a frame whose span closes no minute repeats
  the latest sample, with `samples` 0** (v0.2's spec O11 (a), (e) in
  part): the server keeps no past messages, and `null` would have said
  "no data" for a box that is up. Call L67. Now in: MS §14.6, §14.7;
  plan v12, chunks 20, 24.
- **D114 (2026-12-08): κ = 2 from wave 4's resume** (the owner),
  replacing D96's 3. Now in: plan v12, workflow deltas.
- **D115 (2026-12-08): an ended game's action listing is empty
  (`actions` `[]`, `more_locked` false); an action or alert action
  sent to it is refused with `game_ended` before the listing is
  checked** (chunk 14's record): the spec was silent, and an ended game
  takes no action. Built by chunk 17's `actions` and submission check;
  `avail.List` keeps the three layers. Call L68. Now in: MS §13.3,
  access model; plan v13, chunk 17.
- **D116 (2026-12-08): the validator's text and messages round each
  measure to fixed decimals (four for a fraction of one, three for
  seconds, one for months and customer-minutes); the JSON's numbers keep
  full precision** (wave 4 gate): §12.3 was silent and the text printed
  `51307.19999999855`. Built by chunk 23. Call L69. Now in: MS §12.3;
  plan v13, chunk 23.
- **D117 (2026-12-08): a `game_ended` error carries `result`, the
  game's result in the caller's view** (wave 5 preflight): the access
  model said "with the result" while §14.1's error documents had only
  code, message and path; a named key is what a client can read. Call
  L71. Now in: MS §14.1, access model; plan v14, chunk 17. Revised by
  D121: the player view's result.
- **D118 (2026-12-08): `history` keeps series for player observables
  only, any other refused `unknown_observable` in either view, `from`
  and `to` selecting [`from`, `to`); journals' `since` is "at or after";
  `result` before the end is `null`, not an error** (wave 5 preflight,
  W5-a): §14.1 was silent on each. Call L72. Now in: MS §14.1; plan
  v14, chunk 17.
- **D119 (2026-12-08): `make golden` rewrites the golden files;
  `--rerecord` with `--verify` is a usage error (exit 2)** (wave 5
  preflight, W5-b): `go test ./... -update-golden` fails in packages
  without the flag. Call L73. Now in: MS §15.2, §15.3; plan v14, chunk 18.
- **D120 (2026-12-08): a snapshot also carries the simulation's outputs
  the state encoding leaves out (last tick's flow output, last minute's
  Apdex and error rate); the ledger's journal is game state, read from
  the simulation, not a session journal** (wave 5 preflight, W5-c,
  W5-a): without them a restored game's omniscient view differs from a
  replayed one's until its next tick. Call L74. Now in: MS §15.4; plan
  v14, chunks 17, 19.
- **D121 (2026-12-08): a `game_ended` error's `result` is the player
  view's** (wave 5, chunk 17's call; revises D117): `act` and the alert
  actions take no view in the session, the CLI or HTTP, so "the
  caller's view" named nothing; the omniscient result is read with
  `result`. Call L75. Now in: MS §14.1, access model.
- **D122 (2026-12-08): chunk 17's calls confirmed: a history sample is
  dated at its minute's start, holding the minute-end value; `step`
  needs `ticks` ≥ 1 (0 is `invalid_params`, path `ticks`); the result
  document is the player result plus its omniscient additions under
  `omniscient`** (wave 5): the dating makes [`from`, `to`) with `to` now
  include the latest minute. Call L76. Now in: MS §14.1; plan v15,
  chunks 21, 22, 25.
- **D123 (2026-12-08): a save records the running engine's version,
  not the loaded save's** (wave 5, overrules chunk 17's call): a load
  verifies every checkpoint under it, and a save kept on an old label
  would never load from its snapshot again. Call L77. Now in: MS §15.1;
  plan v15, chunk 22.
- **D124 (2026-12-08): `archgm replay` prints the result, or the events
  with `--events`; `--json` prints that one document** (wave 5, chunk
  18's calls confirmed). Call L78. Now in: MS §14.5, §15.2; plan v15,
  chunks 20, 26.
- **D125 (2026-12-08): re-recording keeps the replay's end checks; a
  reference solution whose game now ends earlier is reported as no
  longer winning** (wave 5, chunk 18's risk): a win ends only at `end`,
  so a looser mode would only hide a loss. Call L79. Now in: MS §15.3;
  plan v15, chunks 23, 31.
- **D126 (2026-12-08): a snapshot's session part needs no checksum of
  its own; a snapshot over 64 MiB is not read** (wave 5, chunk 19's
  calls confirmed): it is read only through `ReadSnapshot`, which checks
  the whole file. Call L80. Now in: MS §15.4.
- **D127 (2026-12-08): `internal/validate` is tested without the race
  detector** (wave 5's gate: 103 s under it): it starts no goroutine,
  like the simulation set. Call L81. Now in: MS §17.2; plan v15,
  chunk 23.
- **D128 (2026-12-08): the live stream is built in `stream`, on an
  observer `live` offers; MS §5.1's layering stands** (wave 6
  preflight): chunk 21 put live frames in `live`, which would make
  `live` import `stream`. Call L82. Now in: MS §14.7; plan v16,
  chunks 20, 21.
- **D129 (2026-12-08): `archgm author run` takes `[--view
  player|omniscient]`, the player view by default; its conditions are
  judged in that view** (wave 6 preflight): §14.8 judged them by view,
  §14.5 gave `run` none. Call L83. Now in: MS §14.5, §14.8; plan v16,
  chunk 22.
- **D130 (2026-12-08): a refused stop condition leaves the save
  unchanged; command-line durations are MS §10.3's, whole seconds; an
  author command passing daily checkpoints writes the last one's
  snapshot, captured at that tick** (wave 6 preflight's inferred calls).
  Call L84. Now in: MS §14.5, §14.8, §15.4; plan v16, chunks 20, 22.
- **D131 (2026-12-08): plan calls of wave 6's preflight: chunk 21 fixes
  the live log's field names, chunk 26 reads them; chunk 24 removes the
  session's dead engine choice; `registry.ParseDuration` is shared by
  chunks 20 and 22** (no path among 20, 22, 23). Call L85. Now in:
  plan v16, chunks 20–24, 26.
- **D134 (2026-12-08): a stop condition on an observable is checked and
  judged by `sim`'s condition code, reached through two session
  operations, `check_condition(view, condition)` and `holds`** (wave 6,
  chunk 22 blocked): one grammar and judgment for alerts and stops; `sim`
  takes a scope flag, never `view`; number-unit limits are decimals
  compared as binary64. Call L86. Now in: MS §14.1, §14.8; plan v17,
  chunk 22.
- **D135 (2026-12-08): every stop condition on an observable is judged
  at each minute's end and is level-triggered; a run steps at least one
  tick** (§14.8's open points): in v0.1 minute ends cover every customer
  count change and cash batch. Call L87. Now in: MS §4, §14.8; lexicon;
  plan v17, chunk 22. Revised by D137: a cash batch is not at a
  minute's end; money is also judged after it.
- **D136 (2026-12-08): the author commands' calls confirmed** (chunk 22's
  report): `--json` documents are the HTTP routes', journal entries the
  stream messages' content; text times add the segments' local time from
  a new `utc_offset` in the state document; `--param` read as JSON else
  a string; `author new` removes a stale snapshot. Call L88. Now in: MS
  §13.2, §14.5, §15.4; plan v17, chunks 22, 24, 25.
- **D137 (2026-12-08): stop conditions on money (`cash`, `mrr`,
  `unbilled`) are also judged after each tick with a cash batch; every
  other one at minute ends only** (wave 6, chunk 22's deviation):
  billing runs in the tick starting 00:00 UTC on the 1st, a minute's
  first tick, so §14.8 was wrong; these are the alert rules' points.
  Revises D135's reason. Call L89. Now in: MS §4, §14.8; lexicon; plan
  v18, chunk 25.
- **D138 (2026-12-08): the list routes' documents are `{api, tick,
  <name>: [...]}` (`notices`, `ledger`, `alert_log`, `alerts`), never bare
  arrays; `history` stays `{api, observable, unit, samples}`** (wave 6,
  chunk 22): every document carries `api`; `tick` is the next `since`.
  Call L90. Now in: MS §14.6; plan v18, chunk 24.
- **D139 (2026-12-08): chunk 21's calls confirmed** (wave 6): a save at
  a game's creation; an unreadable save at start logged and left; the
  `speed_held` alerts in its message only; an accepted ack or delete
  releases the speed at once; live frames at the first batch ≥ 100 ms
  after the last; the live log omits the end. Call L91. Now in: MS
  §14.2, §14.3, §14.7; plan v18, chunks 24, 26. Revised by D150: the
  live log now records the end.
- **D140 (2026-12-08): `DELETE /v1/games/{id}` removes a game in any
  status, with its save, snapshot and live log, and returns `{api, id}`;
  chunk 24 builds it with a `live` deletion** (wave 6: §14.6 listed the
  route with no meaning, chunk 21 did not build it). Call L92. Now in:
  MS §14.2, §14.6; plan v18, chunk 24.
- **D141 (2026-12-08): chunk 20's calls confirmed** (wave 6): the
  frame's content, the message order within a tick (by type), `null`
  aggregates before the first minute, a cadence of at least 1 s and
  only with `--stream`. Call L93. Now in: MS §14.7.
- **D142 (2026-12-08): chunk 23's calls confirmed** (wave 6): `> -0.0001`
  for a tiny negative measure; "no longer wins" from the golden harness
  only; `make golden` re-records both sets, `make whole-game` nothing;
  the whole-game set's layout (`<id>/`, `<id>-solution/`). Call L94. Now
  in: MS §12.3, §15.3, §17.2; plan v18, chunk 31.
- **D143 (2026-12-09): wave 7's captures confirmed on two spec points:**
  a player command with no `--game` and no `ARCHGM_GAME` finds the game
  by a prior `GET /v1/games` (W7-b); the server's own codes are
  `no_such_game` 404, `shutting_down` 503, `internal_error` 500 (W7-a).
  Call L95. Now in: MS §14.5, §14.6; plan v19, chunks 24, 25.
- **D144 (2026-12-09): `PUT speed` `max` with `until` at or before the
  game's time is refused `invalid_params`, path `until` (as built);
  `author run`'s `time=` keeps `invalid_condition`; no code change**:
  each follows its own family (a parameter, a stop condition). Call L96.
  Now in: MS §14.2, §14.5; plan v19, chunk 24.
- **D145 (2026-12-09): no win, nothing cut by the limit, the session
  ended before the games ran out: the verdict is `inconclusive`** (W7-c's
  call): an unfinished game is neither won nor lost; the summary tells
  the two cases apart. Call L97. Now in: MS §16.3; plan v19, chunk 26.
- **D146 (2026-12-09): a playtest server reads a create body naming no
  source, `{}`, as its own scenario; any other server refuses `{}`
  `invalid_request`; `create_request`'s schema admits `{}`** (wave 7,
  chunk 25's gap): the playtester knows the briefing, not the id. A
  fix on the wave branch before its gate, no new chunk. Call L98. Now
  in: MS §14.2, §14.5, §14.6; plan v20, wave 7.
- **D147 (2026-12-09): among the player commands, only `game state`
  prints local times; the others print UTC** (wave 7, chunk 25, as
  built): each command is one request and only the state document
  carries `utc_offset`. Call L99. Now in: MS §14.5.
- **D148 (2026-12-09): chunk 24's codes confirmed** (wave 7): a refused
  creation's codes; a stream cadence over a day `invalid_params`; `wait`
  and the stream lift the read deadline too; `forbidden_for_player` is
  the command line's own code, in no server response. Call L100. Now
  in: MS §14.2, §14.5, §14.6, §14.7.
- **D149 (2026-12-09): the playtest launcher writes `sandbox/briefing.md`
  from `scenario.yaml` (title, then `briefing`); the scenario folder has
  no briefing file** (wave 7, chunk 26's gap): one source, the text the
  player sees at `game_started`. A fix on the wave branch. Call L101.
  Now in: MS §16.3; plan v20, wave 7.
- **D150 (2026-12-09): the live log records the game's end (event
  `end`, status `ended`), closing the last running span** (wave 7,
  chunk 26's gap): otherwise an ended game's last span counts no real
  time. Revises D139's "the end not logged". A fix on the wave branch.
  Call L102. Now in: MS §14.2; plan v20, wave 7.
- **D151 (2026-12-09): the player's advice and the business observables'
  lines are fixed text of the catalogue generator; the registry
  documentation stays the source for registry entries only** (wave 8
  preflight, W8-a): no entry carries advice, and `customers`, `mrr`,
  `cash`, `unbilled` are no registry entries. Call L103. Now in: MS
  §16.4; plan v21, chunk 27.
- **D152 (2026-12-09): W8-a's other calls confirmed: the player
  reference leaves out components, objectives and ledger entry kinds;
  `archgm catalog` defaults to `--audience gm --format md`** (wave 8
  preflight): the spec's list; the state document and briefing describe
  those. Call L104. Now in: MS §16.4; plan v21, chunk 27.
- **D153 (2026-12-09): chunk 29's probe also checks that the session
  loads no skill or agent from the repository's `.claude/`; a
  repository-level leak (its `CLAUDE.md`, `.claude/`, project memory)
  moves the sandbox out of the repository, in chunk 29** (wave 8
  preflight): pre-ruled so the chunk need not block. Call L105. Now in:
  plan v21, chunk 29; MS §16.3 once the probe shows it applies.
- **D154 (2026-12-09): if the probe shows the playtester cannot read its
  skill's `reference.md`, the launcher appends the reference to the
  plugin copy's `player-cli/SKILL.md`; the settings stay as they are**
  (wave 8 preflight): the reference reaches it through the skill, and
  `rule_playtester_plays_blind` keeps its text. Call L106. Now in: plan
  v21, chunk 29.
- **D155 (2026-12-09): an oversized save in `POST /v1/games` is
  `too_large`, path `save`; a body over its cap `too_large` with no
  path, which is how a save over 16 MiB is refused in practice; no code
  change** (wave 7's record). Call L107. Now in: MS §14.2.
- **D156 (2026-12-09): a request field the API schema marks required is
  not checked for presence apart: an absent one reads as empty and is
  refused by its value's check (no `target`: `action_unavailable`); no
  code or schema change** (wave 7's record). Call L108. Now in: MS §14.6.
- **D157 (2026-12-09): D153 and D154 applied as chunk 29 built them;
  the sandbox (under the system's temporary directory) and Claude Code's
  own record of the session are left in place after a playtest** (wave
  8, chunk 29's probe): the sandbox holds the playtester's notes beside
  its report, and the temporary directory is cleaned by the system.
  Call L109. Now in: MS §16.3; topic draft agents.md.
- **D158 (2026-12-09): the playtester's session loads no MCP server: the
  launcher passes `--strict-mcp-config` (no `--mcp-config`) and sets
  `ENABLE_CLAUDEAI_MCP_SERVERS=false`; Claude Code's bundled skills stay**
  (wave 8, chunk 29's probe saw an account connector attach): least
  privilege; a wave fix on `v0.1-w8` before chunk 31's playtest. Call
  L110. Now in: MS §16.3; topic draft agents.md.
- **D159 (2026-12-09): §16.2's tuning note reads "end a scenario after a
  1st (past 00:00 on it)"** (wave 8, chunk 28): a game ending at 00:00
  on a 1st does not bill it (§6.1's exclusive `end`, §9.2), as
  `tuning.md` states. Call L111. Now in: MS §16.2; topic draft agents.md.
- **D160 (2026-12-09): the game master's catalogue's parameter tables
  carry a seventh column, Meaning (the parameter's own documentation),
  after W8-a's six** (wave 8, chunk 27): a GM choosing a value needs what
  it does. Call L112. Now in: the W8-a atom at the sync.
- **D163 (2026-12-09): the game image's references are generated in its
  build stage by `archgm catalog` with `make generate`'s arguments;
  `.dockerignore` keeps `.claude/` (and `.agent/`) out whole** (wave 9
  preflight, W9-b): deterministic output, nothing of the agents' tree
  in the context; `image-check` compares them with the committed files.
  Call L113. Now in: MS §5.7; plan v23, chunk 32.
- **D164 (2026-12-09): `image-check` publishes on a free loopback port
  with `ARCHGM_PUBLIC_ADDR` set to it; a user publishing on another
  port does the same, and points the client there with
  `ARCHGM_SERVER`** (wave 9 preflight): the Host check accepts only the
  public address. Call L114. Now in: MS §5.7; plan v23, chunk 32.
- **D165 (2026-12-09): `image-check`'s fixture scenarios reach the image
  by a read-only bind mount over `/game/scenarios`
  (`testdata/scenarios/valid/`, `idle-run-won`); without a folder it
  plays the image's own `first-server`** (wave 9 preflight): no second
  build context, and the release gate checks the image as shipped.
  Call L115. Now in: plan v23, chunk 32.
- **D166 (2026-12-09): a `=nodata` condition is false until the game's
  first minute has ended; a rule on no data set at the start waits for
  the first sample** (wave 9, chunk 30's finding): a metric not yet
  reported has not stopped arriving, and an alert that fires during
  warm-up is noise that teaches acknowledging without looking. Call
  L116. Now in: MS §14.3; plan v24, wave 9's fix.
- **D167 (2026-12-09): the playtester's settings allow file writes in
  the sandbox by one `Edit(./**)` rule; `Write(./**)` is dropped, every
  deny kept** (wave 9, M5's session log): Claude Code matches every
  file-writing tool against `Edit` rules and no file check against a
  `Write` rule, so the file says what it does. A wave fix before the
  gate, the probe run again. Call L117. Now in: MS §16.3; plan v25.
- **D168 (2026-12-09): the launcher records the session's cost in
  v0.2, not v0.1; M5's cost stands as the estimate from Claude Code's
  session record, so stated in the release notes** (wave 9, M5): no
  playtest runs again in v0.1, and a launcher change now would ship
  untried on a real session. Call L118. Now in: MS §22; plan v25,
  release gate.
- **D169 (2026-12-09): a player command after the game's end still
  needs `--game` (D143 kept); the playtester's skills say so** (wave 9,
  M5's playtester tripped on it): "the game last played" is state no
  stateless client holds. A wave fix (skill text) before the gate.
  Call L119. Now in: MS §16.3; plan v25.
- **D170 (2026-12-09): v0.1 moves to Go 1.27.5 before the release gate:
  `toolchain go1.27.5` and both `FROM` lines on the vetted 1.27.5 digest,
  in one change; the golden replays must not move** (wave 9, G8's
  post-change check): 1.27.5 fixes two denial-of-service flaws the
  server reaches (CVE-2026-97048, CVE-2026-97050); fixing beats asking
  the owner to accept a risk. Call L120. Now in: MS §5.3, §5.5–§5.7;
  plan v25 (G8's pins, wave 9's end fix).
- **D171 (2026-12-09): G6 cleared: the owner accepts every delegated
  call (review.md §7, §8: L1–L120) and the rulings D128–D170 as built,**
  D166 (a no-data rule waits for the first minute) and D168 (the
  playtest's cost an estimate in v0.1, recorded by the launcher in v0.2)
  included; kinks go to v0.2. The owner's end review, in their words:
  "globally agreed … v0.1 lay the groundwork, kinks will be worked out
  later". Now in: review.md §8; plan v26, G6.
- **D172 (2026-12-09): the playtester's isolation is by construction and
  trust, not a security boundary; the owner trusts the playtester not to
  try to escape.** `rule_playtester_plays_blind` takes the proposed
  wording (nothing reaches the session beyond what the launcher hands it)
  and says so; `rule_player_only_mode` takes its proposed wording
  (without `ARCHGM_SERVER` a player command is refused, never sent to
  the default address; `forbidden_for_player` is the command line's own
  code). G6. Now in: MS §16.3 ("Playing blind"), §14.5.
- **D173 (2026-12-09): agent, skill, script and Dockerfile files carry no
  ATD links;** `@spec-link` / `@test-link` go in Go code, and the
  business intent those files serve stays in the atoms. The owner, G6.
  A process rule with no spec section: this entry is its home.
- **D174 (2026-12-09): the owner authorises promoting v0.1's atoms to
  STABLE, and `contract_arch_gm` with them** (the documentalist's
  release work). The owner, G6: "you may promote".
