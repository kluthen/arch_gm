# The quality gate: make quality

`make quality` measures the code with tools only, never with judgment:
the same commit gives the same report, and so the same verdict. It writes
`quality-report.json` at the root and fails when any figure is worse than
the committed `quality-baseline.json`. It is a ratchet, not a threshold:
a figure may stay where it is or get better, never get worse.

It runs by hand and in a wave's or a release's gate; its chunk form,
`make quality-chunk` (below), in every chunk's checks. It is not in
`make lint` or `make test`, which it leaves unchanged.

## The chunk form: make quality-chunk

`make quality-chunk BASE=<branch>` checks one chunk against the same
baseline, in seconds rather than minutes. `BASE` is the branch the chunk
started from (its wave branch); the chunk's scope is every file changed
since the merge base with it, committed or not.

- The static tools (golangci-lint, deadcode, ESLint, knip, jscpd) still
  run on the whole tree, and their figures are held to the baseline as in
  `make quality`.
- The Go tests run for the packages the chunk changed (a file or its
  `testdata/`), each package's coverage held to its baseline figure; the
  total is not computed. A changed package under `internal/sim` also
  runs package `sim`'s tests, which exercise it.
- vitest runs the unit tests that import a changed file
  (`vitest --changed`), and each changed UI file's line coverage is held
  to its own figure in the baseline's `web.coverage_files`; the UI's total
  coverage is not computed.
- The report goes to `.quality/chunk-report.json`; `quality-report.json`
  and the baseline are left alone. A new list entry outside the chunk's
  files is marked so: it was on the base branch already, or the chunk's
  change made code elsewhere dead.

It does not replace the wave gate's `make quality`: a coverage drop in a
package the chunk didn't change, or the UI's total, shows only there.

## What runs

| Tool | Version | What it gives | Config |
|---|---|---|---|
| golangci-lint | v2.15.0 | issues by linter: errcheck, govet, ineffassign, staticcheck, unused, dupl; gocyclo's functions over complexity 15 | `.golangci.yml` |
| deadcode | golang.org/x/tools v0.53.0 | Go functions unreachable from any `main` or test | `-test` |
| go test -cover | the toolchain's (go.mod) | coverage per package and in total, read from one merged profile (the engine's packages, `internal/sim` and under, counted by every test of the run through `-coverpkg=./internal/sim/...`, so moving code into a sub-package keeps its figure; any other package by its own tests); tests passed and failed | none |
| shape (`tools/quality/shape`, stdlib `go/ast` and `go/types`) | the toolchain's | the Go size limits of CLAUDE.md's "Coding rules": function lines, nesting, file lines; per type, methods and fields; and for the size budget, each package's functions and lines and `sim.Game`'s figures; it fails on an import of a package under a `testdata/` folder | limits in its source; the per-type exceptions in `tools/quality/type-exceptions.txt`; the planned sizes in `tools/quality/package-sizes.txt` |
| ESLint | 10.16.0, eslint-plugin-vue 10.13.0 | issues by rule; functions over complexity 15; the UI's size limits (`max-lines-per-function`, `max-depth`, `max-lines` over `src/`); and for the size budget, each code file's functions and lines, `src/`'s imports from `tests/` and every relative import that leaves `web/` (`size/measure`, the config's own rule) | `web/eslint.quality.config.js` |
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
- ESLint's quality config turns off `vue/comment-directive`: an HTML
  comment's `eslint-disable` is ignored there, as it would drop reports
  with no trace. A script comment's still holds, `size/measure` apart.
- ESLint's quality config turns off the Vue layout rules of
  `flat/recommended` (Prettier owns the layout), the list
  eslint-config-prettier turns off.
- knip ignores the dependencies it cannot see used: `tailwindcss`
  (imported from CSS), `typescript-eslint` (through
  `@vue/eslint-config-typescript`) and the gate's own tools.
- Generated files are out: `web/src/api/types.gen.ts`, Go files marked
  `Code generated`.

## The size figures

The coding rules' size limits (CLAUDE.md, "Coding rules") are figures of
the report, `go.shape.*` and `web.shape.*`: function lines (at most 200),
nesting (5) and file lines (600). Each is the total excess over its
limit, with the offenders listed (file, line, name, value, excess), so
splitting an offender always lowers the figure. Lines are counted raw, blank and
comment lines included, on both sides; Go functions are declarations and
literals, each on its own, as ESLint counts functions. Tests, generated
files and `testdata/` are out; for the UI the rules cover `src/`. The
package direction is not a figure but a test, `internal/deps_test.go`
(`make test-go`).

