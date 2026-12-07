# Quality: tests, CI, performance

Status: draft v1

## 1. Test layers — D32

| Layer | What | Where |
|---|---|---|
| Unit | each package; table tests of the flow equations against the research's computed tables (M/M/1 knee: R/S = 2, 5, 10, 20, 100 at ρ = 0.5…0.99; Erlang C table for c = 1, 4, 16); `detmath.Exp` against reference values and its accuracy bound; PRNG fixed vectors (xoshiro256\*\*, SplitMix64, Lemire bounds); money parsing and pro-rating to the micro-unit; calendar billing across month lengths and leap years | `internal/...` |
| Invariants | randomised checks over seeded inputs: backlog never negative or above `max_queue`; `p_admit`, `X`, `S` in `[0, 1]`; customers never negative; money conserved (balance = start + Σ entries); availability listing never depends on hidden state (two states differing only in hidden fields give the same listing) | `internal/...` |
| Loader fuzzing | Go fuzzing of the YAML loader and the canonical JSON round trip (`load(canonical(s)) = s`) | `internal/scenario` |
| Validator | a fixture per rule: `testdata/scenarios/invalid/<rule>.yaml` with its expected finding (path, line, message code); valid fixtures with their expected reports | `internal/validate` |
| Determinism | golden replays ([saves-and-replay.md](saves-and-replay.md) §3) on amd64 and arm64; the same idle run twice in one process gives the same hash; `tools/detfloat` clean | `testdata/golden`, CI |
| CLI and HTTP | end-to-end: play the simplest scenario through `archgm game` commands from a script, and through the HTTP server with `httptest`, and compare the two saves (identical) and the SSE stream with the NDJSON one (identical messages for the same cadence) | `internal/cli`, `internal/httpapi` |
| Scenarios | `archgm validate` on every `scenarios/*/scenario.yaml`; `archgm replay --verify` on every `scenarios/*/playtest/solution.save.json` | CI |
| Generated files | `make generate` leaves the tree unchanged | CI |
| Agents | the LLM playtest of each scenario, at publication, by hand or by the GM; never in CI | `tools/playtest` |

Bugs are fixed test-first: the failing test reproduces the defect before
the fix.

## 2. Continuous integration — D32

GitHub Actions, on every push and pull request:

1. `lint`: gofmt, `go vet`, `tools/detfloat`;
2. `test-amd64`: all tests, race detector on the non-simulation packages;
3. `test-arm64`: all tests including the golden replays, on an arm64
   machine;
4. `generated`: `make generate` then `git diff --exit-code`;
5. `scenarios`: validate every scenario, verify every reference solution.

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
commit and says so; the spec tree is updated in the same change when a
behaviour changes.

## 4. Performance budget — D33

The measurement the roadmap asks for ("cost per tick, measured") is
`archgm bench`: it runs a scenario headless and reports nanoseconds per
tick, overall and per layer, and ticks per second. A Go benchmark runs the
same loop.

| Budget | Target | Why |
|---|---|---|
| Mean tick, v0.1 topology, amd64 CI runner | ≤ 2 µs (ceiling 10 µs) | x10,000 allows 100 µs per tick; the rest is headroom for later topologies |
| Idle run of a six-week scenario (3.6 M ticks) | ≤ 10 s | the validator runs several |
| Full validation of the simplest scenario | ≤ 60 s | the GM iterates on it |
| One `archgm game` command at the end of a 60-day game | ≤ 5 s | the test agent issues dozens; each replays |
| Live session at x10,000 | achieved ≥ 95% of target | the speed ladder must be honest |
| Memory, one-year game | ≤ 200 MB | 14 days of minute history per observable is small |

**Decisions tied to the measurement:**

- **Quiescent macro-step** (time-model §4.5): not built in v0.1. Built
  when a measured mean tick for a supported topology exceeds 10 µs, or a
  year-long validation exceeds 10 minutes.
- **State snapshots** (decoding a saved state instead of replaying): not
  built in v0.1 unless the per-command budget above is missed on the
  simplest scenario. The canonical encoding exists anyway for the state
  hash, so adding the decoder is contained.

The measured figures are recorded in the v0.1 release notes.
