# Strategy: arch_gm's interface

> **Changes since v0.4**
> - *New:* the map's logical view of the software beside its physical view, at v0.8 ([Growth Ahead](#growth-ahead): The map's logical view)
> - *Changed:* the later versions' numbers follow the roadmap's, which inserted the service's software architecture at v0.8; architecture editing stays at v0.8, more boxes move to v0.9, regions to v0.12 ([Growth Ahead](#growth-ahead): v0.8, the service's software architecture; v0.9, scaling out; v0.12, regions)
> - *Removed:* nothing

> **Changes since v0.3**
> - *New:* the player character as the screens' "you", and what v0.4 must make visible ([Problem Alignment](#problem-alignment): v0.4, sites and hardware)
> - *New:* a repair at speed ([Context of Use](#context-of-use): Repairs at speed)
> - *New:* the map holds places ([Mental Models](#mental-models): The map has places; Not known is not working)
> - *New:* the v0.4 trade-offs ([Trade-off Analysis](#trade-off-analysis): Suppliers in a drawer; The first tab follows the selection; The inventory in the Site tab; Repairs inline; A quiet map for hardware)
> - *New:* the Not known and Waiting on a supplier states ([Edge-case Mapping](#edge-case-mapping): Not known; Waiting on a supplier)
> - *New:* the Repair hardware flow, the Site screen and the Suppliers drawer ([Flow Index](#flow-index))
> - *Changed:* the Box tab's scope, a site box's hardware ([Flow Index](#flow-index))
> - *Changed:* a menu, popover or term tip may draw over the alert strip while open ([Trade-off Analysis](#trade-off-analysis): Overlays never cover the alert strip)
> - *Changed:* the later versions' numbers follow the roadmap's, which inserted random events at v0.7 ([Growth Ahead](#growth-ahead))
> - *Removed:* nothing

The reasoning behind the browser UI that v0.2 adds to the game. The
design system is in [ui_common.css](ui_common.css) and
[motion.md](motion.md); each flow and screen has its own `intent.md` and
`handoff.md` (see the [Flow Index](#flow-index)). The product behaviour
this design serves is the v0.2 master spec
([specs/versions/v0.2/master-spec.md](../specs/versions/v0.2/master-spec.md)),
section 7 above all; the words are the
[lexicon](../docs/lexicon.md)'s.

v0.3 adds the customers and business in depth
([specs/versions/v0.3/master-spec.md](../specs/versions/v0.3/master-spec.md),
section 14 for the UI): several segments, contract accounts, signals,
offers, marketing pushes, cash at realistic times. The UI still holds
no rule: every figure, estimate and outlook is the server's.

**[v0.4 new]** v0.4 puts boxes on sites, made of parts that wear out
and fail
([specs/versions/v0.4/master-spec.md](../specs/versions/v0.4/master-spec.md),
section 16 for the UI): the office and shared premises, the asset
inventory, the player's location, repairs and who does them, the shop,
arrays and their rebuilds, power cuts. Every date, delay, cost and
status is still the server's.

## Problem Alignment

v0.1 built the game headless: a player drives it from a terminal. v0.2's
problem is that **the people the game is for do not live in a terminal,
and the lesson is invisible in one.** A crash shows up in v0.1 as a
`null` in a JSON frame; in the UI it has to show up as a gauge that went
blank on a box, an alert the player set firing over it, and a notice
that two customers left "unhappy with the service" an hour later.

**[v0.4 new]** Who the player *plays*, whoever plays, is the player
character ([specs/player-character.md](../specs/player-character.md)):
the technical co-founder of a small software company, who owns the
platform and its hardware, its spending and its repairs, and decides
who carries them out. The screens' "you" is that character.

Designed for, in the order of the personas document
([specs/personas.md](../specs/personas.md)):

- **U1, the Learner (primary).** The interface serves U1.G1 (see why a
  service fails: the cause, and what customers felt) and U1.G2 (practise
  trade-offs under money, time and incomplete information) in full for
  v0.1's mechanics, and U1.G3 (learn from a finished game) in part,
  through the result screen. When U1 and another persona pull apart, U1
  wins.
- **U2, the Teacher-Author.** v0.2 serves U2.G3 (show a game to a
  group): a game projected in a lit classroom, and a game watched
  read-only from a second window while a student or an agent plays it.
  U2's other goals stay on the command line.
- **U3, the Curious Player.** U3.G1 (a game with stakes that explains
  itself as it goes) in part: every game term on screen is defined on
  screen, and the notices say why customers left.

What the interface must make visible, because it is the lesson:

- **Unknown is not zero.** A metric with no data, a line nobody monitors,
  a box whose state the player cannot see: each has its own marking and
  words, never a grey bar that reads as 0%.
- **Only what customers feel counts.** Customers, MRR and cash are on
  screen at all times, beside the map, not behind a tab.
- **Seeing costs effort.** The game shows only what the player has: no
  health colour on a gauge the player set no threshold for, no "down"
  badge on a crashed box. The player's own alert rules are what turn a
  number into a warning.
- **Speed is a decision with a safety net.** The speed control says what
  the player asked for, what the machine delivered, and what holds it.
- **v0.3, customers and business.** For U1.G1, U1.G2
  and U1.G3 more fully, and U3.G1 (master spec v0.3 §3):
  - **Segments differ.** Each segment's kind, local time, customers or
    accounts, MRR and signals are a click from the map, so an outage at
    03:00 UTC reads as night for one segment and a working day for
    another.
  - **Contracts decide late.** An account's renewal date and the
    account manager's outlook sit with the account, so the player sees
    the bill coming months after the outage that earned it.
  - **Signals arrive late.** Tickets and social mentions are business
    figures with history and alert rules, never monitoring: the player
    hears of trouble the way a business does.
  - **Cash moves at its own times.** Receivables and the next 30 days
    sit beside cash and the overdraft, so a profitable company short of
    cash is visible before it is bankrupt.
  - **An offer is a trade-off under a deadline.** Its terms, effects in
    words and game-time deadline are on one card with Accept and
    Decline.
- **[v0.4 new]** **v0.4, sites and hardware.** For U1.G1 and U1.G2
  above all, and U3.G1 (master spec v0.4 §3):
  - **The cause is a place.** Boxes stand inside their site on the
    map, with the site's switches, internet lines and UPS beside them,
    so a dead switch reads as the failure domain it is: every box in
    that frame.
  - **Unreachable looks like dead.** From afar both show "no data",
    and nothing on screen tells them apart; going there, or a hardware
    sensor, does. The design never hints at which.
  - **Not known is not working.** A part's status the player cannot
    see reads "not known", never "working".
  - **Who goes, how long, how much.** Every repair needing hands shows
    who can do it, when and at what cost, before the player commits.
  - **Age is on demand.** Each part's install date and expected
    retirement are one "More info" away, not on display (owner's
    ruling).

## Context of Use

Each persona's context of use, and what it forces on the design:

- **A laptop, 1366×768 and up, trackpad and keyboard (U1).** The game
  screen is designed for 1440×900 and 1920×1080 and must work at
  1280×720 with nothing essential below the fold. Consequence: the
  business figures and the objectives sit in a fixed block at the top of
  the side rail, and the rest of the rail scrolls; the notices take a
  fixed strip under the map rather than a page of their own.
- **A class with interruptions; a game over several sessions (U1).** The
  student looks away while the game runs, then looks back. Consequence:
  the screen must answer "what happened while I wasn't looking" at a
  glance: the notices feed keeps its history newest first, a firing
  alert stays on screen until acknowledged or resolved, the speed
  control says why the speed changed ("dropped to x1: alert app-nodata
  fired") even after the alert resolved, and the alert log keeps every
  firing. A
  returning student starts on the games list with their game's status
  and game time.
- **Attention elsewhere at x1, on the screen at speed (U1).** Consequence:
  the alert drop to x1 is the one moment the game claims attention, and
  the design spends its loudest treatment there and nowhere else. A
  notice never claims attention.
- **A projector in a lit room, read from the back (U2).** Projectors in
  daylight raise the black level: fine grey steps vanish, thin light
  text blooms, colour desaturates. Consequence: a **Projection display
  mode**, inside the dark direction (see the
  [Trade-off Analysis](#trade-off-analysis)): larger type, heavier
  strokes, no tertiary grey text, panels separated by edges rather than
  by shades of near-black, and every state carried by glyph and word as
  well as hue.
- **The teacher talks over the game, sometimes away from the keyboard
  (U2).** Consequence: nothing important animates for attention beyond a
  few seconds, and the screen stays readable when nobody touches it.
- **Offers at speed.** For U1, an offer's deadline is
  game time: three days pass in 26 seconds at x10,000. Consequence: the
  offer's arrival drops the speed to x1 once (the server's rule) and
  the Offers tab keeps a badge while an offer is open; the deadline is
  shown as an instant and as the time left, both following the clock.
  A student returning to a game with an offer open lands on it.
- **[v0.4 new]** **Repairs at speed.** At x1,000, a 40-minute trip
  passes in under three seconds and a rebuild in half a minute; at x1
  a next-business-day repair ticket takes a real day. Consequence:
  every wait shows its end as a game-time instant beside the time
  left (a trip, an order, a rebuild, a repair ticket), the location
  chip on the map says where the player is at every moment, and the
  speed stays the player's: no hardware event changes it except
  through the player's own alert rules.
- **Alone, no teacher, leaves when lost (U3).** Consequence: every game
  term the UI shows is a term the player can open for its definition, in
  one hover, focus or tap, and a glossary lists them all.
- **Keyboard and assistive technology (all).** WCAG 2.2 AA: every control
  reachable and usable by keyboard with a visible focus ring, the map's
  boxes and gauges labelled for screen readers, no state by colour alone,
  motion stopped under reduced motion.

## Mental Models

- **An on-call console, not a game board.** The owner chose the Control
  Room direction: the screen is an operations console the player is on
  call at. U1 is learning the trade, and this is what the trade's tools
  look like (metrics consoles, alert strips, logs): what they learn to
  read here transfers. Real vocabulary is used throughout, with a
  definition one action away, because U1 and U3 do not know it yet.
- **Left to right is the request's path.** The map reads like the
  journey: customers on the left, then the boxes in the order a request
  reaches them. A student who knows "browser, server, database" finds
  that order on screen.
- **The map is the architecture; the rail is the business.** Everything
  technical (boxes, gauges, lines) is on the map; everything about
  customers and money is in the rail. Selecting a box joins the two: the
  box's own details, history, actions and price open in the rail, and
  its row is marked in the cost panel.
- **An alert is mine; a notice is the game's.** The player wrote the
  alert rule, so a firing alert looks like a pager going off: a solid
  amber strip across the top with one button, Acknowledge. A notice is
  the game reporting: a row in the notices feed, with an outlined
  severity chip. They never share a shape, a place or a word.
- **No pause, and leaving is the stop.** The player cannot pause, by the
  owner's rule. The interface never pretends otherwise: there is no
  pause button and no speed below x1, and "Leave game" says that it
  stops the clock and that the game resumes from the games list.
- **An offer asks.** An offer is the game's, like a
  notice, so it never looks like a firing alert (no amber fill, no
  pulse); but unlike a notice it waits for an answer, so it lives on a
  card with its own place, the Offers tab, until answered or lapsed,
  and then stays there as a record. Both answers are final and
  accepting has consequences (money, accounts, objectives), so either
  answer asks once more, inline, as deleting a rule does.
- **[v0.4 new]** **The map has places.** A real architecture diagram
  draws a building or a rack as a frame around its machines; the
  learner who has seen one office server room finds it here. The
  journey still reads left to right; the frames only group it. The
  network gear is part of the frame, as the switch is part of the
  room, never a box of its own.
- **[v0.4 new]** **Not known is not working.** A sysadmin who has not
  looked at a server does not know its disks are fine. Three words,
  three glyphs: working, failed, not known; the third never borrows
  the first's colour.
- **A number, its range, and nothing more.** A gauge shows the last value
  and, under it, the lowest-to-highest range since the last update, so a
  spike between two updates at x10,000 is still seen. It does not judge
  the number: whether 88% CPU is bad is for the player to decide, and to
  say in an alert rule.

## Trade-off Analysis

- **Dark direction kept for projection; a Projection mode instead of a
  light theme.** The owner chose the dark Control Room direction. The
  lit-room projector problem is mostly small, thin, low-contrast text
  and near-black panel steps the projector cannot show; the contrast
  ratio of light text on dark and dark text on light is the same under
  ambient light. So the answer stays dark: Projection mode scales type
  and strokes up and removes every low-contrast element. Rejected: a
  light "day shift" theme as the projection answer, which would reopen
  the direction and double every contrast check. It stays sketched in
  the explorations as the fallback if the first classroom session shows
  Projection mode failing.
- **A side rail with tabs, against panels all visible at once.** At
  1280×720 the box details, the cost panel, the customers and cash
  panel, the alert rules and the objectives do not fit side by side.
  The figures that must be always visible (customers, MRR, cash, the
  monthly cost, the objectives) sit in a fixed block above the tabs; the
  detail panels share the tabbed area.
  Favours U1 on a laptop; U2 projecting loses nothing, since a teacher
  shows one panel at a time anyway.
  - **The tabs.** Box, Costs, Customers, Offers,
    Alerts: v0.3 adds Offers, and the tabs take their words' width so
    five fit the rail at compact.
- **Notices in a fixed strip under the map, against a tab.** A notice of
  customers lost is the clearest "what customers felt" on screen
  (U1.G1); in a tab it would arrive unseen. The strip costs about a
  fifth of the map's height, which v0.2's three-box map can afford.
- **Neutral gauges, against health colours.** A coloured gauge (teal at
  20%, amber at 88%) would be a threshold the game decides and the
  player never set, and it would teach that the UI watches for them.
  Gauges are neutral; a gauge turns amber only when the player's own
  alert rule on it is firing. Favours U1.G2 (decide with incomplete
  information) over U3's wish to be told what is wrong.
- **Decorative dots in a neutral colour.** In v0.2 no sensor grants a
  line's rate or latency, so the dots carry nothing. Teal dots would
  claim "healthy"; neutral dots, a "not monitored" tag on every line, and
  dots that stop when the game is not running keep them honest. When a
  sensor grants rates (v0.6), dots gain density, speed and colour.
- **Resize asks for confirmation; restart does not.** A resize changes
  the monthly price and takes the box down: the spec requires the
  current and new size and price side by side first. A restart is the
  incident response: when an alert has dropped the game to x1 and a box
  shows no data, one click must do it. The restart's cost (the box down
  while it restarts) is written under its button instead.
- **The box's share of the cost as two server figures, not a
  percentage.** "$15.00 of $80.00 a month", with a bar, shows the share
  without the UI computing a figure of its own; every figure comes from
  the server.
- **Overlays never cover the alert strip.** The game runs while the
  player reads. The briefing and the glossary open as non-modal drawers
  over the map, below the top bar and the alert strip; the one modal
  dialog on the game screen (the resize confirmation) carries the firing
  alert inside it.
  - **[v0.4 changed]** **Menus, popovers and tips.** A menu, a popover or a term tip
    (the View menu, run until, the held explanation, any tip) is the
    exception: the player opens it for a moment, and Escape, a choice
    or a click outside closes it. It is drawn from the page's top
    layer, at `--z-popover` or `--z-tip`, so it draws over the alert
    strip while open, never under it: under the strip, its items would
    be hidden and unreachable to the pointer. The strip is whole again
    as soon as it closes.
- **Definitions on labels, not on every word.** Every game term must be
  one action from its definition, and every definition trigger is a tab
  stop. Terms are marked once per panel, on headings and labels (the
  "MRR" label, not each MRR figure in the ledger), and a glossary drawer
  lists them all. Favours keyboard users over completeness of marking.
- **No single-key shortcuts in v0.2.** They would help a teacher, but
  WCAG 2.1.4 requires a way to turn them off, and the class laptop's
  student types into the alert rule form. Deferred.
- **Offers in a tab.** The Offers tab joins the rail,
  with a badge while an offer is open. Rejected: an offer strip under
  the alert strip, which would compete with the alert's one loud
  treatment and cost map height at 1280×720; a modal on arrival, which
  would block a game that keeps running. The tab never switches by
  itself, as for alerts: the player's choice of tab stays.
- **Cash timing beside cash.** Receivables and the next
  30 days follow the Cash panel in the Customers tab, where the
  overdraft and the bankruptcy sentence are. Rejected: a sixth tab,
  which the rail cannot hold at compact width, and the Costs tab,
  which says what the service costs rather than when cash moves.
- **Several segments fan in.** Up to eight segments
  stack in the map's first column and their lines join one trunk into
  the server, with one "not monitored" tag. Straight lines from eight
  nodes into one point would be steep and their tags would collide.
  Tickets and MRR stay off the map: the map is the architecture.
- **[v0.4 new]** **Suppliers in a drawer.** Repair tickets are sent
  and followed in a Suppliers drawer, one card per supplier, never in
  the Customers tab where support tickets live. A drawer, as the
  briefing and the glossary, because the rail has no room for a sixth
  tab and a supplier need not belong to a site (a cloud provider's
  support desk, later). The Site tab keeps its site's repair tickets
  as rows that open the drawer.
- **[v0.4 new]** **The first tab follows the selection.** The first
  rail tab shows what is selected on the map, a box or a site, and is
  labelled "Box" or "Site" accordingly. Rejected: a sixth tab (five
  tabs and two badges already fill the compact rail), and a site's
  parts repeated in every box's tab (a site may have no box).
- **[v0.4 new]** **The inventory in the Site tab.** The asset inventory
  is read per site, grouped by where each part is installed; a site
  box's Box tab repeats its own parts with the same rows and actions,
  so a repair starts from either. Rejected: a table of every part in
  the game (the rail cannot hold its columns).
- **[v0.4 new]** **Repairs inline.** A swap or an install opens a form
  on the part's row with the doers, their delays and costs, the
  default first, and one confirm. Rejected: a modal, which would hide
  the map while the game runs; a second confirmation, since the form
  itself is the review. Rebuild and going on site are one press, as
  restart, with what they cost or risk under the button; a repair
  ticket is sent from the Suppliers drawer's short form, with one
  confirm.
- **[v0.4 new]** **A quiet map for hardware.** The map shows a part or
  array only when it is known and not well (failed, degraded,
  rebuilding, lost, on battery, power off); working and not known stay
  in the rail. Favours U1.G1 (the map points at the cause) over
  completeness, which the Site tab gives.
- **No bundled web font.** The system sans and monospace stacks keep the
  UI inside its size budget, need no font loading under the strict
  content security policy, and give tabular numbers on every desktop
  system.

## Edge-case Mapping

The policy every screen applies. Each screen's States section names the
states below that it can be in, with the same names.

- **Empty.** A list or panel with nothing in it yet says what will appear
  there and how it gets there, in one sentence ("No alert rules yet. Set
  one to be woken when something changes."). Never a blank area.
- **Loading.** A first load shows the panel's frame with skeleton rows in
  the raised colour and no shimmer; after 400 ms without data a
  "Loading…" line appears. A refresh of data already shown keeps the old
  data visible and marks nothing.
- **Error.** A read that fails says what could not be loaded, in words,
  with a "Try again" button, inside the panel that failed; the rest of
  the screen keeps working.
- **Refused.** A refusal from the server is shown in plain words next to
  the control that caused it, from its code; an unknown code shows the
  server's own message. The UI never retries a refused operation.
- **No data.** A metric with no data has a hatched track, the words
  "no data" and the ⊘ glyph, never an empty bar. In a chart, a gap is
  drawn as a gap, with the hatch.
- **Not monitored.** Something no sensor gives the player (every line in
  v0.2) is tagged "not monitored" with the ⊘ glyph.
- **Not yet known.** A figure only the stream carries
  (a signal), before any frame has carried it, reads "not yet known"
  in the secondary ink: never 0, which would be a value, and never a
  skeleton, since in a stopped game no frame comes until it runs. A
  figure the state also carries (a segment's MRR, its customers) shows
  the state's value until a frame brings its own.
- **Action in progress.** The player's own restart or resize shows on the
  box (what is happening: "Restarting", with its progress bar) and in
  its details (also when the box is up: "Restarting · up at 10:42:30").
- **Held.** While a firing, unacknowledged alert holds the speed at x1,
  the faster speeds and run until are shown as held, naming the alerts,
  and choosing one explains instead of sending.
- **Watching.** A game another client plays opens read-only: every
  control that changes the game is absent, and a banner says the game is
  played elsewhere.
- **Ended.** An ended game is read-only, as in watching, with a banner
  linking to its result.
- **Reconnecting.** When the stream drops, a banner says so at once; the
  last data stays on screen, marked as not current, and the controls
  that change the game wait until the connection is back.
- **Server unreachable.** When the server cannot be reached, a banner
  says so, with the address, when the next retry is, and a "Retry now"
  button.
- **Game left.** When the game was left without the player asking (the
  server restarted, or the connection was down past the lease's 30
  seconds), the screen says so and offers to join again.
- **Limit reached.** When the server's limit is reached (32 alert
  rules), the control that would exceed it says why it is unavailable.
- **Estimate.** A figure the server marks as an
  estimate (in the next 30 days: subscription revenue and the next
  hosting charge) carries "≈ estimate"; it is never
  shown as a fact.
- **Open offer.** While an offer is open its card shows
  the deadline and the answer buttons; in Watching and Ended the card
  shows without them. An answer refused (the offer closed meanwhile)
  is worded under the buttons, and the card follows the server's state.
- **[v0.4 new]** **Not known.** A part's status, an array's state or a
  site's power the player cannot see (the site unattended and no
  hardware sensor reaching it) reads "? NOT KNOWN" in a dashed neutral
  chip: never "working", never blank, and never a "no data" hatch,
  which stays a metric's.
- **[v0.4 new]** **Waiting on a supplier.** An order in transit, a
  repair ticket open and a trip under way each show what is awaited
  and its expected end as an instant with the time left, from the
  server; when that end passes with no news, the row says "expected
  by … (overdue)" only if the server says so, and otherwise keeps its
  instant.

## Flow Index

| Flow | Goal | Documents |
|---|---|---|
| Home to game | Find a scenario or a game, read the briefing, start, resume, watch, review or delete | [flows/home-to-game/](flows/home-to-game/intent.md) |
| Control the speed | Set the speed, run until a bound, understand held and dropped speeds | [flows/control-speed/](flows/control-speed/intent.md) |
| Act on a box | Select a box, read its details and history, restart or resize it | [flows/act-on-a-box/](flows/act-on-a-box/intent.md) |
| Alerts | Set, list and delete alert rules; see a firing alert, acknowledge it; read the alert log | [flows/alerts/](flows/alerts/intent.md) |
| Leave and watch | Leave a game; what closing the browser does; watch a game played elsewhere, then join it | [flows/leave-and-watch/](flows/leave-and-watch/intent.md) |
| Game end | See the result, then the final screen | [flows/game-end/](flows/game-end/intent.md) |
| Connection | Lose the connection, reconnect, find the server unreachable or the game left; refusals in words | [flows/connection/](flows/connection/intent.md) |
| Offers | An offer arrives, is read, accepted or declined, or lapses; an offer still open on return | [flows/offers/](flows/offers/intent.md) |
| **[v0.4 new]** Repair hardware | Go on site, order parts, swap or install a part with a chosen doer, rebuild an array, open a repair ticket, and read each outcome | [flows/repair-hardware/](flows/repair-hardware/intent.md) |

| Screen | What | Documents |
|---|---|---|
| Home | The games list and the scenarios | [screens/home/](screens/home/intent.md) |
| Briefing | A scenario's briefing and objectives, and the start; also the in-game briefing drawer | [screens/briefing/](screens/briefing/intent.md) |
| Game | The game screen: top bar, clock, speed control, alert strip, banners, map, notices, the rail | [screens/game/](screens/game/intent.md) |
| **[v0.4 changed]** Box details | The rail's Box tab: specs, price, gauges, history, actions, the resize confirmation; a site box's hardware (array, parts, rebuild) | [screens/box-details/](screens/box-details/intent.md) |
| **[v0.4 new]** Suppliers | The Suppliers drawer: each supplier, its repair tickets open and resolved, and a new repair ticket | [screens/suppliers/](screens/suppliers/intent.md) |
| **[v0.4 new]** Site | The rail's first tab when a site is selected: where the player is, power, network gear, the asset inventory, spares, orders, repair tickets, the shop | [screens/site/](screens/site/intent.md) |
| Costs | The rail's Costs tab: monthly cost, hosting, expenses, unbilled hosting, ledger | [screens/costs/](screens/costs/intent.md) |
| Customers and cash | The rail's Customers tab: customers, segments and accounts, signals, MRR, cash, overdraft, the next 30 days, receivables, their history | [screens/customers-and-cash/](screens/customers-and-cash/intent.md) |
| Alert rules | The rail's Alerts tab: the rules, the new-rule form, the alert log | [screens/alert-rules/](screens/alert-rules/intent.md) |
| Offers | The rail's Offers tab: open offers with their terms, effects, deadline and answer; the answered and lapsed ones | [screens/offers/](screens/offers/intent.md) |
| Result | The end-of-game result | [screens/result/](screens/result/intent.md) |
| Glossary | The term tip on every game term, and the glossary drawer | [screens/glossary/](screens/glossary/intent.md) |

## Growth Ahead

What later versions will strain in this design, so that v0.2 does not
paint them into a corner:

- **v0.6, bought monitoring.** Dots become meaningful: density for rate,
  speed for latency, colour for a hop over its threshold, as the Control
  Room exploration drew them. The "not monitored" tag then marks only
  the lines without a sensor. More metrics per box mean more gauges: the
  box on the map keeps at most three, chosen by the player, and the rest
  move to the Box tab. Alert policies and silences join the Alerts tab.
  The notices feed will need grouping at speed ("customers lost ×14 in
  the last game hour").
- **[v0.5 changed]** **v0.8, the service's software architecture.** The
  service's modules are separated from the machines they run on,
  linked by placement, and the player edits both. Editing needs an edit
  mode distinct from play, since the game keeps running. The rail's Box
  tab is where a box's configuration will grow.
- **[v0.5 new]** **The map's logical view.** At v0.8 the map gains a
  second tab: a logical (component) view of the software beside the
  physical (deployment) view of machines, sites and lines, linked by
  placement. Selecting a module shows its machine and the reverse, and a
  machine's fault greys every module placed on it.
- **[v0.5 changed]** **v0.9, scaling out.** A load balancer, more
  instances, more boxes. The map's automatic left-to-right layout holds
  for a chain of a few boxes; branching topologies and more than about
  eight boxes need either scenario-given positions or a layered layout,
  plus pan and zoom, which v0.2 leaves out.
- **[v0.5 changed]** **v0.12, regions.** The Control Room direction's region frames and
  collapsible region tiles, with numbers hidden below a zoom threshold.
- **v1.0, the post-mortem.** The result screen is designed as its first
  page: the post-mortem's timeline, causes and the hidden states revealed
  will extend it rather than replace it.
