# v0.1 — owner review register

> **Archived 2026-12-09.** v0.1 is released: its release gate passed and the owner's end review (G6) cleared every call (spec D171). Live summary: [the v0.1 master spec](../../versions/v0.1/master-spec.md). Relative links were written from `specs/versions/v0.1/`.

Status: for the owner, 2026-12-07; rulings applied in the revision of
2026-12-08 (§7). Items the rulings superseded are marked, not deleted.
Closed 2026-12-09 by the owner's end review (G6, spec D171–D174).

The v0.1 spec was written under your delegation ("use best judgement and
proceed; keep track of the questions and recommendations"). This page
lists every call made in your stead, ranked by how much it matters and how
costly it is to undo once code exists, then the places where the spec
departs from `docs/`, then recommendations and the questions still open.

**How to answer.** For each item: *agree*, *change to …*, or *discuss*.
Silence on an item is read as agreement once the build plan is written.
Each item names its decision (`D#`, in [../../decisions.md](../../decisions.md))
and the spec section that states it.

**Reversal cost** — *low*: a parameter or a paragraph; *medium*: a module
reworked, tests and goldens regenerated; *high*: pervasive in the code,
expensive after the first build waves.

## 1. Judgment calls, ranked

| # | Call | Reversal | Ref |
|---|---|---|---|
| 1 | Determinism by explicit float rounding plus an analyzer, not fixed point | high | D7 |
| 2 | The CLI is stateless: every `game` command replays the save. *Superseded: live play in the server (D41).* | medium | D24 |
| 3 | `run --until` may watch visible metrics, for free. *Superseded: player alert rules (D43); authors keep stop conditions (D45).* | medium | D24, O6 |
| 4 | Events declare `expect: felt \| unnoticed`; the validator checks it by ablation | low | D19, D20 |
| 5 | Churn hazard linear in the satisfaction shortfall, and the customer defaults. *Revised: active time, two causes, new defaults (D48).* | low | D13, D14, O5 |
| 6 | A crash is visible only as "no data" in the box's metrics; no crash notice | medium | D23 |
| 7 | All money settles on the 1st; mid-month joiners pay from the next 1st | low | D16 |
| 8 | The playtester's blindness rests on a sandbox, settings and the CLI, not on sealing. *Superseded: the game is held by a playtest server outside the sandbox (D47).* | low | D28 |
| 9 | Server-sent events instead of WebSocket for the stream | low | D25 |
| 10 | Out-of-memory restarts a box (a mechanic the roadmap did not list) | low | D11 |
| 11 | Resize takes the box down for its boot time, and applies to the database too | low | D12 |
| 12 | Scenarios authored in strict YAML; schema defined in Go | medium | D5, D6 |
| 13 | A local HTTP server ships in v0.1, before any UI. *Now where every game runs (D41), with guards (D46).* | low | D25 |
| 14 | Objectives: `customer_count` is judged at an instant; the game ends at the first failure. *Revised: an `unresolved` status, failures on one tick ordered (D49).* | low | D18 |
| 15 | The player's basic host metrics: free, every box, one-minute resolution, 14 days | low | D23 |
| 16 | Bankruptcy when the balance goes below minus the overdraft (zero survives) | low | D17 |
| 17 | One branch, nothing sealed, in v0.1 | low | D31, O7 |
| 18 | Claude Code only; no OpenCode dialect | low | D30 |
| 19 | Performance budget, and no macro-step or snapshots until measured. *Revised: load-and-resume replaces the per-command budget; reference machine (D52).* | low | D33 |
| 20 | Personas proposed: U1 Learner primary, U2 Teacher-Author, U3 Curious Player | low now, high once v0.2 is designed | D38, O1 |
| 21 | Format version changes only on incompatible change | low | D5 |
| 22 | v0.1 accepts one topology, though the format is general | low | D37 |
| 23 | Own PRNG (xoshiro256\*\*), not `math/rand/v2` | low | D8 |
| 24 | Pause exists in the engine; no speed drop on alerts in v0.1. *Superseded: no pause, alerts drop to x1 (D42, D43).* | low | D35 |
| 25 | Currency is scenario-declared, default USD | low | D34 |
| 26 | Dependencies: standard library plus one YAML parser (and `x/tools` for the analyzer) | low | D36 |
| 27 | Scenario span limited to 366 days in v0.1 | low | D33 |
| 28 | No narrative "message" events in v0.1; the briefing is the only story text | low | D19 |

### 1. Determinism: explicit rounding, not fixed point (D7)

- **Options.** (a) Fixed-point integers for all state and all
  arithmetic. (b) `float64`, with every product explicitly rounded
  (`float64(a*b)`, which the Go spec says prevents fusion), only exact
  `math` functions, an in-repo `exp`, integers for money and counts, and a
  static analyzer enforcing the rules. (c) Floats with no rule, relying on
  tests.
- **Choice: (b).** Checked against the Go 1.24 toolchain installed here:
  the arm64 backend fuses `a + x*y` into `FMADDD` automatically, amd64
  does not, and `math.Exp`/`math.Log` have per-architecture assembly. So
  (c) would break replays across machines, as the concept notes feared.
  (a) gives the same guarantee but needs fixed-point Erlang C, Apdex and
  customer code; (b) keeps readable formulas and makes the rule
  mechanically checkable. Golden replays on both architectures are the
  end-to-end proof.
- **Undo cost: high** once the model code exists; cheap now.

### 2. Stateless CLI: every command replays (D24)

- **Options.** (a) The test agent talks to a running server; the CLI is a
  thin client. (b) Each CLI command loads the save, replays to its tick,
  acts, writes the save back. (c) (b) plus a state snapshot cache.
- **Choice: (b), with (c) only if measured too slow.** No server
  lifecycle for an LLM agent to manage, the save file *is* the game, and
  every command is a replay test. Cost: one replay per command (budget:
  ≤ 5 s at the end of a 60-day game). The HTTP server exists anyway for
  the UI.
- **Undo cost: medium** (adding (c) is contained because the canonical
  state encoding exists for hashing).
- **Superseded (owner, 2026-12-08):** (a), with no agent-driven clock;
  applied as D41, D42, D44 and D45 (§7).

### 3. Free watches on visible metrics (D24, O6)

- **What.** `archgm game run --until app.cpu=nodata` stops the game the
  minute the server's metrics go blank. Without it, the test agent would
  have to poll minute by minute through six weeks of game time.
- **Tension.** The concept is that seeing costs money and that without
  monitoring the game does not slow down (P3). Watches only read what the
  player can already see (a person staring at the gauges would notice the
  same gap), and they stop a headless run rather than slowing live play.
  But they make the vigilant player perfectly vigilant, which flatters
  viability.
- **Choice:** allow them in v0.1; decide in v0.6, when alerting becomes
  something the player buys, whether they stay (open question O6).
- **Undo cost: medium** for the test agent's procedure; low for the engine.
- **Superseded (owner, 2026-12-08):** watches become the player's alert
  rules, persistent and stateful (D43); O6 now asks whether basic alerts
  stay free in v0.6.

### 4. `expect: felt | unnoticed` (D19, D20)

- **What.** The roadmap asks the validator to check that "every event
  fires and is felt", and the same roadmap's simplest scenario has a crash
  at night that goes unnoticed. These contradict.
- **Choice.** Each event declares its intended effect; the validator
  checks the declaration by running the scenario with and without the
  event: unnoticed means satisfaction, customers and cash bit-identical;
  felt means satisfaction differs by at least 0.01 or customers differ;
  anything in between is rejected as ambiguous.
- **Why.** It checks the GM's teaching intent, both ways, and exact
  equality is meaningful in a deterministic engine.
- **Undo cost: low.**

### 5. Churn form and customer defaults (D13–D15, O5)

- **What.** The research's churn hazard is exponential in the shortfall;
  with its suggested sensitivity, an hour-long outage costs about a tenth
  of a customer out of ten, and a large sensitivity is hard to tune.
- **Choice.** Hazard = base rate + a maximum dissatisfied rate times the
  shortfall below a threshold (linear, capped). Defaults: fall time 1 h
  and rise time 72 h of active use, threshold 0.7, base 3%/month,
  10%/day at zero satisfaction. Resulting orders of magnitude for ten
  customers: a 3-minute outage costs nothing, 30 minutes about 0.4
  customers, one hour two or three, a day most of them.
- **Your call.** Whether those magnitudes feel right for the lesson. They
  are scenario parameters, so the GM can tune per scenario; the first
  playtests will calibrate the defaults (O5).
- **Undo cost: low.**
- **Revised (2026-12-08):** the magnitudes above were off (mechanics
  review §3), and M2, M3 and the new `initial` change them; the new table
  is in the master spec §8.3 (D48, §7 item 2).

### 6. A crash shows only as missing metrics (D23)

- **What.** The player never sees "server down". The basic host metrics
  agent runs on the box and dies with it, so the CPU and memory gauges go
  blank from the first full minute of the outage. No notice is emitted for
  a crash, an OOM or a recovery; actions do not reveal it either (restart
  is offered whether the box is up or down).
- **Why.** Faithful to "seeing costs money" and to monitoring that fails
  with what it watches (v0.6's lesson starts here), and it keeps a hint
  available so the scenario is winnable without monitoring.
- **Alternative.** A provider "instance status" (a free cloud console
  field) visible to the player. Rejected for v0.1 as too generous; could
  come back as a sensor.
- **Undo cost: medium** (it shapes the first scenario and the test
  agent's play).

### 7. Everything settles on the 1st (D16)

- **Choice.** Subscriptions, last month's hosting (pro-rated to the
  second) and recurring expenses all post at 00:00 UTC on the 1st. A
  customer who joins mid-month pays nothing until the next 1st (a trial,
  in effect); one who leaves is not refunded. Hosting is billed even while
  a box is crashed.
- **Departs from** the time-model's realistic timing (signup and
  anniversary billing, cloud bill on the 3rd, payroll at month end),
  which the roadmap schedules for v0.3. The ledger keeps meters, lines and
  entry kinds so v0.3 adds rules rather than reshaping it.
- **Undo cost: low.**

### 8. The playtester plays blind by convention (D28)

- **What.** The test agent runs in its own Claude Code session, in a
  sandbox with only the briefing and a save, under
  `ARCHGM_PLAYER_ONLY=1` (the CLI refuses the omniscient view and the
  validator) and settings that deny reading the scenarios. The save in
  its sandbox still embeds the scenario, events included; a determined
  agent could decode it.
- **Choice:** accept this honest-agent model for v0.1; the report
  records that it played blind. If a playtest is ever found to have used
  hidden knowledge, seal the save or serve the game from a process the
  agent cannot read.
- **Undo cost: low.**
- **Superseded (owner, 2026-12-08):** the game is now served from a
  process the agent cannot read; the sandbox holds no save (D47).

### 9. SSE instead of WebSocket (D25)

- **Departs from** the README and P11 ("HTTP/WebSocket API").
- **Why.** The stream flows one way; actions are POSTs. Server-sent
  events need no dependency, reconnect with the last sequence number, and
  pass proxies. The messages are transport-neutral; a WebSocket transport
  can be added beside SSE if the v0.2 UI wants one.
- **Undo cost: low.**

### 10. OOM restarts a box (D11)

- **What.** Not in the roadmap's v0.1 list. Memory = baseline + requests
  in flight × memory per request; above RAM, the box restarts (invisible
  but for the metrics gap).
- **Why.** Without it, RAM (part of every size) and the visible mem%
  would mean nothing; with it, a slow database can exhaust the server's
  memory, which is the first cascade the game can show.
- **Undo cost: low** (one rule; can be disabled by a component default).

### 11. Resize costs downtime, and applies to the database (D12)

- **What.** Resizing takes the box through a `boot_time` restart, as a
  stop-and-start resize of a cloud machine does; resizing in business
  hours is felt. The roadmap says "resize the server"; v0.1 allows any box
  the scenario lists, so the database too.
- **Undo cost: low.**

### 12. Strict YAML, schema in Go (D5, D6)

- **Options.** YAML or JSON for authoring; JSON Schema or Go types as
  the authority.
- **Choice.** YAML for authoring (an LLM writes it, you review it:
  comments, multi-line briefings), restricted to a safe subset (no
  anchors, tags, unknown fields); canonical JSON for hashing and saves;
  the Go types and registry parameter specs are the authority and the
  JSON Schema is generated from them and checked in CI. Numbers are read
  from their text, money as decimal strings, so no float ever enters
  through a file.
- **Undo cost: medium** once scenarios exist.

### 13. An HTTP server in v0.1 (D25)

- **Why.** The roadmap's v0.1 has speed (ticks per real second), which
  only means something with a live consumer, and a stream the v0.2 UI
  will read; building and testing the server now proves both before the
  UI. It is a thin layer over the same session API as the CLI, and the
  test suite checks that both produce identical saves and streams.
- **Alternative.** CLI only in v0.1, the server in v0.2. Smaller v0.1;
  the stream design would then be untested until the UI.
- **Undo cost: low** (it can be deferred without touching the engine).

### 14. Objective semantics (D18)

- `customer_count {at_least, on}` is judged at one instant (default the
  end), which covers both "reach 20" and "keep at least 8".
  `keep_cash_above` is judged after every cash batch. `survive` is met at
  the end. The game ends at the first failed objective, not at the end.
- **Undo cost: low.**

### 15. Free basic host metrics (D23)

- Every box has CPU% and memory% at one-minute resolution, 14 days of
  history, free and not removable: the roadmap's "CPU% and mem% only",
  modelled as a hosting provider's basic metrics. v0.6 adds paid sensors
  beside it. Whether v0.6 makes even these paid is v0.6's call.

### 16. Bankruptcy below minus the overdraft (D17)

- The roadmap says "bankruptcy at zero"; the spec reads it as "the game is
  lost when a payment leaves the balance below zero" (time-model §4.4):
  exactly zero survives. A scenario can grant an overdraft.

### 17. One branch, nothing sealed (D31, O7)

- db_audit_gm's `dev`/`main` split and sealed `gm/` folder protect
  players who play from a clone. v0.1's only players are you and a
  sandboxed agent, so v0.1 has one branch. When scenarios reach students
  as files, this comes back (O7).

### 18. Claude Code only (D30)

- No OpenCode dialect in v0.1; the agent prose avoids Claude-Code-only
  idioms so a port is mechanical. Only the playtest launcher is
  Claude-Code-specific.

### 19. Performance budget (D33)

- 2 µs a tick for the v0.1 topology (ceiling 10 µs); full validation of
  the simplest scenario ≤ 60 s; one CLI command ≤ 5 s at the end of a
  60-day game; x10,000 achieved at ≥ 95%. The quiescent macro-step and
  state snapshots are built only if the measurement misses these.

### 20. Personas (D38, O1)

- Proposed from your statements of 2026-12-07, with no research behind
  them: **U1 the Learner** (primary; a student or junior developer, on a
  laptop, alone or in class), **U2 the Teacher-Author** (you), **U3 the
  Curious Player** (the public). v0.1 serves U2 fully and lays the ground
  for U1. Needs your confirmation before the v0.2 UI is designed; the
  UI/UX tree is waiting on it (ux Q2).

### 21–28. Smaller calls

- **21 (D5).** The format version changes only on an incompatible change;
  additions (new kinds, optional blocks) never bump it. The
  [extension-points](../../extension-points.md) table finds no planned
  version that needs a bump before v1.0.
- **22 (D37).** The format describes any boxes and links; the v0.1
  engine accepts only segment → server → database.
- **23 (D8).** xoshiro256\*\* with SplitMix64 seeding, written in the
  repository, one stream per key (`event:<id>`), so the streams never
  depend on a standard-library change.
- **24 (D35).** Live sessions can pause (the engine needs it for headless
  play anyway); whether the UI lets a player pause is your open question
  Q6 (O3). No drop to x1 in v0.1: there are no player alerts yet (Q7,
  O4). *Superseded (owner, 2026-12-08): no pause, x1 minimum, alerts drop
  to x1 (D42, D43).*
- **25 (D34).** Currency declared per scenario, default USD, the
  research's price basis; EUR is one field away.
- **26 (D36).** `go.yaml.in/yaml/v3` (the maintained continuation of
  `gopkg.in/yaml.v3`) and `golang.org/x/tools` for the analyzer only;
  both go through the dependency check at the first build.
- **27 (D33).** Scenarios up to 366 days until the macro-step exists.
- **28 (D19).** No event that only shows text: an event must have an
  effect the validator can check. Story text lives in the briefing.

## 2. Where the spec departs from `docs/`

`docs/` is the input record and was not edited. These are the places it
and the spec now disagree; the spec wins for v0.1 if you agree.

| `docs/` says | The spec says | Item |
|---|---|---|
| Roadmap v0.1: the validator checks that "every event fires and is felt" | each event declares felt or unnoticed, and is checked against it | 4 |
| Research customer-model §7.4: churn hazard exponential in the shortfall | linear, capped | 5 |
| Time-model §4.4: self-serve pays at signup and each anniversary; cloud bill on the 3rd; payroll at month end | all on the 1st in v0.1 (the roadmap already defers realistic timing to v0.3) | 7 |
| README, overview, P11: HTTP/WebSocket API | HTTP + server-sent events | 9 |
| Roadmap v0.1 catalogue: "resize the server" | resize any box the scenario allows, with downtime | 11 |
| Roadmap: "bankruptcy at zero" | lost below zero (minus any overdraft) | 16 |
| Research customer-model §7.6: τ\_down, τ\_up as engine constants | scenario parameters with engine defaults | 5 |
| README: "at x1 to x1000 speed" | x1 to x10,000 and "run until" (already settled in C22; the README predates it) | — |

## 3. Recommendations

1. **Confirm the personas** (item 20) before v0.2's design starts.
2. **Decide the arm64 runner** (O2): a hosted arm64 runner if the plan
   includes one, else QEMU from day one.
3. **Read the first playtest report with O5 in mind:** if outages cost
   too few or too many customers, adjust the defaults before more
   scenarios are written on them.
4. **Update the README's speed range and "WebSocket"** wording, if you
   agree with item 9 (the README is yours; the spec did not touch it).
5. **At the first build,** have the dependency check run on the two
   modules and write the project's `.tech`.
6. **After your review,** hand the master spec to the documentalist for
   ingestion into the project's declared intent (the repository has an
   ATD configuration), alongside the build plan.
