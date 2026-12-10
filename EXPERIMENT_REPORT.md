# Experiment report: an unattended run of arch_gm v0.2 and v0.3

The owner handed the project over on 2026-12-09 with one instruction:
finish v0.2 (waves 3 and 4, then the release gate's automated items), then
specify and build v0.3, with the usual team and process, without asking
anything. Every call the owner would have been asked about was taken by
the wave driver (the top-level session) on the recommended option and
recorded in `specs/decisions.md` as a delegated call, open for the
owner's end review. Nothing was pushed to GitHub.

## Stage 1: v0.2 finished

### What was built

v0.2 is the browser UI. Waves 1 and 2 were done before this run; this run
drove waves 3 and 4 and the release gate, all merged into `main` by the
driver (spec D186):

- **Wave 3** (merge d642130): the game screen's frame, top bar, clock,
  speed control and modes (chunk 11); the map drawn from the
  architecture, with gauges, decorative dots and the notices strip (12);
  box details, history and the listing's actions with the resize
  confirmation (13); the Costs and Customers tabs (14). Plus follow-ups
  on home's games message, the clock at wide screens, the Box tab's
  refusal focus, and a liveness fix found by the wave sync.
- **Wave 4** (merge dac4d2d): alert rules and firing alerts, with the
  condition composer, the alert strip, the title count and the held
  speed (15); the result screen and a game's end (16); the game image
  with the UI and the whole-game UI step, played by a browser on the
  image to the end of the first scenario (17). Plus one rule for every
  failed part's "Try again" (ux D101), and gaps against the design that
  chunk 15 left.
- **Release gate** (merge 108fb81): a ux-critic critique of the built
  screens, with every serious finding fixed: the map ran under the rail
  in Projection mode below 1920 px (critical), and the design's "Wrong
  address" page could not be reached in a real browser (fixed by spec
  D194 to the HTTP guards, which an independent reviewer passed). Also:
  a game that doesn't exist no longer draws a fake game; the achieved
  speed's x1/x2 flicker came from a measurement artefact in the server,
  now fixed; the lexicon gained 18 terms the UI shows (D198); the design
  set frozen as built; the whole-game golden set re-recorded (checkpoints
  identical); release notes in `specs/versions/v0.2/release-notes.md`.

Figures on the reference machine (armenelos, Ryzen 5 PRO 8640HS;
Chromium 159, Firefox 159): the UI bundle 109,267 B gzip (10.4% of the
1 MiB budget); five minutes at x10,000 with no frame backlog and no
dropped stream; a 14-day history drawn in 35 ms (Chromium) and 50 ms
(Firefox); first load in 47 ms and 63 ms. `make e2e`: 155 passed on both
browsers; `make whole-game` passed every step, the UI step to "Won" on
both browsers.

### What was skipped (the owner's, by instruction)

| Item | Why it waits |
|---|---|
| G9, CI on GitHub | nothing pushed; the new `e2e` and whole-game workflow steps have never run on CI |
| G10, a first-time player (MS §14 item 10) | needs a person |
| G11, the owner's end review | every delegated call below, the STABLE promotions of 76 atoms with the contract's MINOR bump, one STABLE wording fix |
| G13, the Node security patch | Node stays 26.14.0 under the owner's accepted risk (D183), which runs to 2026-12-16 |
| H1, the projected check | by hand, in a lit room |
| H2, keyboard and screen reader by hand | by hand, with Orca |

v0.2 is therefore built and merged, not released, and not tagged.

### Open problems

- **The intent record waits on the owner.** 76 of 79 non-STABLE atoms are
  aligned and tested, ready for STABLE, but promoting them is the owner's
  call and brings `contract_arch_gm` to 0.2.0. The documentalist refused
  to force a one-word fix ("More actions locked") into a STABLE business
  atom on the driver's word, and that refusal was right: delegation
  reached the driver, not the guard. Four STABLE atoms were revised under
  the delegation and await ratification: `rule_whole_game_checks_by_hand`,
  `specification_game_image`, `rule_host_and_origin_checked` and
  `module_live_driver`.
- **Cost figures are unreliable.** `agent-stats` counts agents of other
  sessions on this machine that use the same project paths and task names
  (it showed a "v0.3 master spec" agent this run never started). The
  wave log's figures are an upper bound, marked so.
- **Known limits added in v0.2:** the achieved speed lags up to a second
  after a speed change (fixing it changes the API, D196); the whole-game
  UI step asserts "Won" and exactly two firings on first-server, so it
  moves with that scenario.
- **Small leftovers:** `rule_state_carries_scenario_text` has no test of
  its expectation; atd scans neither the Dockerfile nor shell scripts;
  three plan lint warnings (chunks citing `ui_common.css` without a
  section); the map's "then scroll" branch is untested (no UI scenario
  is wide enough).
- **A latent build break was found and fixed:** the game image had not
  built since wave 1 (its Go stage ran `make build`, which now needs
  Node). It only showed when chunk 17 rebuilt the image.
