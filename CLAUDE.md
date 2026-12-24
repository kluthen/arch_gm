# arch_gm

A teaching game about service architecture and SRE: see README.md (the
game first, then development). Outside contributors follow
[CONTRIBUTING.md](CONTRIBUTING.md), the dev team's contributor brief,
kept as a verbatim copy of it: the records below are what it describes.
The repository is public, under the MIT licence.

## Words

Use the terms in [docs/lexicon.md](docs/lexicon.md), in discussion,
docs, specs, code, API and game text. When a new idea gets a name, or
the owner (not an SRE) uses an everyday word for something the trade
names differently, say the right term once, gently, and add or correct
the lexicon entry in the same change. The spec's glossary follows the
lexicon.

## Declared intent

This project records its declared intent with ATD: atoms in
`docs/*.atom.md`, linked from code by `@spec-link` / `@test-link`, managed
with the `atd` tool. `documentalist` owns it; leaders gate every change
through it (skill `intent-gating-protocol`).

## Coding rules

The owner's coding rules hold, adapted here. "Soft" means the gate
names the offender and its excess counts against the ratchet; a
break is said in the commit. *Checked* rules are figures in `make
quality`; *reviewed* ones are read at review.

- **Size (checked, soft).** Go: a function at most 200 lines, nesting
  at most 5 levels, a file at most 600 lines (past 800, a refactor
  candidate). UI (TypeScript, Vue): a function at most 200 lines,
  nesting at most 5, a file or component at most 600 lines. For these
  the figure is the total excess over each limit, so splitting an
  offender always lowers it. A Go type has at most 40 methods and 20
  fields, checked per type, with no total: a type over a limit is on
  `tools/quality/type-exceptions.txt` at a ceiling that only falls
  (adding a line or raising a ceiling is the owner's decision), or the
  gate fails. `sim.Game` is at its ceilings: a new subsystem adds no
  field or method to it.
- **Size budget (checked, hard).** Every Go package and every folder of
  `web/` has a planned size in functions and lines,
  `tools/quality/package-sizes.txt`, one column a cut, and `sim.Game`
  five planned figures of its own. `make quality` and `make
  quality-chunk` fail on a package or folder over its plan plus the
  margin (2 functions or 2 %, 60 lines or 3 %, the larger), one without
  a row, a row without one, or a `Game` figure over its plan (no
  margin). It is outside the ratchet: neither the baseline nor
  `QUALITY_ALLOW` reaches it. Lowering a figure is anyone's; raising one
  or adding a row is the owner's decision. It holds for every version.
- **Ownership (checked, in `make test-go`).** `tools/quality/ownership`,
  for the owners its table (`owners.txt`) marks split or done: no
  function touches an unexported field of another owner's type, and none
  of their files reaches `Game`. A read-only view changes no state and
  hands none out. A new package under `internal/sim` is added to the
  table by hand: nothing reports one left out.
- **Dependencies (checked).** The package direction: `httpapi`,
  `stream`, `live` and `client` never import `sim`; only `sim` and the
  packages under it import one under `internal/sim/`, and those never
  import `sim`; `save` never imports `session`; `registry` imports no
  model package but `customers`, the one known exception. A test
  (`internal/deps_test.go`) lists the allowed directions, described in
  `specs/architecture.md`.
- **Architecture (reviewed).** `specs/architecture.md` describes the
  code as it is; a change of structure updates it in the same change.
  `specs/growth.md` holds the rules a new part follows, changed only
  with the owner's sign-off.
- **Responsibility (reviewed).** One package, one sentence. No god
  object: a type's methods grouped by responsibility, three or more
  groups of four or more are separate types. A feature's state lives
  with the feature. Interfaces are defined by their consumer.
- **Kinds (reviewed).** A closed vocabulary is a named type with
  constants; a registry name is an identity, resolved once to its
  entry, never switched on in several places. A switch of five or
  more cases each delegating is a registry. The UI renders a kind
  from what the server says about it.
- **Duplication (reviewed; `dupl` and `jscpd` checked).** One
  implementation per rule, format and conversion.
- **Errors (reviewed).** Fail loud; no silent default. No untyped
  values outside a serialization boundary.
- **Tests (reviewed).** Every feature has its working-path test; a bug
  is a failing test before its fix; new tests drive code through its
  surface.

## Dependency security

This project lists the technologies it runs on in `.tech` (platforms,
versions, accepted risks); package dependencies are read from the
lockfiles. Known vulnerabilities land in `SECURITY_TODO.md` from the daily
`cve-watch` sweep. `security-advisor` keeps both; leaders call it before
and after any dependency change.

## Developer sessions

- A developer session works on the engine, its tools and its documents;
  it is not a game. A request for a new or changed scenario goes to the
  `game-master` agent, a playtest to `bin/playtest <id>`; the README's
  "Write your own scenario" says how a user does both. The game master
  and the playtester are their own
  agents (`.claude/agents/`).
- Read [specs/README.md](specs/README.md) first: it says where the spec,
  the build plan and the decisions are.
- To add a subsystem to the engine, follow
  [docs/adding-a-subsystem.md](docs/adding-a-subsystem.md): the files in
  order, the check that holds each and the command that proves it.
- Build and test through `make` on the host: `make check-env`, `build`
  (the UI, then `archgm` with it embedded), `test`, `lint`, `e2e`,
  `check-lockfile`, `generate`; `test-go`, `lint-go`, `test-web` and
  `lint-web` run one half. Every target runs `check-env` first (its Go
  part alone for the Go-only targets). A plain `go build` or `go test`
  needs no Node and serves the "UI not built" page. By hand only, never
  on a push: `image-check` (the game image built and
  played, then first-server to its end in the browser on it, Chromium
  and Firefox) and `whole-game` (every whole-game check, that one
  included); both need Docker and Playwright's browsers. The game
  image's `web` stage builds the UI on the pinned `node` image, and its
  build stage runs `build-go`, `build`'s Go half.
- `make quality` is the quality gate, a ratchet against the committed
  `quality-baseline.json`; `make quality-chunk BASE=<branch>` is its
  chunk form, the same ratchet with only the changed packages' and
  files' tests; `make quality-baseline` moves the baseline, only with a
  logged decision ([docs/quality.md](docs/quality.md)).
- `make bench` measures the cost per tick of the reference scenarios;
  `make golden` rewrites the golden replays, a model change said in its
  commit message; `make check-reports` compares each scenario's
  validation report with the committed one; `make test-race` runs the
  race detector on the packages that start goroutines.
- `deploy/vps/` (the owner's VPS deployment) is local tooling, ignored
  by git: never commit it.
- `.devcontainer/` describes the one toolchain (Go 1.27.5, linux/amd64,
  `GOAMD64=v1`; Node from `.node-version`, npm from `web/package.json`'s
  `engines.npm`, Playwright's browsers); `make check-env` holds the host
  to it, where `GOTOOLCHAIN=auto` fetches the toolchain named in `go.mod`.
  Claude Code runs on the host, never inside the container. Moving the Go
  version moves `go.mod`'s `toolchain` line and every Dockerfile's
  `FROM golang` line in one change; moving Node moves `.node-version`,
  `web/package.json`'s `engines.node` and every `FROM node` line.
- The UI's dependencies (`web/package.json`, `web/package-lock.json`)
  change only after a dependency check (`security-advisor`), under
  `web/.npmrc`'s rules; install them with `npm ci`, never `npm install`.
- Generated files are never edited by hand: change their source and run
  `make generate`. The generated files: `schema/api-v1.schema.json`,
  `schema/scenario-v1.schema.json`, `schema/save-v1.schema.json`,
  `schema/stream-v1.schema.json`, `schema/validation-report-v1.schema.json`,
  `.claude/skills/scenario-catalog/catalog.md` (the game master's
  catalogue), `.claude/skills/hardware-catalogue/models.md` and
  `kinds.md` (the game master's hardware references),
  `.claude/skills/player-cli/reference.md` (the player
  reference), `web/src/api/types.gen.ts` (the UI's API types) and
  `web/tests/golden/` (the UI's golden streams).
