# Architecture: repository, Go module, binary

Status: draft v3 (2026-12-08, YAML v4 and pins: D64). Feeds the master
spec §5; the master spec is authoritative.

## 1. Repository layout — D3

```
go.mod                       module github.com/kluthen/arch_gm (go 1.27)
Makefile                     build, test, test-arm64, golden, generate, lint, bench, whole-game
cmd/archgm/                  the single binary: CLI and server
internal/
  sim/                       clock, tick loop, layer order, queue, state, state hash   (simulation)
  detmath/                   Exp (and Log if needed), deterministic                     (simulation)
  rng/                       xoshiro256**, SplitMix64, streams                          (simulation)
  money/                     micro-unit amounts, exact decimal parsing and display      (simulation)
  flow/                      the flow model                                             (simulation)
  customers/                 segments and their trait models                            (simulation)
  ledger/                    journal, usage meters, billing                             (simulation)
  registry/                  the registry framework: entries, parameter specs, docs
  content/                   v0.1's registry entries, one file per entry               (simulation)
  scenario/                  format types, strict YAML loader, canonical JSON, schema generation
  validate/                  validator stages and report                               (presentation)
  view/                      visibility: views, observables, sensors                    (presentation)
  avail/                     availability: the three layers, the listing                (presentation)
  session/                   the game: new, load (the verified replay), act, alert actions, step, journals, snapshot capture and restore, save   (presentation)
  save/                      the save document and the snapshot file: format, strict reading, atomic writing; the golden replay tests
  stream/                    stream messages, NDJSON and SSE encoders                  (presentation)
  live/                      the live driver: games held, join and leave, pacing, speed, the drop to x1, wait
  httpapi/                   the HTTP server and its guards
  client/                    the player commands' HTTP client
  cli/                       the commands: player, author, headless
tools/
  detfloat/                  the determinism analyzer (go/analysis)
  playtest/                  the playtest launcher (Go, not linked into archgm) and its summary
  gen-sources.py             (existing) research sources register
schema/                      generated JSON Schemas (scenario, save, api, stream, validation report)
scenarios/<id>/              GM-written scenarios ([scenario-format.md](scenario-format.md) §7)
testdata/
  scenarios/                 hand-written fixtures: valid and invalid scenarios for tests
  golden/                    golden replays ([saves-and-replay.md](saves-and-replay.md) §3)
.claude/
  agents/                    game-master.md, playtester.md
  skills/                    scenario-writing/, scenario-catalog/, playtest/, player-cli/
  playtester.settings.json
.github/workflows/ci.yml     every push: the targeted tests
.github/workflows/whole-game.yml   run by hand: the whole-game checks
.archgm/                     the local server's games and saves (git-ignored)
.playtest/                   playtest sandboxes and their servers' data (git-ignored)
CLAUDE.md                    developer-session instructions
docs/  specs/  ui_ux/        input record, spec tree, UI/UX tree
```

- **Packages marked (simulation)** compute game state; **packages marked
  (presentation)** compute what a client is shown, or the validator's
  report, from it. Both are under the arithmetic rules of
  [engine.md](engine.md) §5, checked by `tools/detfloat` (D51). `live`
  reads the wall clock to pace the game and is under neither: it never
  computes a game quantity.
- **Everything is `internal/`** in v0.1: the binary is the only public
  surface. A package moves out of `internal/` only when an outside
  consumer needs it (for instance a Go-side tool of the online stage).
- **Dependency direction:** `sim` knows the model packages; the model
  packages know `rng`, `detmath`, `money` and `registry` only; `view`,
  `avail` and `session` sit above `sim`; `live` sits above `session`;
  transports (`httpapi`, `stream`) sit above `live` and `session` and
  never touch `sim` directly; `session` uses `save` for the save
  document and the snapshot file, and `save` never imports `session`
  or anything above it: replay, checkpoint verification and the
  snapshot's capture, validity check and restore live in `session`
  (the golden tests, an external test package, may import both);
  `cli` uses `client` for the player commands and `session` for the
  author and headless ones. No cycle, checked by the Go compiler and
  kept by review.

## 2. One binary — D4

`archgm` is the CLI, the validator, the replayer, the benchmark and the
server ([api.md](api.md) §5). One binary means one engine: the GM's
validator, the playtester's server and the UI's server cannot disagree
about the rules.

## 3. Dependencies — D36, D64

Standard library first. v0.1 needs two outside modules:

| Module | For | Why not the standard library |
|---|---|---|
| `go.yaml.in/yaml/v4`, v4.0.0 (the YAML organisation's maintained parser; v3 only receives security fixes) | the scenario loader, through its node API, with `WithKnownFields` and the `loaderlimits` plugin's nesting-depth limit ([scenario-format.md](scenario-format.md) §1) | no YAML in the standard library |
| `golang.org/x/tools/go/analysis`, v0.53.0 | `tools/detfloat` only (not linked into `archgm`) | the analysis framework |

Command-line parsing uses `flag`; HTTP routing uses `net/http`'s
method-and-path patterns; SSE needs nothing. Both modules passed the
dependency check of 2026-12-08 at these versions, and the project's
`.tech` file lists the platform; the check runs again once `go.mod`
exists, on the versions it resolved.

## 4. Branches — D31

One branch, `main`, in v0.1. db_audit_gm splits `dev` from a `main` game
branch because players play from a clone and must not find the faults; in
v0.1 the only players are the owner and the playtester, and the
playtester plays a game held by a server process outside its sandbox
([agents.md](agents.md) §3). The question comes back when scenarios are
handed to students as files (v1.0 at the latest, or the publishing path of
the online stage); it is an open question (O7).

## 5. Build and run

- `make build` → `bin/archgm` and `bin/playtest`; `make test`; `make test-arm64` (QEMU, see
  [quality.md](quality.md)); `make golden`; `make generate`; `make lint`
  (gofmt, `go vet`, `tools/detfloat`); `make bench`.
- The Go version is pinned by `go.mod`'s `go` and `toolchain` lines; CI
  uses exactly that toolchain, since a compiler change may legitimately
  change code generation. **v0.1 pins Go 1.27** (`go 1.27`, and
  `toolchain go1.27.4` at least: 1.27.4 fixes a crash of the HTTP server
  in `http.MaxBytesReader`, which the server relies on, [api.md](api.md)
  §6; D64). Go 1.24, on which the arm64 fusion was observed, is out of
  support; 1.26 leaves support when 1.28 ships in February 2027, likely
  during the build (D51). At the first build: check again that the arm64
  backend fuses a multiply and an add (the rounding rule does not depend
  on it, but the evidence for it was gathered on 1.24), and run the
  dependency check on the toolchain and the two modules as resolved in
  `go.mod`.
- Moving to a newer Go during v0.1 is a deliberate change: the golden
  replays are re-verified on both architectures in the same change.
- Builds pin `GOAMD64=v1` and `GOARM64=v8.0`, the baseline instruction
  sets, as a second line of defence beside the explicit rounding rule.
