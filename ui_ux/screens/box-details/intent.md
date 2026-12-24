# Box details: intent

> **Changes since v0.5**
> - *New:* why three pinned graphs replace the gauges and history ([Pinned Graphs, Three at Most](#pinned-graphs-three-at-most))
> - *Changed:* the focal point ([The Focal Point](#the-focal-point)); how thresholds and error rates are drawn ([The History Chart](#the-history-chart))
> - *Changed:* words that follow from the above ([Whose Screen It Is](#whose-screen-it-is); [The Focal Point](#the-focal-point); [Restart Is One Click, Resize Is Confirmed](#restart-is-one-click-resize-is-confirmed); [Pinned Graphs, Three at Most](#pinned-graphs-three-at-most); [The History Chart](#the-history-chart); [Disk and Data](#disk-and-data); [Backups](#backups); [A Site Box's Hardware](#a-site-boxs-hardware); [What Was Left Out](#what-was-left-out))
> - *Removed:* [Neutral Gauges, Range in Words](../../versions/v0.5/screens/box-details/intent.md#neutral-gauges-range-in-words)

The rail's "Box" tab: everything about the one box the player selected on
the map. The buildable structure is in [handoff.md](handoff.md); this
page says why it is shaped this way. The tab sits in the game screen's
rail ([screens/game](../game/intent.md)); the flow that moves through it
is [flows/act-on-a-box](../../flows/act-on-a-box/intent.md).

## Whose Screen It Is

**[v0.6 changed]** **U1, the Learner** first. The tab serves U1.G1 (see why a service
fails) by keeping at the top the graphs the player chose for this box,
each a value and its recent past: a crash shows only as "stopped", and
the graph is where the player sees how long the gap lasted and when it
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

**[v0.6 changed]** The tab opens on what the player came for after clicking a box during an
incident: **how is it doing, and what can I do about it.** So the order
is the header (which box), the player's action in progress if there is
one, its pinned graphs, then the actions, before the slower reading
material (alert rules on the box, its size and price, its share of the
cost).

**[v0.6 changed]** This order is deliberate against the obvious alternative of "facts
first, actions last". When an alert has dropped the game to x1 and the
App server reads "stopped", the restart must be one click away without
scrolling, even at 1280×720 where the rail's tab area is short.
**[v0.6 changed]** The pinned graphs are therefore small, without axis or
cursor: they say "is it moving, and since when?", and one press on a name
opens the full graph in the observability window.

**[v0.6 changed]** A box on a site adds its hardware between the pinned graphs
and the actions. On a site box the cause of a stopped figure is often a part
(a failed power supply, a lost array), and a restart clears a crash, not
its cause: the part rows, the array and the rebuild are what the player
needs to read before pressing restart. The price is that restart may sit
below the fold at 1280×720 for a site box; a cloud box keeps
v0.3's order and its restart above the fold.

## A Site Box's Hardware

A box on a site is made of parts: an array of disks and
one or two power supplies. This section says why the Box tab shows them
and how.

**[v0.6 changed]** **Its own parts, here and in the Site tab.** The asset inventory is
read per site, in the Site tab, because a site has parts no box owns
(its switch, its line, its UPS) and may have no box at all. But U1,
the Learner, arrives at a failing box from the map (U1.G1, see why a
service fails): the box reads "stopped", the player selects it, and the
reason is one of its own disks or power supplies. Sending them to
another tab to find it would break the path from symptom to cause. So
the Box tab repeats the box's own parts with the Site tab's very rows
and actions, specified once there, and a repair starts from either.
"Open site" is there for the rest: the spares, the orders, the repair
tickets and the shop.

**Rebuild is one press.** Rebuilding an array books no money and is the
incident response, as restart is: a confirmation would only cost real
seconds at x1. What it risks is written under the button instead, as
the lexicon and the spec put it: a rebuild takes hours, reads every
other disk, and a failure or an unreadable sector during it can lose
the array. That sentence is the lesson about mirrored disks U1.G2
(practise trade-offs under incomplete information) is meant to meet,
so it is said before the press, not discovered after. Whether the
rebuild started, or why not, comes back as a notice, since only the
server knows whether a replaced disk awaits it.

**[v0.6 changed]** **Never a hint at unreachable or down.** A box the player cannot reach
reads "stopped", exactly as a box that has crashed, and a remote restart
that fails says only that it could not reach the box. The tab adds
nothing that would tell them apart: no different hint under restart, no
reachability badge, no greyed hardware. Telling a dead server from a
dead switch is the diagnosis the game teaches, by going on site, by the
hardware sensor or by the site's other boxes, and a hint in the UI
would give the answer away.

**Not known is not working.** A part's status or the array's state the
player cannot see reads "? NOT KNOWN", in a chip that borrows nothing
from "● WORKING" or "● OK": a sysadmin who has not looked does not know
the disks are fine.

**No resize on a site box.** An owned server cannot be resized by a
click; the listing never offers it, and the tab draws nothing in its
place. A site box's size line keeps its size; its price says it is
owned and not billed hosting, rather than a "$0.00" that would read as
a free cloud box.

**Sizes not available now.** On a cloud box, the sizes the shop lists
under "more" are named under the resize select with their reason, as
the shop names its models: the player learns that a bigger machine
exists and why it cannot be had now. They are text, never options, so
nothing invites a choice the server would refuse.

## Restart Is One Click, Resize Is Confirmed

**[v0.6 changed]** Restart has no confirmation. It is the incident response: the box reads
"stopped", customers are leaving, and every minute of game time at x1 is a
real second the player spends reading a dialog. Its cost is written
under the button instead ("The box is down while it restarts."), so it
is never a surprise, and a restart on a healthy box is a cheap lesson in
itself: the pinned graphs read "stopped" while it restarts, exactly as in a
crash.

Resize is confirmed because it changes the money: the spec requires the
player to see the chosen size's specs and monthly price beside the
current ones, and that the box will be down while it restarts at its new
size. The dialog shows both sizes side by side and computes no
difference: "$15.00" and "$30.00" are server figures, a "+$15.00" would
be the UI's own arithmetic. Initial focus is on Cancel, because the
dialog interrupts a running game and the safe answer must be the one a
stray Enter gives.

**[v0.6 changed]** The dialog is the only modal on the game screen, and its backdrop covers
the alert strip. Since the game keeps running while the player reads it,
the dialog carries any firing critical alert inside it, with its
Acknowledge: the player is never blind to one because they were reading
a price. A warning waits in the strip, as it would at any other moment.

## Exactly the Listing's Actions

The actions shown are exactly the server's listing for this box, with
its labels, in its order. The UI never decides an action is available:
if the listing omits restart while the player's own resize runs, the
restart is absent, and the tab says that actions come back when the box
is up rather than showing a disabled button whose condition the UI would
have to know. The single inert "More actions locked" entry tells U1 and
U3 that the game has more than this scenario lets them do, and its term
tip says what a locked action is, without listing what they are.

In v0.3 the listing can grow during a game: a tech offer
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

## Pinned Graphs, Three at Most

**[v0.6 new]** What the tab shows of a box used to be ours to choose: CPU,
memory, disk. Once monitoring adds response times, errors and more, no
fixed choice is right for a database and a gateway both, and showing all
would push the actions off the screen. So the player chooses, in the
window that shows everything, and three is what fits above the actions
at the smallest size. Until they choose, the three are the ones the tab
always showed.

**[v0.6 changed]** The gauges and the long history charts are gone because a pinned graph
is both: the value now, and the line behind it. Showing CPU as a gauge,
again as a chart lower down and again in the window would be three
drawings of one number.

**[v0.6 changed]** No colour judges the value: it turns amber only while
one of the player's own rules on it is firing. The line "Alert rules on
this box" sits just under the actions so a player who sees 88% CPU and
wonders whether that is bad is one click from saying so ("Set an alert").

## The History Chart

**[v0.6 changed]** The history chart is specified once, in this screen's handoff, because
this is where it first appeared; the observability window, the costs and
the customers and cash tabs use the same chart. Its choices:

- **Gaps are drawn as gaps, hatched,** and at coarse ranges a pixel
  column that contains any no-data minute keeps its hatch, so a
  25-minute crash is still visible in a 14-day view. The gap is the
  lesson; it must never be averaged away.
- **Percentages always run 0 to 100%.** A chart that rescales to its data
  makes 12% to 18% look like a crisis. **[v0.6 new]** The error rate is
  the exception: 2% of requests failing is a crisis, and would be a flat
  line at the bottom.
- **[v0.6 changed]** **The player's own thresholds are drawn,** dashed for
  a critical alert, dotted for a warning, and labelled with the value, so the history shows the line the player drew and when the
  series crossed it. Nothing else marks a level: no "healthy" band.
- **The keyboard cursor and the text summary** make the chart readable
  without sight and without a pointer; the summary also helps a teacher
  read a value to the room.
- **24 hours by default:** one working day of the customers' local time,
  long enough to show a night crash from the morning after, short enough
  that minutes are still visible.

## Disk and Data

**[v0.6 changed]** A database's data now grows with every write, and a full
disk fails the writes while the box looks up and the CPU calm: a
failure the player can only see coming on the disk usage graph, if they look
or set a rule. So it stays as neutral as CPU and memory, and the
panel adds no warning at 95%: deciding when a disk is too full is the
player's, said in an alert rule, as for every other number. The
capacity sits beside the share ("of 50 GB") so a resize can be weighed.
The resize offer shows the disk in use and marks, in the select
itself, each size whose disk cannot hold it (the owner's ruling): the
learner sees at the moment of choosing that a smaller box also means a
smaller disk, rather than learning it from a refusal. A marked size
cannot be chosen; the server still refuses a disk the data has
outgrown since, in words that say why. Only the disk is annotated: CPU
and memory "fit" is a judgement about load the player makes from the
gauges, not a fact the game can state.

The Data part names what the box holds, "Orders" (data.orders), because the
data, not the box, is what a backup or a restore will name: the
learner should meet the name before the durability part asks for it.
Backups will apply to every box kind, so every box's panel keeps a
place for a backup policy's summary and its two actions, after the
actions, where things the player does live.

**[v0.6 changed]** Cloud object storage has no graph at all: nothing in the basic sensors
measures it, nothing sold does, and it has no capacity to fill. It is not
marked "not monitored", which would say something is missing: what
matters of it is whether the backups are there, and that is free to see.

## Backups

**[v0.6 changed]** Backups are read where the thing they protect lives: a
policy shows in the backups part of the box holding what it copies
(the data's box, the image's box, a copied policy's first destination).
The learner (U1, the Learner) meets backups the way an incident brings
them: a database's data is lost, they select the database, and
everything that can bring it back is on the panel they are already
looking at. A rail tab of its own was weighed and set aside: the tabs
already share the rail's width, and a list of every policy apart from
its box would separate the protection from the thing protected, which
is the confusion the lesson is about.

**[v0.6 changed]** The view across
every policy and copy is the
[backup overview](../backup-overview/intent.md), read only, each data
leading back here. A destination box says what it holds for
others ("Copies held here"), with a way back to the source, so the
player can still walk the chain box by box.

The part puts the box's **service tier** first ("RPO target 1 h · RTO
target 4 h"), because every policy below is a promise measured against
it; the editor then sets each estimate beside the same targets. Each
policy is one sentence in the editor's own words, so the player reads
what they set rather than a table of settings, then its last run, next
run and two buttons. **Back up now** sends at once: a run is cheap to
start and its cost was shown when the policy was saved. Copies and
runs are behind a disclosure: they matter when something has gone
wrong, and fourteen rows per policy would push Restore… out of reach.

**Runs read as the tool reported them.** The runs table's last column
is named "Reported", and the last run line says "reported succeeded".
A silently broken backup reports success with a plausible size: the
lesson (GitLab's, in the trade) is that a green "succeeded" is the
tool's claim, not a proof. Naming the column for what it is keeps the
interface honest without revealing what the player cannot know.

**A copy is never "OK" until a test proves it.** The copy chips are
"● PROVED" (a test restored it, with the measured restore time beside
it), "○ UNTESTED" in a neutral outline, and "◆ FAILED TEST". An
untested copy is not drawn as good, because whether it is usable is
hidden without a test, and it restores half again as slowly. When a
test or a restore finds a copy unusable, the policy row carries the
fix in words ("re-save the policy"), since the fix is the policy's.
The mark sits on every policy of that data or image, in one sentence
whichever revealed it, and saving any one clears it from all: the
broken backup belongs to what they protect, and the player who
re-saves one should not be left with a mark on the others. The
"Shipping stopped" line carries no time, and the chip stays stopped
through the catch-up: the notice holds the moment it stopped, and a
log still catching up is not yet shipping.

**One Restore… per box**, not one per copy or per policy: a restore
starts from the box that is hurt, and the dialog then asks what, which
copy, which mode and into where. A button on every copy row would put
a destructive action fourteen times on one panel and make the player
choose the copy before seeing the consequence. On an encrypted box, or
one whose array is lost, Restore… becomes the part's primary button:
it is the one way back.

## Restoring and Encrypted

A restore is the player's own action, so it shows where
v0.4's rebuilds and reinstalls do: the progress line at the top of the
panel, with its phase in words ("the courier is bringing the disk
back", "copying", "replaying the log"), the server's progress and its
expected end. The phase matters because a restore from a carried disk
spends hours before a byte moves, and the learner should see why. A
paused restore says what it waits for. The bar is drawn from the
server's progress, never computed, because a restore's pace changes
with the load on the disks and lines it crosses.

An encrypted box gets a crit chip in its header and one sentence that
says what does not work (a restart) and what does (its image or a
reinstall). Restart and resize are simply absent, as the listing
offers neither; the sentence is what stops the player hunting for
them.

## What Was Left Out

- **[v0.6 changed]** **The box's state** (up, down, restarting after running out of
  memory) is not shown, as in the API: only the player's own action in
  progress is. A crashed box shows "stopped". From v0.5 two states
  are shown because the player must act on them: restoring (the
  player's own restore) and encrypted (the header's chip).
- **No difference, no percentage, no projected bill** in the resize
  dialog or the share: every figure is the server's.
- **No action history per box** in this tab: the notices feed carries
  the action started and completed notices, and v1.0's post-mortem will
  carry the rest.
- **No configuration** of the box: v0.8's architecture editing will grow
  here.
