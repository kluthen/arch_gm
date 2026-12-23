# Observability window: intent

> **New in v0.6.**

The window where the player sees what their monitoring sees. The
buildable structure is in [handoff.md](handoff.md).

## Whom It Serves

**U1, the Learner, first.** U1.G1 (see why a service fails) needs graphs
read against each other: the database's disk busy while its processor is
calm, response times rising an hour before customers complain. U1.G2
(practise trade-offs under money, time and incomplete information) is in
what is missing: seeing more is a choice with a price, and what one
chose to watch can go dark. **U3, the Curious Player** (U3.G1, a game
that explains itself), needs each graph to say in plain words what it
answers. **U2, the Teacher-Author** (U2.G3, show a game to a group),
projects it and points at two graphs over the same hour.

## Why a View in the Map's Place

The owner asked for a window apart from the side column. Graphs need
width: the rail holds one at a time. The map's region is the one place
wide enough at the smallest laptop, and it already switches between
Boxes and Lanes, so the window is a third view on a switch the player
knows. Beside it, the rail shows the box's pinned graphs change as the
player pins them; under it, the notices keep saying what customers felt;
over it, the alert strip still wakes them.

What it costs is the map: the player cannot see both. The list of boxes
stands in for it, in the map's own order and with its alert marks, and a
box chosen in one is chosen in the other.

Rejected:

- **A drawer over the map.** One column of graphs, and it covers half of
  what it leaves.
- **A dialog.** It blocks a game that has no pause.
- **A sixth rail tab.** No room, and it is the side column the owner
  asked to leave.
- **A separate browser tab.** Two places to watch on one laptop, with
  the alert strip and the speed control in the other one.
- **A button in the top bar.** That bar is full.

## The Focal Point

A box's graphs, over the same stretch of time. One range and one cursor
for all of them is the point: the question is rarely "what is the CPU?"
but "what else moved when the CPU did?". Everything a graph leads to is
on it: pin it, set an alert, see the alerts already there.

"All boxes" answers the other question, "which box?", with a table: the
only form that still reads at the largest map. It is not sorted, because
a row that moves at x10,000 cannot be clicked.

## Pinning

The side column keeps what the player decided matters for this box,
three graphs at most. Choosing three of ten is itself U1.G2's exercise.

**One choice, two places.** The box on the map shows the same figures it
shows in the side column. A second choice for the map would be one more
setting to understand, and a map at its size limit has room for exactly
three. The default is what the map shows today, so nothing changes until
the player chooses.

**A default that respects a choice.** Making a selection the default
reaches every box that has none of its own. Overwriting the others is a
separate button that names them first: losing a selection made box by box
should never be a side effect.

**In the browser, not the game.** Pins change nothing in the game, so
they are not an action, are not in the save, and work while watching. A
player on another computer starts from the default again: a small loss
for a lighter rule.

## Not Monitored Is Not Broken

What the player does not monitor is named, once, under what they do. No
empty graphs, no padlocks: U1 should wonder what response times look
like, not feel sold to. And a figure that stopped says "stopped",
whatever stopped it. Three crashed boxes, a dead switch and dead
monitoring look the same on purpose; that everything went quiet together
is the clue, and noticing it is the lesson. Monitoring the player buys
runs on one of their boxes and watches those it has a path to, so this
will happen: the screens must stay calm and legible with twenty figures
stopped, and say nothing the player could work out. Where the monitoring
runs is written where it is installed, in the Monitoring section, for the
player who thinks to look.

## What Was Left Out

- **Dashboards the player composes.** Pins do that at a size a learner
  can use; several boxes' graphs on one page may come later.
- **Pins for a line or a journey.** A pin belongs to a box.
- **Sorting, suggested thresholds, a health colour.** The game never
  judges a figure for the player.
- **Percentiles.** The engine has averages; the question says so.
- **What logs say.** Counts only, until a later version.