7. **Keep v0.1's scope as is.** The tempting additions (narrative events,
   an instance-status sensor, retries) all have a planned home in a later
   version ([extension-points](../../extension-points.md)).

## 4. Questions still open

| # | Question | Needed by |
|---|---|---|
| ~~O1~~ | ~~Personas: primary persona and its context of use~~ Settled 2026-12-08: students, then CS teachers, then players; no grading | — |
| O3 | ~~May the player pause? (concept notes Q6)~~ *Closed 2026-12-08: no pause (D42).* | — |
| O4 | ~~Alert lifecycle after the drop to x1~~ *Settled (D43); still open: how the UI notifies the player (concept notes Q7, ux Q5)* | v0.2 |
| O6 | ~~Do free watches survive paid alerting?~~ *Reworded: do basic alerts stay free in v0.6?* | v0.6 |
| O8 | Does closing the UI leave the game? (new, 2026-12-08) | v0.2 |
| O7 | How scenarios are kept from students who have the files | v1.0 at the latest |
| O2 | arm64 CI: native or QEMU | first build |
| O5 | Calibration of the customer defaults | after the first playtests |

## 5. Independent reviews

- **Business mechanics** (2026-12-08): each mechanic (satisfaction,
  churn, acquisition, revenue and costs, cash and objectives) reviewed
  by an independent agent: [mechanics-review.md](mechanics-review.md).
  All five are sound enough to build. Six decisions (M1–M6) await the
  owner there.
- **Global review** (2026-12-08): [global-review.md](global-review.md).
  Not ready for a build plan until the revision defines what replaces
  the stateless CLI under the rulings (live API, alert rules, joining
  and leaving, a deterministic path for authors); no design flaw. Two
  decisions (G1–G2) await the owner there.

## 6. Owner rulings

Recorded as the owner answers; the spec-writer applies them in one
revision once the register has been gone through. *Applied in the
revision of 2026-12-08; its own calls are in §7.*

### 2026-12-08

