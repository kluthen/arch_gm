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