- **A latent script break was found and fixed:** `tools/whole-game.sh`
  did not parse; the wave gate didn't run it, the wave sync's read did.

### Calls taken on the owner's behalf

All are in `specs/decisions.md` and the review register
(`specs/versions/v0.2/review.md`), and the design calls in
`ui_ux/decisions.md`, each marked as delegated.

| Decision | The call |
|---|---|
| D186 | The driver merges each wave, and the release branch, into `main` once its gate passes, and removes merged worktrees and branches. |
| D187 | The game screen has four modes; waiting, game left, unreachable and loading fold into watching or reconnecting. |
| D188 | The game store reads the games listing for the live status and re-reads the state on a firing alert, rather than a server addition. |
| D189, D195 | Design calls ux D92–D100 (wave 3) and D102–D105 (release gate): home's games message, a taller top bar at wide screens, map node markup for accessibility, a refused action's focus, segment focus by click or keys, a chart's figcaption, the bare frame without a game, briefing soft wraps, "last known" labels, table heads. |
| D190 | Wave 3's sync drifts: atoms revised to match the code, except the rail tabs' own liveness rule, where the code was fixed. |
| D191 | Two STABLE atoms revised for chunk 17 without holding it for sign-off. |
| D192 | One rule for "Try again" (ux D101): disabled only while a connection is on its way. |
| D193 | Chunk 15's gaps fixed in the wave; the whole-game UI step restarts at both firings. |
| D194 | The HTTP guards accept the `localhost` origin, and the UI's static files are served at any address, so the "Wrong address" page can be reached (reviewer OKAY). |
| D196 | The achieved speed's measurement fixed in the server; its lag after a change accepted as a known limit. |
| D197 | The contract's PATCH bump to 0.1.2 for D194. |
| D198 | The lexicon's gaps: 18 terms, "More actions locked", "gap" for a no-data spell, "watch" allowed as a verb. |
| D199 | v0.2's closed records archived as `specs/archive/v0.2-built/` while the owner's items stay live. |
| ux D106–D108 | The design frozen as built; `(proposed)` marks removed; D198's words in the design. |

## Stage 2: v0.3, customers and business in depth

### What was built

spec-writer wrote v0.3's master spec and build plan from the roadmap's
section, and ux-writer its design set, each under the delegation (every
open question defaulted and logged); an independent reviewer passed the
plan (G1) and ux-critic validated the design (G3). Six waves and a
release gate followed, each merged into `main` by the driver:

- **Wave 1** (21e6046): the day boundaries, day-level cash, the ledger's
  new entry kinds, call classes in the flow, the scenario format's
  additions.
- **Wave 2** (c6e3376): several segments (up to 8) and journeys (up to
  6 each), the new customer models (`peak_end`, `remembered_hazard`,
  `bass`), background events, the validator per segment.
- **Wave 3** (d10df0f): contract accounts and their renewal draw,
  invoices and receivables, the next 30 days, signals (support tickets
  and social mentions, reported late), marketing pushes, objectives
  with an instant or a period.
- **Wave 4** (72ab6dc): offers (an event with terms, a deadline and
  effects; accepting or declining; the drop to x1 and the wait's
  `offer` reason), the validator's accept runs and parallel runs, the
  view, API and stream fields.
- **Wave 5** (59be526): the UI for all of it: an Offers tab, several
  segments on the map, the customers and cash panel with accounts,
  receivables and the next 30 days, the briefing, objectives, result
  and alert-rule form.
- **Wave 6** (a9c08e6): six new golden cases; the reference scenario
  and the performance budget; the skills and generated references;
  three new scenarios written by the game master and playtested blind
  (`two-time-zones`, `launch-week`, `big-deal`, each won in game 1, at
  USD 0.74, 0.57 and 0.86).
- **Release gate** (fb49e5c): engine 0.3.0 (formats stay at 1); the
  whole-game set re-recorded, `first-server` gaining only v0.3's fields;
  `make whole-game` passed, the image playing `first-server` to "Won" in
  Chromium and Firefox; the design set frozen in `ui_ux/versions/v0.3/`;
  the spec archived as `v0.3-built` (partial); release notes with the
  G10 calibration record.

Figures on armenelos (AMD Ryzen 5 PRO 8640HS, Go 1.27.5), 2026-12-10:

| Measure | Budget | Result |
|---|---|---|
| M1, `first-server` per tick | 2 µs | 218.7 ns, 0 allocations |
| M2, `v03-reference` per tick | 5 µs | 1,241.5 ns (eight weeks in 6.0 s; validation 22.9 s against 3 min) |
| M3, the UI, gzip -9 | 1 MiB | 125,895 B (12.0%) |
| M4, the stream at x10,000 for 5 min | no backlog, never dropped | held; longest frame gap 16.8 ms (Chromium), 17.3 ms (Firefox) |

Tests at the gate: Go 1,108 in 24 packages; web 517; e2e 169 passed and
7 skipped on Chromium and Firefox; 12 golden cases and 5 whole-game
cases. H1, the keyboard-only pass of v0.3's new screens, passed on every
screen in both browsers (a scripted pass, kept as an opt-in check).