The Go types have no total. Every type has at most 40 declared methods
and 20 fields, checked per type: `shape -types` (run by `make quality`
and `make quality-chunk`, and again as a test in `make test-go`) fails on
a type over a limit that `tools/quality/type-exceptions.txt` does not
list, on a type over its ceiling, and on a line for a type no longer over
its limit. A line holds the package directory, the type, `methods` or
`fields`, the ceiling and the reason; a ceiling only falls (a ceiling
above its type's count is printed as one that can fall), and adding a
line or raising a ceiling is the owner's decision. The report lists the
types over a limit (`go.types`) but they are not ratchet figures.

Ownership is a test too, `tools/quality/ownership`, run by `make
test-go` and, as a hard check with no baseline figure, by `make quality`
and `make quality-chunk` (the whole tree in both): it
reads the engine's packages (`internal/sim` and under) with `go/types`
and fails on a function that reads or writes an unexported field of a
type owned by another owner, when either owner is marked split or done in
`tools/quality/ownership/owners.txt`, whose format is in the package's
comment; and, the split guard (spec D622), on any declaration in a split
or done owner's files that names or reaches a value of the coordinator's
types (the table's `coordinator` record: a method on them, a parameter,
a field, a variable). The table is a shared list: the owners, the state
types each owns, the files of free functions each owns, the split and
done marks, the coordinator's types, and the `view` and `exempt` records.
A table that names a type or file the code no longer holds fails, as does
a file or type two owners claim.

The coverage check (`coverage.go`) fails on a package under
`internal/sim` that no owner lists a type or a file of, and prints the
records to add: unlisted, it would skip the rules above unseen. A package
that holds no state of the game takes `exempt PKGDIR` instead (today
`internal/sim/codec`); an exemption of a package that is gone or that an
owner lists fails.

The view rule (`views.go`, spec D613, D638, D646) holds every method of a
type named `View` or ending in `View`, and of the types a `view PKGDIR
TYPE...` record names (the reads that join subsystems): it writes no field
and assigns through no pointer, itself or through what it calls in its
package, and returns no pointer to the package's state and no slice or map
of it. A call through an interface or a function value, a call into
another package (`slices.Clip` and `slices.Grow` excepted) and a value
stored into an element or field of a local are not followed.

`tools/quality/report.test.mjs` tests the ratchet and
`tools/quality/sizes.test.mjs` the size budget on fixtures
(`make test-web`).

## The size budget

Every Go package and every folder of `web/` has a planned size for each
cut of the version's build, and `make quality` fails when one outgrows it
(v0.6 design §5.1; the rule holds for every later version). The plan is
`tools/quality/package-sizes.txt`: one table for `sim.Game`, one for the
Go packages, one for the folders of `web/`, one column a cut, and two
lines naming the current cut, one for Go and `Game`, one for `web/`.
`node tools/quality/sizes.mjs` compares it with what shape and
ESLint measured, over every row, in `make quality`,
`quality-baseline` and `quality-chunk` alike, and prints the table:
figure, plan, difference, largest type or file, `sim.Game` first, those
over plan at the top. No baseline holds these figures and
`QUALITY_ALLOW` does not reach them.

- **Counted.** A Go package: its methods and free functions together, and
  every line of its files, tests, generated files and `testdata/` out. A
  folder of `web/`, its own files only: every named function (declared,
  or held by a variable, a property or a class member) and every
  `computed`, and every line, one more a file than `max-lines` counts.
- **`sim.Game`**, without margin: its own methods; its fields, and its
  fields with the embedded groups opened (the group of views alone stays
  one); the methods it gets by embedding its read-only views (a type
  called View or ending in View, or one a `view` record of the ownership
  table names); the functions and literals that take the whole game; the
  methods on the other types that hold it, themselves or through structs,
  pointers, slices, arrays, channels and maps (a function handed it
  through `...*Game` counts too). A method got by embedding anything else
  fails.
- **Margin**: 2 functions or 2 %, and 60 lines or 3 %, the larger.
- **Also failing**: a package or folder without a row, a row without one,
  a committed Go file outside `cmd`, `internal` and `tools`, a committed
  code file under `web/` (tests apart) that ESLint did not measure,
  whatever its extension, and an import from `tests/` in `web/src`.
- **Ways round, failing too** (spec D701): a non-test Go file that imports
  a path holding a `testdata` folder (`shape`); a committed Go file marked
  `Code generated` that `GENERATED_GO` in `sizes.mjs` does not list (it
  lists none); a relative import that leaves `web/`, from any measured
  file, a `.vue` script block's `src` included; and a `size/measure` report
  an ESLint comment suppressed.
- **The plan's changes** are printed against the merge base with `main`:
  each figure raised, row added or removed and "current" line moved, or
  that there is none. They never fail the gate, which cannot know who
  approved; without a `main` it says it cannot compare.
- **Not covered**: code that reaches `Game` through an interface or a
  stored function, the texts of `web/src/glossary.json` and
  `web/src/styles.css`.

Lowering a figure is anyone's. A "current" line moves forward only, by
the first chunk of that cut that changes that side. Raising a figure, or
adding a package or folder the tables lack, is the owner's decision; every
raised figure is named at the wave gate, whose report carries the table
and each package over its plan, even within the margin.

## The ratchet

`report.mjs compare` reads the `figures` of both files. Counts (issues,
complex and dead functions, failed tests) and the duplication % are
better lower; coverage is better higher (Go coverage with a 0.5 point
margin, below). Any figure worse than the baseline's fails the gate, and
the gate names it and the new entries in the lists. A count the baseline
lacks counts as zero there; the coverage of a package the baseline lacks
is not held to anything.

When a change makes a figure better, run `make quality-baseline` and
commit the new baseline with the change, so the gain is kept. The
baseline also holds each UI file's line coverage (`web.coverage_files`),
which only the chunk form reads.

A figure a logged decision lets be worse for a while (a type being split
over several waves) is named in `QUALITY_ALLOW` at the gates the decision
covers, for example `make quality QUALITY_ALLOW="go.shape.nesting
go.shape.file_lines"`: the comparison prints it as allowed and does
not fail on it, and the baseline does not move for it (`make
quality-baseline QUALITY_ALLOW=...` keeps its committed value when the
report's is worse). Every other figure
is held as usual, and a gate the decision does not cover (a release gate)
runs without it.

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

## Behaviour unchanged: the refactor's guards

A refactor must leave the game's behaviour byte-identical (v0.5.1 MS §4).
Beside the gate above, these checks say so where the golden replays alone
are blind:

- **The snapshot sweep,** in `TestGolden` (`go test ./internal/save -run
  '^TestGolden$'`): each golden case is also resumed from a snapshot taken
  at its middle daily checkpoint, and must end on the full replay's save,
  state and result. The full replay never decodes a mid-game state; the
  sweep decodes every section the case has. Its reach (spec D571): at
  every daily checkpoint, the snapshot taken there decodes to a state
  that encodes to the same bytes and hashes to the checkpoint, and the
  save loaded from it reaches the next one; between two checkpoints, the
  decoded game is stepped on, up to the first action after the
  checkpoint, and every ten minutes, half a minute in, its state and
  outputs decode and encode again to the same bytes (a stretch that
  reaches the next checkpoint must hash to it). A section's value is
  swept where some case holds it non-zero at a swept tick: a box's
  backlog (saturation, out-of-memory, marketing-push) and a journey's
  compensation term (eight cases) are; the disk's I/O backlog is in no
  golden case, at any tick, and is swept on the restore test's state that
  holds it, `TestDataAndIOBacklogResumeAcrossASave` in `internal/sim`.
  The sweep does not replace the restore tests of `internal/sim`
  (`TestRestoreGivesTheSameGame`, `TestRestoreDuringAPush` and kin): a
  refactor keeps them passing unchanged. Its cost: `TestGolden` took
  35.5 s before the reach and 47.2 s with it (bound: 20 s more), on
  the reference machine (AMD Ryzen 5 PRO 8640HS, Go 1.27.5).
- **The same-tick order,** `TestSameTickOrder` in `internal/sim`: crafted
  collisions of queue entries due on one tick, in the order they apply;
  one case puts a box's completion and an instant of every hardware kind
  on one tick, so each pair of hardware kinds is ordered.
- **The validation reports,** `make check-reports`: each scenario of
  `scenarios/` validated into a scratch folder, its `validation.json`
  compared byte for byte with the committed one; each that differs is
  named. A report that differs only on its `engine` line is named as
  such ("only the engine version differs: the version's commit did not
  rewrite it") and fails all the same: the release's version commit
  rewrites the `engine` field of the reports and the saves (MS §4,
  item 1). It never rewrites a report.
- **The determinism rules,** `TestDeterminismRules` in `internal/detmath`,
  over the simulation and presentation package sets.
