# Game screen: intent

> **Changes since v0.5**
> - *New:* the third view, and what the map shows of the pins ([Observability on the Screen](#observability-on-the-screen))
> - *Changed:* the one loud thing is a critical alert ([The Focal Point](#the-focal-point)); the first tab shown ([Progressive Disclosure](#progressive-disclosure)); the bar folds below wide ([The Top Bar's Width](#the-top-bars-width)); the rail's tabs ([What Was Demoted](#what-was-demoted))
> - *Changed:* words that follow from the above ([Modes and Honesty](#modes-and-honesty); [Sites and Hardware](#sites-and-hardware); [More Boxes](#more-boxes); [Observability on the Screen](#observability-on-the-screen))
> - *Removed:* the [opening on the Alerts tab](../../versions/v0.5/screens/game/intent.md#progressive-disclosure)

The screen a game is played on, and the one a teacher projects. The
buildable structure is in [handoff.md](handoff.md); the policy it
applies is in [strategy.md](../../strategy.md).

## Whom It Serves

It serves U1, the Learner, first: U1.G1 (see why a service fails: the
cause, and what customers felt) and U1.G2 (practise trade-offs under
money, time and incomplete information). Everything the lesson needs is
on this one screen at 1280×720, with nothing essential below the fold:
the architecture on the map, the money and the customers in the rail,
the clock and the speed in the top bar, the player's alerts across the
top, and the game's notices under the map.

U2, the Teacher-Author, is served for U2.G3 (show a game to a group):
the Projection toggle on the top bar, the watching mode for a game
played elsewhere, and a screen that stays readable when nobody touches
it. U3, the Curious Player, is served for U3.G1 (a game that explains
itself) by the term tips on the panels' headings, the Terms drawer, and
notices that say why customers left.

## The Focal Point

The map is the focal point: it takes the screen's largest area, on the
left where reading starts, because the architecture is what the player
acts on.

Its boxes are neutral by default (dark panels, grey
gauges); nothing on the map is coloured unless the player made it so
with an alert rule or selected it, or, in a game with sites, the
server reports a known hardware trouble there (a failed switch, line
or UPS, a degraded or lost array, a site on battery or without power).
That restraint is what lets the one loud thing work.

**[v0.6 changed]** The one loud thing is a critical alert firing. It takes a solid amber row
across the full width under the top bar, pulses three times with its
box, and holds the speed at x1. It is the moment the game claims a
student's attention after they looked away (U1's class interruptions),
and it is designed to be the only such moment: a notice never claims
attention, the speed control shows the drop by its state and words
rather than by moving, and the tab title shows a count rather than
blinking.

## Hierarchy

Top to bottom, the screen answers "when am I, how fast, and is anything
wrong" before "what does it look like":

- **The top bar** carries time and speed, because both change the
  meaning of everything under them. The clock's main line is the UTC
  game instant with its weekday (customers' business hours are a
  weekday matter); the segments' local times sit under it because a
  crash at 03:00 local is a different lesson from one at 10:00. The
  start and end dates, with a thin progress line, answer "how long is
  left" without a countdown figure the UI would have to compute.
- **The speed control** shows what the player asked for and what the
  machine delivered, side by side, with the reason for the last forced
  change under them. A student who comes back to find the game at x1
  reads why in one line.
- **The banners** say what kind of session this is (watching, ended,
  connection trouble) before the player reads any figure, because each
  of them changes whether the figures are live or the controls work.
- **The alert strip** comes next, above the map, never covered by a
  drawer: an alert the player set is always one action from
  Acknowledge.
- **The rail's summary and objectives** are fixed at the top of the
  rail. Only what customers feel counts, so customers, MRR and cash are
  always visible, never behind a tab. The monthly cost sits beside them
  so the two sides of the business read together.

## What Was Demoted

- **The notices** sit in a fixed strip under the map, quiet: outlined
  chips, no motion, no live region. They are the game's lagging
  indicator (customers left an hour after the crash), and they must be
  there when the student looks, not interrupt them. Only critical
  notices are read out to a screen reader, because at x10,000 the
  others would be a flood.
- **[v0.6 changed]** **The dots** on the lines are decoration, and say so: a neutral
  colour, a fixed tempo, a "not monitored" tag on every line that carries
  calls. A student
  must not read health into them.
- **[v0.6 changed]** **The detail panels** (box, costs, customers,
  offers) share one tabbed area. A box selected on the map
  opens its details; the tabs just under the summary are the way into
  each panel, so the summary's figures stay plain figures. The
  objectives above the tabs keep their place even when offers add
  some: past about four rows their list scrolls on its own rather than
  push the tabs down at 1280×720.
- **The game id** is small under the title: a teacher needs it to talk
  about a game, a student rarely.

## Progressive Disclosure

The definitions are one action away, never on screen by default: a
term tip on each panel's heading, and the Terms drawer for all of
them. The summary's figures are not buttons, because their labels are
terms and a tip trigger cannot sit inside a button; the tabs just below
already lead to each panel, so a second way in would only cost the
labels their definitions.

The map carries no term trigger inside its drawing: a trigger on each
box and line would add tab stops between the player and the boxes. Its
words are defined in one key line under it, which is also where a
student who wonders what "⊘" means looks first.

**[v0.6 changed]** The first tab shown on entering a game is Customers,
since customers are what everything else protects. A new student's first
useful act is setting an alert rule, so while the game has none the
Observability option says "no alert set". The nudge names no scenario's
answer, and does not take the map away on arrival.

Before either, a game entered while an offer is open
opens on the Offers tab. An offer has a deadline in game time, which
runs out in seconds at x10,000; a student who comes back to a game
must meet the open question first, not find it later behind a badge.
A reload in the same browser tab keeps the tab the player chose.

## Several Segments

v0.3 brings up to eight segments, self-serve and
contract, onto one map. They stack in the first column in the player
view's order, and their lines join one trunk into the server, with one
arrow and one "not monitored" tag. Straight lines from eight nodes
into one point would be steep, cross the column gap at different
angles and collide their tags; the trunk keeps the map's grammar of
right-angled, left-to-right flow, and says the true thing: every
segment's requests reach the same server. One segment keeps v0.2's
straight line exactly, so a v0.2 scenario draws the same map.

Each segment node says its kind ("SELF-SERVE", "CONTRACT") and what
it counts ("10 customers", "3 accounts"), because the two kinds are
different businesses: a bakery leaves at any time, an accounting firm
only at its renewal, and a student (U1.G1) reading why customers left
needs to know which.

Support tickets and MRR stay off the map, in the
Customers tab: the map is the architecture, and a figure on it would
compete with the gauges the player acts on.

A segment an offer activates appears in one step: the map is laid out
again, without motion, and the `segment_activated` notice says what
happened. A pulse would borrow the firing alert's one loud treatment
for news the player chose by accepting the offer.

## Offers Arrive Quietly

An offer is the game's, not the player's: it is news
with a deadline, not a problem the player asked to be told about. So
it claims no more than the drop to x1 the server makes: a reason line
under the speed ("Dropped to x1: an offer arrived."), a notice with a
"Read the offer" link, and an outlined "◇ 1" on the Offers tab. The
tab never switches by itself, as for alerts, and nothing pulses. The
firing alert stays the one loud thing on the screen: a solid row, a
pulse, a held speed. A student who sees amber knows it is their own
alert, and one who sees the outlined diamond knows a deal is waiting.

The offer has a tab of its own rather than a strip or a dialog. A
strip under the alert strip would compete with the alert for the top
of the screen and cost the map height at 1280×720; a dialog would
block a game that keeps running. In the rail, the offer waits beside
the business it affects, and stays there as a record once answered.

## Modes and Honesty

The screen has one layout and several modes, and every mode is
truthful about what the player can do. Watching removes the controls
that change the game instead of greying them: a watcher who sees a
disabled Acknowledge wonders why; one who sees none understands that
they are watching. Reconnecting does the opposite: the controls stay in
place, marked unavailable with the reason, because they will be back in
seconds and the player's hand is already on them.

**[v0.6 changed]** The screen never shows a state the player cannot see. A box that
crashed is not marked "down"; its gauges say "stopped" and nothing
else, as v0.1 teaches. A box's own state appears only while the
player's own restart or resize is running on it.

**[v0.6 changed]** With no game to show (the game is not found, or its state could not
be read at all) the screen drops the rail and the notices strip and
keeps only the message and the way out. Their usual stand-ins would
lie: "stopped" means a live game that lost a reading, a skeleton means a
read on its way. An empty rail frame was rejected too: it still draws
the shape of a game, and its landmark would be announced with nothing
in it.

A stat shown while the connection is down says "last known" on its
own label rather than once for the whole summary, so each figure,
read alone, says it may be old. In the narrow rail that label wraps to
two lines; the state lasts only until the connection returns, so the
uneven rows are accepted.

## The Top Bar's Width

The top bar holds a product mark, the title, a clock whose main line
is about thirty monospaced characters, a six-option speed control, the
readout column and the buttons, and at the smallest supported width it
has no room to spare. It fits by folding, not by shrinking type
throughout, because Projection cannot afford smaller type:

- the scenario title is itself the button that opens the briefing, so
  the briefing costs no button of its own, and the title a student
  already looks at is where the scenario's text is;
- the clock's main line is one type step smaller below the wide range,
  and the speed readout takes two short lines instead of one long one;
- **[v0.6 changed]** below the wide range
  the product mark goes (Leave game and the browser still lead home),
  and "Terms" and "Projection", rarely used mid-game, fold into one
  "View" menu: once the speed is held and its reason shows, the unfolded
  bar leaves the title no room at the standard width;
- "Leave game" is never folded: it is the only way to stop the clock.

The handoff's acceptance is that the bar fits on one line without
overlap at the smallest supported width, at the design size and at the
wide range, in both display modes.

## Projection

Projection mode keeps the layout and scales type and strokes up, so a
teacher who switches it on mid-lesson loses no place. Below the wide
range the top bar drops what the back row cannot read anyway (the game
id, the second segment's local time) and moves the speed reason line
into a tip on the readout, where a screen reader still reads it; it
keeps time, speed and the buttons. The toggle is remembered per
browser, because a classroom laptop is a classroom laptop for every
game.

## Sites and Hardware

v0.4 puts boxes on sites, made of parts that fail, and
asks U1, the Learner, to find the cause of an outage that is now
physical as often as it is load (U1.G1), and to choose between paying
for hands, travelling and waiting (U1.G2).

**Why frames.** A site is a failure domain: one switch, one line, one
power feed under everything in it. Drawing each site as a frame round
its boxes lets the learner read that at a glance: when the office's
line goes, everything inside the office frame goes with it, and the
cloud frame beside it does not. A real architecture diagram draws a
building or a rack the same way, so the shape is one the learner will
meet again. The journey still reads left to right; the frames only
group it, and a game without sites keeps v0.3's map untouched.

**Why gear is not a node.** A switch, an internet line and a UPS are
not steps a request takes: they are what the site stands on. Drawn as
boxes with lines, they would make the journey longer than it is and
invite the learner to read them as services. As chips in the frame's
head they belong to the site, as the switch belongs to the room, and
no line runs to them.

**[v0.6 changed]** **Why the map stays quiet about hardware.** The map shows a part, an
array or the power only when the server knows it is in trouble:
failed, degraded, rebuilding, lost, on battery, off. Working and not
known look alike there, and the Site tab tells them apart. A map that
showed every part's status would drown the one red chip that points
at the cause, and a map that coloured "not known" would teach that
looking is the same as knowing. Above all, the map never hints at what
the player cannot see: a box nobody can reach and a box that is down
both say "stopped", as a sysadmin far from the building would see
them.

**Why the location is always on screen.** Where the player is decides
what a repair costs and how long it takes: on site, a swap is at once;
anywhere else, it waits for a trip, remote hands or a contractor. Once
on a site, the player stays there until they go to another, so the
chip names a place for the rest of the game. At
x1,000 a forty-minute trip passes in seconds, so the chip at the map's
top left says where the player is, or where they are going and when
they arrive, without a click, and the "you are here" mark on the frame
ties it to the place.

**[v0.6 changed]** **Why the first tab follows the selection.** The rail holds its tabs at
compact width with little to spare; a "Site" tab beside "Box" would
be empty half the time, and a site may have no box to hang its parts on. So the
first tab shows whatever is selected on the map, and its label says
which: "Box" or "Site". One thing selected at a time keeps the rail's
answer to "what am I looking at" single.

**[v0.6 changed]** **Why the suppliers are a drawer.** Repair tickets go to the
company's suppliers (the landlord, the ISP, a vendor under a support
contract), and the Suppliers drawer is the one place the player sends
them and follows them to their outcome. It is a drawer, opened from
the top bar, a part row's "Open repair ticket", a repair ticket row
and the repair ticket notices, rather than a rail tab: a supplier is not a thing on the map to
select, so a tab that follows the selection cannot hold it. Kept only
in the Site tab, repair tickets would be split by site and would have
nowhere to go once a supplier has no site, as a cloud provider's
support desk will not. As the briefing and the glossary do, the drawer
leaves the game running beside it, so a player waiting on the ISP
still sees the alert strip and the clock.

## More Boxes

At v0.5 the map can hold dozens of boxes in trees, with
several entry boxes, third parties, cycles and new kinds. The map
keeps its one promise, left to right is the order requests reach the
boxes, by making a column a call depth rather than a step: the gateway
stands alone in the first column of boxes, the services after it, the
databases last, and the lesson of a single point of failure at the
entry is the shape of the drawing before any number. A call back to an
earlier column is drawn as an arc over the boxes with "↺": a circular
dependency should look like something that goes backwards.

**[v0.6 changed]** The map stays a picture of the architecture, so its layout still
depends on nothing that happens in the game. It does not zoom: a
zoomed-out console of tiny boxes and unreadable text helps nobody, and
free zoom brings a slider, a wheel that fights the page's scrolling and
a keyboard trap. Instead a large map draws its boxes in a compact form,
label and bare gauge bars, which keeps every alert and "stopped" mark
visible, and scrolls; the player can choose the full form and pan.
Every number a compact box hides is in its accessible name and one
click away in the Box tab.

Third parties stand with the segments, outside the service, because
they are traffic sources too: the learner sees that someone else's
events enter by the same gateway as the customers. They are not
buttons: the player has nothing to do with them at v0.5.

Which traffic crosses which box is the Lanes view's
([screens/lanes](../lanes/intent.md)), a second view of the same map
rather than more marks on this one, which already carries gauges,
alerts, sites and their gear.

## Observability on the Screen

**[v0.6 new]** The observability window takes the map's place rather than
the rail's or a dialog's
([screens/observability](../observability/intent.md) says why). For this
screen it means three things.

**[v0.6 changed]** **What stays is chosen.** The strip, the speed, the notices and the rail
stay, so nothing the game says is missed while reading graphs. The map
goes, and the window's list of boxes carries its alert marks meanwhile.

**[v0.6 changed]** **The map shows what the player pinned.** A box's three figures are the
ones pinned for it, by default the three it always showed. A figure that
is not a share, such as a response time, is written without a bar: a bar
needs a full mark, and nobody can say what a full response time is.

**[v0.6 changed]** **A warning is quiet everywhere.** A thin edge and "!" on the box, one
line in the strip, no pulse. If every warning looked like a crash, a
crash would look like a warning.

## Durability on the Map

Backups are read in the Box tab of the box holding what
they copy; the map carries almost none of it. A policy, a run and a
copy are not states of the service: the service runs the same whether
last night's backup worked or not, and a map that drew a mark per
policy would add a third layer to gauges, alerts and sites for
something the player checks, not watches. What reaches the map is what
changes whether a box serves: a restore writing into it, a test
borrowing it, and ransomware's encryption.

So a restore is a row on its box, like a rebuild: "○ Restoring · ≈
ends 14:20". Its end carries "≈" because, unlike a rebuild's, it is an
estimate that moves with the load on the disks and lines the restore
uses; a learner who watches it slip while the backups run at the same
hour has met the lesson that a restore competes for the same
resources. A test into a box reads "Testing a copy", never
"Restoring", so nobody mistakes a drill for an incident. An encrypted
box reads "◆ Encrypted", steady, in the place a lost array takes: the
same family of known trouble, with no end, because only the player's
restore or reinstall ends it.

The notices carry the rest, worded as the backup tool reports: a run
that failed says why, a run that "succeeded" says nothing, and the
broken backup appears only when a test or a restore meets one of its
copies. The design never tells the player a backup is broken earlier
than the game does: a backup is worth what its restore proves, and
the notice that reveals one is where that lesson lands. A slow
corruption raises nothing at all, on purpose: customers' support
tickets are its only sign, as they are at work.
