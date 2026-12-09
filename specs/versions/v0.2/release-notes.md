# arch_gm v0.2: release notes

v0.2 makes v0.1's game playable in a browser: the local server serves a
UI in which a student picks a scenario, reads its briefing, and runs the
service on a map of boxes and lines, with gauges, costs, customers and
cash, a speed control, alert rules and the game's notices. The game
itself does not change: the UI is one more client of the server and
offers exactly what the API offers (master spec §1).

Release gate run on 2026-12-09, on `v0.2-rg` cut from `main` after wave
4 merged, under the owner's delegation of this run (the owner was
unavailable). The owner's end review (G11), CI on GitHub (G9), a
first-time player (G10), the Node security patch (G13) and the hand
checks H1 and H2 are still to come: see "Not done" below. The merge of
`v0.2-rg` into `main` waits for the owner.

## How to play in the browser

Build and start the server on the host (Go 1.27.5 and Node 26.14.0, or
the development container; `make check-env` says what is missing):

```sh
make build                 # the UI, then bin/archgm with it inside
bin/archgm serve           # prints the address to open
```

Open the address it prints, `http://127.0.0.1:8765/`, in a current
desktop Chrome, Edge, Firefox or Safari (`http://localhost:8765/` works
too). Pick a scenario, read its briefing and start the game: it is
created and joined in one step, its clock at x1. Set alert rules on what
you can see (a box's metric going blank, CPU or memory high, customers
or cash low), then raise the speed; when an alert fires the game drops
to x1 and names the rule. Act on the boxes, acknowledge the alert, play
on. Leave when you must stop, or close the tab (the game stops within
30 seconds), and resume later from the games list; at the end, the
result says whether you won and why. The Terms button opens the
glossary; Projection display enlarges the game screen for a classroom
projector.

A plain `go build ./cmd/archgm` (no Node) gives a server whose page
says the UI is not built; the API and the command-line client work as
in v0.1.

### In the game image

The release ships the Dockerfile, not an image. Its build now has a
stage that builds the UI; the runtime is v0.1's (one static `archgm`,
now with the UI inside):

```sh
docker build -t arch_gm .
docker run --rm -p 127.0.0.1:8765:8765 -v archgm-data:/data arch_gm
```

Then open `http://127.0.0.1:8765/` on the host. On another host port,
give the server its public address, as in v0.1:
`-p 127.0.0.1:9000:8765 -e ARCHGM_PUBLIC_ADDR=127.0.0.1:9000`, then open
`http://127.0.0.1:9000/`. The page at any other address loads and says
it is at the wrong address.

## What v0.2 adds

- **The UI** (Vue 3, TypeScript, Vite; a dark design with a Projection
  display mode), embedded in `archgm` behind the `webui` build tag and
  served at `/` beside `/v1/`, with a strict Content-Security-Policy and
  its other headers (master spec §6). Home (scenarios and games), the
  briefing, the game screen (the map, the rail's Box, Alerts, Costs and
  Customers tabs, the history charts over 1 h to 14 d, the notices
  strip, the speed control with run until), alert rules and the firing
  alert strip, watching a game someone else plays, the result, the
  glossary, reconnection, and every refusal in words.
