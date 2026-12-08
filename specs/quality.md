# Quality: tests, CI, performance

Status: draft v3 (2026-12-08: snapshots, arm64 settled: D61, D65).
Feeds the master spec §17; the master spec is authoritative.

**Tests stay to the point** (concept notes C34): every push runs the
tests that target what changed, on small inputs; full scenarios are not
played at every push, nor at every milestone, but by dedicated
whole-game checks every few milestones; the LLM playtest is never
automated.

## 1. Test layers — D32, D52

| Layer | What | Where | When |
|---|---|---|---|
| Unit | each package; the flow equations against **exact values** of the closed forms (M/M/1 `R = D/(1 − ρ)`, Erlang C from its definition), computed by a test helper in high precision, to a relative 1e−9; the research's rounded tables (R/S = 2, 5, 10, 20, 100 at ρ = 0.5…0.99) only as a sanity check; `detmath.Exp` against reference values and its accuracy bound; the `detmath` float-to-integer conversions at and beyond their range; PRNG fixed vectors (xoshiro256\*\*, SplitMix64, Lemire bounds); money parsing and pro-rating to the micro-unit, at the range limits; calendar billing across month lengths and leap years, a game starting on a 1st; the customer model's accumulators and causes | `internal/...` | every push |
| Invariants | randomised checks over seeded inputs: backlog never negative or above `max_queue`; `p_admit`, `X`, `S` in `[0, 1]`; customers never negative; money conserved (balance = start + Σ entries); two states differing only in hidden fields give the same player view, the same actions listing and the same alert evaluations | `internal/...` | every push |
| Loader fuzzing | Go fuzzing of the YAML loader and the canonical JSON round trip (`load(canonical(s)) = s`): the seed corpus on every push, fuzzing proper in the whole-game checks; the input limits (a file over its size cap, nesting past the depth limit, unknown JSON fields, data after the document) refused | `internal/scenario` | every push, whole-game |
| Validator | a fixture per rule: `testdata/scenarios/invalid/<rule>.yaml` with its expected finding (path, line, message code); valid fixtures with their expected reports and warnings, on scenarios of a few game days | `internal/validate` | every push |
| Determinism | the short golden set ([saves-and-replay.md](saves-and-replay.md) §3) on amd64 and arm64; the same run twice in one process gives the same hash; `tools/detfloat` clean; a session loaded from a snapshot equals the same session replayed in full, and a mismatched or corrupted snapshot is ignored ([saves-and-replay.md](saves-and-replay.md) §4) | `testdata/golden`, `internal/save`, CI | every push |
| Alerts and live play | the alert lifecycle (fire, resolve, fire again; acknowledge, no second firing until resolved; delete resolves); the speed held at x1 and `speed_held`; the batch stopping at the firing tick, and lasting at most 10 ms at a speed the machine cannot hold, with no catch-up; a second action on the same box or rule in one tick refused (`already_pending`); every reason `wait` returns for, including an alert that fired and resolved between two waits; author stepping running past a firing alert unless asked to stop on one; join, leave and resume, a server restart included; the save written after an action, on leave, at a checkpoint, at the end and on a normal shutdown; a live game whose actions landed on arbitrary ticks replays identically, and equals the same action log stepped on the author path. The live driver's clock is injected, so these tests never depend on real time. | `internal/live`, `internal/session` | every push |
| Server guards | a foreign `Host` or `Origin` refused; a file path as scenario refused; author operations refused without `--author`; the playtest mode's limits; a body over its cap refused (`too_large`); unknown JSON fields and trailing data refused; the server's timeouts set, with `wait` and the stream lifting the write timeout | `internal/httpapi` | every push |
| CLI and HTTP | end-to-end on a two-day synthetic scenario: played through the `archgm game` commands against a test server, and through the author path with the same action log, giving identical saves; the live SSE stream, opened with a game-time `cadence`, and the NDJSON stream of the same save at that cadence carry the same messages, apart from the live-only `speed` messages and the frames' `speed` field ([api.md](api.md) §7) | `internal/cli`, `internal/httpapi` | every push |
| Generated files | `make generate` leaves the tree unchanged | CI | every push |
| Whole-game checks | `archgm validate` on every `scenarios/*/scenario.yaml`; `archgm replay --verify` on every reference solution and playtest game, on amd64 and arm64; the whole-game golden set; fuzzing for a fixed time; `archgm bench` | `make whole-game` | by hand ([§2](#2-continuous-integration--d32-d52-d65)) |
| Playtest summary | the launcher's summary on hand-written saves and live logs: the verdict (viable, not viable, inconclusive), the first game apart, a dodged event flagged, the reference solution chosen (the first won game without a dodge, else the first won game, flagged), a game left mid-game, a game cut by the time limit (D63) | `tools/playtest` | every push |
| Agents | the LLM playtest of each scenario, at publication, by the owner or the GM; one-off acceptance runs | `bin/playtest` | never in CI |

Bugs are fixed test-first: the failing test reproduces the defect before
the fix.

## 2. Continuous integration — D32, D52, D65

GitHub Actions, **on every push and pull request** (`ci.yml`):

1. `lint`: gofmt, `go vet`, `tools/detfloat`;
2. `test-amd64`: every test marked "every push" above, race detector on
   the packages outside the simulation set;
3. `test-arm64`: the same tests, the short golden set included, on
   arm64 (emulated or native, below);
4. `generated`: `make generate` then `git diff --exit-code`.

**The whole-game checks** (`whole-game.yml`, `make whole-game` locally)
run by hand: every few milestones, as the owner decides; once for v0.1's
acceptance; and after a model change, which also re-records the
reference solutions ([saves-and-replay.md](saves-and-replay.md) §3).
Nothing in CI is gated on wall-clock speed.

**How arm64 runs** (D65, closing O2). By default on the amd64 runner,
under QEMU user-mode emulation: `GOARCH=arm64 go test -exec qemu-aarch64 ./...`
(without the race detector, which emulation does not support). QEMU is
sufficient for this purpose because it executes the arm64 instructions
the compiler emitted, fused multiply-adds included, with their exact
arm64 results: an unrounded product fused on arm64 diverges under QEMU
exactly as on hardware. The repository is private, under a personal
account, so a hosted arm64 runner may or may not be offered to it: when
the repository variable `ARM64_RUNNER` names a native arm64 runner
(GitHub's hosted `ubuntu-24.04-arm`, or a self-hosted machine),
`test-arm64` runs there natively instead, with the same tests. The
workflow works either way, and switching is that one variable.
`make test-arm64` runs the QEMU form locally.

## 3. What "done" means for a change

Tests pass on both architectures; the analyzer is clean; generated files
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
| Load and resume from a snapshot, at any point of a game up to 366 days | ≤ 1 s | a server start, a join after a restart, each author command ([saves-and-replay.md](saves-and-replay.md) §4) |
| A full verified replay of a 60-day game (no snapshot) | ≤ 15 s | `archgm replay --verify`, the first load after an engine change; at the tick target it takes about 10 s |
| Live game at x10,000 | achieved ≥ 95% of target | the speed ladder must be honest |
| A player's request in a live game, at any speed | applied or answered within 50 ms | batches last at most 10 ms of real time |
| Memory, one-year game held by the server | ≤ 200 MB | 14 days of minute history per observable is small |

**Decisions tied to the measurement:**

- **Quiescent macro-step** (time-model §4.5): not built in v0.1. Built
  when a measured mean tick for a supported topology exceeds 10 µs, or a
  year-long validation exceeds 10 minutes.
- **State snapshots** are built in v0.1 ([saves-and-replay.md](saves-and-replay.md)
  §4), not left to the measurement: at the tick target a full replay of
  a 60-day save takes about 10 s and of a year-long one about a minute,
  and every author command and every server start would pay it. The
  canonical encoding exists anyway for the state hash, so the decoder is
  contained.

The measured figures are recorded in the v0.1 release notes.
