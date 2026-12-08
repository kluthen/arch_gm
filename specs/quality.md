# Quality: tests, CI, performance

Status: draft v2 (2026-12-08: tests to the point, live play). Feeds the
master spec §17; the master spec is authoritative.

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
| Loader fuzzing | Go fuzzing of the YAML loader and the canonical JSON round trip (`load(canonical(s)) = s`): the seed corpus on every push, fuzzing proper in the whole-game checks | `internal/scenario` | every push, whole-game |
| Validator | a fixture per rule: `testdata/scenarios/invalid/<rule>.yaml` with its expected finding (path, line, message code); valid fixtures with their expected reports and warnings, on scenarios of a few game days | `internal/validate` | every push |
| Determinism | the short golden set ([saves-and-replay.md](saves-and-replay.md) §3) on amd64 and arm64; the same run twice in one process gives the same hash; `tools/detfloat` clean | `testdata/golden`, CI | every push |
| Alerts and live play | the alert lifecycle (fire, resolve, fire again; acknowledge, no second firing until resolved; delete resolves); the speed held at x1 and `speed_held`; the batch stopping at the firing tick; every reason `wait` returns for; join, leave and resume, a server restart included; the save written after an action, on leave, at a checkpoint and at the end; a live game whose actions landed on arbitrary ticks replays identically, and equals the same action log stepped on the author path. The live driver's clock is injected, so these tests never depend on real time. | `internal/live`, `internal/session` | every push |
| Server guards | a foreign `Host` or `Origin` refused; a file path as scenario refused; author operations refused without `--author`; the playtest mode's limits | `internal/httpapi` | every push |
| CLI and HTTP | end-to-end on a two-day synthetic scenario: played through the `archgm game` commands against a test server, and through the author path with the same action log, giving identical saves; the SSE stream and the NDJSON one carry the same messages for the same cadence (but the live-only `speed` messages) | `internal/cli`, `internal/httpapi` | every push |
| Generated files | `make generate` leaves the tree unchanged | CI | every push |
| Whole-game checks | `archgm validate` on every `scenarios/*/scenario.yaml`; `archgm replay --verify` on every reference solution and playtest game, on amd64 and arm64; the whole-game golden set; fuzzing for a fixed time; `archgm bench` | `make whole-game` | by hand ([§2](#2-continuous-integration--d32-d52)) |
| Agents | the LLM playtest of each scenario, at publication, by the owner or the GM; one-off acceptance runs | `tools/playtest` | never in CI |

Bugs are fixed test-first: the failing test reproduces the defect before
the fix.

## 2. Continuous integration — D32, D52

GitHub Actions, **on every push and pull request** (`ci.yml`):

1. `lint`: gofmt, `go vet`, `tools/detfloat`;
2. `test-amd64`: every test marked "every push" above, race detector on
   the packages outside the simulation set;
3. `test-arm64`: the same tests, the short golden set included, on an
   arm64 machine;
4. `generated`: `make generate` then `git diff --exit-code`.

**The whole-game checks** (`whole-game.yml`, `make whole-game` locally)
run by hand: every few milestones, as the owner decides; once for v0.1's
acceptance; and after a model change, which also re-records the
reference solutions ([saves-and-replay.md](saves-and-replay.md) §3).
Nothing in CI is gated on wall-clock speed.

**How arm64 runs.** On a native arm64 runner when the repository's plan
provides one (GitHub's hosted `ubuntu-24.04-arm`, or a self-hosted
machine). Otherwise, on the amd64 runner under QEMU user-mode emulation:
`GOARCH=arm64 go test -exec qemu-aarch64 ./...`. QEMU is sufficient for
this purpose because it executes the arm64 instructions the compiler
emitted, fused multiply-adds included, with their exact arm64 results:
an unrounded product fused on arm64 diverges under QEMU exactly as on
hardware. Native is faster; which one is used depends on the plan (O2).
`make test-arm64` does the same locally.

## 3. What "done" means for a change

Tests pass on both architectures; the analyzer is clean; generated files
are current; a model change regenerates the golden files in the same
commit, says so, and is followed by a whole-game check; the spec is
updated in the same change when a behaviour changes.

## 4. Performance budget — D33, D52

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
| Load and resume: a verified replay of the save of a 60-day game | ≤ 5 s | a server start, a join after a restart, each author command |
| Live game at x10,000 | achieved ≥ 95% of target | the speed ladder must be honest |
| A player's request in a live game, at any speed | applied or answered within 50 ms | batches last at most 10 ms of real time |
| Memory, one-year game held by the server | ≤ 200 MB | 14 days of minute history per observable is small |

**Decisions tied to the measurement:**

- **Quiescent macro-step** (time-model §4.5): not built in v0.1. Built
  when a measured mean tick for a supported topology exceeds 10 µs, or a
  year-long validation exceeds 10 minutes.
- **State snapshots** (decoding a saved state instead of replaying): not
  built in v0.1 unless the load-and-resume budget above is missed on the
  simplest scenario. The canonical encoding exists anyway for the state
  hash, so adding the decoder is contained.

The measured figures are recorded in the v0.1 release notes.