### What was skipped (the owner's)

| Item | Why it waits |
|---|---|
| G6, the end review of v0.3's delegated calls | spec V1–V50 and B1–B3, ux D110–D143, the plan's calls |
| G7, the review of v0.3's specimens | `ui_ux/specimens/`; the "not yet known" state (ux D137) is new |
| G8, v0.2's owner items | stage 1's table above, unchanged |
| G9, CI on GitHub | nothing pushed |
| H2, the projected check of v0.3's figures | by hand |
| G11, the intent record | 41 STABLE business revisions proposed (21 on the contract's surface, all inside one PATCH, 0.1.2 → 0.1.3) and 30 STABLE architecture atoms revised under the delegation, kept STABLE for ratification; listed in the wave log's release gate entry |

v0.3 is built and merged, not released, and not tagged.

### Open problems

- **Teaching value, two scenarios.** In `two-time-zones` the crash shows
  first as a "no data" alert on the server, ten minutes before the
  tickets the brief meant as the only signal. In `launch-week` a player
  who resizes at once never feels the flash crowd. Both are viable; is
  the lesson there? The game master's or the owner's call.
- **Calibration (G10, the driver's reading).** Self-serve losses look
  plausible. A contract outage costs nothing in the game and is felt
  only at the renewal draw (0.895 after a 2-minute restart, 0.328 idle);
  word of mouth at the defaults brings 4–6 sign-ups in six weeks. No
  default was changed.
- **Open questions:** O22 (the reference scenario avoids the richest
  models because the fuzz test reads every valid fixture against a
  cut-down registry), O23 (whether the player's size catalogue hides
  sizes no box may ever use, beyond offer-locked ones), and O6, O7,
  O12, O13, O21 carried over.
- **The whole-game set is outside the wave gates** (by hand only, by
  rule). It failed in check mode from wave 4 to the release gate
  without anyone seeing it; the cause was added fields only, but a
  changed figure would have gone unseen just as long.
- **A Contract guarantee was broken and restored inside wave 6.** A
  follow-up I briefed made `archgm game state` send extra requests to
  print signals, against `req_player_cli` (one request per command); the
  sync caught it and the follow-up was reversed (713d38c). A brief that
  adds output to a player command should check that atom first.
- **ISS-001** (Firefox 159 crashes under Playwright's label engine) is
  still open; two tests read the page another way to avoid it.
- **Leftovers:** `flow.Minute` has no caller outside its tests; six
  atoms flagged bloated and not split; the reference benchmark
  allocates 7 times per tick (no budget for it); `atd update
  --spec-link` writes a `.vue` tag outside the script block.
- **Cost figures** (`agent-stats --release v0.3`) still count by wave
  number across releases and sessions: wave 1 shows $168.40 because it
  includes v0.2's wave 1. Waves 2–6 read $37.50, $49.56, $53.94, $58.79
  and $38.62 at API prices, upper bounds.

### Calls taken on the owner's behalf

All in `specs/decisions.md` (D200–D259) and the review register
(`specs/versions/v0.3/review.md`, V1–V50, B1–B3), and the design calls in
`ui_ux/decisions.md` (D110–D143), each marked delegated. The main ones:

| Decision | The call |
|---|---|
| D200–D222 | v0.3's scope and mechanics, from the roadmap: everything an addition (formats stay 1); several segments and journeys; `peak_end`, `remembered_hazard`, `bass`; contract accounts; signals; offers; pushes; background events; objective periods; cash at realistic times; the validator per segment; the budget; three scenarios; O5 closed with v0.1's defaults kept; an offer drops the speed to x1 once. |
| D223–D232 | The spec's vague points settled at ingestion; the UI's fields; v0.1's names kept; the engine reports 0.3.0 only at the release gate; the plan approved. |
| D233–D250 | Wave rulings: chunk owners' unnamed choices confirmed; preflight gaps; the sync drifts settled (the code right in each case, the atoms revised); alerts judged at minute ends (judging at every cash movement left to the owner, D246). |
| D251–D254 | Wave 5: the UI's notices, the added-objective sentence, display arithmetic on server instants counted as presentation, tick 0's notices applied at creation. |
| D255–D257 | Wave 6: the playtester answers offers; tuning notes by billing model; the reference scenario accepted as built (O22); ISS-003's text wording; offer-locked sizes hidden (O23). |
| D258–D259 | The release gate's calls (playtest records keep engine 0.1.0; M4 on the reference scenario; H1 scripted; G10 the driver's reading) and the archive. |
| ux D110–D143 | The design set's open questions defaulted; the "not yet known" state for a signal no report has reached; the clock's "+n" name with its tip hidden from screen readers; the rule form's now line with its unit. |
| driver | Merged every wave and the release branch (D186, as in stage 1); dispatched chunk 8 while 10 and 11 ran (κ overrun, logged); restored `req_player_cli` rather than bump the contract to 0.2.0. |
