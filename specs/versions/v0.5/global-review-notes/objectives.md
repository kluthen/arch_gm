# Global review v0.5, part C: adherence to objectives

Snapshot: /home/bastien/work/arch_gm-wt/review, detached at 7bf43ef (v0.5 complete, release gate not yet run).
Read-only review: no file changed, no make target, no e2e or bench. `atd stats` ran from a scratch copy of `.atd` pointing at the snapshot. Coverage per atom was computed by grepping the `@spec-link` and `@test-link` tags (`atd check --full` outside the repo found no atoms, and running it inside the repo would have written a log there).

Paths below are relative to the snapshot.

---

## 0. In one paragraph

The engine meets its founding principles. Determinism, one binary, a UI that holds no rule, the author path and a versioned scenario contract are all real and well guarded. The weak side is the teaching. There is **no evidence yet that a person learns anything from the game**:

- no human has ever played it (v0.2's G10 has been open since 2026-12-09);
- the only player is an AI playtester. Its procedure hands it the lessons as advice before it starts, it plays the CLI rather than the UI, and its job is defined as viability only;
- the game never tells the player *why* anything happened: the post-mortem is deferred to v1.0, and the omniscient result is for authors only;
- v0.5's own lesson list is mostly not exercised: of its seven lessons, the one reference scenario teaches about one and a half.

Meanwhile the owner's backlog of unratified calls covers four versions. Three of them are "built, not released". The documentation weighs about twice the code.

---

## Ranked findings

### F1. Nothing yet shows that a person learns: no human player, and the AI player is coached (highest impact)

**Evidence**
- v0.2 release notes, `specs/versions/v0.2/release-notes.md:145` and `:178`: "G10, a first-time player … **Not done:** nobody has played it". Still open in v0.3 (`specs/versions/v0.3/release-notes.md`, "Not done", G8) and in v0.4 (`specs/versions/v0.4/release-notes.md:204`, G9). The v0.3 calibration admits it, `release-notes.md:256`: "the costs above come from the game master's lines of play, not from players. A first-time player (v0.2's G10, in G8) would test the same figures from the other side."
- The playtester is told the lessons before it plays. `.claude/skills/playtest/SKILL.md:36-52`: "Set the alert rules first … no data on each box's metrics … customers below their count … If a tier is named, check that a policy can meet it, and test a copy before you need it". `.claude/skills/player-cli/reference.md:260-263` ("The player's advice"): "Set an alert rule on no data for every box"; "Customers are a lagging indicator". These are the lessons of `docs/domain_what_the_player_learns.atom.md` ("seeing a problem in time takes an alert"; "customers are a lagging indicator") and of v0.5 ("An untested backup is a hope", MS v0.5 §1).
- So every report opens the same way: "Alert rules set at x1, before any speed change: `app.cpu=nodata` …". This holds for first-server, launch-week, two-time-zones, big-deal, office-server, coworking-space, power-cut and api-gateway. The v0.1 lesson is never discovered. It is the playtester's opening move.
- The playtester plays through `archgm game …`, never through the browser. The only UI play is the scripted whole-game step, which asserts "Won" and two firings on first-server (`specs/versions/v0.2/release-notes.md`, "The whole-game UI step is a narrow check"). The persona the vision ranks first, the Learner in a browser (`docs/domain_personas_and_goals.atom.md`), has never been tested by anyone exploring.
- The hand checks for the Teacher persona (projected screen H1, keyboard and screen reader H2) are also open since v0.2.
- By design, the playtester's verdict is about viability only (`docs/roadmap.md` §v0.1, "Its job is viability only"). It is honest about that, but then nothing in the process measures learning.

**Why it matters.** The vision's first principle is "learning by consequence, not by lecture" (`docs/vision_arch_gm.atom.md`). A coached AI that wins says the scenario *can* be won. It does not say a student would learn the lesson by losing first.

**Recommendation**
1. Run G10 now, before v0.6's spec: two or three people other than the owner (ideally students), each on first-server and one v0.4 or v0.5 scenario, in the UI. Record what they say caused the losses.
2. Add a **naive game** to `bin/playtest`: a second game per scenario in which the playtester gets only the player reference's commands, without "The player's advice" and without step 3's preset rules. The report then says whether the failure mode was met and felt.
3. Add one field to the playtest report: "Lesson met: did the player meet the lesson's failure and feel its cost?"

### F2. The game never says why: the debrief is deferred to v1.0, though the intent record promises it after every game

**Evidence**
- `docs/domain_what_the_player_learns.atom.md` (STABLE): "a hidden cause is explained after the game, never during it".
- The vision (`docs/vision_arch_gm.atom.md`, "After a game") promises a blameless post-mortem. Every version marks U1.G3 "Learn from a finished game" as **partial** (MS v0.5 §3: "partial: the post-mortem stays v1.0's"). The roadmap puts it in v1.0 (`docs/roadmap.md:678-686`).
- The end result in the player view is counts only (`docs/rule_end_of_game_result.atom.md`). The causes are in the omniscient result, which is author-only (`internal/httpapi/guards.go:106-107`, `rule_omniscient_view_author_only`). The owner ruled out an omniscient view in the UI (spec D479; O12 open).
- The playtests keep hitting this wall:
  - first-server: "What a player could not see: why the box crashed, and whether a crash left alone would have lasted, or cost customers";
  - two-time-zones: "I could not see why the app crashed";
  - office-server: "The rebuild was a gamble I could not price".

**Why it matters.** In the trade's own teaching format, which the roadmap cites (Wheel of Misfortune), the learning happens in the debrief. Ten more versions of mechanics will each add hidden causes that are never revealed.

**Recommendation.** Bring forward a minimal, engine-computed debrief, for v0.6 at the latest:
- a timeline of the game's events with their hidden causes;
- what each incident cost in customers lost and customers not won.

The raw material already exists: the omniscient result, the replay, and the validator's ablation (`internal/validate/ablation.go`). Show it after the game ends, which the domain atom already allows. This is cheaper than any v0.6 mechanic and serves every scenario already written.

### F3. v0.5's lessons are mostly not exercised by any scenario

**Evidence.** Roadmap row v0.5 (`docs/roadmap.md:42`) and MS v0.5 §1 list seven lessons. The one reference scenario, `scenarios/api-gateway`, by its brief's own calls (`scenarios/api-gateway/brief.md`):

| Lesson (MS v0.5 §1) | Exercised? |
|---|---|
| A failure follows the call tree; a gateway is a SPOF | **No.** "no event touches the topology … One lesson per scenario" |
| A quiet box (login) everything depends on | No event; scenery only |
| Someone else's traffic shares your capacity | Present (nightly batch), not tested by the playtest |
| A slow service with a calm CPU is a disk | Not met in play |
| Restores matter; an untested backup is a hope | **Untestable.** "A restore test is not possible: the only test box, db-auth-1, is too small" (playtest report, game 1) |
| A copy next to the original dies with it; a mirror copies the mistake | No (no `backup_broken`, `ransomware` or `region_outage`; replicas are v0.9's) |
| RPO and RTO are outcomes; protection has a price | **Yes**, the lesson played |

- The engine has golden cases for most of these (wave 6: `gateway-tree-gate`, `broken-backup`, `ransomware-recovery`…). Those are tests, not lessons a player meets.
- "That replication … is not a backup" in the roadmap row cannot be taught at v0.5: replicas are v0.9's (MS §2 "Not in v0.5").
- The validator did not warn that a tier on `data.main` can never be tested: no box is large enough to be its test target.

**Recommendation**
1. Before v0.5's release notes call the theme taught, commission two more small scenarios from the game master:
   - "the gateway goes down": the SPOF, with everything behind it idle and healthy-looking;
   - "the backup that silently stopped": a broken backup, found only by a restore test.
2. Size `api-gateway` so that a test target exists, or state in its brief why none does.
3. Move "replication is not a backup" in the roadmap row to v0.9.
4. Add a validator warning: "a tier's data has no box large enough to test a copy into".

### F4. A data loss the scenario tells the player about neither slows the game nor wakes `wait`

**Evidence**
- `internal/live/wait.go:120-138`: a wait returns only on an alert, an offer, an arrival, the end, an until-bound, a stop or its timeout.
- `internal/live/game.go:250-275`: the speed drops only on `StopAlert` and `StopOffer`.
- A `data_lost` notice (critical, `noticed: true`) does neither, in the CLI or in the UI.
- In the playtest (`scenarios/api-gateway/playtest/report.md`, game 1), the player learnt of the loss 6 h 13 min late and lost on the RTO. Games 2 and 3 won only by playing slower around the loss, and game 3 by knowing when it would come.
- The question is listed only in the wave 6 owner end-review list (`specs/versions/v0.5/wave-log.md:1934-1945`, `:1978`). It has no O-number in `specs/open-questions.md`.

**Why it matters.** The lesson is "set a policy that meets the tier, restore when the loss is announced". In play, it turns into a CLI pacing trick: keep your waits short. The precedent already exists: an offer opening drops the speed to x1 and wakes the wait (spec D219, `rule_offer_wakes_the_wait`). A *told* loss is the same kind of thing.

**Recommendation**
- Owner ruling, logged as an O-number now: a told data loss (`noticed: true`) drops the speed to x1 once and wakes the wait, like an offer.
- Untold losses stay silent until v0.6's monitoring. That keeps "seeing costs money" intact.

### F5. The alerts listing leaks omniscient values (a breach of "the player sees only what sensors grant")

**Evidence (code path; not run, review is read-only)**
- `internal/httpapi/routes.go:467` serves `GET …/alerts` with `Alerts(ss, view.Player)`.
- `internal/httpapi/documents.go:295-297` then builds the observable map from `s.Observables(view.Omniscient)`. At `:311-313` it fills each rule's `Observed` value with `s.Read(o)`.
- `internal/session/observe.go:61-62`: for an omniscient observable, `Read` returns `g.OmniscientValue`.
- `internal/sim/observables.go:367`: `OmniscientValue` skips the masks of `playerValue` (`:374-382`): an unseen box's metrics, and a hardware sensor that does not reach its site.
- The UI shows this value as "observed …" in the Alerts tab (`web/src/condition.ts:379-383`).
- So a rule on `app.cpu` for a box behind a failed switch would show its real CPU while the player view shows no data. That tells "up but unreachable" apart from "down", which is what v0.4 teaches you cannot do from afar (coworking-space report).
- No test reads `Observed` (`grep Observed internal/httpapi/*_test.go`: none).
- The contract lists `rule_observables_granted_by_sensors` in its surface (`docs/contract_arch_gm.atom.md`, area 5).

**Recommendation**
- Build the map from the request's view: `s.Observables(v)`, so that `Read` uses `playerValue`.
- Add a test: an unreachable site box whose rule shows no observed value.
- This is a small fix. Confirm the leak with that test first.

### F6. The owner's backlog of unratified calls now spans four versions

**Evidence**
- `specs/versions/README.md:9-12`: v0.2, v0.3 and v0.4 are each "built … not released until the owner's items … close" (G9–G13, H1, H2; G6–G9; G8–G11).
- Register rows: v0.2 56 (only X1–X15 approved, D132), v0.3 53, v0.4 58. v0.5's spec register is closed (D472), but its six waves added end-review lists (`wave-log.md:1270`, `:1539`, `:1973`): D536–D546, ux D520/D529, the `wait` question, seven held atom texts, four still held from earlier waves, and `rule_scenario_size_limits`.
- `specs/decisions.md` reaches D546 in nine days (2026-12-07 to 12-15). `ui_ux/decisions.md` holds about 200 more. Calls are made "in the owner's stead" throughout.
- The STABLE atom revisions proposed at each sync since v0.2 still wait on v0.2's G11 (`specs/versions/v0.3/release-notes.md`, "Not done", "The G11 proposals").
- Several open items have **high** reversal cost and later versions are already built on them: v0.3 V2 "everything an addition", and V3.

**Why it matters**
- The design says silence counts as agreement (`specs/versions/v0.2/review.md`: "Silence on an item is read as agreement once v0.2's build starts"). So the registers are no longer a real check.
- The items with real teaching consequences (G10, the `wait` question, the caps) sit in the same queue as wording calls.

**Recommendation.** Replace the exhaustive review with a triage:
1. The driver extracts the high-reversal items, plus anything that changes what the player sees or learns. Expect about 20.
2. The owner rules on those.
3. One dated ruling accepts the rest as logged.
4. v0.2 to v0.4 are then declared released.
5. Make a rule: no v0.6 preparation until v0.5's list is triaged.

### F7. The intent record has drift, including on the contract surface

**Evidence**
- `atd stats` (608 atoms): 153 DRAFT, 88 REVIEW, 367 STABLE; coverage 0.89; 0 orphans.
- **Contract drift, already merged to main.** `docs/req_segments_and_journeys.atom.md:29` (STABLE, on the contract's surface) says "A segment has 1 to 12 journeys". The code is `internal/scenario/types.go:217` `MaxJourneysPerSegment = 6  // from 12, by M3`. Narrowing a guarantee is a MINOR bump that needs the owner (`contract_arch_gm`, "Versioning"). The contract is still 0.2.1, and the text is "held for the owner" (`wave-log.md:1890-1905`).
- `rule_scenario_size_limits` (DRAFT) says 8 segments and 6 journeys, against 16 segments in the req.
- A STABLE gameplay rule has no link tag: `rule_untested_copy_is_slower` is implemented at `internal/sim/estimate.go:36-41` (`restoreStartUntested`, `untestedSlowdown`) with no `@spec-link`.
- 29 BUSINESS requirements and rules have neither a code nor a test link (15 STABLE). Most are game-master or playtest guidance and are fine without code, for example `rule_data_growth_guidance` and `rule_playtest_never_in_ci`. `req_data_durability` (STABLE) is the exception: it is v0.5's main requirement and has no direct link.
- The teaching goals are thin in the record:
  - `domain_what_the_player_learns` is tagged v0.1 and lists v0.1's lessons only;
  - v0.3 and v0.4 have DOMAIN lesson atoms (`domain_customers_and_business_lessons`, `domain_hardware_lessons`);
  - **v0.5 has none**. Its seven lessons live only in the master spec and the roadmap.

**Recommendation**
- Apply the caps text with the owner's MINOR bump, or revert the caps.
- Tag `rule_untested_copy_is_slower`.
- Add `domain_data_durability_lessons`.
- Have the documentalist report "lessons without a playtested scenario" at each release sync. That ties the record to F3.

### F8. Seven of eight scenarios are won on the first blind try, and over-protection never hurts

**Evidence.** Vision principle 5 says "Solvable, not solved on the first try". Principle 4 says over-protecting costs. Yet every scenario but api-gateway was won in game 1. Specifically:
- **launch-week:** won with **no alert firing at all**, by a pre-emptive resize to vm-4 at GBP 60 a month that "the account could easily afford". The marketing-push lesson was never met.
- **office-server:** game 2's cheaper vendor-ticket line also won ("in this run the vendor-only line was not punished").
- **first-server:** the "felt" daytime crash was restarted within a minute, and no customer was ever lost. The v0.1 lesson "customers who suffer leave" was never seen in play, only in the validator's idle run.
- The v0.3 calibration relies on the game master's lines of play for these costs (`specs/versions/v0.3/release-notes.md:218-256`).

**Recommendation.** Generalise api-gateway's "Lines of play … must end" table, which is good practice, into `scenario-writing`. Every brief then names:
- the naive line, which must lose or hurt;
- the over-protected line, which must cost visibly.

The validator checks them on the author path.

### F9. Scope discipline: good overall, with two exceptions

**Achieved**
- Every master spec has explicit "Not in vN" and "Known limits" sections, each with a target version. Examples: MS v0.5 §2, `specs/versions/v0.4/release-notes.md:207-225`, and the v0.3 notes' "Known limits".
- Open questions carry the deferred items forward: O45, O51–O55, O57, O64.
- The roadmap's renumbering table (`docs/roadmap.md:78-96`) keeps old records readable.

**Exceptions**
1. **Online before v1.0.** The roadmap says everything up to v1.0 is "one local player, no accounts and no hosting" (`docs/roadmap.md:7-11`). Yet the game is publicly reachable at arch.upsilon-hub.com with ISS-004 open, High: "anyone can list every game, join, act on … or delete another visitor's game, and create games without limit". Recommendation: put HTTP basic auth on the Caddy site or take it down, until access control is scoped.
2. **v0.5 grew into two themes** (more boxes, by D415, an owner ruling). The topology half got no teaching scenario (F3), and the build cost of v0.5 went with it.

Other points:
- The `wait` question has no O-number (F4).
- The frozen v0.2–v0.4 limits name old version numbers ("architecture editing (v0.7)"). This is handled by the renumbering table.

### F10. Process versus outcome: the documentation has become a cost of its own

**Evidence**
- The project began 2026-12-07; 1,418 commits; v0.1 to v0.5 built in nine days.
- Prose: `specs/` 2.5 MB, `ui_ux/` 5.3 MB (3.4 MB of it frozen per-version copies), `docs/` 1.9 MB (608 atoms, the lexicon at 67 kB). That is about 1.19 M words of Markdown in specs, ui_ux and docs.
- Code: about 5.2 MB of Go, TypeScript and Vue, tests included (62 k lines of Go, 47 k lines of Go tests, 32 k lines of web source, 27 k lines of web tests).
- Wave costs at API prices:

| Version | Wave costs | Notes |
|---|---:|---|
| v0.4 | $303.15 | `release-notes.md:231-243`; preparation and the gate not counted |
| v0.5 | $235.45 | waves 1–6: $29.20, $35.58, $52.73, $46.42, $20.97, $50.55 |
| v0.2 | up to about $390 | upper bound; the figures mix in other sessions |

- Chunk builders took 37–71% of each v0.5 wave's cost. In wave 6, 63% was "outside chunks": the brief, five rulings, five design rounds, four fixes, the gate and the sync (`wave-log.md:1963-1972`).
- By contrast, the evidence on the project's real goal costs almost nothing: the api-gateway playtest cost **$1.61**, and the v0.1 playtest about $0.39.

**Reading**
- The machinery does serve the founding principles: determinism, the contract, traceability and the UI's rule-free discipline are all demonstrably held (see "Achieved").
- But its output aimed at the owner (registers, held atoms, end-review lists) has outgrown what one owner can read (F6).
- It also measures the engine, not the teaching (F1–F3).
- Roughly half of each wave's spending goes to specifying and recording. Under 1% goes to watching anyone play.

**Recommendation**
- Cap design and ruling rounds per wave.
- Move budget into playtests: several per scenario, including a naive one (F1), plus the human session (G10).
- Shrink the freeze copies: the `ui_ux/versions` snapshots could be git tags rather than 3.4 MB of copied files.
- Make "lessons met in play" a release-gate criterion beside "tests green".

### Minor
- `web/src/durability.ts:123-133` `courierArrived` works out a game event (a courier's arrival) from times in the browser. It only triggers a re-read, so it is low risk. It does bend `rule_ui_holds_no_rule`; a frame flag would be cleaner.
- api-gateway: the objectives stay `pending` after a missed RTO until the end, and the result reads "unresolved" (playtest game 1). This is confusing for a learner.
- `internal/sim/rebuild.go:83` uses `math.Expm1` and `math.Pow`, not `detmath`. They are pure Go on amd64 and the build pins `GOAMD64=v1`, so this is acceptable on the one platform. Note it for any later platform.

---

## What is genuinely achieved

- **Determinism** is held by construction and by test:
  - `internal/detmath` (its own `Exp`) and `TestDeterminismRules` over the simulation and presentation packages (`internal/detmath/rules_test.go:20-29`);
  - golden replays;
  - simulation state kept in slices, not maps (`internal/sim/durability.go:25-31`).
  - The two-time-zones playtest's game 2 reproduced game 1 tick for tick ("`app-nodata` fired at exactly the same tick").
- **One engine, one binary:** `cmd/archgm`, with the UI embedded (`internal/webui/embed.go:12`). The CLI is an HTTP client like the UI.
- **The UI holds no rule,** stated and honoured in the modules: the headers of `web/src/durability.ts` and `web/src/condition.ts`. Generated API types and E2E parity of the actions listing back it up.
- **Sensor-gated player view:** `playerValue` (`internal/sim/observables.go:374-382`) and the omniscient view refused outside author mode (`internal/httpapi/guards.go:106`). F5 is the one hole found.
- **The author path works end to end:** 8 scenarios, each validated (`validation.json`, the felt-or-unnoticed ablation) and playtested blind. The game master stops and reports rather than inventing mechanics.
- **The scenario contract:** format version 1, strict YAML, unknown names rejected with the known list, generated schemas, a single CONTRACT atom with semver rules.
- **Real lessons were learnt by consequence in four playtests:**
  - big-deal: cash flow against net-60 invoices, saved by a committed-use offer;
  - coworking-space: the landlord's line, 24 h and 3 customers lost;
  - power-cut: a failed UPS found and replaced before the next cuts;
  - api-gateway game 1→2: a detection delay costs the RTO.
- **Performance budgets met:** M1, M3 and M4 within budget at v0.5.

## Sources read

README.md; docs/overview.md; docs/roadmap.md (overview, v0.1–v0.5, cross-cutting, risks); the vision, contract, what_the_player_learns and personas atoms; specs/versions/v0.5/master-spec.md §1–§3; v0.5 wave-log wave 6; the v0.2, v0.3 and v0.4 release notes (not done, limits, cost); the v0.2–v0.5 review.md headers; specs/open-questions.md; issues/; all eight playtest reports; the api-gateway brief; the playtest and player-cli skills; code spot checks as cited.
