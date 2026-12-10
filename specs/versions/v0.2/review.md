# v0.2 — owner review register

Status: for the owner, 2026-12-08; design calls approved by the owner
the same day (spec D132). Opened during the delegated
preparation of v0.2; items are added as the preparation goes on (the
spec, the UI/UX design set, the dependency check, the build plan).

You delegated v0.2's preparation ("decide on best judgement, proceed,
keep a register"), with one ruling: the style direction is **A, Control
Room**. This page lists every call made in your stead, ranked by how
much it matters and how costly it is to undo once code exists; then
where the spec departs from `docs/`, recommendations, the questions
still open, and what v0.2 asks of v0.1.

**Your rulings so far** (spec D132, 2026-12-08): the design calls X1–X15
(§1c) are **approved**, after your review of the component specimens;
and **v0.2 starts only once v0.1 is concluded** (plan gate G4). The
spec calls (§1, V1–V21) and the plan calls (§1b, B1–B16) remain open for
your review. V17, V18, B7 and B8 were added at wave 1's start
(2026-12-09), once v0.1's shipped code had been read (plan G5). B11–B13
and the design calls X16 were added during wave 3, made by the wave
driver while you were unavailable (spec D186–D189); X16 is open, unlike
X1–X15. B14–B15 were added at wave 4's start, the same way (spec
D190–D191), and B16 and the design call X17 during wave 4 (spec
D192–D193). V19–V21 and the design call X18 were added at the release
gate, the same way (spec D194–D197), and V22 (spec D198).

**Your ruling on Node** (spec D183, 2026-12-09): v0.2 builds on Node
26.14.0 until the 2026-12-09 security release's 26.x patch is
published, the risk accepted; then it moves to the patch in one small
change before the release gate (plan G13). Node 26.14.0 and npm 12.2.3
are installed user-local on `armenelos` (`~/.local/opt`), not host-wide.

**How to answer.** For each item: *agree*, *change to …*, or *discuss*.
Silence on an item is read as agreement once v0.2's build starts. Each
item names its decision (`spec D#` in [../../decisions.md](../../decisions.md),
`ux D#` in [../../../ui_ux/decisions.md](../../../ui_ux/decisions.md))
and the document that states it.

**Reversal cost** — *low*: a parameter or a paragraph; *medium*: a
module or a screen reworked, tests regenerated; *high*: pervasive in the
code, expensive after the first build waves.

## 1. Judgment calls, ranked

