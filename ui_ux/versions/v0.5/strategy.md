# Strategy: arch_gm's interface

> **Changes since v0.4**
> - *New:* the map's logical view of the software beside its physical view, at v0.8 ([Growth Ahead](#growth-ahead): The map's logical view)
> - *Changed:* the later versions' numbers follow the roadmap's, which inserted the service's software architecture at v0.8; architecture editing stays at v0.8, more boxes move to v0.9, regions to v0.12 ([Growth Ahead](#growth-ahead): v0.8, the service's software architecture; v0.9, scaling out; v0.12, regions)
> - *New:* what v0.5's more boxes must make visible ([Problem Alignment](#problem-alignment): v0.5, more boxes)
> - *New:* a map of dozens of boxes on a laptop ([Context of Use](#context-of-use): A large map on a small screen)
> - *New:* columns as call depth; traffic sources as lanes ([Mental Models](#mental-models): Left to right is call depth; Lanes are whose traffic)
> - *New:* the v0.5 trade-offs ([Trade-off Analysis](#trade-off-analysis): A compact form, not a zoom; Lanes as a second view; Three hues for customers; The lanes panel in the map; Third parties are not buttons)
> - *Changed:* not monitored covers lanes and cloud object storage ([Edge-case Mapping](#edge-case-mapping): Not monitored)
> - *New:* the Read the lanes flow and the Lanes screen; the Box tab's disk and data, the Costs tab's object storage ([Flow Index](#flow-index))
> - *Changed:* v0.6 fills the lanes' reading slots; v0.9 no longer carries the large map; the durability part's place ([Growth Ahead](#growth-ahead): v0.6, bought monitoring; v0.9, scaling out; v0.5's durability part)
> - *New:* what v0.5's durability must make visible ([Problem Alignment](#problem-alignment): v0.5, durability)
> - *New:* a restore at speed ([Context of Use](#context-of-use): A restore at speed)
> - *New:* a backup is worth its restore; reported is not proved ([Mental Models](#mental-models): A backup is worth its restore; Reported is not proved)
> - *New:* the durability trade-offs ([Trade-off Analysis](#trade-off-analysis): Backups in the box's tab; The policy editor as a wide dialog; The estimate is the server's; Destination, not target)
> - *New:* a restoring box, an encrypted box, a copy not yet tested ([Edge-case Mapping](#edge-case-mapping): Restoring; Encrypted; Untested)
> - *New:* the Protect and restore flow, the Backup policy and Restore screens ([Flow Index](#flow-index))
> - *Changed:* v0.6 alerting on backups; the durability part designed ([Growth Ahead](#growth-ahead): v0.6, bought monitoring; v0.5's durability part)
> - *Removed:* nothing

The reasoning behind the browser UI that v0.2 adds to the game. The
design system is in [ui_common.css](ui_common.css) and
[motion.md](motion.md); each flow and screen has its own `intent.md` and
`handoff.md` (see the [Flow Index](#flow-index)). The product behaviour
this design serves is the v0.2 master spec
([specs/versions/v0.2/master-spec.md](../../../specs/versions/v0.2/master-spec.md)),
section 7 above all; the words are the
[lexicon](../../../docs/lexicon.md)'s.

v0.3 adds the customers and business in depth
([specs/versions/v0.3/master-spec.md](../../../specs/versions/v0.3/master-spec.md),
section 14 for the UI): several segments, contract accounts, signals,
offers, marketing pushes, cash at realistic times. The UI still holds
no rule: every figure, estimate and outlook is the server's.

v0.4 puts boxes on sites, made of parts that wear out
and fail
([specs/versions/v0.4/master-spec.md](../../../specs/versions/v0.4/master-spec.md),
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

Who the player *plays*, whoever plays, is the player
character ([specs/player-character.md](../../../specs/player-character.md)):
the technical co-founder of a small software company, who owns the
platform and its hardware, its spending and its repairs, and decides
who carries them out. The screens' "you" is that character.

Designed for, in the order of the personas document
([specs/personas.md](../../../specs/personas.md)):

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
- **v0.4, sites and hardware.** For U1.G1 and U1.G2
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
- **[v0.5 new]** **v0.5, more boxes.** For U1.G1 above all, U1.G2, and
  U3.G1 (the spec's topology and call trees, its section 17 for the
  UI):
  - **The shape is the lesson.** The map lays out any tree of boxes so
    that what every request crosses stands alone in its column: a
    single point of failure at the entry reads from the drawing.
  - **Whose traffic is this.** Every traffic source, customers' journeys,
    internal work and a third party's events, is a lane the player can
    follow box by box, and a selected box lists the lanes through it:
    someone else's traffic sharing your capacity becomes visible
    without a number.
  - **Existence, not volume.** Without monitoring a lane shows that it
    exists and its route, nothing else; its reading reads "not
    monitored" where a sensor will one day put its figures.
  - **A disk fills.** A database's data grows; its DISK gauge is the
    only warning, neutral like every gauge, and a resize too small for
    the data is refused in words.
- **[v0.5 new]** **v0.5, durability.** For U1.G2 above all, U1.G1,
  U1.G3 in part, and U3.G1 (master spec v0.5 §3, §25; the spec's data
  durability, its section 16 for the UI):
  - **Every policy shows its price before it is saved.** Space at each
    destination, money per month, egress, the load on the disks and
    lines, the restore time and the worst-case RPO, beside the data's
    tier: U1.G2's trade-off, made before the commitment, and
    over-protection seen as money spent.
  - **The restore is the point.** Restores and their tests are
    first-class: a restore's progress and end on the box, its achieved
    RPO and RTO when it ends, a copy proved or not; U1.G3's judgement
    of the tier's objectives reads from them.
  - **A loss is felt, then traced.** A data loss reaches the player as
    customers feel it and as a notice says it (U1.G1); a slow
    corruption only through customers' tickets.
  - **Hidden until tested.** Whether a backup works stays hidden until
    a test or a restore meets one of its copies; the tool's own report
    says "succeeded" either way. The persona tension (hidden
    information against unfairness) is settled by the spec: a broken
    backup is the game master's scripted event, and the estimate shows
    every cost the player can know.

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
- **Repairs at speed.** At x1,000, a 40-minute trip
  passes in under three seconds and a rebuild in half a minute; at x1
  a next-business-day repair ticket takes a real day. Consequence:
  every wait shows its end as a game-time instant beside the time
  left (a trip, an order, a rebuild, a repair ticket), the location
  chip on the map says where the player is at every moment, and the
  speed stays the player's: no hardware event changes it except
  through the player's own alert rules.
- **[v0.5 new]** **A large map on a small screen.** For U1, a v0.5 map
  may hold up to 64 boxes on a 1366×768 laptop beside a 400 px rail.
  Consequence: the map lays out by call depth and fits; when the full
  boxes would fall under the smallest readable scale it draws them in
  a compact form that keeps every alert and "no data" mark, and
  scrolls; focus and every "Open box" bring a box into view. Nothing
  essential needs a zoom.
- **[v0.5 new]** **A restore at speed.** For U1, a restore takes hours
  of game time and its pace moves with the load: at x1,000 it ends in
  under a minute, at x1 it outlasts a class. Consequence: a restore
  never holds a dialog open or claims the speed; it is a row on its box
  with an expected end marked "≈", and every step (started, paused,
  resumed, finished with its achieved RPO and RTO, failed) arrives as
  a notice the player can read after looking away.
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
  - **[v0.5 new]** **Left to right is call depth.** With call trees,
    a column is how many calls deep a box stands: the gateway, then
    the services, then their databases, as an architecture diagram
    draws tiers. A call back to an earlier column is an arc marked
    "↺": it looks like what it is, going backwards.
- **[v0.5 new]** **Lanes are whose traffic.** A learner who has seen a
  metro map reads coloured routes sharing a track; a lane is one
  traffic source's route through the boxes, and a box many lanes cross
  is a box many things need.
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
- **The map has places.** A real architecture diagram
  draws a building or a rack as a frame around its machines; the
  learner who has seen one office server room finds it here. The
  journey still reads left to right; the frames only group it. The
  network gear is part of the frame, as the switch is part of the
  room, never a box of its own.
- **Not known is not working.** A sysadmin who has not
  looked at a server does not know its disks are fine. Three words,
  three glyphs: working, failed, not known; the third never borrows
  the first's colour.
- **[v0.5 new]** **A backup is worth its restore.** At work a backup is
  judged by the restore it gives, and the trade's habit is the drill:
  restore it somewhere harmless and time it. So the restore and the
  restore test are first-class actions beside the backup, one click
  from each copy, and a copy's worth is shown as what a test has said
  of it: proved, failed test, or untested.
- **[v0.5 new]** **Reported is not proved.** A backup tool's log says
  "succeeded" when it ran, not when its copy restores; GitLab's 2017
  outage is the trade's lesson. Each run's result is shown as
  "Reported", the tool's word, and never turned into a green tick; a
  copy is never "OK" until a test proves it.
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
  - **Menus, popovers and tips.** A menu, a popover or a term tip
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
- **Suppliers in a drawer.** Repair tickets are sent
  and followed in a Suppliers drawer, one card per supplier, never in
  the Customers tab where support tickets live. A drawer, as the
  briefing and the glossary, because the rail has no room for a sixth
  tab and a supplier need not belong to a site (a cloud provider's
  support desk, later). The Site tab keeps its site's repair tickets
  as rows that open the drawer.
- **The first tab follows the selection.** The first
  rail tab shows what is selected on the map, a box or a site, and is
  labelled "Box" or "Site" accordingly. Rejected: a sixth tab (five
  tabs and two badges already fill the compact rail), and a site's
  parts repeated in every box's tab (a site may have no box).
- **The inventory in the Site tab.** The asset inventory
  is read per site, grouped by where each part is installed; a site
  box's Box tab repeats its own parts with the same rows and actions,
  so a repair starts from either. Rejected: a table of every part in
  the game (the rail cannot hold its columns).
- **Repairs inline.** A swap or an install opens a form
  on the part's row with the doers, their delays and costs, the
  default first, and one confirm. Rejected: a modal, which would hide
  the map while the game runs; a second confirmation, since the form
  itself is the review. Rebuild and going on site are one press, as
  restart, with what they cost or risk under the button; a repair
  ticket is sent from the Suppliers drawer's short form, with one
  confirm.
- **A quiet map for hardware.** The map shows a part or
  array only when it is known and not well (failed, degraded,
  rebuilding, lost, on battery, power off); working and not known stay
  in the rail. Favours U1.G1 (the map points at the cause) over
  completeness, which the Site tab gives.
- **[v0.5 new]** **A compact form, not a zoom.** A large map draws its
  boxes compact (kind, label, bare gauge bars, every state mark) and
  scrolls, dragged or by its scrollbars. Rejected: a free zoom (a
  slider, a wheel fighting the page's scroll, a keyboard trap, and text
  too small to read when zoomed out); scenario-given positions (the
  spec keeps none, and an author would have to draw every map); a
  minimap (no room at 1280×720). Favours U1 on a laptop.
- **[v0.5 new]** **Lanes as a second view.** The map's bar switches
  between Boxes and Lanes; the Lanes view draws the same layout in
  the compact form, its lines as strands. Rejected: strands always on
  (the map already carries gauges, alerts, sites and gear); lanes in a
  separate screen (a route only makes sense on the map).
- **[v0.5 new]** **Three hues for customers.** A lane's colour is
  identity, never state. Only three hues stay apart from the four
  state hues and from each other on a map, colour blindness included;
  they go to the first three customer groups (by segment, or by
  journey), the rest share "Other customers", and internal traffic and
  third parties are told by pattern in a neutral ink. A line carries
  at most six strands, so the view scales by aggregation with no lane
  ceiling. Rejected: a hue per lane, which past eight cannot be told
  apart and collides with the alert's amber. Any one lane is found by
  showing its route.
- **[v0.5 new]** **The lanes panel in the map.** The list of lanes is
  docked at the map's left in the Lanes view and collapses. Rejected:
  a sixth rail tab (no room at compact) and a drawer (it would cover
  the routes it lists).
- **[v0.5 new]** **Third parties are not buttons.** At v0.5 the player
  has no action on a third party and its lost events are hidden; a
  node that opened nothing would be a dead end. Its lanes are in the
  panel.
- **[v0.5 new]** **Backups in the box's tab.** A box's backups (its
  data's tiers, its policies, their runs and copies, the restore) are
  read in the Box tab of the box holding what a policy copies; the map
  shows only a restore's or a test's row and an encrypted box.
  Rejected: a sixth rail tab for every policy (five tabs already share
  the rail's width at compact) and a mark per policy on the map (a
  backup is checked, not watched). The cost: no screen shows every
  policy at once, the 3-2-1 rule at a glance; the owner places that
  overview in v0.6. Favours U1's path from a box to its protection.
- **[v0.5 new]** **The policy editor as a wide dialog.** A policy has
  up to a dozen settings and an estimate that must stay beside them,
  so it is a wide modal dialog: the settings on the left in the spec's
  order, the estimate and the tier on the right, and a strip of the
  estimate in its foot that every scroll keeps in view. Settings that
  cannot apply are absent, not disabled. Rejected: a form inside the
  Box tab (400 px leaves no room for the estimate beside the
  settings) and a step-by-step wizard (the trade-off is seeing every
  setting move the price at once).
- **[v0.5 new]** **The estimate is the server's.** The UI computes no
  game figure, so the estimate is requested from the server as the
  settings change and shown line by line, marked "≈ estimate", the
  worst-case RPO and restore time beside the tier's targets with "✓
  within the target" or "△ over the target", a comparison of two
  server figures. Over-protection shows in the money, never as a
  warning: protecting more than the tier asks is a choice, not an
  error.
- **[v0.5 new]** **Destination, not target.** The spec's `where`
  names "targets"; on screen they are destinations, and "target" is
  kept for a tier's RPO and RTO, so one dialog never uses one word for
  two things.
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
- **[v0.5 changed]** **Not monitored.** Something no sensor gives the
  player (every line in v0.2; from v0.5 every lane's reading and cloud
  object storage, which no basic sensor reads) is tagged "not
  monitored" with the ⊘ glyph.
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
- **[v0.5 new]** **Restoring.** A box a restore or a restore test
  writes into shows it as an action in progress does: a row on the
  map ("○ Restoring · ≈ ends 14:20", "○ Testing a copy"), the phase
  and progress in the Box tab, an end marked "≈" because it moves with
  the load, and "paused" with no reason while it waits. Restart and
  resize are not offered on a `restoring` box.
- **[v0.5 new]** **Encrypted.** A box ransomware encrypted shows "◆
  Encrypted" as a known trouble, steady, and the Box tab says what
  brings it back (its image restored, or a reinstall); a restart is
  not offered.
- **[v0.5 new]** **Untested.** Whether a copy is usable is hidden until
  a test or a restore meets it, as every hidden figure is: the copy
  reads "○ UNTESTED", never "OK", and a run reads as its report says.
  A broken backup is known only once a test or a restore has met it: its
  notice says so, and every policy concerned keeps the mark until it is
  saved again.
- **Not known.** A part's status, an array's state or a
  site's power the player cannot see (the site unattended and no
  hardware sensor reaching it) reads "? NOT KNOWN" in a dashed neutral
  chip: never "working", never blank, and never a "no data" hatch,
  which stays a metric's.
- **Waiting on a supplier.** An order in transit, a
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
| Repair hardware | Go on site, order parts, swap or install a part with a chosen doer, rebuild an array, open a repair ticket, and read each outcome | [flows/repair-hardware/](flows/repair-hardware/intent.md) |
| **[v0.5 new]** Read the lanes | Switch to the Lanes view, regroup the colours, show a lane's route, see the lanes through a box | [flows/read-the-lanes/](flows/read-the-lanes/intent.md) |
| **[v0.5 new]** Protect and restore | Set a backup policy against its estimate and the data's tier, back up now, test a copy, restore a data or a box's image, and read each outcome | [flows/protect-and-restore/](flows/protect-and-restore/intent.md) |

| Screen | What | Documents |
|---|---|---|
| Home | The games list and the scenarios | [screens/home/](screens/home/intent.md) |
| Briefing | A scenario's briefing and objectives, and the start; also the in-game briefing drawer | [screens/briefing/](screens/briefing/intent.md) |
| **[v0.5 changed]** Game | The game screen: top bar, clock, speed control, alert strip, banners, the map (any tree of boxes, third parties, its bar, a restore's and an encrypted box's rows), notices (the durability notices too), the rail | [screens/game/](screens/game/intent.md) |
| **[v0.5 new]** Lanes | The map's Lanes view: strands, the lanes panel, a route shown, the lanes through a box | [screens/lanes/](screens/lanes/intent.md) |
| **[v0.5 changed]** Box details | The rail's Box tab: specs, price, gauges (disk usage too), its data, its backups (tiers, policies, runs, copies, the restore), history, actions, the resize confirmation; a site box's hardware (array, parts, rebuild) | [screens/box-details/](screens/box-details/intent.md) |
| **[v0.5 new]** Backup policy | The policy editor dialog: a policy's settings, its live estimate beside the data's tier, save and delete | [screens/backup-policy/](screens/backup-policy/intent.md) |
| **[v0.5 new]** Restore | The restore dialog: what, which copy or point in time, the mode, into this box or a test into another, and what it will do | [screens/restore/](screens/restore/intent.md) |
| Suppliers | The Suppliers drawer: each supplier, its repair tickets open and resolved, and a new repair ticket | [screens/suppliers/](screens/suppliers/intent.md) |
| Site | The rail's first tab when a site is selected: where the player is, power, network gear, the asset inventory, spares, orders, repair tickets, the shop | [screens/site/](screens/site/intent.md) |
| **[v0.5 changed]** Costs | The rail's Costs tab: monthly cost, hosting (object storage billed per GB too), expenses, unbilled hosting, ledger (storage, egress and courier lines too) | [screens/costs/](screens/costs/intent.md) |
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
  **[v0.5 new]** The lanes panel's reading slots, "⊘ not monitored"
  until then, are where a lane sensor's figures go, and a strand's
  width and dots may carry them; which sensor reveals what is still
  the spec's to settle.
  The notices feed will need grouping at speed ("customers lost ×14 in
  the last game hour").
  **[v0.5 new]** Alerting on backups: a rule on a run's failure, a
  continuous backup's shipping, a copy's age or a disk's busy share
  (`<box>.io`) belongs to v0.6's sensors and joins the Alerts tab; the
  backups part's "Reported" column and the notices are where it
  starts from.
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
- **[v0.5 changed]** **v0.9, scaling out.** A load balancer and more
  instances of a box. v0.5's layered layout and compact form carry the
  larger map; a load balancer's lanes, split across instances, are
  what colouring by journey prepares.
- **[v0.5 new]** **v0.5's durability part.** Designed: each box's Box
  tab holds its backups after its actions, the policy editor and the
  restore are dialogs, and a restore shows on the map as the box's row
  in progress. What it will strain: v0.6's overview of every policy
  and copy (the 3-2-1 rule at a glance), which needs a home outside
  the five rail tabs, and more destinations, kinds and regions as later versions bring them.
- **[v0.5 changed]** **v0.12, regions.** The Control Room direction's region frames and
  collapsible region tiles, with numbers hidden below a zoom threshold.
- **v1.0, the post-mortem.** The result screen is designed as its first
  page: the post-mortem's timeline, causes and the hidden states revealed
  will extend it rather than replace it.