- **Item 1 (D7), agree.** The owner defers to the recommendation.
- **Item 2 (D24), change: the game runs live in a server, the agent
  joins it.** The owner's concern was scale ("disk heavy"). The save
  itself stays a few tens of kB; the real cost of replay-per-command is
  CPU, growing with game length × map size (about 40× from the first
  scenario to a year-long, twenty-box game). Ruling:
  - The game runs in `archgm serve` at a speed the player sets; the CLI
    becomes a thin client of it. Actions are stamped with the tick they
    land on, so the save still replays exactly. Full replays move to the
    tests.
  - **No agent-driven clock.** The test agent plays like a human: it
    sets the speed and its own alerts. Running at x1000 means trusting
    the system or having alerts to wake you; missing an event is a
    player failure, not a scenario defect.
  - Consequences to apply:
    - player-set alerts move into v0.1, at least on the free basic
      metrics (the `run --until` conditions become persistent alert
      rules); an alert drops the speed to x1 (C6, C28);
    - the CLI needs a blocking wait ("until an alert fires or the game
      ends"), so the agent waits instead of polling;
    - item 3 (free watches) and item 8 (blindness) change: watches are
      now alert rules; a game held in a process the agent cannot read seals
      the scenario for free;
    - O3 (pause) and O4 (alert lifecycle) are now needed in v0.1, not
      v0.2.
- **Playtest attempts: up to 3 to 5 games per playtest** (the spec had
  at most three). With the same seed, games after the first know what
  is coming, so the report separates the first, blind game from the best
  of N.
- **O3, settled: no pause** (concept notes C31). x1 is the minimum
  speed; the only pause is leaving the game, which stops it until the
  player comes back. The engine keeps its internal "stopped" state for
  that and for headless runs; no client may set speed 0. This removes
  speed 0 from `PUT /speed` and the paused-at-start of live sessions:
  a new game waits for its player to join, then runs at x1 at least.
- **O4, partly settled: an alert notifies the player and sets the speed
  to x1** (C32). Later, alert policies (v0.6 with monitoring) choose the
  reaction, including keeping the speed. Still open: how the player is
  notified (the agent: the blocking wait returns; the UI: v0.2).
- **O4, further: an alert has a state** (C33). **Industry terms**
  throughout (owner's ruling): "alert", not "alarm", in the spec, the
  API and the game. The *alert rule* is the trigger the player defines;
  the *alert* is its state.
  - **firing** when the trigger becomes true: notify, drop to x1;
  - **resolved** when the trigger goes false (it can fire again);
  - **acknowledge:** keeps firing, no more notifications, cannot fire
    again until it has resolved;
  - **delete the rule:** the alert resolves; setting the rule again is
    up to the player. Basic alerts have no pause.
  - **While any alert is firing and unacknowledged, the speed stays at
    x1;** acknowledging it or deleting its rule releases the speed
    (owner: agreed).
  - **Timed silences** (pausing a rule for a while) are a feature of
    bought monitoring tools (v0.6), not of basic alerts (owner).
  - Creating and deleting a rule and acknowledging an alert are player
    actions, so they go in the save's action log and replay exactly.

### 2026-12-08, on the reviews

Business mechanics ([mechanics-review.md](mechanics-review.md) §2):

- **M1, agree:** bankruptcy cannot happen in the first scenario; say so
  in its notes; GM guidance on a reference P&L and a founder salary for
  scenarios meant to teach cost; the validator reports the lowest
  balance and the runway at zero customers.
- **M2, agree:** dissatisfaction churn builds up in active time only;
  base churn stays on the calendar.
- **M3, change:** reviving a service is what ad campaigns (marketing
  pushes, v0.3) are for. A few loners may still come in on their own,
  but 20% of sign-ups is too high. Apply: a small share of sign-ups
  independent of satisfaction, a segment parameter whose default is
  well below 20% (5% proposed), calibrated with O5.
- **M4, no change:** the first scenario is the most basic one; it only
  has to validate the whole stack as it exists. "At least 8 customers
  at the end" stays. **Testing principle** (concept notes C34): full
  scenarios are not run at every milestone; dedicated runs check the
  game as a whole every few milestones; automated tests stay to the
  point.
- **M5, agree:** in v0.1 growth levels off before it overloads the
  server; the capacity lesson comes with v0.3's marketing pushes.
- **M6, change: the scenario must be solvable, not solved perfectly on
  the first try** (concept notes C35). Learning from one game to the
  next is the point. Viability is a win in any of the allowed games
  (3–5); the report still gives the first, blind game separately, and
  flags an event the playtester dodged with foreknowledge (an event
  that fired without effect), so a later score baseline is not set by
  a dodge.

Global review ([global-review.md](global-review.md) §1): **G1 and G2,
agree** (owner, confirmed explicitly after first being taken as
recommended): keep "run until" as the fastest speed; stepping for
authors only.

### 2026-12-08, on the vision

- **O1 settled, item 20 agreed with an order:** students first, CS
  teachers second, players at large third; teachers do not grade with
  the game (concept notes C39).
- The post-mortem at the end of a game is generated procedurally from
  the replay, never by an LLM (C38); eras come after v1.0 (C37).
- **The Vision atom is approved** (`vision_arch_gm`, STABLE). The ATD
  CONTRACT atom is bound to a version: it is created with v0.1, when the
  documentalist ingests the approved master spec.

### 2026-12-08, delegation

The owner delegates the rest of v0.1's preparation ("handle remaining
points and finish preparing v0.1"). Under this register's rule, the
revision's new calls (§7) stand unless a later review changes them;
every further call is logged here for the owner's end review. The
sequence: a second global review of the revised spec and a dependency
check; the spec-writer settles their findings; the build plan; a review
of the build plan; the documentalist ingests the master spec into ATD
atoms, the CONTRACT atom included.

### 2026-12-08, no ARM

- **ARM dropped entirely** (concept notes C41), superseding the ruling
  below: the game is hosted on a server that will not change processor
  type, replays are read from the server, and local builds are for
  development. No ARM tests, no QEMU, no kickstart run; the
  cross-architecture arithmetic discipline (D7's explicit rounding,
  `detmath`, the `detfloat` checker) goes with it. **Call made under
  the delegation (L-numbered by the spec-writer):** one guard replaces
  it, the build pins `GOAMD64=v1`, since higher x86-64 target levels let
  the compiler merge multiply and add and would break replays between
  builds. Reversal cost: low now (no code), high once a release is
  hosted on another processor type.

### 2026-12-08, ARM tests (superseded by "no ARM" above)

- **ARM tests run only with the whole-game checks** (concept notes C40),
  not per chunk and not per push. This supersedes L13's per-push arm64
  CI and L17's per-chunk arm64 runs. The owner installs
  `qemu-user-static` (gate G7). Kept: the `detfloat` checker on every
  change, and chunk 1's one-off check that Go 1.27.4 fuses multiply-add
  on arm64 (the owner accepted it as a one-shot test). v0.1 also gets
  one early arm64 run of the test suite and golden replays, as a
  kickstart (owner: "a one off for this version").

## 7. Revision of 2026-12-08: new calls

The revision that applies §6 and the two reviews made these calls in
your stead, under the standing instruction for delegated work. Ranked
by how much they matter, then by how costly they are to undo once code
exists. Each names its decision and the master spec section (MS) that
states it. As before: *agree*, *change to …* or *discuss*; silence reads
as agreement once the build plan is written.

| # | Call | Reversal | Ref |
|---|---|---|---|
| 1 | How live play works inside the server: the game's goroutine runs ticks in batches of at most 10 ms of real time; a player's request is applied between two batches, at the tick then reached; `step` is the only code that moves the clock; the speed is not game state (not in the save or the hash) | medium | D41, MS §14.2 |
| 2 | Dissatisfaction churn in active time only (M2) **with its rate rescaled**: `dissatisfied_per_day` 0.10 becomes `dissatisfied_per_active_day` 0.30, so an outage costs what it did before M2 | low | D48, MS §8.3 |
| 3 | Alert rule details: conditions on box metrics, no data, customer counts, MRR, cash and unbilled hosting; a threshold against no data is false; evaluated at minute ends, cash batches and on creation; at most 32 rules; `rule_exists` instead of silent replacement; alert actions are engine actions, outside the registry and the actions listing | medium | D43, MS §14.3 |
| 4 | The author path is a separate `archgm author` command family stepping save files; the server has no stepping endpoint at all | medium | D45, MS §14.5, §14.8 |
| 5 | A game nobody has joined answers reads but refuses actions, alert actions and speed changes; joining always resumes at x1 | low | D41, D42, MS §14.2 |
| 6 | Run until is `max` with a bound (an instant, default the end of the month), after which the speed returns to x1 and `wait` returns `until_reached` | low | D42, MS §14.2, §14.4 |
| 7 | The wait: default timeout 60 s, at most 300 s; returns at once if an alert is already firing and unacknowledged | low | D44, MS §14.4 |
| 8 | Playtest: 5 games by default (3 to 5); the playtester creates its own games within the server's budget; the verdict and the dodged events come from the saves, read by the launcher, not from the agent's report; the reference solution is the first won game without a dodge | low | D47, MS §16.3 |
| 9 | Test tiers under C34: every push runs targeted tests on synthetic scenarios of a few days (the end-to-end test uses a two-day scenario); the whole-game checks run by hand every few milestones, once for v0.1's acceptance and after a model change; live tests use an injected clock | low | D52, MS §17 |
| 10 | The reference machine for budgets is your development machine; CI prints timings but never fails on them | low | D52, MS §17.4 |
| 11 | Saves written also at every daily checkpoint (beyond actions, leave and end), in `.archgm/` by default; the server reloads unfinished games at start; a live log of joins, leaves and speed changes beside each save | low | D41, MS §14.2 |
| 12 | Server guards: `--author` replaces `--allow-omniscient` and also gates save upload and scenario documents; request bodies must be JSON; a player may delete their games (not on a playtest server) | low | D46, MS §14.6 |
| 13 | Customers not won are told to the player too, in the end result (not only in the omniscient view): the game is over, nothing is spoiled | low | D50, MS §11.6 |
| 14 | Validator: an extra **healthy run** (no event); the settle level is satisfaction's mean over its last seven days; new warnings: bankruptcy impossible, a felt event after the last 1st, `apdex_t` under five times the healthy response time, healthy Apdex under `adequacy` | low | D50, MS §12 |
| 15 | Zero-amount ledger entries are kept (a line of the bill); only two-decimal currencies in v0.1; money ranges set so every product fits | low | D49, MS §9 |
| 16 | Go 1.27 pinned rather than 1.26 (1.26 leaves support in February 2027, likely during the build) | low | D51, MS §5.5 |
| 17 | The arithmetic rules cover `validate`, `view`, `avail`, `session` and `stream`; the wall-clock pacing lives in a new `live` package outside them; a new `client` package for the player commands | low | D51, MS §5.1, §6.5 |
| 18 | The error-weighted sum is added to the minute integrals now, as the mechanics review advised, though nothing in v0.1 shows it to the player | low | MS §7.4 |
| 19 | A player restart or resize during an out-of-memory restart replaces it (it is now offered then) | low | D53, MS §11.3 |
| 20 | Save status `running` renamed `in_progress`, since a saved live game is never running on disk | low | MS §15.1 |

### Notes on the calls that matter most

- **1.** The alternative, one tick per request round trip, would let a
  slow client hold the clock, which the ruling forbids. 10 ms bounds how
  late an action lands (100 ticks at x10,000) and keeps reads consistent
  (always between two ticks).
- **2.** With the old rate applied only in active time, churn falls to
  about a third: a player who fixes the crash only the next morning keeps
  11 customers instead of 7, and even a crash never fixed leaves 6. The
  rescaled rate gives back the reviewed magnitudes (1 h: 2 lost; never
  fixed: all) and removes the Friday-versus-Monday difference, which was
  M2's point. The figures come from the spec-writer's own minute-level
  script of the model (not the reviewers', which are not kept); they
  agree with the reviewers' figures for the old model. To calibrate with
  O5.
- **3.** Alerts on MRR and unbilled hosting are not in the rulings; they
  cost nothing and a business owner would set them. Replacing a rule by
  setting it again was rejected: it would silently reset a firing alert.
- **8.** The owner's M6 ruling (viable in any allowed game) is applied,
  not the global review's earlier "only a win in the first, blind game"
  (§3 of that review), which the ruling overrides.
- **9.** "Every few milestones" is left to you: the spec says the
  whole-game checks run by hand, at your call, plus once for v0.1 and
  after each model change.

### What the revision changed in the first scenario

With the revised defaults the first scenario still behaves as briefed
(MS §18.3): the idle run ends with one or two customers (lost), a
3-minute reaction keeps 14. But a player who reacts only the next
morning ends with about 8, exactly the objective: won or lost by one
customer depending on the drawn crash time. M4 keeps the bar; the
scenario's notes say so.

### Not applied, or applied differently

- **The global review's "topic drafts marked superseded":** marked as
  *feeding* the master spec instead, as the revision brief asked; the
  master spec is authoritative either way.
- **The arm64 fusion check on Go 1.27** could not be done: the machine
  has Go 1.24.4 (out of support) and nothing was installed. It is a
  first-build task (MS §5.5). With `GOTOOLCHAIN=auto`, the first build
  will fetch Go 1.27 from `go.mod`'s `toolchain` line.
- **The mechanics review's measured figures** (its §3) describe the model
  before M2, M3 and the new starting values; the master spec carries new
  figures instead (call 2).

## 8. Calls made during the delegated preparation

Logged for the owner's end review (delegation of 2026-12-08, §6).
**Accepted at G6 (2026-12-09):** every call of §7 and of this table
(L1–L120), as built (spec D171).

| # | Call | Reversal | Why |
|---|---|---|---|
| L1 | **YAML parser: `go.yaml.in/yaml/v4` v4.0.0 instead of v3.** | low (no code yet) | Dependency check of 2026-12-08: both clean. v3 is now "frozen, security fixes only"; parser bug fixes (panics, hangs: the risks of untrusted scenario input) go to v4 only. v4 keeps every `Node` field the loader walks (Kind, Tag, Value, Anchor, Alias, Content, Line, Column), has `WithKnownFields`, rejects extra documents by default, and offers a nesting-depth limit (`loaderlimits` plugin). Risk: v4.0.0 is one month old; the planned loader fuzzing covers it. |
| L2 | **Pins: Go 1.27.4 at least** (`toolchain go1.27.4`; it fixes an HTTP server crash in `http.MaxBytesReader`), **x/tools v0.53.0.** | low | Dependency check. *The x/tools pin is moot since D74 (L33).* |
| L3 | **Server and parser hardening as spec requirements:** request bodies capped with `http.MaxBytesReader`, file size capped before parsing, a YAML depth limit, JSON decoded with unknown fields refused and trailing data rejected, HTTP timeouts and header size set (no write deadline on the stream). | low | Dependency check's design notes; they cost little and the scenario input will be untrusted once the game goes online. |
| L4 | **State snapshots built in v0.1**, as a cache beside each save: the state at a daily checkpoint, checked against that checkpoint's hash, so a load replays under one game day; `archgm replay` stays a full replay. Load budget ≤ 1 s from a snapshot; a full 60-day replay ≤ 15 s. | low (no code) | Second global review §8 item 2: the 5 s load budget and the 2 µs tick contradicted each other. Raising the budget would leave every author command and server start paying a replay that grows with the game (about a minute for a year-long game at the tick target). Spec D61, MS §15.4, §17.4. |
| L5 | **One action per box, and one alert action per rule, per tick**, checked at submission; a second is refused (`already_pending`), so an accepted action always applies; `act` answers "accepted, stamped tick n". | low | Review §8 item 1. Spec D55, MS §6.3. |
| L6 | **A live stream may ask for a game-time cadence**, which cuts its frames exactly like a headless stream's; the parity test uses it and compares every message but `speed`. | low | Review §8 item 3; comparing only the non-frame messages would leave the frames untested. Spec D62, MS §14.7. |
| L7 | **`wait` reports since the previous wait**: `since` defaults to the tick the last wait returned at, kept by the server per game, so an alert that fired and resolved in between makes the next wait return at once. | low | Review §8 item 4. A `since` held by the client was rejected: the CLI holds no state. Spec D62, MS §14.4. |
| L8 | **Every live batch stops after 10 ms, at any speed;** ticks owed beyond that are dropped, never caught up, and the achieved speed shows it. | low | Review §8 item 7. Spec D62, MS §14.2. |
| L9 | **Author stepping runs past a firing alert;** `run` stops on one only with the `alert` condition; the session's `step` takes a stop-on-alert flag. | low | Review §8 item 6. Spec D62, MS §14.8. |
| L10 | **A normal server shutdown leaves every running game,** writes its save and logs the leave with reason `shutdown`. | low | Review §8 item 9. Spec D62, MS §14.2. |
| L11 | **The playtest launcher is a Go command** (`tools/playtest/`, built as `bin/playtest`), its summary a function tested on hand-written saves and live logs; **a time limit of 3 h by default**; a playtest cut without a win is **inconclusive**, not "not viable". | low | Review §8 item 8 and its "to watch" note (5 games may take hours). Spec D63, MS §16.3. |
| L12 | **The input limits' values:** request bodies 64 KiB (16 MiB for an author's document); scenario files 1 MiB, saves 16 MiB; YAML nesting depth 32; read-header 5 s, read and write 30 s, idle 120 s, headers 64 KiB; `wait` extends its write deadline, the stream clears it. | low | L3 set the requirements; these are generous against v0.1's sizes (a scenario is a few kB, nests about 6 deep). Spec D64, MS §10.1, §14.6. |
| L13 | **O2 settled: arm64 tests under QEMU on the amd64 runner by default,** a native runner when the repository variable `ARM64_RUNNER` names one. | low | The repository is private under a personal account, so a hosted arm64 runner may not be offered; QEMU is exact for this check (both reviews agreed). Spec D65, MS §17.2. *Superseded by the owner's "no ARM" ruling (§6, D74).* |
| L14 | **The build plan's shape:** 31 chunks in 9 waves, one layer of the code per wave (foundations, models, the engine core, alerts and views, the session, live play, the server and client, the agents, the acceptance runs); κ = 1. | low (plan) | Formed by the build-plan model's method from the master spec's package layout; the critical path runs through every wave. [build-plan.md](build-plan.md). *κ = 3 since the owner's word (D96).* |
| L15 | **The strict YAML reader is its own chunk in wave 1,** so `go.mod` and both outside modules land in the first wave and one post-change dependency check (G3) covers them. | low | Otherwise the YAML module would arrive in wave 2 and need a second check. Plan chunk 5. *Since D74 it is the only outside module.* |
| L16 | **The two LLM acceptance runs (the game master's first scenario, the first playtest) start on the owner's go-ahead** (G5), given when wave 9 starts. | low | They cost time and money (MS §16.3); every other step of the build is delegated. Plan G5. |
| L17 | **A chunk that touches a simulation or presentation package also runs that package's tests on arm64 (QEMU)**, not only the wave gate. | low | An unrounded product fails only on arm64; finding it in the chunk that wrote it is cheaper than at the gate. Plan, workflow deltas. *Superseded by the owner's ARM rulings (§6, D74).* |
| L18 | **Performance is read early and on one machine:** the flow step at wave 2's gate, the tick budget at wave 4's, loading at wave 5's, live speed at waves 6 and 7, all on the reference machine (`armenelos`, taken to be your development machine); a mean tick over 10 µs inserts the macro-step before wave 5. The release notes go to `specs/versions/v0.1/release-notes.md`. | low | The first-build tasks (the tick budget, the arm64 check in chunk 1) belong early; the spec names no file for the release notes. Plan, measurements. |
| L19 | **Your end review of the delegated calls (G6) blocks only the release gate,** not the build: a call you change becomes a ruling and a plan revision. | low | The delegation asks for no review before the build plan; waiting on it would hold every wave. Plan G6. |
| L20 | **A host prerequisite gate before wave 1 (G7):** `qemu-user-static` on the reference machine and network for `GOTOOLCHAIN=auto` to fetch go1.27.4 (or go1.27.4 installed by hand), cleared by you. | low (plan) | The plan's review found neither QEMU nor an aarch64 binfmt entry on `armenelos`, and Go 1.24.4 locally; chunk 1's `make test-arm64` and every chunk's arm64 run need both. Plan G7. *Its QEMU part withdrawn by D74; G7 keeps the toolchain and Docker (L38).* |
| L21 | **Replay and snapshots live in `session`; `save` keeps the save document, the snapshot file and the golden tests** (an external test package). One replay, written in chunk 17; chunk 18 adds its event and re-record options and `archgm replay` around it. | low (no code) | The plan as drafted had `save` and `session` importing each other. Spec D67, MS §5.1; plan chunks 12, 17–19, 23. |
| L22 | **The determinism analyzer's package sets start with `detmath`, `rng` and `money`; `detmath`'s own float-to-integer conversions are exempt from rule 7** (they are its implementation); every other rule applies to it, its `Exp` polynomial included. | low | Chunks 2 and 3 are in the same wave with no edge between them; the densest float code must not escape the analyzer. Plan chunks 2, 3. *Moot since D74: no analyzer, no conversions (L32).* |
| L23 | **The tick emits the notices (chunk 11); the session journals them (chunk 17).** | low | No chunk emitted §11.7's notices, which `wait`, the stream, `run --until notice>=…` and the playtester need. Plan chunk 11. |
| L24 | **The launcher's launch path gets a smoke run with a stub in place of Claude Code** (chunk 26): sandbox contents, the environment, a free loopback port, the time limit, a normal shutdown, the files written. | low | Otherwise the paid first playtest (chunk 31) would be its first run. Plan chunk 26. |
| L25 | **A fallback if the YAML `loaderlimits` plugin misbehaves:** the loader refuses nesting past 32 itself while walking the node tree; the chunk records which one shipped. | low | v4.0.0 and its plugin are new; the behaviour (refused at 33) is the same either way. Spec D70, MS §10.1. |
| L26 | **M4a failing (x10,000 achieved under 95%) goes to spec-writer before wave 7,** as M2 does before wave 5. | low (plan) | The live speed budget is a first-build measurement; waves 7 to 9 build on the live driver. Plan, measurements. |
| L27 | **Player-only mode refuses every author and headless command but `version`** (`schema`, `catalog` of either audience, `bench` and `serve` included); the access model's narrower denial row was aligned with the master spec. | low | `serve` would let a confined process start a server of its own; the playtester reads the player reference generated ahead of time (chunk 27), never through `catalog`. Spec D68, access model §7. |
| L28 | **A reference solution may be a dodging win, flagged, when the playtest has no clean win;** the lexicon's "never one won by a dodged event" was corrected to the spec's rule. | low | Every viable playtest then leaves a replayable baseline for the whole-game set; the flag keeps the dodge visible. Spec D69, lexicon. |
| L29 | **The build plan is approved** (v2) after the reviewer's OKAY and its should-fix items applied. | low (plan) | The delegation covers the plan's approval (G1). Spec D71. |
| L30 | **`GOAMD64=v1` pinned and checked twice:** `make check-env` stops every target under another toolchain, target or level, and `internal/detmath` carries a build constraint that fails any build for another system, architecture or level; CI's lint builds at `v3` and expects the failure. A Go update must leave the golden replays unchanged, or it is a model change. | low now; high once a release is hosted on another processor type | The guard the "no ARM" ruling asks for (§6): from `v3` the compiler fuses multiply and add on x86-64 too. A build check alone misses a `go test` run outside `make`; the constraint catches every build. Spec D74, MS §5.5, §6.5. |
| L31 | **Discuss: `Exp` stays in the repository, as a copy of the standard library's portable `exp`, not `math.Exp`.** | low (no code) | `math.Exp` on x86-64 picks a fused multiply-add path when the program starts, if the processor has AVX and FMA (Go's `src/math/exp_amd64.go`: `useFMA = cpu.X86.HasAVX && cpu.X86.HasFMA`, checked on 1.24; `math`'s only such function). The reference machine has both; a machine or virtual machine without them, such as a linux/amd64 development container emulated on an ARM laptop, could differ in the last bit, which compounds through satisfaction into customer counts, against the ruling's own one-platform promise. The copy is about fifty lines, with no design or accuracy work. **The alternative** you named, `math.Exp`, holds if every machine that plays or replays has AVX and FMA (every x86-64 server processor of the last decade); say so and chunk 2 drops the copy. Spec D74, MS §6.5 rule 2. |
| L32 | **The determinism rules that stay are checked by a standard-library test, not an analyzer:** a test in `internal/detmath` parses the simulation and presentation packages and refuses `math/rand`, `unsafe`, `math.Exp`, and in the simulation packages `go` statements and wall-clock reads; map iteration is left to review and to the run-twice test (Go randomises map order). | low | The ruling drops the analyzer; without any check, those rules would rest on review alone. The test needs no dependency and no type information. Spec D74, MS §6.5; plan chunk 2. |
| L33 | **`golang.org/x/tools` dropped** (nothing else needed it); **chunk 3 marked dropped, not renumbered,** so every chunk ID, edge and capture label stays as reviewed; wave 1 is 1, 2, 4, 5. | low (plan) | The skill's rule for a dropped chunk; renumbering 29 chunks would churn every reference for nothing. Spec D74; plan chunks 2, 3, G3. |
| L34 | **The first-build arm64 check (M1) becomes a check of the pinned toolchain's `math` source** in chunk 2: `Exp` must still be the only function that picks its code by processor on amd64; a second one goes to spec-writer before wave 2. | low | L31's reasoning rests on Go 1.24's source; it is cheap to confirm on go1.27.4. Plan chunk 2. |
| L35 | **The development container:** `golang:1.27.4-trixie` by digest, `GOTOOLCHAIN=local`, `GOAMD64=v1`, nothing added (make, git and the race detector's compiler are in the image). **Claude Code runs on the host and calls `make` there,** never inside; `make check-env` holds the host, CI and the image build to the container's pins, including the two Dockerfiles' `FROM` lines against `go.mod`'s toolchain. **CI tests on the hosted runner** with Go from `go.mod`, and builds the container (running `make check-env` in it) only when `.devcontainer/`, `go.mod` or the `Makefile` changes. | low | Your lean, kept simple: every chunk works in its own worktree outside a container's mount, and identical results come from the pins, which the check enforces everywhere. Building a large image on every push would cost more than it proves. Spec D75, MS §5.6; plan chunk 1. |
| L36 | **The game image:** build stage `golang:1.27.4-trixie`, static `archgm` (`CGO_ENABLED=0`); runtime `gcr.io/distroless/static-debian13:nonroot` (no shell, non-root); it holds `archgm`, `scenarios/`, the generated references and `schema/`, and a `/data` volume; started by `docker run --rm -p 127.0.0.1:8765:8765 -v archgm-data:/data arch_gm`, played through the host's client or `docker exec`. No `--author` by default; the playtest launcher and the agents stay outside (they need Claude Code). **Its check runs with the whole-game checks**, not on every push. | low | Your correction: the release delivers the Dockerfile, built locally, never pushed or tagged. A distroless static image suits one static binary; the check belongs with the other whole-game checks, so it recurs whenever they run. Spec D76, MS §5.7, §17.1, §21 item 24. |
| L37 | **The server inside a container:** a public address (`--public-addr`, else `ARCHGM_PUBLIC_ADDR`, else the bound address) is what `Host` and `Origin` are checked against; the image binds `0.0.0.0` inside and is published on the host's loopback only; the warning on a non-loopback bind stays. | low | Binding the container's interface is the only way the published port reaches it; checking against the bound `0.0.0.0` would refuse every request. Rejected: dropping the `Host` check in containers (it reopens DNS rebinding) and a list of allowed hosts (more than one address needs). Spec D76, MS §14.6; plan chunk 24. |
| L38 | **Placement:** the development container in chunk 1 (wave 1, so every chunk builds against its pins); the image as a new chunk 32 in wave 9, beside the acceptance runs (depends on 24, 25 and 27 only, so no in-wave edge, and wave 9 no longer has two chunks); the image checked on the first scenario at the release gate; **a new gate G8** for the base images' vetting before wave 1 and chunk 32; G7 keeps the toolchain and Docker, which is present; a new definition-of-done item 24. | low (plan) | Base images are dependencies (you asked for them vetted before the plan is final). Spec D75, D76; plan chunks 1, 32, G7, G8. |
| L39 | **The game image stays outside the v0.1 contract for now.** `req_game_image` is neither listed in `contract_arch_gm` nor named as outside it. Proposed: list it as outside in v0.1 (the image is built locally, never published, and its run command may change; the player API it serves is already guaranteed), and reconsider at the online stage. Left for the owner's end review with the contract itself. | low | documentalist, D76 |
| L40 | **Base image pins and the golang image's Debian updates:** both images pinned by their linux/amd64 digest with `--platform`; the devcontainer's Dockerfile runs `apt-get upgrade` (five Debian security updates the digest lacks), the build stage does not (nothing from it ships). | low | security-advisor, G8 |
| L41 | **The golang image's Debian packages are rescanned by hand** each time its pin moves, instead of committing an SBOM for the daily sweep (which would need the owner to class the devcontainer as internal). Review by 2027-03-08. | low | security-advisor, G8 |
| L42 | **Chunk 1's `CLAUDE.md` edit also keeps `## Words` intact**, not only `## Declared intent` and `## Dependency security` as wave 1's preflight asked: the lexicon rule is the owner's own. Chunk 2's rules-test fixtures follow the capture `specification_determinism_rules_test` (six: three imports, `math.Exp`, `go`, `time.Now`); `time.Since` and `time.Until` are refused by the test but get no fixture of their own. | low | plan v4 |
| L43 | **`detmath.Exp`'s accuracy test: within one unit in the last place of `e^x` computed in high precision, and within two of `math.Exp`**, instead of within one of `math.Exp`; and MS §6.5 says no other `math` function gives a *result* that depends on the processor (instead of "picks its code by processor"). | low (code unchanged) | Chunk 2's finding on go1.27.4: `math.Exp` on amd64 (assembly) is itself 1.18–1.52 units off the exact value where the two disagree, while `detmath.Exp` stays within 0.87; they differ by 2 units at 134 of about 1.2 million sweep points (941 without FMA), so the old test could not pass. `math.FMA`, `Floor`/`Ceil`/`Trunc`/`RoundToEven` and `math/big` also pick code by processor, but every path is exact; only `Exp`'s bits change (confirmed under `GODEBUG=cpu.fma=off`). Spec D77, MS §6.5, §17.1; plan v5, chunk 2. |
| L44 | **`utc_offset` is a ninth registry parameter type, added by chunk 6 in wave 2**, not a field chunk 6 decodes outside the registry: `±HH:MM` with the sign always written, whole minutes, `-12:00` to `+14:00` (the real world's range), `-00:00` refused, held as whole minutes, written back as `+HH:MM`. | low (no code yet for it) | §11.2 makes it a parameter of the segment kind, so the registry should check it and the schema be generated from it like every other parameter; a field decoded apart would need its own schema case and still leave the kind's specification incomplete. Chunk 6 owns §10.3's values and the schema generator, and its stand-in `self_serve` entry needs the type to load the §10.4 example; chunk 10 is a wave too late. `-00:00` means "offset unknown" in RFC 3339. Spec D78, MS §10.3; plan v6, chunk 6. |
| L45 | **The engine and API versions move to a new leaf package `internal/version`**, in chunk 6 (the scenario loader, the first package below `cli` that needs the engine version, for §10.2's "newer than this engine (archgm 0.1.0)" message; first planned in chunk 12, for the save, until the wave 2 preflight found the earlier need). | low | `scenario`, `save`, `session` (replay, snapshots), `stream` (`hello`) and `httpapi` all need one of them and none may import `cli`; one constants-only package that imports nothing serves them all. Rejected: the engine version in `sim` and the API version in `stream` (two homes for what `archgm version` prints together). Spec D79, D80, MS §5.1; plan v7, chunk 6. |
| L46 | **A plain `<<` as a value is text.** `go.yaml.in/yaml/v4` tags it `!!merge`, not `!!str`; the reader refuses `<<` only as a key (merge keys), so chunk 6's decoder reads a `!!merge` scalar in value position as the text `<<` where text is expected. Chunk 5's refusal codes stand unless W2-a renames them. | low | Refusing it would reject a label someone wrote as `<<` for a reason invisible in the file; a quoted `"<<"` already works. Plan v6, chunk 6. |
| L47 | **Stage 3 checks that a scenario's `id` equals its folder's name, only when the file is read as a folder's `scenario.yaml`**; chunk 6's loader does it, with a finding at the path `id`. | low (no code yet) | MS §10.7 said "the id is the folder name" but no stage checked it, so a copied folder would serve a scenario under another id than the one the player named, and its saves would name the wrong scenario. A file with another name (the test fixtures, an ad hoc file), JSON or a document sent to the server has no folder to match; requiring one would break those uses. Its fixture is a folder, `testdata/scenarios/invalid/<rule>/scenario.yaml`, the one exception to the `<rule>.yaml` naming of `entity_scenario_finding`. Spec D81, MS §10.7, §12.1; plan v7, chunk 6. |
| L48 | **Until chunk 10, `archgm schema scenario` uses the binary's registry set, which is empty**: the committed schema has the file's whole structure, but no `kind` or `model` value passes it. The stand-in entries chunk 6's tests need (`self_serve` and the others the §10.4 example names) stay in test code, and a golden test generates the schema from them. Chunk 10 points the set at `content`'s entries and regenerates the committed schema. | low (one wave) | Stand-in entries compiled into the binary would ship invented components and models in `archgm catalog` and in the schema the GM reads, and would have to be torn out again in chunk 10. The set is built in its own file, `internal/cli/registries.go`, so chunk 10 changes it without touching `schema.go`, which chunk 12 changes in the same wave. Plan v7, chunks 6, 10. |
| L49 | **Canonical JSON: integers as JSON integers, every other number a decimal string**, as the W2-a capture `specification_scenario_canonical_json` has it; MS §10.1 worded to match. | low (no code yet) | §10.1 said "numbers as decimal strings", §6.4 that the seed is "exact in JSON"; every integer of the format (version, seed, counts, vCPUs, memory) is below 2^53, so a JSON integer is exact and more readable, while a decimal or an amount as text keeps its exact value through any JSON reader. Spec D82, MS §10.1. |
| L50 | **Applying the owner's tooling ruling to the plan**: the nine atoms the documentalist retired are gone from every Atoms line and from chunk 1's capture line; chunk 18's capture no longer records that the golden test is an external test package, and chunk 26's no longer records the launcher's test seam (both stay in the chunks' Scope, as how the code is built, not as intent). The golden layout (chunk 18, `rule_golden_replays`), the playtest launcher's sandbox and Claude Code invocation (chunk 26, `req_playtest_launcher`, the playtester kept blind) and the game image's layout (chunk 32, `req_game_image`, spec D76) stay captures: each is tied to a business requirement. `req_quality`, `rule_golden_replays`, `rule_whole_game_checks_by_hand` and `rule_playtest_never_in_ci` stay named, as the documentalist kept them. | low | Spec D83. Plan v7, chunks 1, 2, 16, 18, 26. |
| L51 | **Chunks 8 and 9 depend on chunk 2 only**, not on chunk 4: `customers` takes the UTC offset as whole minutes and `ledger` imports `money` and the standard library's `time` (W2-c, W2-d), so neither imports `registry`. | none (both already merged before wave 2) | Wave 1's log. Plan v7, chunks 8, 9. |
| L52 | **When both churn causes would take more customers than are left in one minute, base churn counts first** and dissatisfaction churn takes what remains; both accumulators still give up their whole part. | low (code merged, one sentence of spec) | Chunk 8's call: §8.3's formula let `N` go negative for a segment down to its last few, against §8.1's `N ≥ 0`. Base churn first because it is the cause that runs on the calendar whatever the service does; the order only matters for the last customer or two. Spec D97, MS §8.3. |
| L53 | **Chunk 10 inherits wave 2's shapes:** its entries use the parameter names chunk 6's stage 3 keys on (`steps[].box`, `timeout` / `apdex_t`, `rise_time` / `fall_time`, an objective's `on`), and W3-a may move those checks onto the entries with codes, paths and messages unchanged (chunk 6's fixtures still pass; chunk 15 takes stages 1 to 3 as the loader reports them); registry values map onto `customers`' parameter structs (lists into `[24]float64`, durations, `NoMarketSize` for an absent `market_size`); chunk 6's stand-in defaults stay test code, and the committed schema is regenerated with the real defaults. | low (plan) | Chunks 6 and 8's records: the registry interfaces had no methods before W3-a, so chunk 6 could not ask an entry for its checks. Plan v8, chunks 10, 15. |
| L54 | **Chunk 11 calls the flow step and the ledger as chunks 7 and 9 left them:** the backlog carried back each tick, the OOM signal acted on, the path's order stable within a minute; every box metered every tick in every state, at the new size from the tick a resize starts, and billed on every billing tick; a test of a box billed while down and one while resizing. | low (plan) | Chunks 7 and 9's records; without them chunk 11 could reset the backlog each tick or skip a down box's meter, and both would pass chunks 7 and 9's own tests. Plan v8, chunk 11. |
| L55 | **Lexicon: a "Writing and checking scenarios" section** (schema, format version, canonical JSON, hash, scenario hash, state hash, checkpoint, registry, entry and kind, trait and model, parameter, reference, validation stage, finding, warning, validation report, ablation run, fixture, golden file) and **"view"**; the master spec's glossary gains canonical JSON, scenario hash, state hash and finding. | low (words only) | The scenario contract and the validator used these words with no entry; industry terms first ("finding" as in linters and audits, "canonical form", "golden file"), with the everyday guesses they replace. A warning is kept apart from a finding (it never makes a scenario invalid), and "issue" kept for tracked work items. Lexicon; MS §4. |
| L56 | **A box's parameters go under `params:`, not inline;** §10.4's "Typed entries" line now says so, as the sentence above it and the code already did, and adds that a `params:` block may be left out (an absent block is an empty one: defaults apply, a required parameter is reported missing). Sizes left that line's list: a size names no registry entry, its fields are fixed. | none (code already follows it) | A correction found by wave 2's sync: the line contradicted §10.4's own box sentence; chunk 6's decoder and the canonical JSON write `params:` for boxes, events and objectives, and accept the block absent. No ruling needed. MS §10.4; topic draft scenario-format.md. |
| L57 | **Wave 3's preflight corrections applied to the plan:** chunk 10 writes `internal/registry/engine.go` first (the entries' methods, `Game`) and makes `CheckComplete` require each trait's interface, so chunk 11 builds against it; chunk 11 provides `Options.Without` and `Events()` for the validator and `replay --events` (chunks 15 and 18 don't touch `sim`) and keeps each box's latest sensor readings as game state; `make generate` writes the save schema too (chunk 12, with `CLAUDE.md`'s list); chunks 14 and 17 may add a method on `registry.Action`; the atoms of chunks 10 to 13 completed. **MS §5.1:** `registry` imports `customers`, `money`, `rng`; the model packages never import `registry` (the spec said they knew it, which would now be a cycle; none does); `content` is imported by `cli` only. | low (plan; no code yet) | The documentalist's wave 3 preflight (c2015f9, W3-a to W3-c). Stage 3's cross-parameter checks stay in the loader keyed on names, as W3-a decided; the plan's "if W3-a moves them" conditionals are gone. Spec D100, MS §5.1; plan v9, chunks 10–15, 17, 18. |
| L58 | **The daily checkpoint hashes the state once the whole tick ending at a UTC midnight has run, recorded as tick `t + 1`,** not at step 4 of that tick. | low (no code yet) | The preflight's W3-b call, agreed by the driver: the alerts of step 7 are in the hash, and only a state between two ticks can be restored by a snapshot (MS §15.4); the save example's 86400 and 172800 already assumed it. `rule_tick_processing_order` is revised at the wave sync. Spec D98, MS §6.2, §6.3, §6.6; plan v9, chunk 11. |
| L59 | **Stage 3 checks `base_mem_mb` against the `ram_mb` of the box's size and of every size in its availability list** (`base_mem_above_ram`, a value equal to the RAM allowed), built by chunk 10 in the loader, keyed on the name like the other cross-parameter checks. | low (no code yet) | §11.1 gave the range "0–RAM" but stage 2 checks only 0–1,048,576 and nothing compared it to a size; a box whose idle memory exceeds its RAM restarts out of memory forever, and with the default 512 any 256 MB size would. Checking every resizable size too keeps a resize from making a box unplayable; restating the range would have left that trap. Chunk 10 already touches the loader's parameter names in wave 3; chunk 15 reports stage 3 as the loader gives it. Spec D99, MS §11.1, §12.1; plan v9, chunk 10. |
| L60 | **Stage 3 refuses a crash with `recovery: auto` and no `recover_after`, and one with `manual` and a `recover_after`** (`recover_after_with_auto_only`, keyed on the parameter names, fixture `recover-after-missing.yaml`), as chunk 10 built it. | none (code merged) | Chunk 10's record: §11.4 said "required with `auto`; with `auto` only" but §12.1's list lacked it, so an `auto` crash without a delay loaded and the engine panicked when it fired. Refusing the `manual` case too keeps a delay that would silently do nothing out of the file. Spec D101, MS §11.4, §12.1; topic draft validator.md; plan v10, chunk 10's Revisions. |
| L61 | **Stage 3 refuses a segment whose `market_size` is below its `initial_customers`** (`market_size_below_initial_customers`; equal loads, absent loads), **built by chunk 15 in wave 4** in the loader, with an invalid fixture, rather than restating §8.5 as advice. | low (no code yet) | Chunk 10 left the rule in the entry's documentation only. The model copes (chunk 8's market factor is 0 at or above the market size, so there are simply no sign-ups until churn brings `N` under it), so this is not a crash guard but a GM's-slip guard: a market smaller than the customers already won is almost surely a typo, and a GM who means a saturated market writes it equal. Chunk 15 already owns stage reporting and fixtures per rule; no other wave 4 chunk touches `internal/scenario`. Spec D102, MS §8.5, §12.1; topic draft customer-model.md; plan v10, chunk 15. |
| L62 | **The spec now says what chunk 10 built:** `weekly_table`'s `weekdays` and `weekend` are required, as are all of `request_response`'s parameters but `calls` (`steps` with at least one step); a `customer_count` whose `on` equals `start` is judged after tick 0, whose state still has the starting customers. | none (code merged) | Chunk 10's calls: §11.2 listed these parameters with no default and no "required", and §11.6's "the last tick before `on`" has no tick before `start`. Customers change only at a minute's end, so tick 0's state is the start's. Spec D103, MS §11.2, §11.6; topic draft catalogue.md; plan v10, chunk 10's Revisions. |
| L63 | **`archgm schema validation-report` prints the validation report's schema** (committed as `schema/validation-report-v1.schema.json`, regenerated by `make generate`); **§13.2's player view shows the briefing, which describes the company,** not a company field. | low (no code yet) | Wave 4 preflight: W4-c's report needs its published schema, and §14.5's list (`scenario`, `save`, `api`, `stream`) lacked the fifth schema §5.1 already names; `req_headless_tools` gains the name, the business wording sign-off delegated here. The format has no company field: the briefing is where an author describes it. Spec D109, MS §13.2, §14.5; topic drafts api.md, visibility-and-availability.md; plan v11, chunk 15. |
| L64 | **`journey` joins the reserved identifiers** (`customers`, `mrr`, `cash`, `unbilled`, `time`): no box or segment may be called `journey`, refused at stage 3 with `reserved_id`, built by chunk 15. | low (no code yet) | Wave 4 preflight (`specification_observable_names`): the omniscient journey observables (`journey.apdex`, …) do not collide with a box or segment named `journey` today, since the suffixes are disjoint, but a reader would confuse them, and v0.3's several journeys per segment will want that name space. Reserving now breaks no scenario; reserving later would. Spec D110, MS §10.3; topic draft scenario-format.md; plan v11, chunk 15. |
| L65 | **The player view carries the recurring expense lines (id, label, monthly amount) and the overdraft,** in a `costs` object of the state document after `unbilled`; they are scenario constants, not observables, so the nine player observables and the alert conditions are unchanged. | low (no code yet) | v0.2's point 2 (its spec O11 (b)): §9.3 promised the player sees "the cliff coming", §13.2's list left them out, and the briefing's prose is no reliable place for figures an agent computes runway from. The name `costs` is v0.2's: its MS §8 item 3 can add the per-box prices and totals to the same object instead of creating it. Spec D111, MS §9.3, §13.2; topic drafts economy.md, visibility-and-availability.md; plan v12, chunk 14. |
| L66 | **`history` serves every player observable, business figures included** (a business figure's sample is its value at the minute's end), **and `GET /v1/games` gives per game, in creation order: `id`, `scenario` `{id, title}`, `status`, `tick`, `time`, and `outcome` and `reason` (`null` until the game ends).** v0.2 adds `leased` and `created`. | low (no code yet) | v0.2's points 3 and 4: the observable names already reached history (`specification_observable_names`); the alert step already reads these values each minute, so recording them costs a few more 14-day series in chunk 17; the listing's extra fields are read from state the server holds. `created` needs a real time persisted per game and `leased` the v0.2 lease, so both stay v0.2's. Spec D112, MS §13.2, §14.1, §14.6; topic drafts api.md, visibility-and-availability.md; plan v12, chunks 17, 24. |
| L67 | **A reconnected stream starts afresh at `hello`, `seq` 1, and ignores `Last-Event-ID`; a frame whose span closes no minute repeats the latest sample, with a new `samples` count (0 there).** The rest of v0.2's field list (`nodata_minutes`, per-segment counts and objective statuses in frames, the state's added fields, journal `n`, `no_such_game`) stays v0.2's work. | low (no code yet) | v0.2's points 1 and 5. Resuming would need a per-stream log of past messages, which the bounded, dropped subscribers of §14.7 do not keep; "seq from 1, per stream" already said so, and the client re-syncs from the journals. A live frame at x1 spans a tenth of a game second, so almost none closes a minute: `null` there would show every box as "no data", against "absent data is data". `req_state_stream` and `req_http_api` are revised at the sync. Spec D113, MS §14.6, §14.7; topic draft api.md; plan v12, chunks 20, 24. |
| L68 | **An ended game's action listing is empty** (`actions` `[]`, `more_locked` false), and an action or alert action sent to it is refused with `game_ended`, checked before the listing; built by chunk 17 in the session's `actions` and submission check, `avail.List` (chunk 14) unchanged. | low (no code yet) | Chunk 14's record: the spec was silent and the code lists by the three layers whatever the status. Leaving is the only stop and an ended game takes no action, so offering one would invite a refusal; `game_ended` (the access model) says why, where `action_unavailable` would hide it. `more_locked` false: there is nothing left to unlock. In the session, not in `avail`, so every client (author path, HTTP) gets it and chunk 14 is not reopened. Spec D115, MS §13.3, access model; topic draft visibility-and-availability.md; plan v13, chunk 17. |
| L69 | **The validator's text report, and every warning's and finding's message, round measures half away from zero: four decimals for a fraction of one (Apdex, satisfaction, settle level, a satisfaction difference, adequacy, churn threshold), three for seconds, one for months and for customer-minutes; a nonzero measure rounding to zero prints `< 0.0001` (its smallest step).** The JSON's numeric fields keep full precision; warnings and verdicts compare full values. Built by chunk 23 (wave 6), which re-records the warning fixtures' golden reports. | low (display only) | Wave 4's gate: the text printed `51307.19999999855` and `0.9995912971442467`. Fixed decimals per unit read better than significant digits (which would print 51310 customer-minutes); the `<` form keeps a felt event whose only effect is a lost customer from reading as a zero difference. Messages are prose in the JSON too, so they follow the text. Chunk 23 already runs `archgm validate` on every scenario and touches nothing else in `validate`; no wave 5 chunk touches it. Spec D116, MS §12.3; topic draft validator.md; plan v13, chunk 23. |
| L70 | **MS §13.3's listing example gains `"api": 1` first,** as `entity_actions_listing` and chunk 14's code have it; **the first scenario's two validator warnings stand as designed** (§18.3 already says both are expected): M2b found the app's cpu at most 24% in the idle run (resize is there so the player meets the action) and a 10-month runway against a 1.38-month game (cash is not this scenario's lesson), with the idle run lost at 2 customers and the day crash felt, as §18.2 asks. No tuning. | none | Corrections and a confirmation, no ruling: the example contradicted the atom; the warnings match the owner's §18.3 choices. MS §13.3; topic draft visibility-and-availability.md. |
| L71 | **A `game_ended` error carries `result`: the game's result in the caller's view, as `result(view)` gives it.** | low (no code yet) | Wave 5 preflight: the access model said `game_ended` comes "with the result", §14.1's error documents carried code, message and path only. A named key is the only way a client reads it; the caller's view keeps the omniscient part from a player. Spec D117, MS §14.1, access model; topic draft api.md; plan v14, chunk 17. |
| L72 | **`history` keeps a series for each player observable only, in either view; any other observable is refused with `unknown_observable`; `from` and `to` are instants selecting [`from`, `to`). The journals' `since` gives the entries at or after that tick. `result` before the end is `null`, not an error.** | low (no code yet) | Wave 5 preflight (W5-a): §14.1 was silent. Omniscient series for every box quantity would multiply the 14-day memory for no v0.1 reader; half-open ranges page without overlap; "at or after" lets a client resume from the last tick it saw plus one, or re-read a tick; `null` matches the games listing's `outcome` before the end, and a running game asking for its result is not a mistake. Spec D118, MS §14.1; topic draft api.md; plan v14, chunk 17. |
| L73 | **`make golden` (`go test ./internal/save/ -run TestGolden -update-golden`) rewrites the golden files; `archgm replay --rerecord --verify` is a usage error, exit status 2.** | none | Wave 5 preflight (W5-b): the flag is the golden test package's own, so `go test ./...` with it fails everywhere else; re-recording replaces the checkpoints it would verify, so asking for both is contradictory. Spec D119, MS §15.2, §15.3; topic draft saves-and-replay.md; plan v14, chunk 18. |
| L74 | **A snapshot also holds the simulation's outputs the state encoding leaves out (the last tick's flow output, the last minute's Apdex and error rate); the ledger's journal travels in the simulation state, the session keeping only the notices journal, the alert log and the histories.** | low (no code yet) | Wave 5 preflight (W5-c, W5-a): §15.4's test asks a snapshot-loaded session to equal a replayed one in its views, and the omniscient view reads those outputs until the next tick. The ledger's journal is already in the state encoding (`specification_state_encoding`), so copying it in the session would hold it twice. Spec D120, MS §15.4; topic draft saves-and-replay.md; plan v14, chunks 17, 19. |
| L75 | **A `game_ended` error's `result` is the player view's result**, as chunk 17 built it; an author reads the omniscient result with `result`. Revises L71. | low (code merged) | Chunk 17's call: `act` and the alert actions take no view in the session, and none of their CLI commands or HTTP routes carries one, so "the caller's view" named nothing. Rejected: a view parameter on every changing operation (an API change in four chunks for an author convenience; the player view never leaks). Spec D121, MS §14.1, access model; topic draft api.md. |
| L76 | **Chunk 17's calls confirmed:** a history sample is dated at its minute's start and holds the value at the minute's end; `step` needs `ticks` of at least 1 (0 refused `invalid_params`, path `ticks`); the result document is the player result with the omniscient additions under `omniscient`, as the state document. The live driver never calls `step` with no tick owed; `author advance` of a zero duration is refused. | none (code merged) | The dating is the usual time-bucket convention and makes [`from`, `to`) with `to` the current instant include the latest complete minute; a step of nothing is almost surely a client's mistake, and nothing is coerced. Spec D122, MS §14.1; topic draft api.md; plan v15, chunks 21, 22, 25. |
| L77 | **A save records the running engine's version**, not the version of the save it was loaded from (overrules chunk 17's call); chunk 22 changes `Session.Save` and tests it. | low (one line, wave 6) | A load verifies every checkpoint under the running engine, so its label is truthful; `entity_save_document` already says "the engine version that wrote it"; and a save kept on an old label would never load from its snapshot again (§15.4 replays another version's save in full). Spec D123, MS §15.1; topic draft saves-and-replay.md; plan v15, chunk 22. |
| L78 | **Chunk 18's output calls confirmed:** `archgm replay` prints the result in the view asked; `--events` prints the events in its place; `--json` prints that one document (the result, `null` while the game runs, or the events list); `--stream` (chunk 20) leaves that output alone. `[--json]` added to §14.5's line. | none (code merged) | One document per invocation keeps `--json` parseable by the playtest launcher and by scripts. Spec D124, MS §14.5, §15.2; topic drafts api.md, saves-and-replay.md; plan v15, chunks 20, 26. |
| L79 | **No looser re-record mode.** `Rerecord` keeps the replay's end checks; chunk 23's whole-game step reports a reference solution whose game now ends before `end` as no longer winning, with the new end's tick and reason; the whole-game set's idle entry is a scenario with an empty action log, rebuilt from it when the golden files are rewritten. | low (wave 6) | A win ends only at the scenario's `end` (§11.6), which no model change moves, so a game that now ends earlier has lost: §15.3 already sends that scenario back to a playtest. A looser mode would write a losing save as the reference solution. The idle game may legitimately end elsewhere after a model change, hence the rebuildable form. Spec D125, MS §15.3; topic draft saves-and-replay.md; plan v15, chunks 23, 31. |
| L80 | **Chunk 19's calls confirmed:** the snapshot's session part has no checksum of its own; `MaxSnapshotSize` 64 MiB, a larger file not read (the save replays in full). | none (code merged) | A snapshot is a load cache, read only through `ReadSnapshot`, which checks the whole file's checksum before decoding, and the state section must hash to the checkpoint; a second checksum would guard nothing more. 64 MiB is about twenty times a year-long game's 3.3 MB. Spec D126, MS §15.4; topic draft saves-and-replay.md. |
| L81 | **`internal/validate` is tested without the race detector**, like the simulation set (the Makefile's no-race list gains it), built by chunk 23, which times the package before and after. Trimming the warning fixtures is not planned. | low (CI time only) | Wave 5's gate: 103 s under the race detector (91 s at wave 4), the slowest package. The validator starts no goroutine, so the detector finds nothing there; its cost is the instrumentation. Shorter fixtures would weaken the "felt or unnoticed" checks for a smaller gain. `internal/cli` (29 s) and `internal/session` (24 s) keep it: the server and the live driver will start goroutines there. Spec D127, MS §17.2; topic draft quality.md; plan v15, chunk 23. |
| L82 | **The live stream is built in `stream`, keeping §5.1's layering** (`stream` above `live`): `live` declares an observer, called on the game's goroutine after every tick, at each status or speed change, and after each batch with the real time from its injected clock; `internal/stream/live.go` implements it on chunk 20's frame cutter and subscribers. | low (no code yet) | Wave 6 preflight: chunk 21's Scope put live frames in `live` "by the same code" as the cutter, which would make `live` import `stream`. Changing the layering instead would pull the transports' concerns into the driver; the observer keeps the wall clock in `live` and the stream's code in one package. Risk: per-tick observation at x10,000 (M4a records the speeds with and without a subscriber). Spec D128, MS §14.7; topic draft api.md; plan v16, chunks 20, 21. |
| L83 | **`archgm author run` takes `[--view player\|omniscient]`, the player view by default,** and judges its conditions in it. | low (no code yet) | Wave 6 preflight: §14.8 judges conditions differently by view, §14.5 gave `run` no view. A flag like `state`'s and `result`'s, defaulting to the player view as everywhere (§13.1); rejected: inferring the view from the condition's observable (an omniscient read would happen silently). Spec D129, MS §14.5, §14.8; topic draft api.md; plan v16, chunk 22. |
| L84 | **The preflight's inferred calls, written into the spec:** a refused stop condition (`invalid_condition`, `unknown_observable`) steps no tick and leaves the save unchanged; every command-line duration (`advance`, `for=`, `--cadence`, `--timeout`) is §10.3's duration, whole seconds; an author command passing daily checkpoints writes the snapshot of the last, captured while the session is at that tick. | none (no code yet) | The preflight left `for=`'s syntax to chunk 22; the format already has one duration syntax and a parser (`registry`), so a second would only diverge. The snapshot must be the state at its checkpoint, and nothing steps back. Spec D130, MS §14.5, §14.8, §15.4; topic drafts api.md, saves-and-replay.md; plan v16, chunks 20, 22. |
| L85 | **Plan calls:** chunk 21 fixes the live log's field names and the sync writes them into `specification_server_data_directory`, which chunk 26 reads; chunk 24 (first of wave 7, after 22 and 23) removes `session`'s dead engine choice; `registry.ParseDuration` is exported by whichever of chunks 20 and 22 merges first. | none (plan) | No path among chunks 20, 22 and 23, so chunk 22 may not touch `internal/session/replay.go` (23's) and the cleanup waits a wave; the spec lists the live log's content, not its keys, which belong to the code. Spec D131; plan v16, chunks 20–24, 26. |
| L86 | **A stop condition on an observable is checked and judged by `sim`'s alert-condition code**, widened: `Game.CheckConditionIn(text, omniscient bool)` (the player scope is today's `CheckCondition`, which calls it), a decimal limit for the number unit (only omniscient observables have it), `Holds` comparing `Float` against that limit's nearest binary64; `=nodata` on any observable but the business figures. The session offers `CheckCondition(view, text)` and `Holds(c)` in a new `internal/session/conditions.go`; `author run`'s loop, in `cli`, judges at each minute's end. | low (WIP 94957e4; one sim file) | Chunk 22 found nothing reachable that checks a condition in a view. A second grammar in `cli` or `session` would drift from the alerts'; `sim` keeps no `view` import (§5.1 unchanged) by taking a scope flag. Chunk 20's `Session.Read` (merged) is not the judge: it hands counts and money over as `float64`, where alerts compare exact integers. Rejected: `Session.Run(conds)` (the run loop is the CLI's and already built); exposing `sim.Game` from the session (transports must not reach `sim`). Alerts are unchanged: no player observable is in the number unit. Spec D134, MS §14.1, §14.8; topic draft api.md; plan v17, chunk 22. |
| L87 | **§14.8's judging points: every condition on an observable (threshold, gap, customers, cash, omniscient) is judged at each minute's end, level-triggered;** one already true when `run` starts stops it at the first minute's end it still holds. `time=` at or before the game's time and `for=` under 1 s are refused `invalid_condition`: a run steps at least one tick. | low | Customers change only at a minute's end and cash only at 00:00 on the 1st, so one judging point gives the same stopping tick as "when the count changes" and "after each cash batch", with one code path; a version that moves cash between minute ends judges `cash` after each batch too. Level, not edge: an author asking to run until `customers<9` when there are 5 wants to stop, and `for=` already waits; an edge rule would need a remembered previous value. Spec D135, MS §4, §14.8; lexicon (stop condition); topic draft api.md; plan v17, chunk 22. |
| L88 | **Chunk 22's other calls confirmed or ruled:** `--param k=v` is JSON when it parses, else a string (also `game act`, chunk 25); `author new` removes a stale snapshot; the author commands' `--json` documents are the ones their HTTP routes return (chunk 24 serves the same), a journal entry being the stream message's content (W6-a) plus `tick` and `time`, `act` and alert actions `{api, tick}`, `advance`/`run` `{api, reason, ticks, tick, time, status, notices}`; text times print UTC and each distinct segment offset's local time, from a new `utc_offset` on the state document's segments (player view). | low (WIP; one field in `view`) | §14.5 asked for the segment's local time, which no document carried; the offset is how the customers' day is shown, not hidden state. One document per operation over CLI and HTTP keeps the two from drifting; chunk 22 lands first, so its shapes are the ones W7-a reuses. Spec D136, MS §13.2, §14.5, §15.4; topic drafts api.md, visibility-and-availability.md; plan v17, chunks 22, 24, 25. |
| L89 | **Stop conditions on money (`cash`, `mrr`, `unbilled`) are judged at each minute's end and after each tick with a cash batch; every other condition at minute ends only.** §14.8 corrected: the cash batch falls in the tick starting 00:00 UTC on the 1st, the first tick of a minute. `unbilled` follows `cash` (and `mrr`, unmoved by billing, with them, at no cost). Chunk 25 extends chunk 22's `cash`-only judging in `author_run.go` to the money conditions. | low (one CLI predicate) | Chunk 22 judged `cash` after the billing tick, applying §14.8's own clause for cash between minute ends; `unbilled` is moved by the same billing, and judging it 59 ticks late would differ from an alert rule on it, which is evaluated at every tick with a cash batch. The money kind is the alert grammar's own class, so the rule is "where alert rules are evaluated" without judging per-tick omniscient quantities at an arbitrary tick. Spec D137 (revises D135's reason), MS §4, §14.8; lexicon; topic draft api.md; plan v18, chunk 25. |
| L90 | **The list routes' documents:** `{api, tick, notices}`, `{api, tick, ledger}`, `{api, tick, alert_log}`, `{api, tick, alerts}` (the rules with their alerts' states), `tick` being where the game stands when read; `history` stays `{api, observable, unit, samples}` as chunk 22 printed it. Chunk 24 serves them and brings the author commands' `--json` (`notices`, `ledger`, `alert list`) to them. | low (three CLI outputs) | §14's "every document carries `api`" ruled out bare arrays, and a bare array cannot gain a field later; the action listing already has `{api, tick, actions}`. `tick` lets a client take its next `since` without a gap or a repeat (`since` selects entries at or after a tick). Settled now rather than left to W7-a, since chunk 22's shapes are the ones it reuses (L88). Spec D138, MS §14.6; topic draft api.md; plan v18, chunk 24. |
| L91 | **Chunk 21's calls confirmed:** a save written at a game's creation; an unreadable or unverifiable save at start logged and left in place, the server starting without it; `speed_held` lists the alerts in its message (no JSON field); an accepted ack or delete releases the speed at once, before its stamped tick runs; live frames without a cadence cut at the end of the first batch ≥ 100 ms after the last; the live log's keys (`event`, `tick`, `real_time`, `status`, `target`, `reason`) are the code's and W6-b's atom's, the end not logged. | none (code merged) | The creation save makes a never-joined game survive a restart and keeps its `n` from being given again (ids count from the saves present). A bad file must not stop a server holding other games. The error document is `{code, message, path}` in v0.1; a field would be a contract addition nobody reads yet. Releasing at acceptance lets `ack` then `speed 100` work without waiting a tick. The save holds the result, so the log needs no end line. Spec D139, MS §14.2, §14.3, §14.7; topic draft api.md; plan v18, chunks 24, 26. |
| L92 | **`DELETE /v1/games/{id}`:** removes the game in any status (a running game stops at the end of its batch, its stream subscribers closed without `end`), its save, snapshot and live log removed, nothing written first; returns `{api, id}`; refused `playtest_limit` on a playtest server; the id not given again while the server runs, `n` counting again from the saves present after a restart. Built by chunk 24, with a `live` deletion. The code and status for an unknown game id stay W7-a's. | low | §14.6 listed the route and the access model allows it to every actor but the playtester, but nothing said what it does, and chunk 21 offers no deletion. Removing the files is what makes a deletion survive a restart (otherwise the reload brings the game back); keeping the live log would mix two games' lines if the id came back. Spec D140, MS §14.2, §14.6; topic draft api.md; plan v18, chunk 24. |
| L93 | **Chunk 20's calls confirmed:** a box's observables aggregated over the span's minute samples, business figures at the span's end, omniscient flow quantities over its ticks with the boxes' states at its end; within a tick `action`, `ledger`, `notice`, `alert`, `frame`, `end`; every aggregate `null`, `samples` 0, before the first minute ends; `--cadence` at least 1 s, and without `--stream` a usage error. | none (code merged, golden) | A fixed order is what makes the stream golden-testable; it groups by type and does not retrace the tick (billing's ledger entries run before the actions), which no consumer needs, and changing it would rewrite every golden stream for nothing. Business figures are stocks, so the end value is the honest one. Spec D141, MS §14.7; topic draft api.md. |
| L94 | **Chunk 23's calls confirmed:** a nonzero negative measure rounding to zero prints `> -0.0001`; "no longer wins" is reported by the golden harness, `archgm replay --rerecord` alone printing the session's early-end error with the new end's result; `make golden` re-records both sets (`-tags wholegame`), `make whole-game` verifies and re-records nothing; the whole-game set in `testdata/wholegame/`, the idle case under the scenario's id (the loader requires it of a scenario's folder), the reference solution under `<id>-solution/`, each with the short set's files. | none (code merged) | `replay` cannot know a save is a reference solution; only the harness that holds the set can say "no longer wins". A check that also rewrote its expectations would never fail. Chunk 31 adds the first entries in this layout. Spec D142, MS §12.3, §15.3, §17.2; topic drafts saves-and-replay.md, validator.md; plan v18, chunk 31. |
| L95 | **A player command finds an unnamed game with one `GET /v1/games` first** (the only `stopped` or `running` game; none or several is a usage error, exit 2, naming them), so §14.5's "one HTTP request" gains that exception; **the server's own codes:** `no_such_game` 404, `shutting_down` 503, `internal_error` 500. Plan v19 also adds the atoms the wave 7 preflight found to chunks 24 to 26, and drops chunk 24's D76 revisions (already applied). | none (no code yet) | W7-b's resolution cannot know the game without asking; one listing is the cheapest honest way and sends nothing else when it is ambiguous. `no_such_game` was left to v0.2 in L67, but `DELETE` (L92) made an unknown id reachable in v0.1, and a client must tell "no such game" from a bad request. Spec D143, MS §14.5, §14.6; topic draft api.md; plan v19, chunks 24, 25. |
| L96 | **`PUT speed` `max` with an `until` at or before the game's time stays refused `invalid_params` (path `until`), as chunk 21 built it; `author run`'s `time=` at or before stays `invalid_condition`. No code change.** | none (code merged) | Both refuse the same instant on the same path; the codes follow what each input is: `until` is a parameter of a speed request, `time=` one stop condition among others, all of which `run` refuses `invalid_condition`. Aligning them would make one family inconsistent to make two commands match. Spec D144, MS §14.2, §14.5; topic draft api.md; plan v19, chunk 24 (`rule_run_until_bound`'s revision). |
| L97 | **No win, no game cut by the limit, and the session ended before the games ran out: `inconclusive`,** as W7-c's capture has it; the summary's `cut_by_limit` tells this from a limit cut, and only the latter is "run again with more time". | low (no code yet) | `not_viable` claims every allowed game was lost, which an unfinished or never-created game does not show; `viable` needs a win. A playtester that quits early is a fact about the session, read in its report, not about the scenario. Spec D145, MS §16.3; topic draft agents.md; plan v19, chunk 26. |
| L98 | **A playtest server reads `POST /v1/games {}` as its own scenario; every other server refuses `{}` `invalid_request`, as all refuse a body naming several sources; the `create_request` schema gains a fourth alternative, the empty object.** The fix lands on the wave 7 branch before the gate (`internal/httpapi`, the schema, its test), not as a new chunk: a few lines, and chunk 29 depends on it. | low (a small fix on merged code) | The playtester's sandbox holds the briefing only, never the scenario id, and §16.3 has it run `archgm game new` bare; a playtest server has exactly one scenario, so an empty body is unambiguous there and only there. Making the client find the id (a new route or listing field) would add a contract for one caller. `invalid_request` elsewhere keeps the body-shape family chunk 24 chose. Spec D146, MS §14.2, §14.5, §14.6; topic draft api.md; plan v20, wave 7. |
| L99 | **Among the player commands, only `game state` prints the segments' local times; `wait`, `history`, `notices`, `ledger`, `result`, `list` print UTC. The author commands, which read the whole save, print local times everywhere.** No code change. | none (code merged) | A player command is one request and only the state document carries `utc_offset`; a second request per command, or the offset copied into every journal document, would buy a convenience the player already has from `game state` and the briefing. Revisit if a playtest report shows a player misreading UTC times. Spec D147, MS §14.5; topic draft api.md. |
| L100 | **Chunk 24's codes confirmed:** an id the server does not hold `invalid_params` (path `scenario`); an invalid scenario document or save `invalid_params` with that path; a scenario document over 1 MiB `too_large`; a body naming none (outside a playtest server) or several sources `invalid_request`; a stream cadence under 1 s or over a day `invalid_params`, path `cadence`; a scenario under `--scenarios` that fails to load `internal_error`, logged. `wait` and the stream lift the read deadline as well as the write deadline. `forbidden_for_player` is the command line's own code (exit 1, the error document under `--json`), never in a server response. No code change. | none (code merged) | Each code follows its family: what the client sent wrong is `invalid_params` with a path, a malformed body `invalid_request`, a size `too_large`; a broken file on the server's own disk is not the client's fault. Without moving the read deadline, Go cancels the request's context at 30 s. The atom listing `forbidden_for_player` among the API's codes is right as long as it says the code comes from the CLI. Spec D148, MS §14.2, §14.5, §14.6, §14.7; topic draft api.md. |
| L101 | **The launcher writes `sandbox/briefing.md` from `scenario.yaml` (the title as a heading, then the `briefing` text as written); no `briefing.md` in the scenario folder; a `scenario.yaml` missing or failing to load is the usage error, exit 2.** A fix on the wave 7 branch (`tools/playtest/launch.go` and its tests). | low (a small fix on merged code) | `scenario.yaml`'s `briefing` is already what the player is shown at `game_started` (MS §13.2); a second file the game master must keep in step would drift, and §10.7 never listed it. The launcher already imports the registries, so loading the scenario also checks it before anything is created. Spec D149, MS §16.3; topic draft agents.md; plan v20, wave 7. |
| L102 | **The live log records the game's end: a line with event `end`, status `ended`, reason `ended`, its tick and real time, no result.** The summary's span then closes at the end. A fix on the wave 7 branch (`internal/live`, `tools/playtest`'s summary and their tests). Revises L91's "the end not logged". | low (a small fix on merged code) | Without it, an ended game's last running span has no closing time and `summary.json` undercounts `real_time` and `speeds`, the won game most of all. The save's write time is no source: the save carries no real time and a file's time is not data. The driver already emits the end as a change with its real time; logging it is one case. Spec D150, MS §14.2; topic draft api.md; plan v20, wave 7. |
| L103 | **The player's advice, and the lines of the business observables (`customers`, `<segment>.customers`, `mrr`, `cash`, `unbilled`), are fixed text of the catalogue generator (`internal/cli/catalog.go`), not registry documentation;** every registry entry's lines still come from its own documentation. §16.4 restated. | low (no code yet) | §16.4 said the advice came "from the sensors' and observables' documentation", but the registry documentation has no advice field and the business observables are no registry entries; adding a field to every entry for two sentences, or registering observables that are not mechanics, would buy nothing. The advice still names no scenario (`rule_player_reference_names_no_scenario`, whose "drawn from" wording chunk 27 revises). Spec D151, MS §16.4; plan v21, chunk 27. |
| L104 | **W8-a's calls confirmed: the player reference holds Commands, Actions, Observables, Alert rules, The wait, Notices and The player's advice, and leaves out components, objectives and ledger entry kinds; `archgm catalog` without flags is `--audience gm --format md`.** | low (no code yet) | The spec's list. A player meets boxes, objectives and ledger lines in the state document and the briefing, which describe them for that scenario; the registry's text for them is the game master's. Revisit if the first playtest's report (chunk 31) shows the player misreading a box kind, an objective or a ledger line. The game master is the catalogue's main reader, and under `ARCHGM_PLAYER_ONLY=1` `catalog` is refused at either audience. Spec D152, MS §16.4; plan v21, chunk 27. |
| L105 | **Chunk 29's probe session also checks that it loads no skill or agent from the repository's `.claude/`** (the session lists `playtester:playtest` and `playtester:player-cli`, never a bare `playtest` or `player-cli`, which the repository's `.claude/skills/` also holds). **If it, or the check on `CLAUDE.md` and memory, shows the repository reaching the session, chunk 29 moves the sandbox out of the repository:** the session's working directory becomes a fresh directory made under the system's temporary directory, holding only `briefing.md`, its path printed and written to `.playtest/<id>-<k>/sandbox.path`; `server/`, `session/` and the logs stay in `.playtest/<id>-<k>/`; the launcher reads `report.md` from there at the end; the probe runs again. A leak that persists outside the repository (user-level) still blocks the chunk to spec-writer. | low (a launcher change only if the probe fails) | A repository skill such as `scenario-catalog` or `scenario-writing` in the playtester's session would hand it the game master's catalogue and break playing blind. Discovery of `CLAUDE.md`, skills and project memory follows the working directory, so a working directory outside the repository is the one change that removes all three at once; deciding it now keeps the chunk from blocking. `rule_playtester_plays_blind` is unchanged: the sandbox still holds only the briefing, and everything outside it is still denied. Spec D153; plan v21, chunk 29. |
| L106 | **If the probe shows the playtester cannot read `reference.md` beside its `player-cli` skill** (the launcher copies the skills to `session/plugin/`, outside the sandbox, and the settings deny reads outside it), **the launcher appends the reference's text to the plugin copy's `player-cli/SKILL.md`,** so it reaches the session when the skill loads, without a file read; the repository's files stay as written and generated; the probe runs again. Whatever the probe shows, `player-cli`'s `SKILL.md` cites the reference by its section headings, so it reads true both ways, and the `playtest` skill keeps everything in its `SKILL.md`. | low (a launcher change only if the probe fails) | Rejected: a read allowed on the session's own `plugin/` folder in the settings (it would put an exception in `rule_playtester_plays_blind`'s "anything outside the sandbox", the owner's rule, and the static settings file cannot name a per-playtest path without the launcher rewriting it); copying `reference.md` into the sandbox (the sandbox holds only the briefing, and the playtester could edit its own manual). Neither the rule nor CONTRACT item 8 changes. Spec D154; plan v21, chunk 29. |
| L107 | **An oversized save in `POST /v1/games` is `too_large`, path `save`, as built; a body over its cap is `too_large` with no path,** and since a save travels inside a body capped at 16 MiB, the latter is what a client meets in practice, the save's own check standing as a guard. No code change. | none (code merged) | §14.2 named `too_large` for a scenario document only; the save case follows the same family (a size, with the field's path). Spec D155, MS §14.2. |
| L108 | **The API schema keeps an action's `target` (and every other request field it marks) required; the server does not check presence apart: an absent field reads as empty and is refused by the check that value fails** (no `target`: `action_unavailable`; no `rule`: `invalid_params`, path `rule`). No code or schema change. | none (code merged) | The schema says what a well-formed request carries, which every client follows; an absent and an empty field are refused alike and nothing is applied either way, so a separate presence check on every body would only change which code a malformed request gets. Revisit if a client in v0.2 needs to tell the two apart. Spec D156, MS §14.6. |
| L109 | **§16.3 restated to the playtest layout chunk 29 built:** `.playtest/<id>-<k>/` in the repository holds `server/`, `session/` (the playtester definition as `agents.json`, its skills as a plugin whose `player-cli/SKILL.md` ends with the generated reference, the session's output log) and `sandbox.path`; the sandbox is a fresh directory under the system's temporary directory holding only `briefing.md`, its path printed at the start; the launcher takes `report.md` from it. **The sandbox, and Claude Code's own record of the session (kept by working directory under the user's Claude Code data), are left in place after the playtest.** | none (code merged) | The probe found the repository's project memory loaded with the sandbox under the repository, and `reference.md` unreadable outside it: D153 and D154 as pre-ruled. Leaving the sandbox keeps the playtester's notes beside its report for whoever reads a puzzling verdict; the system cleans its temporary directory, and the record of the session is the transcript, which is worth keeping. Rejected: removing the sandbox at the end (loses the notes for no gain). Spec D157, MS §16.3; topic draft agents.md. |
| L110 | **The playtester's session loads no MCP server:** the launcher adds `--strict-mcp-config` to the session's command line (no `--mcp-config`, so no server from any file) and sets `ENABLE_CLAUDEAI_MCP_SERVERS=false` in its environment, overriding any inherited value (the account's claude.ai connectors). **Claude Code's bundled skills stay.** A wave fix on `v0.1-w8` before chunk 31's playtest. | low (two launcher lines and a test) | The probe saw an account-level claude.ai connector (Claude Docs) attach itself: it carries nothing of the scenario, but a playtester needs no account connector, and its instructions and tools are context and reach it does not need (least privilege). `--strict-mcp-config` is in `claude --help` (2.1.340): only servers from `--mcp-config`; claude.ai connectors are switched off by `ENABLE_CLAUDEAI_MCP_SERVERS` (named in Claude Code's own messages), so both are set rather than relying on one. Bundled skills (`schedule`, `deep-research`…) add no permission: the agent's tools are Bash, Read, Write, Edit and Skill, and `dontAsk` refuses everything the settings do not allow, so a bundled skill can only spend context. Rejected: `--bare` (no OAuth login, the owner's sign-in), `--restricted` (removes Bash, which the player commands need), `--disable-slash-commands` (would drop the playtester's own skills), a `disableBundledSkills` setting (not checked to apply from `--settings`, and it buys nothing). Revisit bundled skills if a report shows the playtester invoking one. Spec D158, MS §16.3; topic draft agents.md. |
| L111 | **§16.2's tuning note restated: end a scenario after a 1st (past 00:00 on it), or place its events early;** a game ending at 00:00 on a 1st does not bill that 1st. | none (text) | The scenario's `end` is exclusive (§6.1) and billing runs in the tick starting 00:00 on the 1st (§9.2), so "on a 1st" ends just before the billing it was meant to include; chunk 28's `tuning.md` and the validator's `felt_event_after_last_billing` already say so. Spec D159, MS §16.2; topic draft agents.md. |
| L112 | **The game master's catalogue's parameter tables have a seventh column, Meaning (the parameter's own documentation, `Param.Doc`), after W8-a's six** (name, type, unit, range, default, required). | none (code merged) | A GM choosing a value needs to know what the parameter does, and the text exists in the registry beside each parameter; leaving it out would make the catalogue less useful than the code it is generated from. W8-a's atom lists six columns; the wave's sync adds the seventh. Spec D160. |
| L113 | **The game image's references are generated in its build stage** by the stage's `archgm catalog`, with `make generate`'s arguments, and copied to `/game/reference/`; `.dockerignore` leaves `.claude/` (and `.agent/`) out whole; `make image-check` copies the image's references out and compares them byte for byte with the committed files. | low (two build-stage lines, one comparison) | The catalogue is deterministic, so the stage's binary writes exactly what `make generate` committed, and the build context carries nothing of the agents' tree (skills, settings, agent definitions), which `!` exceptions would open a door into. The comparison makes W9-b's byte-identity a check, not an assumption. Rejected: `!` exceptions in `.dockerignore` (a path under `.claude/` in the context, and a second list to keep in step with `make generate`). Spec D163. |
| L114 | **`make image-check` starts the container on a free loopback port `<port>` with `-p 127.0.0.1:<port>:8765 -e ARCHGM_PUBLIC_ADDR=127.0.0.1:<port>`, and the host's client with `ARCHGM_SERVER=http://127.0.0.1:<port>`;** MS §5.7 tells a user publishing on another port to do the same. | none | The server's Host check accepts only its public address (and localhost with its port), so a container published elsewhere than 8765 under the image's default `ARCHGM_PUBLIC_ADDR` refuses the host client with `forbidden_origin`. A free port, rather than 8765, keeps the check from colliding with a server the developer already runs. Spec D164. |
| L115 | **`image-check`'s fixture scenarios reach the image by a read-only bind mount over `/game/scenarios`:** the chunk's fixture is `testdata/scenarios/valid/`, scenario `idle-run-won`; with no folder given it plays the image's own `scenarios/` (`first-server`), as `tools/whole-game.sh` runs it at the release gate. | none | One image, built once; no second build context or fixture Dockerfile to maintain; the release gate checks the image as it ships. The repository's files are world-readable, so the image's non-root user reads the mount. Spec D165. |
| L116 | **No data waits for the first minute:** a `=nodata` condition is false until the game's first minute has ended, so a rule on no data set at tick 0 stays resolved and is first judged on the first sample (tick 59), firing there only if the box was down throughout that minute. The view still shows the metrics as no data before that sample; only the rule waits. A wave fix on `v0.1-w9` before chunk 31's playtest. | low (one guard in the alert step, tests, one golden re-recorded) | Chunk 30 found a rule `app.cpu=nodata` set at tick 0 firing at once and dropping the speed to x1 before anything happened, which the player reference's own advice (an alert on no data for every box, D151) leads every careful player into. No data is a metric that stopped arriving (lexicon); before its first sample nothing has stopped. Real monitoring guards against this with a pending period (`for:`) or by requiring a full window; an alert that fires during warm-up teaches the opposite of alert hygiene, to acknowledge without looking. Rejected: (a) a sensor reading as having data from the start (it would invent a value the view does not have); (c) keeping it and telling the player to expect it (teaches noise as normal, and every playtest game pays the x1 drop); a general `for:` duration (alert policies are bought monitoring's, v0.6). Deterministic (a function of the tick only, no new state, no save format change); no daily checkpoint moves. Spec D166, MS §14.3. |
| L117 | **The playtester's settings allow file writes in the sandbox by one rule, `Edit(./**)`; `Write(./**)` is dropped; the allow list is `Bash(archgm game *)` and `Edit(./**)`, every deny unchanged.** A wave fix on `v0.1-w9` before its gate; the probe (`PLAYTEST_PROBE=1`) runs again. | none (one line of config) | M5's session logged that Claude Code matches no file check against a `Write(...)` rule, only `Edit(...)` ones, which cover every file-writing tool; the playtester wrote its notes and report under `Edit(./**)` alone. A rule that matches nothing misleads whoever reads the file about what grants the writes. `./**` is the working directory, the sandbox, so the reach is unchanged. Spec D167, MS §16.3; topic draft agents.md. |
| L118 | **The launcher records the session's cost in v0.2** (`--output-format json` into `session/`, `summary.json` gaining the cost, null when the session left no result, e.g. cut at the limit); **v0.1 does not change the launcher.** M5's cost stands as estimated from Claude Code's session record (token usage at API prices, about $0.31–0.39), and the release notes say so and how. | low | No playtest runs again in v0.1 (the release gate runs none), so the change would buy nothing before v0.2 and would ship untried on a real session (the probe builds its own command line). The session record holds the usage, so no figure is lost. Spec D168, MS §22; plan v25, release gate. |
| L119 | **After a game ends, a player command still names it with `--game` (D143's resolution kept: only an unfinished game is found by itself); the playtester's skills say so,** at the `ended` step and beside the `--game` rule. A wave fix (skill text) on `v0.1-w9` before its gate. | none (text) | M5's playtester ran `game result` bare after its win and was told to name the game, because the skill's own `ended` line said `archgm game result`. Resolving to "the game last played" needs state a stateless client and an account-less server do not hold; "the only game of any status" helps a first game only. The v0.2 UI holds the game it shows, so the question does not reach it. Revisit if a later report shows a player stuck on it despite the skill. Spec D169, MS §16.3; topic draft agents.md. |
| L120 | **v0.1 moves to Go 1.27.5 before the release gate:** `go.mod`'s `toolchain go1.27.5`, both `FROM` lines on `golang:1.27.5-trixie` at the linux/amd64 digest security-advisor vetted, `CLAUDE.md`'s line, in one change (MS §5.3's rule); `detmath.Exp`'s source checked unchanged in go1.27.5; `make golden` must move nothing. A wave fix on `v0.1-w9`, security-advisor's post-change check after. | low (three pins and two comments) | go1.27.5 (2026-12-08) fixes six standard-library flaws, two reachable in `archgm`: CVE-2026-97048 (`mime.ParseMediaType`, called by the HTTP guards) and CVE-2026-97050 (`encoding/json` decoding of request bodies), both denial of service; low impact on loopback, higher once the image is online. A patch release changes no language and, per MS §5.5, a move that alters the golden replays is a model change, so the goldens are the check. Rejected: shipping on 1.27.4 with an accepted risk (a decision the owner would have to take, for a fix that costs three lines). Spec D170, MS §5.3, §5.5–§5.7; topic drafts architecture.md, engine.md; plan v25. |