- **Server additions** (master spec §8, the API grown by addition only):
  `GET /v1/scenarios`; a fuller games listing; a `costs` block in the
  player view; each segment's UTC offset; the join lease, its 30-second
  expiry and `no_such_lease`; the history of the business observables
  (customers, each segment's customers, MRR, cash, unbilled hosting),
  one sample a minute over 14 days; each added field in the JSON
  Schemas. The `localhost` origin is accepted beside the public
  address's, and the UI's files are served at any address (spec D194).
- **Tooling:** the pinned Node toolchain in the development container,
  `make check-env` checking Node and npm, the lockfile's supply-chain
  check (`make check-lockfile`), the browser tests on Chromium and
  Firefox (`make e2e`), the UI's golden streams from the short golden
  set, the game image's UI step in `make image-check` and `make
  whole-game`, and the playtest launcher recording the session's cost
  in `summary.json` (`cost_usd`, master spec §11.5).
- **The opt-in measurements** of master spec §10, beside each other in
  `web/tests/measure/` (M2, M3, M4), kept out of `make e2e`.

## Measured figures

Machine: armenelos, AMD Ryzen 5 PRO 8640HS (12 threads, 11 GiB),
Debian 13, Linux 6.12.117. Go 1.27.5 (linux/amd64, `GOAMD64=v1`), Node
26.14.0, npm 12.2.3, Playwright 1.65.2 with its Chromium 159.0.8154.6
(headless shell, revision 1255) and Firefox 159.0 (revision 1572),
headless at 1440×900. 2026-12-09, 21:18–21:29 UTC, after `make
whole-game` had finished; load average (1 minute) 1.39 at the start,
0.66 at the end. Targets from master spec §10.

| What | Target | Chromium | Firefox |
|---|---|---|---|
| M1. The UI's size in the binary, compressed (the sum of `gzip -9 -c` over `internal/webui/dist`) | ≤ 1 MiB | 109,267 B (JS 100,261, CSS 8,734, HTML 272): 10.4% of 1 MiB | |
| M2. A live stream followed at x10,000 for 5 minutes, the game screen open (`ui-quiet`) | no backlog, never dropped | about 2.95M game seconds; achieved x10,000; lag 29–1,015 game s (about 0.1 s of real time), first minute's mean 515, last minute's 460: not growing; 1 stream opened, none ended, no reconnecting banner; no long task (≥ 50 ms); longest gap between frames 16.8 ms | same: lag 57–1,029 game s, means 526 then 538; 1 stream, none ended, no banner; longest gap between frames 17.5 ms (Firefox has no Long Tasks API) |
| M3. A 14-day one-minute history (20,160 samples) drawn: from the click on 14 d to the frame after the chart's last change, the history read included; 7 runs | < 1 s | median 34.6 ms, slowest 44.6 ms (the read: 11.3 ms) | median 50 ms, slowest 74 ms (the read: 12 ms) |
| M4. The UI's first load from the local server, cold caches (a new browser context each run), to the load event; 5 runs | < 2 s | median 47.3 ms, slowest 48.5 ms (home's heading on screen: 69 ms) | median 63 ms, slowest 66 ms (heading: 92 ms) |

Every other §10 figure is a requirement checked by the tests: the E2E
suite runs on Chromium and Firefox; in both display modes the stage
holds at 1280×720, 1366×768 and 1440×900 (`map.spec.ts`) and the top
bar fits on one line at 1280×720, 1440×900 and 1920×1080
(`speed.spec.ts`); every screen the E2E tests reach passes the axe scan
(axe's default rules) with no serious or critical finding; every string
is in `web/src/messages.ts`. Projection in a lit room is H1 (owner).
For the engine, `make whole-game`'s `archgm bench` on first-server gave
177.8 ns per tick (v0.1: 169.5 ns), 0.645 s for its six weeks.

Wave 2 measured M3 at 36 ms (Chromium) and 42 ms (Firefox) with a
temporary harness, from mount to the path set; the harness kept now
(`web/tests/measure/m3-history.spec.ts`) times the player's path, the
history read included. M4 in wave 1 (27.9 ms and 142 ms) measured a
smaller UI in the development container. Commands, from `web/` after
`make build`, the machine otherwise idle:

```sh
ARCHGM_BIN=../bin/archgm npx playwright test --config tests/measure/playwright.config.ts
# or one of them: … m2-stream | m3-history | m4-first-load
```

## The definition of done (master spec §14)

Run on `v0.2-rg` (cut from `main` at dac4d2d), on armenelos, after the
release gate's fixes listed at the end.

| # | Item | Status | Evidence |
|---|---|---|---|
| 1 | `make build` gives `archgm` with the UI; `serve` prints its address and serves the UI with its headers; a plain `go build`/`go test` without Node serves the "UI not built" page | **met** | `make build` passes; `bin/archgm serve` prints "open http://127.0.0.1:…/ in a browser to play" and serves the page (`harness.spec.ts`: headers, CSP, axe). A plain `go build ./cmd/archgm` prints "(the UI is not built: run make build)" and answers `/` 200 with "arch_gm: UI not built" and the same headers (CSP, `X-Frame-Options: DENY`, `nosniff`, `no-referrer`, COOP, CORP); `go test` runs without the tag (`make test-go`) |
| 2 | A playtest server serves no UI | **met** | `bin/archgm serve --playtest first-server --max-games 1` (UI built in): `/` and `/assets/` answer 404, `{"code":"invalid_request","message":"no route is /"}`, the API is served; `harness.spec.ts` "a playtest server serves no UI, and its API" on both browsers |
| 3 | The server additions behave as §8 says, schemas generated; golden checkpoints identical, result and stream files changed only by the added fields | **met** | `make test` (Go, 23 packages, the API and stream tests); `make generate` then `git diff --exit-code`: clean; short golden set 6/6 (`TestGolden`), `TestGoldenFilesGainOnlyTheAddedFields` passes; the whole-game set re-recorded by replaying its saves (e1cd710): only `result.json` and `stream.ndjson` changed, the saves (the checkpoints) untouched, and the same stripped-fields check, now run on that set too, matches v0.1's files |
| 4 | In the UI a player can do everything §7 lists, and nothing it rules out | **met (automated)** | `make e2e`: 12 spec files on Chromium and Firefox, 155 passed, 7 skipped (browser-independent fixture tests, run on Chromium only), 0 failed; the whole-game UI step played first-server to "Won" in both browsers. A person's first play is G10 |
| 5 | The E2E parity tests pass | **met** | `parity.spec.ts` (3 tests) on both browsers, in the run above |
| 6 | The E2E flow tests on Chromium and Firefox; the unit tests on the golden streams; the type and glossary checks; the axe scan with no serious or critical finding | **met** (CI part open, G9) | the E2E run above (every screen scanned by axe; one flaky scan fixed, 17bd12f); `make test`: 396 web tests in 24 files, the golden streams among them (`game-store.test.ts`); `make lint` (ESLint, Prettier, `vue-tsc`, gofmt, vet, the GOAMD64=v3 refusal); the glossary test (42 tests) |
| 7 | The live performance targets of §10 at x10,000 | **met** | "Measured figures" above: M2, M3, M4 |
| 8 | Every screen built as designed, with its states; the design's acceptance notes hold | **met, by critique** | ux-critic's critique of the built screens against each handoff's States, Focus and Keyboard and Responsive Behavior; its findings fixed (22f185b, 6c707ed; ux D102–D105, spec D194) and D105's code follow-up (ac84c81). H1 and H2 remain (owner) |
| 9 | Dev container, host prerequisites, CI and the game image build and run the UI with the pinned Node; `make check-env` checks Node; the dependency check clean or its findings accepted | **met but CI** (G9) | `make check-env`: "go1.27.5 linux/amd64 GOAMD64=v1, Node v26.14.0, npm 12.2.3, Playwright 1.65.2"; the development container's image builds (`docker build --platform=linux/amd64 -f .devcontainer/Dockerfile .`) and its `tools/check-env.sh` reports the same toolchain, Node v26.14.0; the game image built by `make whole-game` (17 MB) and played to its end in both browsers; G8's check CLEAR with Node 26.14.0's findings accepted by the owner until G13 (spec D183) |
| 10 | v0.1's first scenario played to its end in the UI by a person other than its author | **not done** (G10) | see "Not done" |
| 11 | The lexicon holds every term the UI shows; the glossary matches it | **partly met** | the glossary test passes (every key a lexicon term, the game marks agree); a read of the lexicon against the glossary and every UI string found the glossary's *firing* behind the lexicon's *held* (fixed, 1553797), and lexicon gaps listed below for the spec-writer |
| 12 | A playtest's `summary.json` carries the session's cost, or `null` | **met (tests)** | `TestSessionCost` (record, no figure, none) and `TestSummaryDocument` pass; the next real playtest shows its figure |

**Item 11, the lexicon's gaps** (for the spec-writer; the lexicon is
not edited in this run). Words the UI shows with no lexicon entry:
*subscription* and *subscription revenue*, *billing* and *hosting
charge*, *released* (the held speed's opposite), *bound* (run until's
stop), *instant* (the lexicon's run until says "a chosen date", the UI
offers "A chosen instant" with a time), *no-data spell*, *gauge*, *last
known*, a segment's *local time*, *restart* as an action, *CPU*,
*memory* and *disk* (only *vCPU* has an entry), *server* and *database*
as box kinds, *behind* (achieved below target). The lexicon defines
*recurring expense* twice, differently (lines 168 and 171), and its
*locked action* entry prescribes "More options locked" while *option*
is a word it lists to avoid; the UI also says "this action's options"
and uses *watch* as a verb in the rule form, which the lexicon lists
under *alert rule*'s avoided words. The mark **(engine)** is used but
not in the Marks legend. In the UI's copy (the design's, not changed
here): the empty alert-rules message says the speed drops to x1 "until
you acknowledge it", short of *held*'s three releases.

**Settled** (spec D198): the lexicon now holds these terms and defines
*recurring expense* once; the UI and glossary changes that follow from
it are listed in D198's call (review V22).

## Not done

These items wait on the owner; none was done in this run.

| Item | What it needs | Held by |
|---|---|---|
| G9, CI on GitHub (§14 items 6 and 9, the CI part) | the owner pushes `main`; CI's UI jobs then run on GitHub. The jobs exist in the repository and have not run there in this build | owner |
| G10, a first-time player (§14 item 10) | someone other than the scenario's author plays first-server to its end in the UI, without help, then says why customers left. **Not done:** nobody has played it; there is no account to give | owner |
| G11, the owner's end review | the calls taken under the owner's delegation (below, and [review.md](review.md)), the `(proposed)` design items, the atoms ready for STABLE, the Playwright browsers' watching (G8) | owner |
| G13, the Node security patch | Node stays 26.14.0, treated as affected (HIGH), under the owner's accepted risk (spec D183; accepted until 2026-12-16 at G8). The move to the 26.x patch, once published, is one small change with a dependency check before and after it | owner (then a coding-leader and security-advisor) |
| H1, the projected check | the game screen projected at 1280×720 and 1920×1080 in a lit room, read from about 8 m: the clock, the speed, the gauges, a firing alert and the cash | owner |
| H2, the keyboard and screen-reader pass | every screen by keyboard only, and the map and the alert with Orca on the reference machine. The automated parts hold: every E2E screen passes the axe scan, focus and keyboard paths are tested, and ux-critic's critique read each handoff's Focus and Keyboard sections | the release gate's driver, with the owner |

The design set's freeze as built and the documentalist's sync over the
whole release are the wave driver's, after this run.

## Known limits

From master spec §15, and found while building:

- **Not built yet, by design:** the post-mortem (v1.0); replay viewers
  and observers over a network (online stage); scenario-given map
  positions (v0.7); dots that carry rate and latency (when a sensor
  grants them, v0.6); sound, desktop notifications and alert policies
  (v0.6's bought monitoring); other languages; phone and tablet
  layouts; architecture editing (v0.7).
- **No omniscient view in the UI** for a teacher or an author (open,
  by v1.0's post-mortem at the latest), and **no UI on a playtest
  server**, so a playtest cannot be watched live in the browser.
- **The lease is an identifier, not a credential:** with no accounts,
  any local client can still leave a game, as in v0.1.
- **A tab closed at high speed** lets up to 30 seconds of play pass at
  that speed before the lease expires and the game stops.
- **The achieved speed lingers up to about a second after a speed
  change:** frames carry it at the frame interval, so the readout shows
  the old speed's figure until the next frame. A fix would change the
  API (spec D196).
- **The whole-game UI step is a narrow check:** it asserts "Won" and
  exactly two firings on first-server, with the app server restarted at
  each; it does not judge a game played otherwise.
- **The agent-stats figures in the wave log** (agents, tool calls,
  tokens, cost) mix in other sessions' agents of the same period: read
  them as upper bounds, not as this build's cost.
- **One platform, nothing sealed, first-guess customer defaults:**
  v0.1's limits hold (x86-64 Linux only; whoever runs the game can read
  its scenarios; the customer model's defaults await more playtests).

## Calls taken under the owner's delegation

The owner was unavailable for this run; these calls were taken in the
owner's stead, each recorded in [decisions.md](../../decisions.md) with
its rejected alternatives, and all are open for the owner's end review
(G11):

- **D186:** the wave driver merges each wave into `main` once its gate
  passes, and removes the merged worktrees and branches.
- **D187:** the game screen has four modes only (playing, watching,
  ended, reconnecting).
- **D188:** the game store reads the games listing on each connection,
  and re-reads the state on every firing alert.
- **D189:** wave 3's design calls (ux D92–D100).
- **D190:** wave 3's sync revisions of the atoms accepted.
- **D191:** chunk 17's two STABLE atom revisions approved.
- **D192:** a failed part's Try again is disabled only while a
  connection is on its way (ux D101).
- **D193:** chunk 15's two gaps against the design fixed in the wave;
  the whole-game UI step restarts the app server at both firings.
- **D194:** the accepted origins follow the accepted hosts, and the
  UI's files are served at any address (the guards fix the release
  gate's critique found).
- **D195:** the release gate's design calls, ux D102–D105.
- **D196:** the achieved speed's x1-reads-x2 artefact fixed in the
  server, the API unchanged; the lingering readout accepted as a limit.
- **D197:** `contract_arch_gm` 0.1.1 → 0.1.2 (PATCH) with D194.
- **D198:** the lexicon's gaps settled; four UI strings follow it.

[review.md](review.md) ranks these with the earlier calls of v0.2's
preparation and build (the design calls among them) for that review.

## The whole-game checks

`make whole-game`, the only whole-game run of the build (2026-12-09,
ending by 21:18 UTC, after the golden set's re-record): validate
passed (1 scenario, with v0.1's two warnings: resize is pointless, and
the runway is longer than the game); replay `--verify` passed (2 saves, 42 daily
checkpoints each, to tick 3,628,800); the whole-game golden set passed;
fuzz passed (2 targets, 1 minute each); bench passed (1 scenario); the
game image built (17 MB), served a game to the client, restarted on its
volume and kept it; and its UI step played first-server to "Won" with
exactly two firings, the app server restarted at each, on Chromium
(5.7 min) and Firefox (5.8 min).

## The release gate's commits

On `v0.2-rg`, after `main` at dac4d2d: ux-critic's findings and the
achieved speed's fix, merged in 22f185b (the stage's containment, the
achieved speed, 13c4cba, spec D196; the condition's words; the result's
heads), and the guards fix with the rest in 6c707ed (spec D194,
ecddf15, a19e20f; the game screen without a game; the briefing's soft
wrap); ux D105's code (ac84c81); the glossary's
*firing* (1553797); a flaky axe scan in the notices strip's test
(17bd12f); the whole-game set re-recorded (e1cd710); M3 and M4 kept as
opt-in measurements (1f9919d); these notes.
