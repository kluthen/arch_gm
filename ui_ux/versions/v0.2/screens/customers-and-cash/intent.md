# Customers and cash: intent

The rail's "Customers" tab: who pays, how much they pay each month, the
money in the bank, and how far it may fall before the game is lost, each
with its history. The buildable structure is in [handoff.md](handoff.md).
It sits in the game screen's rail ([screens/game](../game/intent.md)),
opened by its tab or by a segment on the map.

## Whose Screen It Is

**U1, the Learner** first. This is the "what customers felt" half of
U1.G1 (see why a service fails: the cause, and what customers felt):
the customers chart is where a crash on Tuesday night turns into two
customers fewer on Wednesday, and the segment's local time is what
tells the player that a crash at 03:00 UTC hit an empty office while one
at 10:00 hit a working day. For U1.G2 the cash, its history and the
overdraft are the stakes: the player sees the cliff before reaching it.

**U2, the Teacher-Author** (U2.G3) projects the customers chart after an
incident to show the lagging indicator: the outage was hours ago, the
cancellations arrive now. **U3, the Curious Player** finds MRR, segment,
overdraft and bankruptcy each defined where they appear.

## The Focal Point

The total customers, first, with its chart: the objectives of v0.2's
scenarios are written in customers, and it is the figure that answers
"did my outage cost me anything". The summary block above the tabs
already shows the same figures; this tab is where they gain their
history and their parts (per segment), not a second copy to read first.

## The Segment Is Where Time Is Local

Each segment shows its customers, its monthly price per customer, and
its local time with the UTC offset. The game clock is UTC; the
customers' working hours are local. Showing "10:42 local (UTC+01:00)"
next to the segment's customers is what lets the player reason that a
night crash at 03:00 UTC cost nothing and a day crash cost customers,
without the UI saying so. A segment clicked on the map opens this tab at
that segment, because the map's segment is where the player's question
"who are these customers" starts.

## Satisfaction Is Hidden

Satisfaction is not shown, as in the API: the player learns what
customers felt from what they do (they leave, they do not sign up) and
from the notices' reasons, never from a hidden gauge. The tab has no
placeholder for it, so it does not hint that a number exists behind a
lock.

## Overdraft and Bankruptcy in Words

The overdraft is a figure ("$0.00"), and on its own it is opaque to U1
and U3. So it is followed by what it means, in the lexicon's words:
"Bankruptcy if cash falls below −$500.00: the game is lost." The
negative bound is the server's overdraft with a minus sign, not a figure
the UI computes; with an overdraft of $0.00 the sentence reads "below
$0.00", without a minus zero. The cash chart draws its zero line when
cash goes negative, so a player in overdraft sees where zero is.

## What Was Left Out

- **Satisfaction, churn rate, customers not won.** Hidden or not
  computed by the engine for the player in v0.2.
- **Runway, projected cash.** Figures the UI would compute.
- **A bankruptcy line on the cash chart.** The dashed line style is the
  player's own alert thresholds; a game-drawn line in the same style
  would blur "mine" and "the game's". A player who wants the line sets a
  rule on cash, and the chart draws it.
- **Revenue per customer, MRR per segment.** The segment shows its price
  and its count; their product would be a figure the UI computed.
