# The quality gate: make quality

`make quality` measures the code with tools only, never with judgment:
the same commit gives the same report, and so the same verdict. It writes
`quality-report.json` at the root and fails when any figure is worse than
the committed `quality-baseline.json`. It is a ratchet, not a threshold:
a figure may stay where it is or get better, never get worse.

It runs by hand and in a wave's or a release's gate. It is not in
`make lint` or `make test`, which it leaves unchanged.

## What runs

| Tool | Version | What it gives | Config |
|---|---|---|---|
| golangci-lint | v2.15.0 | issues by linter: errcheck, govet, ineffassign, staticcheck, unused, dupl; gocyclo's functions over complexity 15 | `.golangci.yml` |
| deadcode | golang.org/x/tools v0.53.0 | Go functions unreachable from any `main` or test | `-test` |
| go test -cover | the toolchain's (go.mod) | coverage per package and in total; tests passed and failed | none |
| ESLint | 10.16.0, eslint-plugin-vue 10.13.0 | issues by rule; functions over complexity 15 | `web/eslint.quality.config.js` |
| knip | 6.50.0 | unused files, exports, types and dependencies in `web/` | `web/knip.json` |
| vitest + @vitest/coverage-v8 | 5.1.2 | the UI's unit-test coverage over `web/src` (lines, statements, branches, functions) | flags in `tools/quality/quality.sh` |
| jscpd | 5.4.3 | duplication % and clones over the Go and the UI's non-test code | flags in `tools/quality/quality.sh` |

The report also counts non-blank lines of code and of tests (`loc`), to
read the other figures per thousand lines. Lists come with the counts:
the complex functions, the dead functions, exports and types, the clones.

The Go tools are installed with `go install`, built with go.mod's
toolchain (`GOTOOLCHAIN=go1.27.5 go install <package>@<version>`);
`quality.sh` refuses another version and prints the command. The web tools
are pinned devDependencies of `web/package.json`. A version moves only
after a dependency check (`security-advisor`), and a version move is a
baseline move (below).

## Choices made for this project

- errcheck ignores `fmt.Fprint`, `Fprintf` and `Fprintln`: the CLI's writes
  to its output.
- Complexity, dupl and jscpd look at non-test code only.
- Dead code counts tests as users, on both sides (`deadcode -test`, knip
  with the tests in its project): an export kept for its unit test is not
  dead.
- ESLint's quality config turns off the Vue layout rules of
  `flat/recommended` (Prettier owns the layout), the list
  eslint-config-prettier turns off.
- knip ignores the dependencies it cannot see used: `tailwindcss`
  (imported from CSS), `typescript-eslint` (through
  `@vue/eslint-config-typescript`) and the gate's own tools.
- Generated files are out: `web/src/api/types.gen.ts`, Go files marked
  `Code generated`.

## The ratchet

`report.mjs compare` reads the `figures` of both files. Counts (issues,
complex and dead functions, failed tests) and the duplication % are
better lower; coverage is better higher (Go coverage with a 0.5 point
margin, below). Any figure worse than the baseline's fails the gate, and
the gate names it and the new entries in the lists. A count the baseline
lacks counts as zero there; the coverage of a package the baseline lacks
is not held to anything.

When a change makes a figure better, run `make quality-baseline` and
commit the new baseline with the change, so the gain is kept.

A deliberate regression (a necessary complex function, a coverage drop
the change justifies, a new tool version that finds more) needs a logged
decision first: an entry in `specs/decisions.md` saying which figure moves,
by how much and why. Then `make quality-baseline`, and the baseline is
committed in the same change as the decision. A baseline moved without a
decision is a defect.

## Where results disagree with a reading of the code

- The Go tests' coverage moves by 0.1 point between runs of one commit
  (`internal/httpapi`, `internal/live`: paths that depend on timing), so a
  Go coverage figure fails only when it drops by more than 0.5 point. The
  UI's coverage is the same from run to run and has no such margin.
  `go test -count=1` is used so a cached result never stands in.
- jscpd and dupl see copied tokens, not copied ideas; gocyclo and ESLint's
  complexity count branches, not difficulty.
- The clone count is in the report but not a figure: it grows with any
  code added even when the duplicated share falls. jscpd files the clones
  of a `.vue` file's script under `typescript` and of its template under
  `html`; its `vue` line stays at zero.
