# Act on a box: intent

> **Changes since v0.3**
> - *New:* why a site box's restart from afar may fail without saying why, and why it has no resize ([A Site Box From Afar](#a-site-box-from-afar))
> - *New:* a site selected in place of a box ([Selection Opens the Box Tab](#selection-opens-the-box-tab))
> - *Changed:* architecture editing is now v0.8's, the service's software architecture, after the roadmap inserted versions at v0.7 and v0.8 ([Branches Considered](#branches-considered): Actions on the map box itself)
> - *Removed:* nothing

The player selects a box, reads its details and history, restarts it or
resizes it, watches the action run to completion, and deselects it. The
steps and routing are in [handoff.md](handoff.md); the screens it
crosses are [screens/game](../../screens/game/intent.md) (the map and the
rail) and [screens/box-details](../../screens/box-details/intent.md) (the
rail's Box tab and the resize confirmation).

## Whose Flow It Is

**U1, the Learner** first. This is the one flow in v0.2 where the player
changes the architecture's state, so it carries both halves of the
lesson:

- **U1.G1, see why a service fails.** The player reaches this flow most
  often after an alert of their own: "app-nodata" fires, the game drops
  to x1, the App server's gauges show "no data". Selecting the box shows
  the history with the gap and when it began; restarting it is the fix;
  the notices then say whether customers left.
- **U1.G2, practise trade-offs under money, time and incomplete
  information.** A restart costs downtime; a resize costs downtime now
  and a higher price every month. The player never sees whether the box
  was really down: they decide from "no data", as an on-call engineer
  does.

**U2, the Teacher-Author**, projecting a game (U2.G3), walks a class
through the same steps; the read side of the flow (select, read the
history) works the same in a watched game, where the actions are absent.
**U3, the Curious Player** (U3.G1) can act without knowing the trade's
words: the restart's cost is written under its button, and the resize
dialog says what will happen.

## Selection Opens the Box Tab

Selecting a box opens the rail's Box tab, whatever tab was open: a
player who clicks a box wants that box. The selection also marks the
box's row in the cost panel, so the map and the bill agree on "this
box". The game opens with no box selected, so the rail's first view is
the business and not an arbitrary box.

**[v0.4 new]** The selection holds a box or a site, one at a time: the
first tab follows it and is labelled "Box" or "Site", so selecting a
site frame's head on the map gives the site's parts and repairs
([flows/repair-hardware](../repair-hardware/intent.md)) without a sixth
tab. Two selections at once would leave the player asking which one the
tab shows.

Focus stays on the map after a selection. A keyboard player moving
through the boxes with the map's keys can select one, glance at the
rail, and move to the next box without being pulled into the rail; the
rail is one Tab key away. Deselecting is Escape or a second click on the
same box, both of which a player tries first, plus a visible "Deselect"
button for those who would not guess either.

## Restart Fast, Resize Deliberately

The two actions are asymmetric on purpose. A restart is the incident
response and is sent on one click, with its downtime written under the
button. A resize changes the monthly price, so it goes through a
confirmation that shows the current and the chosen size side by side,
with Cancel focused. The resize is the decision a student should make
slowly; the restart is the one they should make fast. The flow makes
the fast one fast.

## The Action's Progress Is the Only Box State Shown

Once the server accepts an action, the Box tab shows "Restarting · up at
10:42:30 UTC" and the map box shows "Restarting", each with a progress
bar that moves only as game time moves. The map keeps only the word
because a box at compact width or in Projection mode has no room for
the time; the time is one selection away, and in the box's accessible
name. This is the one state of a box the player may
see, because the player caused it. A crash is never announced; an
action the player started is always. The game's own notices ("action
started", "action completed") record the action in the notices feed, so
a player who looked away finds it there.

## Refusals Stay Where They Happened

A refused action (another action already pending on the box, an action
the listing no longer has, a game that ended) is shown in words under
the control that sent it, and never retried. The UI never decides on
its own that an action is available: it shows the listing, and when the
server says no, it says why, then re-reads the listing so what is shown
is again what the server allows.

## A Site Box From Afar

**[v0.4 new]** A box on a site is reached through its site's power,
switch and internet line. Restarted from afar, it may not answer, and
the notice then says only "Could not reach App server.": the same words
whether the box is unreachable, without power, without a working power
supply or with its array lost. This is the lesson of unreachable versus
down: from afar the two look the same, on the gauges as on a restart,
and going on site is how the player tells them apart. On site, a
restart is done by hand, and a box down for a failed part boots and
goes back down: a restart clears a crash, not its cause. A site box is
the company's own machine, so it has no resize: the UI offers none
because the listing offers none.

## Branches Considered

- **A confirmation for restart too.** Rejected: at x1 during an incident
  each second of reading is a game second of outage, and the restart's
  cost fits in one sentence under the button.
- **[v0.4 changed]** **Actions on the map box itself.** Rejected for v0.2: the map box is
  small, already holds two gauges, and v0.8's editing will need that
  space; the rail is where actions live.
- **Focus moving into the rail on selection.** Rejected: it breaks
  moving through the boxes by keyboard, and screen-reader users hear the
  selection announced anyway.
- **Keeping the selection after leaving the game.** Not kept: selection
  is a view state, and a resumed game starts with no box selected, like
  a new one.