| # | Call | Reversal | Ref |
|---|---|---|---|
| V2 | Closing the browser leaves the game, through a lease held by the UI's stream; 30 s grace | medium | spec D85, MS §7.5, §8 |
| V4 | `archgm serve` serves the UI, embedded behind a build tag; a strict CSP and a framing ban; no UI on a playtest server; development through a rewriting proxy, no allowed-origins list | medium | spec D87, MS §6 |
| V8 | The UI holds no rule: figures come from the server (hence a `costs` block in the view), API types generated from `schema/`, journals re-read on every connection | medium | spec D90, MS §7.8, §8, §13 |
| V5 | Server additions: a scenarios listing, a fuller games listing, a `costs` block, business-figure history; all additive, `api` stays 1 | low | spec D88, MS §8 |
| V6 | Each segment's UTC offset joins the player view, and the clock shows the customers' local time | low | spec D88, MS §7.3, §8 |
| V7 | A game another client plays opens read-only ("watching"); no take-over | low | spec D89, MS §7.6 |
| V3 | A firing alert is shown everywhere on screen and counted in the tab title; no sound, no desktop notification | low | spec D86, MS §7.4 |
| V9 | The map lays itself out along the journey; no positions in the scenario until v0.7 | low now, medium at v0.7 | spec D91, MS §9.1 |
| V10 | Desktop browsers from 1280×720; WCAG 2.2 AA; English with one message file; projection legibility; x10,000 followed live | low | spec D92, MS §10 |
| V11 | Every on-screen game term defined one action away, from a glossary checked against the lexicon | low | spec D93, MS §9.2 |
| V12 | Personas settled v2: contexts of use made concrete (U1's laptop and class, U2's projector), phones and tablets a non-target | low now | spec D94, personas.md |
| V1 | v0.2's scope: the UI for v0.1's game and only the server additions it needs | low | spec D84, MS §2 |
| V13 | The UI's stack: Node 26 LTS, npm 12 (not pnpm), TypeScript 6 (not 7), Vue the only runtime dependency, charts in hand-written SVG (no chart library) | low now, medium once built | spec D95, MS §11.2 |
| V15 | The fields the UI needs from the documents (frames' `samples` and `nodata_minutes`, per-segment counts, scenario text in the state, actions in progress, journals' exclusive `since`…), settled from the design's questions; a game being played stays deletable through the API | low | spec D104, MS §8 item 8 |
| V14 | Supply-chain and page-security rules: no install scripts, a 7-day minimum release age, a lockfile check, a CSP with no `unsafe-*`, no `v-html`, no static inline styles, tests that fail on a CSP violation | low | spec D95, MS §6, §11.2, §12 |
| V16 | **Notices worded by the UI:** each notice carries its fields (the engine already records them) beside the English sentence; the UI words it like the rest of the screen ("$490.00", the box's label, the clock's time), the sentence kept for the command line, the agents and unknown kinds. Creating a game gains two refusal codes, `no_such_scenario` and `invalid_scenario`. Both asked of v0.1's server chunks, not yet built (O11 (f)) | low | spec D133, MS §7.3, §8 item 8 |
| V17 | **v0.2 renames nothing v0.1 ships** (read against its code at G5): a notice keeps `text` and its `fields` list, the speed reason stays `alert`, journals' `since` stays inclusive (entries gain `n`), and v0.1's refusal codes stay (`invalid_params` for a bad run-until instant, a malformed rule id and an unknown scenario; `internal_error` for a scenario that does not load); an `until` past the end is accepted. So `api` stays 1 and `contract_arch_gm` only grows. Takes back V16's two create codes. *If you prefer the new names, the contract goes to 0.2.0 and the command line, agents and skills change with it.* | medium | spec D177, MS §8, plan G12 |
| V18 | **No `company` in v0.2:** the scenario format has no such field; the briefing names the company; home and the briefing show title and dates | low | spec D178, MS §8, plan G12 |
| V19 | **Release gate, made under your delegation while you were unavailable** (open for review): the server accepts the `localhost` origin beside the public address's, as it already accepted `localhost` as a Host, and serves the UI's files (`GET`/`HEAD` outside `/v1/`, not on a playtest server) at any address. So the UI opened at `http://localhost:<port>/` works (it was a blank page: its scripts were refused), and opened at any other address it shows its Wrong address page (it was the server's raw JSON refusal). Every API request keeps v0.1's checks; the files are public and read-only. Exempting the files from the Origin check only, a server-written Wrong address page, and a redirect to the public address rejected | low | spec D194, MS §6, §12 |
| V20 | **The achieved speed, made under your delegation while you were unavailable** (open for review): x1 read x2 (a measuring artefact); fixed in the server, the API unchanged. Achieved may linger up to about a second after a speed change (frames carry it at the frame interval): accepted as a known limit of v0.2. Adding achieved to the speed-change message (an API change) and a UI rule hiding it until the first frame at the new target (a rule in the UI) rejected | low | spec D196, `internal/live/pacing.go` |
| V21 | **The contract's version, made under your delegation while you were unavailable** (open for review): `contract_arch_gm` 0.1.1 → 0.1.2 (PATCH) with V19's guard revision, which only widens (v0.1 already refused a multi-valued Origin). A MINOR bump to 0.2.0 rejected (nothing breaks). §4's question on the contract after v0.2 stays open | low | spec D197, atom `contract_arch_gm` |
| V22 | **The lexicon's gaps, made under your delegation while you were unavailable** (open for review): the words the UI shows with no entry added (subscription, subscription revenue, billing, hosting charge, released, bound, instant, behind, gap, gauge, last known, a segment's local time, restart, CPU, memory, disk, server, database); *run until* stops at "a chosen instant", as the UI offers; *recurring expense* defined once. Four UI strings follow the lexicon: "More actions locked" (was "More options locked": *option* is a word the lexicon avoids), "this action's parameters" (was "options"), "earlier gaps" (was "earlier no-data spells": *gap* is the trade's word), and the empty alert-rules text names all three ways a hold ends. *Watch* as the rule form's verb kept; "Metric" in its place rejected (customers and cash are business figures, not metrics) | low | spec D198, `docs/lexicon.md` |

### V19. The guards and the UI's files (spec D194)

- **The problem** (ux-critic at the release gate): the design's Wrong
  address page could not be reached. At `http://localhost:<port>/` the
  page loaded but its script and stylesheet, fetched with an `Origin`
  of `http://localhost:<port>`, were refused: a blank page. At any other
  name the browser showed the server's raw refusal.
- **Options.** (a) Serve the UI's files without the Origin check only.
  (b) Accept the `localhost` origin, and serve the UI's files without
  either check. (c) A Wrong address page written by the server. (d) A
  redirect to the public address.
- **Choice: (b).** (a) leaves the raw refusal at another name, and at
  `localhost` lets the reads through (a same-origin read sends no
  `Origin`) but refuses the first write, mid-game, at an address the
  server accepts. (c) is a second copy of the designed page. (d) may
  send the browser to an address it cannot reach. Nothing is weakened:
  the files are public and change nothing, every API request keeps the
  checks, and only the machine itself can serve a `localhost` page.
- **Undo cost: low** (a guard's order in one file, two tests).

### V2. Closing the browser leaves the game (spec D85)

- **Options.** (a) Nothing: the game runs until its end when the tab
  closes (v0.1's rule, no timeout). (b) The UI sends `leave` when the
  page closes. (c) The server leaves a game once its last stream
  subscriber has gone. (d) A lease: the UI joins with one, its stream
  holds it, the server leaves the game 30 s after the last holding
  stream closed.
- **Choice: (d).** (a) loses a student's game to a closed lid or a
  crashed tab; (b) is lost exactly when it matters (a crash, a killed
  tab); (c) lets a watching tab keep alive a game nobody plays. (d)
  survives a reload, ties the game to the one tab that plays it, and
  leaves the command line's behaviour as v0.1 settled it.
- **Accepted cost:** a tab closed at x10,000 lets about 3.5 game days
  pass before the game stops. Dropping to x1 when the stream closes was
  rejected: a speed change nobody asked for.
- **Undo cost: medium** once built (the server's live driver, the
  stream, the UI's join).

### V4. The server serves the UI (spec D87)

- **Options.** (a) A separate static server, with an allowed-origins
  list in `archgm serve`. (b) The UI embedded in `archgm`, behind a build
  tag so the Go build never needs Node. (c) Embedded unconditionally,
  with the built files committed.
- **Choice: (b).** Same origin, so v0.1's guards hold unchanged; one
  binary and one command, in the game image too. (c) commits build
  output and makes every UI change a binary diff. A framing ban is added
  because the `Origin` check does not stop clickjacking.
- **Undo cost: medium.**

### V8. The UI holds no rule (spec D90)

- The v0.1 extension points already forbid rules in a client; the call
  here is what that costs: a `costs` block in the view (so the UI never
  adds prices up), generated types, and journals re-read on reconnect
  rather than trusting the stream's resumption.
- **Undo cost: medium** (loosening it later is easy; tightening it after
  the UI has grown rules is not).

### V16. Notices worded by the UI (spec D133)

- **The problem** (ux Q18): v0.1's notices read "Billing: revenue
  490.00 …", "Restart of app-1 …", "objective_failed:1", while every
  other figure on screen is formatted; and nothing said how creating a
  game is refused.
- **Options.** (a) Show the sentence as sent. (b) The engine writes
  display-ready text. (c) Notices carry structured fields; the UI words
  them from its message file. (d) The UI parses the sentence.
- **Choice: (c).** The engine already keeps each notice's fields in
  canonical form; only the wire form is missing, and v0.1 has not built
  it yet. (b) would put currency, labels and local time in the engine
  and force one sentence on the terminal, the agents and the screen;
  (d) breaks on the first rewording. The sentence stays, unchanged, for
  the command line, the agents, and a kind the UI does not know.
- **Undo cost: low** (a message file in the UI, a field in the schema).

### V6. Customers' local time on screen (spec D88)

- The customers' active hours are local, and the clock is UTC; without
  the offset a student cannot tell whether 14:00 UTC is business hours.
  The offset is something a business owner knows; the activity tables
  stay hidden. It adds one field to the player view, which the
  playtester then sees too.
- **Discuss if** you want the player to work it out from the briefing.

### V7. Watching (spec D89)

- Needed anyway for a second tab, or a game joined from the command line.
  It serves U2.G3 a little: a teacher can show a game an agent or a
  terminal is playing. No take-over: with no accounts, one client could
  silently push another out.

## 1b. Build plan calls

| # | Call | Reversal | Ref |
|---|---|---|---|
| B1 | **The plan's shape:** 17 chunks in 4 waves: the server additions and the toolchain first (wave 1), the data layer, shell, harness and components (wave 2), the game screen (wave 3), alerts, the end, the image and the whole-game step (wave 4); κ = 1 | low (plan) | [build-plan.md](build-plan.md) |
| B2 | **v0.2's first wave waits for v0.1's release** (G4), and the dependency preflight is re-run then (G3), since the pins will be months old. *The wait is now your ruling (spec D132); the re-run is still the plan's call.* | low | plan G3, G4 |
| B3 | **A first-time player's game is a release gate** (G10): someone other than its author plays v0.1's first scenario to its end in the UI and says why customers left. You arrange it. | low | MS §14 item 10, plan G10 |
| B4 | **The whole-game checks gain a browser run of the first scenario on the game image**, at the release gate only | low | plan chunk 17 |
| B6 | **v0.2's added fields and the golden replays:** checkpoints stay identical; the expected result and stream files may gain only the added fields, re-recorded with a test that they are otherwise equal; a presentation change, not a model change, so no reference solution is re-recorded | low | spec D105, MS §5 |
| B5 | **No data preflight:** no data register exists, and v0.2 stores no user data | low | plan, Read first |
| B7 | **The launcher's cost record is a wave-1 chunk** (chunk 18), not moved to a later version: Claude Code's `total_cost_usd` into `summary.json`, `null` when absent; Go only. Closes O18 | low | spec D179, MS §11.5, plan chunk 18 |
| B8 | **Five UI pins stepped back** to versions past the 7-day release age at G3's re-run (vue 3.5.46, vite 8.4.1, vue-tsc 3.3.14, typescript-eslint 8.74.0, prettier 3.10.1); none was a security fix. The wave driver's call on security-advisor's advice | low | spec D181, plan G3 |
| B9 | **The lockfile check's install-script exemption list, and scoped overrides** (chunk 1): `fsevents` 2.3.3, `vite`'s optional macOS dependency, exempted by exact name, version and `sha512` integrity, the check failing if it stops being `optional` or its `os` stops excluding linux; a platform-wide exemption and an `overrides` stub rejected. Two scoped overrides (`glob` 14.0.7 under `js-beautify`, `minimatch` 11.0.10 under `editorconfig`) clear four medium, dev-only findings; overrides are allowed when a dependency check names them. The wave driver's call on security-advisor's vetting | low (a list entry, two lines of `package.json`) | spec D184, MS §11.2, plan G3 |
| B10 | **The E2E fixture's interface is written in the plan, not the intent record** (test tooling stays out of ATD by your rule), and the UI test scenarios live under their own root `testdata/scenarios/ui/` (four of them; `ui-quiet` has `more_locked` false, `ui-locked` true), so a server pointed at `testdata/scenarios` never lists the validator's test folders | low (test layout) | spec D185, plan chunk 8 |
| B11 | **The wave driver merges each wave into `main` once its gate passes** and removes the merged worktrees and branches (your standing instruction for this run; until wave 2 you merged and removed). You still push `main` | low (process) | spec D186, plan Workflow deltas |
| B12 | **The game screen keeps four modes** (playing, watching, ended, reconnecting): the design's other cases (waiting, game left, unreachable, loading) fold into watching or reconnecting; more mode values rejected | low | spec D187, plan chunk 11 (W3-a) |
| B13 | **The UI's game store reads the games listing on each connection** for the live status ("stopped" is in no state document) **and re-reads the state on every firing alert** (a hold at x1 sends no speed message); a server addition rejected, the API stays as v0.1 ships it | low (one extra read per connection and per alert) | spec D188, plan chunk 11, atom `entity_ui_game_store` |
| B14 | **Wave 3's sync revisions accepted:** `ui_game_screen_regions` (GameView's full role, `GameBanners.vue`, the Customers request's activation) and `specification_ui_connection_reads` (the added re-reads) revised to match the code; the rail tabs' liveness fixed in code to read `screen.live` (the atom wins); `specification_game_screen_modes` gains the ended game's exception for charts. Changing the code to GameView's narrower role rejected | low (records follow the code) | spec D190, `docs/` atoms |
| B15 | **Chunk 17's two STABLE atom revisions approved without your sign-off:** `rule_whole_game_checks_by_hand` gains the UI step (the first scenario to its end in the browser on the image, Chromium and Firefox); `specification_game_image` gains the pinned `node` `web` stage, the webui-tagged build, its size figure, `.dockerignore`'s web entries and `image-check` running the UI step. Holding chunk 17 for you rejected | low (both follow MS §11.4 and §12) | spec D191, plan chunk 17 |
| B16 | **Chunk 15's two gaps against the design fixed in the wave, not recorded as design changes:** "Not sent" on a lost Acknowledge in the alert strip, the held explanation and the resize dialog; attention on "+n more firing" rows. **The whole-game UI step restarts the app server at both firings** (night-crash recovers by itself, but the player cannot see it); asserting recovery without a restart rejected | low (a test step, design followed) | spec D193, wave 4 |

## 1c. Design calls (ux-writer), ranked

Made by ux-writer in your stead and validated by ux-critic (ALIGNED,
third round). Each is a `ux D#` in `ui_ux/decisions.md`. **Approved by
you on 2026-12-08** (spec D132), after your review of the component
specimens (`ui_ux/specimens/`, b2e2ecf): "no obvious defect as is …
for v0.2 it lays the groundwork quite well"; the display will evolve
with the game.

| # | Call | Reversal | Ref |
|---|---|---|---|
| X1 | **The projection answer stays dark:** a "Projection" display mode (larger type and strokes, no tertiary grey, edges instead of near-black steps), toggled from the top bar and remembered per browser; the light "day shift" theme kept only as a fallback | medium | ux D2 |
| X2 | **The game screen's layout:** top bar, banners, alert strip; the map over a fixed notices strip on the left; on the right a rail of fixed figures (customers, MRR, cash with its overdraft, monthly cost), the objectives, then tabs Box / Costs / Customers / Alerts; everything essential above the fold at 1280×720 | high | ux D4 |
| X3 | Alerts and notices never look alike: a firing alert is a solid amber "▲ ALERT" row under the top bar with Acknowledge; a notice is an outlined chip in the notices strip | medium | ux D7, D25 |
| X4 | Gauges are neutral: no threshold colour the player did not set; amber only while the player's own rule on it fires; the min–max range as a whisker | low | ux D5 |
| X5 | Decorative dots: neutral, fixed tempo, moving only while the game runs; every line tagged "⊘ not monitored"; a "Moving dots" toggle that cannot override the system's reduced motion | low | ux D6, D41, D45 |
| X6 | The speed control: held options focusable and explained, each holding alert with Acknowledge; achieved speed marked "behind" under 90% of the target for 2 s (a display rule); a reason line after each drop to x1, bound reached and hold ended | low | ux D8, D27, D42 |
| X7 | Resize asks for confirmation (current and chosen size side by side, opens on Cancel); restart does not (it is the incident response) | low | ux D9 |
| X8 | **The rail opens on the Alerts tab while the game has no alert rule,** otherwise on Customers: a nudge towards the lesson. *Discuss if you read it as hinting.* | low | ux D30 |
| X9 | "Leave game" has no confirmation; navigating away from a game this tab plays leaves it first | low | ux D12 |
| X10 | Starting and reopening: a refused join deletes the new game (unless another client joined it); "Return to the game" for a game this tab still holds; the result replaces the game screen in the history | low | ux D33 |
| X11 | A box's cost share written as two server figures, "$15.00 of $80.00 a month", with a bar, no percentage | low | ux D10 |
| X12 | Overlays (briefing, glossary) are non-modal drawers that never cover the alert strip | low | ux D11, D36, D44 |
| X13 | Connection timings: stalled after 5 s without a message; retries at 0, 1, 2, 4, 8 s then every 10 s; leave waits 3 s at most. **A duplicated browser tab copies the lease and both tabs play:** accepted | low | ux D16, D35 |
| X14 | The top bar folds at 1280 (the title opens the briefing; "Terms" and "Projection" in a "View" menu); "Leave game" always visible | low | ux D28 |
| X15 | Smaller calls: no web font, no single-key shortcuts, the home page refreshing every 5 s, chart ranges 1 h / 6 h / 24 h / 14 d, no pan or zoom on the map, breakpoints, games-list order | low | ux D14–D24, D31, D32, D34, D37–D40 |
| X16 | **Wave 3's design calls, made under your delegation while you were unavailable** (open for review): home's games message; a taller top bar at wide; the state re-read recorded; a map node's words beside its button; a refusal whose control has left, and where focus goes; a map segment's focus (a click moves it to the heading, keys stay on the map); a chart's head is its figcaption | low | ux D92–D95, D97–D100; spec D189 |
| X17 | **Wave 4's design call, made under your delegation while you were unavailable** (open for review): a failed part's Try again on the game screen is disabled, with a hint naming the reason, only while a connection is on its way (connecting, reconnecting, unreachable); enabled and reading once in Game left and Ended, charts included; the opening read enabled. Disabling it whenever not live rejected (it strands a failed part of an ended game under review until a reload) | low | ux D101; spec D192 |
| X18 | **The release gate's design calls, made under your delegation while you were unavailable** (open for review): no rail, strip or banners without a game (D102); a briefing's single line break is a soft wrap (D103); " · last known" kept on each stat (D104); a number column's head right-aligned, the stage one shrinkable column (D105) | low | ux D102–D105; spec D195 |

## 2. Where the spec departs from `docs/`

| `docs/` says | The spec says | Why |
|---|---|---|
| Roadmap v0.2: "live stream for observers later" | Watching, local and read-only, is in v0.2 | The UI needs a read-only state anyway (a second tab, a command-line game); remote observers stay at the online stage |
| Roadmap v0.2: "Dots follow rate and latency where monitored" | Every line's dots are decorative in v0.2 | No v0.1 sensor grants rate or latency (C27); the rule stands for v0.6 |
| Concept notes C3: "a revenue / customer-happiness panel"; actions from a click "on a box or a line" | Customers and cash, no satisfaction; lines not selectable | Satisfaction is hidden in v0.1's player view; v0.1 has no line action |
| ui_ux/explorations recommendation: B, Service Lines | A, Control Room | Your ruling of 2026-12-08 |

## 3. Recommendations

- **Watch a playtest live** (spec O13): a read-only UI on the playtest
  server would show you how the playtester plays. Not in v0.2, because
  nothing there may risk changing its games.
- **An author's omniscient overlay** (spec O12) before or with v1.0's
  post-mortem: it is the natural way for a teacher to explain a game to
  a class afterwards.

## 4. Questions still open

| Question | For | Ref |
|---|---|---|
| ~~**The playtest summary's cost line (chunk 18).** STABLE `rule_playtest_summary_from_saves` says `summary.json` is computed from the saves and live logs; `cost_usd` (spec D179) comes from Claude Code's report instead. The documentalist proposes: "summary.json's outcome is computed from the saves and live logs; beside it, the summary records the session's cost as reported (`rule_playtest_records_its_cost`)". Sign off, or change it.~~ *Answered 2026-12-10: the owner signed off on the atom promotions; the proposed wording applied.* | — | plan chunk 18, spec D179 |
| The omniscient view in the UI, for authors | you, by v1.0 | spec O12 |
| Watching a playtest live | you, any later version | spec O13 |
| ~~Points of v0.1 the UI relies on~~ *Answered from v0.1's code at G5 (spec D180, §5 below)* | — | spec O11 (closed) |
| ~~Node 26 on armenelos, host-wide~~ *Answered (spec D183): Node 26.14.0 user-local under `~/.local/opt`, first on `PATH`, the host's Node 22 untouched; the move to the security patch is plan G13.* Still yours, outside v0.2: update the host's Node 22 (NodeSource, used by your other projects) after the Node.js security release of 2026-12-09. | you | spec D183, plan G7, G13 |
| **The contract after v0.2** (documentalist, at ingestion): once v0.2's atoms are promoted, which join `contract_arch_gm`'s guaranteed surface (likely the API additions: scenarios listing, games listing fields, business history, costs block, UTC offsets, the join lease, "the API grows by addition"; and "no UI on a playtest server"); whether the UI's own behaviour belongs in the contract at all; and its version: the contract's rules make an additive change a patch (0.1.1) but also read the version as the product's (0.2.0). Proposed: 0.2.0, the API additions in, the UI's behaviour out. *Applied 2026-12-10 on the owner's sign-off on the atom promotions: the API additions and "no UI on a playtest server" in, the UI's behaviour and the game image out; the version is 0.1.3, not 0.2.0, because nothing breaks and the contract's own rule makes an additive change a PATCH (as V21 reasoned); the "product version" reading is now "the product version whose breaking change set the MINOR number". One PATCH covers v0.2's and v0.3's additions together. Yours to overrule if you prefer the version to follow the product (0.3.0).* | you, when v0.2's atoms are promoted | ATD ingestion, `contract_arch_gm` |
| **Watch the Playwright browsers in the daily sweep?** (a, recommended) record Chrome and Firefox as platforms with CPEs: more items, triaged "batch with the Playwright bump"; (b) record them without CPE, with a rule that Playwright moves at least every two months. | you, at the first post-change check (plan G8) | security-advisor preflight |

## 5. What v0.2 asks of v0.1

*Answered 2026-12-09 from v0.1's shipped code (plan G5, spec D180):
(1) afresh at `seq` 1, no resume, and v0.2 builds none; (2) yes, both;
(3) yes; (4) id, scenario, status, tick, time, outcome and reason;
(5) `samples` and the repeated latest sample yes, the rest added by
chunks 3 and 4; (6) `fields` yes, as a list; the codes are v0.1's
`invalid_params` and `internal_error`, kept (V17).*

Nothing in v0.1 must change for v0.1's own sake, and v0.2 builds after
v0.1's release, so every addition below is v0.2's work (MS §8). These
points need confirming against v0.1's code (spec O11); an answer only
moves work between the versions:

1. Does a reconnecting stream resume from `Last-Event-ID`, or start
   afresh at `seq` 1? (v0.1 MS §14.6 and §14.7 read both ways.)
2. Does the player view carry the recurring expense lines and the
   overdraft? (v0.1 MS §9.3 says visible; §13.2 does not list them.)
3. Does `history` serve `customers`, `mrr`, `cash`, `unbilled`?
4. What does `GET /v1/games` give per game beyond its status?
5. The field-by-field shapes v0.2 needs (MS §8 item 8, spec D104): does
   a live frame whose span closes no minute repeat the latest sample, or
   send `null` (which the UI must read as "no data")? Do frames carry
   `samples`, `nodata_minutes`, per-segment counts and objective
   statuses; the state the scenario text, the run-until bound, the
   holding rule ids and actions in progress; journal entries an index
   with an exclusive `since`; is there a `no_such_game` code?
6. Notices and creating a game (spec D133): do the stream's `notice`
   message and the notices journal carry each notice's `fields`; and is
   creating a game refused with `no_such_scenario` and
   `invalid_scenario`? Both belong to v0.1 chunks not yet built (20 and
   24) and cost nearly nothing there; the codes matter most, since v0.2
   could not rename a code v0.1 had shipped.

If the v0.1 wave driver prefers, (2) to (4) are cheap to settle inside
v0.1's own chunks (the view and the server are waves 4 to 7), which
would shrink v0.2's first wave.
