# arch_gm v0.2 — master spec: the UI

Consolidated 2026-12-08 under the owner's delegation of v0.2's
preparation; revised 2026-12-09 at the build's start, against v0.1's
shipped code (sections 2, 5, 7.1, 8, 11.5, 14), and in wave 1 (section
11.2: the install-script exemption list and scoped overrides), and at the
release gate (sections 5, 6, 12, 13: the guards and the UI's files). Companions: the [access model](access-model.md), the
standing [personas document](../../personas.md), and the UI/UX design
set in [`ui_ux/`](../../../ui_ux/README.md), which says how everything
below looks and moves. Every call made in the owner's stead is listed in
the [review register](review.md) for the owner's end review.

**This document adds to the [v0.1 master spec](../v0.1/master-spec.md),
which stays authoritative for everything it covers:** the engine, the
models, the scenario contract, the views, the API, the saves, the agents.
v0.2 changes none of their rules. Where this document says "v0.1 §n" it
means that section of the v0.1 master spec. It carries no reference into
the spec tree's registers.

## 1. Purpose and objective

arch_gm is a teaching game about service architecture and site
reliability engineering; v0.1 built its headless foundation, played
through a command line and an HTTP API. **v0.2 makes the same game
playable in a browser:** a student opens a page served by the local
server, picks a scenario, reads its briefing, and runs the service on a
map of boxes and lines, with gauges, a cost panel, customers and cash, a
speed control, alert rules, and the game's notices.

The objective: **a student who has never used a terminal plays v0.1's
first scenario to its end in the UI, understands from the screen what
happened (the crash they could not see, the "no data" that hinted at it,
the customers who left and why), and a teacher can project the same game
to a class.** The game itself does not change: the UI is one more client
of the server, offering exactly what the API offers.

What the player learns is v0.1's lesson, now visible: a server has
limits, crashes happen, only what customers perceive counts, customers
who suffer leave and take the cash, and seeing a problem in time takes
an alert.

## 2. Scope

**In v0.2:**

- a browser UI, in Vue with TypeScript and Tailwind CSS, served by
  `archgm serve` from files embedded in the binary (section 6);
- choosing a scenario, its briefing, starting a game; the server's games
  listed, resumed, reviewed once ended, deleted (sections 7.1, 7.2);
- the game screen: the clock, the speed control with run until, the map
  with its gauges and dots, selecting a box, its actions, its metric
  history, the cost panel, the customers and cash panel, the objectives,
  the notices (section 7.3);
- alert rules in the UI, and how a firing alert reaches the player
  (section 7.4);
- leaving, and closing the browser, which leaves the game through a
  lease (section 7.5);
- watching, read-only, a game another client is playing (section 7.6);
- the end of a game: the result (section 7.7);
- connection loss and refusals (sections 7.8, 7.9);
- on-screen definitions of every game term, kept to the lexicon
  (section 9);
- the server additions the UI needs, all additive (section 8);
- the UI's build, its place in `make`, the development container, CI
  and the game image; its tests, the E2E parity harness among them
  (sections 11, 12);
- the playtest launcher recording each playtest's cost (section 11.5),
  deferred from v0.1.

**Out of v0.2:** any new mechanic, action, event, component or sensor
(each later version adds its own, in the API first, then the UI);
editing the architecture (adding, removing or connecting boxes: v0.7);
the omniscient view in the UI, for authors (whether a later version
adds it is open, section 15); the post-mortem (v1.0); replay viewers
and observers over a network (the online stage); any UI on a playtest
server (settled for v0.2: it serves none; whether a later version adds
a read-only one is open, section 15); phones,
tablets and touch-first layouts; languages other than English; sound
and desktop notifications; accounts.

## 3. Personas and goals served

The personas are assumption-based; their order was settled by the owner:
students first, CS teachers second, players at large third, and when
their needs conflict the student's win. The full reference is the
[personas document](../../personas.md).

- **U1, the Learner (primary):** a computing student or junior
  developer, never run a service in production; on their own laptop in
  a browser, alone or in a class led by a teacher, 30 to 90 minutes with
  interruptions, a game spread over several sessions.
- **U2, the Teacher-Author:** knows SRE well, writes scenarios through
  the game master at a terminal; in v0.2 also projects a game to a class,
  on a projector washed out by room light, the class reading from the
  back.
- **U3, the Curious Player:** a member of the public who likes
  management games, alone at home, no teacher, leaves when lost.

**Goals v0.2 serves:**

| Goal | Served | How |
|---|---|---|
| U1.G1 See why a service fails: the cause, and what customers felt | fully, for v0.1's mechanics | the map's gauges and their "no data", the notices of customers lost with their reasons, the alerts, the result |
| U1.G2 Practise trade-offs under real constraints: money, time, incomplete information | fully, for v0.1's mechanics | the cost panel and its per-box share, resize with its price shown first, the speed against the alerts, hidden state kept hidden |
| U1.G3 Learn from a finished game | partially | the result on screen; the computed post-mortem is v1.0 |
| U2.G3 Show a game to a group, live or afterwards | partially | a local game projected, legible in a lit room; watching a game played from another client; no replay viewer yet |
| U3.G1 A game with stakes that explains itself as it goes | partially | every game term defined on screen, notices that say why customers left; no post-mortem yet |

U2.G1 (get a scenario for a stated lesson by describing it, not by
programming it) and U2.G2 (trust a scenario before students see it:
well-formed, its events land as intended, and it can be won) stay
served by v0.1's game master, validator and playtest, unchanged.

**Deferred knowingly:** U1.G3 and U3.G1 in full (the post-mortem, v1.0);
U2.G3 in full (replay viewers and remote observers).

**Tensions settled for this scope:**

- **A dark console look against a lit classroom's projector.** The owner
  chose the dark "control room" direction; the design keeps it and makes
  it legible when projected (section 10), rather than reopening the
  choice.
- **Fast play against a class's interruptions.** No pause, by the
  owner's rule; the drop to x1 on a firing alert is the safety net, and
  closing the browser leaves the game.
- **Hidden information against the feeling of unfairness.** Hidden
  state stays hidden in the UI exactly as in the API; every term the UI
  shows is defined on screen, and the hidden causes are explained after
  the game by v1.0's post-mortem.

The playtester and the game master are actors, not personas (see the
access model).

## 4. Glossary

v0.1's glossary (v0.1 §4) holds, and the project's lexicon
(`docs/lexicon.md`) wins over both. v0.2 adds:

| Term | Meaning |
|---|---|
| briefing | The scenario's opening text: the company, its situation and what is expected of the player. Shown before the game starts and reachable during it. |
| result | What the engine reports when a game ends: won or lost and why, the objectives' status, customers lost by cause, customers not won, MRR and cash. |
| lease | A claim that lasts only while its holder keeps renewing it. The UI holds its game through a lease kept alive by its stream; once the stream has been gone for 30 seconds the lease expires and the game is left. |
| watching | Opening, read-only, a game another client is playing on the same machine. The local form of an observer. |
| UI | The browser client served by `archgm serve`. A client like the command line: it holds no game rule. |

## 5. What v0.2 builds on

**Grounding.** v0.2 is specified against the v0.1 master spec, not
against code: at the time of writing v0.1's build is in its second wave,
and the server, the views and the stream do not exist yet. v0.2's build
starts after v0.1's release, against the code v0.1 actually ships;
where that code and this document disagree on a v0.1 point, v0.1 wins
and this document is corrected. It was read against v0.1's shipped code
when v0.2's build started (2026-12-09), and section 8 now keeps every
name and meaning v0.1 ships.

**What the UI reads** (all in the player view, v0.1 §13.2):

| Need | v0.1 source |
|---|---|
| the server's games; create, join, leave, delete | v0.1 §14.2, §14.6 |
| the state: time, status, speed and what holds it, scenario text, objectives, boxes, lines, segments, sizes and prices, actions in progress, customers, MRR, cash, ledger, unbilled hosting | `GET /v1/games/{id}` (v0.1 §13.2) |
| live updates: frames with min, max, mean and last per box metric, business figures, speed; notices, actions, alerts, ledger entries, speed changes, the end | the SSE stream (v0.1 §14.7) |
| the observables a rule may watch | the stream's `hello` message |
| the available actions and `more_locked` | `GET`, `POST /v1/games/{id}/actions` (v0.1 §13.3) |
| alert rules and their alerts; the alert log | v0.1 §14.3, §14.6 |
| metric history, 14 days at one minute | `GET /v1/games/{id}/history/{observable}` |
| notices, ledger, alert log since a tick; the result | v0.1 §14.6 |
| the speed ladder and run until | `PUT /v1/games/{id}/speed` (v0.1 §14.2) |

**The modules v0.2 touches:** `internal/httpapi` (the UI's files, their
headers, the scenarios listing, the fuller games listing, the lease's
stream parameter), `internal/live` (the lease and its expiry),
`internal/view` (the costs block, the segments' UTC offset, the state's
added fields), `internal/stream` (the frames' and messages' added
fields), `internal/session` (the journals' entry numbers and `since`,
the result's fields), a new
`internal/webui` (the embedded files), `cmd/archgm` (the address printed
on start), the generated `schema/`, the `Makefile`, `.devcontainer/`,
CI, the game image's Dockerfile, and the playtest launcher
(`tools/playtest`, section 11.5). It does not touch the simulation
packages, the scenario format, the save format or the agents.

**At risk, and guarded:**

- **The guards against other web pages** (v0.1 §14.6). The UI is served
  from the server's own origin, so the `Host` and `Origin` checks still
  guard every API request; v0.2 changes them in two ways that weaken
  neither (section 6, "The guards and the UI's files"): the
  `localhost` origin is accepted beside the public address's, and the
  UI's static files are served at any address. The UI's pages add a
  framing ban the checks do not provide (section 6).
- **Determinism.** Nothing v0.2 adds is game state: the lease and its
  expiry are an ordinary leave (not in the save or the state hash), the
  new view fields are read from state that exists. The golden replays'
  checkpoints (the state hashes) stay identical through every v0.2
  change; a change that alters one is a defect. Their expected result
  and stream files may gain only the fields section 8 adds: they are
  re-recorded in the change that adds the fields, a test shows that
  with those fields removed they equal the files before, and the change
  says so. That is a change of what clients are shown, not a model
  change, so no reference solution is re-recorded for it.
- **The playtester's blindness.** The playtest server serves no UI, and
  the new view fields are what a business owner knows (prices, where
  its customers are), not hidden state.
- **The Go build's independence from Node.** A plain `go build` or
  `go test` keeps working without Node (section 6).

## 6. Where the UI runs

- **`archgm serve` serves the UI** at `/` and its assets under it, `GET`
  only, beside `/v1/`. Any path that is not an asset and not under
  `/v1/` returns the UI's page, so the UI's own routes survive a reload.
  On start, the server prints the address to open.
- **The guards and the UI's files.** v0.1's `Host` and `Origin` checks
  (v0.1 §14.6) stay on every API request, with two changes:
  - **The accepted origins follow the accepted hosts.** An `Origin`
    header, when present, must be exactly one value, equal (ignoring
    case) to `http://` followed by the public address, or, when the
    public address has a port, to `http://localhost:<that port>`. The
    `Host` rule is v0.1's: the public address, or `localhost` with its
    port. Anything else is refused `forbidden_origin`, as before.
  - **The UI's files are served at any address.** On a server that
    serves the UI (not a playtest server), a `GET` or `HEAD` request for
    a path outside `/v1/` (the page, an asset, or the "UI not built"
    notice) is answered without the `Host` and `Origin` checks, with the
    UI's headers below. Every other request is checked first, as in
    v0.1: every request under `/v1/`; a request outside `/v1/` with
    another method (refused `forbidden_origin` at an address the server
    does not accept, 405 at one it does); and, on a playtest server,
    every path (`forbidden_origin` at a foreign address, else 404).

  So the UI opened at `http://localhost:<port>/` works throughout, and
  opened at any other address it loads, its first API request is refused
  `forbidden_origin` by the `Host` check, and it shows its Wrong address
  page (the design's `flows/connection`). Why neither change weakens the
  guards: they protect the API, that is the games' state and the
  requests that change it. The UI's files are the same public bytes for
  every visitor (in the binary and the repository), change nothing and
  carry no game state; a page that reads them through a rebound name
  learns nothing it could not download, and running them from another
  origin still gets every API request refused. An `http://localhost`
  origin comes only from a page served on the machine's own loopback at
  the server's port, and anything on the machine can already call the
  API without a browser (the command line sends no `Origin`).
- **Embedded in the binary,** from a new package `internal/webui`,
  behind a build tag `webui`. `make build`, CI's release build and the
  game image build the UI, then build `archgm` with the tag. Without the
  tag (a plain `go build` or `go test`), `/` serves a one-page notice:
  "UI not built: run `make build`". The Go code never needs Node to
  compile or to test.
- **No UI in playtest mode.** A server started with `--playtest` answers
  404 at `/`: the playtest server belongs to the playtester.
- **Headers on every UI response:**
  - `Content-Security-Policy: default-src 'none'; script-src 'self';
    style-src 'self'; img-src 'self'; font-src 'self'; connect-src
    'self'; base-uri 'none'; form-action 'none'; object-src 'none';
    frame-ancestors 'none'`, with no `unsafe-*` source. The production
    build emits only external scripts and stylesheets and inlines no
    asset as a `data:` address; Vue's style bindings go through the
    CSSOM, which `style-src` does not govern. Two source rules keep it
    true: no static `style="…"` attribute in a template (Vue may turn
    one into parsed markup, which the policy blocks), and no `v-html`
    anywhere (scenario text comes from an LLM and is untrusted: it is
    shown by interpolation only). Both are lint errors.
  - `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`,
    `X-Frame-Options: DENY` (for older browsers),
    `Cross-Origin-Opener-Policy: same-origin`,
    `Cross-Origin-Resource-Policy: same-origin`;
  - the HTML page `Cache-Control: no-cache`; assets with a content hash
    in their name, `Cache-Control: max-age=31536000, immutable`.

  The framing ban matters: the `Origin` check stops another page from
  sending requests, but not from framing the UI and tricking the player
  into clicks on it (clickjacking).
- **Development.** The UI's development server (Vite) serves the UI with
  hot reload and proxies `/v1/` to a running `archgm serve`, rewriting
  `Host` and `Origin` to the server's public address. The server gets no
  list of allowed origins: one guard, configured nowhere, cannot be
  configured wrong.

## 7. What the player can do

Everything the UI shows comes from the player view; nothing hidden
appears, and nothing the API refuses is offered as if it would work.

### 7.1 Scenarios and games

- **The scenarios** offered are the server's loadable scenarios, each
  with its title, start and end dates, briefing and objectives
  (section 8, the scenarios listing); its currency is used only to
  format amounts. Nothing else about a scenario is shown. A scenario
  that fails to load is left out of the list and
  reported on the server's console.
- **The games** are the server's, each with its scenario's title, its
  status (waiting for its player, being played, ended), the game time it
  has reached and, once ended, won or lost. From the list the player can:
  - **resume** a game nobody is playing: join it; it resumes at x1;
  - **watch** a game another client is playing (section 7.6);
  - **review** an ended game: its result and its final screen,
    read-only;
  - **delete** a game nobody is playing, after confirming. A game being
    played cannot be deleted from the UI.
- A game spans several sessions; the games list is where a returning
  player starts, and the UI opens on it when games exist.

### 7.2 Briefing and start

- Choosing a scenario shows its briefing and objectives. **The game is
  created and joined only when the player starts it,** in one step, so
  backing out of a briefing leaves no game behind. The clock starts at
  x1. The step is two requests (create, then join with a lease); if the
  join is refused, the UI deletes the game it has just created and shows
  the reason, so no game is left behind then either.
- The briefing stays reachable during the game.

### 7.3 The game screen

- **The clock:** game date and time in UTC, with the day of the week,
  and each segment's local time (from its UTC offset, section 8): the
  customers' active hours are local, so "business hours" must be
  readable. The game's start and end dates.
- **The speed control:** the ladder x1, x10, x100, x1000, x10,000, and
  run until, bounded by the end of the month (the default) or an instant
  the player picks; one at or after the game's end is accepted and the
  run stops at the end (section 8). Both the target and the
  achieved speed are shown, so a machine that cannot keep up is visible.
  While a firing, unacknowledged alert holds the speed at x1, the faster
  speeds and run until are shown as held, naming the alerts that hold
  them (the state says what holds the speed), and cannot be chosen until
  those alerts are acknowledged or their rules deleted. When run until
  reaches its bound, the speed is back at x1 and the UI says why. There
  is no pause and no speed below x1: leaving is the only stop.
- **The map:** the boxes and lines of the architecture, laid out by the
  UI (section 9.1). Each box shows its label, its kind and its size, and
  a gauge per metric its sensors grant (in v0.2, `cpu` and `mem` on every
  box), each with the last value and the frame's minimum–maximum band,
  so a spike between two frames stays visible at x10,000. **"No data"
  never looks like zero:** it has its own marking and words, distinct
  from 0%. **A box's state is not shown** unless the player's own action
  is in progress on it ("restarting, up at 10:42:30"): a crashed box shows
  only "no data", as in the API. That is v0.1's lesson, unchanged:
  monitoring that runs on a box dies with it.
- **The dots** on the lines are decorative in v0.2: no sensor grants
  request rates or latency yet, so they move at a fixed tempo, never
  follow the game speed, stop when the system asks for reduced motion,
  and each line is marked as not monitored. When a later version's
  sensor grants a line's rate and latency, its dots will carry them.
- **Selecting a box** marks it on the map and in the cost panel at once
  and opens its details: its specs, its monthly price, its metric history
  (section 7.3.1) and its actions. Lines are not selectable in v0.2: they
  have no actions and no details beyond the map.
- **Actions:** exactly the listing's entries for the selected box, with
  their labels and parameters; nothing the listing omits, and one inert
  "more options locked" entry when the listing says more exist. **Before
  a resize is sent,** the player sees the chosen size's specs and monthly
  price beside the current ones, and that the box will be down while it
  restarts at its new size. An accepted action shows its progress on the
  box; a refused one shows the server's reason (section 7.9). The UI
  never decides on its own that an action is available.
- **The cost panel:** the total monthly cost (the hosting of every box
  at its current size, plus the recurring expenses), the selected box's
  share of it, each recurring expense line, the hosting not yet billed
  this month, and the ledger. Every amount comes from the server
  (section 8, the costs block); the UI adds nothing up. The selected
  box's share is its monthly hosting price set against the total
  monthly cost, both from the costs block; a proportion drawn from two
  server amounts (a bar's length, a percentage rounded for display) is
  presentation, not a game figure.
- **The customers and cash panel:** customers in total and per segment,
  MRR, cash, the overdraft (how far below zero the cash may go before
  bankruptcy), each with its history. Satisfaction is not shown: it is
  hidden, as in the API.
- **The objectives,** each with its status, always on screen.
- **The notices,** as they come, newest first, each with its time and its
  severity in words as well as colour; customers lost show their
  reasons. A notice never interrupts play and never changes the speed.
  **The UI words each notice itself,** from its kind and its fields
  (section 8, item 8), in the screen's own formats: amounts with the
  scenario's currency, boxes and segments by their labels, instants as
  the clock shows them, objectives as the objectives panel names them,
  the end's reason in words. The server's English sentence is shown only
  for a kind, or a field set, the UI's message file does not know.

#### 7.3.1 History

A box's `cpu` and `mem`, and the business figures (customers, MRR, cash,
unbilled hosting), as a time series over the last 14 game days at
one-minute resolution, with gaps drawn as gaps. The history follows the
live game while it is open.

### 7.4 Alert rules and firing alerts

- **Setting a rule:** the player picks an observable among those the
  stream's `hello` lists, an operator and a value, or "no data" for a box
  metric. The UI proposes a rule id built from the condition
  (`app-cpu-above-80`), which the player may change. The UI composes the
  condition in v0.1's syntax (v0.1 §14.3); the server checks it, and a
  refusal shows its reason. At most 32 rules, the server's limit; the UI
  says so when the limit is reached.
- **The rules:** each rule with its condition, its alert's state
  (resolved, firing, firing and acknowledged), the observed value and
  since when. Delete is offered on every rule; acknowledge on a firing,
  unacknowledged one.
- **A firing alert reaches the player at once, anywhere on the game
  screen,** without relying on colour: which rule, the observed value,
  when it fired, and that it holds the speed at x1. Acknowledging it is
  one action from there. A rule on a box metric also marks that box on
  the map until its alert resolves. While the browser tab is in the
  background, its title starts with the number of firing, unacknowledged
  alerts.
- **No sound and no desktop notification.** A classroom of laptops
  beeping is worse than the drop to x1, which already guarantees that
  nothing runs fast past a firing alert, and a permission prompt is one
  more thing to explain.
- **The alert log** (every firing, resolution, acknowledgement and
  deleted rule) is reachable from the rules.
- Alerts and notices never look alike: an alert is the player's own rule
  and holds the speed; a notice is the game's message and holds nothing.

### 7.5 Leaving, and closing the browser

- **Leave** is an explicit action on the game screen. It stops the clock
  and returns to the games list.
- **Closing the browser leaves the game.** The UI joins with a lease and
  keeps it through its stream; the server leaves the game 30 seconds
  (real time) after the last stream holding the lease closed (section 8).
  A reload, or a network drop shorter than that, reconnects in time and
  keeps the game. A game joined from the command line has no lease and
  behaves as in v0.1: it runs until its player leaves.
- During those 30 seconds the game runs on at its speed: a player who
  closes the tab at x10,000 lets about three and a half game days pass.
  Accepted: the drop to x1 on any firing alert still applies, and
  dropping the speed when a stream closes would change the speed without
  the player asking.

### 7.6 Watching

- A game being played by another client (the command line, an agent,
  another tab) opens **read-only**: the same game screen, with every
  control that changes the game absent (speed, actions, alert actions,
  leave, delete) and a banner saying the game is being played elsewhere.
  It reads
  the player view only, like everything in the UI.
- When the game's player leaves, the UI offers to join it.
- **A tab knows it is the player** by the lease it holds, kept for the
  tab's session; a reload keeps playing rather than watching. There is
  no taking over a game another client holds.

### 7.7 The end of a game

When the game ends, the game screen gives way to the result: won or lost
and why, each objective's status, the customers at the end, the
customers lost by cause, the customers not won, MRR and cash. The final
game screen stays reachable, read-only. The computed post-mortem is
v1.0's.

### 7.8 Connection loss and server restarts

- If the stream drops, the UI says so at once and reconnects. On every
  connection, the first included, it reads the state and the journals
  (notices, alert log, ledger) from the tick before the last tick it
  holds, and drops the entries it already has by their number, so
  nothing is missed or doubled whatever the stream itself resumes, even
  when a drop cut a tick's messages in half.
- A server restart leaves every game; the UI shows the game as left and
  offers to join it again.
- A server that cannot be reached is shown as such, and the UI retries
  with a growing delay, up to every 10 seconds.

### 7.9 Refusals

Every refusal the server sends, by its stable code (v0.1 §14.3, the
access model's denials, section 8 item 8's codes), is shown in plain
words near what caused it; an unknown code, and a server failure that
carries no code, show the server's own message. The UI never retries a
refused action by itself.

## 8. Server additions

All additive: no existing field, code or endpoint changes name or
meaning, so the API stays `"api": 1`; where v0.2 needs something v0.1
already gives under its own name, it uses v0.1's name. Their JSON
Schemas are generated into `schema/` like the rest. The scenario has no
company name of its own (the scenario format has none, and v0.2 does
not change it): its briefing names the company.

1. **`GET /v1/scenarios`**: the scenarios a player can start, each with
   `id`, `title`, `start`, `end`, `currency`, `briefing` and
   `objectives` in their player-view form. Only scenarios that load
   (validator stages 1 to 3) are listed; the others are logged on the
   server's console with their error. On a playtest server, only its
   scenario. Nothing else of a scenario is ever sent: no events, no
   `gm_notes`, no seed.
2. **The games listing** (`GET /v1/games`) gives per game: `id`,
   `scenario` (its id and title), `status`, `time` (the game time
   reached), `leased` (whether a lease holds it), and once ended
   `outcome` (`won` or `lost`, with the reason). Fields v0.1 already
   gives (`tick`, and `reason` beside `outcome`) stay as they are.
3. **A `costs` block in the player view's state:** per box, its monthly
   hosting price at its current size; the recurring expense lines (label,
   monthly amount); the monthly hosting total, the expenses total, and
   the total monthly cost; the hosting not yet billed this month; the
   overdraft. Money as v0.1's decimal strings. Computed by `view` from
   state that exists; it changes only on a resize, at a billing batch,
   and as the unbilled hosting grows.
4. **Each segment's `utc_offset`** in the player view (`+01:00`): where
   its customers are is something the business knows. The activity
   tables and journey parameters stay hidden.
5. **The join lease:**
   - `POST /v1/games/{id}/join` accepts `{"lease": true}` and then answers
     with a `lease` id (random, 128 bits, hexadecimal). Without it, the
     join is v0.1's and has no lease.
   - A stream opened with `?lease=<id>` holds the lease. A stream with a
     lease id that does not match the game's current lease is refused
     (`no_such_lease`).
   - When no stream has held the lease for 30 seconds of real time, the
     server leaves the game exactly as a `leave` would (status `stopped`,
     save written), and logs it in the live log with the reason
     `lease_expired`. The 30 seconds start when the last holding stream
     closes, and also at the join itself, so a UI that joins and never
     opens its stream does not hold the game forever.
   - `leave` ends the lease; a later join starts a new one. A lease is
     not game state: it is not in the save, the state hash or the
     replay, and a server restart forgets it (a restart leaves every
     game anyway).
   - The lease id is an identifier, not a credential: with no accounts,
     any local client can still leave a game, as in v0.1.
6. **The history of the business observables** (`customers`,
   `<segment>.customers`, `mrr`, `cash`, `unbilled`) from
   `GET /v1/games/{id}/history/{observable}`, at one-minute resolution
   over 14 days, if v0.1 does not already serve them.
7. **The UI's files and their headers** (section 6), and `no_such_lease`
   in the error codes.
8. **What the documents carry, field by field.** v0.1 states some of
   these and leaves others to its build; v0.2 needs each of them, and
   adds whichever v0.1 did not ship (section 5):
   - **Frames, per box observable:** `{min, max, mean, last, samples,
     nodata_minutes}`. `samples` counts the minute samples that fell in
     the span; when it is 0 (most live frames at low speed), the four
     values repeat the latest sample, so `null` means only that the
     latest sample is "no data". `nodata_minutes` counts the minutes in
     the span that had no data, so a short gap inside an otherwise valued
     span is not lost at high speed.
   - **Frames, business figures:** besides v0.1's totals, the customers
     per segment (`segments: {<id>: <count>}`) and each objective's
     status, so the UI does not re-read the state to follow them.
   - **The state** carries the scenario's `title`, `start`,
     `end`, `currency`, `briefing` (plain text, paragraphs separated by
     a blank line) and objectives (kind and parameters), so a game never
     depends on its scenario file still being there; the run-until bound
     in force (`until`), and what holds the speed as a list of rule ids;
     per box, the player's action in progress as `{kind, up_at,
     started_tick, done_tick, size}` (`up_at` v0.1's instant of
     completion; `size` for a resize). The `action` and `speed`
     messages carry the same fields.
   - **Notices** carry their `kind`, `severity`, v0.1's English `text`
     and their `fields`: v0.1's list of `{name, value}` pairs, in the
     kind's order, each value a
     string in its canonical form (integers in decimal, money exact with
     at least two decimals, instants in RFC 3339 UTC, boxes, segments
     and sizes by their ids, objectives by their index from 0, the end's
     reason as `end`, `bankrupt` or `objective_failed:<index>`). The
     kinds and each kind's field names are v0.1 §11.7's, as the engine
     already records them; they form a closed list in the generated
     schema, which grows only by addition. `text` stays the sentence
     the command line and the agents read, unchanged; the UI words
     notices from `kind` and `fields` (section 7.3). Ledger entries
     carry their `kind`, `description` and `amount` (v0.1's
     names); `speed` messages a
     `reason` from a closed list (v0.1's `join`, `leave`, `player`,
     `alert` (an alert fired), `until_reached`, `ended`, `shutdown`, and
     the added `alert_released` and `lease_expired`); the result its
     outcome reason and every failure of the
     final tick as codes, objectives named by their index in file order
     from 0, MRR in total and per segment.
   - **Alerts:** per rule `rule`, `condition`, `observable`, `op`,
     `value`, `state`, `acknowledged`, `observed`, `since`; the listing
     also gives the game's `limit` (32). A malformed rule id is refused
     as v0.1 does, `invalid_params` with `path: "rule"`.
   - **Refusals:** every refusal of a request whose body has fields (an
     alert rule, a speed with `until`, an action's parameters, a join)
     names the field it concerns in `path`, so the UI shows it under that
     field; a field the request may not carry is named too. A body that
     is not JSON names none.
   - **Journals** (notices, ledger, alert log): each entry carries its
     index in its journal (`n`, from 1); `since` stays v0.1's, the
     entries at or after that tick. The UI re-reads from the tick before
     the last one it holds and drops entries by `n` (section 7.8).
   - **Run until:** the instant is RFC 3339, with any UTC offset, as
     v0.1 accepts it (the UI sends it in UTC); one at or before the
     current game time is refused as v0.1 does, `invalid_params` with
     `path: "until"`. One at or after the game's end is accepted, as in
     v0.1: the run stops at the end (reason `ended`).
   - **Games:** a game id the server does not know is refused with
     `no_such_game`; the games listing gives each game's `created` (the
     real time it was created), for ordering. A game being played can
     still be deleted through the API, as in v0.1; the UI never offers
     it. After a refused join, the UI deletes the game it has just
     created unless the refusal is `already_joined` (another client
     joined it first, and the game is theirs).
   - **Creating a game** (`POST /v1/games {scenario}`) is refused with
     v0.1's codes (v0.1 §14.2): `invalid_params` and `path: "scenario"`
     when the id is not a scenario id or names no scenario folder under
     the server's scenarios root (a file path included: the server
     never opens it), and on a playtest server for another scenario;
     `internal_error` when the scenario exists but does not load (the
     server's fault, logged on its console); `playtest_limit` beyond a
     playtest server's budget; `invalid_request`, `too_large`,
     `author_only` and `forbidden_origin` as v0.1 §14.6 says. Of these
     the UI can meet the first two (a scenario removed or broken after
     the list was read: it then re-reads the scenarios listing) and,
     through a misconfiguration, `forbidden_origin`; the others need a
     request the UI never sends or a server it is not served by.

## 9. The map and the words

### 9.1 Layout

v0.2 has v0.1's one topology: a segment, a server, a database. The UI
lays the map out itself, left to right along the journey: the segments,
then the boxes in the order requests reach them. The scenario format
gets no positions in v0.2; the version that widens the topology (v0.7)
decides whether scenarios carry them. The layout depends only on the
architecture, so the same game always draws the same map.

### 9.2 On-screen definitions

Every game term the UI shows (box, size, utilisation, no data, alert
rule, firing, acknowledge, notice, run until, MRR, churn, overdraft,
ledger, briefing...) has its definition one action away (hover, focus or
tap on the term), in plain words. The definitions live in a glossary
file in the UI's source, written from the lexicon's meanings; a test
fails when a glossary term is not a lexicon term, so the UI and the
lexicon cannot drift apart. Any new on-screen term is added to the
lexicon first.

## 10. Non-functional requirements

- **Browsers:** current desktop Chrome, Edge, Firefox and Safari. E2E
  tests run on Chromium and Firefox.
- **Screens:** usable from 1280×720 (a projector, a small laptop),
  designed for 1440×900 and 1920×1080. No phone or tablet layout.
- **Projection:** the game screen is legible on a classroom projector in
  a lit room, read from the back of the room. The design does this inside
  the chosen dark direction (the UI/UX design set says how).
- **Accessibility:** WCAG 2.2 level AA: text and component contrast,
  every control usable by keyboard with a visible focus, no state shown
  by colour alone, motion stopped when the system asks for reduced
  motion, labels for assistive technology on the map's boxes and gauges.
- **Language:** English, in the lexicon's terms; every string of the UI
  in one message file, so a translation is possible later.
- **Live performance,** on the reference machine: the game screen
  follows a live stream at x10,000 (about ten frames a second) without
  falling behind or being dropped as a slow subscriber; a 14-day
  one-minute history (20,160 points) draws in under a second; the UI's
  first load, from the local server, under two seconds.
- **Size:** the UI adds no more than 1 MiB (compressed) to the binary.

## 11. Architecture and tooling

### 11.1 Layout

```
web/                         the UI's source (Vue, TypeScript, Tailwind CSS)
  package.json, package-lock.json, .npmrc
  vite.config.ts             build into internal/webui/dist; dev proxy for /v1/
  src/
    api/                     generated types (from schema/), the HTTP client, the stream client
    stores/                  the game's client-side state, fed by the stream and the journals
    components/, views/      the screens (ui_ux/ says which)
    glossary.json            the on-screen definitions (section 9.2)
    messages.ts              every UI string (section 10)
  tests/                     unit and component tests; e2e/ for the browser tests
internal/webui/              go:embed of dist/ behind the build tag; the "UI not built" page
ui_ux/ui_common.css          the design tokens, imported by web/ (owned by the UI/UX design set)
```

`internal/webui/dist/` is a build output, git-ignored.

### 11.2 Stack

Vue 3 (the Composition API, single-file components, the runtime-only
build), TypeScript in strict mode, Tailwind CSS 4 reading the design
tokens of `ui_ux/ui_common.css`, Vite to build, Vitest for unit tests,
Playwright for browser tests, `json-schema-to-typescript` for the API
types, ESLint (with the Vue and TypeScript rules, no formatting rules)
and Prettier. **Charts are drawn in SVG by the UI's own code**, with no
chart library: four series do not justify a runtime dependency, and a
14-day series is reduced to a minimum and a maximum per pixel column
before it is drawn. **Vue is the only runtime dependency;** everything
else is a development dependency, and nothing from Node runs in
production.

The versions are those of the dependency check (Node 26 LTS, npm 12),
recorded in the build plan and re-checked when the build starts.
**The supply-chain rules:**

- npm, with `web/package-lock.json` committed and installed with
  `npm ci` everywhere; only a leader changes it, after a dependency
  check.
- `overrides` in `web/package.json` are allowed only when a dependency
  check names them, each scoped to the package that pulls the
  overridden one in (never a top-level override), at an exact version
  that check vetted.
- `web/.npmrc`: no package install scripts, exact versions, a minimum
  release age of 7 days (a younger security fix is admitted by name at a
  dependency check), no git dependencies, the engines enforced.
- `web/package.json`: private, exact versions, no `pre`/`post` scripts,
  Node and npm declared with a hard failure on any other.
- A check fails when the lockfile resolves a package from anywhere but
  the public npm registry, lacks a `sha512` integrity, or marks a
  package as having install scripts, unless that package is on the
  install-script exemption list below; CI verifies the registry
  signatures after installing.
- **The install-script exemption list.** An entry is admitted only by
  exact name, version and `sha512` integrity, and only after a
  dependency check that names it; it matches a lockfile entry only when
  all three match. The check also fails when an exempted entry is no
  longer `optional`, or its `os` no longer excludes linux (so it could
  be installed on the platforms v0.2 builds on). Nothing is exempted by
  platform alone, and no exemption is made by an `overrides` stub. The
  list:

  | Package | Version | Integrity | Why |
  |---|---|---|---|
  | `fsevents` | 2.3.3 | `sha512-5xoDfX+fL7faATnagmWPpbFtwh/R77WmMMqqHGS65C3vvB0YHrgF+B1YmZ3441tMj5n63k0212XNoJwzlhffQw==` | `vite`'s optional macOS file watcher, `os: ["darwin"]`; never installed on linux, and `ignore-scripts` blocks its script anyway |
- Development servers bind the loopback only: Vite never with `--host`
  and with its file-serving restrictions left on; Vitest's UI and API
  servers never run; Playwright's UI and trace viewer on the loopback.

### 11.3 Build and run

- `make build` builds the UI (`npm ci` then the Vite build) and then
  `archgm` with the `webui` tag. `make test` runs the Go tests (without
  the tag) and the UI's unit tests; `make lint` adds the UI's lint and
  type check; `make e2e` runs the browser tests against a freshly built
  `archgm`; `make generate` regenerates the UI's API types with the rest.
- `make check-env` also checks the Node, npm and Playwright versions
  against the pinned ones.
- **Node** is pinned like Go: in the development container, on the host
  (a prerequisite, like Go's toolchain), in CI, and in the game image's
  build stage. Nothing from Node reaches the game image's runtime but the
  built files inside `archgm`.
- `archgm serve` with the UI built: open the printed address.

### 11.4 The game image

The game image's build gains a stage that builds the UI; its runtime is
unchanged (one static `archgm`, now with the UI inside). `docker run …`
as in v0.1, then the printed address on the host's loopback.

### 11.5 The playtest's cost

v0.1's playtest launcher (`tools/playtest`, v0.1 §16.3) runs the
playtester's Claude Code session but does not record what it cost.
From v0.2 it starts the session with `--output-format json`, reads the
session's closing JSON record, and writes `cost_usd` (the record's
`total_cost_usd`, as given) into `summary.json` beside the rest; with
no record, or one without that figure (a session killed by the time
limit, say), `cost_usd` is `null` and the launcher says so on its
output. Nothing else changes: the session's prompt, sandbox, tools and
settings stay as v0.1's, and the cost is an author-side figure the
playtester never sees.

## 12. Quality

- **Unit and component tests** (Vitest) for the stream client, the
  stores and the components. **The stores are fed golden streams:**
  NDJSON streams recorded by `archgm replay --stream` from v0.1's golden
  saves, committed under `web/tests/golden/` and regenerated by
  `make generate`; the store's state after a stream is compared with the
  stream's own last frame and journals. The UI's model of a game then
  follows the engine's real output, not a hand-made imitation of it.
- **The generated API types** must match `schema/`: a check fails when
  they drift.
- **The glossary check** (section 9.2).
- **E2E tests** (Playwright) against a real `archgm serve` built with the
  UI, on test scenarios under `testdata/scenarios/`:
  - **parity:** the actions the UI offers for each box are exactly the
    listing's, in the starting state, with an action of the player's in
    progress, with "more options locked" shown when and only when the
    listing says so;
  - the flows: start a scenario from its briefing; resize a box; set,
    fire (on a scenario built to fire it at x1 within seconds),
    acknowledge and delete an alert, the speed held and released; leave;
    close the tab and see the game left after the lease expires; watch a
    game joined from the command line, then join it once it is left; see
    a game end and its result; reconnect after the stream is cut.
  - an accessibility scan of each screen (axe), with no serious or
    critical finding;
  - every test fails on any Content-Security-Policy violation the
    browser reports, on both browsers, so the policy of section 6 is
    proven against the real build;
  - **the addresses:** the UI opened at `http://localhost:<port>/`
    creates and starts a game; the UI opened at an address the server
    does not accept (the server started with `--public-addr` naming
    another host, the page opened at `http://127.0.0.1:<port>/`) shows
    Wrong address with its document title. No mock: the refusal is the
    server's own.
- **The guards' Go tests** (`internal/httpapi`): a `GET` and a `HEAD`
  for the page and for an asset with a foreign `Host` and `Origin` are
  answered 200 with the UI's headers; a `POST` outside `/v1/` with a
  foreign `Host` is refused `forbidden_origin`; a request under `/v1/`
  with a foreign `Host`, or with an `Origin` other than the two
  accepted, is refused `forbidden_origin` and changes nothing; a write
  with `Host` and `Origin` both naming `localhost` and the port is
  accepted; on a playtest server a foreign `Host` outside `/v1/` is
  refused `forbidden_origin`.
- **CI:** every push that touches `web/`, `schema/`, `internal/httpapi`,
  `internal/live`, `internal/view`, `internal/stream`,
  `internal/session` or `internal/webui` runs the UI's lint,
  type check, unit tests and the E2E tests on Chromium; the whole-game
  checks, run by hand, add Firefox and the game image with its UI.
- **The golden replays' checkpoints stay identical** through every v0.2
  change; their result and stream files change only by the added fields
  (section 5, "Determinism"). The whole-game set's files are re-recorded
  the same way, by replaying its saves, at the release gate.

## 13. Architectural decisions and their reasoning

- **The server serves the UI from its own origin,** rather than a
  separate web server or a list of allowed origins. v0.1's guards
  against other pages then hold for every API request (the UI's static
  files, public and read-only, are served at any address so that a
  wrong one shows the UI's own explanation; section 6), the game stays one binary
  and one command, and the game image needs no second process. The cost
  is a Node build step before the release build, kept out of the plain
  Go build by a build tag so that the engine's tests never wait on Node.
- **Closing the browser leaves the game through a lease held by the
  stream,** rather than a `leave` sent when the page closes or leaving
  when the last subscriber goes. A message sent on close is lost when the
  browser crashes or the tab is killed; leaving on the last subscriber
  would let a watching tab keep a game running that nobody plays. The
  lease ties the game to the one tab that plays it, survives a reload,
  and leaves the command line's v0.1 behaviour untouched.
- **A firing alert is shown, not sounded.** The drop to x1 already
  protects the player; sound in a classroom and permission prompts for
  desktop notifications cost more than they add at this scale.
- **Watching instead of taking over.** A game held by another client is
  shown read-only; with no accounts, a take-over would let one client
  silently push another out, which v0.1 accepts only between cooperating
  clients.
- **The UI holds no rule.** Every figure, availability and condition
  comes from the server, the API types are generated from the server's
  schemas, and the UI re-reads the journals on every connection. A rule
  in the UI would drift from the engine, and the parity tests could not
  see it. This is why v0.2 adds a costs block to the view rather than
  letting the UI add prices up.
- **The map lays itself out** while there is only one topology; adding
  positions to the scenario format now would be a guess about v0.7's
  needs.
- **Additions, not changes, to the API.** Every v0.2 addition is a new
  endpoint, field or optional parameter, so the API version stays 1,
  the command line and the playtester are untouched, and v0.1's tests
  hold.

## 14. Definition of done

v0.2 is done when all of these hold, on the reference machine:

1. `make build` produces `archgm` with the UI inside; `archgm serve`
   prints its address and serves the UI there, with the headers of
   section 6; a plain `go build` and `go test` work without Node and
   serve the "UI not built" page.
2. A server in playtest mode serves no UI.
3. The scenarios listing, the fuller games listing, the costs block, the
   segments' UTC offsets, the join lease with its expiry and
   `no_such_lease`, and the business observables' history behave as
   section 8 says, with their JSON Schemas generated; the golden
   replays' checkpoints identical, and their result and stream files
   changed only by the added fields.
4. In the UI, a player can do everything section 7 lists, and nothing it
   rules out: scenarios and games, briefing and start, the game screen,
   alert rules and firing alerts, leaving and the lease, watching, the
   result, reconnection, refusals in words, and every v0.1 notice kind
   worded from its fields.
5. The E2E parity tests pass: the UI offers exactly the listing's
   actions in each tested state, and "more options locked" exactly when
   the listing says so.
6. The E2E flow tests of section 12 pass on Chromium and Firefox; the
   unit tests pass on the golden streams; the type and glossary checks
   pass; the accessibility scan has no serious or critical finding.
7. The live performance targets of section 10 are met at x10,000.
8. Every screen of the UI/UX design set is built as designed, with its
   states (empty, loading, error, no data, held, watching, ended); the
   design set's own acceptance notes hold.
9. The development container, the host prerequisites, CI and the game
   image build and run the UI with the pinned Node; `make check-env`
   checks Node; the dependency check after the change is clean, or its
   findings are accepted by the owner.
10. v0.1's first scenario is played to its end in the UI by a person
    other than its author, who can say afterwards why customers left.
11. The lexicon holds every term the UI shows, and the glossary matches
    it.
12. A playtest's `summary.json` carries the session's cost as Claude
    Code reported it, or `null` when no figure came back (section 11.5).

## 15. Deferred items and open questions

**Deferred by design:** the post-mortem (v1.0); replay viewers and
observers over a network (online stage); scenario-given map positions
(v0.7); dots that carry rate and latency (when a sensor grants them,
v0.6); sound, desktop notifications and alert policies (v0.6's bought
monitoring); other languages; phone and tablet layouts; architecture
editing (v0.7).

**Open questions, none blocking v0.2's build:**

- **The omniscient view in the UI, for authors.** An overlay of the hidden
  states, rates and event schedule would help a teacher explain a game
  afterwards and an author tune one. Out of v0.2; to settle by v1.0's
  post-mortem at the latest.
- **Watching a playtest live.** The playtest server serves no UI in v0.2.
  A read-only UI there would let the author watch the playtester play,
  provided it offers nothing that changes a game.
- **Points of v0.1 that v0.2 relies on,** to confirm against the code
  v0.1 ships (section 5): whether a reconnecting stream resumes from the
  last event id or starts afresh (the UI re-reads the journals either
  way); whether the player view already carries the recurring expense
  lines and the overdraft (v0.1 §9.3 says they are visible; §13.2's list
  does not name them); whether the history serves the business
  observables; what the games listing gives beyond the status; and the
  field-by-field shapes of section 8, item 8 (frames with no new sample,
  journals' `since`, the state's scenario text, actions in progress,
  alert and result fields, error codes), whether the notices reach the
  stream and the journal with their `fields`, and which codes creating a
  game answers. v0.2 adds whatever is missing; an answer only moves
  work between the two versions.
- **Known limits accepted:** with no accounts, the lease is an
  identifier, not a credential, and any local client can still leave a
  game; a tab closed at high speed lets up to 30 seconds of play pass at
  that speed.
