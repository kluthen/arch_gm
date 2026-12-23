# Quality: tests, CI, performance

Status: draft v9 (2026-12-14: v0.5's budget, §7; §4's x10,000 row and
the macro-step's trigger read for v0.5's cap scenario, spec D430, a
call for the owner's review); v8 (2026-12-09: v0.3's budget, §6, spec D214); v7 (2026-12-09: §5, what the declared intent covers:
D83, D173). v6 (2026-12-08: the validator tested without the race
detector: D127; `Exp`'s accuracy test: D77; one platform,
no arm64, the development container and the game image: D74–D76;
earlier, snapshots: D61).
Feeds the master spec §17; the master spec is authoritative.

**Tests stay to the point** (concept notes C34): every push runs the
tests that target what changed, on small inputs; full scenarios are not
played at every push, nor at every milestone, but by dedicated
whole-game checks every few milestones; the LLM playtest is never
automated. Everything runs on the one supported platform
([engine.md](engine.md) §5, D74).

## 1. Test layers — D32, D52

| Layer | What | Where | When |
|---|---|---|---|
| Unit | each package; the flow equations against **exact values** of the closed forms (M/M/1 `R = D/(1 − ρ)`, Erlang C from its definition), computed by a test helper in high precision, to a relative 1e−9; the research's rounded tables (R/S = 2, 5, 10, 20, 100 at ρ = 0.5…0.99) only as a sanity check; `detmath.Exp` within one unit in the last place of `e^x` computed in high precision and within two of `math.Exp` (itself up to about 1.5 off on x86-64), and its exact bits on a fixed sample of inputs; PRNG fixed vectors (xoshiro256\*\*, SplitMix64, Lemire bounds); money parsing and pro-rating to the micro-unit, at the range limits; calendar billing across month lengths and leap years, a game starting on a 1st; the customer model's accumulators and causes | `internal/...` | every push |
| Invariants | randomised checks over seeded inputs: backlog never negative or above `max_queue`; `p_admit`, `X`, `S` in `[0, 1]`; customers never negative; money conserved (balance = start + Σ entries); two states differing only in hidden fields give the same player view, the same actions listing and the same alert evaluations | `internal/...` | every push |
| Loader fuzzing | Go fuzzing of the YAML loader and the canonical JSON round trip (`load(canonical(s)) = s`): the seed corpus on every push, fuzzing proper in the whole-game checks; the input limits (a file over its size cap, nesting past the depth limit, unknown JSON fields, data after the document) refused | `internal/scenario` | every push, whole-game |
| Validator | a fixture per rule: `testdata/scenarios/invalid/<rule>.yaml` with its expected finding (path, line, message code); valid fixtures with their expected reports and warnings, on scenarios of a few game days | `internal/validate` | every push |
| Determinism | the short golden set ([saves-and-replay.md](saves-and-replay.md) §3); the same run twice in one process gives the same hash; the determinism rules' source test ([engine.md](engine.md) §5); a build for another target or at another `GOAMD64` level fails; a session loaded from a snapshot equals the same session replayed in full, and a mismatched or corrupted snapshot is ignored ([saves-and-replay.md](saves-and-replay.md) §4) | `testdata/golden`, `internal/save`, `internal/detmath`, CI | every push |
| Alerts and live play | the alert lifecycle (fire, resolve, fire again; acknowledge, no second firing until resolved; delete resolves); the speed held at x1 and `speed_held`; the batch stopping at the firing tick, and lasting at most 10 ms at a speed the machine cannot hold, with no catch-up; a second action on the same box or rule in one tick refused (`already_pending`); every reason `wait` returns for, including an alert that fired and resolved between two waits; author stepping running past a firing alert unless asked to stop on one; join, leave and resume, a server restart included; the save written after an action, on leave, at a checkpoint, at the end and on a normal shutdown; a live game whose actions landed on arbitrary ticks replays identically, and equals the same action log stepped on the author path. The live driver's clock is injected, so these tests never depend on real time. | `internal/live`, `internal/session` | every push |
| Server guards | a foreign `Host` or `Origin` refused, and the public address (`--public-addr`) accepted in place of the bound one; a file path as scenario refused; author operations refused without `--author`; the playtest mode's limits; a body over its cap refused (`too_large`); unknown JSON fields and trailing data refused; the server's timeouts set, with `wait` and the stream lifting the write timeout | `internal/httpapi` | every push |
| CLI and HTTP | end-to-end on a two-day synthetic scenario: played through the `archgm game` commands against a test server, and through the author path with the same action log, giving identical saves; the live SSE stream, opened with a game-time `cadence`, and the NDJSON stream of the same save at that cadence carry the same messages, apart from the live-only `speed` messages and the frames' `speed` field ([api.md](api.md) §7) | `internal/cli`, `internal/httpapi` | every push |
| Generated files | `make generate` leaves the tree unchanged | CI | every push |
| Whole-game checks | `archgm validate` on every `scenarios/*/scenario.yaml`; `archgm replay --verify` on every reference solution and playtest game; the whole-game golden set; fuzzing for a fixed time; `archgm bench`; the game image ([repository-and-build.md](repository-and-build.md) §7) builds, starts with one command, and serves a game joined, played for a few actions and left through the client against it, its save then on the volume and reloaded by a new container | `make whole-game` | by hand ([§2](#2-continuous-integration--d32-d52-d74)) |
| Playtest summary | the launcher's summary on hand-written saves and live logs: the verdict (viable, not viable, inconclusive), the first game apart, a dodged event flagged, the reference solution chosen (the first won game without a dodge, else the first won game, flagged), a game left mid-game, a game cut by the time limit (D63) | `tools/playtest` | every push |
| Agents | the LLM playtest of each scenario, at publication, by the owner or the GM; one-off acceptance runs | `bin/playtest` | never in CI |

Bugs are fixed test-first: the failing test reproduces the defect before
the fix.

## 2. Continuous integration — D32, D52, D74

GitHub Actions, **on every push and pull request** (`ci.yml`):

1. `lint`: gofmt, `go vet`, and a build at `GOAMD64=v3` that must fail
   (the platform constraint, [repository-and-build.md](repository-and-build.md) §5);
2. `test`: every test marked "every push" above, race detector on
   the packages outside the simulation set and the validator (neither
   starts a goroutine), with Go installed from
   `go.mod`'s toolchain line;
3. `generated`: `make generate` then `git diff --exit-code`;
4. `devcontainer`, when `.devcontainer/`, `go.mod` or the `Makefile`
   changed: builds the development container and runs `make check-env`
   inside it ([repository-and-build.md](repository-and-build.md) §6).

Every job runs through `make`, so `make check-env` holds it to the
pinned toolchain and target.

**The whole-game checks** (`whole-game.yml`, `make whole-game` locally)
run by hand: every few milestones, as the owner decides; once for v0.1's
acceptance; and after a model change, which also re-records the
reference solutions ([saves-and-replay.md](saves-and-replay.md) §3).
Nothing in CI is gated on wall-clock speed. The whole-game checks run
on the reference machine (`make whole-game`, which needs Docker for the
game image) or by hand in `whole-game.yml`.

No arm64 job and no emulation: arm64 is not a supported platform (D74,
superseding D65 and the arm64 part of D32).

## 3. What "done" means for a change

Tests pass; `make check-env` and the lint are clean; generated files
are current; a model change regenerates the golden files in the same
commit, says so, and is followed by a whole-game check; the spec is
updated in the same change when a behaviour changes.

## 4. Performance budget — D33, D52, D61

The measurement the roadmap asks for ("cost per tick, measured") is
`archgm bench`: it runs a scenario headless and reports nanoseconds per
tick, overall and per layer, and ticks per second. A Go benchmark runs the
same loop.

**Budgets are measured on the reference machine,** the owner's
development machine, whose processor and Go version are recorded with
the figures. CI runners are shared and noisy: CI may print timings, but
never fails on them.

| Budget | Target | Why |
|---|---|---|
| Mean tick, v0.1 topology | ≤ 2 µs (ceiling 10 µs) | x10,000 allows 100 µs per tick; the rest is headroom for later topologies |
| Idle run of a six-week scenario (3.6 M ticks) | ≤ 10 s | the validator runs several |
| Full validation of the simplest scenario | ≤ 60 s | the GM iterates on it |
| Load and resume from a snapshot, at any point of a game up to 366 days | ≤ 1 s on small games; at v0.5's caps the replay since the last game midnight, up to 23 h, adds about 7 s (computed, 2026-12-23) | a server start, a join after a restart, each author command ([saves-and-replay.md](saves-and-replay.md) §4) |
| A full verified replay of a 60-day game (no snapshot) | ≤ 15 s | `archgm replay --verify`, the first load after an engine change; at the tick target it takes about 10 s |
| Live game at x10,000 | achieved ≥ 95% of target, for a scenario whose mean tick is within 95 µs; beyond it (a scenario at v0.5's caps), the achieved speed shown as it is (D430) | the speed ladder must be honest |
| A player's request in a live game, at any speed | applied or answered within 50 ms | batches last at most 10 ms of real time |
| Memory, one-year game held by the server | ≤ 200 MB | 14 days of minute history per observable is small |

**Decisions tied to the measurement:**

- **Quiescent macro-step** (time-model §4.5): not built in v0.1. Built
  when a measured mean tick for a supported topology exceeds 10 µs, or a
  year-long validation exceeds 10 minutes. From v0.5 the tick is read
  on the reference scenarios (the first, v0.3's, v0.5's), not on the
  cap scenario, whose purpose is to set the caps (D430).
- **State snapshots** are built in v0.1 ([saves-and-replay.md](saves-and-replay.md)
  §4), not left to the measurement: at the tick target a full replay of
  a 60-day save takes about 10 s and of a year-long one about a minute,
  and every author command and every server start would pay it. The
  canonical encoding exists anyway for the state hash, so the decoder is
  contained.

The measured figures are recorded in the v0.1 release notes.

## 5. What the declared intent covers — D83, D173

The ATD atoms (`docs/*.atom.md`) and their link tags record business
intent only. Tooling is outside them unless it serves a stated business
requirement: no atom names a Makefile target, a CI job, `check-env`, the
development container, a toolchain pin or harness plumbing.
`@spec-link` and `@test-link` go in Go code; agent, skill, script and
Dockerfile files carry none, and the business intent they serve stays in
the atoms.

## 6. v0.3: performance budget (D214)

- **The first scenario keeps v0.1's budget** (a tick ≤ 2 µs, a
  six-week idle run ≤ 10 s, its validation ≤ 60 s).
- **A v0.3 reference scenario** (`testdata/scenarios/valid/v03-reference`:
  three segments, one of them `contract` with 10 accounts, seven
  journeys, two offers, a push, a background event, eight weeks):
  a tick ≤ 5 µs on average (ceiling 20 µs), an eight-week idle run
  ≤ 30 s, its full validation ≤ 3 minutes with the runs in parallel.
  `archgm bench` and `make bench` run both scenarios.
- Cost per tick grows with call classes (segments × journeys × steps,
  at most 96) and stays one Erlang C per box; per minute, with
  segments and accounts.

## 7. v0.5: performance budget (D425, D430)

- Every earlier scenario keeps its budget.
- **The v0.5 reference scenario** (six boxes, a gated login, a nightly
  workload, a third party's inbound events, three segments): a tick
  ≤ 10 µs on average (ceiling 30 µs).
- **The cap scenario** (every cap full): a tick ≤ 100 µs on average
  (ceiling 250 µs); the caps are set from `make bench` so that it
  holds (D421). `archgm bench` and `make bench` run both.
- The flow visits a box's classes through a per-box index built at
  layout time, never by scanning every journey
  ([topology-and-call-trees.md](topology-and-call-trees.md) §4.4, §12).
