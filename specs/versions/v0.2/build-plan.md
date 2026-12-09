# v0.2 — Build plan

Status: v17 (2026-12-09): chunk 11's design reference to the game
screen's top bar names its section, since the design frozen as built
gained a second "Top bar" item (ux D106–D108). v16 (2026-12-09): the
release gate's guards fix (spec D194)
written into the Release gate. v15 (2026-12-09): wave 4's preflight written in (7bd5e14): W4-a
recorded as `specification_whole_game_ui_step`; chunks 15–17's atoms
and files completed; chunk 15 fills the condition's words in chunks 11
and 13; chunk 17's two STABLE atom revisions approved (spec D191);
W4-a's hooks kept stable by chunks 15 and 16. v14 (2026-12-09): the wave driver merges each wave into `main`
once its gate passes and removes the merged worktrees and branches
(spec D186), in Workflow deltas. v13 (2026-12-09): found building chunk 12: a fifth UI test
scenario, `ui-crash` (the app server crashing at 00:02 with manual
recovery), written into chunk 12's Files and chunk 8's test scenarios;
the harness lists five. v12 (2026-12-09): wave 3's preflight written in (c2e6d09): W3-a
recorded as `ui_game_screen_regions` and
`specification_game_screen_modes`; chunks 11–14's atoms completed;
chunk 11 names its rail-tab stubs and folds the design's other cases
into the four modes. v11 (2026-12-09): found building chunk 10: the drawers' E2E check
(glossary drawer, in-game briefing drawer) moves to chunk 11, whose top
bar has their only opener, chunk 10's E2E keeping the term tip; the
chunk checks and the wave gate run the golden replays in check mode
(`go test ./internal/save -run '^TestGolden$'`), `make golden` kept for
the release gate's re-record. v10 (2026-12-09): wave 2's preflight written in (244fa17): the
W2-a capture IDs named on chunks 6, 7 and 10; the E2E fixture's
interface and the UI test scenarios' own root fixed in chunk 8 (spec
D185); chunks 6–8 and 10's atoms and files completed, `make generate`
no longer Go-only, chunk 7's refusal words from the design; design
links cite the G6 freeze `ui_ux/versions/v0.2/`. v9 (2026-12-09): the lockfile rule's install-script exemption
list (spec D184, delegated): MS §11.2 exempts `fsevents` 2.3.3 by name,
version and integrity and allows `overrides` a dependency check names;
G3's pins gain the two scoped overrides (`glob` 14.0.7 under
`js-beautify`, `minimatch` 11.0.10 under `editorconfig`) and both
`js-yaml` lines; chunk 1's lockfile check and its fixtures follow. v8 (2026-12-09): the owner's ruling on Node (spec D183): G3
pins Node 26.14.0 and its `node` image digest for now, G3 done and G7's
Node part done; the move to the security release's 26.x patch is the
new gate G13, before the release gate; G8 records the accepted risk. v7 (2026-12-09): the documentalist's chunk 18 captures (98e20d6):
`specification_playtest_launch` and `rule_playtest_records_its_cost`
in its atoms and revisions, and `rule_playtest_summary_from_saves`'s
rewording pending the owner's sign-off (review §4); MS §8's run-until
instant takes any UTC offset, as v0.1 does (spec D177). v6 (2026-12-09): wave 1's preflight written in: G5's read of
v0.1's code (spec D180, O11 closed) trims chunks 3 and 4 and corrects
every **Files** line; v0.2's additions keep v0.1's names (spec D177,
O19), no `company` (spec D178), design alignment gate G12; the
launcher's cost record is chunk 18 (spec D179, O18); G3 re-checked, five
pins stepped back (spec D181); the documentalist's captures and
revisions (92e17ea); G2 and G5 done; κ = 2. v5 (2026-12-09): G4 cleared, v0.1 released and merged into
`main` (2e881f8, tag `v0.1`); `v0.2-prep` brought up to date with that
`main`; G5 and O11 reworded for a released v0.1; the launcher's cost
record (spec D168) found with no chunk, open as spec O18; four MS §8
item-8 shapes found to change a v0.1 behaviour, open as spec O19
(G5). v4
(2026-12-08): the owner's ruling that v0.2 starts only once
v0.1 is concluded, in G4, and the design calls approved, in G6 (spec
D132); notices worded by the UI from their fields and the create-game
codes, in G5 and chunks 3, 4 and 12 (spec D133). v3: the second
review's should-fix items written in; **approved** under the owner's
delegation (spec D106) after the reviewer's OKAY.
Written from: [master-spec.md](master-spec.md) as consolidated
2026-12-08, with its [access model](access-model.md), the standing
[personas](../../personas.md), and the UI/UX design set in
[`ui_ux/versions/v0.2/`](../../../ui_ux/versions/v0.2/README.md) as
validated by ux-critic and frozen at G6 (a623cd2).

The model this plan follows is `~/.local/share/dev_team/references/build-plan-model.md`;
this page states only its deltas. "Items" in a chunk are those of the
master spec's [definition of done](master-spec.md#14-definition-of-done).
v0.1's plan ([../v0.1/build-plan.md](../v0.1/build-plan.md)) sets the
conventions this one keeps (branches, chunk checks, the reference
machine).

## Read first

- **v0.2 starts only once v0.1 is concluded** (G4, the owner's ruling
  of 2026-12-08, spec D132), which it was on 2026-12-09: v0.1 released,
  its release branch merged into `main` (2e881f8, tag `v0.1`). Its first
  wave is cut from `main` once `v0.2-prep` (this plan, the v0.2 spec and
  the design set, brought up to date with that `main`) has merged into
  it. No chunk edits `specs/versions/v0.1/` or `specs/archive/`.
- **The v0.1 master spec stays authoritative** for the engine, the
  models, the API, the saves and the agents; v0.2 changes none of their
  rules. v0.2's server additions are all additive (MS §8): the API stays
  `"api": 1`. **The golden replays' checkpoints stay identical through
  every chunk** (a change to one is a defect); the short set's
  `result.json` and `stream.ndjson` change only in chunks 3 and 4, by
  the added fields, with a test that they are otherwise equal; the
  whole-game set's are re-recorded the same way at the release gate
  (spec D105, MS §5).
- **Files lines are read from v0.1's shipped code** (G5, spec D180),
  with line ranges where a chunk changes part of a large file; a range
  is a pointer, not a limit. Where the code and this plan still
  disagree on a v0.1 point, the code wins and spec-writer corrects the
  plan.
- **v0.2 renames nothing v0.1 ships** (spec D177): a notice's `text`
  and `fields` list, the speed reason `alert`, inclusive `since`, and
  v0.1's create and run-until codes stay. A chunk that finds itself
  renaming a field or a code stops and asks spec-writer.
- **The UI holds no rule** (MS §13): a chunk that finds itself computing
  a game figure, an availability or a condition in the browser stops and
  asks spec-writer for a server addition instead.
- **Design is cited, not restated.** A chunk that builds a screen builds
  what the design documents it names say; a gap in them goes to
  `ux-writer` (a design gate), never to a guess.
- **Where builds run:** on the host, in the chunk's worktree, as in
  v0.1; `make check-env` holds the host to the pins (Go and, from chunk 1,
  Node).
- **Tests stay to the point** (v0.1's rule): no chunk and no wave gate
  plays a whole scenario; the whole-game checks, with their new UI
  steps, run at the release gate.
- **No data preflight.** The project has no data register, and v0.2
  adds no user data: one local player, no accounts, nothing stored but
  v0.1's saves and the tab's lease id in the browser's session storage.

## Gates

| Gate | What | Cleared by | Blocks | Status |
|---|---|---|---|---|
| G1 | **This plan's review and approval.** An independent `reviewer` pass over the plan against the master spec and the design set; spec-writer applies what it finds; the plan is then approved under the owner's delegation of v0.2's preparation, recorded in `decisions.md`. | reviewer, spec-writer | wave 1 | done (2026-12-08, spec D106) |
| G2 | **Intent ingestion.** `documentalist` ingested the v0.2 master spec and access model (a7d8f43, 43 atoms) and refined it over D104 and D105 (a7c75d1); spec D107's three wording points applied at wave 1's preflight (92e17ea). | documentalist | wave 1 | done (2026-12-09, 92e17ea) |
| G3 | **Dependency preflight** of the UI stack (skill `dependency-check`). Done on 2026-12-08; re-run at wave 1's start (2026-12-09): no advisory on any vetted version, five pins stepped back past the 7-day release age (spec D181; the table below). Node: the 2026-12-09 security release's 26.x patch is not published; under the owner's ruling (spec D183) chunk 1 pins 26.14.0 and the image digest security-advisor read, and the move to the patch is G13. Re-checked in chunk 1 (2026-12-09, spec D184): `fsevents` 2.3.3 vetted for the install-script exemption list, `js-yaml` 4.3.2 and 5.5.0 both clear, and the two scoped overrides below clearing four medium findings on `minimatch` 10.2.6 and `glob` 13.0.7 (dev only, through `@vue/test-utils` → `js-beautify`'s CLI, not reachable). | security-advisor | chunk 1 (the Node pin and image) | done (2026-12-09; Node 26.14.0 under spec D183, the patch is G13; exemption and overrides under spec D184) |
| G4 | **v0.1's release gate passed and merged into `main`.** v0.2's first wave branch is cut from that `main`. The owner's ruling (2026-12-08, spec D132): "when v0.1 is concluded, only then will v0.2 start". | the v0.1 wave driver, owner | wave 1 | done (2026-12-09: v0.1's release merged into `main` at 2e881f8, tag `v0.1`; `v0.2-prep` merged with it the same day, and merges into `main` before wave 1 is cut) |
| G5 | **v0.1's shipped code read against MS §5 and §8** by `codebase-explorer` at wave 1's preflight; chunks 3 and 4 trimmed to what is missing and every **Files** line corrected (spec D180, which closes O11; spec D177 settles O19). | wave driver, spec-writer | chunks 3 and 4, every chunk's **Files** | done (2026-12-09, plan v6) |
| G6 | **The design set validated** by ux-critic (ALIGNED) and frozen for v0.2 (`ui_ux/versions/v0.2/` once the owner approves it, or the root tier documents at the validated commit, which this plan's header then names), after G12. The owner approved the design calls on 2026-12-08 (spec D132), after reviewing the specimens; the freeze is ux-writer's. | ux-writer, ux-critic | waves 2–4 | done (2026-12-09, a623cd2: frozen in `ui_ux/versions/v0.2/`, ux D82; the build imports the root `ui_common.css`, identical at the freeze) |
| G7 | **Host prerequisites on the reference machine** (`armenelos`): Node 26 at G3's pin and npm 12.2.3 on the host, Playwright's Chromium and Firefox at the pinned version (`npx playwright install chromium firefox`, no root), and the system libraries `npx playwright install-deps --dry-run chromium firefox` lists, installed by the owner if any are missing. | owner | chunk 1 (Node), chunk 8 (browsers) | done (2026-12-09: Node 26.14.0 under spec D183; browsers: Playwright 1.65.2's Chromium rev 1255 and Firefox rev 1572 installed user-local by the wave driver with the owner's permission, both launch headless; `install-deps --dry-run`'s missing list is a false positive, no system package needed) |
| G8 | **Dependency post-change check** after wave 1, which creates `web/package-lock.json` and the Node pins (skill `dependency-check`, post-change): the resolved tree against G3's pins, the lockfile diff listed, the built bundle shipping only Vue, `.tech` brought up to date (the lockfile, Node as a platform, the node image, `actions/setup-node`), and the owner's answer on watching the Playwright browsers recorded, and the owner's accepted risk of building on Node 26.14.0 until G13 (spec D183). Any later dependency change gets its own preflight and post-change check. | security-advisor | wave 1's merge into `main` | done (2026-12-09, f9b670d: CLEAR; the bundle ships only Vue; Node 26.14.0's 17 CVEs accepted until 2026-12-16 under D183; Playwright browsers' watching pending the owner at G11) |
| G9 | **CI runs on GitHub** with the UI jobs, after the owner pushes `main` once wave 1 has merged; each later wave's run is noted in the wave log. | owner | the release gate (items 6, 9) | open |
| G10 | **A first-time player plays v0.1's first scenario to its end in the UI** (MS §14 item 10): someone other than its author, without help, then says why customers left. The owner arranges it once wave 4 has merged; the wave log records who, how long, and what they said. | owner | the release gate | open |
| G11 | **The owner's end review of the delegated calls** ([review.md](review.md)). A call the owner changes becomes a ruling and a plan revision; nothing waits on it before the release gate. | owner | the release gate | open |
| G12 | **The design set aligned with v0.1's names** (spec D177) **and without `company`** (spec D178), before G6's freeze: refusal words for `invalid_params` with `path` `until`, `rule` or `scenario` and for `internal_error` on creating a game, in place of `invalid_speed` (run until), `invalid_condition` (a malformed rule id), `no_such_scenario` and `invalid_scenario` (`flows/connection`, `flows/control-speed`, `flows/alerts`, `screens/alert-rules`, `flows/home-to-game`); the speed reason `alert` for `alert_fired` (`flows/control-speed`, `flows/alerts`); a notice's `text` for `message`; the run-until instant check no longer "mirroring the API's bound" at the end (an instant at or after the end is accepted, MS §8); home's and the briefing's "company · dates" line. | ux-writer | wave 2 (chunks 7, 10), and chunks 11, 12, 15 | done (2026-12-09, ffc45ab, ux-critic ALIGNED; ux D79–D81) |
| G13 | **The move to the Node 26 security patch** (spec D183): once the 2026-12-09 security release's 26.x patch is published, one small change of its own, in no chunk, on the wave branch in progress when it lands (or `main` between waves): the Node pin file, `tools/check-env.sh`, the `node` image digest (the development container, and the root Dockerfile's `web` stage once chunk 17 has written it), `.tech` (the accepted risk closed) and the host's user-local install. A dependency check before and after it (skill `dependency-gating-protocol`). | a coding-leader at the wave driver's request, security-advisor | the release gate | open |

**G3's pins** (2026-12-08; re-checked 2026-12-09, Node under spec D183, the exemption and overrides under spec D184, then written into
`web/package.json`, `web/.npmrc`, the Node pin file and `.tech` by
chunk 1):

