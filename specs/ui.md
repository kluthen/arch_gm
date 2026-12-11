# The v0.2 UI: product behaviour

Status: draft v1 (2026-12-08), written under the owner's delegation of
v0.2's preparation; consolidated into the
[v0.2 master spec](versions/v0.2/master-spec.md) the same day. **The
master spec is authoritative and was refined after consolidation**
(D95, D104 and the ingestion's fixes); this draft is kept as the
working record and is not updated further. Every call made in the
owner's stead is in [versions/v0.2/review.md](versions/v0.2/review.md).

What the browser UI does, for whom, and what it needs from the server.
How it looks (screens, layout, tokens, motion) is `ux-writer`'s, in
[../ui_ux/](../ui_ux/README.md); this page says only what the design has
to support. Goal IDs are the personas' ([personas.md](personas.md)).
The UI is a client of the v0.1 server (v0.1 master spec §13, §14) and
adds no game rule (D90).

## 1. Scope (D84)

**In v0.2.** A browser UI, served by `archgm serve`, through which one
local player plays v0.1's game, the same game the command line plays:

- choosing a scenario, reading its briefing, starting a game; resuming,
  deleting and reviewing the server's games (§3.1, §3.2);
- the game screen: the clock, the speed control with run until, the map
  of boxes and lines with dots and per-box gauges, selecting a box and
  its actions, the box's metric history, the cost panel, the customers
  and cash panel, the objectives, the notices (§3.3);
- alert rules: setting, deleting, acknowledging, and how a firing alert
  reaches the player (§3.4, D86);
- leaving, and what closing the browser does (§3.5, D85);
- watching a game another client is playing, read-only (§3.6, D89);
- the end of a game: the result (§3.7);
- on-screen definitions of the game's terms, from the lexicon (§6, D93);
- the server additions the UI needs (§4, D88), the UI's build and its
  tests, the E2E parity harness among them (§8, §9).

Goals served: U1.G1 and U1.G2 in full for v0.1's mechanics; U3.G1 in
part (the glossary and the notices explain; the computed post-mortem is
v1.0); U2.G3 in part (a local game projected in a classroom); U1.G3 in
part (the result, as v0.1 computes it).

**Out of v0.2:** new mechanics, actions, events or components (each
later version adds its own, in the API first, then the UI); editing the
architecture (v0.8; adding instances and load balancers, v0.9); the omniscient view in
the UI (O12); the post-mortem (v1.0); replay viewers and observers over
a network (online stage); the playtest server serving the UI (O13);
mobile and touch-first layouts; languages other than English (D92);
sound and desktop notifications (D86); accounts.

## 2. Where the UI runs (D87)

- **`archgm serve` serves the UI** at `/` (static files, `GET` only),
  beside `/v1/`. Same origin as the API, so the v0.1 `Host` and
  `Origin` checks pass unchanged; they apply to the static files too.
  `archgm serve` prints the UI's address on start.
- **Embedded in the binary.** The built files are embedded with
  `go:embed` behind a build tag (`webui`). `make build` and the game
  image build the UI first and use the tag; a plain `go build` or
  `go test` needs no Node and serves a one-page "UI not built: run
  `make build`" at `/`.
- **Not in playtest mode.** A server started with `--playtest` serves no
  UI (`/` answers 404): the playtest server is the playtester's, and
  nothing there may change its games (O13).
- **Headers on every UI response:** a Content-Security-Policy of
  `default-src 'self'` with `frame-ancestors 'none'` and no `unsafe-eval`
  or `unsafe-inline` for scripts; `X-Content-Type-Options: nosniff`;
  `Referrer-Policy: no-referrer`. `frame-ancestors 'none'` stops another
  page from framing the UI to trick the player into clicks
  (clickjacking), which the `Origin` check does not cover.
- **Development:** the UI's development server (Vite) proxies `/v1/` to
  a running `archgm serve` and rewrites `Host` and `Origin` to the
  server's public address. The server gets no list of allowed origins
  (rejected: a second guard to configure and get wrong).

## 3. What the player can do

### 3.1 Scenarios and games (U1.G2, U1, U3)

- **Scenarios:** every scenario under the server's scenarios root that
  loads, with its title, start and end dates, briefing and
  objectives (§4, new `GET /v1/scenarios`). Nothing else: the events,
  `gm_notes` and the seed stay hidden. A scenario that does not load is
  left out of the list and reported on the server's console.
- **Games:** the server's games, with their scenario's title, status
  (waiting for its player, being played, ended), the game time reached,
  and for an ended game won or lost. From the list the player can:
  - **resume** a game nobody is playing: join it (it resumes at x1);
  - **watch** a game another client is playing (§3.6);
  - **review** an ended game: its result and its final state, read-only;
  - **delete** a game nobody is playing, after confirming. A game being
    played is not deletable from the UI.
- A game spans several sessions (U1's context of use): the list is where
  a returning player starts.

### 3.2 Briefing and start (U1.G2)

- Choosing a scenario shows its briefing and objectives first. **The
  game is created and joined only when the player starts it,** in one
  step, so backing out of a briefing leaves no game behind. The clock
  starts at x1 (v0.1: a new game waits for its player).
- The briefing stays reachable during the game.

### 3.3 The game screen (U1.G1, U1.G2, U3.G1)

Everything below comes from the player view, so nothing hidden appears:

- **Clock:** game date and time in UTC with the day of the week, and
  each segment's local time (its UTC offset, §4), since customers' active
  hours are local. The game's start and end.
- **Speed control:** the ladder x1, x10, x100, x1000, x10,000, and run
  until (the end of the month by default, or a chosen instant before the
  game's end). Target and achieved speed, both shown, so a machine that
  cannot keep up is visible. While an alert holds the speed at x1, the
  other speeds are shown as held, naming the alerts holding them (the
  view says what holds it); the player cannot pick them until the
  alerts are acknowledged or deleted. When run until reaches its bound,
  the speed is back at x1 and the UI says why. There is no pause and no
  speed below x1; leaving (§3.5) is the only stop.
- **Map:** boxes and lines, laid out from the topology (§5). Each box
  shows its label, kind and size, and gauges for the metrics its sensors
  grant (`cpu`, `mem`), with the span's minimum–maximum band, so a spike
  between two frames survives x10,000 (v0.1 frames carry min, max, mean
  and last). **"No data" never looks like zero:** a gap has its own
  marking and words. **Box state is not shown** unless the player's own
  action is in progress on it ("restarting, up at 10:42:30"): a crashed
  box shows only "no data", as in v0.1 (the lesson that monitoring fails
  with what it watches).
- **Dots on lines are decorative** in v0.2 (C27): no sensor grants
  request rate or latency yet, so they move at a fixed tempo, never
  follow game speed, and the line is marked as not monitored. v0.6's
  sensors will make them carry rate and latency.
- **Selecting a box** marks it on the map and in the cost panel at once,
  and opens its details: specs, monthly price, its metric history
  (§3.3.1), and its actions.
- **Actions** are exactly the listing's entries for that box (v0.1
  §13.3), with their labels; nothing the listing omits appears, and a
  single inert "more options locked" entry appears when the listing's
  `more_locked` is true. **Before a resize is sent**, the player sees the
  chosen size's specs and monthly price beside the current one. A
  refused action shows the server's reason. Lines have no actions in
  v0.2: selecting a line is not offered.
- **Cost panel:** the monthly cost in total (hosting at the current
  sizes plus the recurring expenses), the selected box's share of it,
  each recurring expense line, the hosting not yet billed this month, and
  the ledger. Figures come from the server (§4); the UI sums nothing.
- **Customers and cash panel:** customers (total and per segment), MRR,
  cash, the overdraft (how far below zero cash may go before
  bankruptcy), with their history. Satisfaction is hidden, as in v0.1.
- **Objectives:** each objective and its status, always on screen.
- **Notices:** the game's notices as they come, newest first, with
  their severity in words as well as colour; customers lost carry their
  reasons. A notice never interrupts play or changes the speed. The UI
  words each notice from its kind and fields, in the screen's formats;
  the server's sentence only for a kind it does not know (D133).

#### 3.3.1 History

A box's `cpu` and `mem`, and the business figures (customers, MRR,
cash, unbilled hosting), as a time series over the last 14 game days at
one-minute resolution (v0.1's history), with gaps drawn as gaps.

### 3.4 Alert rules and firing alerts (D86; U1.G1, U1.G2)

- **Setting a rule:** the player picks an observable from the view's list
  (v0.1's `hello` message lists them), an operator and a value, or "no
  data" for a box metric; the UI proposes a rule id from the condition,
  which the player may change. The server checks it; a refusal shows its
  reason. At most 32 rules (the server's limit).
- **The rules list:** each rule, its condition, its alert's state
  (resolved, firing, firing and acknowledged), the observed value, and
  since when. Delete is offered on every rule, acknowledge on a firing,
  unacknowledged one.
- **A firing alert reaches the player at once, anywhere on the game
  screen,** without relying on colour: which rule, the observed value,
  when it fired, and that it holds the speed at x1; acknowledging it is
  one action from there. A rule on a box metric also marks its box on the
  map. While the browser tab is in the background, its title shows the
  number of firing, unacknowledged alerts.
- **No sound and no desktop notification** in v0.2: a classroom of
  laptops beeping is worse than the drop to x1, which already guarantees
  that nothing runs fast past a firing alert.
- **Alert log:** every alert change, reachable from the rules list.
- Alerts are never confused with notices: they look and read differently.

### 3.5 Leaving and closing (D85)

- **Leave** is an explicit action on the game screen; it stops the clock
  and returns to the games list.
- **Closing the browser leaves the game.** The UI joins with a lease and
  holds it through its stream; the server leaves the game 30 seconds (real
  time) after the last stream holding the lease closed (§4). A reload or
  a short network drop reconnects within that time and keeps the game.
  A game joined from the command line has no lease and behaves as in
  v0.1.
- During those 30 seconds the game runs at its speed: a player who
  closes the tab at x10,000 loses up to about 3.5 game days. Accepted:
  the drop to x1 on any firing alert still applies, and the alternative
  (dropping to x1 when the stream closes) is a speed change no player
  asked for.

### 3.6 Watching (D89; U2.G3)

- A game being played by another client (the command line, an agent, or
  another browser tab) opens **read-only**: the same game screen, with
  every control that changes the game absent, and a banner saying it is
  being played elsewhere. It reads the player view only.
- When that client leaves, the UI offers to join.
- A tab knows it is the one playing from the lease it holds (kept for the
  tab's session), so a reload keeps playing rather than watching.

### 3.7 The end of a game (U1.G3)

- When the game ends, the game screen gives way to the result: won or
  lost and why, each objective's status, customers at the end, customers
  lost by cause, customers not won, MRR and cash (v0.1's result). The
  final game screen stays reachable, read-only.
- The computed post-mortem is v1.0.

### 3.8 Connection loss and server restarts

- If the stream drops, the UI says so, reconnects, and on every
  (re)connection re-reads the state and the journals (notices, alert
  log, ledger) since the last tick it had, so nothing is missed whatever
  the stream's resumption does (O11).
- A server restart leaves every game (v0.1); the UI shows the game as
  left and offers to join it again.
- A server that cannot be reached is shown as such, with retries.

### 3.9 Refusals

Every refusal the server sends (v0.1's stable error codes) is shown in
words, near what caused it; an unknown code shows the server's message.
The UI never retries a refused action by itself. Creating a game is
refused with v0.1's codes (D177; master spec §8 item 8).

## 4. What the UI reads, and the server additions (D88, D90)

The UI uses the v0.1 HTTP API (v0.1 §14.6) and stream (§14.7) in the
player view: games, join, leave, speed, actions, alerts, history,
notices, ledger, alert log, result, stream. It holds no rule: every
figure, availability and condition comes from the server; the UI
formats. Its API types are generated from the server's JSON Schemas
(`schema/`), and a check fails when they drift.

**Additions in v0.2** (server side, additive; the API stays `"api": 1`
since nothing existing changes meaning):

1. **`GET /v1/scenarios`**: the loadable scenarios with id, title,
   start, end, currency, briefing and objectives (no company: D178; their
   player-view form). Under `--playtest`, only its scenario.
2. **The games listing** (`GET /v1/games`) gives, per game: id, scenario
   id and title, status, the game time reached, whether it has a lease
   (so a tab knows a UI holds it), and, once ended, the outcome.
3. **A `costs` block in the player view's state:** hosting per month per
   box at its current size, the recurring expense lines, their total and
   the total monthly cost, the unbilled hosting, and the overdraft, as
   money strings. It changes only on a resize or at billing.
4. **Each segment's `utc_offset`** in the player view (what the
   business knows: where its customers are). The activity tables stay
   hidden.
5. **A lease on join:** `POST /v1/games/{id}/join {lease: true}` returns a
   lease id; a stream opened with `?lease=<id>` holds it; 30 s after the
   last such stream closed, the server leaves the game, as an ordinary
   leave (save written, live log reason `lease_expired`). A join without
   `lease` is v0.1's. Leaving explicitly ends the lease.
6. **History of the business observables** (`customers`, per-segment
   customers, `mrr`, `cash`, `unbilled`), if v0.1 does not already
   serve them (O11).
7. **The UI's static files and their headers** (§2).

## 5. The map's layout (D91)

v0.2 has v0.1's one topology (a segment, a server, a database). The
UI lays the map out by itself, left to right along the journey: segments,
then the boxes in path order. No positions are added to the scenario
format; v0.8, which gives the map a second view, and v0.9, which widens
the topology, decide whether scenarios carry positions.

## 6. On-screen definitions (D93; U3.G1, U1.G1)

Every game term the UI shows (box, utilisation, no data, alert rule,
firing, acknowledge, MRR, churn, overdraft, run until...) has its
definition one action away, taken from the lexicon's meaning. The UI's
glossary is a file in the UI's source; a test checks that every term in
it is a lexicon term, so the two cannot drift apart.

## 7. Non-functional (D92)

- **Browsers:** current desktop Chrome, Edge, Firefox and Safari; E2E
  tests run on Chromium and Firefox. No mobile layout.
- **Screens:** usable from 1280×720 (a projector, a small laptop),
  designed for 1440×900 and 1920×1080.
- **Projection:** legible on a classroom projector in a lit room (U2.G3,
  U1 in a class): the design addresses this inside the chosen dark
  direction (ux-writer).
- **Accessibility:** WCAG 2.2 level AA: contrast, keyboard operation of
  every control, visible focus, no state by colour alone, reduced motion
  honoured (dots stop).
- **Language:** English, the lexicon's terms; every UI string in one
  message file, so a translation is possible later.
- **Performance:** the game screen follows a live stream at x10,000
  (about ten frames a second) without falling behind or being dropped
  as a slow subscriber, on the reference machine; a box's 14-day history
  (20,160 points per series) draws in under a second.

## 8. Quality

- **Unit and component tests** (Vitest): the stream client and the game
  store fed with **golden streams** recorded by `archgm replay --stream`
  from v0.1's golden saves, so the UI's state follows the engine's own
  output.
- **E2E tests** (Playwright) against a real `archgm serve` with test
  scenarios: **parity**, the UI offers exactly the listing's actions,
  in the starting state, with an action in progress, and with
  `more_locked` true and false; the main flows (start, act, set and
  acknowledge an alert, leave, close and lease expiry, watch, end).
- **The type check** of generated API types against `schema/`, and the
  glossary check (§6).
- CI runs the UI's lint, type check and unit tests on every push that
  touches `web/`, `schema/` or the server's HTTP code; E2E on those
  pushes too, Chromium only, and both browsers in the whole-game checks.

## 9. Build and tooling (D95)

Vue 3 with TypeScript, Tailwind CSS 4, Vite; the UI's source in `web/`;
Node 26 LTS and npm 12, pinned like Go in the development container, the
host prerequisites, CI and the game image's build stage; npm with a
committed lockfile, no install scripts, a 7-day minimum release age;
charts in hand-written SVG; Vue the only runtime dependency; a CSP with
no `unsafe-*`, no `v-html`, no static inline styles. Versions and rules
from the dependency preflight of 2026-12-08 (master spec §6, §11.2).

## 10. Open points

- O11: v0.1 points the UI relies on, for the v0.1 wave driver.
- O12: the omniscient view in the UI, for authors.
- O13: watching a playtest live.
