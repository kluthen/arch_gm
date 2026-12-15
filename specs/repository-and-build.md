# Repository, Go module, binary, build

Renamed from `architecture.md` on 2026-12-15 (D561): this page keeps
the repository and tooling facts; the code's architecture is the
standing [architecture.md](architecture.md), written at v0.5.1's end.
Its §1 package list, layers and dependency direction are superseded by
that document.

Status: draft v5 (2026-12-09, Go 1.27.5: D170); v4 (2026-12-08, one platform, the development container
and the game image: D74–D76; earlier, YAML v4 and pins: D64). Feeds the
master spec §5; the master spec is authoritative.

## 1. Repository layout — D3

Superseded for the packages, their layers and their dependency
direction by [architecture.md](architecture.md) §1–§2; kept for the
repository's other folders.

```
go.mod                       module github.com/kluthen/arch_gm (go 1.27)
Makefile                     check-env, build, test, golden, generate, lint, bench, whole-game
Dockerfile, .dockerignore    the game image (§7)
.devcontainer/               devcontainer.json, Dockerfile: the development environment (§6)
cmd/archgm/                  the single binary: CLI and server
internal/
  sim/                       clock, tick loop, layer order, queue, state, state hash   (simulation)
  detmath/                   Exp, the platform constraint, the determinism rules' test  (simulation)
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
  [engine.md](engine.md) §5, checked by a test in `internal/detmath`
  (D74). `live`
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

## 3. Dependencies — D36, D64, D74

Standard library first. v0.1 needs one outside module:

| Module | For | Why not the standard library |
|---|---|---|
| `go.yaml.in/yaml/v4`, v4.0.0 (the YAML organisation's maintained parser; v3 only receives security fixes) | the scenario loader, through its node API, with `WithKnownFields` and the `loaderlimits` plugin's nesting-depth limit ([scenario-format.md](scenario-format.md) §1) | no YAML in the standard library |

Command-line parsing uses `flag`; HTTP routing uses `net/http`'s
method-and-path patterns; SSE needs nothing. The module passed the
dependency check of 2026-12-08 at this version, and the project's
`.tech` file lists the platform; the check runs again once `go.mod`
exists, on the version it resolved.

**Base images are dependencies too** (D75, D76), pinned by digest and
checked before first use: `golang:1.27.5-trixie` for the development
container and the game image's build stage,
`gcr.io/distroless/static-debian13:nonroot` for the game image's
runtime. A newer Go patch release moves `go.mod`'s `toolchain` line and
both `FROM` lines together.

## 4. Branches — D31

One branch, `main`, in v0.1. db_audit_gm splits `dev` from a `main` game
branch because players play from a clone and must not find the faults; in
v0.1 the only players are the owner and the playtester, and the
playtester plays a game held by a server process outside its sandbox
([agents.md](agents.md) §3). The question comes back when scenarios are
handed to students as files (v1.0 at the latest, or the publishing path of
the online stage); it is an open question (O7).

## 5. Build and run

- `make build` → `bin/archgm` and `bin/playtest`; `make test`;
  `make golden`; `make generate`; `make lint` (gofmt, `go vet`);
  `make bench`; `make whole-game`.
- The Go version is pinned by `go.mod`'s `go` and `toolchain` lines; CI
  uses exactly that toolchain, since a compiler change may legitimately
  change code generation. **v0.1 pins Go 1.27** (`go 1.27`, and
  `toolchain go1.27.5` at least: 1.27.4 fixes a crash of the HTTP server
  in `http.MaxBytesReader`, which the server relies on, [api.md](api.md)
  §6; D64; 1.27.5 fixes two denial-of-service flaws the server reaches,
  CVE-2026-97048 in `mime.ParseMediaType` and CVE-2026-97050 in
  `encoding/json`; D170). Go 1.24 is out of support; 1.26 leaves support when 1.28
  ships in February 2027, likely during the build (D51). At the first
  build: run the dependency check on the toolchain and the module as
  resolved in `go.mod`.
- Moving to a newer Go during v0.1 is a deliberate change: the golden
  replays must pass unchanged in that change; a change that alters them
  is a model change ([saves-and-replay.md](saves-and-replay.md) §3).
- **One target, checked twice** (D74, [engine.md](engine.md) §5). The
  Makefile exports `GOOS=linux`, `GOARCH=amd64` and `GOAMD64=v1`, and
  every target first runs `make check-env`, which stops unless the Go in
  use is `go.mod`'s toolchain, the target is linux/amd64 at `GOAMD64=v1`,
  and both Dockerfiles' `FROM` lines name that toolchain's version. And
  `internal/detmath`, which every engine build includes, carries a build
  constraint that fails a build for another system, architecture or
  level with a message naming the requirement.

## 6. Development environment — D75

`.devcontainer/` (`devcontainer.json` and a `Dockerfile`) is the one
development environment, linux/amd64: `golang:1.27.5-trixie` (make,
git and the race detector's C compiler included), `GOTOOLCHAIN=local`,
`GOAMD64=v1`. It is the single description of the toolchain;
`make check-env` holds the host (where `GOTOOLCHAIN=auto` fetches
go1.27.5), CI and the game image's build stage to its pins, so `make`
works identically inside and on the host. Builds and tests run wherever
`make` is called; Claude Code (developer sessions, the game master, the
playtester) runs on the host, never in the container. CI builds the
container when `.devcontainer/`, `go.mod` or the `Makefile` changes and
runs `make check-env` in it. Detail: master spec §5.6.

## 7. The game image — D76

`Dockerfile` at the root builds the whole game into an image; the
release delivers the Dockerfile, built locally and never pushed. Build
stage `golang:1.27.5-trixie` (static `archgm`, `CGO_ENABLED=0`,
`GOAMD64=v1`, through the Makefile); runtime
`gcr.io/distroless/static-debian13:nonroot` with `archgm`, the
scenarios (`/game/scenarios`), the generated references and schemas
(`/game/reference`) and a `/data` volume for saves. One command:
`docker run --rm -p 127.0.0.1:8765:8765 -v archgm-data:/data arch_gm`;
the server binds `0.0.0.0:8765` inside, with `ARCHGM_PUBLIC_ADDR`
`127.0.0.1:8765` ([api.md](api.md) §6). Author mode, the playtest
launcher and the agents stay outside. Detail: master spec §5.7.