| What | Pin |
|---|---|
| Node.js | 26.14.0 for now (spec D183: treated as affected by the 2026-12-09 security release, the owner accepts the risk); `node:26.14.0-trixie-slim` at `sha256:0266f6c9d930c7e62881a56f737231ea23fc02b0e96703da0784a09032f71389` (the linux/amd64 digest of `26-trixie-slim`, read 2026-12-09) for the development container's copy and the image's `web` stage. Moves to the release's 26.x patch and its digest at G13 |
| npm | 12.2.3 (`npm install -g npm@12.2.3` over Node 26's bundled 11) |
| Runtime dependency | `vue` 3.5.46 (3.5.x unless 3.6 is released and needed) |
| Build | `vite` 8.4.1, `@vitejs/plugin-vue` 6.1.1, `tailwindcss` and `@tailwindcss/vite` 4.3.5 |
| Types | `typescript` 6.0.3 (not 7: vue-tsc and typescript-eslint need 6.x), `vue-tsc` 3.3.14, `json-schema-to-typescript` 16.0.0 (`js-yaml` resolves twice: 5.5.0, and 4.3.2 under `@apidevtools/json-schema-ref-parser` 11.9.3; js-yaml 5.x ≥ 5.4.1, 4.x ≥ 4.3.2), `@types/node` 26.6.11 |
| Tests | `vitest` 5.1.2, `@vue/test-utils` 2.6.0 and `happy-dom` 21.0.4 (the component tests' DOM), `@playwright/test` 1.65.2 (Chromium 159 rev 1255, Firefox 159 rev 1572, confirmed), `@axe-core/playwright` 4.14.1 (pulling `axe-core` ~4.14.1) |
| Lint | `eslint` 10.16.0, `@eslint/js` 10.0.1, `globals` 17.15.0, `eslint-plugin-vue` 10.13.0, `typescript-eslint` 8.74.0, `@vue/eslint-config-typescript` 14.9.0, `prettier` 3.10.1; **not** `eslint-config-prettier` or `@vue/eslint-config-prettier` |
| Overrides | Scoped, in `web/package.json` (MS §11.2): `{"js-beautify": {"glob": "14.0.7"}, "editorconfig": {"minimatch": "11.0.10"}}`, clearing GHSA-g3hv-75wg-m249 and GHSA-c859-jr93-m5j4 (`minimatch` 10.2.6) and GHSA-c6wh-w8c3-cv3g and GHSA-qxr8-q827-836c (`glob` 13.0.7), all medium, dev only, through `@vue/test-utils` 2.6.0 → `js-beautify` 2.0.3 |
| Install-script exemptions | `fsevents` 2.3.3 at the integrity MS §11.2 lists (`vite`'s optional macOS dependency) |
| CI | `actions/setup-node` v7.2.0 at `8fccf151e3ba8038c300f83b40c8fd1e94f9c5ce`, `package-manager-cache: false` or `cache: npm` with `cache-dependency-path: web/package-lock.json` |

## Waves

| Wave | Chunks | Waits for | Status |
|---|---|---|---|
| 1 | 1, 2, 3, 4, 5, 18 | G1, G2, G3, G4, G5 (chunks 3, 4), G7 (Node) | merged (2026-12-09) |
| 2 | 6, 7, 8, 9, 10 | wave 1, G6, G7 (browsers, chunk 8), G8, G12 | gated (2026-12-09) |
| 3 | 11, 12, 13, 14 | wave 2 | merged (2026-12-09) |
| 4 | 15, 16, 17 | wave 3 | merged (2026-12-09) |

In-wave edges, each a chain of two whose interface a capture fixes in
the wave preflight: wave 1, 1 → 2 (W1-a); wave 2, 6 → 10 and 7 → 10
(W2-a, which fixes the data layer, the shell's routes, messages and
refusals) and 8 → 10 (the E2E fixture's interface, fixed in chunk 8's
section of this plan: test tooling stays out of the intent record);
wave 3, 11 → 12, 13, 14
(W3-a); wave 4, 15 → 17 and 16 → 17 (W4-a). Chunks 7 and 9 add no E2E
spec of their own in wave 2 (the harness, chunk 8, is in the same
wave): their screens' CSP and axe checks run at wave 2's gate, through
chunk 10's specs and the harness's.

```
w1   1 toolchain, web/ ← G3, G4, G7  →  2 serving the UI ← 1
     3 view and stream fields ← G5     4 HTTP listings, journals, codes ← G5
     5 the join lease                  18 the playtest's cost
w2   6 API client and game store ← 1,3,4,5  →  10 home, briefing, start ← 6,7
     7 app shell, glossary, refusals ← 1    →  10
     8 E2E harness ← 1,2, G7                 9 data components ← 1, G6
w3   11 game screen frame, speed, modes ← 6,7,8,9,10  →  12 map ← 6,9,11
                                                      →  13 box details, actions ← 6,9,11
                                                      →  14 costs, customers and cash ← 6,8,9,11
w4   15 alert rules and firing alerts ← 11,12,13  →  17 image, whole-game, docs ← 2,15,16
     16 result and game end ← 10,11               →  17
release gate ← every wave, G9, G10, G11, G13
```

Every chunk from wave 3 on runs its own E2E spec on chunk 8's harness;
in wave 2 only chunk 10 does, and it depends on 8.

**Critical path:** G4 → 1 → 2 → 8 → 10 → 11 → 13 → 15 → 17.

## Workflow deltas

- **κ = 2** (the owner's standing setting, kept from v0.1).
- **Branches and worktrees:** waves are `v0.2-w<n>` in
  `/home/bastien/work/arch_gm-wt/v0.2-w<n>`, cut from `main` (wave 1
  once `v0.2-prep` has merged into it; G4 has cleared); chunks are `v0.2-c<id>-<slug>` in
  `/home/bastien/work/arch_gm-wt/v0.2-c<id>-<slug>`; the release gate is
  `v0.2-rg`. Never the main checkout. The wave driver merges each wave
  into `main` once its gate passes, then removes the merged worktrees
  and branches (spec D186, the owner's instruction for the delegated
  run); the owner pushes `main` (G9).
- **Shared lists**, under the model's in-wave rule: `Makefile`'s
  targets; `.github/workflows/ci.yml`'s jobs; `.gitignore`;
  `web/package.json` and `web/package-lock.json` (only chunk 1 adds
  dependencies; a later chunk that needs one stops for a dependency
  check, skill `dependency-gating-protocol`); `web/src/messages.ts`
  (each screen's strings); `web/src/glossary.json` (each screen's
  terms, after the lexicon); the UI's router table; the error-code
  list in `internal/httpapi/schema.go` (:33-39; chunk 5 adds
  `no_such_lease`); the schema sources `internal/httpapi/schema.go` and
  `internal/stream/schema.go` (chunks 3, 4, 5); the HTTP routes in
  `internal/httpapi/routes.go` with their patterns and body maps in
  `internal/httpapi/guards.go` (:52-79; chunks 2, 4, 5 each register
  theirs); the games listing's fields in `internal/httpapi/documents.go`
  (:36-51) and `internal/live/game.go`'s `Info` (:310-330) (chunk 4
  adds `created`, chunk 5 `leased`); the speed reasons in
  `internal/live/observer.go` and `internal/live/livelog.go` (chunk 3
  adds `alert_released`, chunk 5 `lease_expired`); the generated
  `schema/*.schema.json` and `web/src/api/types.gen.ts` (regenerated
  with `make generate` at each merge, never merged by hand); the short
  golden set's `result.json` and `stream.ndjson` (six cases under
  `testdata/golden/`), the stripped-fields list in
  `internal/save/golden_test.go`, and the golden comparisons in
  `internal/cli/replay_test.go` (:42, :236) and
  `internal/stream/stream_test.go` (:416) (chunks 3 and 4; re-recorded
  by replaying the saves at each merge, never merged by hand); the game
  screen's regions in `web/src/views/GameView.vue` and the rail's tab
  list in `web/src/components/Rail.vue` (chunk 11 creates each region
  and tab as a stub per W3-a; chunks 12, 13, 14 and 15 replace their
  own); `make generate`'s list and `CLAUDE.md`'s list of generated
  files; `docs/lexicon.md`; `.tech`, which only security-advisor edits.
- **Chunk checks**, in addition to the model's and to v0.1's (which
  stay for every Go change: `make check-env`, `make lint`, `go test` on
  the packages touched, `make generate` then `git diff --exit-code`,
  `doc-ids lint spec` and `doc-get lint plan` when `specs/` is touched):
  - a `web/` change: `npm --prefix web run lint` (ESLint, Prettier's
    check, `vue-tsc`), `npm --prefix web test -- <the files touched>`;
  - a screen built or changed: its own E2E spec on Chromium
    (`make e2e E2E_SPEC=<spec>`), which includes the CSP-violation and
    axe checks for that screen;
  - a Go type behind a schema touched: `make generate` regenerates the
    UI's API types too, then `git diff --exit-code`;
  - every chunk: the golden replays in check mode
    (`go test ./internal/save -run '^TestGolden$'`) pass, checkpoints
    identical, the short set's result and stream files unchanged
    outside chunks 3 and 4 (spec D105). Never `make golden` in a chunk
    or a wave: it runs with `-update-golden` and rewrites the
    whole-game set, which stays behind the code until the release
    gate's re-record.
- **Wave gate (the full quality command):** `make lint test`, then
  `make generate` and `git diff --exit-code`, the golden replays in
  check mode (`go test ./internal/save -run '^TestGolden$'`), then
  `make e2e` (every E2E spec, Chromium and Firefox); the lockfile check;
  the bundle size against the previous wave (MS §10's 1 MiB); the
  measurements this plan assigns to the wave; G8 at wave 1; then the
  documentalist sync. Never the whole-game checks.
- **The sweep** is the whole-game check (`make whole-game`), with the
  UI step chunk 17 adds: at the release gate only.
- **The web toolchain's dependencies** change only through a dependency
  check (G3, G8; skill `dependency-gating-protocol`); a chunk needing a
  package chunk 1 did not add stops and asks.
- **Performance figures** on the reference machine (`armenelos`), with
  the processor, browser and versions recorded; a CI figure never gates.
- **Design tokens and components:** every interface chunk builds with
  the `ui_common.css` blocks its design pieces name (the top bar, the
  segmented control, tabs, the alert strip, notice rows, overlays,
  fields, list rows, empty states…), never with values of its own.
- **Design changes during the build** go to `ux-writer` on the wave
  branch (a design gate for the chunk waiting on it), never decided in a
  chunk.

## Measurements and hand checks

| Measurement or check | Who runs it | Records |
|---|---|---|
| M1. The UI's bundle size, compressed, against MS §10's 1 MiB | chunk 1 (first figure), every wave gate | bytes |
| M2. A live stream followed at x10,000 for 5 minutes with the game screen open: no frame backlog, the subscriber never dropped, the main thread's longest task | chunk 12, at wave 3's gate | figures, machine, browser |
| M3. A 14-day one-minute history (20,160 points) drawn in under a second | chunk 9, at wave 2's gate | the time |
| M4. The UI's first load from the local server under 2 s | chunk 2, at wave 1's gate | the time |
| H1. The game screen projected (1280×720 and 1920×1080) in a lit room, read from about 8 m: the clock, the speed, the gauges, a firing alert and the cash | owner, at the release gate | pass or the screens that fail, in the release notes |
| H2. A keyboard-only pass of every screen, and one with a screen reader (Orca, on the reference machine) on the map and the alert | the release gate's driver, with the owner | pass or fail per screen |
| Every figure of MS §10 again on the merged code | release gate | the v0.2 release notes |

## Chunks

### Chunk 1 — The web toolchain and the build

Status: merged (w1, 26c232c)
Record: bb73b41; M1 = 32,663 bytes gzip; the install-script exemption
list and scoped overrides per spec D184; a blank import of
`internal/webui` in `cmd/archgm/main.go` until chunk 2; `web/go.mod`
keeps Go's `./...` out of `node_modules`; Make targets split into
`-go`/`-web` parts, CI's lint and test jobs Go-only, a path-gated `web`
job.
Wave: 1
Depends on: G1, G2, G3, G4, G7
Architecture capture: W1-a: the UI's place in the build: `web/`'s layout
(MS §11.1), `internal/webui`'s interface (a handler serving the embedded
files, and whether they were built in, under the `webui` build tag),
the make targets (`build`, `test`, `lint`, `e2e`, `generate`, the
lockfile check) and `check-env`'s Node, npm and Playwright pins, the CI
job for the UI. Recorded as `module_webui` (92e17ea); the tooling
(make targets, pins, CI) stays out of the atoms (spec D83) and is the
wave log's record.

- Goal: a `web/` project that builds, lints and tests, embedded into
  `archgm` by `make build`, with Node pinned on the host, in the
  development container and in CI, and a plain `go build` that needs no
  Node.
- Scope: in: `web/package.json`, `web/package-lock.json`, `web/.npmrc`
  (MS §11.2's rules), `web/vite.config.ts` (build into
  `internal/webui/dist/`, `build.assetsInlineLimit: 0`, the dev proxy
  for `/v1/` rewriting `Host` and `Origin`, loopback only),
  `web/tsconfig.json`, ESLint and Prettier configs (`vue/no-v-html`,
  `vue/no-static-inline-styles` as errors), Tailwind reading
  `ui_ux/ui_common.css`, Vitest with `@vue/test-utils` and `happy-dom`,
  every package of G3's pins (no later chunk adds one), an empty app
  that mounts; `internal/webui`
  (`embed.go` under `//go:build webui`, `notbuilt.go` otherwise, serving
  the "UI not built: run `make build`" page); `Makefile` targets
  `web` (npm ci and build), `build` with `-tags webui`, `test` and
  `lint` running the UI's too, `e2e` (a stub until chunk 8),
  `check-lockfile` (registry, `sha512` integrity, no install scripts
  outside MS §11.2's exemption list, an exempted entry still `optional`
  and its `os` still excluding linux);
  `tools/check-env.sh` checking Node, npm and Playwright against their
  pins; the Node pin file (`.node-version`); `.devcontainer/Dockerfile`
  copying Node and npm from the pinned `node` image, npm 12.2.3,
  Playwright's browsers with their system packages; `.gitignore` adds
  `web/node_modules/` and `internal/webui/dist/`; CI: a `web` job
  (setup-node by commit, npm 12, `npm ci`, `npm audit signatures`, the
  lockfile check, lint, type check, unit tests) on pushes touching the
  paths of MS §12, and the `devcontainer` job's inputs widened to
  `web/package*.json` and `.node-version`. Out: serving the files
  (chunk 2), the E2E harness (chunk 8), the game image (chunk 17).
- Files: `web/package.json`, `web/package-lock.json`, `web/.npmrc`,
  `web/vite.config.ts`, `web/tsconfig.json`, `web/eslint.config.js`,
  `web/.prettierrc`, `web/index.html`, `web/src/main.ts`,
  `web/src/App.vue`, `web/src/styles.css`, `internal/webui/embed.go`,
  `internal/webui/notbuilt.go`, `internal/webui/webui_test.go`,
  `Makefile`, `tools/check-env.sh`, `tools/check-lockfile.sh`,
  `.node-version`, `.devcontainer/Dockerfile`, `.github/workflows/ci.yml`,
  `.gitignore`, `CLAUDE.md` (the commands).
- Spec sections: [11.1](master-spec.md#111-layout),
  [11.2](master-spec.md#112-stack),
  [11.3](master-spec.md#113-build-and-run),
  [6](master-spec.md#6-where-the-ui-runs); items 1, 9.
  Design docs: [`ui_common.css`](../../../ui_ux/versions/v0.2/ui_common.css), whole:
  the tokens Tailwind reads, Projection mode included.
- Atoms: `req_browser_ui`, `rule_ui_forbids_framing`, `module_webui`.
- Revisions: `module_internal_packages` gains `webui` in its package
  list (applied at the wave sync).
- Done when:
  - `make build` produces `bin/archgm` with the UI embedded; `go build
    ./...` and `go test ./...` pass on a machine without Node, and the
    untagged binary serves the "UI not built" page;
  - `make lint test` runs the UI's lint, type check and unit tests;
  - `make check-env` refuses another Node, npm or Playwright version;
  - `make check-lockfile` fails on a lockfile entry outside the public
    registry, without `sha512` integrity, or with install scripts, and
    on an install-script entry that matches an exemption in name but not
    in version or integrity, or an exempted entry no longer `optional`
    or no longer excluding linux; it passes the real lockfile with
    `fsevents` 2.3.3 (fixture lockfiles for each case);
  - the development container builds and runs `make build`;
  - the golden replays pass unchanged.
- Verification: chunk checks; M1's first figure; the post-change
  dependency check (G8) at wave 1's gate.
- Split rule: 1a `web/` and the make targets (the first eleven files
  and the Makefile, the check scripts); 1b `internal/webui`, the
  development container, CI, `.gitignore`, `CLAUDE.md`.

### Chunk 2 — Serving the UI

Status: merged (w1, c410c15)
Record: a8fbef9; the UI is dispatched in `ServeHTTP` before the mux
(`internal/httpapi/ui.go`), GET and HEAD, a missing asset gets the page;
a playtest server keeps v0.1's 404 for every path outside `/v1/`.
Wave: 1
Depends on: 1
Architecture capture: none (W1-a fixes `internal/webui`'s interface).

- Goal: `archgm serve` serves the embedded UI at `/` with the headers of
  MS §6, prints its address, and serves no UI in playtest mode.
- Scope: in: the static route (`GET` only) beside `/v1/`, the fallback
  to the UI's page for any non-asset path outside `/v1/`, the `Host`
  and `Origin` checks on it, the CSP and the other headers, the caching
  rules, 404 at `/` under `--playtest`, the address printed on start
  (`archgm serve`'s output). Out: the UI itself.
- Files: `internal/httpapi/ui.go`, `internal/httpapi/ui_test.go`,
  `internal/httpapi/routes.go` and `internal/httpapi/guards.go` (:52-79,
  the route patterns; shared), `internal/cli/serve.go` (:135, where it
  prints the address).
- Spec sections: [6](master-spec.md#6-where-the-ui-runs);
  [access model](access-model.md) §5 (Scenarios and the UI), §7; items
  1, 2, 7.
- Atoms: `req_browser_ui`, `rule_ui_forbids_framing`,
  `rule_no_ui_on_playtest_server`, `rule_host_and_origin_checked`,
  `req_http_api`.
- Revisions: `api_http_server` (STABLE, additive): a path outside
  `/v1/` that no route matched answered 404 `invalid_request`; it now
  answers the UI's page (404 still under `--playtest`).
  (`rule_denials_visible_but_blocked` was revised at the ingestion's
  refinement, a7c75d1.)
- Done when:
  - `/`, an asset and an unknown UI path answer with the exact headers
    of MS §6, `no-cache` on the page and `immutable` on hashed assets;
  - a foreign `Host` or `Origin` on `/` is refused (`forbidden_origin`);
  - under `--playtest`, `/` and every asset path answer 404, and `/v1/`
    is unchanged;
  - `POST /` and other methods on UI paths are refused;
  - `archgm serve` prints the address to open.
- Verification: chunk checks; M4 at wave 1's gate.

### Chunk 3 — The player view's and the stream's new fields

Status: merged (w1, fdda405)
Record: 66486be (one commit); names chosen: `start`, `until`,
`held_by`, `action.started_tick`/`done_tick`, costs `boxes`,
`hosting_per_month`, `expenses_per_month`, `total_per_month`,
`unbilled`; result `mrr`; frame readings' `nodata_minutes`, `segments`,
`objectives`; `alert_released` only on an ack or delete releasing the
last hold. The whole-game set's result and stream files now differ by
the added fields, to be re-recorded at the release gate.
Wave: 1
Depends on: G5
Architecture capture: W1-b, additive revisions of `entity_state_document`,
`specification_state_stream` and `entity_notice` (spec D177): the costs
block's added figures; the state's `start`, `until` and holding rule
ids; an action in progress's `started_tick`, `done_tick` and `size`
beside `up_at`, in the state and the `action` and `speed` messages; the
frames' `nodata_minutes`, `segments` and objective statuses; the closed
lists of notice kinds (with each kind's field names) and of speed
reasons; the result's total MRR.

- Goal: the state and the stream carry everything MS §8 items 3, 4 and
  8 list for the view, the frames and the `action` and `speed`
  messages, computed by `view` and `stream` from state that exists.
- Scope: in, what G5 found missing (spec D180): the costs block's
  per-box monthly hosting price, hosting total, expenses total, total
  monthly cost and unbilled hosting (v0.1 ships the expense lines and
  the overdraft); in the state, `start` (today only in the stream's
  `hello`), `until`, the rule ids holding the speed, and an action in
  progress's `started_tick`, `done_tick` and `size` beside v0.1's
  `up_at`, the `action` and `speed` messages carrying the same; the
  frames' `nodata_minutes`, `segments: {<id>: <count>}` and each
  objective's status; the speed reason `alert_released`; in the
  schemas, the closed list of notice kinds with each kind's field names
  and the closed list of speed reasons (v0.1's, `ended` included, with
  `alert_released` and `lease_expired`, which chunk 5 emits); the
  result's total MRR, computed in `view` from the figures
  `internal/sim` already gives. Schemas regenerated. Out: renaming
  anything (spec D177: `text`, the `fields` list and the reason `alert`
  stay; no `company`, spec D178); the simulation packages; HTTP
  listings, journals and codes (chunk 4); the lease (chunk 5).
- Files: `internal/view/view.go` (the costs block :155-167, the result
  :176-207 and :364-384, `State()` :261-348), `internal/view/view_test.go`,
  `internal/stream/frames.go`, `internal/stream/messages.go`,
  `internal/stream/schema.go` and `internal/httpapi/schema.go` (shared
  schema sources), `internal/live/observer.go` and
  `internal/live/livelog.go` (shared speed reasons),
  `schema/api-v1.schema.json`, `schema/stream-v1.schema.json`; the
  golden files (shared lists): `internal/save/golden_test.go` (the
  comparison with the added fields removed),
  `internal/stream/stream_test.go` and `internal/cli/replay_test.go`,
  and the six short cases' `testdata/golden/*/stream.ndjson` and
  `result.json` (re-recorded by replaying their saves; spec D105).
- Spec sections: [8](master-spec.md#8-server-additions) items 3, 4, 8;
  [5](master-spec.md#5-what-v02-builds-on); item 3.
- Atoms: `rule_player_view_costs_block`, `rule_segment_utc_offset_visible`,
  `rule_api_grows_by_addition`, `rule_ui_reads_player_view_only`,
  `req_player_view`, `rule_frames_carry_span_aggregates`,
  `rule_two_views`, `rule_golden_replays`, `req_state_stream`,
  `rule_state_carries_scenario_text`, `rule_notice_kinds`,
  `rule_end_of_game_result`.
- Revisions: `entity_state_document`, `specification_state_stream` and
  `entity_notice` (STABLE, additive: W1-b); to spec D177 and D178:
  `req_state_stream` (a notice's `text` and `fields` list, the reason
  `alert`, an action's `up_at` kept), `rule_state_carries_scenario_text`,
  `req_player_view` and `rule_ui_reads_player_view_only` (no `company`).
  Applied at the wave sync.
- Done when:
  - the costs block's figures equal the ledger's at the next billing for
    a game with a resize mid-month (a table test);
  - a 3-minute crash inside a 1-hour frame shows `nodata_minutes: 3`
    (v0.1's `samples` and repeated latest sample unchanged);
  - the omniscient-only quantities stay absent from every new field
    (a test over the player view's schema);
  - the generated schemas list every v0.1 notice kind with its field
    names and every speed reason as closed lists, and every notice and
    `speed` message of the golden streams validates against them;
  - acknowledging the last holding alert sends a `speed` message with
    reason `alert_released` and an empty list of holding rules;
  - the golden replays' checkpoints are identical; the short set's
    `stream.ndjson` and `result.json`, re-recorded, equal the old ones
    once the added fields are removed (a test); the commit says so.
- Verification: chunk checks.
- Split rule: 3a the state's additions (costs, `start`, `until`, holds,
  actions in progress) and the `action` and `speed` messages; 3b the
  frames' additions, the closed lists, `alert_released` and the
  result's total MRR.

### Chunk 4 — Listings, journals and codes

Status: merged (w1, 99c5c45)
Record: 4539ca4 (one commit); `created` is RFC 3339 UTC to the
nanosecond, and for a game reloaded at server start it is the reload's
time; the alerts listing's `since` is the later of the rule's last log
change and its last `alert_set`, `observed` the value now.
Wave: 1
Depends on: G5
Architecture capture: W1-c, additive revisions of `api_http_server`,
`api_session` and `api_game_reads` (spec D177): `GET /v1/scenarios` and
its fields; the games listing's `created`; the journals' `n`, `since`
unchanged; the alerts listing's added fields and `limit`; `path` on a
refused body field; v0.1's create and run-until codes kept.

- Goal: the HTTP API gives the UI the scenario list, a full games list,
  and journals and alerts it can re-read without gaps or repeats.
- Scope: in, what G5 found missing (spec D180): `GET /v1/scenarios`
  (MS §8 item 1); the games listing's `created` (the creation's real
  time, which `live` does not keep yet); each journal entry's `n`
  (notices, ledger, alert log), `since` staying inclusive; the alerts
  listing's `observable`, `op`, `value`, `acknowledged`, `observed` and
  `since` per rule, and the game's `limit`; `path` naming a body field
  the request may not carry in its `invalid_request` (none for a body
  that is not JSON); tests pinning what v0.1 does and v0.2 relies on:
  every business observable's history (`<segment>.customers`, `mrr`,
  `cash`, `unbilled`; v0.1 tests only `customers`), an `until` at or
  after the end accepted and the run stopping there with reason
  `ended`, an unknown or path-like scenario id refused `invalid_params`
  with `path: "scenario"`. Schemas regenerated. Out: view and stream
  fields (chunk 3); the lease and `leased` (chunk 5); any renamed code
  (spec D177); resuming a stream from `Last-Event-ID` (none in v0.2,
  spec D180).
- Files: `internal/httpapi/scenarios.go` and
  `internal/httpapi/listings_test.go` (new; beside
  `internal/httpapi/httpapi_test.go` and `internal/httpapi/m4b_test.go`),
  `internal/httpapi/routes.go` (:96-207 games, :449-485 history) and
  `internal/httpapi/guards.go` (shared routes),
  `internal/httpapi/documents.go` (:36-51, shared games fields; the
  alerts listing), `internal/httpapi/limits.go` (:45-54, the unknown
  field's `path`), `internal/httpapi/server.go` (:157-241, refusals),
  `internal/httpapi/schema.go` (shared), `internal/stream/journal.go`
  and `internal/session/journals.go` (`n`),
  `internal/session/history.go` (its tests), `internal/live/driver.go`
  and `internal/live/game.go` (:310-330, `Info`'s creation time;
  shared), `schema/api-v1.schema.json`; the golden files (shared lists)
  only if `n` reaches the stream or the result.
- Spec sections: [8](master-spec.md#8-server-additions) items 1, 2, 6,
  8; [7.1](master-spec.md#71-scenarios-and-games); item 3.
- Atoms: `rule_scenarios_listing`, `rule_games_listing_fields`,
  `rule_business_observables_history`, `rule_api_grows_by_addition`,
  `rule_api_errors_have_stable_codes`, `rule_scenarios_by_id_only`,
  `req_http_api`, `rule_journals_resume_exactly`,
  `rule_alerts_listing_fields`, `rule_run_until_bound`.
- Revisions: `api_http_server`, `api_session` and `api_game_reads`
  (STABLE, additive: W1-c); to spec D177 and D178:
  `rule_journals_resume_exactly` and `req_http_api` (`since` inclusive),
  `rule_run_until_bound` (`invalid_params` with `path: "until"`; an
  instant at or after the end accepted), `req_alert_rules` (a malformed
  rule id `invalid_params` with `path: "rule"`),
  `rule_api_errors_have_stable_codes` (no `no_such_scenario` or
  `invalid_scenario`), `rule_scenarios_listing` (no `company`). Applied
  at the wave sync.
- Done when:
  - the scenarios listing shows only loadable scenarios and never an
    event, `gm_notes` or the seed (a fixture with each); a broken one is
    logged; a playtest server lists its one scenario;
  - journals re-read with `since` after a reconnection, entries dropped
    by `n`, give exactly the missed entries (a test interleaving reads
    and ticks); `n` runs 1, 2, 3 per journal;
  - the games listing orders by `created`; the alerts listing gives
    every field and `limit`;
  - an unknown field in a body is refused with its `path`;
  - each pinning test above passes against v0.1's behaviour unchanged;
  - the golden replays' checkpoints are identical; a result or stream
    file that changes, changes only by the added fields (D105's test).
- Verification: chunk checks.
- Split rule: 4a the scenarios listing, the games listing's `created`,
  the history tests; 4b the journals' `n`, the alerts listing, the
  body field's `path`, the run-until and create tests.

### Chunk 5 — The join lease

Status: merged (w1, 493b8a2)
Record: 5a e5be1c0, 5b 8e1a1dd; `no_such_lease` answers 404; the join's
body is optional (`withOptionalBody`); the game's end does not end the
lease.
Wave: 1
Depends on: G4
Architecture capture: W1-d, recorded as `specification_join_lease`
(92e17ea): the lease: `join {lease: true}` and its answer, the stream's
`lease` parameter, `no_such_lease`, the 30-second expiry from the join
or the last holding stream, the live log's and the `speed` message's
`lease_expired`; not game state.

- Goal: a game joined with a lease is left 30 seconds after no stream
  holds it; a join without one behaves as in v0.1.
- Scope: in: MS §8 item 5; the lease in the games listing's `leased`
  (with chunk 4's listing, a shared field list); the join taking a body
  (today it takes none); schemas. Out: the UI's side (chunk 6).
- Files: `internal/live/lease.go` and `internal/live/lease_test.go`
  (new), `internal/live/game.go` (shared `Info`),
  `internal/live/observer.go` (:48-56) and `internal/live/livelog.go`
  (:40-61) (shared speed reasons: `lease_expired`),
  `internal/httpapi/routes.go` (:246-255, the join) and
  `internal/httpapi/guards.go` (:76, the join into the body map; shared
  routes), `internal/httpapi/sse.go`, `internal/httpapi/documents.go`
  (shared games fields: `leased`), `internal/httpapi/schema.go` (shared
  code list: `no_such_lease`), `schema/api-v1.schema.json`.
- Spec sections: [8](master-spec.md#8-server-additions) item 5;
  [7.5](master-spec.md#75-leaving-and-closing-the-browser);
  [access model](access-model.md) §3, §6; item 3.
- Atoms: `rule_join_lease`, `rule_lease_is_not_game_state`,
  `rule_closing_the_browser_leaves_the_game`,
  `rule_no_inactivity_timeout`, `rule_leave_is_the_only_stop`,
  `req_live_play`, `domain_local_trust_limits`,
  `specification_join_lease`.
- Revisions: `module_live_driver` and `api_http_server` (STABLE,
  additive): the lease, the join's body, the stream's `lease`
  parameter, `leased` and `no_such_lease`. Applied at the wave sync.
  (The ingestion already qualified `rule_no_inactivity_timeout`.)
- Done when:
  - with a fake clock: a leased game whose stream closes is left at
    30 s, not before; a reconnection at 29 s keeps it; a join never
    followed by a stream is left at 30 s; `leave` ends the lease;
  - a stream with another lease id is refused (`no_such_lease`);
  - a join without a lease is never left by the server;
  - the expiry writes the save, logs `lease_expired`, and the golden
    replays and state hash are unchanged by a lease.
- Verification: chunk checks.
- Split rule: 5a the lease in `live` and its tests; 5b the HTTP side
  (join, the stream parameter, `leased`, `no_such_lease`) and the
  schema.

### Chunk 6 — The API client and the game store

Status: merged (w2, 79b8ad6)
Record: e4a0c1c (6a), 0634139 (6b), baae18e (fix, merged b0782fc);
the types come from `web/scripts/generate-types.mjs` (2020-12 tuples
rewritten for `json-schema-to-typescript`); CI's `generated` job gains
Node; the state document carries no live status, so a watched stopped
game's status is unknown until a frame or `speed` message (for the
screen chunks); leaving is not built (a later chunk forgets the lease
first).
Wave: 2
Depends on: 1, 3, 4, 5
Architecture capture: W2-a (244fa17), this chunk's part:
`module_ui_api_client` (the generated types' place and command, the
client's functions and its error type), `module_ui_stream_reader`
(fetch-based, lease-aware, the reconnection timings),
`entity_ui_game_store`, `specification_ui_connection_reads` (the
re-read on every connection) and `entity_ui_home_store`. Chunk 7 has
W2-a's other part; chunk 10 builds on both, and on chunk 8's fixture.

- Goal: the UI's model of a game, fed by the stream and re-read from
  the journals on every connection, proven on golden streams.
- Scope: in: types generated from `schema/` (`make generate`), the HTTP
  client, the stream reader with `fetch` (so a refused stream's code is
  readable) and the lease, the reconnection schedule and the stalled
  stream, the game store and the home store, the selected box, this
  tab's lease in session storage, the Formats (money, time, speeds);
  golden streams recorded from v0.1's golden saves under
  `web/tests/golden/`. Out: any screen.
- Files: `web/src/api/types.gen.ts`, `web/src/api/client.ts`,
  `web/src/api/stream.ts`, `web/src/stores/game.ts`,
  `web/src/stores/home.ts`, `web/src/format.ts`,
  `web/tests/stream.test.ts`, `web/tests/game-store.test.ts`,
  `web/tests/golden/`, `Makefile` (`generate`: it gains a Node step, so
  it runs the whole `check-env`, no longer `check-env-go`, and is no
  longer a Go-only target), `CLAUDE.md` (its list of generated files
  gains `web/src/api/types.gen.ts` and `web/tests/golden/`; a shared
  list).
- Spec sections: [7.8](master-spec.md#78-connection-loss-and-server-restarts),
  [8](master-spec.md#8-server-additions),
  [12](master-spec.md#12-quality),
  [13](master-spec.md#13-architectural-decisions-and-their-reasoning);
  item 6. Design docs:
  [`flows/connection/handoff.md`](../../../ui_ux/versions/v0.2/flows/connection/handoff.md)
  (Flow; Connecting; Reconnecting; Server Unreachable; Routing Rules) —
  the "Stream Drop" section's 5-second stall included,
  [`flows/leave-and-watch/handoff.md`](../../../ui_ux/versions/v0.2/flows/leave-and-watch/handoff.md)
  (Joining With a Lease; The Lease in This Tab),
  [`screens/game/handoff.md`](../../../ui_ux/versions/v0.2/screens/game/handoff.md)
  (Stream to Screen; Gauge Values; Formats).
- Atoms: `rule_ui_holds_no_rule`, `rule_ui_rereads_journals_on_connect`,
  `rule_ui_reads_player_view_only`, `rule_tab_holds_its_game_by_lease`,
  `rule_ui_shows_connection_loss`,
  `rule_closing_the_browser_leaves_the_game`.
- Revisions: none.
- Done when:
  - fed each golden stream, the store's final state equals the stream's
    last frame and journals; replayed with a cut in the middle and a
    re-read, it ends identical;
  - the generated types match `schema/` (`make generate` then `git diff
    --exit-code`);
  - the store computes no money amount (a lint rule or test forbids
    arithmetic on money strings outside `format.ts`).
- Verification: chunk checks.
- Split rule: 6a types, client, stream reader; 6b stores, Formats,
  golden streams.

### Chunk 7 — The app shell, the glossary and refusals in words

Status: merged (w2, 630f07c)
Record: fcf43db (7a), 82faac1 (7b); also built the Page not found
(ux D85) and Wrong address views, `display.ts`, `glossary.ts`,
`tokens.ts` and `GlossaryDefinitions.vue` beyond the Files line; the
design's capital first letter turns "vCPU" into "VCPU" (to ux-writer).
Wave: 2
Depends on: 1, G6
Architecture capture: W2-a (244fa17), this chunk's part: `ui_app_routes`
(the shell's routes) and `module_ui_words` (the messages and refusals
modules).

- Goal: the UI's frame: routes, the messages file, the term tip and the
  glossary drawer, and every refusal code in words.
- Scope: in: the router (home, briefing, game, result), the Projection
  mode and its memory, the messages file, the glossary file and its
  lexicon check, the term tip and glossary drawer components, the
  refusal-in-words mapping with the unknown-code fallback, the banner
  component. Out: the screens' content.
- Files: `web/src/App.vue` and `web/src/main.ts` (mounting the router,
  and applying Projection mode from localStorage `archgm.display` before
  first paint, with no inline script under CSP `script-src 'self'`),
  `web/src/router.ts`, `web/src/messages.ts`,
  `web/src/glossary.json`, `web/src/components/TermTip.vue`,
  `web/src/components/GlossaryDrawer.vue`,
  `web/src/components/Banner.vue`, `web/src/refusals.ts`,
  `web/tests/glossary.test.ts`, `web/tests/refusals.test.ts`.
- Spec sections: [9.2](master-spec.md#92-on-screen-definitions),
  [7.9](master-spec.md#79-refusals),
  [10](master-spec.md#10-non-functional-requirements); items 6, 11.
  Design docs:
  [`screens/glossary/handoff.md`](../../../ui_ux/versions/v0.2/screens/glossary/handoff.md)
  (Components and Content: Glossary Drawer; Term Tip; The Glossary File;
  Glossary Entries; Where Terms Are Marked; Focus and Keyboard; States),
  [`flows/connection/handoff.md`](../../../ui_ux/versions/v0.2/flows/connection/handoff.md)
  (Refusals in Words),
  [`screens/glossary/handoff.md`](../../../ui_ux/versions/v0.2/screens/glossary/handoff.md)
  (Layout Tree; Responsive Behavior),
  [`ui_common.css`](../../../ui_ux/versions/v0.2/ui_common.css), its blocks 4.11 Term,
  4.12 Banner, 4.15 Overlays and 1.13 Projection mode,
  [`motion.md`](../../../ui_ux/versions/v0.2/motion.md) (Reduced Motion; Durations and
  Easing).
- Atoms: `rule_on_screen_definitions_from_lexicon`,
  `rule_ui_shows_refusals_in_words`, `rule_ui_accessibility`,
  `rule_ui_legible_when_projected`, `req_browser_ui`,
  `req_ui_browsers_and_screens`.
- Revisions: none.
- Done when:
  - the glossary test fails on a term absent from the lexicon (handling
    bold marks, " / " forms and **(later)**), and passes on the real one;
  - every error code of v0.1 and v0.2 has its words from the design (or
    the unknown-refusal words, where the design says so); an unknown
    code shows the server's message;
  - the term tip and drawer open and close by pointer and keyboard
    (component tests).
- Verification: chunk checks; the shell's CSP and axe checks at wave 2's
  gate (through chunk 10's E2E specs).
- Split rule: 7a router, messages, refusals, banner, Projection mode;
  7b the glossary file, its check, the term tip and the drawer.

### Chunk 8 — The E2E harness

Status: merged (w2, ca8fcf9)
Record: 56ebc41; the fixture's variants are `test.use({ scenarios:
"empty" })` and `test.use({ playtest: "<id>" })`; ui-alert fires on
setting `cash<100.00` (a rule is evaluated when set); home's "no
scenarios" screen is checked in the browser by chunk 10's home spec
(home had no view); CI gains an `e2e` job (Chromium), not yet run on
CI.
Wave: 2
Depends on: 1, 2, G7
Architecture capture: none (test tooling stays out of the intent
record; the fixture's interface below is fixed by this plan, spec D185).

- Goal: Playwright against a real `archgm serve` built with the UI, on
  test scenarios, failing on any CSP violation and any serious axe
  finding, for every later chunk to add its spec to.
- Fixture interface (what chunk 10 and every later spec use; spec
  D185):
  - a server fixture: `archgm serve` on a free loopback port with a
    temporary data directory and the scenarios root
    `testdata/scenarios/ui/`; it gives the spec the base URL and the
    data directory, and a stop (for the unreachable-server state);
  - a variant whose scenarios root is empty (the "no scenarios" state);
  - a playtest-mode variant (the server started in playtest mode);
  - a command-line helper running `archgm game … --server <url>` against
    the fixture's server, beside the browser (for watching and races);
  - a CSP-violation hook that fails every test automatically, with no
    call in the spec;
  - an axe helper a spec calls on a screen, failing on any serious or
    critical finding.
- Scope: in: the Playwright config (Chromium; Firefox at the wave gate),
  the fixtures and helpers above, `make e2e` (with `E2E_SPEC`), the CI
  E2E job; four test scenarios under their own root
  `testdata/scenarios/ui/` (never beside `valid/` and `invalid/`, which
  a `--scenarios testdata/scenarios` would list as broken scenario
  folders): `ui-quiet` (a quiet game, `more_locked` false), `ui-alert`
  (an alert firing at x1 within seconds), `ui-short` (ending within a
  minute at x10,000), `ui-locked` (`more_locked` true); a first spec:
  the UI loads, its headers, no UI in playtest mode. Out: the screens'
  specs. A fifth scenario, added by chunk 12: `ui-crash` (`ui-quiet`'s
  shape, the app server crashing at 00:02 with manual recovery,
  `expect: felt`), for "no data" after a crash; the harness spec's
  listing counts five.
- Files: `web/playwright.config.ts`, `web/tests/e2e/fixtures.ts`,
  `web/tests/e2e/harness.spec.ts`, `testdata/scenarios/ui/ui-quiet/`,
  `testdata/scenarios/ui/ui-alert/`, `testdata/scenarios/ui/ui-short/`,
  `testdata/scenarios/ui/ui-locked/`, `Makefile` (`e2e`),
  `.github/workflows/ci.yml`.
- Spec sections: [12](master-spec.md#12-quality),
  [6](master-spec.md#6-where-the-ui-runs); items 2, 6.
- Atoms: `req_browser_ui`, `rule_no_ui_on_playtest_server`,
  `rule_ui_accessibility`, `rule_ui_forbids_framing`.
- Revisions: none.
- Done when:
  - `make e2e` builds `archgm` with the UI, runs the harness spec green
    on Chromium and Firefox, and leaves no server or data directory
    behind;
  - an injected inline style makes the harness fail on the CSP hook; an
    unlabelled button makes it fail on axe;
  - the test scenarios validate (`archgm validate`), and the empty-root
    variant serves home's "no scenarios" state.
- Verification: chunk checks.

### Chunk 9 — The data components

Status: merged (w2, 390cf14)
Record: 21a7f0a (9a), 2dc1f84 (9b); also `web/src/chart/reduce.ts`,
`getHistory` in `client.ts` (no chunk owned the history read),
`decimalPosition` and `wholeNumber` in `format.ts`; the chart reads
through a `read(from)` prop the placing screen binds; each chart's
hatch pattern gets its own id, not one global `#hatch`; ShareBar is
`aria-hidden` as the design says; M3 at wave 2's gate.
Wave: 2
Depends on: 1, G6
Architecture capture: none.

- Goal: the shared components every panel draws with: the gauge with
  its min–max whisker and "no data", the history chart, the stat, the
  data table, the share bar, the progress line.
- Scope: in: the components and their states, the chart's per-pixel
  min–max reduction and its gaps, keyboard and labels; component tests.
  Out: where they are placed.
- Files: `web/src/components/Gauge.vue`,
  `web/src/components/HistoryChart.vue`, `web/src/components/Stat.vue`,
  `web/src/components/DataTable.vue`, `web/src/components/ShareBar.vue`,
  `web/src/components/Progress.vue`, `web/src/chart/reduce.ts`,
  `web/tests/components.test.ts`, `web/tests/reduce.test.ts`.
- Spec sections: [7.3](master-spec.md#73-the-game-screen),
  [10](master-spec.md#10-non-functional-requirements); items 7, 8.
  Design docs:
  [`screens/box-details/handoff.md`](../../../ui_ux/versions/v0.2/screens/box-details/handoff.md)
  (History Chart),
  [`screens/game/handoff.md`](../../../ui_ux/versions/v0.2/screens/game/handoff.md)
  (Gauge Values; Formats),
  [`ui_common.css`](../../../ui_ux/versions/v0.2/ui_common.css), its blocks 4.6 Stat,
  4.7 Gauge, 4.8 Progress and 4.10 Data table,
  [`motion.md`](../../../ui_ux/versions/v0.2/motion.md) (Never Animated).
- Atoms: `rule_no_data_never_looks_like_zero`,
  `rule_gauge_shows_last_and_band`, `req_ui_performance_targets`.
- Revisions: none.
- Done when:
  - "no data" and 0% render differently (text and pattern), in every
    component that shows a value;
  - a 25-minute gap stays visible in a 14-day chart; 20,160 points draw
    in under a second (M3);
  - every component has an accessible name and role (component tests);
    their axe checks run where wave 3's chunks place them.
- Verification: chunk checks; M3 at wave 2's gate.
- Split rule: 9a gauge, stat, progress, share bar; 9b history chart and
  its reduction, data table.

### Chunk 10 — Home, briefing and start

Status: merged (w2, f843538)
Record: 7cff850; the delete dialog's "Still deletable check" reads the
games listing, not the game's state (the state can't tell waiting from
played): the design was corrected to match (ux D86); the drawers' E2E
check moved to chunk 11 (plan v11).
Wave: 2
Depends on: 6, 7, 8
Architecture capture: none; builds on W2-a (244fa17):
`module_ui_api_client`, `module_ui_stream_reader`,
`entity_ui_game_store`, `specification_ui_connection_reads`,
`entity_ui_home_store`, `ui_app_routes`, `module_ui_words`; and on chunk
8's fixture interface.

- Goal: a player opens the UI, sees the scenarios and the games, reads a
  briefing, starts a game, and resumes, reviews, watches or deletes one.
- Scope: in: the home screen (games, scenarios, the delete dialog, the
  5-second refresh), the briefing page and its in-game drawer, starting
  (create then join with a lease; a refused join deletes the new game
  unless `already_joined`), the routes into the game for resume, watch,
  return and review; their E2E spec. Out: the game screen (wave 3).
- Files: `web/src/views/HomeView.vue`, `web/src/views/BriefingView.vue`,
  `web/src/components/BriefingDrawer.vue`,
  `web/src/components/DeleteDialog.vue`, `web/src/start.ts`,
  `web/tests/e2e/home.spec.ts`.
- Spec sections: [7.1](master-spec.md#71-scenarios-and-games),
  [7.2](master-spec.md#72-briefing-and-start); item 4. Design docs:
  [`screens/home/handoff.md`](../../../ui_ux/versions/v0.2/screens/home/handoff.md)
  (Layout Tree; Header; Games; Scenarios; Delete Dialog: Delete dialog;
  What Home Reads; Focus and Keyboard; Responsive Behavior; States),
  [`screens/briefing/handoff.md`](../../../ui_ux/versions/v0.2/screens/briefing/handoff.md)
  (Layout Tree; Page; In-game Drawer; Briefing Text; Objective Wording;
  Starting a Game; Focus and Keyboard; Responsive Behavior; States),
  [`flows/home-to-game/handoff.md`](../../../ui_ux/versions/v0.2/flows/home-to-game/handoff.md)
  (Opening the UI; Starting a Game; From the Games List; Refusals and an
  Unreachable Server; Routing Rules).
- Atoms: `user_story_learner_resumes_a_game`,
  `rule_game_created_only_on_start`, `rule_watching_is_read_only`,
  `rule_ui_reads_player_view_only`, `rule_new_game_waits_for_its_player`,
  `rule_tab_holds_its_game_by_lease`, `rule_ui_shows_refusals_in_words`.
- Revisions: none.
- Done when:
  - backing out of a briefing leaves no game (the games listing is
    unchanged);
  - a join refused after the create deletes the game, except on
    `already_joined`;
  - "Delete" never appears on a game being played;
  - the E2E spec passes with its states (no games, no scenarios,
    unreachable server); it also opens a term tip by keyboard and
    shows a refusal in words, so chunk 7's CSP and axe checks run
    there (the drawers have no opener before chunk 11's top bar; their
    E2E check is chunk 11's);
  - the games list uses the `.data-table` block of `ui_common.css`
    directly (chunk 9's `DataTable.vue`, built in the same wave, is for
    wave 3's tables).
- Verification: chunk checks.

### Chunk 11 — The game screen's frame, the speed and the modes

Status: merged (w3, 04fbe98)
Wave: 3
Depends on: 6, 7, 8, 9, 10
Architecture capture: W3-a: the game screen's regions and the
component each later chunk mounts there (map, notices strip, rail tabs,
alert strip), created by this chunk as stubs, and the mode (playing,
watching, ended, reconnecting) every component reads to show or remove
its controls; recorded as `ui_game_screen_regions` and
`specification_game_screen_modes`. The rail tabs' stubs are `BoxTab`,
`CostsTab`, `CustomersTab` and `AlertsTab` (`AlertsTab` is chunk 15's,
wave 4). The design's other cases (waiting, game left, unreachable,
loading) fold into the four modes as the game screen's Controls by Mode
sets them.

- Goal: the game screen with its top bar, clock, speed control, banners,
  rail frame and objectives, in each mode, with leaving, the lease's
  effects and watching.
- Scope: in: the top bar (title button, clock with UTC and segments'
  local times, speed control with run until, held options, reason lines,
  target and achieved speed, Terms, Projection, the View menu, Leave
  game), the banners (watching, waiting, ended, reconnecting,
  unreachable, game left), the rail's fixed figures, objectives and
  tabs, the controls by mode, leaving (and leaving before navigating
  away), watching and joining a watched game; E2E: speed and run until,
  close the tab and the lease's expiry, watch a game joined from the
  command line then join it, a cut stream and its reconnection. Out: the
  map, the tabs' content, the alert strip.
- Files: `web/src/views/GameView.vue`, `web/src/components/TopBar.vue`,
  `web/src/components/SpeedControl.vue`, `web/src/components/Clock.vue`,
  `web/src/components/Rail.vue`, `web/src/components/Objectives.vue`,
  `web/tests/e2e/speed.spec.ts`, `web/tests/e2e/lease-watch.spec.ts`,
  `web/tests/e2e/connection.spec.ts`; the stubs of
  `web/src/components/map/MapView.vue`,
  `web/src/components/NoticesStrip.vue`,
  `web/src/components/AlertStrip.vue` and the rail tabs, which their
  chunks replace.
- Spec sections: [7.3](master-spec.md#73-the-game-screen),
  [7.5](master-spec.md#75-leaving-and-closing-the-browser),
  [7.6](master-spec.md#76-watching),
  [7.8](master-spec.md#78-connection-loss-and-server-restarts); item 4.
  Design docs:
  [`screens/game/handoff.md`](../../../ui_ux/versions/v0.2/screens/game/handoff.md)
  (Layout Tree; Components and Content: Top Bar; Banners; Rail; Tab
  Switching; Controls by Mode; Focus and Keyboard; Responsive Behavior;
  States),
  [`flows/control-speed/handoff.md`](../../../ui_ux/versions/v0.2/flows/control-speed/handoff.md)
  (Choosing a Speed; Run Until; Held; Drop to x1; Bound Reached; Target
  and Achieved; Reason Lines),
  [`flows/leave-and-watch/handoff.md`](../../../ui_ux/versions/v0.2/flows/leave-and-watch/handoff.md)
  (Opening a Game; Leaving; Closing the Tab; Watching; Joining a Watched
  Game; No Taking Over),
  [`flows/connection/handoff.md`](../../../ui_ux/versions/v0.2/flows/connection/handoff.md)
  (Reconnecting; Server Unreachable; Game Left; Routing Rules).
- Atoms: `req_ui_game_screen`, `rule_held_speeds_shown_held`,
  `rule_watching_is_read_only`, `rule_closing_the_browser_leaves_the_game`,
  `rule_ui_shows_connection_loss`, `rule_speed_ladder`,
  `rule_leave_is_the_only_stop`, `user_story_teacher_projects_a_game`,
  `ui_game_screen_regions`, `specification_game_screen_modes`,
  `rule_tab_holds_its_game_by_lease`, `rule_ui_shows_refusals_in_words`,
  `rule_ui_legible_when_projected`,
  `rule_on_screen_definitions_from_lexicon`,
  `rule_ui_shows_result_at_end`.
- Revisions: none.
- Done when:
  - held speeds cannot be chosen and name their alerts; a refused speed
    is never resent;
  - watching removes speed, actions, alert actions, leave and delete
    from the page; reconnecting keeps them disabled with the reason;
  - the lease and watching E2E specs pass, with the server's live log
    showing `lease_expired` once;
  - the top bar fits 1280×720 in both display modes;
  - an E2E spec opens the glossary drawer from Terms and the in-game
    briefing drawer, with chunk 7's CSP and axe checks running on both.
- Verification: chunk checks.
- Split rule: 11a the top bar, clock and speed control; 11b the banners,
  the rail frame, the modes, leaving and watching.

Record: 3d638d5 (11a), 6e38156 (11b), merge 04fbe98. Differs: the store reads the games listing for the live status ("stopped" is in no state document), against `entity_ui_game_store`'s "frames and speed messages only", for the wave sync; the store re-reads the state on each firing alert (no speed message for a hold at x1), and the clock overflows `--topbar-h` at 1920 px in the default display, both to ux-writer (wave log).

### Chunk 12 — The map and the notices strip

Status: merged (w3, 1c13cd9)
Wave: 3
Depends on: 6, 9, 11
Architecture capture: none (W3-a).

- Goal: the architecture drawn from the topology, with gauges,
  decorative dots, selection, the player's actions in progress, and the
  notices strip beneath it.
- Scope: in: the layout along the journey, boxes with their gauges,
  segments, lines tagged "not monitored", the dots and their toggle
  under reduced motion, the map key, selection by pointer and keyboard,
  the marks of firing rules on boxes (from the store), the notices
  strip, each notice worded from its kind and `fields` through the
  messages file (MS §7.3, spec D133); E2E: selection, "no data" after
  a crash, reduced motion. Out: the box tab (chunk 13).
- Files: `web/src/components/map/MapView.vue`,
  `web/src/components/map/layout.ts`, `web/src/components/map/Box.vue`,
  `web/src/components/map/Line.vue`, `web/src/components/map/MapKey.vue`,
  `web/src/components/NoticesStrip.vue`, `web/src/notices.ts`,
  `web/tests/notices.test.ts`, `web/tests/layout.test.ts`,
  `web/tests/e2e/map.spec.ts`, `testdata/scenarios/ui/ui-crash/`,
  `web/tests/e2e/harness.spec.ts` (its listing at five).
- Spec sections: [7.3](master-spec.md#73-the-game-screen),
  [9.1](master-spec.md#91-layout); items 4, 7. Design docs:
  [`screens/game/handoff.md`](../../../ui_ux/versions/v0.2/screens/game/handoff.md)
  (Map; Notices Strip; Gauge Values),
  [`flows/act-on-a-box/handoff.md`](../../../ui_ux/versions/v0.2/flows/act-on-a-box/handoff.md)
  (Selecting a Box; Deselecting),
  [`motion.md`](../../../ui_ux/versions/v0.2/motion.md) (Decorative Dots; Reduced
  Motion).
- Atoms: `rule_map_laid_out_from_architecture`,
  `rule_dots_decorative_until_monitored`,
  `rule_no_data_never_looks_like_zero`, `rule_gauge_shows_last_and_band`,
  `rule_alerts_and_notices_never_look_alike`,
  `rule_absent_data_is_data`, `ui_game_screen_regions`,
  `rule_ui_reads_player_view_only`, `req_ui_performance_targets`.
- Revisions: none.
- Done when:
  - the same architecture always draws the same map (a layout test);
  - a crashed box shows "no data" and no down state; a box with the
    player's restart shows its progress;
  - the dots never follow game speed and stand still under reduced
    motion;
  - every v0.1 notice kind is worded from its fields in the screen's
    formats (amounts with the currency, boxes by label, instants as the
    clock, the end's reason in words), over the golden streams'
    notices; a kind the messages file lacks shows the server's
    `text` (spec D177);
  - M2 holds at x10,000.
- Verification: chunk checks; M2 at wave 3's gate.
- Split rule: 12a the layout, boxes, segments, lines and dots, the map
  key; 12b selection, the marks of firing rules, the notices strip and
  the E2E spec.

Record: 2558e28, merge 1c13cd9. Differs: a box's and a segment's words, gauges and progress drawn in an `aria-hidden` sibling of the `role=button` group (axe's label-in-name), to ux-writer; a new test scenario `testdata/scenarios/ui/ui-crash/` and the harness's listing at five, to spec-writer (wave log).

### Chunk 13 — Box details and actions

Status: merged (w3, 886b731)
Wave: 3
Depends on: 6, 9, 11
Architecture capture: none (W3-a).

- Goal: the selected box's details, its history, and exactly the
  listing's actions, with the resize confirmation.
- Scope: in: the Box tab (title, kind, specs, price, share, progress,
  gauges, history, actions, the locked entry, the rules on the box),
  restart in one click, the resize dialog (current and chosen size, a
  firing alert shown in it), refusals; **the parity E2E spec** (the
  offered actions equal the listing's at the start, with an action in
  progress, with `more_locked` true and false). Out: the alert rule form
  (chunk 15 adds "New rule on this box").
- Files: `web/src/components/rail/BoxTab.vue`,
  `web/src/components/ResizeDialog.vue`, `web/src/actions.ts`,
  `web/tests/e2e/parity.spec.ts`, `web/tests/e2e/act.spec.ts`.
- Spec sections: [7.3](master-spec.md#73-the-game-screen),
  [12](master-spec.md#12-quality); items 4, 5. Design docs:
  [`screens/box-details/handoff.md`](../../../ui_ux/versions/v0.2/screens/box-details/handoff.md)
  (Layout Tree; Components and Content; Resize Confirmation; History
  Chart; Focus and Keyboard; Responsive Behavior; States),
  [`flows/act-on-a-box/handoff.md`](../../../ui_ux/versions/v0.2/flows/act-on-a-box/handoff.md)
  (Reading the Box; Restarting; Resizing; Progress and Completion;
  Refusals; Routing Rules).
- Atoms: `rule_ui_offers_exactly_the_listing`,
  `rule_resize_price_shown_first`, `rule_unavailable_actions_absent`,
  `rule_ui_holds_no_rule`, `ui_game_screen_regions`,
  `rule_ui_shows_refusals_in_words`, `rule_ui_reads_player_view_only`.
- Revisions: none.
- Done when:
  - the parity spec passes on both browsers;
  - the resize dialog opens on Cancel and shows both sizes' specs and
    prices; restart sends on one click;
  - a refused action shows its words and is not resent.
- Verification: chunk checks; the parity spec on Firefox too.

Record: 791acc8, merge 886b731. Differs: the alert slot in the resize dialog shows the raw condition, its words left to chunk 15's `condition.ts`; a refusal whose control the re-read listing removed shows under the Actions head, to ux-writer; `postAction` in the client, the listing re-read on action notices in the game store, and `dialog:modal { margin: auto }` in `styles.css` (also fixing home's Delete dialog), outside the Files line (wave log).

### Chunk 14 — Costs, customers and cash

Status: merged (w3, 7b86955)
Wave: 3
Depends on: 6, 8, 9, 11
Architecture capture: none (W3-a).

- Goal: the Costs and the Customers tabs, from the costs block and the
  business observables.
- Scope: in: the Costs tab (monthly cost, hosting table, share bar,
  expenses, unbilled hosting and its chart, the ledger), the Customers
  tab (customers, segments, MRR, cash, overdraft, the bankruptcy
  sentence, their charts), opening at a segment from the map; E2E. Out:
  nothing is computed: every amount from the server.
- Files: `web/src/components/rail/CostsTab.vue`,
  `web/src/components/rail/CustomersTab.vue`,
  `web/tests/e2e/panels.spec.ts`.
- Spec sections: [7.3](master-spec.md#73-the-game-screen),
  [8](master-spec.md#8-server-additions) items 3, 6; item 4. Design
  docs:
  [`screens/costs/handoff.md`](../../../ui_ux/versions/v0.2/screens/costs/handoff.md)
  (Layout Tree; Components and Content; Focus and Keyboard; Responsive
  Behavior; States),
  [`screens/customers-and-cash/handoff.md`](../../../ui_ux/versions/v0.2/screens/customers-and-cash/handoff.md)
  (Layout Tree; Components and Content; Opening at a Segment; Focus and
  Keyboard; Responsive Behavior; States).
- Atoms: `rule_player_view_costs_block`, `rule_ui_holds_no_rule`,
  `rule_business_observables_history`, `req_ui_game_screen`,
  `ui_game_screen_regions`, `rule_ui_reads_player_view_only`.
- Revisions: none.
- Done when:
  - every amount on both tabs is one the server sent (the E2E spec
    compares each with the state);
  - satisfaction appears nowhere;
  - the tabs' states (empty ledger, no history yet) render as designed.
- Verification: chunk checks.

### Chunk 15 — Alert rules and firing alerts

Status: merged (w4, 2184cfd)
Wave: 4
Depends on: 11, 12, 13
Architecture capture: none.

- Goal: setting, listing, acknowledging and deleting alert rules, and a
  firing alert that reaches the player everywhere on the screen.
- Scope: in: the Alerts tab (the new rule form composing v0.1's
  condition syntax with a proposed rule id, the rule list, the log), the
  alert strip, the attention motion, the tab title's count, "New rule on
  this box" in the Box tab, refusals by field (the map's marks are
  chunk 12's, from the store); the condition's words also fill chunk
  11's held explanation (`SpeedControl.vue`) and chunk 13's resize
  dialog alert slot (`ResizeDialog.vue`), which show the raw condition
  today; E2E on
  the alert test scenario: set, fire at x1, the speed held, acknowledge,
  released, delete, resolve by itself. Keeps W4-a's hooks stable: the
  rule form's Watch, Condition (with its "has no data" option), Value,
  Rule id and "Set rule"; the `alert-strip` region and each row's
  "Acknowledge". Out: sound and desktop notifications (none).
- Files: `web/src/components/rail/AlertsTab.vue` and
  `web/src/components/AlertStrip.vue` (stubs today, replaced in place),
  `web/src/components/RuleForm.vue`,
  `web/src/condition.ts`, `web/src/components/rail/BoxTab.vue` (the
  "New rule on this box" line; it already sends a request to the
  Alerts tab, :647), `web/src/api/client.ts` (no set or delete alert
  call yet), `web/src/views/GameView.vue` and `web/src/messages.ts`
  (the page title's firing count, GameView.vue:188-190),
  `web/src/components/SpeedControl.vue` (its Acknowledge at :360/:552,
  and the held explanation's words), `web/src/components/ResizeDialog.vue`
  (the alert slot's words), `web/tests/condition.test.ts`,
  `web/tests/e2e/alerts.spec.ts`.
- Spec sections: [7.4](master-spec.md#74-alert-rules-and-firing-alerts),
  [7.3](master-spec.md#73-the-game-screen); item 4. Design docs:
  [`screens/alert-rules/handoff.md`](../../../ui_ux/versions/v0.2/screens/alert-rules/handoff.md)
  (Layout Tree; Header and View Switch; New Rule Form; Rule List; Log;
  Composing the Condition; Opening the Tab; Focus and Keyboard;
  Responsive Behavior; States),
  [`flows/alerts/handoff.md`](../../../ui_ux/versions/v0.2/flows/alerts/handoff.md)
  (Setting a Rule; Seeing the Rules; An Alert Fires; Acknowledging;
  Deleting a Rule; Resolving by Itself; Firing Again; The Alert Log;
  Refusals; Routing Rules),
  [`screens/game/handoff.md`](../../../ui_ux/versions/v0.2/screens/game/handoff.md)
  (Alert Strip),
  [`motion.md`](../../../ui_ux/versions/v0.2/motion.md) (Alert Attention).
- Atoms: `req_ui_alert_rules`, `rule_firing_alert_reaches_player_at_once`,
  `rule_no_sound_no_desktop_notification`,
  `rule_alerts_and_notices_never_look_alike`, `rule_alert_lifecycle`,
  `rule_firing_alert_drops_speed_to_x1`, `rule_alert_condition_forms`,
  `ui_game_screen_regions`, `specification_game_screen_modes`,
  `specification_alert_conditions`, `rule_alerts_listing_fields`,
  `rule_alert_actions_are_player_actions`,
  `rule_ui_shows_refusals_in_words`, `rule_ui_holds_no_rule`,
  `rule_ui_accessibility`, `specification_whole_game_ui_step`.
- Revisions: none.
- Done when:
  - the condition composer produces exactly v0.1's syntax for every form
    (a table test against the server's parser through the harness);
  - a firing alert shows in the strip, on its box and in a hidden tab's
    title, with Acknowledge one action away; the speed is held until
    acknowledged;
  - the attention runs three cycles then stays; none under reduced
    motion.
- Verification: chunk checks.
- Split rule: 15a the rule form, list and log, "New rule on this box";
  15b the alert strip, its attention, the title count and the E2E spec.

Record: 334b4de (15a), dbd32e1 (15b), merge 2184cfd. Differs: the strip's and the held explanation's Acknowledge show no "Not sent" on a lost request, and a row counted in "+n more firing" can animate when it comes into view: both fixed by the wave's D101 follow-up (wave log); `web/src/alertsTab.ts` keeps the tab's draft per game; the store re-reads rules on `alert_set` and passes on a live alert the rules read already holds.

### Chunk 16 — The result and the end of a game

Status: merged (w4, 17b5b2b)
Wave: 4
Depends on: 10, 11
Architecture capture: none.

- Goal: a game's end gives way to its result, and an ended game can be
  reviewed later.
- Scope: in: the result screen, the live end, the final game screen
  read-only, reviewing from the games list; E2E on the short test
  scenario at x10,000. Keeps W4-a's hooks stable: the result's h1
  outcome, its Objectives, Customers and Money sections and "See the
  final game screen"; the briefing's "Start the game"; the Box tab's
  "Restart"; Run until and x10,000. Out: the post-mortem (v1.0).
- Files: `web/src/views/ResultView.vue`, `web/src/outcome.ts`,
  `web/src/router.ts` (registers `ResultView`: `/games/{id}/result`
  exists but `views`, router.ts:27, has none), `web/src/api/client.ts`
  (no result read yet), `web/src/views/GameView.vue` (the live end
  giving way; Leave at :134 already routes there),
  `web/tests/e2e/end.spec.ts`.
- Spec sections: [7.7](master-spec.md#77-the-end-of-a-game); item 4.
  Design docs:
  [`screens/result/handoff.md`](../../../ui_ux/versions/v0.2/screens/result/handoff.md)
  (Layout Tree; Context and Outcome; Objectives; Customers; Money;
  Actions; Outcome Wording; What the Result Reads; Focus and Keyboard;
  Responsive Behavior; States),
  [`flows/game-end/handoff.md`](../../../ui_ux/versions/v0.2/flows/game-end/handoff.md)
  (The Live End; The Final Game Screen; Reviewing Later; Routing Rules).
- Atoms: `rule_ui_shows_result_at_end`, `rule_end_of_game_result`,
  `rule_customers_not_won_tracked`, `ui_app_routes`,
  `specification_game_screen_modes`,
  `user_story_learner_resumes_a_game`,
  `specification_whole_game_ui_step`.
- Revisions: none.
- Done when:
  - the short scenario's end shows its result with every failure of the
    final tick, customers lost by cause and not won;
  - the final screen is read-only; reviewing from the list shows the
    same result.
- Verification: chunk checks.

Record: 35d3030, merge 17b5b2b. Differs: none; `web/src/outcome.ts` and `format.ts`'s `oneDecimal` added; the game screen moves to the result on the store's end, not on the mode turning ended (a frame can say ended before the end message).

### Chunk 17 — The game image, the whole-game step and the docs

Status: merged (w4, 8652581)
Wave: 4
Depends on: 2, 15, 16
Architecture capture: W4-a, recorded as
`specification_whole_game_ui_step`: the scripted browser run of the
first scenario on the game image, and what it drives in chunks 15 and
16 (the rule form's fields, the alert strip's Acknowledge, the result
screen's sections), which those chunks keep stable.

- Goal: the game image serves the UI; the whole-game checks play the
  first scenario in the browser; the README says how to play.
- Scope: in: the root Dockerfile's `web` stage (the pinned `node` image
  by digest, `npm ci`, the build) feeding the Go stage's tagged build,
  the runtime unchanged; `make whole-game`'s UI step (on the image:
  start the first scenario from its briefing, set a "no data" rule on
  the server, run until, the alert at the crash, acknowledge, restart,
  run to the end at x10,000, the result) on both browsers; first-server
  has two crashes (the night crash recovers by itself, the day crash
  needs a Restart), so the rule fires twice and the step acknowledges
  both; README's
  "Play in the browser", `CLAUDE.md`'s commands. The image build is
  very likely broken at HEAD (the Dockerfile runs `make build` in the
  golang image, and `build` now needs Node); the `web` stage fixes it.
  Out: publishing the image (never).
- Files: `Dockerfile`, `.dockerignore`, `web/tests/e2e/whole-game.spec.ts`,
  `tools/image-check.sh` (v0.1's image step, which the UI step extends),
  `tools/whole-game.sh`, `web/tests/e2e/fixtures.ts` (an external
  address mode), `web/playwright.config.ts` or the Makefile's `e2e`
  target (so `make e2e` doesn't pick up `whole-game.spec.ts`),
  `Makefile` (`whole-game`), `.github/workflows/whole-game.yml` (Go
  only today; the UI step needs Node and Playwright's browsers),
  possibly `tools/check-env.sh` (it checks only the `golang` FROM line;
  a Node move moves every `FROM node` line), `README.md`, `CLAUDE.md`.
- Spec sections: [11.4](master-spec.md#114-the-game-image),
  [12](master-spec.md#12-quality); items 6, 9. 
- Atoms: `req_game_image`, `user_story_learner_plays_in_the_browser`,
  `req_ui_browsers_and_screens`, `specification_game_image`,
  `rule_whole_game_checks_by_hand`, `specification_whole_game_ui_step`.
- Revisions (approved, spec D191; applied at the wave sync):
  `rule_whole_game_checks_by_hand` (STABLE, BUSINESS) gains the UI step
  per [12](master-spec.md#12-quality) (the first scenario played to its
  end in the browser on the image, on Chromium and Firefox);
  `specification_game_image` (STABLE, ARCHITECTURE) gains the pinned
  `node` `web` stage and the webui-tagged build, its size figure,
  `.dockerignore`'s web entries, and `image-check` running the UI step.
- Done when:
  - `docker build` and the v0.1 run command serve the UI at the printed
    address on the host's loopback;
  - the whole-game UI step passes on the image, on Chromium and Firefox
    (run once in this chunk, then at the release gate);
  - the image's size grows by the UI only (recorded).
- Verification: chunk checks; the whole-game UI step once.
- Split rule: 17a the Dockerfile's `web` stage and the image check;
  17b the whole-game UI step, README and `CLAUDE.md`.

### Chunk 18 — The playtest's cost

Status: merged (w1, 88d31d0)
Record: 603e894; `cost_usd` read as a `json.Number` from the last
`"type":"result"` line of `session/output.log`; `probe_test.go` now
replaces the format flag's value (outside the Files line).
Wave: 1
Depends on: G1
Architecture capture: none (the launcher is tooling; its summary's
field is `entity_playtest_summary`'s revision).

- Goal: a playtest's `summary.json` records what the playtester's
  session cost, as Claude Code reports it (spec D179, deferred from
  v0.1 by spec D168).
- Scope: in: the session started with `--output-format json`; the
  session's closing JSON record read from its output; `cost_usd` in
  `summary.json` (the record's `total_cost_usd`, as given), `null` with
  a line on the launcher's output when no record or no figure came back
  (a session cut by the time limit, a crash); the tests' stub session
  printing a record, a record without the figure, and none. Out: the
  session's prompt, sandbox, tools and settings (unchanged); any UI;
  any Node.
- Files: `tools/playtest/launch.go` (`sessionCommand`, :398-415, and
  where the session's output is collected), `tools/playtest/summary.go`,
  `tools/playtest/launch_test.go`, `tools/playtest/summary_test.go`.
- Spec sections: [11.5](master-spec.md#115-the-playtests-cost); item 12.
- Atoms: `req_playtest_launcher`, `entity_playtest_summary`,
  `specification_playtest_launch` (STABLE), `rule_playtest_records_its_cost`
  (new, DRAFT, spec D179), `rule_playtest_summary_from_saves` (STABLE,
  business).
- Revisions: `entity_playtest_summary` gains `cost_usd`. Applied at the
  wave sync. `specification_playtest_launch`, additive: the session's
  command line gains `--output-format json`, which also changes what
  `session/output.log` holds. Applied at the wave sync.
  `rule_playtest_summary_from_saves`: "summary.json's outcome is
  computed from the saves and live logs; beside it, the summary records
  the session's cost as reported (`rule_playtest_records_its_cost`)",
  pending the owner's sign-off (review §4), at the wave sync.
- Done when:
  - with the stub session, `summary.json` carries the stub's
    `total_cost_usd` exactly; without a record, or a record without the
    figure, `cost_usd` is `null` and the launcher says so;
  - the session's command line differs from v0.1's only by
    `--output-format json` (a test);
  - `go test ./tools/playtest/...` passes; no real session is run.
- Verification: chunk checks.

Record: 1a80ee2, merge 7b86955. Differs: none from the spec or design; `web/src/components/rail/business.ts` added (history reads and rule threshold lines, no condition evaluated).

Record: 12b7034 (17a), 55ab7d6 (17b), merge 8652581. Differs: none; a `build-go` Makefile target (the Go half of `build`) for the image's Go stage; the UI step restarts the app server at both firings (the player cannot see the night crash recovers by itself). Image 17.6 MB (v0.1 16.9 MB; the UI adds 355,376 B to the binary).

## Release gate

Status: automated items passed (2026-12-09, `v0.2-rg`, merged into `main` by the driver under spec D186); G9, G10, G11, G13, H1, H2 open (owner).

On `v0.2-rg`, cut from `main` once wave 4 has merged:

- every item of MS §14 on the merged code: items 1 to 6 by the full
  suite with E2E on both browsers (and CI green, G9); item 8 by a
  `ux-critic` critique of the built screens (skill `ux-critique`)
  against each handoff's States, Focus and Keyboard and Responsive
  Behavior sections, its serious findings fixed or ruled on; item 7 by the
  measurements on the reference machine; item 9 by the development
  container, CI, `make check-env` and chunk 17's image; item 10 by G10;
  item 11 by the glossary check and a read of the lexicon; item 12 by
  chunk 18's tests (the next real playtest shows its figure);
- the guards fix item 8 found (spec D194, MS §6 "The guards and the
  UI's files"): in `internal/httpapi`, the `localhost` origin accepted
  beside the public address's, and a `GET` or `HEAD` outside `/v1/` on
  a server that serves the UI answered before the `Host` and `Origin`
  checks; the Go tests and the two address E2E tests of MS §12; the
  STABLE atom `rule_host_and_origin_checked` revised by the
  documentalist to match (its rule and expectation name both changes),
  approved by the wave driver;
- the whole-game golden set's result and stream files re-recorded by
  replaying its saves (`make golden`), checkpoints identical, the stripped-fields test
  passing (spec D105); then `make whole-game`, with chunk 17's UI step,
  the only whole-game run of the build;
- the hand checks H1 and H2;
- the release notes, `specs/versions/v0.2/release-notes.md`: how to play
  in the browser, the figures with machine, browser and versions, G10's
  account, the known limits of MS §15;
- G11 and G13 cleared (Node on the security patch); the documentalist's
  sync over the whole release;
- the design set frozen in `ui_ux/versions/v0.2/` (ux-writer), as built.
