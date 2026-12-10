# Box details: intent

> **Changes since v0.2**
> - *New:* why what an offer unlocks appears unmarked ([Exactly the Listing's Actions](#exactly-the-listings-actions))
> - *Removed:* nothing

The rail's "Box" tab: everything about the one box the player selected on
the map. The buildable structure is in [handoff.md](handoff.md); this
page says why it is shaped this way. The tab sits in the game screen's
rail ([screens/game](../game/intent.md)); the flow that moves through it
is [flows/act-on-a-box](../../flows/act-on-a-box/intent.md).

## Whose Screen It Is

**U1, the Learner** first. The tab serves U1.G1 (see why a service
fails) by putting a box's gauges and their 14-day history next to each
other: a crash in v0.2 shows only as "no data" on a gauge, and the
history is where the player sees how long the gap lasted and when it
started. It serves U1.G2 (practise trade-offs under money, time and
incomplete information) by putting the two actions v0.1 offers, restart
and resize, beside what each costs: downtime for both, and for a resize
a new monthly price, set against the box's share of the monthly cost.

**U2, the Teacher-Author**, projecting a game (U2.G3), uses the same tab
to show a class a box's history after an incident; the charts' text
summary and large range buttons are there for a reader at the back of
the room as much as for a screen reader. **U3, the Curious Player**
(U3.G1) meets real terms here (utilisation, size, locked action), each
one action from its definition.

## The Focal Point

The tab opens on what the player came for after clicking a box during an
incident: **how is it doing, and what can I do about it.** So the order
is the header (which box), the player's action in progress if there is
one, the two gauges, then the actions, before the slower reading
material (alert rules on the box, its size and price, its share of the
cost, its history).

This order is deliberate against the obvious alternative of "facts
first, actions last". When an alert has dropped the game to x1 and the
App server shows no data, the restart must be one click away without
scrolling, even at 1280×720 where the rail's tab area is short. The
history charts are the tallest part of the tab and the least urgent in
that moment, so they go last.

## Restart Is One Click, Resize Is Confirmed

Restart has no confirmation. It is the incident response: the box shows
no data, customers are leaving, and every minute of game time at x1 is a
real second the player spends reading a dialog. Its cost is written
under the button instead ("The box is down while it restarts."), so it
is never a surprise, and a restart on a healthy box is a cheap lesson in
itself: the gauges go to "no data" while it restarts, exactly as in a
crash.

Resize is confirmed because it changes the money: the spec requires the
player to see the chosen size's specs and monthly price beside the
current ones, and that the box will be down while it restarts at its new
size. The dialog shows both sizes side by side and computes no
difference: "$15.00" and "$30.00" are server figures, a "+$15.00" would
be the UI's own arithmetic. Initial focus is on Cancel, because the
dialog interrupts a running game and the safe answer must be the one a
stray Enter gives.

The dialog is the only modal on the game screen, and its backdrop covers
the alert strip. Since the game keeps running while the player reads it,
the dialog carries any firing alert inside it, with its Acknowledge: the
player is never blind to an alert because they were reading a price.

## Exactly the Listing's Actions

The actions shown are exactly the server's listing for this box, with
its labels, in its order. The UI never decides an action is available:
if the listing omits restart while the player's own resize runs, the
restart is absent, and the tab says that actions come back when the box
is up rather than showing a disabled button whose condition the UI would
have to know. The single inert "More actions locked" entry tells U1 and
U3 that the game has more than this scenario lets them do, and its term
tip says what a locked action is, without listing what they are.

**[v0.3 new]** In v0.3 the listing can grow during a game: a tech offer
the player accepts may unlock an action or a cheaper size. What it
unlocks appears in place, as one more control or one more size in the
select, with no "new" mark: the offer's effects already said in words
what accepting would unlock, and the player chose it. A mark would be
one more thing to dismiss, and a highlight would borrow the attention
the screen keeps for the player's own alerts. "More actions locked"
keeps meaning what the server says it means, against what is
available now, so it goes once nothing is locked any more.

## The Share as Two Figures

The box's share of the monthly cost is two server figures, "$15.00 of
$80.00 a month", with a bar. The bar's length is presentation drawn
from those two amounts, not a game figure. A percentage rounded for
display would be presentation too, and is left out: the two amounts
already show the share, and let the player check it against the Costs
tab.
The bar has one segment per box and one for the recurring expenses, the
selected box's segment in the selection colour, the same mark the cost
rows and the map use, so "this box" reads the same everywhere.

## Neutral Gauges, Range in Words

The two gauges are the map box's gauges at rail width, with the frame's
lowest-to-highest range also written in words under each. No colour
judges the value: a gauge turns amber only while one of the player's own
rules on it is firing. The line "Alert rules on this box" sits just
under the actions so a player who sees 88% CPU and wonders whether that
is bad is one click from saying so in a rule ("New rule on this box"
opens the rule form with this box's CPU already chosen).

## The History Chart

The history chart is specified once, in this screen's handoff, because
this is where it first appears; the costs and the customers and cash
tabs use the same chart for the business figures. Its choices:

- **Gaps are drawn as gaps, hatched,** and at coarse ranges a pixel
  column that contains any no-data minute keeps its hatch, so a
  25-minute crash is still visible in a 14-day view. The gap is the
  lesson; it must never be averaged away.
- **Percentages always run 0 to 100%.** A chart that rescales to its data
  makes 12% to 18% look like a crisis.
- **The player's own thresholds are drawn,** dashed and labelled with the
  rule id, so the history shows the line the player drew and when the
  series crossed it. Nothing else marks a level: no "healthy" band.
- **The keyboard cursor and the text summary** make the chart readable
  without sight and without a pointer; the summary also helps a teacher
  read a value to the room.
- **24 hours by default:** one working day of the customers' local time,
  long enough to show a night crash from the morning after, short enough
  that minutes are still visible.

## What Was Left Out

- **The box's state** (up, down, restarting after running out of
  memory) is not shown, as in the API: only the player's own action in
  progress is. A crashed box shows "no data".
- **No difference, no percentage, no projected bill** in the resize
  dialog or the share: every figure is the server's.
- **No action history per box** in this tab: the notices feed carries
  the action started and completed notices, and v1.0's post-mortem will
  carry the rest.
- **No configuration** of the box: v0.7's architecture editing will grow
  here.
